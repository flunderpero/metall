package compiler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/flunderpero/metall/metallc/internal/backend"
	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/check"
	"github.com/flunderpero/metall/metallc/internal/comptime"
	"github.com/flunderpero/metall/metallc/internal/gen"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/lifetime"
	"github.com/flunderpero/metall/metallc/internal/macros"
	"github.com/flunderpero/metall/metallc/internal/mir"
	"github.com/flunderpero/metall/metallc/internal/modules"
	"github.com/flunderpero/metall/metallc/internal/parsetree"
	"github.com/flunderpero/metall/metallc/internal/token"
	"github.com/flunderpero/metall/metallc/internal/types"
)

type OptLevel int

const (
	OptLevelNone OptLevel = 0
	OptLevelSafe OptLevel = 1
	OptLevelFast OptLevel = 2
)

func (o OptLevel) String() string {
	switch o {
	case OptLevelNone:
		return "none"
	case OptLevelSafe:
		return "safe"
	case OptLevelFast:
		return "fast"
	default:
		panic(fmt.Sprintf("unknown OptLevel: %d", o))
	}
}

func ParseOptLevel(s string) (OptLevel, error) {
	switch s {
	case "none":
		return OptLevelNone, nil
	case "safe":
		return OptLevelSafe, nil
	case "fast":
		return OptLevelFast, nil
	default:
		return 0, base.Errorf("unknown opt-level: %s", s)
	}
}

// LLVM optimization passes (https://llvm.org/docs/Passes.html):
//   - globaldce: Remove functions that are never called, so no later step spends time on them.
//   - mem2reg: Promote alloca'd scalars to SSA registers.
//   - sroa: Scalar Replacement of Aggregates, decomposes struct/array allocas into individual scalars.
//   - early-cse: Eliminate redundant loads. A slice header lives in memory, so repeated indexing
//     reloads its ptr/len; this collapses them, giving instcombine cleaner input.
//   - instcombine: Peephole optimizations: constant folding, strength reduction, dead code elimination.
//   - simplifycfg: Simplify the control flow graph by merging blocks and removing unreachable code.
//
// no-verify-fixpoint matches what the standard -O1/-O2/-O3 pipelines do. instcombine
// legitimately leaves trivially-dead code (e.g. allocas that only become dead once it
// constant-folds their loads) for a later DCE pass; the fixpoint verifier, a debug aid
// that bare `instcombine` enables but the -O pipelines do not, flags that as an error.
const DefaultLLVMPasses = "globaldce,function(mem2reg,sroa,early-cse,instcombine<no-verify-fixpoint>,simplifycfg)"

// Sanitizer names an LLVM sanitizer the driver enables.
type Sanitizer string

const (
	SanitizerAddress   Sanitizer = "address"
	SanitizerAlignment Sanitizer = "alignment"
)

type CompileOpts struct {
	ProjectRoot  string
	IncludePaths []string
	Tags         []string
	LinkFlags    []string
	PrintTiming  bool
	Output       string
	KeepIR       bool
	LLVMPasses   string
	OptLevel     OptLevel
	// TargetCPU, when set (e.g. "native", "apple-m1"), targets that CPU for codegen.
	// Empty targets the baseline that readDefaultCPU returns.
	TargetCPU string
	// TargetArch, when set ("x86_64"/"aarch64"), cross-compiles the native target
	// to that architecture instead of the host's. Empty means the host arch.
	TargetArch string
	// MacOSDeploymentTarget, when set (e.g. "14.0"), is the minimum macOS version
	// the native binary requires. Empty falls back to $MACOSX_DEPLOYMENT_TARGET,
	// then a portable default. macOS/native only.
	MacOSDeploymentTarget string
	Sanitizers            []Sanitizer
	DebugArenaAllocator   bool
	ArenaStackBufSize     int
	ArenaPageMinSize      int
	ArenaPageMaxSize      int
	ErrorTracing          bool
	MinimalPrelude        bool
	Target                gen.Target
	PrintTypesDebug       bool
	PrintBindingsDebug    bool
	DebugTypeCheck        bool
	DebugLifetime         bool
	EmitObject            bool
	EmitHeaderFile        bool
	EmitTypeScript        bool
	// DumpStage, when set to "parse", "hir" or "mir", prints that stage in
	// DumpFormat ("tree" or "metall") and compiles no further. The stages
	// are printed from inside this pipeline because they are what it builds:
	// a second pipeline that skipped a phase would print something no
	// compilation ever sees.
	DumpStage  string
	DumpFormat string
	// phases, when set, receives how long each phase took.
	phases *[]phaseTime
}

// NewCompileOptsWithDefaults returns CompileOpts with the runtime defaults set,
// including error tracing on.
func NewCompileOptsWithDefaults() CompileOpts {
	return CompileOpts{ErrorTracing: true}.applyArenaDefaults() //nolint:exhaustruct
}

// applyArenaDefaults fills any unset (zero) arena size with its default, for
// callers that build a partial CompileOpts.
func (o CompileOpts) applyArenaDefaults() CompileOpts {
	if o.ArenaStackBufSize == 0 {
		o.ArenaStackBufSize = 1024
	}
	if o.ArenaPageMinSize == 0 {
		o.ArenaPageMinSize = 4096
	}
	if o.ArenaPageMaxSize == 0 {
		o.ArenaPageMaxSize = 65536
	}
	return o
}

