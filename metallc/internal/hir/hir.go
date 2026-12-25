// Package hir defines the sugar-free core language every pass after parsing
// works on. Lowering (lower.go) rewrites the parse tree into HIR before type
// checking, so later passes only ever see the core language.
//
// The contract, compared to surface Metall:
//
//   - One loop primitive. `for { .. }` lowers to Loop, `for cond { .. }` to
//     Loop{If(cond, body, Break)}. Only `for x in xs` survives as its own node
//     (ForIn) because choosing its lowering, an index loop for slices/arrays
//     or next() calls for iterators, needs the type of xs.
//   - No when. `when { case a: x case b: y else: z }` is the If chain
//     `if a { x } else if b { y } else { z }`.
//   - Compound assignment survives as Assign with Op set. Evaluating the
//     place once needs storage, which only MIR has, so the rewrite happens
//     there.
//   - No fun literals. A literal lowers to Closure: a function the compiler
//     names plus the captures as written.
//   - No type sugar. `?T` and `!T` lower to Option<T> and Result<T>.
//   - try survives as its own node (Try), like ForIn: which variant is the
//     success case needs the subject's type, so the dispatch and the implicit
//     propagating return become explicit only in MIR.
//   - No f-strings. `f"hi {name}"` lowers to an `FStr` built around a Closure
//     that writes the text: every interpolation is evaluated where the
//     f-string stands, and one capture holds its value. `fb"..."` lowers to
//     an `FBStr` the same way.
//
// Type-dependent sugar (auto-ref receivers, union auto-wrap, method
// resolution, generic instantiation, ForIn, Try) is still present in HIR. It
// becomes explicit when typed HIR is lowered to MIR.
//
// Every node carries a base.Origin pair (Origin): the parse-tree node it was
// lowered from as authoritative identity, plus that node's source span so
// diagnostics never need the parse tree. A synthesized node (say the Break in
// a lowered `for cond`) shares the origin of the surface construct that
// produced it.
package hir

import (
	"math/big"

	"github.com/flunderpero/metall/metallc/internal/base"
)

type Node interface {
	Origin() base.Origin
	Span() base.Span
	// Reports the node's attributes and children (describe.go). Requiring it
	// here is what keeps a new node kind from compiling until the dump, the
	// walk and the checker's census can all read it.
	describe(v visitor)
}

// Name is a written name: its text, where it stands, and whether it was
// spelled as an @-identifier (`@a`), the form reserved for allocators. An
// optional name that was not written is the zero Name.
type Name struct {
	Name string
	Span base.Span
	At   bool
}

// String is the name's text, so a Name formats like the string it holds.
func (n Name) String() string { return n.Name }

type Decl interface {
	Node
	isDecl()
}

type Expr interface {
	Node
	isExpr()
}

// TypeExpr is a type as written in the source (a syntactic reference like
// `[]mut U8` or `Option<T>`), not a resolved semantic type. The checker turns
// TypeExprs into semantic types.
type TypeExpr interface {
	Node
	isTypeExpr()
}

// origin is embedded in every node and records the parse-tree node the node
// was lowered from: its identity and its source span.
type origin struct {
	at base.Origin
}

func (o origin) Origin() base.Origin { return o.at }
func (o origin) Span() base.Span     { return o.at.Span }

// --- Declarations ---

type Module struct {
	origin
	FileName string
	Name     string
	Main     bool
	Decls    []Decl
}

func (*Module) isDecl() {}

// Import is carried through untouched; module resolution decides whether the
// trailing segment is a module or a symbol.
type Import struct {
	origin
	Alias    Name // zero if the import is not renamed
	Segments []string
	Pub      bool
}

func (*Import) isDecl() {}

type Export struct {
	origin
	Name   Name
	Target Expr
}

func (*Export) isDecl() {}

type SyncMode int

const (
	SyncNone   SyncMode = iota
	SyncSync   SyncMode = iota
	SyncUnsync SyncMode = iota
)

func (m SyncMode) String() string {
	switch m {
	case SyncSync:
		return "sync"
	case SyncUnsync:
		return "unsync"
	case SyncNone:
	}
	return ""
}

