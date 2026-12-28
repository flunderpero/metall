// Package mir is the fully explicit program the code generator consumes.
// Where HIR still contains type-dependent sugar, MIR contains decisions:
//
//   - Every expression carries its semantic type.
//   - Every call names its concrete target function, with the method receiver
//     injected and defaulted arguments filled in at the call site.
//   - Every local variable is a numbered slot in its function; names survive
//     only for dumps.
//   - Runtime-implemented prelude functions (DebugIntern.print_*, panic_)
//     become calls to functions with Runtime=true whose Name is exactly the
//     symbol builtins.ll defines.
//
// Nothing downstream resolves names, re-derives types, or dispatches on
// syntax. Lowering (lower.go) turns typed HIR into MIR; irgen maps MIR nodes
// 1:1 onto LLVM constructs.
package mir

import (
	"math/big"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/types"
)

type Program struct {
	// Funs holds every function to emit, the main function first.
	Funs []*Fun
	// Runtime holds declaration-only functions implemented by the runtime
	// (builtins.ll); calls reference them like any other Fun.
	Runtime []*Fun
	// Enums holds one constant associated-data table per enum family (a
	// standalone closed enum, or an open root with every subset's variants).
	// EnumData reads resolve through these.
	Enums []*EnumTable
	// Abstract holds one pseudo-instance per generic function no call site
	// ever demanded: its body lowered with every type parameter bound to one
	// opaque stand-in type. Lifetime analysis reads them so a never-called
	// generic's scope-local escapes still surface; gen never sees them,
	// because the stand-in has no runtime meaning.
	Abstract []*Fun
	// Globals holds the module-level lets some place borrows, in the order
	// ConstInit fills them.
	Globals []*Global
	// ConstInit fills every Global before main's body runs. It is nil when
	// the program has no Globals.
	ConstInit *Fun
	// Exports holds every `export <c_name> = <fun>` declaration: a function
	// that also gets an unmangled entry point so a C or JavaScript host can
	// call it.
	Exports []*Export
}

// Export is one function exposed to a host under an unmangled symbol.
type Export struct {
	// Name is the symbol the host binds, exactly as written.
	Name string
	// Fun is the emitted function the entry point forwards to.
	Fun *Fun
}

// Global is one module-level `let`'s storage.
//
// A module-level let has no storage of its own: every use inlines its
// initializer. Borrowing one needs an address that outlives every function,
// so the first borrow gives the let a Global, and ConstInit writes the same
// initializer into it once.
//
//	let x = 42
//	fun get() &Int { &x }   -- &x is the address of x's Global
type Global struct {
	Name   string
	Type   *types.Type
	Origin base.Origin
}

// EnumTable is one enum family's associated-data table: a constant global
// with one assoc-struct row ({debug_name Str, tag Backing, params...}) per
// variant. Rows follow declaration order for a closed enum and discriminant
// order for an open pool; gen maps a discriminant to its row index.
type EnumTable struct {
	// Enum is the family owner: the standalone closed enum or the open root.
	Enum *types.Type
	Rows []*EnumRow
}

// EnumRow is one variant's row. Fields parallels the family's assoc struct
// and holds constants only (the checker restricted associated values to
// constant-buildable expressions), so gen emits the row as a constant
// initializer.
type EnumRow struct {
	Tag    *big.Int
	Fields []Expr
}

type Fun struct {
	// Name is the symbol the function is emitted as (module-qualified for
	// user functions, the bare runtime or extern symbol for Runtime funs).
	Name    string
	Params  []*Local // the leading Locals, one per parameter
	Return  *types.Type
	Locals  []*Local // every slot the body uses, including params
	Body    *Block   // nil for Runtime funs
	Main    bool
	Runtime bool
	// Extern marks a Runtime fun that names an external symbol (an `extern
	// fun` of a runtime module) instead of one builtins.ll defines: gen emits
	// an LLVM declare for it unless the runtime files already provide the
	// symbol.
	Extern bool
	// Variadic is the position of an Extern's `...` in Params, nil for a fun
	// without one. C receives the parameters after it the way it receives
	// variadic arguments.
	Variadic *int
	// Closure marks a lowered closure body: Params[0] is the pointer to its
	// env struct, the context slot every indirect call passes first (before
	// an aggregate return's sret slot).
	Closure bool
	// Noescape carries the declaration's `noescape` annotations, one flag per
	// entry of Params (nil when no parameter is annotated). A closure's env
	// parameter leads the list and is never annotated.
	Noescape []bool
	// Nostore carries the declaration's `nostore` annotations the same way.
	Nostore []bool
	// NoescapeReturn marks a `noescape` return type. These flags exist only
	// for lifetime analysis; the emitted code does not depend on them.
	NoescapeReturn bool
	// NostoreReturn marks a `nostore` return type in the same way.
	NostoreReturn bool
	TailReturn    TailReturn
	Origin        base.Origin
	// The uses of a local that a move of a value has to answer for. Like the
	// noescape flags they exist only for lifetime analysis: the emitted code
	// does not depend on them.
	MoveUses []MoveUse
}