func Compile(ctx context.Context, source *base.Source, opts CompileOpts) error { //nolint:funlen
	opts = opts.applyArenaDefaults()
	if opts.EmitHeaderFile && opts.Target.IsWasm() {
		return base.Errorf("--emit-header-file is only valid for the native target")
	}
	if opts.EmitTypeScript && !opts.Target.IsWasm() {
		return base.Errorf("--emit-typescript is only valid for wasm targets")
	}
	if opts.TargetCPU == "native" && opts.Target.IsWasm() {
		return base.Errorf("--cpu native cannot be used with --target wasm32 or wasm64")
	}
	if opts.TargetArch != "" && opts.Target.IsWasm() {
		return base.Errorf("--arch is only valid for the native target")
	}
	if opts.MacOSDeploymentTarget != "" && (opts.Target.IsWasm() || runtime.GOOS != "darwin") {
		return base.Errorf("--macos-version is only valid when building for macOS")
	}
	if slices.Contains(opts.Sanitizers, SanitizerAddress) && opts.Target.IsWasm() {
		return base.Errorf("the address sanitizer is not supported for wasm targets")
	}
	// A file is the module named after it, and `use` cannot name a module
	// segment that starts with a digit or holds anything but letters, digits
	// and `_`.
	for segment := range strings.SplitSeq(source.Module, "::") {
		valid := segment != ""
		for i, c := range segment {
			if !unicode.IsLetter(c) && c != '_' && (i == 0 || !unicode.IsDigit(c)) {
				valid = false
			}
		}
		if !valid {
			return base.Errorf("%s cannot be a module: `%s` must start with a letter or `_` "+
				"and hold only letters, digits and `_`", source.FileName, segment)
		}
	}
	if opts.TargetCPU == "native" && opts.TargetArch != "" && opts.TargetArch != readHostArch() {
		return base.Errorf("--cpu native cannot be used with --arch %s, this machine is %s",
			opts.TargetArch, readHostArch())
	}
	targetTriple, err := buildTargetTriple(opts.Target, opts.TargetArch, opts.MacOSDeploymentTarget)
	if err != nil {
		return err
	}
	targetDataLayout, err := backend.ReadDataLayout(targetTriple)
	if err != nil {
		return base.WrapErrorf(err, "failed to query target data layout")
	}
	if opts.TargetCPU != "" && opts.TargetCPU != "native" && !backend.IsCPUValid(targetTriple, opts.TargetCPU) {
		return base.Errorf("unknown --cpu %q for %s", opts.TargetCPU, targetTriple)
	}
	if opts.TargetCPU == "" {
		opts.TargetCPU = readDefaultCPU(targetTriple)
	}

	timing := newPhaseTimes()
	tokens := token.Lex(source)
	timing.mark("lex")
	parser := parsetree.NewParser(tokens, parsetree.NewTree(1))
	moduleID, ok := parser.ParseModule()
	if !ok || len(parser.Diagnostics) > 0 {
		return parser.Diagnostics
	}
	timing.mark("parse")
	if opts.DumpStage == "parse" {
		fmt.Println(parser.Debug(moduleID, true, 0, true))
		return nil
	}
	loaded, runtimeDiags := loadRuntimeModules(parser.Tree, opts)
	if len(runtimeDiags) > 0 {
		return runtimeDiags
	}
	// A trace is recorded into std.errors, so a program built without that
	// module in reach has nowhere to record one and is built untraced.
	opts.ErrorTracing = opts.ErrorTracing && loaded["std::errors"]
	// Module resolution loads every module the roots import (the arena
	// runtime pulls in std.ffi) and resolves comptime #if per module.
	resolution, moduleDiags := modules.ResolveModules(
		parser.Tree, opts.ProjectRoot, opts.IncludePaths, buildComptimeEnv(targetTriple, opts), os.ReadFile,
	)
	if len(moduleDiags) > 0 {
		return moduleDiags
	}
	timing.mark("modules")
	moduleOrder := buildModuleOrder(resolution, parser.Roots, moduleID)
	// Macros run on the parse tree, before any lowering: each call is compiled
	// and run as its own program and its output takes the call's place.
	expandIDs := append([]parsetree.NodeID{moduleID}, moduleOrder...)
	if macroDiags := macros.Expand(
		parser.Tree,
		resolution,
		expandIDs,
		buildMacroExpander(ctx, opts),
	); len(
		macroDiags,
	) > 0 {
		return macroDiags
	}
	timing.mark("macros")
	preludeTree, preludeModID := parsetree.PreludeTree(opts.MinimalPrelude)
	combined, err := preludeTree.Merge(parser.Tree)
	if err != nil {
		return base.WrapErrorf(err, "failed to merge prelude")
	}
	preludeHIR := hir.Lower(combined, preludeModID)
	programHIR := hir.Lower(combined, moduleID)
	if opts.DumpStage == "hir" {
		if opts.DumpFormat == "metall" {
			fmt.Print(hir.PrintMetall(programHIR))
			return nil
		}
		fmt.Println(hir.DebugTree(programHIR))
		return nil
	}
	// Every loaded module lowers to HIR in dependency order (imports before
	// importers), the runtime set leading: the arena runtime is a root the
	// driver added, and it pulls in std.ffi. The ffi module's raw-pointer
	// placeholders are flagged before lowering so the checker binds them to
	// the built-in pointer types, and MIR lowering maps the module's
	// intrinsics. std.enums is identified the same way, so lowering maps its
	// enum intrinsics by declaration.
	var modulesHIR []*hir.Module
	var intrinsics mir.Intrinsics
	for _, modID := range moduleOrder {
		mod := base.Cast[parsetree.Module](combined.Node(modID).Kind)
		if macros.IsMacroModule(mod.Name) {
			// A macro module is compile-time code: every call to it was
			// already compiled, run, and replaced by its output.
			continue
		}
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
		case "std::mem":
			intrinsics.Mem = m
		case "std::asm":
			intrinsics.Asm = m
		}
		modulesHIR = append(modulesHIR, m)
	}
	timing.mark("hir")
	imports := buildImportRefs(combined, resolution, append(modulesHIR, programHIR))
	reg := types.NewRegistry()
	checker := check.New(reg)
	checker.CheckProgram(preludeHIR, modulesHIR, programHIR, imports)
	if len(checker.Diagnostics()) > 0 {
		return checker.Diagnostics()
	}
	timing.mark("check")
	prog, lowerDiags := mir.Lower(checker.Info(), reg, preludeHIR, modulesHIR, intrinsics, programHIR)
	if len(lowerDiags) > 0 {
		return lowerDiags
	}
	timing.mark("mir")
	if opts.DumpStage == "mir" {
		if opts.DumpFormat == "metall" {
			fmt.Print(mir.PrintMetall(prog))
			return nil
		}
		for _, g := range prog.Globals {
			fmt.Println(mir.DebugTree(g))
		}
		for _, f := range prog.Funs {
			fmt.Println(mir.DebugTree(f))
		}
		if prog.ConstInit != nil {
			fmt.Println(mir.DebugTree(prog.ConstInit))
		}
		return nil
	}
	// Which function an executable starts at is settled here, and the linker
	// is the only other thing that would notice it missing: `undefined
	// symbol: _main`, with no file name and nothing of Metall in it. An
	// object file is not linked, and a wasm module is loaded by a host that
	// calls what it exports, so neither has to start anywhere.
	if !opts.EmitObject && !opts.Target.IsWasm() &&
		!slices.ContainsFunc(prog.Funs, func(f *mir.Fun) bool { return f.Main }) {
		return base.Errorf("%s has no `fun main`, which an executable needs; pass -c to emit an object file",
			source.FileName)
	}
	// The analysis only finds mistakes and changes nothing in the program, so
	// a build without it gives the same binary.
	if os.Getenv("METALL_SKIP_LIFETIME") == "" {
		if lifetimeDiags := lifetime.Analyze(prog); len(lifetimeDiags) > 0 {
			return lifetimeDiags
		}
	}
	timing.mark("lifetime")
	ir := gen.GenIR(prog, gen.IROpts{
		Target:                  opts.Target,
		Triple:                  targetTriple,
		DataLayout:              targetDataLayout,
		ArithmeticOverflowCheck: opts.OptLevel != OptLevelFast,
		AlignmentCheck:          slices.Contains(opts.Sanitizers, SanitizerAlignment),
		ArenaDebug:              opts.DebugArenaAllocator,
		ArenaStackBufSize:       opts.ArenaStackBufSize,
		ArenaPageMinSize:        opts.ArenaPageMinSize,
		ArenaPageMaxSize:        opts.ArenaPageMaxSize,
		ErrorTracing:            opts.ErrorTracing,
	})
	timing.mark("irgen")

	output := opts.Output
	if output == "" {
		output = source.FileName[0 : len(source.FileName)-len(filepath.Ext(source.FileName))]
	}
	// A file name with no extension has nothing to strip, so the output
	// derived from it is the source's own name and the build would land on
	// top of the program it was built from. Comparing the two files rather
	// than the two spellings also catches an -o that names the source by
	// another path, and an output that does not exist yet is no file at all.
	if srcInfo, srcErr := os.Stat(source.FileName); srcErr == nil {
		if outInfo, outErr := os.Stat(output); outErr == nil && os.SameFile(srcInfo, outInfo) {
			return base.Errorf("output %s is the source file; pass -o to name the output", output)
		}
	}

	artifact_dir := filepath.Dir(output)
	if !opts.KeepIR {
		artifact_dir, err = os.MkdirTemp("", "metallc-artifacts-*")
		if err != nil {
			return base.WrapErrorf(err, "failed to create temp dir for artifacts")
		}
		defer func() {
			_ = os.RemoveAll(artifact_dir)
		}()
	}

	filebase := filepath.Base(output)

	if opts.KeepIR {
		unoptLL := filepath.Join(artifact_dir, filebase+".ll")
		if err := os.WriteFile(unoptLL, ir, 0o600); err != nil {
			return base.WrapErrorf(err, "failed to write IR file")
		}
	}

	// At -O3 the full `default<O3>` pipeline runs twice. A single O3 pipeline is not a
	// fixpoint here: a second run inlines and vectorizes further, ~25% faster on
	// tight loops. The old out-of-process path got this for free by piping
	// `opt -O3` into `clang -O3` (clang re-optimizes the already-optimized IR).
	passes := opts.LLVMPasses
	codegen := backend.CodeGenNone
	if opts.OptLevel != OptLevelNone {
		passes = "default<O3>,default<O3>"
		codegen = backend.CodeGenAggressive
	}
	objectPath := output
	if !opts.EmitObject {
		objectPath = filepath.Join(artifact_dir, filebase+".o")
	}
	if err := backend.EmitObject(
		ir, targetTriple, opts.TargetCPU, passes, slices.Contains(opts.Sanitizers, SanitizerAddress),
		codegen, objectPath,
	); err != nil {
		return base.WrapErrorf(err, "failed to compile to object")
	}
	timing.mark("object")

	exportNames := make([]string, 0, len(prog.Exports))
	for _, exp := range prog.Exports {
		exportNames = append(exportNames, exp.Name)
	}
	if !opts.EmitObject {
		if err := linkExecutable(ctx, opts, targetTriple, objectPath, output, exportNames); err != nil {
			return err
		}
		timing.mark("link")
	}
	outBase := filepath.Join(filepath.Dir(output), strings.TrimSuffix(filebase, filepath.Ext(filebase)))
	if opts.EmitHeaderFile {
		if err := os.WriteFile(
			outBase+".h",
			gen.BuildCHeader(prog, filepath.Base(source.FileName)),
			0o600,
		); err != nil {
			return base.WrapErrorf(err, "failed to write C header")
		}
	}
	if opts.EmitTypeScript {
		if err := os.WriteFile(
			outBase+".ts",
			gen.BuildTypeScript(prog, filepath.Base(source.FileName)),
			0o600,
		); err != nil {
			return base.WrapErrorf(err, "failed to write TypeScript bindings")
		}
	}
	if opts.phases != nil {
		*opts.phases = timing.phases
	}
	if opts.PrintTiming {
		fmt.Print(timing)
	}
	return nil
}

