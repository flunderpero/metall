package compiler

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/gen"
)

func TestCompileAndRunHello(t *testing.T) {
	src := "fun main() void {\n    DebugIntern.print_int(123)\n}\n"
	source := base.NewSource("test.met", "test", true, []rune(src))
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.OptLevel = OptLevelNone
	opts.LLVMPasses = DefaultLLVMPasses
	opts.Output = filepath.Join(t.TempDir(), "hello")
	exitCode, output, err := CompileAndRun(t.Context(), source, opts, true)
	if err != nil {
		t.Fatalf("CompileAndRun failed: %s", err)
	}
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0, output:\n%s", exitCode, output)
	}
	if output != "123\n" {
		t.Fatalf("output = %q, want %q", output, "123\n")
	}
}

// The end-to-end cases run with the address sanitizer, but none of them makes a
// mistake. They would also pass if it checked nothing.
func TestAddressSanitizerChecksMetallCode(t *testing.T) {
	src := "use std.ffi.PtrMut\n\n" +
		"extern fun malloc(size Int) PtrMut<Int>\n" +
		"extern fun free(p PtrMut<Int>) void\n\n" +
		"fun main() void {\n" +
		"    let p = unsafe malloc(64)\n" +
		"    unsafe p.write(42)\n" +
		"    unsafe free(p)\n" +
		"    DebugIntern.print_int(unsafe p.read())\n" +
		"}\n"
	source := base.NewSource("test.met", "test", true, []rune(src))
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.OptLevel = OptLevelNone
	opts.LLVMPasses = DefaultLLVMPasses
	opts.IncludePaths = []string{"../../../lib"}
	opts.Sanitizers = []Sanitizer{SanitizerAddress}
	opts.Output = filepath.Join(t.TempDir(), "use_after_free")
	exitCode, output, err := CompileAndRun(t.Context(), source, opts, true)
	if err != nil {
		t.Fatalf("CompileAndRun failed: %s", err)
	}
	if exitCode == 0 || !strings.Contains(output, "heap-use-after-free") {
		t.Fatalf("exit code = %d, want a heap-use-after-free report, output:\n%s", exitCode, output)
	}
}

// Error traces are recorded into std.errors. A program built with no include
// path that holds it still compiles, and its failing main reports the error
// without a trace.
func TestCompileAndRunUntracedWithoutStdErrors(t *testing.T) {
	src := "enum Oops Err = bad\n\n" +
		"fun fail() !Int {\n    Oops.bad\n}\n\n" +
		"fun main() !void {\n    let n = try fail()\n    DebugIntern.print_int(n)\n}\n"
	source := base.NewSource("test.met", "test", true, []rune(src))
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.OptLevel = OptLevelNone
	opts.LLVMPasses = DefaultLLVMPasses
	opts.Output = filepath.Join(t.TempDir(), "untraced")
	exitCode, output, err := CompileAndRun(t.Context(), source, opts, true)
	if err != nil {
		t.Fatalf("CompileAndRun failed: %s", err)
	}
	if exitCode != 1 || output != "failed: test.Oops.bad\n" {
		t.Fatalf("exit code = %d, output = %q, want 1 and %q", exitCode, output, "failed: test.Oops.bad\n")
	}
}

// Every function body a program writes is checked, and what the file is
// called says nothing about it. Only the prelude's own bodies are checked
// where the program reaches them, so a program in a file called prelude.met
// runs, and one with a mistake in it says so.
func TestCompileProgramNamedLikeThePrelude(t *testing.T) {
	newOpts := func(output string) CompileOpts {
		opts := NewCompileOptsWithDefaults()
		opts.MinimalPrelude = true
		opts.OptLevel = OptLevelNone
		opts.LLVMPasses = DefaultLLVMPasses
		opts.Output = output
		return opts
	}
	runnable := "fun main() void {\n    DebugIntern.print_int(123)\n}\n"
	exitCode, output, err := CompileAndRun(
		t.Context(),
		base.NewSource("prelude.met", "prelude", true, []rune(runnable)),
		newOpts(filepath.Join(t.TempDir(), "prelude")),
		true,
	)
	if err != nil {
		t.Fatalf("CompileAndRun failed: %s", err)
	}
	if exitCode != 0 || output != "123\n" {
		t.Fatalf("exit code = %d, output = %q, want 0 and %q", exitCode, output, "123\n")
	}
	mistaken := "fun main() void {\n    let x = nope\n}\n"
	err = Compile(
		t.Context(),
		base.NewSource("prelude.met", "prelude", true, []rune(mistaken)),
		newOpts(filepath.Join(t.TempDir(), "prelude_mistaken")),
	)
	if err == nil || !strings.Contains(err.Error(), "unknown identifier: nope") {
		t.Fatalf("error = %v, want the unknown identifier reported", err)
	}
}

