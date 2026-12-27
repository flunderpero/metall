// Package lifetime rejects programs in which a reference can outlive the
// storage it points into.
//
// The analysis runs on MIR, after monomorphization: every callee is a
// concrete function, every implicit operation is an explicit node, and every
// storage access is a Place.
//
// # Storage is a region
//
// A region is one piece of memory with one lifetime:
//
//	let x = 1                -- the slot of x: dies when the block declaring x exits
//	let @a = Arena()         -- the arena's memory: dies when the block creating it exits
//	let g = 42  (module)     -- a global: never dies
//	fun f(p &Int) ...        -- caller storage behind p: outlives the whole body
//	fun f() noescape &T      -- a confined result: dies with the block the call sits in
//	case A &x: ...           -- the arm: a by-reference binding dies with it
//	fun[n]() Int { n }       -- the struct holding the closure's captures: dies with the frame
//	extern fun c() Ptr<U8>   -- memory a foreign function handed out: nothing is known about it
//
// A function used as a value without captures is a region as well. It is no
// storage and never dies. It is there so that a fun value always points at
// something that says which function it is.
//
// A struct is told apart by field. Its PARTS are its fields, through the
// structs it holds by value, and each part of a local is a region of its own.
// The parts die together and differ only in what they reach.
//
//	let p = Pair(&x, &y)     -- two regions: `p.a` and `p.b`
//	let w = Wrap(p, &z)      -- three: `w.p.a`, `w.p.b` and `w.s`
//
// An arena hands out storage like a block declares locals: what one
// expression allocates is storage of its own, told apart by field, and it
// dies with the arena. An expression in a loop allocates the same storage
// every iteration, as a local declared there is the same slot.
//
//	let p = @a.new(Pair(&x, &y))    -- two regions: `p.a` and `p.b`
//	let q = @a.new(Pair(&x, &y))    -- two more, apart from p's
//
// A union and an array are one region each, whatever they hold.
//
// # Reach
//
// The REACH of a value is the set of regions it may point at directly. The
// reach of a REGION is where a value read out of it may point, which is the
// same question asked of storage instead of a value. A value's is computed
// from the expression and thrown away. A region's is kept and only grows, and
// it is what the two rules below read and write.
//
//	&x                     {slot of x}                (every part of x)
//	&x.f                   {slot of x.f}              (the parts of x that f holds)
//	&arr[i]                {slot of arr}              (an array is one region)
//	x.f                    reach(slot of x.f)
//	p.*, p.f, s[i]         reach(reach(p))            (a slice is a pointer to its backing)
//	arr[lo..hi]            {slot of arr}              (slicing an array borrows the array)
//	Foo(a, b)              reach(a) and reach(b)      (a struct value keeps one set per part)
//	U(v), [a, b]           reach(v), reach(a) | reach(b)
//	@a.new(v)              {what it allocated}        and its reach grows by reach(v)
//	@a.arena()             {the sub-arena}            (allocated in @a, and an arena of its own)
//	fun[c]() { .. }        {env}                      and reach(env) grows by reach(c)
//	42, x.len, an Int      {}                         (a value whose type cannot hold a pointer reaches nothing)
//
// # Two rules decide everything
//
// STORE: `dst = v` requires every region in reach(v) to outlive every region
// the destination lives in. Then the destination's reach grows by reach(v).
// A struct is stored part by part.
//
//	mut y = &x
//	{
//	    let z = 1
//	    y = &z             -- the slot of z dies before the slot of y: rejected
//	}
//
// LEAVE: a block's value must not reach a region that dies with the block,
// and a returned value must reach only regions that outlive the body.
//
//	fun f() &Int {
//	    let x = 1
//	    &x                 -- the slot of x dies with the body: rejected
//	}
//
// Checking the direct reach is enough because every store was checked: what
// a region reaches outlives the region.
//
// Memory a foreign function handed out is outside both rules. Nothing says
// when it dies or who else holds it. So a store into it is neither checked
// nor followed, and a pointer to it may go anywhere. The `unsafe` at the
// foreign call answers for it.
//
//	let page = unsafe malloc(64)    -- may hold a pointer to any local
//
// # Order does not matter
//
// Reach only grows, so a body is walked until nothing changes. There are no
// forks at `if`, no joins, no loop states. A slot that held a long-lived
// value and later a short-lived one counts as holding both.
//
// # Calls
//
// A function's effects are read off its solved graph and said in SLOTS: slot
// i at depth d is what argument i points at after d dereferences. A call site
// binds the slots to the arguments' reach and replays them.
//
//	fun set(a &mut &Int, b &Int) void { a.* = b }    -- slot {0,0} receives slot {1,0}
//	set(&mut y, &z)                                  -- so reach(slot of y) grows by {slot of z}
//
// Slots are why effects need no vocabulary of their own: {i,d} is a piece of
// storage the caller can name, and everything the caller then does with it is
// the ordinary store rule. All functions are solved together until their
// effects stop growing.
//
// A slot names a struct one part at a time as well, on either side of the
// first reference: a part of the argument itself, and a part of the struct
// that one points at. Any deeper, a struct is one piece.
//
//	fun first(p Pair) &Int { p.a }           -- returns part `a` of argument 0
//	fun name(f &Foo) Str { f.name }          -- returns what `name` of the Foo behind argument 0 holds
//	fun pair(a &Int, b &Int) Pair { .. }     -- part `a` of the result is {0,0}, part `b` is {1,0}
//
// In an arena a slot names, a slot can also name what one expression of the
// body allocated there. The call site makes storage of its own for it, as it
// would for its own allocation, and it dies with the arena passed in.
//
//	fun make(@a Arena) &mut Pair { @a.new(..) }   -- returns what `@a.new` allocated in {0,0}
//	let p = make(@a)                              -- storage this call allocated in @a
//
// A function handing on what its callee allocated names it by the same
// expression. However deep or recursive the calls, the names are the
// program's allocating expressions, so the effects settle.
//
// A chain link stands for everything at its depth, so a store from one link
// into the link before it says nothing new inside the body. It is recorded
// when it happens, because the caller may tell those things apart.
//
//	fun link(o &mut Obj) void { o.pair.long.back = o.pair.short.back }
//
// # Fun values
//
// A closure is a struct holding the captures and a function whose first
// parameter is a reference to that struct. The body is a function like any
// other, and the struct is an argument like any other.
//
//	fun[&mut cell, r]() void { cell.* = r }   -- stores field `r` of the struct into what field `cell` points at
//
// The struct says which closure it belongs to. A function that captured
// nothing has no struct, so it is a region of its own that says which
// function it is. A fun value points at one of the two.
//
//	let keep = fun[&mut cell](s &Int) void { cell.* = s }   -- {the struct of this closure}
//	let twice = double                                      -- {the function `double`}
//
// So a call through a fun value is a call to every function the value may
// point at, with the struct as the first argument. Each one replays its
// effects like a call by name, and the two rules decide.
//
//	keep(&z)              -- reach(slot of cell) grows by {slot of z}: STORE
//
// The whole program is compiled at once, so every function that can arrive at
// a call is known. A fun type says nothing about lifetimes, and no call
// assumes what a function of its type might do.
//
// The literal replays what the body does among its captures, with the struct
// as the only argument. That stands for the calls nobody sees: foreign code
// may hold the fun value and call it.
//
// A function with no body is foreign, and nothing is known about what it
// does. A call to it stores nothing, and what it hands back is memory nothing
// is known about. The `unsafe` at the call answers for what the function
// really does with its arguments.
//
//	extern fun keep(dst &mut &Int, src &Int) void
//	unsafe keep(&mut y, &z)       -- reach(slot of y) stays as it was
//
// # A function that is handed a function
//
// A function is solved once for every set of functions that a call hands it
// as values. In the graph for one closure, the struct of that closure is
// caller storage like everything else an argument points at. It is told apart
// by capture, and it says which closure it belongs to.
//
//	fun each(names []Str, f fun(&Str) void) void { .. f(&names[i]) .. }
//	each(names, fun[&mut last](n &Str) void { last.* = n })
//
// In the graph of `each` for this closure, `f(&names[i])` is a call to the
// closure. It stores an element of `names` into what `last` points at. That
// is an effect of `each` like any other, and the call of `each` replays it.
// A closure that only reads gets a graph of its own, in which `each` stores
// nothing.
//
// The functions are found in the arguments of the call: every region that
// says a function, as deep as a slot can name. Only a function that can end
// up calling a fun value is solved more than once. Every other function
// passes a fun value on or stores it, which is the same whatever the value
// is.
//
// A function that no call hands a function has only the graph for none. A
// call through its fun parameter calls nothing there, so it is judged with
// the functions that the program really brings and with no others.
//
//	fun with_temp(f fun(&Int) void) void {
//	    let tmp = 42
//	    f(&tmp)           -- rejected in the graph for a closure that keeps its argument
//	}
//
// # `noescape`
//
// `noescape` on a parameter is a promise of the function that declares it:
// nothing of the argument gets into the result or into another argument. It
// is checked on the body of that function. What a fun value captured counts
// as part of the argument it came in with.
//
//	fun leak(x noescape &Int) &Int { x }                         -- rejected
//	fun call(f noescape fun() &Int) &Int { f() }                 -- rejected for an `f` that hands back a capture
//
// A store into what the parameter itself reaches is no escape. The caller
// replays it like any other effect.
//
//	fun(dst noescape &mut Box, src &Int) void { dst.r = src }    -- fine
//
// # `nostore`
//
// `nostore` on a parameter is the promise the other way round: nothing that
// came in through another argument gets into what the argument reaches. It is
// checked on the body of that function as well. What a closure captured came
// in through its captures, and what the body allocates in an arena came in
// through that arena.
//
//	fun set(dst nostore &mut Box, src &Int) void { dst.r = src }                    -- rejected
//	fun fill(dst nostore &mut Buf, @a Arena) void { dst.bytes = @a.slice(4, 0) }    -- rejected
//	fun[&mut mine](c nostore &mut Counter) void { c.hits = mine }                   -- rejected
//
// What the argument holds itself stays its own business. Its references may
// trade places, and it may grow in an arena it holds itself. A value that
// points at no storage of a caller is no flow at all.
//
//	fun swap(p nostore &mut Pair) void { p.a = p.b }                      -- fine
//	fun grow(w nostore &mut Writer) void { w.bytes = w.@a.slice(4, 0) }   -- fine
//	fun count(c nostore &mut Counter) void { c.n = 1 }                    -- fine
//
// `nostore` on a result binds the caller, like `noescape` on a result does.
// The result is `noescape` as well, so it stays in the block of the call, and
// there the caller stores nothing through it that the object it points at
// does not hold already. The body of the function is not checked for it.
//
//	fun get(c Cell) noescape nostore &mut Holder
//	get(c).value = &local            -- rejected
//	get(c).value = get(c).other      -- fine
//
// The object may grow. Memory is its own when the allocation goes through the
// result as well.
//
//	get(c).item = get(c).@a.new(Item(..))    -- fine
//	get(c).item = @a.new(Item(..))           -- the caller's own handle: rejected
//
// # Raw pointers
//
// A reference says which field it points at. A raw pointer does not: it can
// be moved to the field beside it, and cast to a struct with other fields. So
// storage a raw pointer was made into is one piece from then on, whichever
// part the pointer was made from.
//
//	let raw = ffi.ref_ptr(&pair.a)     -- {pair.a, pair.b}, and `pair.a` reads both from now on
//
// A function that makes one into caller storage says so in its effects, and
// the call makes that storage one piece for the caller.
//
//	fun beside(q &&Int) &Int { ffi.ref_ptr(q).offset(1).read() }
//	beside(&pair.a)                    -- `pair` is one piece from here on
//
// The captures of a closure stay apart, like two locals do.
//
// # Diagnostics
//
// A region remembers the first `&` that borrowed it, and every entry of a
// reach remembers the step that put it there. A report blames the borrow and
// narrates the steps to the escape. A function's effects keep the steps of
// each store as well, so a report at a call narrates what happened inside
// the function, down to the line that stored.
//
// # Beyond escapes
//
// A `noescape` result is a borrowed view of an object. The reference dies
// with the block the call sits in, and what is read through it may be stored
// back into the object it points at and nowhere else.
//
//	let s = names.as_slice()
//	s[0] = s[1]          -- back into the list: fine
//	keep = s[1]          -- out of the list: rejected
//
// Union tag stability is the one rule here that is not about storage
// outliving a reference. A `case A &mut x` binding reads the matched storage
// AS the variant the arm selected, so the tag has to stay put while the
// binding is live. Mutating the payload through the binding keeps the tag and
// is legal. A write that changes which type lives at that address is not:
//
//	match &mut u {
//	    case A &mut x: {
//	        u = U(B(2))   -- rejected here
//	        x.v           -- would read B's bytes as an A
//	    }
//	}
//
// The walk keeps the by-reference bindings live at each point, and every
// whole-union write, from a store or a call, is checked against them where it
// happens. That the binding must not outlive its arm is the other half, and it
// is an ordinary lifetime fact: the binding borrows the arm, so the leave and
// store rules report it.
package lifetime

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/mir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// The five escape channels, spelled as the diagnostic prints them.
const (
	escBlockResult = "via block result"
	escReturn      = "via return"
	escMutation    = "via mutation of outer variable"
	escDeref       = "via deref assignment"
	escArena       = "via arena allocation"
)

// How many dereference steps of caller storage a chain names one by one.
//
// The last region points at itself, so it stands for its own depth and every
// depth beyond. That is what makes a recursive body settle: one walking a
// link deeper each round would otherwise name a new slot forever. Binding
// that last slot reads everything beyond it (boundLink), so no value is unsound
// and a larger one only names more depths apart.
const maxDepth = 8

// Check every function of the program and return the diagnostics.
//
// Only a report needs the steps a value took, and nearly every program has
// nothing to report. So the first run records no steps. When it finds a
// mistake, a second run records them and makes the reports.
func Analyze(prog *mir.Program) base.Diagnostics {
	if len(analyze(prog, false)) == 0 {
		return nil
	}
	diags := analyze(prog, true)
	if len(diags) == 0 {
		panic(base.Errorf("lifetime: the run that records steps found no mistake, the one before it did"))
	}
	return diags
}

