package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flunderpero/metall/metallc/internal/base"
)

// These tests fail when a phase of the compiler is very slow, or when its time
// grows much faster than the program. They do not notice a compiler that gets
// twice as slow. Time is too unsteady for tighter limits.
//
// They need free cores, so `just test-compiler-speed` runs them alone.

func TestCompilerSpeedTinyProgram(t *testing.T) {
	checkTinyProgramSpeed(t, OptLevelNone)
	checkTinyProgramSpeed(t, OptLevelSafe)
	checkTinyProgramSpeed(t, OptLevelFast)
}

func TestCompilerSpeedManyDeclarations(t *testing.T) {
	program := func(n int) string {
		sb := &strings.Builder{}
		sb.WriteString("extern fun getpid() I32\n\nstruct Box<T> {\n    value T\n}\n")
		sb.WriteString("fun Box.get(b Box<T>) T { b.value }\n")
		for i := range n {
			fmt.Fprintf(sb, "struct S%d {\n    a Int\n}\n", i)
			fmt.Fprintf(sb, "fun f%d(x Int) Int { Box(S%d(x %% 1000 + %d)).get().a }\n", i, i, i)
		}
		// LLVM would compute the whole program if it knew the first value.
		sb.WriteString("fun main() void {\n    let pid = unsafe getpid()\n    mut t = pid.to_int()\n")
		for i := range n {
			fmt.Fprintf(sb, "    t = f%d(t)\n", i)
		}
		sb.WriteString("    DebugIntern.print_int(t)\n}\n")
		return sb.String()
	}
	checkSpeed(t, OptLevelNone, program, 500)
	checkSpeed(t, OptLevelSafe, program, 500)
	checkSpeed(t, OptLevelFast, program, 500)
}

func TestCompilerSpeedOneLargeFunction(t *testing.T) {
	program := func(n int) string {
		sb := &strings.Builder{}
		sb.WriteString("fun work(@a Arena) Int {\n    mut t = 1\n")
		for i := range n {
			fmt.Fprintf(sb, "    let s%d = @a.slice.<Int>(4, t)\n", i)
			fmt.Fprintf(sb, "    if t %% %d == 0 {\n", i+2)
			fmt.Fprintf(sb, "        t = s%d[1] + %d\n", i, i)
			sb.WriteString("    } else {\n        t = t * 3 % 1000\n    }\n")
		}
		sb.WriteString("    t\n}\n")
		sb.WriteString("fun main() void {\n    let @a = Arena()\n    DebugIntern.print_int(work(@a))\n}\n")
		return sb.String()
	}
	checkSpeed(t, OptLevelNone, program, 100)
	checkSpeed(t, OptLevelSafe, program, 100)
	checkSpeed(t, OptLevelFast, program, 100)
}

func TestCompilerSpeedClosuresSharingOneArena(t *testing.T) {
	program := func(n int) string {
		sb := &strings.Builder{}
		sb.WriteString("use std.test\n\nfun main() void {\n    let @a = Arena()\n")
		sb.WriteString("    mut s = test.Suite.new(\"speed\", @a)\n")
		for i := range n {
			fmt.Fprintf(sb, "    s.test(\"t%d\", fun[@a]() !void {\n", i)
			fmt.Fprintf(sb, "        let x = @a.slice.<Int>(4, %d)\n", i)
			fmt.Fprintf(sb, "        try test.eq(%d, x[0])\n    })\n", i)
		}
		sb.WriteString("    _ = s.run()\n}\n")
		return sb.String()
	}
	checkSpeed(t, OptLevelNone, program, 25)
	checkSpeed(t, OptLevelSafe, program, 25)
	checkSpeed(t, OptLevelFast, program, 25)
}

// Every request allocates objects in the arena of the client and links them to
// the ones of all requests before it, like `http.Client` does.
func TestCompilerSpeedRequestsOfOneClient(t *testing.T) {
	program := func(n int) string {
		sb := &strings.Builder{}
		sb.WriteString("struct Node {\n    next &Node\n}\n")
		sb.WriteString("struct Client {\n    node &Node\n    @a Arena\n}\n")
		sb.WriteString("fun Client.get(c &mut Client) void {\n    mut node = c.node\n")
		sb.WriteString("    for _ in 0..3 {\n        node = node.next\n    }\n")
		for range 60 {
			sb.WriteString("    node = c.@a.new(Node(node))\n")
		}
		sb.WriteString("    c.node = node\n}\n")
		sb.WriteString("fun use_client(node &Node, @a Arena) void {\n    mut c = Client(node, @a)\n")
		for range n {
			sb.WriteString("    c.get()\n")
		}
		sb.WriteString("}\nfun main() void {\n}\n")
		return sb.String()
	}
	checkSpeed(t, OptLevelNone, program, 4)
	checkSpeed(t, OptLevelSafe, program, 4)
	checkSpeed(t, OptLevelFast, program, 4)
}

type speed struct {
	phases map[string]time.Duration
	irKB   int
}