// The program's own arguments follow its path in os.args(), so a game
// started with `run ... game.met --demo 5` sees `--demo 5` and the compiler
// does not.
func TestCompileAndRunForwardsProgramArgs(t *testing.T) {
	src := "use std.io\nuse std.os\n\n" +
		"fun main() void {\n" +
		"    let args = os.args()\n" +
		"    for arg, i in args {\n" +
		"        if i > 0 {\n" +
		"            io.println(arg)\n" +
		"        }\n" +
		"    }\n" +
		"}\n"
	source := base.NewSource("test.met", "test", true, []rune(src))
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = false
	opts.OptLevel = OptLevelNone
	opts.LLVMPasses = DefaultLLVMPasses
	opts.IncludePaths = []string{"../../../lib"}
	opts.Output = filepath.Join(t.TempDir(), "args")
	exitCode, output, err := CompileAndRun(t.Context(), source, opts, true, "--demo", "5")
	if err != nil {
		t.Fatalf("CompileAndRun failed: %s", err)
	}
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0, output:\n%s", exitCode, output)
	}
	if output != "--demo\n5\n" {
		t.Fatalf("output = %q, want %q", output, "--demo\n5\n")
	}
}

// A dumped stage is a stage of the compilation a build runs, not of a shorter
// pipeline of its own. `#if` is resolved and macro calls are expanded before
// anything is lowered, so a dump of the HIR shows only the branch that holds.
func TestCompileDumpsAStageOfTheSameCompilation(t *testing.T) {
	src := "#if os.wasm\nfun only_on_wasm() void {\n}\n#end\n\nfun main() void {\n}\n"
	source := base.NewSource("test.met", "test", true, []rune(src))
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.IncludePaths = []string{"../../../lib"}
	opts.DumpStage = "hir"
	opts.DumpFormat = "tree"

	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = write
	compileErr := Compile(t.Context(), source, opts)
	os.Stdout = stdout
	if err := write.Close(); err != nil {
		t.Fatal(err)
	}
	printed, err := io.ReadAll(read)
	if err != nil {
		t.Fatal(err)
	}
	if compileErr != nil {
		t.Fatalf("Compile failed: %s", compileErr)
	}
	if !strings.Contains(string(printed), `Fun(name="main")`) {
		t.Fatalf("the dumped HIR is missing main:\n%s", printed)
	}
	if strings.Contains(string(printed), "only_on_wasm") {
		t.Fatalf("the dumped HIR kept a branch that does not hold:\n%s", printed)
	}
}

// A build whose output would be the source file says so and leaves the file
// as it was, instead of writing the executable over the program.
func TestCompileKeepsAnExtensionLessSource(t *testing.T) {
	src := "fun main() void {\n    DebugIntern.print_int(123)\n}\n"
	path := filepath.Join(t.TempDir(), "prog")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.LLVMPasses = DefaultLLVMPasses
	err := Compile(t.Context(), base.NewSource(path, "prog", true, []rune(src)), opts)
	if err == nil || !strings.Contains(err.Error(), "is the source file") {
		t.Fatalf("error = %v, want the output named as the source", err)
	}
	kept, err := os.ReadFile(path)
	if err != nil || string(kept) != src {
		t.Fatalf("source file = %q (%v), want it untouched", kept, err)
	}
}

// A file that no `use` could name is turned down, whatever it holds: its name
// starts with a digit, or holds something other than letters, digits and `_`.
func TestCompileReportsAFileNameThatIsNoModuleName(t *testing.T) {
	src := "fun main() void {\n}\n"
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.LLVMPasses = DefaultLLVMPasses
	opts.Output = filepath.Join(t.TempDir(), "first")
	err := Compile(t.Context(), base.NewSource("1st.met", "1st", true, []rune(src)), opts)
	if err == nil || !strings.Contains(err.Error(), "1st.met cannot be a module: `1st` must start with a letter") {
		t.Fatalf("error = %v, want the digit reported", err)
	}
	err = Compile(t.Context(), base.NewSource("my-prog.met", "my-prog", true, []rune(src)), opts)
	if err == nil || !strings.Contains(err.Error(), "my-prog.met cannot be a module: `my-prog` must start with") {
		t.Fatalf("error = %v, want the dash reported", err)
	}
	err = Compile(t.Context(), base.NewSource("lib/std/1io.met", "std::1io", true, []rune(src)), opts)
	if err == nil || !strings.Contains(err.Error(), "lib/std/1io.met cannot be a module: `1io` must start with") {
		t.Fatalf("error = %v, want the segment reported", err)
	}
}

// A program with no `fun main` is turned down with the file it is missing
// from named.
func TestCompileReportsAProgramWithoutMain(t *testing.T) {
	src := "fun helper() void {\n}\n"
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.LLVMPasses = DefaultLLVMPasses
	opts.Output = filepath.Join(t.TempDir(), "no_main")
	err := Compile(t.Context(), base.NewSource("no_main.met", "no_main", true, []rune(src)), opts)
	if err == nil || !strings.Contains(err.Error(), "no_main.met has no `fun main`") {
		t.Fatalf("error = %v, want the missing main reported", err)
	}
}