func analyze(prog *mir.Program, trace bool) base.Diagnostics {
	a := &analysis{
		trace:       trace,
		graphs:      map[graphKey]*graph{},
		order:       nil,
		reported:    map[reportKey]bool{},
		diags:       nil,
		allocations: map[mir.Expr]*allocation{},
		globalFuns:  nil,
		runsFuns:    map[*mir.Fun]bool{},
		captured:    map[*types.Type]bool{},
	}
	for _, f := range slices.Concat(prog.Funs, prog.Abstract) {
		if env := captures(f); env != nil {
			a.captured[env] = true
		}
	}
	if prog.ConstInit != nil {
		a.instance(prog.ConstInit, nil)
	}
	for _, f := range prog.Funs {
		a.instance(f, nil)
	}
	// A generic function nothing instantiated has only its pseudo-instance,
	// which is analyzed exactly like a real one.
	for _, f := range prog.Abstract {
		a.instance(f, nil)
	}
	a.findRunners()
	a.solve()
	// While functions are solved, a call may hand over fewer functions than it
	// does in the end. The graph made for them stands for no call of the
	// program, so only the graphs that a reported one calls are reported.
	for again := true; again; {
		again = false
		for _, g := range a.order {
			if g.report || (g.handed != nil && !g.called) {
				continue
			}
			g.report, again = true, true
			g.walkBody()
			g.verifyReach()
			g.checkFlows()
			g.checkMoves()
		}
	}
	return a.diags
}

// The program-wide state: the graphs of every function and the diagnostics.
//
// No region is shared between graphs. What one function knows about another
// is that function's effects and nothing else.
type analysis struct {
	// Whether every value carries the steps it took.
	trace bool
	// A function has one graph for every set of functions that a call hands
	// it as values. The graph for none is the one every function has.
	graphs map[graphKey]*graph
	// Every graph in the order it was made. They are solved and reported in
	// that order.
	order []*graph
	// Dropping a repeat of one message at one span is what turns one escape
	// in a generic body into one diagnostic across its instances.
	reported map[reportKey]bool
	diags    base.Diagnostics
	// Every expression met so far that allocates in an arena.
	allocations map[mir.Expr]*allocation
	// The functions that the module-level lets hold as values. The lets are
	// one region in every graph, so this is how a function stored there by
	// one graph reaches a call in another.
	globalFuns []*mir.Fun
	// The functions that can end up calling a fun value (findRunners). Only
	// they do something else for another function handed in.
	runsFuns map[*mir.Fun]bool
	// The structs that hold the captures of a closure.
	captured map[*types.Type]bool
}

// Find every function that can end up calling a fun value: its body calls
// one, or it calls a function or makes a closure that can.
//
// Every other function only passes a fun value on or stores it. That is the
// same for any function the value may be, so one graph answers every call.
//
//	fun each(l &List, f fun(&Str) void) void { .. f(item) .. }   -- calls `f`
//	fun push(l &mut List, f fun(&Str) void) void { .. }          -- stores `f`: one graph
//
// This runs before the first walk, when every function has its one graph.
func (a *analysis) findRunners() {
	callers := map[*mir.Fun][]*mir.Fun{}
	var found []*mir.Fun
	for _, g := range a.order {
		f := g.fun
		mir.WalkExprs(f, func(e mir.Expr) {
			switch e := e.(type) {
			case *mir.CallIndirect:
				if !a.runsFuns[f] {
					a.runsFuns[f] = true
					found = append(found, f)
				}
			case *mir.Call:
				callers[e.Fun] = append(callers[e.Fun], f)
			case *mir.ClosureMake:
				callers[e.Fun] = append(callers[e.Fun], f)
			}
		})
	}
	for len(found) > 0 {
		f := found[len(found)-1]
		found = found[:len(found)-1]
		for _, caller := range callers[f] {
			if !a.runsFuns[caller] {
				a.runsFuns[caller] = true
				found = append(found, caller)
			}
		}
	}
}

// Names one graph: the function, and the functions handed to it as values.
type graphKey struct {
	fun *mir.Fun
	// What handed.key says. Empty when no function is handed in.
	handed string
}

// An expression that allocates in an arena. What it allocated keeps this name
// through every call that hands it on, which is how a caller tells it apart
// from everything else in the arena.
type allocation struct {
	// The order the allocations were met in, which is what slots sort by.
	id int
	// What it allocates.
	t *types.Type
	// The closure whose captures it allocates. Nil for every other
	// allocation.
	fun *mir.Fun
}

// Reports whether the allocation made a sub-arena, which can be allocated in.
//
// Storage that holds a handle has the same type. No handle points at it, so
// nothing is ever allocated there.
//
//	let @sub = @a.arena()      -- a sub-arena
//	let h = @a.new(@b)         -- storage that holds a handle
func (a *allocation) isArena() bool {
	_, is := a.t.Kind.(types.AllocatorType)
	return is
}

type reportKey struct {
	span    base.Span
	message string
}

// Solve every function together until no effects grow any more. Reach and
// effects only grow, so the order in which functions are walked changes how
// many walks it takes and never the answer. One thing is taken back: a store
// of the struct holding a closure's captures, when a later walk finds that
// the struct dies earlier (reachClosureMake).
//
// A walk that comes to a call of a function nobody has walked yet solves that
// function first (settle). So the effects of a callee are complete when its
// caller reads them, unless the two call each other. Then the callee
// contributes its effects so far, empty at first, and the caller is walked
// again when they grow.
//
//	fun pick(s []Int, t []Int, n Int) []Int { if n <= 0 { t } else { pick(t, s, n - 1) } }
//	-- walk 1: returns t's storage. walk 2: the self call swaps, returns both. stable
func (a *analysis) solve() {
	for again := true; again; {
		again = false
		for i := 0; i < len(a.order); i++ { //nolint:intrange // a walk appends the graphs it makes
			if g := a.order[i]; g.stale {
				g.settle()
				again = true
			}
		}
	}
}

// Walk one function until its reach is stable, and have everyone who calls it
// walked again if its effects grew.
func (g *graph) settle() {
	g.stale, g.walking = false, true
	for g.changed = true; g.changed; {
		g.changed = false
		g.walkBody()
	}
	g.walking = false
	if g.extractEffects() {
		for caller := range g.callers {
			caller.stale = true
		}
	}
}

// One piece of storage with one lifetime.
type Region struct {
	// The position in graph.all.
	index int
	kind  regionKind
	// The Scope block the region dies with. Nil means it outlives every block
	// of the function: caller storage, globals, unknown memory.
	scope *mir.Block
	// The slot a call site names caller storage by (kindCaller).
	at slot
	// The caller storage that the slot names without its allocation, and the
	// links before and after that one in its chain (kindCaller).
	link, prev, next *Region
	// The first region with the same slot, when this is not the first. What
	// two calls of one function allocated in an arena of the caller is apart
	// in the body, and the caller has one name for it.
	first *Region
	// The fields that lead to this region from the storage it is one part of,
	// outermost first. Empty for storage a field read does not pick apart,
	// which a struct becomes once a raw pointer is made into it.
	path []fieldStep
	// Every part of that storage, this one included. Nil for a region that is
	// not a part of anything.
	whole []*Region
	// Where a value read out of this storage may point.
	reach *Regions
	// The first `&` that borrowed the region. Reports blame it.
	anchor *base.Span
	// Whether a capture bounds the lifetime of a closure's captures (kindEnv).
	// They live as long as the frame or the loop iteration otherwise.
	bounded bool
	// Whether the env (kindEnv) belongs to the closure an f-string was lowered
	// to. A report then speaks of the f-string, which is what was written.
	fstring bool
	// What the `noescape` result points at (kindConfined, kindConfinedRead).
	// The two regions of one result share the set.
	object *Regions
	// Whether the `noescape` result is `nostore` as well (kindConfined,
	// kindConfinedRead). A store through it takes nothing from outside its
	// object.
	nostore bool
	// The `nostore` results that the arena handle was read through when this
	// storage was allocated. Each of them travels with every reference to the
	// storage that the allocation hands out. Nil for storage that no
	// allocation made.
	through *Regions
	// This flag is set once a report says that a pointer at the region
	// outlives it. A check that finds the same pointer later stays silent.
	escaped bool
	// The function that a fun value pointing here calls. Storage that holds
	// the captures of a closure says so, and a function that captured nothing
	// is a region of its own (kindFun). Nil for all other storage.
	fun *mir.Fun
}

type regionKind uint8

const (
	kindSlot         regionKind = 1  // a local's slot
	kindTemp         regionKind = 2  // an array value only a subslice ever names
	kindArena        regionKind = 3  // an arena, which its handle points at
	kindAlloc        regionKind = 4  // what one expression allocated in an arena
	kindEnv          regionKind = 5  // the struct holding a closure's captures
	kindConfined     regionKind = 6  // a `noescape` call result
	kindConfinedRead regionKind = 7  // what was read through a `noescape` call result
	kindArm          regionKind = 8  // the arm a by-reference match binding lives in
	kindCaller       regionKind = 9  // caller storage behind a parameter
	kindGlobal       regionKind = 10 // a module-level let
	kindUnknown      regionKind = 11 // memory a foreign function handed out
	kindFun          regionKind = 12 // a function that captured nothing, as a value
)

func (g *graph) newRegion(kind regionKind, scope *mir.Block) *Region {
	r := &Region{
		index: len(g.all), kind: kind, scope: scope,
		at:   slot{index: -1, part: 0, behind: 0, depth: 0, alloc: nil, allocPart: 0, fun: nil},
		link: nil, prev: nil, next: nil, first: nil,
		path: nil, whole: nil, reach: g.none(), anchor: nil, bounded: false, fstring: false,
		object: nil, nostore: false, through: nil, escaped: false, fun: nil,
	}
	g.all = append(g.all, r)
	if scope != nil {
		g.scoped.put(r, nil)
	}
	if kind == kindCaller || kind == kindFun {
		g.nameable.put(r, nil)
	}
	return r
}

// Make the storage of one value: a region per part, each knowing the fields
// that lead to it and the parts beside it.
//
//	let p = Pair(&x, &y)     -- two regions, one for `p.a` and one for `p.b`
//	let n = 1                -- one region
func (g *graph) newParts(kind regionKind, of []part, scope *mir.Block) []*Region {
	out := make([]*Region, len(of))
	for j, p := range of {
		out[j] = g.newRegion(kind, scope)
		out[j].path, out[j].whole = p.path, out
		if len(p.path) > 0 {
			g.fields.put(out[j], nil)
		}
	}
	return out
}

// Reports whether region x lives at least as long as region r.
//
// An unscoped region outlives everything. Among scoped ones the block tree
// decides: an enclosing block dies later.
func (g *graph) outlives(x, r *Region) bool {
	if x.scope == nil {
		return true
	}
	if r.scope == nil {
		return false
	}
	return g.encloses(x.scope, r.scope)
}

// Reports whether outer is inner or one of its enclosing Scope blocks.
//
// The function body encloses every block and has no parent, which is what
// ends the walk.
func (g *graph) encloses(outer, inner *mir.Block) bool {
	for b := inner; b != nil; b = g.parent[b] {
		if b == outer {
			return true
		}
	}
	return false
}

// One step of a value's journey, linked to the steps before it. The list is
// persistent and shared, so a step IS the whole history up to that point.
type Hop struct {
	prev *Hop
	span base.Span
	what string
	// Another history that goes here. A hop that stands for one has no text of
	// its own, and a trace prints the steps of that history in its place. It
	// is the steps a value took inside a called function, up to the store that
	// function made.
	//
	//	set(&mut y, &z)      -- inside: "stored into `a` here", on the line in `set`
	inside *Hop
}

// What a value may point at, one set per part of its type.
//
// A single set is a value nobody told apart: it stands for every part. No set
// at all is a value that points at nothing.
//
//	Pair(&x, &y)       [{slot of x}, {slot of y}]
//	&x                 [{slot of x}]
//	make_pair()        [what an unknown body may hand back]   every part may point there
type Reach []*Regions

// Everything the value may point at, whichever part holds it.
func (v Reach) all() *Regions {
	if len(v) == 0 {
		return nil
	}
	out := v[0]
	for _, part := range v[1:] {
		out = out.union(part)
	}
	return out
}

// What part j of the value may point at.
func (v Reach) part(j int) *Regions {
	if len(v) > 1 {
		return v[j]
	}
	return v.all()
}

func (v Reach) union(other Reach) Reach {
	out := make(Reach, max(len(v), len(other)))
	for j := range out {
		out[j] = v.part(j).union(other.part(j))
	}
	return out
}