// Fun is a named function, a method (Owner is the receiver type's name), or
// the function of a Closure (Name of the form __fun_lit_N).
type Fun struct {
	origin
	Owner          Name // zero for a free function, "Str" for `fun Str.len`
	Name           Name
	ExternName     string // C symbol name, only set when Extern is true
	TypeParams     []*TypeParam
	Params         []*Param
	Variadic       *int // where an extern's `...` stands in Params, nil without one
	Return         TypeExpr
	Body           *Block // nil for extern and builtin (empty-bodied prelude) funs
	Pub            bool
	Extern         bool
	Builtin        bool // prelude intrinsic (empty-bodied), set by the prelude loader
	Unsafe         bool
	Sync           SyncMode
	NoescapeReturn bool
	NostoreReturn  bool
	TailReturn     TailReturn
}

func (*Fun) isDecl() {}

// The implicit return of a function body's last expression: where it is,
// and whether an error leaving through it was raised there or came out of a
// call and is only being forwarded.
//
//	fun f() !Int { Err.x }   -- Origin at `Err.x`, Propagates false
//	fun f() !Int { g() }     -- Origin at `g()`, Propagates true
//
// Both exist for error tracing, which distinguishes an error's origin from
// its propagation. The distinction is written in the surface syntax, so it
// is read here rather than re-derived downstream.
type TailReturn struct {
	Origin     base.Origin
	Propagates bool
}

type Param struct {
	origin
	Name     Name
	Type     TypeExpr
	Default  Expr // nil if none
	Noescape bool
	Nostore  bool
}

// One parameter of a generic declaration.
//
// A type parameter's Constraint names a shape. A value parameter's (`<size
// Int>`, Value set) is the value's type.
type TypeParam struct {
	origin
	Name       Name
	Constraint TypeExpr // nil if unconstrained
	Default    TypeExpr // nil if none
	Sync       SyncMode
	Value      bool
}

type Struct struct {
	origin
	Name       Name
	TypeParams []*TypeParam
	Fields     []*Field
	Pub        bool
	Nocopy     bool
	Sync       SyncMode
	Unsafe     bool
	Builtin    bool // prelude placeholder for a built-in type (I8, Str, ...)
}

func (*Struct) isDecl() {}

type Field struct {
	origin
	Name Name
	Type TypeExpr
	Pub  bool
}

type Union struct {
	origin
	Name       Name
	TypeParams []*TypeParam
	Variants   []TypeExpr
	Pub        bool
	Nocopy     bool
	Sync       SyncMode
	Unsafe     bool
}

func (*Union) isDecl() {}

type Enum struct {
	origin
	Name Name
	// Backing is the backing integer type, or the open root's name when this
	// enum is a subset of an open enum.
	Backing  TypeExpr
	Params   []*Param // associated-data fields, nil if none
	Variants []*EnumVariant
	Open     bool
	Pub      bool
}

func (*Enum) isDecl() {}

type EnumVariant struct {
	origin
	Name Name
	Args []Arg // associated-data values, nil if no "(...)"
	Tag  Expr  // explicit `= N`, nil if compiler-assigned
}

type Shape struct {
	origin
	Name       Name
	TypeParams []*TypeParam
	Funs       []*Fun // signatures only, Body is always nil
	Pub        bool
}

func (*Shape) isDecl() {}

// GlobalLet is a module-level constant, possibly namespaced under a type
// (`let I8.min_value = ...` has Owner "I8"). A namespaced one may also stand
// in a block (as a DeclStmt): it declares a member of the type, not a local.
type GlobalLet struct {
	origin
	Owner Name // zero for an unowned constant
	Name  Name
	Type  TypeExpr // nil if inferred
	Value Expr
	Pub   bool
	Mut   bool
}

func (*GlobalLet) isDecl() {}

// --- Expressions ---
//
// Everything inside a function body is an expression, as in the surface
// language: blocks, if and match yield values, and statement-like forms (Let,
// Assign, Loop, ...) are void-typed expressions.

type Block struct {
	origin
	Exprs []Expr
}

func (*Block) isExpr() {}

// DeclStmt is a declaration in statement position: a fun, struct, union,
// enum, shape, or namespaced constant declared inside a block. The
// declaration is hoisted to the
// top of its block by the checker, so order inside the block does not matter,
// and it goes out of scope with the block. A named local fun does not capture
// enclosing locals (that is what Closure with its capture list is for).
type DeclStmt struct {
	origin
	Decl Decl
}

func (*DeclStmt) isExpr() {}

type Let struct {
	origin
	Name  Name
	Mut   bool
	Type  TypeExpr // nil if inferred
	Value Expr
}

func (*Let) isExpr() {}

// AllocatorLet binds an allocator to an @-name (`let @a = Arena(..)`).
// Allocators must be @-bound, which is why this is not a Let.
type AllocatorLet struct {
	origin
	Name  Name
	Value Expr
}

