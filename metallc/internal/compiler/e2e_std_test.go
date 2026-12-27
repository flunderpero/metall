package compiler

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/flunderpero/metall/metallc/internal/base"
	mdtest "github.com/flunderpero/metall/metallc/internal/test"
)

// TestE2EStdMD runs the e2e_std suite: the full prelude plus the standard
// library in the include path, every case instrumented.
func TestE2EStdMD(t *testing.T) {
	path := mdtest.File("e2e_std_test.md")
	mdtest.RunFile(t, path, newStdRunner(t, path))
}

// TestE2EErrorsMD runs the error-trace suite, which pins where each frame of
// an automatic error return trace is recorded. Every case runs with tracing
// on, the default.
func TestE2EErrorsMD(t *testing.T) {
	path := mdtest.File("e2e_errors_test.md")
	mdtest.RunFile(t, path, newStdRunner(t, path))
}

// stdRunner compiles and runs one case with a fresh project directory
// holding the suite's `module.<name>` fences, so `use local.x` resolves.
type stdRunner struct {
	modules map[string]string
}

func newStdRunner(t *testing.T, path string) *stdRunner {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	modules := map[string]string{}
	for _, tc := range mdtest.Parse(string(content)) {
		for lang, body := range tc.Want {
			if name, isModule := strings.CutPrefix(lang, "module."); isModule {
				modules[name] = body
			}
		}
	}
	return &stdRunner{modules: modules}
}

func (r *stdRunner) Run(t *testing.T, assert base.Assert, tc mdtest.TestCase) map[string]string {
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
	opts.MinimalPrelude = false
	opts.Target, opts.OptLevel = e2eMatrix(t, tc.Tags)
	opts.LLVMPasses = DefaultLLVMPasses
	opts.IncludePaths = []string{"../../../lib"}
	for _, tag := range tc.Tags {
		if compileTag, isTag := strings.CutPrefix(tag, "tag:"); isTag {
			opts.Tags = append(opts.Tags, compileTag)
		}
	}
	opts.Sanitizers = e2eSanitizers(t, opts.Target)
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
	// "%" breaks lld, whose output temp-file model treats % as a
	// random-character placeholder.
	binDir, err := os.MkdirTemp("", "metallc_e2e_std") //nolint:usetesting // see above
	assert.NoError(err)
	t.Cleanup(func() { _ = os.RemoveAll(binDir) })
	opts.Output = filepath.Join(binDir, "e2e_std_bin")

	source := base.NewSource("test.met", "test", true, []rune(tc.Input))
	exitCode, output, err := CompileAndRun(context.Background(), source, opts, true)

	if _, wantError := tc.Want["error"]; wantError {
		if err == nil {
			assert.Equal(true, false, "expected a compile error, got none")
			return results
		}
		// A diagnostic in a module file carries the temp project dir; strip
		// it so expectations are stable.
		results["error"] = redactLibLoc(strings.ReplaceAll(err.Error(), projectDir+string(filepath.Separator), ""))
		return results
	}
	assert.Equal(true, err == nil, "compile/run failed: %s", err)
	if _, wantPanic := tc.Want["panic"]; wantPanic {
		assert.Equal(true, exitCode != 0, "expected a panic exit code, got 0")
		results["panic"] = redactLibLoc(output)
		return results
	}
	assert.Equal(0, exitCode, "unexpected exit code, output:\n%s", output)
	results["output"] = output
	return results
}

// A line:col in prelude.met or a std module in panic/error output is brittle:
// it shifts whenever that file does. Redact it, together with the include path
// a std module is found through, so a test can assert the message, not the
// line.
var libLocRe = regexp.MustCompile(`(?:\.\./)*(?:lib/)?(prelude|std/\w+)\.met:\d+:\d+`)

func redactLibLoc(s string) string {
	return libLocRe.ReplaceAllString(s, "$1.met:<ignored in test>")
}