// One function's graph: its regions and, while walking, the innermost open
// Scope block.
type graph struct {
	*analysis
	fun *mir.Fun
	// Every region of this graph.
	all []*Region
	// The regions a block owns, the ones a caller can name, the ones of those
	// that share their slot with an earlier one, and the ones that are a field
	// of a struct.
	scoped, nameable, repeated, fields *Regions
	// The first region of every slot that names an allocation.
	firstAt map[slot]*Region
	// Everyone who calls this function.
	callers map[*graph]bool
	// Whether the function has to be walked, because it never was or because
	// the effects of something it calls grew.
	stale bool
	// Whether it is being walked right now.
	walking bool
	// Whether a graph that was reported calls this one.
	called bool
	// The functions that a call hands to this graph as values. Nil in the graph
	// that every function has, the one for no function handed in. The capture
	// struct of function n is caller storage, named like one more parameter:
	// its index is len(fun.Params)+n.
	handed *handed
	// The capture structs that each region points at from the start, because a
	// function handed in sits at the slot the region points at. The caller
	// handed them over like that, so no store of the body put them there.
	seated map[*Region]*Regions
	// Whether any region of this graph says a function. The arguments of a
	// call bring no function along in a graph that has none.
	funs bool
	// The regions that are known to lead to no function (leadsToFun). It is
	// emptied whenever a region comes to reach more.
	noFun *Regions
	// The regions of this function, each keyed by what it stands for: a MIR
	// node (the arena, env, confined result or temporary that node creates),
	// a switch candidate (its arm), or a function used as a value.
	regions map[any]*Region
	// The slot of every local and the struct of captures every closure literal
	// builds on the frame, one region per part of its type.
	slots map[any][]*Region
	// What each allocation made in each arena, one region per part of what it
	// allocates, apart for every site it happened at.
	allocs map[allocKey][]*Region
	// The two regions no block owns: the module-level lets, and memory a
	// foreign function handed out. Every graph has its own pair.
	global  *Region
	unknown *Region
	// Every region of kindCaller, one chain per slot the body can name, each
	// indexed by depth.
	chains [][]*Region
	// The innermost enclosing Scope block of every Scope block met so far.
	parent map[*mir.Block]*mir.Block
	cur    *mir.Block
	// The block that is one iteration of the innermost loop being walked, and
	// whether the walk is still looking for it. Storage a second iteration
	// writes over dies with that block.
	loop     *mir.Block
	claiming bool
	// The union of every `return` value's reach, for the effects.
	returns Reach
	// Whether the last walk grew some region's reach, the fixpoint flag.
	changed bool
	// Whether this walk reports. Only the last walk over a stable graph does.
	report bool
	// The storage by-reference matches read as one variant at the point being
	// walked, which a whole-union write is checked against.
	open    []openBind
	effects *FunEffects
}

// A function that the arguments of a call bring in as a value, and the
// parameter it comes in under.
//
//	each(names, fun[&mut total](n &Str) void { .. })    -- the closure, under parameter 1
type handedFun struct {
	param int
	fun   *mir.Fun
}

// One place a handed-in function is found at: the slot of the called function
// that is its capture struct.
//
//	fun each(l &List, f fun(&Str) void)    -- {1,0}: what `f` points at is the capture struct
//	fun run(fs &FileSystem)                -- field `read` of {0,1}: what that field points at
type seat struct {
	at slot
	// The position of the function in handed.funs.
	fun int
}

// The functions that the arguments of one call bring in as values.
type handed struct {
	funs  []handedFun
	seats []seat
	// The two lists as text. Two calls with the same text run the same graph.
	key string
	// The call, and the graph it is in. A graph keeps what the first call
	// handed it, so a report can say how its functions got there.
	by *graph
	at mir.Expr
}

// Return the graph of a function for the functions a call hands it as values.
// It is made on first demand. A nil `in` is a call that hands it none.
//
// A function handed in is caller storage like everything else an argument
// points at. Its capture struct is told apart by capture, the way the struct
// behind a reference parameter is told apart by field, and it says which
// function it belongs to. So the body calls it like a closure of its own.
//
//	fun each(l &List, f fun(&Str) void) void { .. f(item) .. }
//	each(names, fun[&mut total](n &Str) void { total.* = n })
//	-- the graph of `each` for this closure: `f` points at a struct with the capture `total`
//
// A function that captured nothing has no struct. It is a region of its own.
func (a *analysis) instance(f *mir.Fun, in *handed) *graph { //nolint:funlen // one graph, built in one linear pass
	key := graphKey{fun: f, handed: ""}
	if in != nil {
		key.handed = in.key
	}
	if made, has := a.graphs[key]; has {
		return made
	}
	g := &graph{
		analysis: a, fun: f, all: nil, scoped: nil, nameable: nil, repeated: nil, fields: nil,
		firstAt: map[slot]*Region{},
		callers: map[*graph]bool{}, stale: true, walking: false, called: false,
		handed: nil, seated: map[*Region]*Regions{}, funs: false, noFun: nil,
		regions: map[any]*Region{}, slots: map[any][]*Region{},
		allocs: map[allocKey][]*Region{},
		global: nil, unknown: nil,
		chains: nil,
		parent: map[*mir.Block]*mir.Block{}, cur: nil, loop: nil, claiming: false,
		returns: nil, changed: false, report: false,
		open: nil, effects: nil,
	}
	g.scoped, g.nameable, g.repeated, g.fields, g.noFun = g.none(), g.none(), g.none(), g.none(), g.none()
	g.global, g.unknown = g.newRegion(kindGlobal, nil), g.newRegion(kindUnknown, nil)
	g.effects = &FunEffects{
		Returns: make([]*Regions, len(parts(f.Return))), Writes: nil,
		Mixed: map[*Region]*Regions{}, Retags: g.none(), Lumps: g.none(), size: 0,
	}
	a.graphs[key] = g
	a.order = append(a.order, g)
	g.global.reach.put(g.global, nil)
	g.unknown.reach.put(g.unknown, nil)
	var holders []*Region
	for i, p := range f.Params {
		if !carries(p.Type) {
			continue
		}
		// An argument is held in the parameter's slot. The first parameter of
		// a closure body is a reference to the struct holding its captures,
		// and it is a parameter like any other.
		held := g.slot(p)
		holders = append(holders, held...)
		for j, pt := range parts(p.Type) {
			if carries(pt.t) {
				held[j].reach = g.callerStorage(i, j, pt.t)
			}
		}
	}
	if in == nil {
		return g
	}
	g.handed = in
	heads := make([]*Regions, len(in.funs))
	for n, h := range in.funs {
		if captures(h.fun) == nil {
			heads[n] = g.just(g.funRegion(h.fun), nil)
			continue
		}
		heads[n] = g.callerStorage(len(f.Params)+n, 0, h.fun.Params[0].Type)
		for r := range heads[n].each() {
			r.fun = h.fun
		}
	}
	g.funs = true
	links := map[slot]*Region{}
	for _, chain := range g.chains {
		for _, r := range chain {
			links[r.at] = r
			holders = append(holders, r)
		}
	}
	// A seat is the slot that the capture struct of a function is to the
	// caller. Whatever points at that slot points at the struct as well.
	for _, s := range in.seats {
		link, has := links[s.at]
		if !has {
			panic(base.Errorf("lifetime: %s has no slot %v for a function handed in", f.Name, s.at))
		}
		for _, r := range holders {
			if !r.reach.has(link) {
				continue
			}
			r.reach.add(heads[s.fun])
			if g.seated[r] == nil {
				g.seated[r] = g.none()
			}
			g.seated[r].add(heads[s.fun])
		}
	}
	return g
}

// The struct holding the captures of a closure body. It is nil for a function
// that captures nothing.
func captures(f *mir.Fun) *types.Type {
	if !f.Closure {
		return nil
	}
	env := base.Cast[types.RefType](f.Params[0].Type.Kind).Elem
	if len(base.Cast[types.StructType](env.Kind).Fields) == 0 {
		return nil
	}
	return env
}

// The region that stands for a function used as a value without captures.
//
// It is no storage. Nothing is stored there and it never dies. A fun value
// points at it so that a call through the value knows which function runs.
//
//	let f = double       -- {the function `double`}
//	f(2)                 -- a call to `double`
func (g *graph) funRegion(f *mir.Fun) *Region {
	if made, has := g.regions[f]; has {
		return made
	}
	r := g.newRegion(kindFun, nil)
	r.fun, r.at.fun = f, f
	g.regions[f] = r
	g.funs = true
	return r
}

// The caller storage one part of an argument points at: a chain the body
// cannot see the end of, holding what the part points at, what that holds,
// and so on. The last link points at itself, which is what makes it stand
// for every depth beyond.
//
//	fun f(s []&Int) ...     -- {0,0} the backing, {0,1} the referents, {0,2} ...
//
// A struct behind a reference is told apart like one in a local, so it has
// one chain per part.
//
//	fun f(p &Pair) ...      -- `p.a`, what `p.a` holds, ... and the same for `p.b`
func (g *graph) callerStorage(index, part int, t *types.Type) *Regions {
	out := g.none()
	for behind, head := range g.newParts(kindCaller, partsBehind(t), nil) {
		chain := make([]*Region, maxDepth+1)
		chain[0] = head
		for d := 1; d <= maxDepth; d++ {
			chain[d] = g.newRegion(kindCaller, nil)
		}
		for d, r := range chain {
			r.at = slot{index: index, part: part, behind: behind, depth: d, alloc: nil, allocPart: 0, fun: nil}
			r.link, r.next = r, chain[min(d+1, maxDepth)]
			r.reach.put(r.next, nil)
			if d > 0 {
				r.prev = chain[d-1]
			}
		}
		g.chains = append(g.chains, chain)
		out.put(head, nil)
	}
	return out
}

// Compute reach for the body once, from the top.
func (g *graph) walkBody() {
	for _, f := range g.globalFuns {
		if g.global.reach.put(g.funRegion(f), nil) {
			g.noFun = g.none()
		}
	}
	g.returns = g.returns.union(g.reachBlock(g.fun.Body))
}

// The regions a local's slot is, one per part of its type.
//
// MIR records the block a local is declared in. A parameter has none: it
// lives for the whole function.
func (g *graph) slot(l *mir.Local) []*Region {
	if made, has := g.slots[l]; has {
		return made
	}
	scope := g.fun.Body
	if l.DeclaredIn != nil {
		scope = l.DeclaredIn
	}
	g.slots[l] = g.newParts(kindSlot, parts(l.Type), scope)
	return g.slots[l]
}

// The region one MIR node creates, made on first demand.
//
// Memoizing by node is what makes the region an identity rather than a fresh
// value per walk: an `Arena()` in a loop body is walked once per fixpoint
// pass, and a fresh region each pass would grow the reach forever.
func (g *graph) regionAt(key any, kind regionKind, scope *mir.Block) *Region {
	if r, made := g.regions[key]; made {
		return r
	}
	r := g.newRegion(kind, scope)
	g.regions[key] = r
	return r
}

// Return the storage that one allocation made at site, as one set per part of
// what it allocates.
//
// The handle may point at several arenas. Each one gets storage of its own,
// which dies with it. The site is the expression that allocates, or a call
// whose callee did.
//
// An arena the caller handed in is caller storage, so what the body
// allocates there is too, named by the allocation. A call makes storage of
// its own for it, in the arena it passed.
//
//	fun make(@a Arena) &mut Pair { @a.new(Pair(..)) }    -- returns what `@a.new` allocated in {0,0}
//
// A handle read behind a raw pointer may point at anything behind that
// pointer. Nothing is allocated in storage that is known to be no arena: a
// variable, an array value, an allocation that is no sub-arena, the captures
// of a closure, a module-level let.
//
//	let room = ffi.ref_ptr_mut(&mut view)    -- a body handed `room` allocates nothing in `view`
//
// A sub-arena is an arena apart from its parent, and it dies with the parent.
// So the caller of a function may be told that storage in a sub-arena lies in
// the arena it passed.
//
//	let @sub = @a.arena()    -- a body handed `@a` made it in {0,0}
//	@sub.new(1)              -- the caller hears that this is allocated in {0,0}
//
// A sub-arena of a sub-arena is made in the outermost arena here. Otherwise a
// loop would nest them without end.
//
//	loop {
//	    let @sub = h.@a.arena()
//	    h.@a = @sub
//	}
//
// Memory a foreign function handed out, a `noescape` result and the arm of a
// match stand for storage nobody can look into here. What is allocated there
// lands in it whole.
func (g *graph) allocated(site mir.Expr, alloc *allocation, in *Regions) []*Regions { //nolint:funlen // one pass
	out := make([]*Regions, len(parts(alloc.t)))
	for j := range out {
		out[j] = g.none()
	}
	through := g.none()
	for r := range in.each() {
		if r.nostore {
			through.put(r, in.hop(r))
		}
	}
	for r := range in.each() {
		kind, arena := kindAlloc, r
		if alloc.isArena() {
			kind = kindArena
			for key, made := range g.allocs {
				if made[0] == r {
					arena = key.arena
				}
			}
		}
		switch r.kind {
		case kindArena:
		case kindCaller:
			if r.at.alloc != nil && !r.at.alloc.isArena() {
				continue
			}
			kind = kindCaller
		case kindSlot, kindTemp, kindAlloc, kindEnv, kindGlobal, kindFun:
			continue
		case kindConfined, kindConfinedRead, kindArm, kindUnknown:
			for j := range out {
				out[j].put(r, in.hop(r))
			}
			continue
		}
		key := allocKey{site: site, alloc: alloc, arena: arena}
		made, has := g.allocs[key]
		if !has {
			made = g.newParts(kind, parts(alloc.t), r.scope)
			g.funs = g.funs || alloc.fun != nil
			for i, p := range made {
				p.fun, p.through = alloc.fun, g.none()
				if kind == kindCaller {
					p.at = r.at
					p.at.alloc, p.at.allocPart = alloc, i
					p.link = r.link
					if first, has := g.firstAt[p.at]; has {
						p.first = first
						g.repeated.put(p, nil)
					} else {
						g.firstAt[p.at] = p
					}
				}
			}
			g.changed = true
			g.noFun = g.none()
			g.allocs[key] = made
		}
		for j, p := range made {
			out[j].put(p, in.hop(r))
			if p.through.add(through) {
				g.changed = true
			}
		}
	}
	return out
}

type allocKey struct {
	site  mir.Expr
	alloc *allocation
	arena *Region
}