func (*AllocatorLet) isExpr() {}

// Assign is `place = value`, or `place op= value` when Op is set: the operator
// applies to the place's current value and the result goes back into the same
// place. The place stays one expression because it is evaluated once, which
// only MIR can express (it binds the address and reads and writes through it).
// Discard is the `_ = expr` statement: the value is evaluated for its
// effects and stored nowhere.
type Discard struct {
	origin
	Value Expr
}

func (*Discard) isExpr() {}

type Assign struct {
	origin
	Place Expr
	Value Expr
	// Op is empty for a plain assignment.
	Op BinaryOp
}

func (*Assign) isExpr() {}

// If is the only conditional. Both branches are blocks, and an else-if chain
// is an if nested inside the else block, which is what the surface spells:
// `else` is always followed by `{`.
type If struct {
	origin
	Cond Expr
	Then *Block
	Else *Block
}

func (*If) isExpr() {}

// Loop runs its body forever; it terminates through Break or Return.
type Loop struct {
	origin
	Body *Block
}

func (*Loop) isExpr() {}

// ForIn is `for x in xs`. It survives lowering because its expansion depends
// on the type of Iterable: slices and arrays become an index loop, everything
// else calls next() until none. MIR lowering eliminates it.
type ForIn struct {
	origin
	Binding Name
	Ref     bool
	Mut     bool
	Index   Name // optional loop-counter binding, zero if absent
	Iter    Expr
	Body    *Block
}

func (*ForIn) isExpr() {}

type Break struct {
	origin
	// Target is the loop the break leaves, nil when it stands outside every
	// loop. It points back up at a loop the tree already holds, so describe
	// does not report it as a child.
	Target Expr
}

func (*Break) isExpr() {}

type Continue struct {
	origin
	Target Expr // the loop the continue restarts, like Break.Target
}

func (*Continue) isExpr() {}

type Return struct {
	origin
	Value Expr
}

func (*Return) isExpr() {}

// Try takes a fallible expression's success value and hands anything else
// back: to the caller of the enclosing function (an implicit propagating
// return), or to the else arm, which must break control flow. It survives
// into HIR like ForIn: which variant is the success case needs the subject's
// type, so the dispatch and the return become explicit only in MIR.
type Try struct {
	origin
	Subject Expr
	// Is is the success pattern (`try e is IOErr`), nil for the subject's
	// first variant.
	Is   TypeExpr
	Else *TryElse // nil for the propagating form
}

func (*Try) isExpr() {}

// TryElse is a try's else arm: the optional error binding and the body that
// runs in the success value's place.
type TryElse struct {
	Binding Name // zero if absent
	Body    *Block
}

type Defer struct {
	origin
	Body *Block
}

func (*Defer) isExpr() {}

// A multi-way branch on the variant of a union or enum value.
//
// Patterns are type references, or enum variant references.
type Match struct {
	origin
	Subject Expr
	Arms    []*MatchArm
	Else    *MatchElse // nil if no else arm
}

func (*Match) isExpr() {}

type MatchArm struct {
	// Patterns holds one entry, or several for an or-pattern.
	Patterns []TypeExpr
	Binding  Name // zero if absent
	Ref      bool
	Mut      bool
	Guard    Expr // nil if absent
	Body     *Block
}

type MatchElse struct {
	Binding Name // zero if absent
	Ref     bool
	Mut     bool
	Body    *Block
}

// A `when` with a subject, which runs the first arm that lists the subject's
// value.
//
//	when c {
//	    case 'a'..='z' or '_': 1
//	    case '0' if strict: 2
//	    else: 0
//	}
//
// A `when` without a subject does not exist in HIR: it is lowered to an if
// chain.
type ValueWhen struct {
	origin
	Subject Expr
	Arms    []*ValueWhenArm
	Else    *Block // nil if no else arm
}

func (*ValueWhen) isExpr() {}

type ValueWhenArm struct {
	// Patterns holds one entry, or several separated by `or`.
	Patterns []*ValuePattern
	Guard    Expr // nil if absent
	Body     *Block
}

// One value an arm of a ValueWhen takes, or a range of them.
//
// With Hi the arm takes every value from Lo up to Hi, Hi itself only when
// Inclusive:
//
//	case "GET":       -- Lo "GET"
//	case 'a'..'z':    -- Lo 'a', Hi 'z'
//	case 'a'..='z':   -- Lo 'a', Hi 'z', Inclusive
type ValuePattern struct {
	origin
	Lo        Expr
	Hi        Expr // nil unless the pattern is a range
	Inclusive bool
}