// This record holds a use of a local that a move of a value has to answer for.
//
// The use may run once the value is gone, or the expression that moves the
// value read it before and still holds it (Earlier).
//
//	let r = &conn
//	send(conn)       -- MovedAt, of Moved `conn`
//	r.close()        -- UsedAt, of User `r`
//
// A field of a local can move by itself. Path holds the fields that lead
// from the local to it then, each after a dot:
//
//	send(pair.left)  -- Moved `pair`, Path ".left"
//
// The move is such a use too, because the value goes on with what it points
// at (Self). User and Moved are the same local then.
//
// A value that the moving expression holds has no name. User is the local
// that lowering made for it then (Held):
//
//	keep(conn.label(), conn)   -- UsedAt and User are of `conn.label()`
//
// A generic function may move a value only for some of its type arguments.
// Such a move names the use that is to blame for it (AskedAt), and the
// instance that this use asked for (Instance). The use is the first one,
// coming from code that is not generic, that gives a function a type that
// cannot be copied:
//
//	fun forward<T>(x T) void { send(x) }   -- a move in `forward<Conn>` only
//	fun relay<T>(x T) void { forward(x) }  -- hands its own type on
//	relay(Conn(3))                         -- AskedAt, of Instance `relay<Conn>`
type MoveUse struct {
	Moved   *Local
	Path    string
	MovedAt base.Span
	User    *Local
	UsedAt  base.Span
	Earlier bool
	Held    bool
	Self    bool
	// This field is nil for a move that the function makes whatever its type
	// arguments are. It is also nil where nothing calls the code and no
	// function got a type that cannot be copied, so no use is to blame.
	Instance *Fun
	AskedAt  base.Span
}

// The implicit return of a function body's last expression: where it is,
// and whether an error leaving through it was raised there or came out of a
// call and is only being forwarded.
//
//	fun f() !Int { Err.x }   -- Origin at `Err.x`, Propagates false
//	fun f() !Int { g() }     -- Origin at `g()`, Propagates true
//
// Both exist for error tracing. The distinction is written in the surface
// syntax, so HIR reads it there and hands it down rather than letting a
// later stage guess it back out of lowered code.
type TailReturn struct {
	Origin     base.Origin
	Propagates bool
}

// IsNoescape reports whether the parameter at index i is `noescape`.
func (f *Fun) IsNoescape(i int) bool {
	return i < len(f.Noescape) && f.Noescape[i]
}

// IsNostore reports whether the parameter at index i is `nostore`.
func (f *Fun) IsNostore(i int) bool {
	return i < len(f.Nostore) && f.Nostore[i]
}

// Local is one stack slot of a function: a parameter, a let binding, or a
// synthesized temporary. Codegen allocates each exactly one alloca.
type Local struct {
	Index  int
	Name   string // for dumps only
	Type   *types.Type
	Origin base.Origin
	// DeclaredIn is the scope block the local belongs to, nil for a
	// parameter, which lives for the whole function. A binding written in a
	// loop or arm header belongs to the body it is bound for, not to the
	// block that header stands in. Storage analysis reads this instead of
	// taking the first block that touches the local for its declaration.
	DeclaredIn *Block
}

// Expr is a typed MIR expression. Statement-like forms are void-typed
// expressions, mirroring HIR and the surface language.
type Expr interface {
	Type() *types.Type
	Origin() base.Origin
	Span() base.Span
	// Reports the expression's attributes and children (describe.go).
	// Requiring it here is what keeps a new expression kind from compiling
	// until the printer, the walk and the monomorphism check can all read it.
	describe(v visitor)
}