// How long each phase of the pipeline took.
//
// mark closes the phase that just ran, so the phases print in the order the
// compiler ran them and their durations add up to the total. A compilation
// that stops at a diagnostic never prints, so what does print always covers
// a whole run.
type phaseTimes struct {
	start  time.Time
	last   time.Time
	phases []phaseTime
}

type phaseTime struct {
	name     string
	duration time.Duration
}

func newPhaseTimes() *phaseTimes {
	now := time.Now()
	return &phaseTimes{start: now, last: now, phases: nil}
}

func (p *phaseTimes) mark(name string) {
	now := time.Now()
	p.phases = append(p.phases, phaseTime{name: name, duration: now.Sub(p.last)})
	p.last = now
}

func (p *phaseTimes) String() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "compilation time : %s\n", p.last.Sub(p.start).Round(time.Millisecond))
	for _, phase := range p.phases {
		fmt.Fprintf(&sb, "  %-15s: %s\n", phase.name, phase.duration.Round(time.Millisecond))
	}
	return sb.String()
}

// Compile the program and run it, returning its exit code.
//
// programArgs become the program's own arguments, the ones `os.args()`
// reports after the executable's path. They are rejected for a wasm target,
// where the harness calls main with an empty argv and has nowhere to put
// them.
func CompileAndRun(
	ctx context.Context,
	source *base.Source,
	opts CompileOpts,
	captureStdoutStderr bool,
	programArgs ...string,
) (exitCode int, output string, err error) {
	runOpts := opts
	if runOpts.Output == "" {
		// Each run builds into a directory of its own, so runs side by side
		// never overwrite or delete each other's executable.
		dir, err := os.MkdirTemp("", "metallc-run-*")
		if err != nil {
			return 0, "", base.WrapErrorf(err, "failed to create temp dir for the executable")
		}
		defer os.RemoveAll(dir) //nolint:errcheck
		name := filepath.Base(source.FileName)
		runOpts.Output = filepath.Join(dir, strings.TrimSuffix(name, filepath.Ext(name)))
	}
	if len(programArgs) > 0 && opts.Target.IsWasm() {
		return 0, "", base.Errorf("a wasm program takes no arguments, got %q", strings.Join(programArgs, " "))
	}
	err = Compile(ctx, source, runOpts)
	if err != nil {
		return 0, "", err
	}
	// A wasm module is not executable: node loads it through the harness.
	cmd := exec.CommandContext(ctx, runOpts.Output, programArgs...) //nolint:gosec
	if opts.Target.IsWasm() {
		cmdline, cleanup, harnessErr := buildWasmRunCommand(runOpts.Output)
		if harnessErr != nil {
			return 0, "", harnessErr
		}
		defer cleanup()
		cmd = exec.CommandContext(ctx, cmdline[0], cmdline[1:]...) //nolint:gosec
	}
	if slices.Contains(opts.Sanitizers, SanitizerAddress) {
		cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_stack_use_after_return=1")
	}
	var cmdOutput []byte
	if captureStdoutStderr {
		cmdOutput, err = cmd.CombinedOutput()
	} else {
		cmd.Stderr = os.Stderr
		cmd.Stdout = os.Stdout
		err = cmd.Run()
	}
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), string(cmdOutput), nil
		}
		return 0, "", base.WrapErrorf(err, "run failed\n%s", string(cmdOutput))
	}
	exitCode = cmd.ProcessState.ExitCode()
	output = string(cmdOutput)
	return exitCode, output, nil
}