// LLVM writes an object file even if it cannot assemble inline assembly. The
// error still fails the build, and no object file is left behind.
func TestCompileReportsAnErrorInInlineAssembly(t *testing.T) {
	src := "use std.asm\n\nfun main() void {\n    _ = unsafe asm.asm(\"foo\", [0 of U64(0)], [])\n}\n"
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.LLVMPasses = DefaultLLVMPasses
	opts.IncludePaths = []string{"../../../lib"}
	opts.EmitObject = true
	opts.Output = filepath.Join(t.TempDir(), "asm.o")
	err := Compile(t.Context(), base.NewSource("asm_error.met", "asm_error", true, []rune(src)), opts)
	if err == nil || !strings.Contains(err.Error(), "instruction mnemonic") {
		t.Fatalf("error = %v, want the unknown instruction reported", err)
	}
	if _, statErr := os.Stat(opts.Output); !os.IsNotExist(statErr) {
		t.Fatalf("the object file still exists: %v", statErr)
	}
}

// PrintTiming reports the whole pipeline, one line per phase that ran.
func TestCompilePrintsPhaseTimes(t *testing.T) {
	src := "fun main() void {\n    DebugIntern.print_int(123)\n}\n"
	source := base.NewSource("test.met", "test", true, []rune(src))
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.OptLevel = OptLevelNone
	opts.LLVMPasses = DefaultLLVMPasses
	opts.PrintTiming = true
	opts.Output = filepath.Join(t.TempDir(), "timed")

	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = write
	compileErr := Compile(t.Context(), source, opts)
	os.Stdout = stdout
	if err := write.Close(); err != nil {
		t.Fatal(err)
	}
	printed, err := io.ReadAll(read)
	if err != nil {
		t.Fatal(err)
	}
	if compileErr != nil {
		t.Fatalf("Compile failed: %s", compileErr)
	}
	for _, want := range []string{
		"compilation time :", "lex", "parse", "modules", "macros",
		"hir", "check", "mir", "lifetime", "irgen", "object", "link",
	} {
		if !strings.Contains(string(printed), want) {
			t.Fatalf("timing output is missing %q:\n%s", want, printed)
		}
	}
}

func TestCompileDefaultCPUs(t *testing.T) {
	assert := base.NewAssert(t)
	assert.Equal("apple-m1", readDefaultCPU("arm64-apple-macosx11.0.0"))
	assert.Equal("neoverse-n1", readDefaultCPU("aarch64-unknown-linux-gnu"))
	assert.Equal("x86-64-v3", readDefaultCPU("x86_64-unknown-linux-gnu"))
	assert.Equal("x86-64-v3", readDefaultCPU("x86_64-apple-macosx11.0.0"))
	assert.Equal("", readDefaultCPU("wasm32-unknown-unknown"))
}

// `native` is the CPU of this machine, so it means nothing for a program that
// is built for another architecture. LLVM would abort the whole process.
func TestCompileReportsNativeCPUForAnotherArchitecture(t *testing.T) {
	assert := base.NewAssert(t)
	src := "fun main() void {\n}\n"
	source := base.NewSource("test.met", "test", true, []rune(src))
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.LLVMPasses = DefaultLLVMPasses
	opts.Output = filepath.Join(t.TempDir(), "native")
	opts.EmitObject = true
	opts.TargetCPU = "native"
	opts.TargetArch = "x86_64"
	if readHostArch() == "x86_64" {
		opts.TargetArch = "aarch64"
	}
	err := Compile(t.Context(), source, opts)
	assert.Error(err, "--cpu native cannot be used with --arch "+opts.TargetArch)
	opts.TargetArch = readHostArch()
	assert.NoError(Compile(t.Context(), source, opts))
	opts.TargetArch = ""
	opts.Target = gen.TargetWasm32
	err = Compile(t.Context(), source, opts)
	assert.Error(err, "--cpu native cannot be used with --target wasm32")
}

func TestCompileWasmWithCPU(t *testing.T) {
	assert := base.NewAssert(t)
	src := "fun main() void {\n}\n"
	source := base.NewSource("test.met", "test", true, []rune(src))
	opts := NewCompileOptsWithDefaults()
	opts.MinimalPrelude = true
	opts.LLVMPasses = DefaultLLVMPasses
	opts.Output = filepath.Join(t.TempDir(), "wasm")
	opts.EmitObject = true
	opts.IncludePaths = []string{filepath.Join("..", "..", "..", "lib")}
	opts.Target = gen.TargetWasm32
	opts.TargetCPU = "bleeding-edge"
	assert.NoError(Compile(t.Context(), source, opts))
	opts.TargetCPU = "apple-m1"
	err := Compile(t.Context(), source, opts)
	assert.Error(err, `unknown --cpu "apple-m1" for wasm32`)
}
