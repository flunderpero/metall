package mir

import (
	"os"
	"strings"
	"testing"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/check"
	"github.com/flunderpero/metall/metallc/internal/comptime"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/modules"
	"github.com/flunderpero/metall/metallc/internal/parsetree"
	mdtest "github.com/flunderpero/metall/metallc/internal/test"
	"github.com/flunderpero/metall/metallc/internal/token"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// The directory the suite's fixture modules are served from, so a case can
// import one the way a program imports a library.
const fixtureIncludeDir = "lib"

func TestMIRMD(t *testing.T) {
	path := mdtest.File("mir_test.md")
	mdtest.RunFile(t, path, newMIRRunner(t, path))
}

// mirRunner holds the suite's fixture modules, which every case may import.
type mirRunner struct {
	fixtures map[string]string
}

// Collect every fixture module the suite declares.
//
// A `module.<name>` fence is a module in the include path, dots standing for
// path separators, so `module.std.enums` is the lib/std/enums.met a case
// reaches with `use std.enums`. The fences are read from the whole file, not
// from the case, so the modules are written down once and every case may use
// them.
func newMIRRunner(t *testing.T, path string) *mirRunner {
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
			fixtures[fixtureIncludeDir+"/"+strings.ReplaceAll(name, ".", "/")+".met"] = body
		}
	}
	return &mirRunner{fixtures: fixtures}
}

// Run lowers a whole module (parse, resolve its imports against the suite's
// fixtures, check against the minimal prelude, MIR) and compares the `mir`
// tree dump of the emitted globals, enum tables and functions.
func (r *mirRunner) Run(_ *testing.T, assert base.Assert, tc mdtest.TestCase) map[string]string {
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
	preludeTree, preludeModID := parsetree.PreludeTree(true)
	source := base.NewSource("test.met", "test", true, []rune(tc.Input))
	parser := parsetree.NewParser(token.Lex(source), parsetree.NewTree(1))
	root, ok := parser.ParseModule()
	assert.Equal(true, ok, "parse failed: %s", parser.Diagnostics)

	readFile := func(path string) ([]byte, error) {
		content, found := r.fixtures[path]
		if !found {
			return nil, base.Errorf("file not found: %s", path)
		}
		return []byte(content), nil
	}
	resolution, resolveDiags := modules.ResolveModules(
		parser.Tree, "", []string{fixtureIncludeDir}, comptime.Env{}, readFile,
	)
	assert.Equal(0, len(resolveDiags), "module resolution failed: %s", resolveDiags)

	combined, err := preludeTree.Merge(parser.Tree)
	assert.Equal(true, err == nil, "merging trees failed: %s", err)
	prelude := hir.Lower(combined, preludeModID)
	program := hir.Lower(combined, root)
	// Lowering does not take the enums module's declarations at face value,
	// and identifies it by module name exactly as the driver does.
	var intrinsics Intrinsics
	order := fixtureOrder(resolution, parser.Roots, root)
	imported := make([]*hir.Module, 0, len(order))
	for _, modID := range order {
		m := hir.Lower(combined, modID)
		switch base.Cast[parsetree.Module](combined.Node(modID).Kind).Name {
		case "std::enums":
			intrinsics.Enums = m
		case "std::asm":
			intrinsics.Asm = m
		}
		imported = append(imported, m)
	}

	reg := types.NewRegistry()
	c := check.New(reg)
	c.CheckProgram(prelude, imported, program, fixtureImports(combined, resolution, append(imported, program)))
	assert.Equal(0, len(c.Diagnostics()), "check failed: %s", c.Diagnostics())

	prog, lowerDiags := Lower(c.Info(), reg, prelude, imported, intrinsics, program)
	// The instantiation-depth guard is the one thing lowering reports, and a
	// case that expects it has no tree to dump.
	if _, wantError := tc.Want["error"]; wantError {
		results["error"] = lowerDiags.String()
		return results
	}
	assert.Equal(0, len(lowerDiags), "lowering failed: %s", lowerDiags)
	var dump strings.Builder
	for _, g := range prog.Globals {
		dump.WriteString(DebugTree(g) + "\n")
	}
	for _, e := range prog.Enums {
		// The prelude declares an enum family of its own (Err), whose table
		// every program carries and no case is about.
		if e.Enum.Origin.Span.Source != source {
			continue
		}
		dump.WriteString(DebugTree(e) + "\n")
	}
	for i, f := range prog.Funs {
		if i > 0 {
			dump.WriteString("\n")
		}
		dump.WriteString(DebugTree(f) + "\n")
	}
	if prog.ConstInit != nil {
		dump.WriteString("\n" + DebugTree(prog.ConstInit) + "\n")
	}
	results["mir"] = dump.String()
	return results
}

// fixtureOrder lists every resolved module in dependency order, imports
// before importers, which is the order CheckProgram and Lower demand.
func fixtureOrder(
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

// fixtureImports translates the resolver's verdict on every `use` into the
// checker's input. No fixture is a macro module, so none is marked as one.
func fixtureImports(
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
			symbol := ref.Symbol
			if ref.IsModule() {
				symbol = ""
			}
			target := base.Cast[parsetree.Module](tree.Node(ref.Module).Kind)
			out[imp] = check.ImportRef{Module: target.Name, Symbol: symbol, Pub: ref.Pub, Macro: false}
		}
	}
	return out
}