// Parse the .met modules the driver adds to every program into its tree, and
// report which of them were found.
//
// lib/runtime/arena.met is the allocator every program carries (gen's arena
// nodes call its functions). Error tracing adds lib/std/errors.met, which
// owns the trace buffer gen's frame records write. A wasm build adds
// lib/runtime/wasmalloc.met, which provides the malloc/free that
// arena.met aliases via extern and that a -nostdlib wasm link has no libc to
// resolve. Each one becomes a root of the tree, so module resolution loads
// its imports and resolves its comptime blocks like any other root.
func loadRuntimeModules(tree *parsetree.Tree, opts CompileOpts) (map[string]bool, base.Diagnostics) {
	files := []struct{ rel, module string }{
		{filepath.Join("runtime", "arena.met"), "runtime::arena"},
	}
	if opts.ErrorTracing {
		files = append(files, struct{ rel, module string }{
			filepath.Join("std", "errors.met"), "std::errors",
		})
	}
	if opts.Target.IsWasm() {
		files = append(files, struct{ rel, module string }{
			filepath.Join("runtime", "wasmalloc.met"), "runtime::wasmalloc",
		})
	}
	loaded := map[string]bool{}
	for _, f := range files {
		found, diags := loadRuntimeFile(tree, opts, f.rel, f.module)
		if len(diags) > 0 {
			return nil, diags
		}
		loaded[f.module] = found
	}
	return loaded, nil
}