// node implements the Expr plumbing every MIR node embeds.
type node struct {
	Typ *types.Type
	at  base.Origin
}

func (n node) Type() *types.Type   { return n.Typ }
func (n node) Origin() base.Origin { return n.at }
func (n node) Span() base.Span     { return n.at.Span }

func newNode(t *types.Type, origin base.Origin) node {
	return node{t, origin}
}

type Block struct {
	node
	Exprs []Expr
	// Scope marks a block that is a lexical scope of the source program (a
	// function body, a source block, a branch, loop, or match-arm body), as
	// opposed to a wrapper lowering synthesized to sequence statements.
	// Storage declared in a Scope block dies when the block exits, the
	// boundary lifetime analysis enforces.
	Scope bool
}

// Place is a storage location: a local slot, a field of a place, or the
// pointee of a reference. Reading and writing places is explicit: Load
// reads, Store writes, AddrOf takes the address.
type Place interface {
	Type() *types.Type
	Origin() base.Origin
	isPlace()
	describe(v visitor) // like Expr.describe
}

type LocalPlace struct {
	node
	Local *Local
}

func (*LocalPlace) isPlace() {}

// GlobalPlace is a module-level let's storage, filled once by the program's
// const-init function and alive for the whole run.
type GlobalPlace struct {
	node
	Global *Global
}

func (*GlobalPlace) isPlace() {}

// FieldPlace is one field of a struct place. Field indexes the struct
// type's Fields; the node's type is the field's type.
type FieldPlace struct {
	node
	Base  Place
	Field int
}

func (*FieldPlace) isPlace() {}

// DerefPlace is the pointee of a reference value (`ptr.*`) or of a raw ffi
// pointer (PtrMut.read/write lower to a Load/Store through it); the node's
// type is the pointee type. Writing through it requires a `&mut` ref or a
// PtrMut, which the checker enforced.
type DerefPlace struct {
	node
	Ptr Expr
}

func (*DerefPlace) isPlace() {}

// IndexPlace is one element of an array or slice place: Base's type decides
// the address computation (into the array storage directly, or through the
// slice header Base holds). The node's type is the element type. The bounds
// check is part of the place's meaning, because Metall has no unchecked
// indexing: computing the address panics with "index out of bounds" (at
// this node's origin) unless 0 <= Index < length, the length being the
// array type's static Len or the slice header's. Unchecked drops the check
// and exists only for accesses lowering itself proved in range (the for-in
// index loop, whose counter is bounded by the same length).
type IndexPlace struct {
	node
	Base      Place
	Index     Expr
	Unchecked bool
}

func (*IndexPlace) isPlace() {}

// Load reads a place: a scalar load for scalars, the address itself for
// aggregates (aggregates travel as pointers).
type Load struct {
	node
	Place Place
}

// Store writes Value into a place.
type Store struct {
	node  // void
	Place Place
	Value Expr
}

// AddrOf is `&place` / `&mut place`, typed as the ref type.
type AddrOf struct {
	node
	Place Place
	Mut   bool
}

// StructMake constructs a struct value, typed as the struct, fields in
// declaration order.
type StructMake struct {
	node
	Fields []Expr
}

// UnionMake wraps a variant value into a union, typed as the union. Tag is
// the variant's declaration index. Every union auto-wrap the checker decided
// becomes this node, so nothing downstream re-derives coercions. A nil Value
// is the tag-only form with a zero payload; it appears only in enum tables
// (the None cell of an omitted optional associated value), so gen renders it
// exclusively as a constant.
type UnionMake struct {
	node
	Value Expr
	Tag   int
}

// ArrayMake constructs an array value, typed as the array, elements in
// order. Const marks a compile-time-constant array of an immutable type: gen
// emits it as one shared immutable global and the node's value is that
// global, so a subslice of the literal outlives the enclosing function. A
// Const array is only ever read; binding or storing it copies like any
// aggregate. The checker decides immutability and lowering decides
// constancy, so the flag is set only when every element is a constant node.
type ArrayMake struct {
	node
	Elems []Expr
	Const bool
}

