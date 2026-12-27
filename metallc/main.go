// metallc is the Metall compiler. It parses with package parsetree and lowers
// every surface construct through explicit IRs before type checking, so no
// pass interprets sugared syntax. See doc/design.md for the architecture.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/compiler"
	"github.com/flunderpero/metall/metallc/internal/gen"
	"github.com/flunderpero/metall/metallc/internal/modules"
)

var version = "dev"

func main() { //nolint:funlen // most of it is the help text
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, `Usage:
  metallc build [flags] <file.met>          Compile only
  metallc run   [flags] <file.met> [args]   Compile and run, args go to the program
  metallc dump  [flags] <file.met>          Print a compilation stage of a file
  metallc version                           Print version info

Flags for build/run:
  -o <path>            Output binary path
  -opt none|safe|fast  Optimization level (default none)
  -minimal-prelude     Compile against the minimal prelude
  -keep-ir             Keep the generated .ll file
  -c                   Emit an object file instead of linking an executable
  -emit-header-file    Write a C header declaring every export next to the output
  -emit-typescript     Write TypeScript bindings for every export next to the output (wasm)
  -tag <name>          Define a compile-time tag that #if tag.<name> tests (repeatable)
  -target <name>       Compile target: native (default), wasm32, wasm64
  -no-errtrace         Disable automatic error return traces (on by default)
  -I <path>            Add an include path for module resolution (repeatable)
  -link <flags>        Extra linker flags, LDFLAGS-style (repeatable, whitespace-split)
  -sanitize <name>     Enable a sanitizer: all, address, alignment (repeatable)
  -cpu <name>          Oldest CPU the program has to run on. Examples:
                         native         the CPU of this machine
                         apple-m1       all Macs with an ARM CPU (default there)
                         apple-m4       newer Macs only
                         neoverse-n1    ARM servers, Raspberry Pi 5 (default on Linux)
                         generic        every 64-bit ARM CPU, also Raspberry Pi 4
                         x86-64-v3      Intel since 2013, AMD since 2015 (default on x86_64)
                         x86-64         every 64-bit Intel and AMD CPU
                         bleeding-edge  wasm with SIMD, experimental in LLVM
  -arch <name>         Cross-compile the native target: x86_64, aarch64
  -macos-version <v>   Minimum macOS version the native binary requires
  -timing              Print compilation timing
  -error-limit <n>     Maximum diagnostics to print, 0 for no limit (default 1)

Flags for dump:
  -stage   parse|hir|mir              Stage to dump
  -format  tree|metall                Output format (parse is tree-only)
  -minimal-prelude                    Check against the minimal prelude (mir)
  -I <path>                           Add an include path for module resolution (repeatable)
`)
	}
	flag.Parse()
	if len(flag.Args()) == 0 {
		flag.Usage()
		os.Exit(1)
	}
	switch flag.Arg(0) {
	case "build":
		buildOrRun(os.Args[2:], false)
	case "run":
		buildOrRun(os.Args[2:], true)
	case "dump":
		dump(os.Args[2:])
	case "version":
		fmt.Printf("metallc %s\n", version)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", flag.Arg(0))
		flag.Usage()
		os.Exit(1)
	}
}