// Compute the reach of one expression, walking children for their effects.
//
// One case per MIR node. Statement-like nodes and nodes of a type that
// cannot hold a pointer yield nothing. The nodes that can tell the parts of a
// struct value apart are reachByPart's, and are read whole here.
func (g *graph) reach(e mir.Expr) *Regions { //nolint:gocyclo,funlen // one case per MIR node
	switch e := e.(type) {
	case *mir.Block, *mir.Load, *mir.StructMake, *mir.If, *mir.Switch, *mir.Call, *mir.CallIndirect:
		return g.reachByPart(e).all()
	case *mir.Store:
		dst := g.storage(e.Place)
		val := g.reachByPart(e.Value)
		if embedsUnion(e.Place.Type()) {
			g.markRetag(e, dst)
		}
		// A store into a compiler temporary is invisible in the source and
		// adds no step. A named one narrates the flow.
		step := ""
		if g.trace {
			if name := g.rootName(e.Place); name != "" {
				step = fmt.Sprintf("stored into `%s` here", name)
			}
		}
		// Each part of the value goes into the regions that can hold it.
		for j, p := range parts(e.Place.Type()) {
			g.store(dst.selectPart(p.path), val.part(j), storeChannel(e.Place), e.Span(), step)
		}
		return g.none()
	case *mir.AddrOf:
		return g.borrow(g.storage(e.Place), e.Span(), true)
	case *mir.UnionMake:
		if e.Value == nil {
			return g.none()
		}
		return g.reach(e.Value).step(e.Span(), "wrapped into a union here")
	case *mir.ArrayMake:
		out := g.none()
		for _, el := range e.Elems {
			out.add(g.reach(el))
		}
		return out
	case *mir.ArrayFill:
		if e.Value == nil {
			return g.none()
		}
		return g.reach(e.Value)
	case *mir.SliceMake:
		return g.reachSliceMake(e)
	case *mir.Loop:
		// One iteration is the first scope the loop opens. `loop` opens it
		// directly, while a `for` is lowered into a wrapper holding the step
		// and the test, and the scope is the branch that runs the body.
		prevLoop, prevClaiming := g.loop, g.claiming
		g.loop, g.claiming = nil, true
		g.reach(e.Body)
		g.loop, g.claiming = prevLoop, prevClaiming
		return g.none()
	case *mir.Return:
		// The LEAVE rule for a return: every region scoped to the function
		// dies with it, so the value may only reach unscoped ones.
		val := g.reachByPart(e.Value)
		val = g.leave(val, func(r *Region) bool { return r.scope != nil }, escReturn, e.Value.Span())
		g.returns = g.returns.union(val)
		return g.none()
	case *mir.ClosureMake:
		return g.reachClosureMake(e)
	case *mir.FunValue:
		return g.just(g.funRegion(e.Fun), nil)
	case *mir.ArenaCreate:
		r := g.regionAt(e, kindArena, g.cur)
		return g.just(r, &Hop{prev: nil, span: e.Span(), what: "arena created here", inside: nil})
	case *mir.ArenaSub:
		// A sub-arena is storage that its parent handed out, and it is an
		// arena of its own.
		return g.allocate(e, e.Arena, e.Type(), nil)
	case *mir.ArenaAlloc:
		t := base.Cast[types.RefType](e.Type().Kind).Elem
		return g.allocate(e, e.Arena, t, g.reachByPart(e.Value))
	case *mir.ArenaSliceNew:
		g.reach(e.Len)
		var val Reach
		if e.Default != nil {
			val = g.reachByPart(e.Default)
		}
		t := base.Cast[types.SliceType](e.Type().Kind).Elem
		return g.allocate(e, e.Arena, t, val)
	case *mir.ArenaGrow:
		// Growing copies the old elements into the new allocation, so what
		// each part of the old ones holds is what that part receives. When
		// the old slice is the last thing the arena handed out, it is
		// extended where it lies instead, so the result is either.
		t := base.Cast[types.SliceType](e.Type().Kind).Elem
		old := g.reach(e.Slice)
		var val Reach
		for _, p := range parts(t) {
			val = append(val, old.selectPart(p.path).deref())
		}
		g.reach(e.NewLen)
		if e.Default != nil {
			val = val.union(g.reachByPart(e.Default))
		}
		return g.allocate(e, e.Arena, t, val).union(old)
	case *mir.ArenaDestroy:
		g.reach(e.Arena)
		return g.none()
	case *mir.PtrCast:
		return g.lump(g.reach(e.Value))
	case *mir.PtrOffset:
		out := g.lump(g.reach(e.Ptr))
		g.reach(e.Offset)
		return out
	case *mir.PtrAsSlice:
		out := g.lump(g.reach(e.Ptr))
		g.reach(e.Len)
		return out
	case *mir.SlicePtr:
		return g.lump(g.reach(e.Slice))
	case *mir.Len:
		g.reach(e.Value)
		return g.none()
	case *mir.PtrToInt:
		// Nobody can walk to another field with a pointer that only becomes a
		// number, so the storage of the slice stays in its parts.
		if ptr, isSlicePtr := e.Value.(*mir.SlicePtr); isSlicePtr {
			g.reach(ptr.Slice)
			return g.none()
		}
		g.reach(e.Value)
		return g.none()
	case *mir.EnumFromTag:
		g.reach(e.Value)
		return g.none()
	case *mir.Asm:
		g.reach(e.Values)
		return g.none()
	case *mir.EnumData:
		// The table it lives in is a constant global, which nothing outlives.
		g.reach(e.Value)
		return g.none()
	case *mir.Binary:
		g.reach(e.LHS)
		g.reach(e.RHS)
		return g.none()
	case *mir.Unary:
		g.reach(e.Operand)
		return g.none()
	case *mir.Panic:
		g.reach(e.Message)
		return g.none()
	case *mir.Break, *mir.Continue, *mir.EmptySliceMake, *mir.IntConst, *mir.FloatConst,
		*mir.BoolConst, *mir.StrConst, *mir.PtrNull, *mir.TypeLayout:
		return g.none()
	default:
		panic(base.Errorf("lifetime: unhandled MIR node %T", e))
	}
}

// Compute the reach of one expression part by part.
//
// A struct value keeps its fields apart on the way from where it is made to
// where it is stored, and these are the nodes it can travel through: a read,
// a literal, a block, the two joins and a call. Any other node yields one set
// for the whole value.
//
//	let p = Pair(&x, &y)       -- p.a receives {slot of x} and p.b {slot of y}
//	let q = if c { p } else { Pair(&y, &y) }
//	                           -- q.a receives {slot of x, slot of y} and q.b {slot of y}
func (g *graph) reachByPart(e mir.Expr) Reach {
	switch e := e.(type) {
	case *mir.Block:
		return g.reachBlock(e)
	case *mir.Load:
		storage := g.storage(e.Place)
		of := parts(e.Type())
		out := make(Reach, len(of))
		for j, p := range of {
			if carries(p.t) {
				out[j] = storage.selectPart(p.path).deref()
			} else {
				out[j] = g.none()
			}
		}
		return out
	case *mir.StructMake:
		var out Reach
		fields := base.Cast[types.StructType](e.Type().Kind).Fields
		for i, f := range e.Fields {
			val := g.reachByPart(f)
			for j := range parts(fields[i].Type) {
				out = append(out, val.part(j))
			}
		}
		return out
	case *mir.If:
		g.reach(e.Cond)
		out := g.reachByPart(e.Then)
		if e.Else != nil {
			out = out.union(g.reachByPart(e.Else))
		}
		return out
	case *mir.Switch:
		return g.reachSwitch(e)
	case *mir.Call:
		args := make([]Reach, len(e.Args))
		for i, arg := range e.Args {
			args[i] = g.reachByPart(arg)
		}
		return g.call(e, e.Fun, args, e.Args)
	case *mir.CallIndirect:
		return g.reachCallIndirect(e)
	}
	return Reach{g.reach(e)}
}

// The regions a place lives in.
//
//	&x         {slot of x}            one region per part of a struct
//	&x.f       {slot of x.f}          a field is the parts of its struct it holds
//	p.*        reach(p)               the referent is wherever p points
//	s[i]       reach(slot of s)       a slice element is in the backing the header points at
//	arr[i]     {slot of arr}          an array element is inline
func (g *graph) storage(p mir.Place) *Regions {
	switch p := p.(type) {
	case *mir.LocalPlace:
		out := g.none()
		for _, r := range g.slot(p.Local) {
			out.put(r, nil)
		}
		return out
	case *mir.GlobalPlace:
		return g.just(g.global, nil)
	case *mir.FieldPlace:
		return g.storage(p.Base).selectPart([]fieldStep{{of: p.Base.Type(), field: p.Field}})
	case *mir.DerefPlace:
		return g.reach(p.Ptr)
	case *mir.IndexPlace:
		base_ := g.storage(p.Base)
		g.reach(p.Index)
		if isSliceType(p.Base.Type()) {
			return base_.deref()
		}
		return base_
	default:
		panic(base.Errorf("lifetime: unhandled place %T", p))
	}
}

// Borrow storage: `&place`, or an array being sliced.
//
// The borrow anchors its regions: a report blames the first borrow that
// could have created the escaping reference.
//
// A place that names its storage directly (a local, a field of one) starts
// the trace here. A place reached through a pointer (`&s[i]`, `&r.f`)
// continues the trace of how that pointer got here.
//
// narrate is false where the borrow is not written as one: cutting a slice
// out of an array is where the array's storage starts travelling, and the
// primary line already points at it.
func (g *graph) borrow(storage *Regions, span base.Span, narrate bool) *Regions {
	out := g.none()
	for r := range storage.each() {
		if r.anchor == nil {
			r.anchor = &span
		}
		hop := storage.hop(r)
		if hop == nil && narrate {
			hop = &Hop{prev: nil, span: span, what: "borrowed here", inside: nil}
		}
		out.put(r, hop)
	}
	return out
}

// The STORE rule: every region the value reaches must outlive every region
// the destination lives in, then the destination's reach grows.
//
//	mut keep = &0
//	{
//	    mut z = 123
//	    keep = &z     -- the slot of z dies before the slot of keep: rejected
//	}
//
// Memory a foreign function handed out is outside the rule. Nothing says when
// it dies or who else holds it, so a store into it is neither checked nor
// followed. The `unsafe` at the foreign call answers for it.
//
//	let cell = unsafe get_cell()    -- extern fun get_cell() &mut &Int
//	cell.* = &z                     -- not checked
//	cell.*                          -- points at such memory again, never at z
//
// The rule has one exception. What was read through a `noescape` result may
// be stored into the object the result points at, however long that lives,
// because there it has not left the object.
//
//	let s = names.as_slice()    -- a `noescape` slice of a list of Str
//	s[0] = s[1]                 -- an element goes back into the list: fine
//	out.* = s[1]                -- an element leaves the list: rejected
//
// It may go back through another `noescape` result as well, whichever block
// that one was made in, when one of the two objects holds the other.
//
//	{ s[0] = names.as_slice()[1] }    -- read in the inner block, back into the same list: fine
//
// A store through a `nostore` result takes nothing from outside the object
// the result points at. The object's own is what it reaches already. A value
// that points at no storage with a lifetime brings nothing in.
//
//	let h = c.get()             -- a `noescape nostore` reference to a Holder
//	h.value = h.other           -- the object's own reference trades places: fine
//	h.value = &local            -- the Holder does not reach `local`: rejected
//
// The object grows when the allocation goes through the result. Such storage
// is new and its one reference carries the result's mark, so nobody keeps a
// reference to it that is free of this rule. Which arena it lies in proves
// nothing: a handle is a reference that others may hold as well. So storage
// that the caller allocated with a handle of its own is from outside, also in
// an arena that the object holds.
//
//	h.value = h.@a.new(1)       -- allocated through the result: fine
//	h.value = @a.new(1)         -- the caller's handle to the same arena: rejected
//
// The rule looks at the object and not at the way a value took. What the
// caller put into the object by another way is the object's own from then on.
// Memory a foreign function handed out is outside this rule too, as an object
// and as a value.
//
// A store that is rejected does not happen: only what passes the check joins
// the destination's reach. That is what keeps one bad store from being
// reported again through everything that later reads the destination. It is
// also what the `nostore` rule stands on: the object reaches only what a
// store was allowed to put there.
//
// step names the store for a later read's trace. The report of this store
// does not carry it: the escape site is the store itself, and a step saying
// so would only restate it.
func (g *graph) store( //nolint:funlen // the two rules a store is held to, one after the other
	dst, val *Regions, channel string, site base.Span, step string,
) {
	for d := range dst.each() {
		if !d.nostore {
			continue
		}
		own := d.object.reachable()
		found := g.none()
		found.add(val)
		todo := slices.Collect(val.each())
		for len(todo) > 0 {
			x := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			if own.has(x) {
				continue
			}
			// Storage is the object's own when its arena handle was read
			// through a `nostore` result of the object. The storage is new,
			// and the one reference to it is held to this rule.
			grown := false
			for m := range x.through.each() {
				grown = grown || m.object.within(own)
			}
			var behind *Regions
			switch {
			case x.kind == kindConfined || x.kind == kindConfinedRead:
				// What another `noescape` result points at is judged in its place.
				behind = x.object
			case grown:
				behind = x.reach
			case x.kind == kindUnknown || x.kind == kindGlobal || x.kind == kindFun || x.kind == kindArm:
			default:
				if g.report {
					g.reportAt(
						site,
						"a value from outside the object cannot be stored through a nostore result",
						traceLines(found.hop(x), site),
					)
				}
				return
			}
			for y := range behind.each() {
				if found.put(y, behind.hop(y)) {
					todo = append(todo, y)
				}
			}
		}
	}
	reported := false
	// What passes the check, for each block that a destination dies with.
	passed := map[*mir.Block]*Regions{}
	for d := range dst.each() {
		if d == g.unknown {
			continue
		}
		kept, known := passed[d.scope]
		if !known {
			// Storage that no block owns outlives everything.
			kept = val.filter(g.scoped, func(x *Region) bool { return g.outlives(x, d) })
			passed[d.scope] = kept
		}
		if g.report && !reported && kept != val {
			for x := range val.each() {
				if kept.has(x) {
					continue
				}
				// What was read through a `noescape` result goes back into the
				// object it was read from. It is the object's own again there, so
				// the destination keeps only where it really points, and there is
				// nothing to report.
				if x.kind == kindConfinedRead {
					from := x.object.reachable()
					back := from.has(d)
					// A destination that is a `noescape` result itself is in the
					// object when one of the two objects holds the other. Storage
					// with a lifetime that it points at is a destination of its own
					// and is judged there. A result that points at nothing known is
					// held by no object.
					if d.kind == kindConfined || d.kind == kindConfinedRead {
						back = x.object.within(d.object.reachable()) || (d.object.len() > 0 && d.object.within(from))
					}
					if back {
						continue
					}
				}
				g.escape(x, val.hop(x), channel, site)
				reported = true
				break
			}
		}
		// No value lies in an arena itself, only in what the arena allocated,
		// which is storage of its own.
		if d.kind == kindArena {
			continue
		}
		if step != "" {
			kept = kept.step(site, step)
		}
		if d.reach.add(kept) {
			g.changed = true
			g.noFun = g.none()
		}
		g.markMixed(d, kept)
	}
}

