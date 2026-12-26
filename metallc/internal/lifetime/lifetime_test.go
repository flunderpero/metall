package lifetime_test

import (
	"os"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/check"
	"github.com/flunderpero/metall/metallc/internal/comptime"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/lifetime"
	"github.com/flunderpero/metall/metallc/internal/mir"
	"github.com/flunderpero/metall/metallc/internal/modules"
	"github.com/flunderpero/metall/metallc/internal/parsetree"
	mdtest "github.com/flunderpero/metall/metallc/internal/test"
	"github.com/flunderpero/metall/metallc/internal/token"
	"github.com/flunderpero/metall/metallc/internal/types"
)

func TestLifetimeMD(t *testing.T) {
	path := mdtest.File("lifetime_test.md")
	mdtest.RunFile(t, path, newLifetimeRunner(t, path))
}

// The suite's fixture modules, which every module case may import.
type lifetimeRunner struct {
	fixtures map[string]string
}

// Collect every fixture module the suite declares.
//
// A `module.<name>` fence is a module in the include path, dots standing for
// path separators, so `module.lib` is the lib/lib.met a case reaches with
// `use lib`. The fences are read from the whole file up front, not from the
// case that carries them, so a case run alone still finds them.
func newLifetimeRunner(t *testing.T, path string) *lifetimeRunner {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	fixtures := map[string]string{}
	for _, tc := range mdtest.Parse(string(content)) {
		for lang, body := range tc.Want {
			name, isModule := strings.CutPrefix(lang, "module.")
			if !isModule {
				continue
			}
			fixtures["lib/"+strings.ReplaceAll(name, ".", "/")+".met"] = body
		}
	}
	return &lifetimeRunner{fixtures: fixtures}
}

func (r *lifetimeRunner) Run(t *testing.T, assert base.Assert, tc mdtest.TestCase) (results map[string]string) {
	t.Helper()
	// Fail the case alone so that one panicking case still leaves the rest of
	// the suite graded.
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Errorf("pipeline panicked: %v\n%s", recovered, debug.Stack())
		}
	}()
	results = map[string]string{}
	// Module fences are inputs, not expectations: pass them through.
	for lang, content := range tc.Want {
		if strings.HasPrefix(lang, "module.") {
			results[lang] = content
		}
	}

	if tc.Input == "" {
		return results
	}
	if slices.Contains(tc.Tags, "module") {
		return r.runLifetimeModuleTest(assert, tc, results)
	}
	return runLifetimeStmtTest(assert, tc, results)
}

// runLifetimeStmtTest runs one free-standing statement through the pipeline
// (check, MIR, lifetime) against the minimal prelude.
//
// A case that does not reach MIR is not testing lifetime analysis, so a
// checker diagnostic fails the case and prints itself.
func runLifetimeStmtTest(assert base.Assert, tc mdtest.TestCase, results map[string]string) map[string]string {
	preludeTree, preludeModID := parsetree.PreludeTree(true)
	source := base.NewSource("test.met", "test", true, []rune(tc.Input))
	parser := parsetree.NewParser(token.Lex(source), parsetree.NewTree(1))
	root, ok := parser.ParseStmt()
	assert.Equal(true, ok, "parse failed: %s", parser.Diagnostics)
	assert.Equal(0, len(parser.Diagnostics), "parsing failed:\n%s", parser.Diagnostics)

	combined, err := preludeTree.Merge(parser.Tree)
	assert.Equal(true, err == nil, "merging trees failed: %s", err)
	prelude := hir.Lower(combined, preludeModID)
	e := hir.LowerExpr(combined, root)

	reg := types.NewRegistry()
	c := check.New(reg)
	c.CheckModules(prelude)
	c.CheckExpr(e)
	assert.Equal(0, len(c.Diagnostics()), "type check failed:\n%s", c.Diagnostics())

	prog, lowerDiags := mir.LowerExpr(c.Info(), reg, prelude, e)
	assert.Equal(0, len(lowerDiags), "mir lowering failed:\n%s", lowerDiags)

	diags := lifetime.Analyze(prog)
	if _, wantError := tc.Want["error"]; wantError {
		results["error"] = diags.String()
	} else {
		assert.Equal(0, len(diags), "unexpected diagnostics:\n%s", diags)
	}
	return results
}