func buildOrRun(args []string, run bool) { //nolint:funlen // one line per CLI flag
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	output := fs.String("o", "", "output binary path")
	optLevel := fs.String("opt", "none", "optimization level: none, safe, fast")
	minimalPrelude := fs.Bool("minimal-prelude", false, "compile against the minimal prelude")
	keepIR := fs.Bool("keep-ir", false, "keep the generated .ll file")
	emitObject := fs.Bool("c", false, "emit an object file instead of linking an executable")
	emitHeader := fs.Bool("emit-header-file", false, "write a C header declaring every export")
	emitTypeScript := fs.Bool("emit-typescript", false, "write TypeScript bindings for every export")
	targetName := fs.String("target", "native", "compile target: native, wasm32, wasm64")
	noErrtrace := fs.Bool("no-errtrace", false, "disable automatic error return traces (on by default)")
	timing := fs.Bool("timing", false, "print compilation timing")
	cpu := fs.String("cpu", "", "oldest CPU the program has to run on, 'native' is the one of this machine")
	arch := fs.String("arch", "", "cross-compile the native target to this architecture: x86_64, aarch64")
	macosVersion := fs.String("macos-version", "", "minimum macOS version the native binary requires")
	errorLimit := fs.Int("error-limit", 1, "maximum number of diagnostics to print, 0 for no limit")
	arenaDebug := fs.Bool("arena-debug", false, "print arena allocations to stdout")
	arenaStack := fs.Int("arena-stack", 0, "arena inline stack buffer size, 0 for the default")
	arenaMin := fs.Int("arena-min", 0, "arena min overflow page size, 0 for the default")
	arenaMax := fs.Int("arena-max", 0, "arena max overflow page size, 0 for the default")
	var tags stringList
	fs.Var(&tags, "tag", "define a compile-time tag that #if tag.NAME tests (repeatable)")
	var includeArgs stringList
	fs.Var(&includeArgs, "I", "add include path (repeatable)")
	var link linkList
	fs.Var(&link, "link", "extra linker flags, LDFLAGS-style (repeatable, whitespace-split)")
	var sanitize sanitizerList
	fs.Var(&sanitize, "sanitize", "enable a sanitizer: all, address, alignment (repeatable)")
	// The include roots decide the module's canonical name, and that name
	// decides which other modules count as its own, so they must be known
	// before the source is read: the stdlib next to the working directory by
	// default, plus a release's <exe>/lib so an installed compiler resolves
	// imports from any working directory.
	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	includes := includeArgs
	if len(includes) == 0 {
		includes = stringList{"lib"}
	}
	if exe, err := os.Executable(); err == nil {
		includes = append(includes, filepath.Join(filepath.Dir(exe), "lib"))
	}
	source := parseSourceArg(fs, nil, includes)
	programArgs := fs.Args()[1:]
	if !run && len(programArgs) > 0 {
		fmt.Fprintf(os.Stderr, "build takes one file; %q has nothing to run\n\n", strings.Join(programArgs, " "))
		flag.Usage()
		os.Exit(1)
	}
	// The given roots, else the stdlib next to the working directory, plus a
	// release's <exe>/lib so an installed compiler resolves imports from any
	// working directory.
	opts := compiler.NewCompileOptsWithDefaults()
	opts.MinimalPrelude = *minimalPrelude
	opts.KeepIR = *keepIR
	opts.EmitObject = *emitObject
	opts.EmitHeaderFile = *emitHeader
	opts.EmitTypeScript = *emitTypeScript
	opts.ErrorTracing = !*noErrtrace
	opts.Tags = tags
	opts.LLVMPasses = compiler.DefaultLLVMPasses
	opts.Output = *output
	opts.IncludePaths = includes
	opts.LinkFlags = link
	opts.Sanitizers = sanitize
	opts.PrintTiming = *timing
	opts.TargetCPU = *cpu
	opts.TargetArch = *arch
	opts.MacOSDeploymentTarget = *macosVersion
	opts.DebugArenaAllocator = *arenaDebug
	opts.ArenaStackBufSize = *arenaStack
	opts.ArenaPageMinSize = *arenaMin
	opts.ArenaPageMaxSize = *arenaMax
	opts.ProjectRoot = filepath.Dir(fs.Arg(0))
	level, err := compiler.ParseOptLevel(*optLevel)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	opts.OptLevel = level
	target, err := gen.ParseTarget(*targetName)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	opts.Target = target

	if run {
		exitCode, _, err := compiler.CompileAndRun(context.Background(), source, opts, false, programArgs...)
		if err != nil {
			fmt.Fprintln(os.Stderr, renderError(err, *errorLimit))
			os.Exit(1)
		}
		os.Exit(exitCode)
	}
	if opts.Output == "" {
		name := filepath.Base(source.FileName)
		opts.Output = name[:len(name)-len(filepath.Ext(name))]
	}
	if err := compiler.Compile(context.Background(), source, opts); err != nil {
		fmt.Fprintln(os.Stderr, renderError(err, *errorLimit))
		os.Exit(1)
	}
}

// stringList collects a repeatable string flag in the order it was given.
type stringList []string

func (l *stringList) String() string {
	return strings.Join(*l, ",")
}

func (l *stringList) Set(value string) error {
	*l = append(*l, value)
	return nil
}

// Extra linker arguments, passed through to the linker as given.
//
// Each occurrence is split on whitespace, LDFLAGS-style, so one
// `-link "-Lvendor/lib -lfoo"` becomes two arguments.
type linkList []string

func (l *linkList) String() string {
	return strings.Join(*l, " ")
}

func (l *linkList) Set(value string) error {
	*l = append(*l, strings.Fields(value)...)
	return nil
}

// The sanitizers to instrument the program with.
//
// Names are validated here against the closed set rather than forwarded to
// LLVM, so a typo is a CLI error instead of a link failure.
type sanitizerList []compiler.Sanitizer