// Record that the body stored into caller storage a value it read out of that
// same storage.
//
// A link of a caller chain is one region here and may be several to the
// caller: the fields of a struct, the nodes that two references point at. It
// reaches the next link from the start, so such a store grows nothing here.
// The caller has to let all of that storage hold what any of it holds, so
// this is an effect the call replays.
//
//	fun link(o &mut Obj) void { o.pair.long.back = o.pair.short.back }
//	link(&mut local)      -- the node `long` points at may hold what the node `short` points at holds
func (g *graph) markMixed(d *Region, val *Regions) {
	if d.kind != kindCaller || d.at.alloc != nil || !val.has(d.next) {
		return
	}
	if g.effects.Mixed[d] == nil {
		g.effects.Mixed[d] = g.just(d.next, val.hop(d.next))
	}
}

// Panic if any region reaches storage that dies before it.
//
// Checking a value's direct reach is enough only because this holds, and it
// holds only because a rejected store does not happen. A reach that is set
// without going through the store rule keeps to it in one of two ways. A
// parameter's slot and a caller chain reach storage that outlives every
// block. A confined result reaching what is read through it reaches storage
// that dies with it. This function says so out loud on every program compiled.
func (g *graph) verifyReach() {
	for _, r := range g.all {
		for x := range r.reach.each() {
			if !g.outlives(x, r) {
				panic(base.Errorf("lifetime: in %s, region %d of kind %d reaches shorter-lived region %d",
					g.fun.Name, r.index, r.kind, x.index))
			}
		}
	}
}

// The LEAVE rule for a block: its value must not reach a region that dies
// with it.
//
// Regions of the block are reported and stripped, so one escape reports
// exactly once. Regions of blocks inside it were reported when they left
// those blocks, so they are only stripped.
func (g *graph) reachBlock(b *mir.Block) Reach {
	prev := g.cur
	if b.Scope {
		g.parent[b] = g.cur
		g.cur = b
		if g.claiming {
			g.loop, g.claiming = b, false
		}
	}
	var out Reach
	for _, e := range b.Exprs {
		out = g.reachByPart(e)
	}
	g.cur = prev
	if b.Scope {
		site := b.Span()
		if len(b.Exprs) > 0 {
			site = b.Exprs[len(b.Exprs)-1].Span()
		}
		out = g.leave(out, func(r *Region) bool { return r.scope == b }, escBlockResult, site)
	}
	if !carries(b.Type()) {
		return nil
	}
	return out
}

// Report the regions of a value that `dies` accepts, then return the value
// without them.
//
// A region of a block the value already left is not in it any more: it was
// reported and removed when the value left that block.
func (g *graph) leave(val Reach, dies func(*Region) bool, channel string, site base.Span) Reach {
	if g.report {
		g.escapes(val.all(), dies, channel, site)
	}
	out := make(Reach, len(val))
	for j, part := range val {
		out[j] = part.filter(g.scoped, func(x *Region) bool { return !dies(x) })
	}
	return out
}

// `xs[lo..hi]`.
//
// Slicing a slice is a copy of the header. Slicing an array borrows the
// array's storage, which is the array's place, or, for an array value that
// no place holds, a temporary of the current block.
//
//	mut arr = [1, 2, 3]
//	arr[0..2]          -- {slot of arr}: dies with arr's block
func (g *graph) reachSliceMake(e *mir.SliceMake) *Regions {
	g.reach(e.Lo)
	g.reach(e.Hi)
	if isSliceType(e.Base.Type()) {
		return g.reach(e.Base)
	}
	switch b := e.Base.(type) {
	case *mir.Load:
		return g.borrow(g.storage(b.Place), e.Span(), false)
	case *mir.ArrayMake:
		if b.Const {
			return g.none()
		}
	}
	tmp := g.regionAt(e, kindTemp, g.cur)
	g.store(g.just(tmp, nil), g.reach(e.Base), escMutation, e.Span(), "")
	return g.borrow(g.just(tmp, nil), e.Span(), false)
}

// `@a.new(v)`, `@a.slice(n, v)`, `@a.grow(s, n, v)` for a v of type t: each
// part of the value goes into that part of the storage the expression
// allocates, under the STORE rule, and the result points at that storage.
// `@a.arena()` allocates a sub-arena the same way and has no value to store.
//
//	let @a = Arena()
//	{
//	    mut z = 1
//	    @a.new(&z)     -- the slot of z dies before the arena: rejected
//	}
func (g *graph) allocate(site mir.Expr, arena mir.Expr, t *types.Type, val Reach) *Regions {
	alloc := g.allocations[site]
	if alloc == nil {
		alloc = &allocation{id: len(g.allocations) + 1, t: t, fun: nil}
		// What a closure literal allocates is the struct holding its captures.
		if lit, isClosure := site.(*mir.ClosureMake); isClosure {
			alloc.fun = lit.Fun
		}
		g.allocations[site] = alloc
	}
	made := g.allocated(site, alloc, g.reach(arena))
	out := g.none()
	for j, dst := range made {
		g.store(dst, val.part(j), escArena, site.Span(), "stored into an arena allocation here")
		out.add(dst)
	}
	return out
}

// Name all of the storage a raw pointer may walk: every part of what the
// regions are parts of, which from here on no field read picks apart either.
//
// A reference says which field it points at. A raw pointer can be moved to
// the field beside it and cast to a type with other fields, so it says
// nothing of the kind, and neither does anything made from it.
//
//	let p = ffi.ref_ptr(&pair.a)     -- {pair.a, pair.b}
//	p.offset(1).read()               -- reads `pair.b`
//
// Caller storage is the caller's to make one piece, so that is an effect the
// call replays.
//
//	fun beside(q &&Int) &Int { ffi.ref_ptr(q).offset(1).read() }
//	beside(&pair.a)                  -- `pair` is one piece from here on
//
// The captures of a closure stay apart, because they are variables like any
// two locals. No program can name their order, so a raw pointer into one of
// them does not get to another. One capture that is a struct becomes one piece.
//
//	let p = ffi.fun_ptr(fun[pair, r]() void { .. })    -- `pair` is one piece, `r` is apart
func (g *graph) lump(val *Regions) *Regions {
	out := g.none()
	for x := range val.each() {
		out.put(x, val.hop(x))
		if x.kind == kindCaller {
			g.effects.Lumps.put(x, nil)
		}
		var capture []fieldStep
		if len(x.path) > 0 && g.captured[x.path[0].of] {
			capture = x.path[:1]
		}
		for _, part := range x.whole {
			if capture != nil && part.path[0] != capture[0] {
				continue
			}
			if len(part.path) > len(capture) {
				part.path = capture
				g.changed = true
			}
			out.put(part, val.hop(x))
		}
	}
	return out
}

// `match`. The subject's storage is bound to each binding, the guard and body
// are walked, and the arms' values join.
func (g *graph) reachSwitch(e *mir.Switch) Reach {
	subject := g.reach(e.Subject)
	_, byRef := e.Subject.Type().Kind.(types.RefType)
	var out Reach
	arm := func(binding *mir.Local, bindRef bool, key any, guard mir.Expr, body *mir.Block) {
		g.bind(binding, bindRef, byRef, subject, key, body)
		// A by-reference binding reads the matched storage as this arm's
		// variant while the guard and body run.
		live := len(g.open)
		if bindRef && binding != nil {
			g.open = append(g.open, openBind{storage: subject, message: fmt.Sprintf(
				"cannot reassign a union whose variant is borrowed by `%s` in a by-reference match arm", binding.Name)})
		}
		if guard != nil {
			// A false guard hands the storage on to the next arm for the
			// same variant, which reads it as that variant, so an arm with
			// no binding holds it open while its guard runs as well.
			guarding := len(g.open)
			if byRef && binding == nil {
				g.open = append(g.open, openBind{
					storage: subject,
					message: "cannot reassign a union in a guard of a by-reference match on it",
				})
			}
			g.reach(guard)
			g.open = g.open[:guarding]
		}
		out = out.union(g.reachBlock(body))
		g.open = g.open[:live]
	}
	for _, sc := range e.Cases {
		for _, cand := range sc.Candidates {
			arm(cand.Binding, cand.BindRef, cand, cand.Guard, cand.Body)
		}
	}
	if e.Else != nil {
		arm(e.Else.Binding, e.Else.BindRef, e.Else, nil, e.Else.Body)
	}
	return out
}

// Initialize a match binding.
//
// A value binding copies the payload: through the reference when the subject
// is one. A `&`/`&mut` binding aliases the matched storage and reads it AS
// the arm's variant, which only holds while the arm runs, so it also borrows
// the arm itself. Letting the binding outlive the arm then reports like any
// other reference, and that is what makes a later re-tag harmless.
//
//	match &u {
//	    case Int &i: k = i    -- the arm dies before the slot of k: rejected
//	}
//	u = "gotcha"              -- k would read a Str pointer as an Int
func (g *graph) bind(binding *mir.Local, bindRef, subjectIsRef bool, subject *Regions, arm any, body *mir.Block) {
	if binding == nil {
		return
	}
	g.parent[body] = g.cur
	var val *Regions
	switch {
	case bindRef:
		val = subject.union(g.just(g.regionAt(arm, kindArm, body), nil))
	case !carries(binding.Type):
		return
	case subjectIsRef:
		val = subject.deref()
	default:
		val = subject
	}
	dst := g.none()
	for _, r := range g.slot(binding) {
		dst.put(r, nil)
	}
	g.store(dst, val, escMutation, binding.Origin.Span, fmt.Sprintf("bound to `%s` here", binding.Name))
}

// Storage a by-reference match reads as one variant, open for as long as the
// reading may still happen, and what a whole-union write into it reports.
type openBind struct {
	storage *Regions
	message string
}

// Record that a store or call writes a whole union into storage, and report
// it when a live by-reference binding may read that storage.
//
// Caller storage so written is an effect the caller replays, recorded on
// every walk. The check only reports, so it waits for the last one.
func (g *graph) markRetag(site mir.Expr, storage *Regions) {
	for r := range storage.each() {
		if r.kind == kindCaller {
			g.effects.Retags.put(r, nil)
		}
	}
	if !g.report {
		return
	}
	for _, b := range g.open {
		if !mayRetag(storage, b.storage) {
			continue
		}
		g.reportAt(site.Span(), b.message, nil)
		return
	}
}

// Reports whether a whole-union write into one set of storage can land in
// the storage a by-reference binding reads.
//
// Beyond region identity, two pieces of caller storage may be one: Metall's
// `&mut` is non-exclusive on purpose, so two parameters that both lead to a
// union are two routes to the caller's one union.
//
//	fun f(u &mut U, other &mut U) Int {
//	    match u {
//	        case Int &mut i: { other.* = U("gotcha")   i.* }   -- other may be u
//	    }
//	}
func mayRetag(written, borrowed *Regions) bool {
	if written.hasAny(borrowed) {
		return true
	}
	return written.hasKind(kindCaller) && borrowed.hasKind(kindCaller)
}

// A `noescape` result is confined to the block the call sits in. It reaches
// two regions of that block beside the storage it really points at: one for
// the reference itself, and one for everything read through it, which points
// at itself so that no number of reads sheds it. The second remembers the
// object, which is the one place the store rule lets it go.
//
//	fun a(h &Holder) noescape &Holder { h }
//	sink = a(&h).value         -- the field read is confined too: rejected
//	a(&h).other = a(&h).value  -- it goes back into the same Holder: fine
//
// Every copy of the reference and everything read through it carries one of
// the two regions, so a store through the result finds one of them among its
// destinations. That is where a result that is `nostore` as well is held to
// it.
func (g *graph) confine(site mir.Expr, result *Regions, nostore bool) *Regions {
	r := g.regionAt(site, kindConfined, g.cur)
	read := g.regionAt(confinedRead{site}, kindConfinedRead, g.cur)
	if read.object == nil {
		read.object = g.none()
		r.object = read.object
	}
	if read.object.add(result) || nostore && !r.nostore {
		g.changed = true
	}
	r.nostore, read.nostore = r.nostore || nostore, read.nostore || nostore
	r.reach.put(read, nil)
	if read.reach.put(read, nil) {
		g.changed = true
		g.noFun = g.none()
	}
	return g.just(r, nil)
}

// Names the content of the `noescape` result one call site makes.
type confinedRead struct {
	site mir.Expr
}

// One piece of storage a call site can name: what the value in slot `index`
// points at after `depth` dereferences. Slot 0 of a closure body is the
// reference to the struct holding its captures, and the literal is the call
// that binds it.
//
//	fun set(a &mut &Int, b &Int) void { a.* = b }   -- {0,0} receives {1,0}
//
// A struct is named one part at a time, on either side of the first
// reference: `part` picks a part of the argument itself, and `behind` a part
// of the struct that one points at. Both are 0 where there is no struct.
//
//	fun first(p Pair) &Int { p.a }      -- returns part `a` of argument 0
//	fun name(f &Foo) Str { f.name }     -- returns what `name` of the Foo behind argument 0 holds
//
// In storage that is an arena, a slot can name what one allocation made
// there instead: `alloc` is the allocation and `allocPart` the part of what it
// allocates. alloc is nil where the slot names the storage itself.
//
//	fun make(@a Arena) &mut Pair { @a.new(..) }   -- returns parts `a` and `b` of what `@a.new` allocated in {0,0}
//
// The capture struct of a function that a call hands in as a value is named
// like one more argument. Its index counts on after the declared parameters
// (graph.handed).
//
// A slot can also name a function that captured nothing. That is no storage
// of any argument, so `fun` says which function and index is -1.
//
//	fun pick() fun(Int) Int { double }            -- returns the function `double`
type slot struct {
	index, part, behind, depth int
	alloc                      *allocation
	allocPart                  int
	fun                        *mir.Fun
}