// Parse one runtime module, searched through opts.IncludePaths, and report
// whether it was found.
//
// Silently skipped when absent: a program that never uses an arena still
// links, one that does fails at link time with the missing runtime$arena
// symbols.
func loadRuntimeFile(tree *parsetree.Tree, opts CompileOpts, relPath, moduleName string) (bool, base.Diagnostics) {
	for _, includePath := range opts.IncludePaths {
		path := filepath.Join(includePath, relPath)
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		source := base.NewSource(path, moduleName, false, []rune(string(content)))
		runtimeParser := parsetree.NewParser(token.Lex(source), tree)
		if _, ok := runtimeParser.ParseModule(); !ok || len(runtimeParser.Diagnostics) > 0 {
			return true, runtimeParser.Diagnostics
		}
		return true, nil
	}
	return false, nil
}

// buildMacroExpander compiles and runs one generated macro program. It is an
// ordinary full-prelude compilation of a throwaway source file, so a macro
// can use everything the stdlib offers.
func buildMacroExpander(ctx context.Context, opts CompileOpts) macros.Expander {
	return func(wrapperSource string) (string, error) {
		source := base.NewSource("__macro__.met", "__macro__", true, []rune(wrapperSource))
		tmpDir, err := os.MkdirTemp("", "metallc-macro-*")
		if err != nil {
			return "", base.WrapErrorf(err, "failed to create temp dir for macro")
		}
		defer os.RemoveAll(tmpDir) //nolint:errcheck
		macroOpts := NewCompileOptsWithDefaults()
		macroOpts.IncludePaths = opts.IncludePaths
		macroOpts.ProjectRoot = opts.ProjectRoot
		macroOpts.Output = filepath.Join(tmpDir, "macro")
		macroOpts.LLVMPasses = DefaultLLVMPasses
		_, output, err := CompileAndRun(ctx, source, macroOpts, true)
		if err != nil {
			return "", base.WrapErrorf(err, "macro compilation failed")
		}
		return output, nil
	}
}

// buildModuleOrder lists every loaded module except the program in dependency
// order, imports before importers. The roots are visited runtime-first (the
// arena runtime was parsed after the program), then the program's own
// imports, so the runtime set leads and user modules follow.
func buildModuleOrder(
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

// buildImportRefs translates the resolver's per-import verdicts into the checker's
// input: for every `use` of the given modules, the resolved module's
// canonical name plus the imported symbol (if any). Unresolved imports stay
// absent and the checker rejects them.
func buildImportRefs(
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
			out[imp] = check.ImportRef{
				Module: target.Name, Symbol: symbol, Pub: ref.Pub, Macro: macros.IsMacroModule(target.Name),
			}
		}
	}
	return out
}

// buildComptimeEnv is the compile-time environment #if conditions evaluate
// against, derived from the target triple.
func buildComptimeEnv(targetTriple string, opts CompileOpts) comptime.Env {
	parts := strings.SplitN(targetTriple, "-", 4)
	arch := parts[0]
	osName := ""
	if len(parts) >= 3 {
		osName = parts[2]
	}
	env := comptime.Env{
		"os": {
			"darwin":  osName == "darwin" || strings.HasPrefix(osName, "macosx"),
			"linux":   osName == "linux",
			"windows": osName == "windows" || strings.HasPrefix(osName, "win32"),
			"wasm":    osName == "wasi" || osName == "emscripten" || strings.HasPrefix(arch, "wasm"),
		},
		"arch": {
			"aarch64": arch == "aarch64" || arch == "arm64",
			"x86_64":  arch == "x86_64",
			"wasm32":  arch == "wasm32",
			"wasm64":  arch == "wasm64",
		},
		"endian": {
			"little": true, // All currently supported targets are little-endian.
			"big":    false,
		},
		"flags": {
			"errtrace": opts.ErrorTracing,
		},
		"tag": {},
	}
	for _, t := range opts.Tags {
		env["tag"][t] = true
	}
	return env
}