// checkTinyProgramSpeed checks what every program pays, however small it is.
// An Apple M3 Max needs a quarter of the limits or less.
func checkTinyProgramSpeed(t *testing.T, opt OptLevel) {
	t.Helper()
	assert := base.NewAssert(t)
	const ms = time.Millisecond
	got := measureSpeed(t, opt, "fun main() void {\n}\n")
	report := &strings.Builder{}
	fmt.Fprintf(report, "tiny program at opt %s, IR %d KB\n", opt, got.irKB)
	var frontEnd, total time.Duration
	for _, phase := range speedPhases() {
		fmt.Fprintf(report, "%-10s %10s\n", phase, got.phases[phase].Round(ms/10))
		if phase != "object" && phase != "link" {
			frontEnd += got.phases[phase]
		}
		total += got.phases[phase]
	}
	fmt.Fprintf(report, "%-10s %10s\n", "total", total.Round(ms/10))
	t.Log(report.String())
	assert.Less(frontEnd, 100*ms, "all phases before LLVM")
	assert.Less(got.phases["object"], 500*ms, "object")
	assert.Less(got.phases["link"], 500*ms, "link")
}

// checkSpeed compiles the program at size n and at four times that size.
func checkSpeed(t *testing.T, opt OptLevel, program func(n int) string, n int) {
	t.Helper()
	assert := base.NewAssert(t)
	const ms = time.Millisecond
	small := measureSpeed(t, opt, program(n))
	large := measureSpeed(t, opt, program(4*n))

	report := &strings.Builder{}
	fmt.Fprintf(report, "opt %s\n%-10s %10s %10s %8s\n", opt, "phase",
		fmt.Sprintf("n=%d", n), fmt.Sprintf("n=%d", 4*n), "growth")
	var smallTotal, largeTotal time.Duration
	for _, phase := range speedPhases() {
		smallTotal += small.phases[phase]
		largeTotal += large.phases[phase]
		fmt.Fprintf(report, "%-10s %10s %10s %8.1f\n", phase,
			small.phases[phase].Round(ms/10), large.phases[phase].Round(ms/10),
			float64(large.phases[phase])/float64(small.phases[phase]))
	}
	fmt.Fprintf(report, "%-10s %10s %10s %8.1f\n", "total",
		smallTotal.Round(ms/10), largeTotal.Round(ms/10), float64(largeTotal)/float64(smallTotal))
	irGrowth := float64(large.irKB) / float64(small.irKB)
	fmt.Fprintf(report, "%-10s %7d KB %7d KB %8.1f\n", "IR", small.irKB, large.irKB, irGrowth)
	t.Log(report.String())

	// An Apple M3 Max needs less than a third of these limits, and mostly about
	// a tenth. So a phase that reaches its limit is far too slow, even on a
	// small virtual machine.
	assert.Less(large.phases["lex"], 250*ms, "lex")
	assert.Less(large.phases["parse"], 250*ms, "parse")
	assert.Less(large.phases["modules"], 250*ms, "modules")
	assert.Less(large.phases["macros"], 250*ms, "macros")
	assert.Less(large.phases["hir"], 250*ms, "hir")
	assert.Less(large.phases["check"], 250*ms, "check")
	assert.Less(large.phases["mir"], 250*ms, "mir")
	assert.Less(large.phases["lifetime"], 250*ms, "lifetime")
	assert.Less(large.phases["irgen"], 250*ms, "irgen")
	assert.Less(large.phases["object"], 5000*ms, "object")
	assert.Less(large.phases["link"], 500*ms, "link")

	// Linear growth is 4 and quadratic growth is 16. A phase that takes less
	// than 10 ms is too short to judge.
	for _, phase := range speedPhases() {
		if large.phases[phase] > 10*ms {
			assert.Less(large.phases[phase], 8*small.phases[phase], "growth of "+phase)
		}
	}
	assert.Less(irGrowth, 4.5, "growth of the IR")
}

func speedPhases() []string {
	return []string{
		"lex", "parse", "modules", "macros", "hir", "check", "mir", "lifetime", "irgen", "object", "link",
	}
}

// measureSpeed compiles a program twice and keeps the shorter time of each
// phase. Other work on the machine can make a phase slower, but never faster.
func measureSpeed(t *testing.T, opt OptLevel, program string) speed {
	t.Helper()
	if os.Getenv("METALL_TEST_COMPILER_SPEED") == "" {
		t.Skip("skipped: run `just test-compiler-speed`")
	}
	assert := base.NewAssert(t)
	var first, second []phaseTime
	opts := NewCompileOptsWithDefaults()
	opts.ProjectRoot = t.TempDir()
	opts.IncludePaths = []string{"../../../lib"}
	opts.LLVMPasses = DefaultLLVMPasses
	opts.OptLevel = opt
	opts.KeepIR = true
	opts.Output = filepath.Join(opts.ProjectRoot, "speed")
	source := base.NewSource("speed.met", "speed", true, []rune(program))
	opts.phases = &first
	assert.NoError(Compile(t.Context(), source, opts))
	opts.phases = &second
	assert.NoError(Compile(t.Context(), source, opts))
	names := make([]string, 0, len(first))
	phases := map[string]time.Duration{}
	for i := range first {
		names = append(names, first[i].name)
		phases[first[i].name] = min(first[i].duration, second[i].duration)
	}
	assert.Equal(speedPhases(), names)
	ir, err := os.Stat(opts.Output + ".ll")
	assert.NoError(err)
	return speed{phases: phases, irKB: int(ir.Size() / 1024)}
}