// What one function does to the storage its caller can name, which is what a
// call site replays.
//
// Everything here is said in the regions of the function that a caller can
// name: caller storage, which has a slot, and functions. The caller binds each
// of them to regions of its own (handover.bind).
type FunEffects struct {
	// Per part of the result, what it may reach.
	//
	//	fun id(a &Int) &Int { a }                 -- Returns: [{0,0}]
	//	fun first(s []&Int) &Int { s[0] }         -- Returns: [{0,1}]
	//	fun pair(a &Int, b &Int) Pair { Pair(a, b) }   -- Returns: [{0,0}, {1,0}]
	Returns []*Regions
	// The storage written into, in the order of its slots, and what the body
	// stored there. Each value has the steps it took in the body up to that
	// store. A report at a call site prints them, so it shows the line that
	// stored.
	//
	//	fun set(a &mut &Int, b &Int) void { a.* = b }  -- Writes: {0,0}: {1,0}, "stored into `a` here"
	Writes []write
	// The stores of a link into the link before it (markMixed).
	Mixed map[*Region]*Regions
	// The storage that receives a whole-union write.
	//
	//	fun retag(u &mut U) void { u.* = U(B(2)) }     -- Retags: {0,0}
	Retags *Regions
	// The storage a raw pointer is made into. It is one piece to the caller
	// from then on.
	//
	//	fun addr(p &Pair) Ptr<&Int> { ffi.ref_ptr(&p.a) }   -- Lumps: part `a` of {0,0}
	Lumps *Regions
	size  int
}

type write struct {
	into *Region
	val  *Regions
}

// The order of slots, which reports and replays keep to.
func compareSlots(a, b slot) int {
	id := func(a *allocation) int {
		if a == nil {
			return 0
		}
		return a.id
	}
	name := func(f *mir.Fun) string {
		if f == nil {
			return ""
		}
		return f.Name
	}
	return cmp.Or(a.index-b.index, a.part-b.part, a.behind-b.behind, a.depth-b.depth,
		id(a.alloc)-id(b.alloc), a.allocPart-b.allocPart, strings.Compare(name(a.fun), name(b.fun)))
}

func (r *Regions) bySlot() []*Region {
	out := slices.Collect(r.each())
	slices.SortStableFunc(out, func(a, b *Region) int { return compareSlots(a.at, b.at) })
	return out
}

// Read the effects off the solved graph. Reports whether they grew.
//
// Only caller regions and functions are recorded. A scoped region of this
// function is one the caller must never be told about. A module's let is
// immutable, so a caller learns nothing from hearing of it. Nothing is known
// about memory a foreign function handed out, so there is nothing to tell.
func (g *graph) extractEffects() bool {
	eff := g.effects
	size := eff.Retags.len() + eff.Lumps.len()
	// The caller hears one region for every slot.
	told := func(val *Regions) *Regions {
		out := val.and(g.nameable)
		for x := range val.and(g.repeated).each() {
			out.put(x.first, val.hop(x))
			out.remove(x)
		}
		return out
	}
	for j := range eff.Returns {
		eff.Returns[j] = told(g.returns.part(j))
		size += eff.Returns[j].len()
	}
	written := map[*Region]*Regions{}
	for r := range g.nameable.each() {
		if r.kind != kindCaller {
			continue
		}
		val := told(r.reach)
		// A link of a chain reaches the next link without any store, and the
		// capture struct of a function that sits there.
		if r.at.alloc == nil {
			val.remove(r.next)
		}
		for x := range g.seated[r].each() {
			val.remove(x)
		}
		val.add(eff.Mixed[r])
		if r.first != nil {
			written[r.first].add(val)
		} else {
			written[r] = val
		}
	}
	eff.Writes = nil
	for r, val := range written {
		if n := val.len(); n > 0 {
			size += n
			eff.Writes = append(eff.Writes, write{into: r, val: val})
		}
	}
	slices.SortFunc(eff.Writes, func(a, b write) int { return compareSlots(a.into.at, b.into.at) })
	grew := size > eff.size
	eff.size = size
	for x := range g.global.reach.each() {
		if x.kind == kindFun && !slices.Contains(g.globalFuns, x.fun) {
			g.globalFuns = append(g.globalFuns, x.fun)
			for _, other := range g.order {
				other.stale = true
			}
		}
	}
	return grew
}

// Call a named function: replay its effects with the slots bound to the
// arguments.
//
// Slot {i,d} is what argument i points at after d dereferences, so binding it
// is the argument's reach followed that far, from the part the slot names.
//
//	fun first(s []&Int) &Int { s[0] }    -- returns {0,1}
//	first(arr[..])                       -- {0,0} = {slot of arr}, {0,1} = its reach
//	fun name(f &Foo) Str { f.name }      -- returns part `name` of {0,0}, one dereference in
//	name(&foo)                           -- {slot of foo.name}, then its reach
//
// A function with no body is foreign, and nothing is known about what it does.
func (g *graph) call(site mir.Expr, f *mir.Fun, args []Reach, argExprs []mir.Expr) Reach {
	h := g.handOver(site, f, args)
	if h == nil {
		// A foreign function is not assumed to store one argument into
		// another, and what it hands back has no lifetime. The `unsafe` at
		// the call answers for where that really points. The marks on its
		// result bind the caller all the same.
		if !carries(site.Type()) {
			return Reach{g.none()}
		}
		out := g.just(g.unknown, nil)
		if f.NoescapeReturn {
			out.add(g.confine(site, out, f.NostoreReturn))
		}
		return Reach{out}
	}
	h.argExprs = argExprs
	eff := h.callee.effects
	returned := ""
	if g.trace {
		// The argument that carried storage in narrates it. A closure body
		// has no name the reader wrote.
		h.passed = fmt.Sprintf("passed to `%s` here", f.Name)
		returned = fmt.Sprintf("returned from `%s` here", f.Name)
		if f.Closure {
			h.passed, returned = "passed to a called fun value here", "returned by a called fun value here"
		}
	}
	out := make(Reach, len(eff.Returns))
	for j, part := range eff.Returns {
		out[j] = g.none()
		for x := range part.each() {
			out[j].add(g.bound(h, x).step(site.Span(), returned))
		}
	}
	g.replayWrites(h)
	retags := g.none()
	for x := range eff.Retags.each() {
		retags.add(g.bound(h, x))
	}
	g.markRetag(site, retags)
	lumps := g.none()
	for x := range eff.Lumps.each() {
		lumps.add(g.bound(h, x))
	}
	g.lump(lumps)
	if f.NoescapeReturn && carries(site.Type()) {
		confined := g.confine(site, out.all(), f.NostoreReturn)
		for j := range out {
			out[j].add(confined)
		}
	}
	return out
}

// One call, as the graph of the called function sees it.
type handover struct {
	// The graph the call runs: the one for the functions that the arguments
	// bring in as values.
	callee *graph
	// What each argument may point at.
	args []Reach
	// The capture struct of each function handed in, in the order of
	// callee.handed.funs.
	envs []*Regions
	site mir.Expr
	// What the regions of the callee are here, by their index. Links are
	// remembered apart, before the step that says which argument brought them.
	names, links []*Regions
	// The expressions the arguments were read from, and the text of the step
	// for them. The literal that makes a closure has none.
	argExprs []mir.Expr
	passed   string
}

// Find the graph that a call to f runs, and what the call hands to it. The
// result is nil for a foreign function, which has no graph.
//
// The graph depends on the functions that the arguments bring in as values. A
// region that holds the captures of a closure says which closure, and so does
// the region of a function that captured nothing. Every argument is read as
// deep as a slot can name, and each such region found on the way is a function
// handed in. The slot it was found at is where it sits.
//
//	each(names, fun[&mut total](n &Str) void { .. })   -- the closure sits at {1,0}
//	run(&fs)                                           -- one closure per field of `fs`, each at {0,1}
//
// A capture struct is read the same way, because a capture can be a fun value
// too. Its slots are named with the index its function gets in the graph.
//
//	spawn(fun[job]() void { job() })                   -- `job` sits at field `job` of {1,1}
//
// A reference or a slice points at a value of its type, and no value is a fun
// value's capture struct. So where the type of the pointer is known, only a
// fun value, a raw pointer or a value of a type parameter counts as one that
// points at a function. An argument whose type leads to none of these, however
// deep, is not read at all. Its regions can still lead to a function, because
// storage in one arena is not always told apart.
//
//	markdown.parse(source, @a)    -- a `Str` leads to bytes, never to a function
//
// A function that cannot end up calling a fun value does the same with any
// function it is handed, so nothing is looked for and its one graph runs.
func (g *graph) handOver(site mir.Expr, f *mir.Fun, args []Reach) *handover { //nolint:funlen // one linear search
	if _, known := g.graphs[graphKey{fun: f, handed: ""}]; !known {
		return nil
	}
	if !g.funs || !g.runsFuns[f] {
		return g.meet(site, g.instance(f, nil), args, nil)
	}
	var funs []handedFun
	var envs []*Regions
	index := map[handedFun]int{}
	seated := map[seat]bool{}
	var todo []int
	read := func(i, param int, t *types.Type, arg Reach) {
		if !g.leadsToFun(arg.all()) {
			return
		}
		for j, p := range parts(t) {
			if !reachesFun(p.t, map[*types.Type]bool{}) {
				continue
			}
			for b, behind := range partsBehind(p.t) {
				typed := []*types.Type{p.t, behind.t}
				found := arg.part(j).selectPart(behind.path)
				for d := 0; d <= maxDepth && found.len() > 0; d++ {
					if d == maxDepth {
						found = found.reachable()
					}
					at := slot{index: i, part: j, behind: b, depth: d, alloc: nil, allocPart: 0, fun: nil}
					pointsAtFun := d >= len(typed) || typed[d] == nil || holdsFun(typed[d])
					for r := range found.each() {
						if r.fun == nil || !pointsAtFun {
							continue
						}
						h := handedFun{param: param, fun: r.fun}
						n, known := index[h]
						if !known {
							n = len(funs)
							index[h] = n
							funs = append(funs, h)
							envs = append(envs, g.none())
						}
						seated[seat{at: at, fun: n}] = true
						if envs[n].put(r, found.hop(r)) {
							todo = append(todo, n)
						}
					}
					found = found.deref()
				}
			}
		}
	}
	for i, p := range f.Params {
		read(i, i, p.Type, args[i])
	}
	for len(todo) > 0 {
		n := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if captures(funs[n].fun) != nil {
			read(len(f.Params)+n, funs[n].param, funs[n].fun.Params[0].Type, Reach{envs[n]})
		}
	}
	if len(funs) == 0 {
		return g.meet(site, g.instance(f, nil), args, nil)
	}
	// The functions were found in an order that depends on this call site. Two
	// calls that hand in the same functions at the same slots run one graph,
	// so the functions get one order here: by parameter, then by name.
	order := make([]int, len(funs))
	for n := range order {
		order[n] = n
	}
	slices.SortFunc(order, func(x, y int) int {
		return cmp.Or(funs[x].param-funs[y].param, strings.Compare(funs[x].fun.Name, funs[y].fun.Name))
	})
	rank := make([]int, len(funs))
	in := &handed{funs: make([]handedFun, len(funs)), seats: nil, key: "", by: g, at: site}
	ordered := make([]*Regions, len(funs))
	var key strings.Builder
	for n, found := range order {
		rank[found] = n
		in.funs[n], ordered[n] = funs[found], envs[found]
		fmt.Fprintf(&key, "%d %s;", funs[found].param, funs[found].fun.Name)
	}
	for s := range seated {
		if s.at.index >= len(f.Params) {
			s.at.index = len(f.Params) + rank[s.at.index-len(f.Params)]
		}
		s.fun = rank[s.fun]
		in.seats = append(in.seats, s)
	}
	slices.SortFunc(in.seats, func(x, y seat) int {
		return cmp.Or(x.at.index-y.at.index, x.at.part-y.at.part, x.at.behind-y.at.behind, x.at.depth-y.at.depth,
			x.fun-y.fun)
	})
	for _, s := range in.seats {
		fmt.Fprintf(&key, "%d.%d.%d.%d=%d;", s.at.index, s.at.part, s.at.behind, s.at.depth, s.fun)
	}
	in.key = key.String()
	return g.meet(site, g.instance(f, in), args, ordered)
}

// Set up a call to a function, which is solved first if it can be.
func (g *graph) meet(site mir.Expr, callee *graph, args []Reach, envs []*Regions) *handover {
	if callee.stale && !callee.walking {
		callee.settle()
	}
	callee.callers[g] = true
	callee.called = callee.called || g.report
	return &handover{
		callee: callee, args: args, envs: envs, site: site,
		names: make([]*Regions, len(callee.all)), links: make([]*Regions, len(callee.all)),
		argExprs: nil, passed: "",
	}
}

// Reports whether a function can be reached from the given storage.
//
// A search that finds none remembers every region it went through, so the
// next one stops there.
func (g *graph) leadsToFun(from *Regions) bool {
	seen := g.none()
	seen.add(from)
	todo := slices.Collect(from.without(g.noFun))
	for len(todo) > 0 {
		r := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if r.fun != nil {
			return true
		}
		for x := range r.reach.without(seen) {
			seen.put(x, nil)
			if !g.noFun.has(x) {
				todo = append(todo, x)
			}
		}
	}
	g.noFun.add(seen)
	return false
}

// What a region of the called function stands for at the call site.
//
// Slot {i,d} is what argument i points at after d dereferences, so binding a
// link of a chain is binding the link before it and one dereference more. A
// slot of the capture struct of a function handed in is read out of that
// struct the same way. What the callee allocated is storage of the call site.
// A function that captured nothing is itself.
func (g *graph) bound(h *handover, x *Region) *Regions {
	if x.kind == kindFun {
		return g.just(g.funRegion(x.fun), nil)
	}
	if x.index < len(h.names) && h.names[x.index] != nil {
		return h.names[x.index]
	}
	out := g.boundLink(h, x.link)
	if x.at.alloc != nil {
		out = g.allocated(h.site, x.at.alloc, out)[x.at.allocPart]
	}
	if h.argExprs != nil {
		out = out.step(h.argExprs[h.callee.param(x.at)].Span(), h.passed)
	}
	if x.index < len(h.names) {
		h.names[x.index] = out
	}
	return out
}