// buildTargetTriple is the single source of truth for what to build: the wasm
// triples, or the host OS with the chosen architecture for native. arch is the
// --arch value ("" = host, "x86_64", "aarch64").
func buildTargetTriple(target gen.Target, arch, macosVersion string) (string, error) {
	//nolint:exhaustive
	switch target {
	case gen.TargetWasm32:
		return "wasm32-unknown-unknown", nil
	case gen.TargetWasm64:
		return "wasm64-unknown-unknown", nil
	}
	switch arch {
	case "":
		arch = readHostArch()
	case "x86_64", "aarch64":
	default:
		return "", base.Errorf("unsupported --arch %q (supported: x86_64, aarch64)", arch)
	}
	switch runtime.GOOS {
	case "darwin":
		if arch == "aarch64" {
			arch = "arm64"
		}
		version, err := buildMacOSMinVersion(macosVersion, arch)
		if err != nil {
			return "", err
		}
		return arch + "-apple-macosx" + version, nil
	case "linux":
		return arch + "-unknown-linux-gnu", nil
	default:
		return backend.ReadDefaultTriple(), nil
	}
}

// readDefaultCPU returns the oldest CPU that a program runs on if no --cpu is given.
//
// LLVM's own default is the first CPU of each architecture. The ones here are
// newer on purpose:
//   - apple-m1 is the oldest Mac with an ARM CPU.
//   - neoverse-n1 has the dot product, AES and SHA-2 instructions.
//   - x86-64-v3 has AVX2, but not AES.
//
// Wasm stays at LLVM's default, because LLVM has no stable wasm CPU with SIMD.
func readDefaultCPU(targetTriple string) string {
	switch {
	case strings.HasPrefix(targetTriple, "arm64-apple-"):
		return "apple-m1"
	case strings.HasPrefix(targetTriple, "aarch64-"):
		return "neoverse-n1"
	case strings.HasPrefix(targetTriple, "x86_64-"):
		return "x86-64-v3"
	}
	return ""
}

// buildMacOSMinVersion resolves the macOS deployment target: the explicit value, then
// $MACOSX_DEPLOYMENT_TARGET, then a portable default of 11.0.0. arm64 macOS does
// not exist before 11.0, so a lower request is clamped up (clang does the same).
// arch is the mach-o arch ("arm64" or "x86_64").
func buildMacOSMinVersion(version, arch string) (string, error) {
	if version == "" {
		version = os.Getenv("MACOSX_DEPLOYMENT_TARGET")
	}
	if version == "" {
		return "11.0.0", nil
	}
	major, err := parseVersionMajor(version)
	if err != nil {
		return "", err
	}
	if arch == "arm64" && major < 11 {
		return "11.0.0", nil
	}
	return version, nil
}

// parseVersionMajor validates a dotted numeric version and returns its major part.
func parseVersionMajor(version string) (int, error) {
	major := 0
	for i, part := range strings.Split(version, ".") {
		n, err := strconv.Atoi(part)
		if err != nil {
			return 0, base.Errorf("invalid macOS version %q", version)
		}
		if i == 0 {
			major = n
		}
	}
	return major, nil
}

// readHostArch is the host architecture in LLVM triple naming.
func readHostArch() string {
	if runtime.GOARCH == "amd64" {
		return "x86_64"
	}
	return "aarch64"
}

func linkExecutable(
	ctx context.Context, opts CompileOpts, triple, objectPath, output string, exportNames []string,
) error {
	if opts.Target.IsWasm() {
		return linkWasm(opts, objectPath, output, exportNames)
	}
	switch runtime.GOOS {
	case "darwin":
		return linkMachO(opts, triple, objectPath, output)
	case "linux":
		return linkELF(ctx, opts, triple, objectPath, output)
	default:
		return base.Errorf("in-process linking for %s is not implemented (darwin, linux, wasm)", runtime.GOOS)
	}
}