// runLifetimeModuleTest runs a whole-module case, resolving `use` imports
// from the suite's module fences and the repository's lib directory. It
// mirrors the driver's front half (compiler.Compile) up to MIR.
func (r *lifetimeRunner) runLifetimeModuleTest(
	assert base.Assert, tc mdtest.TestCase, results map[string]string,
) map[string]string {
	source := base.NewSource("test.met", "main", true, []rune(tc.Input))
	parser := parsetree.NewParser(token.Lex(source), parsetree.NewTree(1))
	moduleID, ok := parser.ParseModule()
	assert.Equal(true, ok, "parse failed: %s", parser.Diagnostics)
	assert.Equal(0, len(parser.Diagnostics), "parsing failed:\n%s", parser.Diagnostics)

	readFile := func(path string) ([]byte, error) {
		if content, isFence := r.fixtures[path]; isFence {
			return []byte(content), nil
		}
		return os.ReadFile("../../../" + path)
	}
	// Some imported modules use conditional compilation (`#if os.wasm`), so the
	// environment must name an OS.
	env := comptime.Env{
		"os": {"linux": true, "darwin": false, "windows": false, "wasm": false},
	}
	resolution, moduleDiags := modules.ResolveModules(
		parser.Tree, "local", []string{"lib"}, env, readFile,
	)
	assert.Equal(0, len(moduleDiags), "module resolution failed:\n%s", moduleDiags)

	preludeTree, preludeModID := parsetree.PreludeTree(true)
	combined, err := preludeTree.Merge(parser.Tree)
	assert.Equal(true, err == nil, "merging trees failed: %s", err)
	preludeHIR := hir.Lower(combined, preludeModID)
	programHIR := hir.Lower(combined, moduleID)
	order := moduleOrder(resolution, parser.Roots, moduleID)
	modulesHIR := make([]*hir.Module, 0, len(order))
	var intrinsics mir.Intrinsics
	for _, modID := range order {
		mod := base.Cast[parsetree.Module](combined.Node(modID).Kind)
		if mod.Name == "std::ffi" {
			parsetree.MarkPtrBuiltins(combined, modID)
		}
		m := hir.Lower(combined, modID)
		switch mod.Name {
		case "std::ffi":
			intrinsics.FFI = m
		case "std::enums":
			intrinsics.Enums = m
		case "std::os":
			intrinsics.OS = m
		case "std::debug":
			intrinsics.Debug = m
		}
		modulesHIR = append(modulesHIR, m)
	}
	imports := importRefs(combined, resolution, append(modulesHIR, programHIR))

	reg := types.NewRegistry()
	c := check.New(reg)
	c.CheckProgram(preludeHIR, modulesHIR, programHIR, imports)
	assert.Equal(0, len(c.Diagnostics()), "type check failed:\n%s", c.Diagnostics())

	prog, lowerDiags := mir.Lower(c.Info(), reg, preludeHIR, modulesHIR, intrinsics, programHIR)
	assert.Equal(0, len(lowerDiags), "mir lowering failed:\n%s", lowerDiags)

	diags := lifetime.Analyze(prog)
	if _, wantError := tc.Want["error"]; wantError {
		results["error"] = diags.String()
	} else {
		assert.Equal(0, len(diags), "unexpected diagnostics:\n%s", diags)
	}
	return results
}

// moduleOrder mirrors compiler.Compile's dependency ordering: every loaded
// module except the program, imports before importers.
func moduleOrder(
	resolution *modules.ModuleResolution, roots []parsetree.NodeID, program parsetree.NodeID,
) []parsetree.NodeID {
	var order []parsetree.NodeID
	seen := map[parsetree.NodeID]bool{program: true}
	var visit func(parsetree.NodeID)
	visit = func(id parsetree.NodeID) {
		if seen[id] {
			return
		}
		seen[id] = true
		for _, imp := range resolution.Uses[id] {
			visit(imp.Module)
		}
		order = append(order, id)
	}
	for i := len(roots) - 1; i >= 0; i-- {
		visit(roots[i])
	}
	for _, imp := range resolution.Uses[program] {
		visit(imp.Module)
	}
	return order
}

// importRefs mirrors compiler.Compile's translation of resolved imports
// into the checker's input.
func importRefs(
	tree *parsetree.Tree, resolution *modules.ModuleResolution, mods []*hir.Module,
) check.Imports {
	out := check.Imports{}
	for _, m := range mods {
		for _, d := range m.Decls {
			imp, isImport := d.(*hir.Import)
			if !isImport {
				continue
			}
			name := imp.Alias.Name
			if name == "" {
				name = imp.Segments[len(imp.Segments)-1]
			}
			ref, resolved := resolution.ImportFor(m.Origin().Node, name)
			if !resolved {
				continue
			}
			target := base.Cast[parsetree.Module](tree.Node(ref.Module).Kind)
			symbol := ref.Symbol
			if ref.IsModule() {
				symbol = ""
			}
			out[imp] = check.ImportRef{Module: target.Name, Symbol: symbol, Pub: ref.Pub, Macro: false}
		}
	}
	return out
}
