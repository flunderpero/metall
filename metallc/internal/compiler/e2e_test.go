package compiler

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/gen"
	mdtest "github.com/flunderpero/metall/metallc/internal/test"
)

// TestE2EMD runs the e2e suite against the minimal prelude, every case
// instrumented, so a few hundred programs double as a memory-safety check
// over what the compiler emits.
func TestE2EMD(t *testing.T) {
	path := mdtest.File("e2e_test.md")
	mdtest.RunFile(t, path, newE2ERunner(t, path))
}

// Resolve which cell of the build matrix this run tests, and skip the case
// when a fence tag rules it out of that cell.
//
// METALL_E2E_TEST_TARGET and METALL_E2E_TEST_OPTLEVEL pick the cell; unset
// means the native target at -O none, the combination a plain `go test`
// runs. A case carries `!fast`, `!wasm`, or `!native` when its assurance
// does not hold there: `!fast` for output that constant folding changes,
// `!wasm` and `!native` for anything one of the two platforms cannot do.
func e2eMatrix(t *testing.T, tags []string) (gen.Target, OptLevel) {
	t.Helper()
	target := gen.TargetNative
	if s := os.Getenv("METALL_E2E_TEST_TARGET"); s != "" {
		parsed, err := gen.ParseTarget(s)
		if err != nil {
			t.Fatalf("METALL_E2E_TEST_TARGET is invalid: %s", err)
		}
		target = parsed
	}
	optLevel := OptLevelNone
	if s := os.Getenv("METALL_E2E_TEST_OPTLEVEL"); s != "" {
		parsed, err := ParseOptLevel(s)
		if err != nil {
			t.Fatalf("METALL_E2E_TEST_OPTLEVEL is invalid: %s", err)
		}
		optLevel = parsed
	}
	for _, tag := range tags {
		switch tag {
		case "!fast":
			if optLevel == OptLevelFast {
				t.Skip("skipped: tagged !fast")
			}
		case "!wasm":
			if target.IsWasm() {
				t.Skip("skipped: tagged !wasm")
			}
		case "!native":
			if target == gen.TargetNative {
				t.Skip("skipped: tagged !native")
			}
		}
	}
	return target, optLevel
}

// e2eSanitizers returns the sanitizers a case is compiled with.
//
// Every case runs instrumented, so the suites double as a memory-safety
// check. The alignment check is emitted code and works everywhere. The
// address sanitizer is native-only, and METALL_E2E_TEST_ASAN=off leaves it
// out. An instrumented program takes about 50 ms to start on macOS, which is
// half the time of a case. Under qemu the address sanitizer aborts inside its
// own allocator, whatever the program does. Rosetta runs it fine.
func e2eSanitizers(t *testing.T, target gen.Target) []Sanitizer {
	t.Helper()
	asan := os.Getenv("METALL_E2E_TEST_ASAN")
	if asan != "" && asan != "on" && asan != "off" {
		t.Fatalf("METALL_E2E_TEST_ASAN is invalid: %s", asan)
	}
	if target.IsWasm() || asan == "off" {
		return []Sanitizer{SanitizerAlignment}
	}
	return []Sanitizer{SanitizerAlignment, SanitizerAddress}
}

// e2eRunner compiles and runs one case with a fresh project directory
// holding the suite's shared modules, so `use local.x` resolves.
type e2eRunner struct {
	modules map[string]string
	// Compile every case at -O none with the IR verifier as the only pass,
	// whatever opt level the matrix picks.
	unoptimized bool
}