type Call struct {
	origin
	Callee Expr
	Args   []Arg
	Unsafe bool
}

func (*Call) isExpr() {}

// Arg is a call or construction argument. Name is "" for a positional
// argument. Named arguments are resolved against the callee's signature by
// the checker, so they survive into typed HIR.
type Arg struct {
	Name  string
	Value Expr
}

// Construct builds a struct, union, or number value from a type reference:
// `Point(x=1, y=2)`, `Str(data)`, `I8(-128)`.
type Construct struct {
	origin
	Type TypeExpr
	Args []Arg
}

func (*Construct) isExpr() {}

type ArrayLit struct {
	origin
	Elems []Expr
	// Mut marks an array whose own storage is written: a slice of it
	// initializes a `mut` binding, and that slice aliases the array where it
	// lands instead of copying it. Everything else that takes an array
	// written out at a use site copies it first.
	Mut bool
}

func (*ArrayLit) isExpr() {}

// The construction `[N of fill]` or `[N uninit T]` (Fill nil, Elem set,
// Unsafe true).
//
// Len is what ArrayType's is.
type ArrayConstruct struct {
	origin
	Len    TypeExpr
	Fill   Expr     // nil for uninit
	Elem   TypeExpr // nil unless uninit
	Unsafe bool
	Mut    bool // like ArrayLit.Mut
}

func (*ArrayConstruct) isExpr() {}

type EmptySlice struct {
	origin
}

func (*EmptySlice) isExpr() {}

type Index struct {
	origin
	Subject Expr
	Index   Expr
}

func (*Index) isExpr() {}

type SubSlice struct {
	origin
	Subject Expr
	Range   *RangeLit
}

func (*SubSlice) isExpr() {}

type RangeLit struct {
	origin
	Lo        Expr // nil if open
	Hi        Expr // nil if open
	Inclusive bool
}

func (*RangeLit) isExpr() {}

// FieldAccess is `subject.name`. Until types are known it may turn out to be
// a struct field, a method reference, a module member, or an enum variant;
// the checker decides, MIR makes the decision explicit.
type FieldAccess struct {
	origin
	Subject  Expr
	Name     Name
	TypeArgs []TypeExpr
	Callee   bool // like Ident.Callee
}

func (*FieldAccess) isExpr() {}

type Ident struct {
	origin
	Name     string
	TypeArgs []TypeExpr
	// Callee marks a name written as the callee of a call. Everywhere else
	// the name is a value, and a generic function has no value form: its
	// type would carry unresolved type params. The dump leaves this out,
	// since the call already holds the name as its callee.
	Callee bool
}

func (*Ident) isExpr() {}

type IntLit struct {
	origin
	Value *big.Int
}

func (*IntLit) isExpr() {}

// FloatLit keeps both roundings of the source literal; see parsetree.Float
// for why rounding through f64 alone would be wrong for F32.
type FloatLit struct {
	origin
	F64Value *float64
	F32Value *float32
}

func (*FloatLit) isExpr() {}

type BoolLit struct {
	origin
	Value bool
}

func (*BoolLit) isExpr() {}

type StrLit struct {
	origin
	Value string
	Bytes bool // b"..." byte-string literal, typed []U8
}

func (*StrLit) isExpr() {}

type RuneLit struct {
	origin
	Value uint32
}

func (*RuneLit) isExpr() {}

type BinaryOp string

const (
	BinaryOpAdd BinaryOp = "+"
	BinaryOpSub BinaryOp = "-"
	BinaryOpDiv BinaryOp = "/"
	BinaryOpMod BinaryOp = "%"
	BinaryOpMul BinaryOp = "*"

	BinaryOpWrapAdd BinaryOp = "+%"
	BinaryOpWrapSub BinaryOp = "-%"
	BinaryOpWrapMul BinaryOp = "*%"

	BinaryOpEq  BinaryOp = "=="
	BinaryOpNeq BinaryOp = "!="
	BinaryOpLt  BinaryOp = "<"
	BinaryOpLte BinaryOp = "<="
	BinaryOpGt  BinaryOp = ">"
	BinaryOpGte BinaryOp = ">="
	BinaryOpAnd BinaryOp = "and"
	BinaryOpOr  BinaryOp = "or"

	BinaryOpBitAnd BinaryOp = "&"
	BinaryOpBitOr  BinaryOp = "|"
	BinaryOpBitXor BinaryOp = "^"
	BinaryOpShl    BinaryOp = "<<"
	BinaryOpShr    BinaryOp = ">>"
)