func (l *sanitizerList) String() string {
	names := make([]string, 0, len(*l))
	for _, s := range *l {
		names = append(names, string(s))
	}
	return strings.Join(names, ",")
}

func (l *sanitizerList) Set(value string) error {
	switch value {
	case "all":
		*l = append(*l, compiler.SanitizerAddress, compiler.SanitizerAlignment)
	case string(compiler.SanitizerAddress):
		*l = append(*l, compiler.SanitizerAddress)
	case string(compiler.SanitizerAlignment):
		*l = append(*l, compiler.SanitizerAlignment)
	default:
		return fmt.Errorf("unknown sanitizer %q (valid: all, address, alignment)", value)
	}
	return nil
}

// Render compile diagnostics the way the test suites do, other errors as
// they are.
//
// limit caps how many diagnostics print, with a trailing count of the rest,
// so one broken declaration does not bury the terminal. A limit of 0 prints
// every diagnostic.
func renderError(err error, limit int) string {
	var diags base.Diagnostics
	if ok := errorsAs(err, &diags); ok {
		if limit > 0 && len(diags) > limit {
			hidden := len(diags) - limit
			plural := "s"
			if hidden == 1 {
				plural = ""
			}
			return fmt.Sprintf("%s\n... %d more message%s (run with '--error-limit n' to see more)",
				diags[:limit].String(), hidden, plural)
		}
		return diags.String()
	}
	return err.Error()
}

func errorsAs(err error, target *base.Diagnostics) bool {
	diags, ok := err.(base.Diagnostics) //nolint:errorlint // Diagnostics is the concrete error the pipeline returns
	if ok {
		*target = diags
	}
	return ok
}

// dump prints one stage of a compilation of the given file.
//
// It compiles the file the way `build` does and stops at the named stage, so
// what it prints is what a build of the same file works on: macro calls are
// expanded, `#if` is resolved, and every imported module is loaded.
func dump(args []string) {
	fs := flag.NewFlagSet("dump", flag.ExitOnError)
	stage := fs.String("stage", "parse", "stage to dump")
	format := fs.String("format", "tree", "output format")
	minimalPrelude := fs.Bool("minimal-prelude", true, "check against the minimal prelude")
	var includeArgs stringList
	fs.Var(&includeArgs, "I", "add include path (repeatable)")
	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	includes := includeArgs
	if len(includes) == 0 {
		includes = stringList{"lib"}
	}
	if exe, err := os.Executable(); err == nil {
		includes = append(includes, filepath.Join(filepath.Dir(exe), "lib"))
	}
	source := parseSourceArg(fs, nil, includes)
	if fs.NArg() > 1 {
		fmt.Fprintf(os.Stderr, "dump takes one file, got %d arguments\n\n", fs.NArg())
		flag.Usage()
		os.Exit(1)
	}
	switch {
	case *stage == "parse" && *format == "tree":
	case (*stage == "hir" || *stage == "mir") && (*format == "tree" || *format == "metall"):
	default:
		fmt.Fprintf(os.Stderr, "unsupported stage/format: %s/%s\n", *stage, *format)
		os.Exit(1)
	}
	opts := compiler.NewCompileOptsWithDefaults()
	opts.MinimalPrelude = *minimalPrelude
	opts.IncludePaths = includes
	opts.ProjectRoot = filepath.Dir(fs.Arg(0))
	opts.DumpStage = *stage
	opts.DumpFormat = *format
	if err := compiler.Compile(context.Background(), source, opts); err != nil {
		fmt.Fprintln(os.Stderr, renderError(err, 0))
		os.Exit(1)
	}
}

// Read the source file named by the first non-flag argument.
//
// includes are the module roots the module name is derived against, so a
// file reached through an include path carries the same name as when another
// module imports it.
//
// Anything after the file is left in fs.Args() for the caller: `run`
// forwards it to the compiled program, every other command rejects it. Go's
// flag parsing stops at the first non-flag argument, so
// `run -opt fast a.met --demo 5` needs no `--` separator to keep `--demo 5`
// away from the compiler.
func parseSourceArg(fs *flag.FlagSet, args []string, includes []string) *base.Source {
	if args != nil {
		if err := fs.Parse(args); err != nil {
			os.Exit(1)
		}
	}
	if fs.NArg() == 0 {
		flag.Usage()
		os.Exit(1)
	}
	fileName := fs.Arg(0)
	src, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read %s: %s\n", fileName, err)
		os.Exit(1)
	}
	moduleName := modules.CanonicalizeModuleName(fileName, filepath.Dir(fileName), includes)
	return base.NewSource(fileName, moduleName, true, []rune(string(src)))
}