// linkELF builds the ld.lld command line clang's driver produces for a Linux
// PIE executable and runs it in-process. The crt objects, gcc support libs, and
// search paths come from the system toolchain (queried via `cc`), the
// irreducible dependency for native Linux linking, just like the macOS SDK.
func linkELF(ctx context.Context, opts CompileOpts, triple, objectPath, output string) error { //nolint:funlen
	// The crt objects and libc come from the host toolchain (via `cc`), so a
	// non-host arch would need a target sysroot we do not have.
	arch, _, _ := strings.Cut(triple, "-")
	if arch != readHostArch() {
		return base.Errorf(
			"cross-architecture linking (%s on a %s host) needs a target sysroot",
			arch,
			readHostArch(),
		)
	}
	crt := func(name string) string {
		out, err := exec.CommandContext(ctx, "cc", "-print-file-name="+name).Output() //nolint:gosec
		if err != nil {
			return name
		}
		return strings.TrimSpace(string(out))
	}
	scrt1, crti, crtn := crt("Scrt1.o"), crt("crti.o"), crt("crtn.o")
	crtbegin, crtend := crt("crtbeginS.o"), crt("crtendS.o")

	// cc prints the bare name (not an absolute path) when it cannot find a file,
	// which lld would otherwise report as an opaque "cannot open Scrt1.o". Catch a
	// missing or incomplete host C toolchain here with one actionable message.
	const toolchainHint = "install a system C toolchain " +
		"(Debian/Ubuntu: apt install build-essential; Fedora/RHEL: dnf install gcc; Alpine: apk add build-base)"
	if _, err := exec.LookPath("cc"); err != nil {
		return base.Errorf("no C compiler (cc) on PATH; native linking needs one: %s", toolchainHint)
	}
	for _, f := range []struct{ name, path string }{
		{"Scrt1.o", scrt1},
		{"crti.o", crti},
		{"crtn.o", crtn},
		{"crtbeginS.o", crtbegin},
		{"crtendS.o", crtend},
	} {
		if !filepath.IsAbs(f.path) {
			return base.Errorf("host C toolchain is incomplete: cc cannot find %s; %s", f.name, toolchainHint)
		}
	}

	var dynLinker, emulation string
	switch arch {
	case "aarch64":
		dynLinker, emulation = "/lib/ld-linux-aarch64.so.1", "aarch64linux"
	case "x86_64":
		dynLinker, emulation = "/lib64/ld-linux-x86-64.so.2", "elf_x86_64"
	default:
		return base.Errorf("unsupported linux arch: %s", arch)
	}

	// -L both the gcc dir (crtbegin, libgcc) and the libc multiarch dir (crti,
	// libc/libm); lld's default search does not include Debian's triple dirs.
	args := []string{
		"ld.lld", "-m", emulation, "--eh-frame-hdr", "-pie",
		"-dynamic-linker", dynLinker,
		"-o", output,
		scrt1, crti, crtbegin,
		"-L", filepath.Dir(crtbegin),
		"-L", filepath.Dir(crti),
		objectPath,
	}
	if slices.Contains(opts.Sanitizers, SanitizerAddress) {
		rd, err := findResourceDir()
		if err != nil {
			return err
		}
		// compiler-rt's per-triple runtime dir. The asan runtime is whole-archived
		// so its interceptors survive --gc-sections; asan_static carries the parts
		// the instrumented code calls directly. The runtime is C++, hence -lstdc++.
		rtDir := filepath.Join(rd, "lib", arch+"-unknown-linux-gnu")
		args = append(args,
			"--whole-archive", filepath.Join(rtDir, "libclang_rt.asan.a"), "--no-whole-archive",
			filepath.Join(rtDir, "libclang_rt.asan_static.a"),
			"--export-dynamic",
			"-lstdc++", "-lpthread", "-lrt", "-ldl", "-lresolv",
		)
	}
	args = append(args, opts.LinkFlags...)
	args = append(args, "-lgcc", "--as-needed", "-lgcc_s", "--no-as-needed", "-lc", "-lm", crtend, crtn)
	if err := backend.LinkELF(args); err != nil {
		return base.WrapErrorf(err, "failed to link executable")
	}
	return nil
}

// linkMachO builds the ld64.lld command line clang's driver would have produced
// for a macOS executable and runs it in-process. macOS forbids static linking
// of libSystem, so it is always dynamic, reached via the SDK's -syslibroot.
func linkMachO(opts CompileOpts, triple, objectPath, output string) error {
	sdk, err := findMacOSSDK()
	if err != nil {
		return err
	}
	rd, err := findResourceDir()
	if err != nil {
		return err
	}
	rtDir := filepath.Join(rd, "lib", "darwin")
	arch, _, _ := strings.Cut(triple, "-")
	args := []string{
		"ld64.lld",
		"-arch", arch,
		"-platform_version", "macos", buildMacOSDeploymentTarget(triple), sdk.version,
		"-syslibroot", sdk.path,
		"-lSystem",
		"-o", output, objectPath,
	}
	if slices.Contains(opts.Sanitizers, SanitizerAddress) {
		// The instrumented object references __asan_* from the compiler-rt
		// runtime dylib; -rpath lets the linked binary find it at run time.
		args = append(args,
			filepath.Join(rtDir, "libclang_rt.asan_osx_dynamic.dylib"),
			"-rpath", rtDir,
		)
	}
	args = append(args, opts.LinkFlags...)
	// The compiler-rt builtins, as clang's driver links them. Resolves helpers
	// such as ___isPlatformVersionAtLeast (emitted for @available checks when an
	// input targets an older macOS than the SDK). Last, so it satisfies the user
	// libraries above.
	args = append(args, filepath.Join(rtDir, "libclang_rt.osx.a"))
	if err := backend.LinkMachO(args); err != nil {
		return base.WrapErrorf(err, "failed to link executable")
	}
	return nil
}

// Build the wasm-ld command line and run it in-process.
//
// The flags match what `clang --target=wasm32 -nostdlib -Wl,...` produced:
// no entry point, the runtime exports, and a 1 MiB shadow stack (wasm-ld's
// 64 KiB default overflows on modest recursion). User -link flags come last
// so an explicit stack-size overrides the default.
func linkWasm(opts CompileOpts, objectPath, output string, exportNames []string) error {
	args := []string{
		"wasm-ld",
		"--no-entry",
		"--export=main",
		"--export=memory",
		"--export=" + gen.Ret128ExportName,
		"--allow-undefined",
		"-z", fmt.Sprintf("stack-size=%d", wasmShadowStackSize),
	}
	if opts.Target == gen.TargetWasm64 {
		// wasm-ld refuses memory64 objects without -mwasm64. The clang driver
		// added it for us; building the command line ourselves, we must too.
		args = append(args, "-mwasm64")
	}
	for _, name := range exportNames {
		args = append(args, "--export="+name)
	}
	args = append(args, opts.LinkFlags...)
	args = append(args, "-o", output, objectPath)
	if err := backend.LinkWasm(args); err != nil {
		return base.WrapErrorf(err, "failed to link wasm module")
	}
	return nil
}

// wasmShadowStackSize is the wasm linear-memory stack reservation. wasm-ld
// defaults to 64 KiB, which a modestly deep recursion silently overflows; 1 MiB
// is the common wasm stack size (matching Rust's wasm32 default).
const wasmShadowStackSize = 1 << 20