type Binary struct {
	origin
	Op  BinaryOp
	LHS Expr
	RHS Expr
}

func (*Binary) isExpr() {}

type UnaryOp string

const (
	UnaryOpNot    UnaryOp = "not"
	UnaryOpBitNot UnaryOp = "~"
	UnaryOpNeg    UnaryOp = "-"
)

type Unary struct {
	origin
	Op      UnaryOp
	Operand Expr
}

func (*Unary) isExpr() {}

type RefExpr struct {
	origin
	Mut   bool
	Place Expr
}

func (*RefExpr) isExpr() {}

type Deref struct {
	origin
	Subject Expr
}

func (*Deref) isExpr() {}

// Closure is a fun literal together with its explicit capture list:
// `fun[a, &b, &mut c](x Int) Int { .. }`, lowered from the parse tree's
// FunLit with the function named by the compiler.
type Closure struct {
	origin
	Fun      *Fun
	Captures []*Capture
	// Whether this is the closure an f-string was lowered to, so that a
	// diagnostic about it can speak of the f-string the user wrote.
	FString bool
}

func (*Closure) isExpr() {}

type CaptureMode int

const (
	CaptureByValue CaptureMode = iota
	CaptureByRef
	CaptureByMutRef
)

func (m CaptureMode) String() string {
	switch m {
	case CaptureByRef:
		return "&"
	case CaptureByMutRef:
		return "&mut"
	case CaptureByValue:
	}
	return "value"
}

// Capture is one entry of a closure's capture list. It is the declaring node
// of the binding the closure body sees under Name.
type Capture struct {
	origin
	Name Name
	Mode CaptureMode
	// The f-string expression whose value this capture holds, nil in a fun
	// literal.
	//
	// An f-string's closure captures no enclosing binding. Each of its
	// captures holds what one interpolation, or one of its format settings,
	// yields where the f-string stands.
	//
	//	f"hi {user.name}"   -- captures `$0`, Interpolation `user.name`
	Interpolation Expr
}

// --- Type expressions ---

// NamedType is a type referenced by name, `Int` or `Option<T>`.
type NamedType struct {
	origin
	Name     string
	TypeArgs []TypeExpr
	// NamesShape marks a name written where a shape belongs: a type
	// parameter's constraint, and, inside a shape's own contract, that
	// shape's own name, which is its self type. A shape has no layout, so
	// anywhere else it cannot be the type of a value.
	NamesShape bool
}

func (*NamedType) isTypeExpr() {}

// ProjectionType is an associated type read off an open type: the `T.Item` of
// `fun first<T Source>(s T) T.Item`.
type ProjectionType struct {
	origin
	Base TypeExpr
	Name string
}

func (*ProjectionType) isTypeExpr() {}

// QualifiedType is a module-qualified type reference like `io.Printer<T>`.
type QualifiedType struct {
	origin
	Module   string
	Name     string
	TypeArgs []TypeExpr
}

func (*QualifiedType) isTypeExpr() {}

type RefType struct {
	origin
	Mut  bool
	Elem TypeExpr
}

func (*RefType) isTypeExpr() {}

type SliceType struct {
	origin
	Mut  bool
	Elem TypeExpr
}

func (*SliceType) isTypeExpr() {}

// The array type `[N]T`.
//
// Len is a ValueType literal or the NamedType of a value parameter.
type ArrayType struct {
	origin
	Len  TypeExpr
	Elem TypeExpr
}

func (*ArrayType) isTypeExpr() {}

// An integer literal standing as a type argument or an array length: the 32
// in `Digest<32>` and `[32]U8`.
type ValueType struct {
	origin
	Value *big.Int
}

func (*ValueType) isTypeExpr() {}

type FunType struct {
	origin
	Params         []TypeExpr
	Return         TypeExpr
	Sync           SyncMode
	NoescapeParams []bool
	NostoreParams  []bool
	NoescapeReturn bool
	NostoreReturn  bool
}

func (*FunType) isTypeExpr() {}

// VariantType references one variant of an enum in type position, e.g. the
// match pattern `Color.red` (Enum is `Color`, Variant "red").
type VariantType struct {
	origin
	Enum    TypeExpr
	Variant string
}

func (*VariantType) isTypeExpr() {}

// InferredType marks an omitted fun-literal parameter or return type that the
// checker fills in from context.
type InferredType struct {
	origin
}

func (*InferredType) isTypeExpr() {}