// The last link of a chain points at itself and so stands for its depth and
// every depth beyond, which is what a body writing deeper than maxDepth
// records. Binding it takes everything reachable from there, so a shorter
// chain only ever names more storage than the body meant.
func (g *graph) boundLink(h *handover, x *Region) *Regions {
	if h.links[x.index] != nil {
		return h.links[x.index]
	}
	var out *Regions
	if x.prev == nil {
		params := h.callee.fun.Params
		var arg Reach
		var t *types.Type
		if n := x.at.index - len(params); n < 0 {
			arg, t = h.args[x.at.index], params[x.at.index].Type
		} else {
			arg, t = Reach{h.envs[n]}, h.callee.handed.funs[n].fun.Params[0].Type
		}
		out = arg.part(x.at.part).selectPart(partsBehind(parts(t)[x.at.part].t)[x.at.behind].path)
	} else {
		out = g.boundLink(h, x.prev).deref()
	}
	if x.at.depth == maxDepth {
		out = out.reachable()
	}
	if out == nil {
		out = g.none()
	}
	h.links[x.index] = out
	return out
}

// The parameter that the storage a slot names came in under. It is -1 for a
// function that captured nothing, which no argument carried in.
func (g *graph) param(s slot) int {
	switch {
	case s.fun != nil:
		return -1
	case s.index < len(g.fun.Params):
		return s.index
	}
	return g.handed.funs[s.index-len(g.fun.Params)].param
}

// Reports whether a value of the type can be a fun value or hold one by value.
// A raw pointer and a value of a type parameter can be anything.
func holdsFun(t *types.Type) bool {
	return slices.ContainsFunc(pointerLeaves(t), func(leaf *types.Type) bool {
		switch leaf.Kind.(type) {
		case types.FunType, types.PtrType, types.TypeParamType:
			return true
		}
		return false
	})
}