// Write the embedded harness to a temp file and return the node invocation
// that imports it and runs the wasm module at wasmPath.
//
// The cleanup func deletes the temp dir.
func buildWasmRunCommand(wasmPath string) ([]string, func(), error) {
	absWasm, err := filepath.Abs(wasmPath)
	if err != nil {
		return nil, func() {}, base.WrapErrorf(err, "abs wasm path")
	}
	tmpDir, err := os.MkdirTemp("", "metallc-wasm-run-*")
	if err != nil {
		return nil, func() {}, base.WrapErrorf(err, "temp dir for wasm harness")
	}
	cleanup := func() { _ = os.RemoveAll(tmpDir) }
	harnessPath := filepath.Join(tmpDir, "wasm_harness.ts")
	if err := os.WriteFile(harnessPath, []byte(gen.BuildWasmHarnessTS()), 0o600); err != nil {
		cleanup()
		return nil, func() {}, base.WrapErrorf(err, "write wasm harness")
	}
	harnessURL := "file://" + harnessPath
	if os.Getenv("METALL_WASM_RUN_TEST_PANICS") != "" {
		panicsPath := filepath.Join(tmpDir, "wasm_panics.ts")
		if err := os.WriteFile(panicsPath, []byte(gen.BuildWasmPanicsTS()), 0o600); err != nil {
			cleanup()
			return nil, func() {}, base.WrapErrorf(err, "write wasm test support")
		}
		harnessURL = "file://" + panicsPath
	}
	// Under node, write straight to the process streams. The harness default
	// goes through console.log, which always appends a newline and so has to
	// buffer partial lines.
	runOpts := `{ write: (fd, text) => (fd === 2 ? process.stderr : process.stdout).write(text) }`
	if os.Getenv("METALL_WASM_RUN_USE_DEFAULT_WRITE") != "" {
		runOpts = `{}`
	}
	script := fmt.Sprintf(
		`
			import("node:fs").then(fs =>
				import(%q).then(m =>
					m.runMetall(fs.readFileSync(%q), %s)
				)
			).then(c => {
				if (c !== 0) {
					process.exit(c)
				}
			})
		`,
		harnessURL, absWasm, runOpts,
	)
	return []string{"node", "--input-type=module", "-e", script}, cleanup, nil
}

// findResourceDir locates the clang resource dir (lib/clang/<major>) holding the
// compiler-rt builtins and sanitizer runtimes. These are not linked into
// metallc, so they are found on disk: an explicit override, next to the binary
// in a release, or the static LLVM build tree during development. <major> is the
// linked LLVM's own version, so the path tracks an LLVM bump with no code change.
func findResourceDir() (string, error) {
	if d := os.Getenv("METALL_RESOURCE_DIR"); d != "" {
		return d, nil
	}
	sub := filepath.Join("lib", "clang", strconv.Itoa(backend.ReadLLVMMajor()))
	isDir := func(d string) bool {
		fi, err := os.Stat(d)
		return err == nil && fi.IsDir()
	}
	if exe, err := os.Executable(); err == nil {
		if d := filepath.Join(filepath.Dir(exe), sub); isDir(d) {
			return d, nil
		}
	}
	platform := runtime.GOOS + "-" + runtime.GOARCH
	cwd, err := os.Getwd()
	if err != nil {
		return "", base.WrapErrorf(err, "get cwd")
	}
	for dir := cwd; ; {
		if d := filepath.Join(dir, ".build", "llvm-static", platform, sub); isDir(d) {
			return d, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", base.Errorf("compiler-rt resource dir not found; set METALL_RESOURCE_DIR")
		}
		dir = parent
	}
}

// buildMacOSDeploymentTarget extracts the deployment version from a macOS triple
// (e.g. "arm64-apple-macosx26.0.0" -> "26.0"), so the linked binary's minimum
// matches the object the compiler emitted and lld does not warn. Falls back to
// a broad baseline when the triple carries no version.
func buildMacOSDeploymentTarget(triple string) string {
	_, version, ok := strings.Cut(triple, "macosx")
	if !ok || version == "" {
		return "11.0"
	}
	parts := strings.SplitN(version, ".", 3)
	if len(parts) >= 2 {
		return parts[0] + "." + parts[1]
	}
	return parts[0]
}

type macOSSDK struct {
	path    string
	version string
}

// findMacOSSDK returns the active SDK, used for -syslibroot and
// -platform_version. It comes from the host toolchain, the irreducible
// dependency for native macOS linking. Asking xcrun starts a process, so the
// answer is kept.
//
//nolint:gochecknoglobals
var findMacOSSDK = sync.OnceValues(func() (macOSSDK, error) {
	out, err := exec.CommandContext(context.Background(), "xcrun", "--show-sdk-path").Output()
	if err != nil {
		return macOSSDK{}, base.WrapErrorf(err, "failed to locate macOS SDK via xcrun")
	}
	path := strings.TrimSpace(string(out))
	content, err := os.ReadFile(filepath.Join(path, "SDKSettings.json"))
	if err != nil {
		return macOSSDK{}, base.WrapErrorf(err, "failed to read SDK version")
	}
	var settings struct{ Version string }
	if err := json.Unmarshal(content, &settings); err != nil {
		return macOSSDK{}, base.WrapErrorf(err, "failed to read SDK version")
	}
	return macOSSDK{path, settings.Version}, nil
})