// newE2ERunner collects the modules every case of the suite may import: each
// `module.<name>` fence in the file (written as a sibling <name>.met), plus
// the suite's sibling .met fixtures.
func newE2ERunner(t *testing.T, path string) *e2eRunner {
	t.Helper()
	modules := map[string]string{}
	referenceDir := filepath.Dir(path)
	entries, err := os.ReadDir(referenceDir)
	if err == nil {
		for _, entry := range entries {
			name, isMet := strings.CutSuffix(entry.Name(), ".met")
			if !isMet {
				continue
			}
			content, readErr := os.ReadFile(filepath.Join(referenceDir, entry.Name()))
			if readErr != nil {
				t.Fatal(readErr)
			}
			modules[name] = string(content)
		}
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range mdtest.Parse(string(content)) {
		for lang, body := range tc.Want {
			if name, isModule := strings.CutPrefix(lang, "module."); isModule {
				modules[name] = body
			}
		}
	}
	return &e2eRunner{modules: modules, unoptimized: false}
}

func (r *e2eRunner) Run(t *testing.T, assert base.Assert, tc mdtest.TestCase) map[string]string {
	t.Helper()
	results := map[string]string{}
	// Module fences are inputs, not expectations: pass them through.
	for lang, content := range tc.Want {
		if strings.HasPrefix(lang, "module.") {
			results[lang] = content
		}
	}
	if tc.Input == "" {
		return results
	}

	t.Parallel()
	opts := NewCompileOptsWithDefaults()
	// A case tagged `fullprelude` compiles against the stdlib prelude, for the
	// assurances that only exist once the prelude declares real types.
	opts.MinimalPrelude = !slices.Contains(tc.Tags, "fullprelude")
	// A `tag:name` fence tag is a compile-time tag the case's `#if tag.name`
	// tests, the way the CLI's -tag flag supplies one.
	for _, tag := range tc.Tags {
		if name, isCompileTag := strings.CutPrefix(tag, "tag:"); isCompileTag {
			opts.Tags = append(opts.Tags, name)
		}
	}
	opts.Target, opts.OptLevel = e2eMatrix(t, tc.Tags)
	opts.Sanitizers = e2eSanitizers(t, opts.Target)
	opts.LLVMPasses = DefaultLLVMPasses
	if r.unoptimized {
		opts.OptLevel = OptLevelNone
		opts.LLVMPasses = "verify"
	}
	opts.IncludePaths = []string{"../../../lib"}
	// We deliberately use small stack buf sizes and small page sizes
	// to force more allocations and stress test the allocator.
	opts.ArenaStackBufSize = 32
	opts.ArenaPageMinSize = 512
	opts.ArenaPageMaxSize = 2048
	projectDir := t.TempDir()
	opts.ProjectRoot = projectDir
	for name, content := range r.modules {
		assert.NoError(os.WriteFile(filepath.Join(projectDir, name+".met"), []byte(content), 0o600))
	}
	// Not t.TempDir(): its name embeds the test name, and a case title with
	// "%" (INT_MIN % -1) breaks lld, whose output temp-file model treats %
	// as a random-character placeholder.
	binDir, err := os.MkdirTemp("", "metallc_e2e") //nolint:usetesting // see above
	assert.NoError(err)
	t.Cleanup(func() { _ = os.RemoveAll(binDir) })
	opts.Output = filepath.Join(binDir, "e2e_bin")

	source := base.NewSource("test.met", "test", true, []rune(tc.Input))
	exitCode, output, err := CompileAndRun(context.Background(), source, opts, true)

	if _, wantError := tc.Want["error"]; wantError {
		if err == nil {
			assert.Equal(true, false, "expected a compile error, got none")
			return results
		}
		// A diagnostic in a module file carries the temp project dir; strip
		// it so expectations are stable.
		results["error"] = strings.ReplaceAll(err.Error(), projectDir+string(filepath.Separator), "")
		return results
	}
	assert.Equal(true, err == nil, "compile/run failed: %s", err)
	if _, wantPanic := tc.Want["panic"]; wantPanic {
		assert.Equal(true, exitCode != 0, "expected a panic exit code, got 0")
		results["panic"] = output
		return results
	}
	assert.Equal(0, exitCode, "unexpected exit code, output:\n%s", output)
	results["output"] = output
	return results
}