// Reports whether a fun value can be reached from a value of the type through
// any number of references and slices. An allocator hands out storage of any
// type, so it counts like a raw pointer. Types can be recursive, and seen
// holds the ones already looked into.
//
//	struct Node { next ?&Node, run fun() void }    -- yes, also from `[]&Node`
//	struct Doc { source Str, lines []Str }         -- no
func reachesFun(t *types.Type, seen map[*types.Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	return slices.ContainsFunc(pointerLeaves(t), func(leaf *types.Type) bool {
		switch k := leaf.Kind.(type) {
		case types.RefType:
			return reachesFun(k.Elem, seen)
		case types.SliceType:
			return reachesFun(k.Elem, seen)
		}
		return true
	})
}

// Replay every store of a body at the site that can name its slots.
//
// What the body stored into a slot is stored into what the slot is bound to
// here, under the STORE rule. The value takes along the steps it took in the
// body, so a report of it shows the line in the body that stored.
//
//	fun set(a &mut &Int, b &Int) void { a.* = b }    -- {0,0} receives {1,0}
//	set(&mut y, &z)                                  -- reach(slot of y) grows by {slot of z}
func (g *graph) replayWrites(h *handover) {
	// Many stores of one body hold the same set, and binding it names the same
	// regions each time. A trace keeps the steps of every store apart, so it
	// is built for each one.
	bound := map[string]*Regions{}
	for _, w := range h.callee.effects.Writes {
		key := w.val.key()
		val, known := bound[key]
		if g.trace || !known {
			val = g.none()
			for src := range w.val.each() {
				named := g.bound(h, src)
				if !g.trace {
					val.add(named)
					continue
				}
				for x := range named.each() {
					if !val.has(x) {
						val.put(x, &Hop{prev: named.hop(x), span: base.Span{}, what: "", inside: w.val.hop(src)})
					}
				}
			}
			bound[key] = val
		}
		g.store(g.bound(h, w.into), val, escMutation, h.site.Span(), "")
	}
}

// Make a closure: build the struct holding its captures, replay what the body
// does among them, and return a reference to the struct.
//
// The struct says which closure it belongs to, so a call through the fun
// value is a call to this body. A closure that captured nothing has no
// struct, and its value is the function alone.
//
// Not every call is one this analysis sees: foreign code may hold the fun
// value and call it. Such a call hands over nothing the program knows, so all
// it can do is move what the captures hold. That is replayed here, with the
// body's first parameter bound to the struct and the others to nothing.
//
//	fun[&mut cell, r]() void { cell.* = r }   -- reach(slot of cell) grows by reach(r), under STORE
//
// The struct is built on the frame, or in an arena with `@a.closure()`. On
// the frame it is bounded by the innermost block a capture points into:
// pretending it dies there is what lets a closure that captures a block local
// be used inside the block, while leaving the block with it reports the
// capture.
//
//	fun f() &Int {
//	    mut local = 99
//	    let g = fun[&local]() &Int { local }
//	    g()             -- may point at what the captures point at, the slot of local: rejected
//	}
func (g *graph) reachClosureMake(e *mir.ClosureMake) *Regions { //nolint:funlen // build, then replay
	if len(e.Env.Fields) == 0 {
		return g.just(g.funRegion(e.Fun), nil)
	}
	captured := "captured by a closure here"
	if e.FString {
		captured = "interpolated into an f-string here"
	}
	each := g.reachByPart(e.Env)
	for j := range each {
		each[j] = each[j].step(e.Span(), captured)
	}
	var env *Regions
	if e.Arena != nil {
		env = g.allocate(e, e.Arena, e.Env.Type(), each)
	} else {
		// One literal has one struct of captures on the frame, so it outlives
		// every block the frame contains. A second iteration writes over it,
		// so it dies with the innermost one.
		held := g.fun.Body
		if g.loop != nil {
			held = g.loop
		}
		bounded := false
		storage, made := g.slots[e]
		if made {
			held, bounded = storage[0].scope, storage[0].bounded
		}
		for c := range each.all().each() {
			if c.scope != nil && g.encloses(c.scope, g.cur) && g.encloses(held, c.scope) && c.scope != held {
				held, bounded = c.scope, true
			}
		}
		if !made {
			storage = g.newParts(kindEnv, parts(e.Env.Type()), held)
			g.slots[e] = storage
		}
		moved := storage[0].scope != held
		env = g.none()
		g.funs = true
		for j, r := range storage {
			r.scope, r.bounded, r.fstring, r.fun = held, bounded, e.FString, e.Fun
			g.store(g.just(r, nil), each.part(j), escMutation, e.Span(), "")
			env.put(r, &Hop{prev: nil, span: e.Span(), what: captured, inside: nil})
		}
		// What a capture points at is only known once every walk is done, so
		// an earlier walk may have taken the struct to live longer than it
		// does. It only ever moves to a block further in. A store of the
		// struct that passed before the move is taken back here, and the walk
		// that reports rejects it where it is written.
		//
		//	mut keep = fun() Int { 0 }
		//	{
		//	    let c = 5
		//	    let r = later(&c)       -- nothing is known about `later` on the first walk
		//	    keep = fun[r]() Int { r.* }
		//	}
		if moved {
			g.changed = true
			for _, q := range g.all {
				for _, r := range storage {
					if !g.outlives(r, q) {
						q.reach.remove(r)
					}
				}
			}
		}
	}
	args := make([]Reach, len(e.Fun.Params))
	args[0] = Reach{env}
	h := g.handOver(e, e.Fun, args)
	g.replayWrites(h)
	lumps := g.none()
	for x := range h.callee.effects.Lumps.each() {
		lumps.add(g.bound(h, x))
	}
	g.lump(lumps)
	return env
}

// Call a fun value: a call to every function the value may be.
//
// The value points at the struct holding the captures of a closure, or at a
// function that captured nothing, and both say which function they are. A
// closure body takes the struct as its first argument, so the call binds it
// like any other argument.
//
//	let keep = fun[&mut cell](s &Int) void { cell.* = s }
//	keep(&z)              -- reach(slot of cell) grows by {slot of z}: STORE
//
// The type checker lets a function arrive only at a fun type with its own
// parameter and return types. A region that says another function got into
// the value through storage that is one piece, and it is no function this
// call runs.
//
// A fun value read out of memory a foreign function handed out is a foreign
// function, and nothing is known about what it does.
func (g *graph) reachCallIndirect(e *mir.CallIndirect) Reach {
	callee := g.reach(e.Callee)
	args := make([]Reach, len(e.Args)+1)
	exprs := make([]mir.Expr, len(e.Args)+1)
	exprs[0] = e.Callee
	for i, arg := range e.Args {
		args[i+1], exprs[i+1] = g.reachByPart(arg), arg
	}
	ft := base.Cast[types.FunType](e.Callee.Type().Kind)
	var out Reach
	var called []*mir.Fun
	for r := range callee.each() {
		f := r.fun
		if f == nil || slices.Contains(called, f) || !arrives(f, ft) {
			continue
		}
		called = append(called, f)
		if !f.Closure {
			out = out.union(g.call(e, f, args[1:], exprs[1:]))
			continue
		}
		env := g.none()
		for x := range callee.each() {
			if x.fun == f {
				env.put(x, callee.hop(x))
			}
		}
		args[0] = Reach{env}
		out = out.union(g.call(e, f, args, exprs))
	}
	if callee.has(g.unknown) && carries(e.Type()) {
		out = out.union(Reach{g.just(g.unknown, nil)})
	}
	if ft.NoescapeReturn && carries(e.Type()) {
		confined := g.confine(e, out.all(), ft.NostoreReturn)
		for j := range out {
			out[j].add(confined)
		}
	}
	return out
}

// Reports whether a function can be the one that a call through a fun value of
// the given type runs.
//
// A foreign function always can. A generic one is one function for all its
// type arguments, so its own types do not say which fun types it fits.
//
//	extern("strlen") fun strlen_of<T>(s ffi.Ptr<T>) Int
//	let len = strlen_of.<U8>          -- a `fun(Ptr<U8>) Int` that is `strlen_of`
func arrives(f *mir.Fun, as types.FunType) bool {
	if f.Body == nil {
		return true
	}
	params := f.Params
	if f.Closure {
		params = params[1:]
	}
	if len(params) != len(as.Params) || f.Return != as.Return {
		return false
	}
	for i, p := range params {
		if p.Type != as.Params[i] {
			return false
		}
	}
	return true
}

// Report every flow of the body that its signature forbids.
//
// The effects are the whole evidence. A `noescape` parameter reaching the
// return value or another parameter's storage is one the caller still holds
// after the call returns.
//
//	fun leak(x noescape &Int) &Int { x }
//	fun keep(dst &mut Box, src noescape &Int) void { dst.* = Box(src) }
//
// What a fun value captured is part of the argument it came in with.
//
//	fun call(f noescape fun() &Int) &Int { f() }    -- rejected for an `f` that hands back a capture
//
// A store into what the parameter itself reaches is no escape: the caller
// replays it like any other effect.
//
// A `nostore` parameter is held the other way round. Its storage must not
// receive what came in through another parameter. That is reported at the
// line of the body that stored, with the steps of a store that a called
// function made.
//
//	fun set(dst nostore &mut Box, src &Int) void { dst.r = src }
//	fun relay(dst nostore &mut Box, src &Int) void { set_plain(dst, src) }
func (g *graph) checkFlows() {
	f := g.fun
	for _, part := range g.effects.Returns {
		for _, src := range part.bySlot() {
			p := g.param(src.at)
			if p >= 0 && f.IsNoescape(p) {
				g.reportAt(
					f.Params[p].Origin.Span,
					fmt.Sprintf(
						"noescape parameter %q must not escape through the return value",
						f.Params[p].Name,
					),
					nil,
				)
			}
		}
	}
	for _, w := range g.effects.Writes {
		for _, src := range w.val.bySlot() {
			from, into := g.param(src.at), g.param(w.into.at)
			if from < 0 || from == into {
				continue
			}
			if f.IsNoescape(from) {
				g.reportAt(
					f.Params[from].Origin.Span,
					fmt.Sprintf(
						"noescape parameter %q must not escape through other parameters",
						f.Params[from].Name,
					),
					nil,
				)
			}
			if !f.IsNostore(into) {
				continue
			}
			// What got into the argument can be read there and stored at
			// another place of it. Only the store that let it in is reported.
			//
			//	l.push(r)      -- a later push copies `r` into the grown list
			way := unfold(w.val.hop(src))
			if slices.ContainsFunc(g.effects.Writes, func(other write) bool {
				before := unfold(other.val.hop(src))
				return g.param(other.into.at) == into && 0 < len(before) && len(before) < len(way) &&
					slices.Equal(before, way[:len(before)])
			}) {
				continue
			}
			stored := fmt.Sprintf("what came in through parameter %q", f.Params[from].Name)
			if f.Closure && from == 0 {
				stored = "what the closure captured"
			}
			message := fmt.Sprintf("%s cannot be stored into nostore parameter %q", stored, f.Params[into].Name)
			// The last step that has a text is the store. A store a called
			// function made has no text of its own, and the step before it is
			// the argument handed to that function. A store into a place
			// without a name adds no step at all, so it can only be reported
			// at the parameter.
			steps := w.val.hop(src)
			span := f.Params[into].Origin.Span
			for last := steps; last != nil; last = last.prev {
				if last.what != "" {
					span = last.span
					break
				}
			}
			g.reportAt(span, message, traceLines(steps, span))
		}
	}
}

// Reports whether a value of the type can hold a pointer: a reference, an
// allocator, a raw pointer, a slice, a fun value, or an aggregate holding
// one. A scalar read points at nothing, so `sum + r.*` carries none of r's
// borrow into `sum`.
func carries(t *types.Type) bool {
	return len(pointerLeaves(t)) > 0
}

// The pointer-shaped components a value of the type holds by value: the
// type itself when it is one, else the leaves of its fields, variants or
// elements. Nothing for a scalar.
//
//	struct Env { a &Int, n Int, bs []U8 }    -- [&Int, []U8]
func pointerLeaves(t *types.Type) []*types.Type {
	if t == nil {
		return nil
	}
	var out []*types.Type
	switch k := t.Kind.(type) {
	case types.RefType, types.AllocatorType, types.PtrType, types.SliceType, types.FunType, types.TypeParamType:
		out = []*types.Type{t}
	case types.StructType:
		for _, f := range k.Fields {
			out = append(out, pointerLeaves(f.Type)...)
		}
	case types.UnionType:
		for _, v := range k.Variants {
			out = append(out, pointerLeaves(v)...)
		}
	case types.ArrayType:
		out = pointerLeaves(k.Elem)
	}
	return out
}

// One field of one struct type.
type fieldStep struct {
	of    *types.Type
	field int
}

// One part of a value: the fields that lead to it, outermost first, and its
// type.
type part struct {
	path []fieldStep
	t    *types.Type
}

// The parts a value of the type is told apart by: every field of a struct,
// through the structs it holds by value. Anything else is one part, itself.
//
//	struct Pair { a &Int, n Int }      -- [a, n]
//	struct Wrap { p Pair, s Str }      -- [p.a, p.n, s]
//	&Pair, ?Pair, [2]Pair, Int         -- [itself]
func parts(t *types.Type) []part {
	if made, done := partsMemo.Load(t); done {
		return made.([]part) //nolint:forcetypeassert // parts stores nothing else
	}
	out := []part{{path: nil, t: t}}
	if t != nil {
		if st, isStruct := t.Kind.(types.StructType); isStruct && len(st.Fields) > 0 {
			out = nil
			for i, f := range st.Fields {
				for _, inner := range parts(f.Type) {
					path := append([]fieldStep{{of: t, field: i}}, inner.path...)
					out = append(out, part{path: path, t: inner.t})
				}
			}
		}
	}
	partsMemo.Store(t, out)
	return out
}

// A struct cannot hold itself by value, so the fold terminates and memoizing
// it is only for speed. Programs can be compiled at the same time, and they
// share this map.
var partsMemo sync.Map //nolint:gochecknoglobals

// The parts the storage behind a value of the type is told apart by: those of
// the struct a reference points at. Storage behind anything else is one part.
//
//	&Pair            -- [a, n]
//	[]Pair, &Int     -- [all of it]
func partsBehind(t *types.Type) []part {
	if ref, isRef := t.Kind.(types.RefType); isRef {
		return parts(ref.Elem)
	}
	return parts(nil)
}

// Reports whether writing a value of the type overwrites a union tag held
// inline in the destination: the union itself, or an aggregate carrying one
// by value. Overwriting a reference replaces the pointer, not the union it
// points at.
func embedsUnion(t *types.Type) bool {
	switch k := t.Kind.(type) {
	case types.UnionType, types.TypeParamType:
		return true
	case types.ArrayType:
		return embedsUnion(k.Elem)
	case types.StructType:
		for _, f := range k.Fields {
			if embedsUnion(f.Type) {
				return true
			}
		}
	}
	return false
}

func isSliceType(t *types.Type) bool {
	_, ok := t.Kind.(types.SliceType)
	return ok
}

// The channel a store reports through: a write through a dereference says
// so, and everything else, an element or a field included, is a mutation of
// the variable it hangs off.
func storeChannel(p mir.Place) string {
	switch p := p.(type) {
	case *mir.DerefPlace:
		return escDeref
	case *mir.IndexPlace:
		return storeChannel(p.Base)
	case *mir.FieldPlace:
		if _, viaDeref := p.Base.(*mir.DerefPlace); viaDeref {
			return escMutation
		}
		return storeChannel(p.Base)
	}
	return escMutation
}

// The variable a store narrates as its destination: the local the place
// hangs off, through fields, indexes and dereferences of loaded locals.
// Empty for a compiler temporary, whose store is invisible in the source.
func (g *graph) rootName(p mir.Place) string {
	switch p := p.(type) {
	case *mir.LocalPlace:
		if strings.HasPrefix(p.Local.Name, "__") {
			return ""
		}
		return p.Local.Name
	case *mir.FieldPlace:
		// A closure body gets its captures in a struct behind its first
		// parameter. Each field has the name of the variable it captured.
		//
		//	fun[&mut bag, r]() void { bag.item = r }     -- "stored into `bag` here"
		if g.fun.Closure && p.Base.Type() == base.Cast[types.RefType](g.fun.Params[0].Type.Kind).Elem {
			return base.Cast[types.StructType](p.Base.Type().Kind).Fields[p.Field].Name
		}
		return g.rootName(p.Base)
	case *mir.IndexPlace:
		return g.rootName(p.Base)
	case *mir.DerefPlace:
		return g.valueName(p.Ptr)
	}
	return ""
}

// The variable a value came out of, for the same narration. A value computed
// by a call has no name the reader wrote.
func (g *graph) valueName(e mir.Expr) string {
	switch e := e.(type) {
	case *mir.Load:
		return g.rootName(e.Place)
	case *mir.Block:
		// Lowering evaluates a materialized value in a wrapper block, which
		// is not something the reader wrote.
		if len(e.Exprs) > 0 {
			return g.valueName(e.Exprs[len(e.Exprs)-1])
		}
	}
	return ""
}

// One diagnostic prints at most this many trace lines.
//
// A longer flow elides the middle. It keeps the borrow and the first hops,
// and it keeps the last three steps. The store that a report is about is
// among those, also when a called function made it. The rendered lines call
// themselves steps, which is why the elision marker reads `... N more steps`.
const (
	traceMaxSteps = 8
	traceEndSteps = 3
)

// Report every region of a value that `dies` accepts.
//
// An anchored region reports at its borrow. An unanchored one (an arena, a
// closure env, an arm) reports at the site, and only when no anchored region
// dies there too: that borrow already says where the storage lives.
func (g *graph) escapes(val *Regions, dies func(*Region) bool, channel string, site base.Span) {
	anchored := false
	for x := range val.each() {
		if dies(x) && x.anchor != nil {
			anchored = true
			g.escape(x, val.hop(x), channel, site)
		}
	}
	if anchored {
		return
	}
	for x := range val.each() {
		if dies(x) {
			g.escape(x, val.hop(x), channel, site)
			return
		}
	}
}

// Report one region, once. Reach forms a graph a program can make cyclic (a
// closure stored into the variable it captured by value reaches its own
// captures), so the walk through a closure's captures below remembers where
// it has been.
func (g *graph) escape(r *Region, hop *Hop, channel string, site base.Span) {
	g.escapeSeen(r, hop, channel, site, map[*Region]bool{})
}

// Emit one escape diagnostic for region r, which the value reached through
// hop.
//
// The primary line blames the borrow that created the escaping region and
// falls back to the escape site for a region no borrow anchored. A closure
// env that dies with its frame says so instead of naming a reference, since
// there is none for the reader to find. An env bounded by a capture has
// nothing to say of its own. Both report each capture dying with them.
func (g *graph) escapeSeen(r *Region, hop *Hop, channel string, site base.Span, seen map[*Region]bool) {
	if seen[r] {
		return
	}
	seen[r] = true
	if r.kind != kindEnv || !r.bounded {
		message := fmt.Sprintf("reference escaping its allocation scope (%s)", channel)
		span := site
		switch {
		case r.kind == kindEnv:
			// The message names the captures and not the closure. The value that
			// leaves may also be a reference into them that a call handed back.
			inLoop := r.scope != g.fun.Body
			switch {
			case r.fstring && inLoop:
				message = "an f-string cannot outlive the loop iteration it is written in (%s): " +
					"build a Str from it with .build(@a)"
			case r.fstring:
				message = "an f-string cannot outlive the function it is written in (%s): " +
					"build a Str from it with .build(@a)"
			case inLoop:
				message = "the captures of a closure cannot outlive the iteration they live in (%s): " +
					"box the closure with Arena.closure()"
			default:
				message = "the captures of a closure cannot outlive the frame they live on (%s): " +
					"box the closure with Arena.closure()"
			}
			message = fmt.Sprintf(message, channel)
		case r.anchor != nil:
			span = *r.anchor
		}
		escaped := &Hop{prev: hop, span: site, what: "escapes here", inside: nil}
		g.reportAt(span, message, traceLines(escaped, span))
		r.escaped = true
	}
	if r.kind != kindEnv {
		return
	}
	for _, capture := range r.whole {
		for c := range capture.reach.each() {
			if c.scope != nil && g.encloses(r.scope, c.scope) {
				g.escapeSeen(c, spliceHops(capture.reach.hop(c), hop), channel, site, seen)
			}
		}
	}
}

// Continue a capture's steps with the steps its closure took after the
// literal: the capture's history ends at "captured by a closure here", and
// the closure's begins there.
func spliceHops(capture, closure *Hop) *Hop {
	var after []*Hop
	for h := closure; h != nil && h.prev != nil; h = h.prev {
		after = append(after, h)
	}
	out := capture
	for i := len(after) - 1; i >= 0; i-- {
		out = &Hop{prev: out, span: after[i].span, what: after[i].what, inside: after[i].inside}
	}
	return out
}

// Append one diagnostic, dropping a repeat of the same message at the same
// span.
//
// The graph that a function has for no function handed in reports first. So a
// report of another graph is one that the functions handed in bring about,
// and it starts with how they got there.
func (g *graph) reportAt(span base.Span, message string, notes []string) {
	key := reportKey{span: span, message: message}
	if g.reported[key] {
		return
	}
	g.reported[key] = true
	d := base.NewDiagnostic(span, "%s", message)
	d.Notes = append(g.handedNotes(), notes...)
	g.diags = append(g.diags, *d)
}

// Say how the functions of this graph were handed in: one note for every call
// on the way, the outermost first.
//
//	pass_on(keep, &mut last)     -- `keep` is handed to `pass_on` here
//	each(f, dst)                 -- `keep` is handed to `each` here
//
// A closure has no name the reader wrote, and neither has the closure an
// f-string is lowered to. Both are a fun value here.
func (g *graph) handedNotes() []string {
	var notes []string
	for at := g; at.handed != nil; at = at.handed.by {
		var funs []*mir.Fun
		var what []string
		unnamed := 0
		for _, h := range at.handed.funs {
			if slices.Contains(funs, h.fun) {
				continue
			}
			funs = append(funs, h.fun)
			if h.fun.Closure {
				unnamed++
			} else {
				what = append(what, fmt.Sprintf("`%s`", h.fun.Name))
			}
		}
		switch {
		case unnamed == 1:
			what = append(what, "a fun value")
		case unnamed > 1:
			what = append(what, fmt.Sprintf("%d fun values", unnamed))
		}
		list, verb := what[len(what)-1], "is"
		if len(what) > 1 {
			list = strings.Join(what[:len(what)-1], ", ") + " and " + list
		}
		if len(funs) > 1 {
			verb = "are"
		}
		label := fmt.Sprintf("%s %s handed to `%s` here", list, verb, at.fun.Name)
		if literal, isLiteral := at.handed.at.(*mir.ClosureMake); isLiteral {
			label = fmt.Sprintf("a closure captures %s here", list)
			if literal.FString {
				label = fmt.Sprintf("an f-string interpolates %s here", list)
			}
		} else if at.fun.Closure {
			label = fmt.Sprintf("%s %s handed to a called fun value here", list, verb)
		}
		notes = append(noteLines(at.handed.at.Span(), label), notes...)
	}
	return notes
}

// Render the steps of a history as a trace, oldest first.
//
// A trace that never leaves the primary line would only restate the
// diagnostic and yields nil.
func traceLines(hop *Hop, primary base.Span) []string {
	steps := unfold(hop)
	interesting := false
	for _, s := range steps {
		if !isSameLine(s.span, primary) {
			interesting = true
		}
	}
	if !interesting {
		return nil
	}
	// Frames on one line differ only by column, so each keeps its span and is
	// rendered with the caret that tells them apart. A step the trace already
	// took is dropped: a value that went around a loop, or through a call and
	// back into the storage it came from, retells the same steps, and the
	// reader needs each of them once.
	type frame struct {
		head string
		span base.Span
	}
	frames := make([]frame, 0, len(steps))
	seen := map[string]bool{}
	for _, s := range steps {
		head := fmt.Sprintf("%s: %s", s.span.String(), s.what)
		if seen[head] {
			continue
		}
		seen[head] = true
		frames = append(frames, frame{head, s.span})
	}
	if len(frames) > traceMaxSteps {
		elided := len(frames) - traceMaxSteps + 1
		end := slices.Clone(frames[len(frames)-traceEndSteps:])
		marker := frame{fmt.Sprintf("... %d more steps", elided), base.Span{}}
		frames = append(frames[:traceMaxSteps-traceEndSteps-1], marker)
		frames = append(frames, end...)
	}
	out := make([]string, 0, len(frames)*3+1)
	out = append(out, "trace:")
	for _, f := range frames {
		out = append(out, "  "+f.head)
		if f.span.Source == nil {
			continue
		}
		for l := range strings.SplitSeq(strings.TrimRight(f.span.StringWithSource(0), "\n"), "\n") {
			out = append(out, "    "+l)
		}
	}
	return out
}

// The steps of a history, oldest first. A hop that stands for another history
// has that history's steps in its place.
//
//	borrowed here
//	passed to `set` here
//	stored into `a` here       -- inside `set`
//	escapes here
func unfold(hop *Hop) []*Hop {
	var out []*Hop
	for h := hop; h != nil; h = h.prev {
		if h.what != "" {
			out = append(out, h)
			continue
		}
		inner := unfold(h.inside)
		slices.Reverse(inner)
		out = append(out, inner...)
	}
	slices.Reverse(out)
	return out
}

func isSameLine(a, b base.Span) bool {
	if a.Source != b.Source {
		return false
	}
	ra, _ := a.StartPos()
	rb, _ := b.StartPos()
	return ra == rb
}