// Reports whether gen can write the expression into a constant initializer.
//
// Only a literal and an aggregate built entirely out of literals have a
// constant form. Every other node computes its value at run time, however
// constant the source it came from looked, and putting one where gen expects
// an initializer has no rendering at all. A union is deliberately not in the
// list: gen renders a constant union by re-reading its payload as machine
// words, which it can only do for a payload that holds no array.
func isConstNode(e Expr) bool {
	switch e := e.(type) {
	case *IntConst, *FloatConst, *BoolConst, *StrConst:
		return true
	case *StructMake:
		for _, field := range e.Fields {
			if !isConstNode(field) {
				return false
			}
		}
		return true
	case *ArrayMake:
		for _, elem := range e.Elems {
			if !isConstNode(elem) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// ArrayFill is `[N of v]`: an array of Len elements, Value evaluated once
// and copied into every slot. A nil Value is the unsafe `[N uninit T]`
// form: the storage is allocated and left uninitialized.
type ArrayFill struct {
	node
	Len   int64
	Value Expr
}

// EmptySliceMake is the empty slice `[]`: a {null, 0} header, typed as the
// slice type the checker inferred from context.
type EmptySliceMake struct {
	node
}

// Len is `.len`: Value is the plain array or slice value, never a reference
// (lowering dereferences first). An array's length is its type's static
// Len; a slice's is loaded from the header. Value is evaluated either way,
// so its effects happen.
type Len struct {
	node
	Value Expr
}

// SliceMake is subslicing, `xs[lo..hi]` with every decision made: Base is
// the plain array or slice value (never a reference), and Lo and Hi are
// always present, Int-typed, and exclusive. Lowering filled the defaults
// (0, the base's length) and folded an inclusive `..=` into Hi. Building
// the header panics with "slice out of bounds" (at this node's origin)
// unless 0 <= Lo <= Hi <= length; the result is {base data + Lo, Hi - Lo},
// typed as the slice type the checker decided (its Mut carries the place
// mutability rule).
type SliceMake struct {
	node
	Base Expr
	Lo   Expr
	Hi   Expr
}

type If struct {
	node
	Cond Expr
	Then *Block
	Else *Block
}

// A match or a `when` with every decision made: dispatch on the subject to
// the case listing its tag, then run that case's candidates in order.
//
// A candidate binds before its guard runs. A false guard falls through to the
// next candidate, and past the last one to Else (no Else means the dispatch
// is exhaustive and falling through is impossible). The subject is evaluated
// once, and gen picks the dispatch by its type:
//
//   - A union is an aggregate, so its value is the union's address and the
//     i64 tag field dispatches, with Tags as variant indexes.
//   - An enum is a scalar. The value itself dispatches, and Tags hold the
//     variants' actual discriminants.
//   - An integer or a Bool, the subject of a `when`, dispatches the same way,
//     and Tags hold the values the arms list, a Bool as 0 or 1. A `when` that
//     cannot list them is no Switch but a chain of Ifs.
//
// A `&U`/`&mut U` subject's ref value is the same storage address (gen loads
// the enum discriminant through it), so references dispatch identically.
//
// Arms regroup into cases by candidate chain: a tag's chain is the
// source-ordered list of arms whose patterns include that tag, and tags with
// identical chains share one case. A plain or-pattern is one case with
// several tags; guarded same-tag arms are one case with several candidates:
//
//	match u {                        Switch
//	case Int n if n > 0: A               case [Int]: (n, if n > 0, A), (B)
//	case Int: B                          case [Str, Bool]: (C)
//	case Str or Bool: C
//	}
//
// When an or-pattern's tags overlap another arm's (possible only with a
// guard on one of them), the chains differ per tag, each tag gets its own
// case, and the shared arm appears as a candidate of each: correct dispatch
// over code size for a form that in practice does not occur.
type Switch struct {
	node
	Subject Expr
	Cases   []*SwitchCase
	Else    *SwitchElse // nil if the cases are exhaustive
}

type SwitchCase struct {
	// Tags are what this case handles: union variant indexes, enum
	// discriminant values, or the integers a `when` lists.
	Tags       []int
	Candidates []*SwitchCandidate
}

// SwitchCandidate is one arm reachable under its case's tags. Binding (nil
// for a bindingless arm) is initialized before the guard runs: with the
// storage address for BindRef (ref subjects), by copying otherwise, from the
// whole subject for BindSubject (an or-pattern binding) and from the variant
// payload else. An enum binding always takes the scalar subject value (its
// static type may narrow to a subset, the value is the same discriminant).
type SwitchCandidate struct {
	Binding     *Local
	BindRef     bool
	BindSubject bool
	// Discr, nil for an arm that takes the whole variant, narrows the
	// candidate to some variants of an enum the union variant holds. It is
	// tested before the binding is initialized, and a miss falls through to
	// the next candidate exactly like a false guard.
	Discr *SwitchDiscr
	Guard Expr // nil = unconditional
	Body  *Block
}

// SwitchDiscr is a candidate's test on the enum stored in its union
// variant's payload, what `case Color.red:` inside a `union U = Int | Color`
// dispatch comes down to. Enum is the enum type read out of the payload,
// which gives the read its width, and Values are the discriminants the
// candidate accepts.
//
// A union dispatch only ever reaches the variant, so the enum inside it needs
// this second test. Tags that carry one never share a case with other tags,
// because the test reads a payload only that one variant holds.
type SwitchDiscr struct {
	Enum   *types.Type
	Values []int
}

// SwitchElse runs when no candidate accepted the subject. Its binding takes
// the whole subject, or, with BindSubject false, the payload of the single
// variant the cases left uncovered (the checker narrowed its type).
type SwitchElse struct {
	Binding     *Local // nil if the else binds nothing
	BindRef     bool
	BindSubject bool
	Body        *Block
}

type Loop struct {
	node // void
	Body *Block
}

type Break struct {
	node // never
}

type Continue struct {
	node // never
}

type Return struct {
	node  // never
	Value Expr
	// Propagates marks a return that forwards an error it received rather
	// than raising one here, which is what error tracing records as one more
	// frame instead of the start of a new trace.
	Propagates bool
}

// Panic aborts the program: the runtime prints "<loc>: <msg>" to stderr and
// traps, with no unwinding, so no defer body runs. Message is the Str
// message value; the location string renders from this node's origin span.
// Surface `panic(msg)` calls lower to this node, and gen's own bounds checks
// end in the same runtime @panic.
type Panic struct {
	node    // never
	Message Expr
}

// ArenaCreate builds a fresh arena (`Arena()`) and yields its header pointer,
// the allocator value. The header and the first page's buffer are stack slots
// gen sizes from IROpts, so the node itself carries nothing. Lowering arms one
// ArenaDestroy for every construction, so each arena's page chain is freed
// when its scope exits.
type ArenaCreate struct {
	node
}

// ArenaDestroy frees every overflow page of the arena Arena evaluates to
// (the header pointer; the header and first page live on the stack). It is
// a synthesized defer: lowering arms one per ArenaCreate in the enclosing
// block's defer list, so the existing duplication rules place it at every
// scope exit, interleaved with user defers in arming order.
//
// gen emits a plain call for it, so it is a node only because ArenaCreate
// reuses its entry-block slots on a second pass through the same scope, which
// holds only if the destroy that frees the previous pages runs on every exit.
type ArenaDestroy struct {
	node  // void
	Arena Expr
}

// ArenaSub is `@a.arena()`: create an arena inside the arena Arena evaluates
// to and yield its header pointer. The header and the first page live in the
// parent. No ArenaDestroy is armed for it, because the parent's frees its pages.
type ArenaSub struct {
	node
	Arena Expr
}

// ArenaAlloc is `@a.new(v)`: allocate sizeof(v) bytes from the arena, store
// Value into them, and yield the allocation, typed `&mut T`. gen stores a
// StructMake Value field by field straight into the allocation instead of
// materializing it first.
type ArenaAlloc struct {
	node
	Arena Expr
	Value Expr
}

// ArenaSliceNew is `@a.slice(len, default)`: allocate Len elements from the
// arena and yield the slice over them, typed `[]mut T`. Every element is
// initialized with Default; a nil Default is the unsafe `slice_uninit` form
// and leaves the memory as the arena handed it out.
type ArenaSliceNew struct {
	node
	Arena   Expr
	Len     Expr
	Default Expr
}

// ArenaGrow is `@a.grow(s, new_len, default)`: grow slice Slice to NewLen
// elements via runtime$arena.arena_realloc (which extends in place when s is
// the arena's last allocation and copies otherwise) and yield the new slice,
// typed `[]mut T`. The new elements [s.len..NewLen) are initialized with
// Default; nil Default is the unsafe `grow_uninit` form.
type ArenaGrow struct {
	node
	Arena   Expr
	Slice   Expr
	NewLen  Expr
	Default Expr
}

// PtrToInt is ffi's Ptr.as_u64/PtrMut.as_u64: the pointer value as a U64.
type PtrToInt struct {
	node
	Value Expr
}

// PtrNull is ffi's PtrMut.null: the null pointer, typed as the ptr type.
type PtrNull struct {
	node
}

// PtrCast reinterprets one pointer-shaped value as another pointer-shaped
// type (ffi's cast_ptr/as_ptr/ref_ptr, and fun_ptr between fun values and
// FunPtr): references and raw pointers share the IR representation, fun
// values and FunPtr the fat-pointer one, so the value passes through and
// only the node's type changes.
type PtrCast struct {
	node
	Value Expr
}

// PtrOffset is ffi's PtrMut.offset: Ptr advanced by Offset elements of the
// pointee type (the node's type is the same ptr type, its Elem gives the
// stride).
type PtrOffset struct {
	node
	Ptr    Expr
	Offset Expr
}

// SlicePtr is ffi's slice_ptr: the data pointer out of a slice header.
type SlicePtr struct {
	node
	Slice Expr
}

// PtrAsSlice is ffi's Ptr.as_slice/PtrMut.as_slice: a slice header {data,
// len} built from the raw pointer, typed as the slice type the checker
// decided. Neither the length nor the data's lifetime is verified; the
// caller vouches for both.
type PtrAsSlice struct {
	node
	Ptr Expr
	Len Expr
}

// TypeLayout is ffi's sizeof<T>/alignof<T>: the store size (or, with Align,
// the alignment) of Of in bytes, an Int constant gen computes from the
// target's layout rules.
type TypeLayout struct {
	node
	Of    *types.Type
	Align bool
}

// Asm is std.asm's asm: inline assembly for the target's CPU. Values is the
// [n]U64 that goes in, and the node's value is the [n]U64 that comes back.
//
// In Code, `{0}` is the register of the first value. A brace that names no
// value is part of the assembly.
type Asm struct {
	node
	Code    string
	Values  Expr
	Scratch []string
}

// Call invokes a concrete function. Args are complete: receiver first if the
// surface call was a method call, defaults already filled in.
type Call struct {
	node
	Fun  *Fun
	Args []Expr
}

// FunValue is a named non-capturing function used as a value, typed as its
// fun type. Codegen materializes it as the fat pointer {wrapper, null ctx}.
type FunValue struct {
	node
	Fun *Fun
}

// ClosureMake constructs a closure value, typed as its fun type: the fat
// pointer {Fun, ctx}, ctx pointing at the capture environment. Env is an
// ordinary StructMake of the closure's synthesized env struct (__env_N, one
// field per capture in declaration order: the captured value for a by-value
// capture, `&T`/`&mut T` of the captured place for a ref capture, the raw
// arena pointer for an allocator). The env being a real struct with real
// fields is what gives lifetime analysis field-sensitive deref chains
// through closure contexts. gen materializes it as {i64 size, env}: the size
// prefix (8 + env bytes) lets the runtime's ctx-copy helper relocate a
// context it only has the ctx pointer to. Arena is nil for a plain closure,
// whose context lives in the constructing frame; `@a.closure(lit)` sets it,
// and gen then boxes the context into the arena (via __fun_ptr_ctx_copy in
// builtins.ll), so the value stays valid for as long as the arena.
type ClosureMake struct {
	node
	Fun   *Fun
	Env   *StructMake
	Arena Expr
	// Whether this is the closure an f-string was lowered to. It exists only
	// so that a diagnostic can speak of the f-string the user wrote.
	FString bool
}

// CallIndirect invokes a fun-typed value: load the fat pointer, call the fn
// half with the ctx half as the leading argument. Args are positional and
// complete (indirect calls have no named arguments or defaults).
type CallIndirect struct {
	node
	Callee Expr
	Args   []Expr
}

// EnumFromTag is std.enums' from_tag<T>(tag): Some(tag as T) when Value is
// one of T's discriminants, else None. Every decision is on the node: Tags
// is the valid set (the same set enums.variants lists for T), and SomeTag and
// NoneTag are the variant slots of the ?T option union the node is typed
// as. gen dispatches Value over Tags and fills the option accordingly; the
// accepted value passes through unchanged, it already is the enum value.
type EnumFromTag struct {
	node
	Value   Expr
	Tags    []*big.Int
	SomeTag int
	NoneTag int
}

// EnumData reads a generated member of an enum value (`c.debug_name`,
// `c.tag`, an associated-data field): gen maps the value's discriminant to
// its row in the family's EnumTable and loads the field. Value is always the
// plain enum value (lowering dereferences a `&E` subject first); Field
// indexes the family's assoc struct, and the node's type is the field's
// type.
type EnumData struct {
	node
	Value Expr
	Field int
}

type IntConst struct {
	node
	Value *big.Int
}

type FloatConst struct {
	node
	Value float64
}

type BoolConst struct {
	node
	Value bool
}

type StrConst struct {
	node
	Value string
}

// BinOp is a strict binary operation. There is deliberately no And/Or:
// short-circuiting is control flow and does not exist in MIR (HIR's
// `and`/`or` lower to ifs).
type BinOp string

const (
	BinOpAdd     BinOp = "+"
	BinOpSub     BinOp = "-"
	BinOpMul     BinOp = "*"
	BinOpDiv     BinOp = "/"
	BinOpMod     BinOp = "%"
	BinOpWrapAdd BinOp = "+%"
	BinOpWrapSub BinOp = "-%"
	BinOpWrapMul BinOp = "*%"
	BinOpEq      BinOp = "=="
	BinOpNeq     BinOp = "!="
	BinOpLt      BinOp = "<"
	BinOpLte     BinOp = "<="
	BinOpGt      BinOp = ">"
	BinOpGte     BinOp = ">="
	BinOpBitAnd  BinOp = "&"
	BinOpBitOr   BinOp = "|"
	BinOpBitXor  BinOp = "^"
	BinOpShl     BinOp = "<<"
	BinOpShr     BinOp = ">>"
)

type UnOp string

const (
	UnOpNot    UnOp = "not"
	UnOpNeg    UnOp = "-"
	UnOpBitNot UnOp = "~"
)

// An arithmetic, comparison, or bitwise operation.
//
// Operand types are known and equal, so codegen picks the instruction from
// the type alone.
//
// `==` and `!=` are the only operators that take more than a scalar. Two Str,
// slice or array values are equal when they have the same length and every
// element equals the one at its index, by this same rule:
//
//	"ab" == "ab"              -- true
//	[1.0, 2.0] == [1.0, 2.5]  -- false
//
// Integer arithmetic comes in two operator families the node carries as-is:
// the checked `+ - * / %` and the wrapping `+% -% *%`. The wrapping family
// never checks, by definition. The checked family's runtime checks split in
// two, and the split is unlike the bounds checks, which are unconditional
// semantics of their nodes (an optimizer may erase a bounds check it proves
// unneeded, which is invisible; no level turns them off):
//
//   - Overflow checks are an opt-level emission policy
//     (gen.IROpts.ArithmeticOverflowCheck): emitted at
//     -opt none and safe, elided at fast, where the bare LLVM instruction
//     remains and the operation visibly wraps or is undefined. `+ - *`
//     panic "integer overflow" when the result does not fit the operand
//     type; signed `/ %` panic "integer overflow" on INT_MIN / -1 (the one
//     division that overflows); `<< >>` panic "shift count out of range"
//     when the amount, compared unsigned so a negative amount counts too,
//     is >= the type's bit width.
//   - The rest is unconditional like the bounds checks: `/ %` panic
//     "division by zero" on a zero right operand, and a Rune-typed result
//     of any arithmetic, bitwise, or shift op panics "illegal rune" when it
//     leaves the Unicode scalar range (above 0x10FFFF, or a surrogate in
//     0xD800..0xDFFF).
//
// Each check panics at this node's origin. Float arithmetic is IEEE-754 and
// never checks.
type Binary struct {
	node
	Op  BinOp
	LHS Expr
	RHS Expr
}

// Unary is `not`, `-`, or `~`. Integer negation is checked-family 0 - x:
// under the overflow policy (Binary) it panics "integer overflow" at this
// node's origin for INT_MIN, and at -opt fast the check is elided like every
// overflow check. Float negation is fneg. `~` on a Rune applies Binary's
// every-level scalar-range check to the result.
type Unary struct {
	node
	Op      UnOp
	Operand Expr
}
