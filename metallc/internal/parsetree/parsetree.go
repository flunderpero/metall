package parsetree

import (
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
)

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

type NodeID = base.NodeID

// InferredType marks a fun-literal parameter or return type that was omitted
// and must be inferred from context (e.g. a type hint from the call site or
// variable declaration). It is a node of its own so every walker sees it like
// any written type.
type InferredType struct{}

func (InferredType) isKind() {}

type Node struct {
	ID   NodeID
	Kind Kind
	Span base.Span
}

type Kind interface {
	isKind()
}

type Ident struct {
	Name     string
	TypeArgs []NodeID
}

func (Ident) isKind() {}

// Name is a name as written: its text, where it stands, and whether it was
// spelled as an @-identifier (`@a`), the form reserved for allocators.
type Name struct {
	Name string
	Span base.Span
	At   bool
}

type Module struct {
	FileName string
	Name     string
	Main     bool
	Decls    []NodeID
}

func (Module) isKind() {}

type Import struct {
	Alias    *Name
	Segments []string
	Pub      bool
}

func (Import) isKind() {}

type Export struct {
	Name   Name
	Target NodeID
}

func (Export) isKind() {}

type SimpleType struct {
	Name     Name
	TypeArgs []NodeID
}

func (SimpleType) isKind() {}

// QualifiedType is a module-qualified type in type position: `io.Printer<T>`.
type QualifiedType struct {
	Module   Name
	Name     Name
	TypeArgs []NodeID
}

func (QualifiedType) isKind() {}

// TypeProjection is an associated type read off another type: the `T.Item` of
// `fun first<T Source>(s T) T.Item`. TypeArgs holds arguments written after
// the projection; no rule gives them meaning yet.
type TypeProjection struct {
	Base     NodeID
	Name     Name
	TypeArgs []NodeID
}

func (TypeProjection) isKind() {}

// VariantPattern is a match pattern naming one enum variant through its type:
// `Color.red`, `ord.Color.red`.
type VariantPattern struct {
	Type    NodeID
	Variant Name
}

func (VariantPattern) isKind() {}

// OptionType is the `?T` sugar in type position.
type OptionType struct {
	Elem NodeID
}

func (OptionType) isKind() {}

// ResultType is the `!T` sugar in type position.
type ResultType struct {
	Elem NodeID
}

func (ResultType) isKind() {}

type ArrayType struct {
	Elem NodeID
	Len  NodeID
}

func (ArrayType) isKind() {}

type SliceType struct {
	Elem NodeID
	Mut  bool
}

func (SliceType) isKind() {}

type FunType struct {
	ParamTypes     []NodeID
	ReturnType     NodeID
	Sync           SyncMode
	NoescapeParams []bool
	NostoreParams  []bool
	NoescapeReturn bool
	NostoreReturn  bool
}

func (FunType) isKind() {}

type ArrayLiteral struct {
	Elems []NodeID
}

func (ArrayLiteral) isKind() {}

type EmptySlice struct{}

func (EmptySlice) isKind() {}

type Index struct {
	Target NodeID
	Index  NodeID
}

func (Index) isKind() {}

type SubSlice struct {
	Target NodeID
	Range  NodeID
}

func (SubSlice) isKind() {}

type Range struct {
	Lo        *NodeID
	Hi        *NodeID
	Inclusive bool
}

func (Range) isKind() {}

type RefType struct {
	Type NodeID
	Mut  bool
}

func (RefType) isKind() {}

type FunParam struct {
	Name     Name
	Type     NodeID
	Default  *NodeID
	Noescape bool
	Nostore  bool
}

func (FunParam) isKind() {}

type FunDecl struct {
	// Owner is the receiver type of a method (`fun Arena.new`), nil for a
	// free function.
	Owner          *Name
	Name           Name
	ExternName     string // C symbol name. Only set when Extern is true.
	TypeParams     []NodeID
	Params         []NodeID
	Variadic       *int // where an extern's `...` stands in Params, nil without one
	ReturnType     NodeID
	Pub            bool
	Builtin        bool
	Extern         bool
	Unsafe         bool
	Sync           SyncMode
	NoescapeReturn bool
	NostoreReturn  bool
}

func (FunDecl) isKind() {}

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

type CompIf struct {
	Cond NodeID
	Body []NodeID
}

func (CompIf) isKind() {}

type Capture struct {
	Name Name
	Mode CaptureMode
}

func (Capture) isKind() {}

type Fun struct {
	FunDecl
	Block NodeID
}

func (Fun) isKind() {}

// FunLit is a function literal as written: `fun[a, &b](x) { .. }`. It declares
// no name, a parameter type or the return type may be the InferredType
// sentinel, and Captures lists the enclosing bindings the body may use.
type FunLit struct {
	Captures       []NodeID // Capture nodes
	Params         []NodeID // FunParam nodes
	ReturnType     NodeID
	Block          NodeID
	Sync           SyncMode
	NoescapeReturn bool
	NostoreReturn  bool
}

func (FunLit) isKind() {}

type StructField struct {
	Name Name
	Type NodeID
	Pub  bool
}

func (StructField) isKind() {}

type Struct struct {
	Name       Name
	TypeParams []NodeID
	Fields     []NodeID
	Pub        bool
	Nocopy     bool
	Sync       SyncMode
	Unsafe     bool
	Builtin    bool
}

func (Struct) isKind() {}

type TypeParam struct {
	Name       Name
	Constraint *NodeID
	Default    *NodeID
	Sync       SyncMode
	Value      bool
}

func (TypeParam) isKind() {}

type Shape struct {
	Name       Name
	TypeParams []NodeID
	Funs       []NodeID // FunDecl nodes
	Pub        bool
}

func (Shape) isKind() {}

type Union struct {
	Name       Name
	TypeParams []NodeID
	Variants   []NodeID // Type nodes (SimpleType, RefType, etc.)
	Pub        bool
	Nocopy     bool
	Sync       SyncMode
	Unsafe     bool
}

func (Union) isKind() {}

type EnumVariant struct {
	Name Name
	Args []NodeID // associated-data args, nil if no "(...)"
	// ArgNames is nil or parallel to Args; ArgNames[i] is the name for a `n=expr`
	// associated value, nil for a positional one.
	ArgNames []*Name
	Tag      *NodeID // explicit `= N`, nil if compiler-assigned
}

func (EnumVariant) isKind() {}

type Enum struct {
	Name     Name
	Backing  NodeID   // backing int type, or the open root's name for a subset
	Params   []NodeID // associated-data FunParam nodes, nil if none
	Variants []NodeID // EnumVariant nodes, empty for an open root
	Open     bool
	Pub      bool
}

func (Enum) isKind() {}

type FieldAccess struct {
	Target   NodeID
	Field    Name
	TypeArgs []NodeID
}

func (FieldAccess) isKind() {}

type Int struct {
	Value *big.Int
}

func (Int) isKind() {}

type Float struct {
	// The literal's float type is unknown until type checking, so the parser rounds the
	// source straight to both precisions and codegen reads the one matching the resolved
	// type. Going via a single f64 would double-round F32 (source -> f64 -> f32) and land
	// 1 ULP off the C compiler. F32Value is nil when the source overflows F32.
	F64Value *float64
	F32Value *float32
}

func (Float) isKind() {}

type Bool struct {
	Value bool
}

func (Bool) isKind() {}

type String struct {
	Value string
	Bytes bool
}

func (String) isKind() {}

type RuneLiteral struct {
	Value uint32
}

func (RuneLiteral) isKind() {}

// A format string as written: its parts in order.
//
// A part is a String (literal text, escapes resolved) or an FStringExpr. Bytes
// marks the `b` form, whose text is bytes and need not be UTF-8.
//
//	f"hi {name}, you are {age:width=3}"
//	fb"\xff{n}"
type FString struct {
	Parts []NodeID
	Bytes bool
}

func (FString) isKind() {}

// One interpolation of a format string.
//
// The settings after a `:` are parsed like call arguments.
//
//	{age}  {age:width=3}
type FStringExpr struct {
	Expr NodeID
	Args []NodeID
	// Nil or parallel to Args, like Call's.
	ArgNames []*Name
}

func (FStringExpr) isKind() {}

// Discard is the `_ = expr` statement: the value is evaluated for its
// effects and stored nowhere.
type Discard struct {
	Value NodeID
}

func (Discard) isKind() {}

type Assign struct {
	LHS NodeID
	RHS NodeID
	// Op is nil for a plain `lhs = rhs`. For a compound assignment like
	// `lhs += rhs` it holds the arithmetic/bitwise operator, applied to the
	// value LHS already holds.
	Op *BinaryOp
}

func (Assign) isKind() {}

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
	LHS NodeID
	RHS NodeID
	Op  BinaryOp
}

func (Binary) isKind() {}

type UnaryOp string

const (
	UnaryOpNot    UnaryOp = "not"
	UnaryOpBitNot UnaryOp = "~"
	UnaryOpNeg    UnaryOp = "-"
)

type Unary struct {
	Expr NodeID
	Op   UnaryOp
}

func (Unary) isKind() {}

// Var is a `let` or `mut` binding, local or module-level. Pub carries the `pub`
// of a module-level one.
type Var struct {
	// Owner namespaces a constant under a type (`let I8.min_value`), nil for
	// a plain binding.
	Owner *Name
	Name  Name
	Type  *NodeID
	Expr  NodeID
	Pub   bool
	Mut   bool
}

func (Var) isKind() {}

type AllocatorVar struct {
	Name Name
	Expr NodeID
}

func (AllocatorVar) isKind() {}

type Block struct {
	Exprs []NodeID
}

type If struct {
	Cond NodeID
	Then NodeID
	Else *NodeID
}

func (If) isKind() {}

type For struct {
	Binding *Name
	// Ref/Mut describe the element binding: `&x` sets Ref, `&mut x` sets Ref+Mut.
	Ref bool
	Mut bool
	// Index is the optional loop-counter binding in `for x, i in xs`.
	Index *Name
	Cond  *NodeID
	Body  NodeID
}

func (For) isKind() {}

type Return struct {
	Expr NodeID
}

func (Return) isKind() {}

type Break struct{}

func (Break) isKind() {}

type Continue struct{}

func (Continue) isKind() {}

type Defer struct {
	Block NodeID
}

func (Defer) isKind() {}

func (Block) isKind() {}

type Match struct {
	Expr NodeID
	Arms []MatchArm
	Else *MatchElse // nil if no else arm
}

func (Match) isKind() {}

type MatchArm struct {
	// Patterns holds one entry, or several for an or-pattern (`case A or B:`).
	// Every entry must be a variant/subset of the matched type.
	Patterns []NodeID
	Binding  *Name // optional binding (nil if absent)
	// Ref/Mut describe the binding: `&x` sets Ref, `&mut x` sets Ref+Mut.
	Ref   bool
	Mut   bool
	Guard *NodeID // optional guard condition (nil if absent)
	Body  NodeID  // Block
}

type MatchElse struct {
	Binding *Name // optional binding (nil if absent)
	// Ref/Mut describe the binding: `&x` sets Ref, `&mut x` sets Ref+Mut.
	Ref  bool
	Mut  bool
	Body NodeID // Block
}

type When struct {
	Cases []WhenCase
	Else  *NodeID // Block, nil if absent
}

func (When) isKind() {}

type WhenCase struct {
	Cond NodeID
	Body NodeID // Block
}

// A `when` with a subject, which runs the first arm that lists the subject's
// value.
//
//	when c {
//	    case 'a'..='z' or '_': 1
//	    case '0' if strict: 2
//	    else: 0
//	}
type ValueWhen struct {
	Subject NodeID
	Arms    []ValueWhenArm
	Else    *NodeID // Block, nil if absent
}

func (ValueWhen) isKind() {}

type ValueWhenArm struct {
	// Patterns holds one ValuePattern, or several separated by `or`.
	Patterns []NodeID
	Guard    *NodeID // optional guard condition (nil if absent)
	Body     NodeID  // Block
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
	Lo        NodeID
	Hi        *NodeID
	Inclusive bool
}

func (ValuePattern) isKind() {}

// Try takes a fallible expression's success value and hands anything else
// back: to the caller (no else), or to the else arm, which must break control
// flow. `try e is P` names the success pattern instead of the subject's first
// variant.
type Try struct {
	Expr NodeID
	Is   *NodeID // success pattern, nil for the subject's first variant
	Else *TryElse
}

func (Try) isKind() {}

// TryElse is a `try`'s else arm: the optional error binding and the body run
// in its place when the try does not succeed.
type TryElse struct {
	Binding *Name
	Body    NodeID
}

type Call struct {
	Callee NodeID
	Args   []NodeID
	// ArgNames is nil or parallel to Args; ArgNames[i] is the name for a `n=expr`
	// named argument, nil for a positional one.
	ArgNames []*Name
	Unsafe   bool
}

func (Call) isKind() {}

type TypeConstruction struct {
	Target NodeID
	Args   []NodeID
	// ArgNames is nil or parallel to Args; ArgNames[i] is the name for a `n=expr`
	// named argument, nil for a positional one.
	ArgNames []*Name
}

func (TypeConstruction) isKind() {}

type ArrayConstruction struct {
	Len    NodeID
	Fill   *NodeID
	Elem   *NodeID
	Unsafe bool
}

func (ArrayConstruction) isKind() {}

type Ref struct {
	Target NodeID
	Mut    bool
}

func (Ref) isKind() {}

type Deref struct {
	Expr NodeID
}

func (Deref) isKind() {}

type Tree struct {
	Roots   []NodeID
	nodes   map[NodeID]*Node
	firstID NodeID
	nextID_ NodeID
}

func NewTree(firstNodeID NodeID) *Tree {
	return &Tree{firstID: firstNodeID, nextID_: firstNodeID, nodes: make(map[NodeID]*Node), Roots: nil}
}

func (a *Tree) Merge(other *Tree) (*Tree, error) {
	if other.firstID >= a.firstID && other.firstID < a.nextID_ {
		return nil, base.Errorf(
			"cannot merge: other firstID %d overlaps with [%d, %d)",
			other.firstID,
			a.firstID,
			a.nextID_,
		)
	}
	if a.firstID >= other.firstID && a.firstID < other.nextID_ {
		return nil, base.Errorf(
			"cannot merge: firstID %d overlaps with [%d, %d)",
			a.firstID,
			other.firstID,
			other.nextID_,
		)
	}
	nodes := make(map[NodeID]*Node, len(a.nodes)+len(other.nodes))
	maps.Copy(nodes, a.nodes)
	maps.Copy(nodes, other.nodes)
	roots := append([]NodeID{}, a.Roots...)
	roots = append(roots, other.Roots...)
	firstID := min(a.firstID, other.firstID)
	nextID_ := max(a.nextID_, other.nextID_)
	return &Tree{firstID: firstID, nextID_: nextID_, nodes: nodes, Roots: roots}, nil
}

func (a *Tree) NewDiscard(value NodeID, span base.Span) NodeID {
	return a.node(Discard{Value: value}, span)
}

func (a *Tree) NewAssign(lhs NodeID, value NodeID, span base.Span) NodeID {
	return a.node(Assign{LHS: lhs, RHS: value, Op: nil}, span)
}

func (a *Tree) NewCompoundAssign(op BinaryOp, lhs NodeID, value NodeID, span base.Span) NodeID {
	return a.node(Assign{LHS: lhs, RHS: value, Op: &op}, span)
}

func (a *Tree) NewMatch(expr NodeID, arms []MatchArm, else_ *MatchElse, span base.Span) NodeID {
	return a.node(Match{Expr: expr, Arms: arms, Else: else_}, span)
}

func (a *Tree) NewTry(expr NodeID, is *NodeID, else_ *TryElse, span base.Span) NodeID {
	return a.node(Try{Expr: expr, Is: is, Else: else_}, span)
}

func (a *Tree) NewIf(cond NodeID, then NodeID, else_ *NodeID, span base.Span) NodeID {
	return a.node(If{Cond: cond, Then: then, Else: else_}, span)
}

func (a *Tree) NewWhen(cases []WhenCase, else_ *NodeID, span base.Span) NodeID {
	return a.node(When{Cases: cases, Else: else_}, span)
}

func (a *Tree) NewValueWhen(subject NodeID, arms []ValueWhenArm, else_ *NodeID, span base.Span) NodeID {
	return a.node(ValueWhen{Subject: subject, Arms: arms, Else: else_}, span)
}

func (a *Tree) NewValuePattern(lo NodeID, hi *NodeID, inclusive bool, span base.Span) NodeID {
	return a.node(ValuePattern{Lo: lo, Hi: hi, Inclusive: inclusive}, span)
}

func (a *Tree) NewFor(binding *Name, ref, mut bool, index *Name, cond *NodeID, body NodeID, span base.Span) NodeID {
	return a.node(For{Binding: binding, Ref: ref, Mut: mut, Index: index, Cond: cond, Body: body}, span)
}

func (a *Tree) NewBreak(span base.Span) NodeID {
	return a.node(Break{}, span)
}

func (a *Tree) NewContinue(span base.Span) NodeID {
	return a.node(Continue{}, span)
}

func (a *Tree) NewDefer(block NodeID, span base.Span) NodeID {
	return a.node(Defer{Block: block}, span)
}

func (a *Tree) NewReturn(expr NodeID, span base.Span) NodeID {
	return a.node(Return{Expr: expr}, span)
}

func (a *Tree) NewBool(value bool, span base.Span) NodeID {
	return a.node(Bool{Value: value}, span)
}

func (a *Tree) NewBlock(exprs []NodeID, span base.Span) NodeID {
	return a.node(Block{Exprs: exprs}, span)
}

func (a *Tree) NewCall(callee NodeID, args []NodeID, argNames []*Name, unsafe bool, span base.Span) NodeID {
	return a.node(Call{Callee: callee, Args: args, ArgNames: argNames, Unsafe: unsafe}, span)
}

func (a *Tree) NewTypeConstruction(target NodeID, args []NodeID, argNames []*Name, span base.Span) NodeID {
	return a.node(TypeConstruction{Target: target, Args: args, ArgNames: argNames}, span)
}

func (a *Tree) NewArrayFill(length NodeID, fill NodeID, span base.Span) NodeID {
	return a.node(ArrayConstruction{Len: length, Fill: &fill, Elem: nil, Unsafe: false}, span)
}

func (a *Tree) NewArrayUninit(length NodeID, elem NodeID, span base.Span) NodeID {
	return a.node(ArrayConstruction{Len: length, Fill: nil, Elem: &elem, Unsafe: false}, span)
}

func (a *Tree) NewDeref(expr NodeID, span base.Span) NodeID {
	return a.node(Deref{Expr: expr}, span)
}

func (a *Tree) NewBinary(op BinaryOp, lhs NodeID, rhs NodeID, span base.Span) NodeID {
	return a.node(Binary{LHS: lhs, RHS: rhs, Op: op}, span)
}

func (a *Tree) NewUnary(op UnaryOp, expr NodeID, span base.Span) NodeID {
	return a.node(Unary{Expr: expr, Op: op}, span)
}

func (a *Tree) NewModule(
	fileName string,
	name string,
	main bool,
	decls []NodeID,
	span base.Span,
) NodeID {
	node := a.node(Module{FileName: fileName, Name: name, Main: main, Decls: decls}, span)
	a.Roots = append(a.Roots, node)
	return node
}

func (a *Tree) NewImport(alias *Name, segments []string, pub bool, span base.Span) NodeID {
	return a.node(Import{Alias: alias, Segments: segments, Pub: pub}, span)
}

func (a *Tree) NewExport(name Name, target NodeID, span base.Span) NodeID {
	return a.node(Export{Name: name, Target: target}, span)
}

func (a *Tree) NewFunDecl(
	owner *Name, name Name, typeParams []NodeID, params []NodeID, returnType NodeID,
	pub bool, extern bool, unsafe bool, noescapeReturn bool, nostoreReturn bool, span base.Span,
) NodeID {
	return a.node(
		FunDecl{
			Owner: owner, Name: name, ExternName: "", TypeParams: typeParams, Params: params, Variadic: nil,
			ReturnType: returnType, Pub: pub, Builtin: false, Extern: extern, Unsafe: unsafe, Sync: SyncNone,
			NoescapeReturn: noescapeReturn, NostoreReturn: nostoreReturn,
		}, span)
}

func (a *Tree) NewExternFunDecl(
	owner *Name, name Name, externName string, typeParams []NodeID, params []NodeID, variadic *int,
	returnType NodeID, pub bool, noescapeReturn bool, nostoreReturn bool, span base.Span,
) NodeID {
	return a.node(
		FunDecl{
			Owner: owner, Name: name, ExternName: externName, TypeParams: typeParams, Params: params,
			Variadic: variadic, ReturnType: returnType, Pub: pub, Builtin: false, Extern: true, Unsafe: true,
			Sync: SyncNone, NoescapeReturn: noescapeReturn, NostoreReturn: nostoreReturn,
		}, span)
}

func (a *Tree) NewFun(
	owner *Name, name Name, typeParams []NodeID, params []NodeID, returnType NodeID, block NodeID,
	pub bool, unsafe bool, noescapeReturn bool, nostoreReturn bool, sync SyncMode, span base.Span,
) NodeID {
	return a.node(
		Fun{
			FunDecl: FunDecl{
				Owner:          owner,
				Name:           name,
				ExternName:     name.Name,
				TypeParams:     typeParams,
				Params:         params,
				Variadic:       nil,
				ReturnType:     returnType,
				Pub:            pub,
				Builtin:        false,
				Extern:         false,
				Unsafe:         unsafe,
				Sync:           sync,
				NoescapeReturn: noescapeReturn,
				NostoreReturn:  nostoreReturn,
			},
			Block: block,
		},
		span,
	)
}

func (a *Tree) NewFunLit(
	captures []NodeID, params []NodeID, returnType NodeID, block NodeID,
	sync SyncMode, noescapeReturn bool, nostoreReturn bool, span base.Span,
) NodeID {
	return a.node(
		FunLit{
			Captures: captures, Params: params, ReturnType: returnType, Block: block,
			Sync: sync, NoescapeReturn: noescapeReturn, NostoreReturn: nostoreReturn,
		},
		span,
	)
}

func (a *Tree) NewCompIf(cond NodeID, body []NodeID, span base.Span) NodeID {
	return a.node(CompIf{Cond: cond, Body: body}, span)
}

func (a *Tree) NewCapture(name Name, mode CaptureMode, span base.Span) NodeID {
	return a.node(Capture{Name: name, Mode: mode}, span)
}

func (a *Tree) NewFunParam(
	name Name, type_ NodeID, defaultVal *NodeID, noescape bool, nostore bool, span base.Span,
) NodeID {
	return a.node(
		FunParam{Name: name, Type: type_, Default: defaultVal, Noescape: noescape, Nostore: nostore},
		span,
	)
}

func (a *Tree) NewStruct(
	name Name, typeParams []NodeID, fields []NodeID, pub bool, nocopy bool, sync SyncMode, unsafe bool, span base.Span,
) NodeID {
	return a.node(
		Struct{
			Name:       name,
			TypeParams: typeParams,
			Fields:     fields,
			Pub:        pub,
			Nocopy:     nocopy,
			Sync:       sync,
			Unsafe:     unsafe,
			Builtin:    false,
		},
		span,
	)
}

func (a *Tree) NewStructField(name Name, type_ NodeID, pub bool, span base.Span) NodeID {
	return a.node(StructField{Name: name, Type: type_, Pub: pub}, span)
}

func (a *Tree) NewTypeParam(
	name Name, constraint *NodeID, defaultType *NodeID, sync SyncMode, value bool, span base.Span,
) NodeID {
	return a.node(TypeParam{Name: name, Constraint: constraint, Default: defaultType, Sync: sync, Value: value}, span)
}

func (a *Tree) NewShape(name Name, typeParams []NodeID, funs []NodeID, pub bool, span base.Span) NodeID {
	return a.node(Shape{Name: name, TypeParams: typeParams, Funs: funs, Pub: pub}, span)
}

func (a *Tree) NewUnion(
	name Name,
	typeParams []NodeID,
	variants []NodeID,
	pub bool,
	nocopy bool,
	sync SyncMode,
	unsafe bool,
	span base.Span,
) NodeID {
	return a.node(
		Union{
			Name: name, TypeParams: typeParams, Variants: variants,
			Pub: pub, Nocopy: nocopy, Sync: sync, Unsafe: unsafe,
		},
		span,
	)
}

func (a *Tree) NewEnum(
	name Name, backing NodeID, params []NodeID, variants []NodeID,
	open bool, pub bool, span base.Span,
) NodeID {
	return a.node(
		Enum{Name: name, Backing: backing, Params: params, Variants: variants, Open: open, Pub: pub},
		span,
	)
}

func (a *Tree) NewEnumVariant(name Name, args []NodeID, argNames []*Name, tag *NodeID, span base.Span) NodeID {
	return a.node(EnumVariant{Name: name, Args: args, ArgNames: argNames, Tag: tag}, span)
}

func (a *Tree) NewFieldAccess(target NodeID, field Name, typeArgs []NodeID, span base.Span) NodeID {
	return a.node(FieldAccess{Target: target, Field: field, TypeArgs: typeArgs}, span)
}

func (a *Tree) NewIdent(name string, typeArgs []NodeID, span base.Span) NodeID {
	return a.node(Ident{Name: name, TypeArgs: typeArgs}, span)
}

func (a *Tree) NewAllocatorVar(name Name, expr NodeID, span base.Span) NodeID {
	return a.node(AllocatorVar{Name: name, Expr: expr}, span)
}

func (a *Tree) NewInt(value *big.Int, span base.Span) NodeID {
	return a.node(Int{Value: value}, span)
}

func (a *Tree) NewFloat(f64Value *float64, f32Value *float32, span base.Span) NodeID {
	return a.node(Float{F64Value: f64Value, F32Value: f32Value}, span)
}

func (a *Tree) NewRef(target NodeID, mut bool, span base.Span) NodeID {
	return a.node(Ref{Target: target, Mut: mut}, span)
}

func (a *Tree) NewString(value string, bytes bool, span base.Span) NodeID {
	return a.node(String{Value: value, Bytes: bytes}, span)
}

func (a *Tree) NewRuneLiteral(value uint32, span base.Span) NodeID {
	return a.node(RuneLiteral{Value: value}, span)
}

func (a *Tree) NewFString(parts []NodeID, bytes bool, span base.Span) NodeID {
	return a.node(FString{Parts: parts, Bytes: bytes}, span)
}

func (a *Tree) NewFStringExpr(expr NodeID, args []NodeID, argNames []*Name, span base.Span) NodeID {
	return a.node(FStringExpr{Expr: expr, Args: args, ArgNames: argNames}, span)
}

func (a *Tree) NewSimpleType(name Name, typeArgs []NodeID, span base.Span) NodeID {
	return a.node(SimpleType{Name: name, TypeArgs: typeArgs}, span)
}

func (a *Tree) NewQualifiedType(module Name, name Name, typeArgs []NodeID, span base.Span) NodeID {
	return a.node(QualifiedType{Module: module, Name: name, TypeArgs: typeArgs}, span)
}

func (a *Tree) NewTypeProjection(base_ NodeID, name Name, typeArgs []NodeID, span base.Span) NodeID {
	return a.node(TypeProjection{Base: base_, Name: name, TypeArgs: typeArgs}, span)
}

func (a *Tree) NewVariantPattern(type_ NodeID, variant Name, span base.Span) NodeID {
	return a.node(VariantPattern{Type: type_, Variant: variant}, span)
}

func (a *Tree) NewInferredType(span base.Span) NodeID {
	return a.node(InferredType{}, span)
}

func (a *Tree) NewOptionType(elem NodeID, span base.Span) NodeID {
	return a.node(OptionType{Elem: elem}, span)
}

func (a *Tree) NewResultType(elem NodeID, span base.Span) NodeID {
	return a.node(ResultType{Elem: elem}, span)
}

func (a *Tree) NewArrayType(elemType NodeID, len_ NodeID, span base.Span) NodeID {
	return a.node(ArrayType{elemType, len_}, span)
}

func (a *Tree) NewSliceType(elemType NodeID, mut bool, span base.Span) NodeID {
	return a.node(SliceType{Elem: elemType, Mut: mut}, span)
}

func (a *Tree) NewFunType(
	paramTypes []NodeID,
	returnType NodeID,
	sync SyncMode,
	noescapeParams []bool,
	nostoreParams []bool,
	noescapeReturn bool,
	nostoreReturn bool,
	span base.Span,
) NodeID {
	return a.node(
		FunType{
			ParamTypes:     paramTypes,
			ReturnType:     returnType,
			Sync:           sync,
			NoescapeParams: noescapeParams,
			NostoreParams:  nostoreParams,
			NoescapeReturn: noescapeReturn,
			NostoreReturn:  nostoreReturn,
		},
		span,
	)
}

func (a *Tree) NewArrayLiteral(elems []NodeID, span base.Span) NodeID {
	return a.node(ArrayLiteral{Elems: elems}, span)
}

func (a *Tree) NewEmptySlice(span base.Span) NodeID {
	return a.node(EmptySlice{}, span)
}

func (a *Tree) NewIndex(target NodeID, index NodeID, span base.Span) NodeID {
	return a.node(Index{Target: target, Index: index}, span)
}

func (a *Tree) NewSubSlice(target NodeID, range_ NodeID, span base.Span) NodeID {
	return a.node(SubSlice{Target: target, Range: range_}, span)
}

func (a *Tree) NewRange(lo *NodeID, hi *NodeID, inclusive bool, span base.Span) NodeID {
	return a.node(Range{Lo: lo, Hi: hi, Inclusive: inclusive}, span)
}

func (a *Tree) NewRefType(type_ NodeID, mut bool, span base.Span) NodeID {
	return a.node(RefType{Type: type_, Mut: mut}, span)
}

func (a *Tree) NewVar(owner *Name, name Name, type_ *NodeID, expr NodeID, pub bool, mut bool, span base.Span) NodeID {
	return a.node(Var{Owner: owner, Name: name, Type: type_, Expr: expr, Pub: pub, Mut: mut}, span)
}

func (a *Tree) Node(id NodeID) *Node {
	node, ok := a.nodes[id]
	if !ok {
		panic(base.Errorf("unknown node id: %d", id))
	}
	return node
}

func (a *Tree) Iter(f func(NodeID) bool) {
	for id := range a.nodes {
		if !f(id) {
			return
		}
	}
}

// DeleteNode removes the node with the given id and every descendant from the
// Tree. References from parent nodes are unlinked: optional positions (slice
// element, nilable pointer) are cleared; required positions (e.g. If.Then,
// MatchArm.Body, Binary.LHS) cause a panic.
func (a *Tree) DeleteNode(id NodeID) {
	for parentID, parent := range a.nodes {
		if parentID == id {
			continue
		}
		a.unlinkChild(parent, id)
	}
	var del func(NodeID)
	del = func(nid NodeID) {
		a.Walk(nid, del)
		delete(a.nodes, nid)
	}
	del(id)
}

// FindNode recursively searches the subtree rooted at `root` for a node whose
// Kind matches type T. Returns the first matching NodeID, or 0 and false.
func FindNode[T Kind](a *Tree, root NodeID) (NodeID, bool) {
	if _, ok := a.Node(root).Kind.(T); ok {
		return root, true
	}
	var found NodeID
	a.Walk(root, func(child NodeID) {
		if found != 0 {
			return
		}
		if id, ok := FindNode[T](a, child); ok {
			found = id
		}
	})
	return found, found != 0
}

func (a *Tree) Walk(id NodeID, f func(NodeID)) { //nolint:funlen
	node := a.Node(id)
	switch kind := node.Kind.(type) {
	case Discard:
		f(kind.Value)
	case Assign:
		f(kind.LHS)
		f(kind.RHS)
	case Binary:
		f(kind.LHS)
		f(kind.RHS)
	case Unary:
		f(kind.Expr)
	case Block:
		for i := range len(kind.Exprs) {
			f(kind.Exprs[i])
		}
	case Call:
		f(kind.Callee)
		for i := range len(kind.Args) {
			f(kind.Args[i])
		}
	case Deref:
		f(kind.Expr)
	case Import:
	case Export:
		f(kind.Target)
	case Module:
		for i := range len(kind.Decls) {
			f(kind.Decls[i])
		}
	case Match:
		f(kind.Expr)
		for _, arm := range kind.Arms {
			for _, p := range arm.Patterns {
				f(p)
			}
			if arm.Guard != nil {
				f(*arm.Guard)
			}
			f(arm.Body)
		}
		if kind.Else != nil {
			f(kind.Else.Body)
		}
	case When:
		for _, case_ := range kind.Cases {
			f(case_.Cond)
			f(case_.Body)
		}
		if kind.Else != nil {
			f(*kind.Else)
		}
	case ValueWhen:
		f(kind.Subject)
		for _, arm := range kind.Arms {
			for _, p := range arm.Patterns {
				f(p)
			}
			if arm.Guard != nil {
				f(*arm.Guard)
			}
			f(arm.Body)
		}
		if kind.Else != nil {
			f(*kind.Else)
		}
	case ValuePattern:
		f(kind.Lo)
		if kind.Hi != nil {
			f(*kind.Hi)
		}
	case If:
		f(kind.Cond)
		f(kind.Then)
		if kind.Else != nil {
			f(*kind.Else)
		}
	case For:
		if kind.Cond != nil {
			f(*kind.Cond)
		}
		f(kind.Body)

	case FunDecl:
		for i := range len(kind.TypeParams) {
			f(kind.TypeParams[i])
		}
		for i := range len(kind.Params) {
			f(kind.Params[i])
		}
		f(kind.ReturnType)
	case Fun:
		for i := range len(kind.TypeParams) {
			f(kind.TypeParams[i])
		}
		for i := range len(kind.Params) {
			f(kind.Params[i])
		}
		f(kind.ReturnType)
		f(kind.Block)
	case FunLit:
		for i := range len(kind.Captures) {
			f(kind.Captures[i])
		}
		for i := range len(kind.Params) {
			f(kind.Params[i])
		}
		f(kind.ReturnType)
		f(kind.Block)
	case FunType:
		for i := range len(kind.ParamTypes) {
			f(kind.ParamTypes[i])
		}
		f(kind.ReturnType)
	case FunParam:
		f(kind.Type)
		if kind.Default != nil {
			f(*kind.Default)
		}
	case Struct:
		for i := range len(kind.TypeParams) {
			f(kind.TypeParams[i])
		}
		for i := range len(kind.Fields) {
			f(kind.Fields[i])
		}
	case Shape:
		for i := range len(kind.TypeParams) {
			f(kind.TypeParams[i])
		}
		for i := range len(kind.Funs) {
			f(kind.Funs[i])
		}
	case Union:
		for i := range len(kind.TypeParams) {
			f(kind.TypeParams[i])
		}
		for i := range len(kind.Variants) {
			f(kind.Variants[i])
		}
	case Enum:
		f(kind.Backing)
		for i := range len(kind.Params) {
			f(kind.Params[i])
		}
		for i := range len(kind.Variants) {
			f(kind.Variants[i])
		}
	case EnumVariant:
		for i := range len(kind.Args) {
			f(kind.Args[i])
		}
		if kind.Tag != nil {
			f(*kind.Tag)
		}
	case TypeParam:
		if kind.Constraint != nil {
			f(*kind.Constraint)
		}
		if kind.Default != nil {
			f(*kind.Default)
		}
	case StructField:
		f(kind.Type)
	case FieldAccess:
		f(kind.Target)
		for _, typeArg := range kind.TypeArgs {
			f(typeArg)
		}
	case TypeConstruction:
		f(kind.Target)
		for i := range len(kind.Args) {
			f(kind.Args[i])
		}
	case ArrayConstruction:
		f(kind.Len)
		if kind.Fill != nil {
			f(*kind.Fill)
		}
		if kind.Elem != nil {
			f(*kind.Elem)
		}
	case AllocatorVar:
		f(kind.Expr)
	case ArrayType:
		f(kind.Len)
		f(kind.Elem)
	case SliceType:
		f(kind.Elem)
	case ArrayLiteral:
		for i := range len(kind.Elems) {
			f(kind.Elems[i])
		}
	case EmptySlice:
	case Index:
		f(kind.Target)
		f(kind.Index)
	case SubSlice:
		f(kind.Target)
		f(kind.Range)
	case Range:
		if kind.Lo != nil {
			f(*kind.Lo)
		}
		if kind.Hi != nil {
			f(*kind.Hi)
		}
	case Return:
		f(kind.Expr)
	case Break:
	case Continue:
	case Defer:
		f(kind.Block)
	case Ident:
		for i := range len(kind.TypeArgs) {
			f(kind.TypeArgs[i])
		}
	case Int:
	case Float:
	case Bool:
	case String:
	case RuneLiteral:
	case FString:
		for i := range len(kind.Parts) {
			f(kind.Parts[i])
		}
	case FStringExpr:
		f(kind.Expr)
		for i := range len(kind.Args) {
			f(kind.Args[i])
		}
	case Var:
		if kind.Type != nil {
			f(*kind.Type)
		}
		f(kind.Expr)
	case SimpleType:
		for i := range len(kind.TypeArgs) {
			f(kind.TypeArgs[i])
		}
	case QualifiedType:
		for i := range len(kind.TypeArgs) {
			f(kind.TypeArgs[i])
		}
	case TypeProjection:
		f(kind.Base)
		for i := range len(kind.TypeArgs) {
			f(kind.TypeArgs[i])
		}
	case VariantPattern:
		f(kind.Type)
	case OptionType:
		f(kind.Elem)
	case ResultType:
		f(kind.Elem)
	case Ref:
		f(kind.Target)
	case RefType:
		f(kind.Type)
	case CompIf:
		f(kind.Cond)
		for _, id := range kind.Body {
			f(id)
		}
	case InferredType:
	case Try:
		f(kind.Expr)
		if kind.Is != nil {
			f(*kind.Is)
		}
		if kind.Else != nil {
			f(kind.Else.Body)
		}
	case Capture:
	default:
		panic(base.Errorf("unknown node kind: %T", kind))
	}
}

func (a *Tree) Debug(id NodeID, children bool, indent int, skipIDs ...bool) string { //nolint:funlen
	skipNodeIDs := len(skipIDs) > 0 && skipIDs[0]
	node := a.Node(id)
	prefix := strings.Repeat(" ", indent)
	kindName := strings.TrimPrefix(fmt.Sprintf("%T", node.Kind), "parsetree.")
	attrs := []string{}
	type childAttr struct {
		name string
		ids  []NodeID
	}
	childAttrs := []childAttr{}
	addAttr := func(name, value string) {
		attrs = append(attrs, fmt.Sprintf("%s=%s", name, value))
	}
	addChild := func(name string, ids ...NodeID) {
		childAttrs = append(childAttrs, childAttr{name: name, ids: ids})
	}
	addArgNames := func(names []*Name) {
		for i, n := range names {
			if n != nil {
				addAttr(fmt.Sprintf("args[%d].name", i), fmt.Sprintf("%q", n.Name))
			}
		}
	}
	nodeIDKind := func(id NodeID) string {
		kindName := strings.TrimPrefix(fmt.Sprintf("%T", a.Node(id).Kind), "parsetree.")
		return fmt.Sprintf("%s:%s", id, kindName)
	}
	nodeIDList := func(ids []NodeID) string {
		parts := make([]string, 0, len(ids))
		for _, id := range ids {
			parts = append(parts, nodeIDKind(id))
		}
		return fmt.Sprintf("[%s]", strings.Join(parts, ","))
	}
	blockExprList := func(ids []NodeID) string {
		if len(ids) <= 10 {
			return nodeIDList(ids)
		}
		parts := make([]string, 0, 10)
		for i := range 8 {
			parts = append(parts, nodeIDKind(ids[i]))
		}
		parts = append(parts, fmt.Sprintf("... %d more ...", len(ids)-9))
		parts = append(parts, nodeIDKind(ids[len(ids)-1]))
		return fmt.Sprintf("[%s]", strings.Join(parts, ","))
	}
	switch kind := node.Kind.(type) {
	case Discard:
		if !children {
			addAttr("value", nodeIDKind(kind.Value))
		} else {
			addChild("value", kind.Value)
		}
	case Assign:
		if kind.Op != nil {
			addAttr("op", string(*kind.Op))
		}
		if !children {
			addAttr("lhs", nodeIDKind(kind.LHS))
			addAttr("rhs", nodeIDKind(kind.RHS))
		} else {
			addChild("lhs", kind.LHS)
			addChild("rhs", kind.RHS)
		}
	case Unary:
		addAttr("op", fmt.Sprint(kind.Op))
		if !children {
			addAttr("expr", nodeIDKind(kind.Expr))
		} else {
			addChild("expr", kind.Expr)
		}
	case Binary:
		addAttr("op", fmt.Sprint(kind.Op))
		if !children {
			addAttr("lhs", nodeIDKind(kind.LHS))
			addAttr("rhs", nodeIDKind(kind.RHS))
		} else {
			addChild("lhs", kind.LHS)
			addChild("rhs", kind.RHS)
		}
	case Block:
		if !children {
			addAttr("exprs", blockExprList(kind.Exprs))
		} else {
			addChild("exprs", kind.Exprs...)
		}
	case Call:
		addArgNames(kind.ArgNames)
		if !children {
			addAttr("callee", nodeIDKind(kind.Callee))
			addAttr("args", nodeIDList(kind.Args))
		} else {
			addChild("callee", kind.Callee)
			addChild("args", kind.Args...)
		}
	case Deref:
		if !children {
			addAttr("expr", nodeIDKind(kind.Expr))
		} else {
			addChild("expr", kind.Expr)
		}
	case Match:
		addAttr("arms", fmt.Sprintf("%d", len(kind.Arms)))
		if !children {
			addAttr("expr", nodeIDKind(kind.Expr))
		} else {
			addChild("expr", kind.Expr)
			for i, arm := range kind.Arms {
				addAttr(fmt.Sprintf("arm[%d].pattern", i), nodeIDKind(arm.Patterns[0]))
				for j, p := range arm.Patterns[1:] {
					addAttr(fmt.Sprintf("arm[%d].pattern.or[%d]", i, j), nodeIDKind(p))
				}
				if arm.Binding != nil {
					addAttr(fmt.Sprintf("arm[%d].binding", i), arm.Binding.Name)
				}
				if arm.Ref {
					addAttr(fmt.Sprintf("arm[%d].ref", i), "true")
				}
				if arm.Mut {
					addAttr(fmt.Sprintf("arm[%d].mut", i), "true")
				}
				if arm.Guard != nil {
					addChild(fmt.Sprintf("arm[%d].guard", i), *arm.Guard)
				}
				addChild(fmt.Sprintf("arm[%d].body", i), arm.Body)
			}
			if kind.Else != nil {
				if kind.Else.Binding != nil {
					addAttr("else.binding", kind.Else.Binding.Name)
				}
				if kind.Else.Ref {
					addAttr("else.ref", "true")
				}
				if kind.Else.Mut {
					addAttr("else.mut", "true")
				}
				addChild("else.body", kind.Else.Body)
			}
		}
	case When:
		addAttr("cases", fmt.Sprintf("%d", len(kind.Cases)))
		if children {
			for i, case_ := range kind.Cases {
				addChild(fmt.Sprintf("case[%d].cond", i), case_.Cond)
				addChild(fmt.Sprintf("case[%d].body", i), case_.Body)
			}
			if kind.Else != nil {
				addChild("else", *kind.Else)
			}
		}
	case ValueWhen:
		addAttr("arms", fmt.Sprintf("%d", len(kind.Arms)))
		if !children {
			addAttr("subject", nodeIDKind(kind.Subject))
		} else {
			addChild("subject", kind.Subject)
			for i, arm := range kind.Arms {
				addChild(fmt.Sprintf("arm[%d].pattern", i), arm.Patterns[0])
				for j, p := range arm.Patterns[1:] {
					addChild(fmt.Sprintf("arm[%d].pattern.or[%d]", i, j), p)
				}
				if arm.Guard != nil {
					addChild(fmt.Sprintf("arm[%d].guard", i), *arm.Guard)
				}
				addChild(fmt.Sprintf("arm[%d].body", i), arm.Body)
			}
			if kind.Else != nil {
				addChild("else", *kind.Else)
			}
		}
	case ValuePattern:
		if kind.Hi != nil {
			addAttr("inclusive", fmt.Sprintf("%t", kind.Inclusive))
		}
		if !children {
			addAttr("lo", nodeIDKind(kind.Lo))
			if kind.Hi != nil {
				addAttr("hi", nodeIDKind(*kind.Hi))
			}
		} else {
			addChild("lo", kind.Lo)
			if kind.Hi != nil {
				addChild("hi", *kind.Hi)
			}
		}
	case If:
		if !children {
			addAttr("cond", nodeIDKind(kind.Cond))
			addAttr("then", nodeIDKind(kind.Then))
			if kind.Else != nil {
				addAttr("else", nodeIDKind(*kind.Else))
			}
		} else {
			addChild("cond", kind.Cond)
			addChild("then", kind.Then)
			if kind.Else != nil {
				addChild("else", *kind.Else)
			}
		}
	case For:
		if kind.Binding != nil {
			addAttr("binding", kind.Binding.Name)
		}
		if kind.Ref {
			addAttr("ref", "true")
		}
		if kind.Mut {
			addAttr("mut", "true")
		}
		if kind.Index != nil {
			addAttr("index", kind.Index.Name)
		}
		if !children {
			if kind.Cond != nil {
				addAttr("cond", nodeIDKind(*kind.Cond))
			}
			addAttr("body", nodeIDKind(kind.Body))
		} else {
			if kind.Cond != nil {
				addChild("cond", *kind.Cond)
			}
			addChild("body", kind.Body)
		}
	case Return:
		if !children {
			addAttr("expr", nodeIDKind(kind.Expr))
		} else {
			addChild("expr", kind.Expr)
		}
	case Break, Continue:
	case Defer:
		if !children {
			addAttr("block", nodeIDKind(kind.Block))
		} else {
			addChild("block", kind.Block)
		}
	case Import:
		if kind.Pub {
			addAttr("pub", "true")
		}
		if kind.Alias != nil {
			addAttr("alias", fmt.Sprintf("%q", kind.Alias.Name))
		}
		addAttr("path", strings.Join(kind.Segments, "::"))
	case Export:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if !children {
			addAttr("target", nodeIDKind(kind.Target))
		} else {
			addChild("target", kind.Target)
		}
	case Module:
		addAttr("fileName", fmt.Sprintf("%q", kind.FileName))
		addAttr("name", fmt.Sprintf("%q", kind.Name))
		addAttr("main", fmt.Sprintf("%t", kind.Main))
		if !children {
			addAttr("decls", nodeIDList(kind.Decls))
		} else {
			addChild("decls", kind.Decls...)
		}
	case FunDecl:
		if kind.Owner != nil {
			addAttr("owner", fmt.Sprintf("%q", kind.Owner.Name))
		}
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if kind.Pub {
			addAttr("pub", "true")
		}
		if kind.Extern && kind.ExternName != kind.Name.Name {
			addAttr("externName", fmt.Sprintf("%q", kind.ExternName))
		}
		if kind.NoescapeReturn {
			addAttr("noescapeReturn", "true")
		}
		if kind.NostoreReturn {
			addAttr("nostoreReturn", "true")
		}
		if kind.Variadic != nil {
			addAttr("variadic", strconv.Itoa(*kind.Variadic))
		}
		if !children {
			if len(kind.TypeParams) > 0 {
				addAttr("typeParams", nodeIDList(kind.TypeParams))
			}
			addAttr("params", nodeIDList(kind.Params))
			addAttr("returnType", nodeIDKind(kind.ReturnType))
		} else {
			if len(kind.TypeParams) > 0 {
				addChild("typeParams", kind.TypeParams...)
			}
			addChild("params", kind.Params...)
			addChild("returnType", kind.ReturnType)
		}
	case Fun:
		if kind.Owner != nil {
			addAttr("owner", fmt.Sprintf("%q", kind.Owner.Name))
		}
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if kind.Pub {
			addAttr("pub", "true")
		}
		if kind.Sync == SyncUnsync {
			addAttr("unsync", "true")
		}
		if kind.NoescapeReturn {
			addAttr("noescapeReturn", "true")
		}
		if kind.NostoreReturn {
			addAttr("nostoreReturn", "true")
		}
		if !children {
			if len(kind.TypeParams) > 0 {
				addAttr("typeParams", nodeIDList(kind.TypeParams))
			}
			addAttr("params", nodeIDList(kind.Params))
			addAttr("returnType", nodeIDKind(kind.ReturnType))
			addAttr("block", nodeIDKind(kind.Block))
		} else {
			if len(kind.TypeParams) > 0 {
				addChild("typeParams", kind.TypeParams...)
			}
			addChild("params", kind.Params...)
			addChild("returnType", kind.ReturnType)
			addChild("block", kind.Block)
		}
	case FunLit:
		if kind.Sync == SyncUnsync {
			addAttr("unsync", "true")
		}
		if kind.NoescapeReturn {
			addAttr("noescapeReturn", "true")
		}
		if kind.NostoreReturn {
			addAttr("nostoreReturn", "true")
		}
		if !children {
			if len(kind.Captures) > 0 {
				addAttr("captures", nodeIDList(kind.Captures))
			}
			addAttr("params", nodeIDList(kind.Params))
			addAttr("returnType", nodeIDKind(kind.ReturnType))
			addAttr("block", nodeIDKind(kind.Block))
		} else {
			if len(kind.Captures) > 0 {
				addChild("captures", kind.Captures...)
			}
			addChild("params", kind.Params...)
			addChild("returnType", kind.ReturnType)
			addChild("block", kind.Block)
		}
	case Capture:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		switch kind.Mode {
		case CaptureByValue:
			// default, no attribute needed
		case CaptureByRef:
			addAttr("mode", "ref")
		case CaptureByMutRef:
			addAttr("mode", "mut_ref")
		}
	case FunParam:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if kind.Noescape {
			addAttr("noescape", "true")
		}
		if kind.Nostore {
			addAttr("nostore", "true")
		}
		if !children {
			addAttr("type", nodeIDKind(kind.Type))
		} else {
			addChild("type", kind.Type)
		}
		if kind.Default != nil {
			if !children {
				addAttr("default", nodeIDKind(*kind.Default))
			} else {
				addChild("default", *kind.Default)
			}
		}
	case FunType:
		if kind.Sync == SyncSync {
			addAttr("sync", "true")
		}
		if kind.Sync == SyncUnsync {
			addAttr("unsync", "true")
		}
		if slices.Contains(kind.NoescapeParams, true) {
			addAttr("noescape", fmt.Sprintf("%v", kind.NoescapeParams))
		}
		if slices.Contains(kind.NostoreParams, true) {
			addAttr("nostore", fmt.Sprintf("%v", kind.NostoreParams))
		}
		if kind.NoescapeReturn {
			addAttr("noescapeReturn", "true")
		}
		if kind.NostoreReturn {
			addAttr("nostoreReturn", "true")
		}
		if !children {
			addAttr("paramTypes", nodeIDList(kind.ParamTypes))
			addAttr("returnType", nodeIDKind(kind.ReturnType))
		} else {
			addChild("paramTypes", kind.ParamTypes...)
			addChild("returnType", kind.ReturnType)
		}
	case Struct:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if kind.Pub {
			addAttr("pub", "true")
		}
		if kind.Nocopy {
			addAttr("nocopy", "true")
		}
		if kind.Unsafe {
			addAttr("unsafe", "true")
		}
		if kind.Sync == SyncSync {
			addAttr("sync", "true")
		}
		if kind.Sync == SyncUnsync {
			addAttr("unsync", "true")
		}
		if !children {
			if len(kind.TypeParams) > 0 {
				addAttr("typeParams", nodeIDList(kind.TypeParams))
			}
			addAttr("fields", nodeIDList(kind.Fields))
		} else {
			if len(kind.TypeParams) > 0 {
				addChild("typeParams", kind.TypeParams...)
			}
			addChild("fields", kind.Fields...)
		}
	case Shape:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if kind.Pub {
			addAttr("pub", "true")
		}
		if !children {
			if len(kind.TypeParams) > 0 {
				addAttr("typeParams", nodeIDList(kind.TypeParams))
			}
			addAttr("funs", nodeIDList(kind.Funs))
		} else {
			if len(kind.TypeParams) > 0 {
				addChild("typeParams", kind.TypeParams...)
			}
			addChild("funs", kind.Funs...)
		}
	case Union:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if kind.Pub {
			addAttr("pub", "true")
		}
		if kind.Nocopy {
			addAttr("nocopy", "true")
		}
		if kind.Unsafe {
			addAttr("unsafe", "true")
		}
		if kind.Sync == SyncSync {
			addAttr("sync", "true")
		}
		if kind.Sync == SyncUnsync {
			addAttr("unsync", "true")
		}
		if !children {
			if len(kind.TypeParams) > 0 {
				addAttr("typeParams", nodeIDList(kind.TypeParams))
			}
			addAttr("variants", nodeIDList(kind.Variants))
		} else {
			if len(kind.TypeParams) > 0 {
				addChild("typeParams", kind.TypeParams...)
			}
			addChild("variants", kind.Variants...)
		}
	case Enum:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if kind.Pub {
			addAttr("pub", "true")
		}
		if kind.Open {
			addAttr("open", "true")
		}
		if !children {
			addAttr("backing", nodeIDKind(kind.Backing))
			if len(kind.Params) > 0 {
				addAttr("params", nodeIDList(kind.Params))
			}
			addAttr("variants", nodeIDList(kind.Variants))
		} else {
			addChild("backing", kind.Backing)
			if len(kind.Params) > 0 {
				addChild("params", kind.Params...)
			}
			addChild("variants", kind.Variants...)
		}
	case EnumVariant:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		addArgNames(kind.ArgNames)
		if len(kind.Args) > 0 {
			if !children {
				addAttr("args", nodeIDList(kind.Args))
			} else {
				addChild("args", kind.Args...)
			}
		}
		if kind.Tag != nil {
			if !children {
				addAttr("tag", nodeIDKind(*kind.Tag))
			} else {
				addChild("tag", *kind.Tag)
			}
		}
	case TypeParam:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if kind.Value {
			addAttr("value", "true")
		}
		if kind.Sync == SyncSync {
			addAttr("sync", "true")
		}
		if kind.Constraint != nil {
			if !children {
				addAttr("constraint", nodeIDKind(*kind.Constraint))
			} else {
				addChild("constraint", *kind.Constraint)
			}
		}
		if kind.Default != nil {
			if !children {
				addAttr("default", nodeIDKind(*kind.Default))
			} else {
				addChild("default", *kind.Default)
			}
		}
	case StructField:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if kind.Pub {
			addAttr("pub", "true")
		}
		if !children {
			addAttr("type", nodeIDKind(kind.Type))
		} else {
			addChild("type", kind.Type)
		}
	case TypeConstruction:
		addArgNames(kind.ArgNames)
		if !children {
			addAttr("target", nodeIDKind(kind.Target))
			addAttr("args", nodeIDList(kind.Args))
		} else {
			addChild("target", kind.Target)
			addChild("args", kind.Args...)
		}
	case ArrayConstruction:
		if !children {
			addAttr("len", nodeIDKind(kind.Len))
		} else {
			addChild("len", kind.Len)
		}
		if kind.Unsafe {
			addAttr("unsafe", "true")
		}
		if kind.Fill != nil {
			if !children {
				addAttr("fill", nodeIDKind(*kind.Fill))
			} else {
				addChild("fill", *kind.Fill)
			}
		}
		if kind.Elem != nil {
			if !children {
				addAttr("elem", nodeIDKind(*kind.Elem))
			} else {
				addChild("elem", *kind.Elem)
			}
		}
	case AllocatorVar:
		addAttr("name", kind.Name.Name)
		if !children {
			addAttr("expr", nodeIDKind(kind.Expr))
		} else {
			addChild("expr", kind.Expr)
		}
	case FieldAccess:
		if !children {
			addAttr("target", nodeIDKind(kind.Target))
			addAttr("field", kind.Field.Name)
		} else {
			addChild("target", kind.Target)
			addAttr("field", kind.Field.Name)
		}
		if len(kind.TypeArgs) > 0 {
			if !children {
				addAttr("typeArgs", nodeIDList(kind.TypeArgs))
			} else {
				addChild("typeArgs", kind.TypeArgs...)
			}
		}
	case Ident:
		addAttr("name", fmt.Sprintf("%q", kind.Name))
		if len(kind.TypeArgs) > 0 {
			if !children {
				addAttr("typeArgs", nodeIDList(kind.TypeArgs))
			} else {
				addChild("typeArgs", kind.TypeArgs...)
			}
		}
	case Int:
		addAttr("value", kind.Value.String())
	case Float:
		addAttr("value", strconv.FormatFloat(*kind.F64Value, 'g', -1, 64))
	case Bool:
		addAttr("value", fmt.Sprintf("%t", kind.Value))
	case String:
		addAttr("value", fmt.Sprintf("%q", kind.Value))
		if kind.Bytes {
			addAttr("bytes", "true")
		}
	case RuneLiteral:
		addAttr("value", fmt.Sprintf("'%c'(%d)", rune(kind.Value), kind.Value))
	case FString:
		if kind.Bytes {
			addAttr("bytes", "true")
		}
		if !children {
			addAttr("parts", nodeIDList(kind.Parts))
		} else {
			addChild("parts", kind.Parts...)
		}
	case FStringExpr:
		addArgNames(kind.ArgNames)
		if !children {
			addAttr("expr", nodeIDKind(kind.Expr))
			addAttr("args", nodeIDList(kind.Args))
		} else {
			addChild("expr", kind.Expr)
			addChild("args", kind.Args...)
		}
	case Var:
		if kind.Owner != nil {
			addAttr("owner", fmt.Sprintf("%q", kind.Owner.Name))
		}
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if kind.Pub {
			addAttr("pub", "true")
		}
		if kind.Mut {
			addAttr("mut", "true")
		}
		if kind.Type != nil {
			if !children {
				addAttr("type", nodeIDKind(*kind.Type))
			} else {
				addChild("type", *kind.Type)
			}
		}
		if !children {
			addAttr("expr", nodeIDKind(kind.Expr))
		} else {
			addChild("expr", kind.Expr)
		}
	case ArrayType:
		if !children {
			addAttr("len", nodeIDKind(kind.Len))
			addAttr("type", nodeIDKind(kind.Elem))
		} else {
			addChild("len", kind.Len)
			addChild("type", kind.Elem)
		}
	case SliceType:
		if kind.Mut {
			addAttr("mut", "true")
		}
		if !children {
			addAttr("type", nodeIDKind(kind.Elem))
		} else {
			addChild("type", kind.Elem)
		}
	case ArrayLiteral:
		addAttr("len", fmt.Sprintf("%d", len(kind.Elems)))
		if len(kind.Elems) > 0 {
			if !children {
				addAttr("first", nodeIDKind(kind.Elems[0]))
			} else {
				addChild("first", kind.Elems[0])
			}
		}
	case EmptySlice:
	case Index:
		if !children {
			addAttr("target", nodeIDKind(kind.Target))
			addAttr("index", nodeIDKind(kind.Index))
		} else {
			addChild("target", kind.Target)
			addChild("index", kind.Index)
		}
	case SubSlice:
		if !children {
			addAttr("target", nodeIDKind(kind.Target))
			addAttr("range", nodeIDKind(kind.Range))
		} else {
			addChild("target", kind.Target)
			addChild("range", kind.Range)
		}
	case Range:
		addAttr("inclusive", fmt.Sprintf("%t", kind.Inclusive))
		if !children {
			if kind.Lo != nil {
				addAttr("lo", nodeIDKind(*kind.Lo))
			}
			if kind.Hi != nil {
				addAttr("hi", nodeIDKind(*kind.Hi))
			}
		} else {
			if kind.Lo != nil {
				addChild("lo", *kind.Lo)
			}
			if kind.Hi != nil {
				addChild("hi", *kind.Hi)
			}
		}
	case SimpleType:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if len(kind.TypeArgs) > 0 {
			if !children {
				addAttr("typeArgs", nodeIDList(kind.TypeArgs))
			} else {
				addChild("typeArgs", kind.TypeArgs...)
			}
		}
	case QualifiedType:
		addAttr("module", fmt.Sprintf("%q", kind.Module.Name))
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if len(kind.TypeArgs) > 0 {
			if !children {
				addAttr("typeArgs", nodeIDList(kind.TypeArgs))
			} else {
				addChild("typeArgs", kind.TypeArgs...)
			}
		}
	case TypeProjection:
		addAttr("name", fmt.Sprintf("%q", kind.Name.Name))
		if !children {
			addAttr("base", nodeIDKind(kind.Base))
		} else {
			addChild("base", kind.Base)
		}
		if len(kind.TypeArgs) > 0 {
			if !children {
				addAttr("typeArgs", nodeIDList(kind.TypeArgs))
			} else {
				addChild("typeArgs", kind.TypeArgs...)
			}
		}
	case VariantPattern:
		addAttr("variant", fmt.Sprintf("%q", kind.Variant.Name))
		if !children {
			addAttr("type", nodeIDKind(kind.Type))
		} else {
			addChild("type", kind.Type)
		}
	case OptionType:
		if !children {
			addAttr("elem", nodeIDKind(kind.Elem))
		} else {
			addChild("elem", kind.Elem)
		}
	case ResultType:
		if !children {
			addAttr("elem", nodeIDKind(kind.Elem))
		} else {
			addChild("elem", kind.Elem)
		}
	case CompIf:
		if !children {
			addAttr("cond", nodeIDKind(kind.Cond))
			addAttr("body", blockExprList(kind.Body))
		} else {
			addChild("cond", kind.Cond)
			addChild("body", kind.Body...)
		}
	case InferredType:
	case Try:
		if kind.Else != nil && kind.Else.Binding != nil {
			addAttr("else.binding", kind.Else.Binding.Name)
		}
		if !children {
			addAttr("expr", nodeIDKind(kind.Expr))
			if kind.Is != nil {
				addAttr("is", nodeIDKind(*kind.Is))
			}
			if kind.Else != nil {
				addAttr("else.body", nodeIDKind(kind.Else.Body))
			}
		} else {
			addChild("expr", kind.Expr)
			if kind.Is != nil {
				addChild("is", *kind.Is)
			}
			if kind.Else != nil {
				addChild("else.body", kind.Else.Body)
			}
		}
	case Ref:
		if kind.Mut {
			addAttr("mut", "true")
		}
		if !children {
			addAttr("target", nodeIDKind(kind.Target))
		} else {
			addChild("target", kind.Target)
		}
	case RefType:
		if kind.Mut {
			addAttr("mut", "true")
		}
		if !children {
			addAttr("type", nodeIDKind(kind.Type))
		} else {
			addChild("type", kind.Type)
		}
	default:
		panic(base.Errorf("unknown node kind: %T", kind))
	}
	var line string
	if skipNodeIDs {
		line = fmt.Sprintf("%s%s(%s)", prefix, kindName, strings.Join(attrs, ","))
	} else {
		line = fmt.Sprintf("%s%s:%s(%s)", prefix, id, kindName, strings.Join(attrs, ","))
	}
	if !children || len(childAttrs) == 0 {
		return line
	}
	lines := []string{line}
	childPrefix := strings.Repeat(" ", indent+2)
	for _, child := range childAttrs {
		for i, childID := range child.ids {
			name := child.name
			if len(child.ids) > 1 {
				name = fmt.Sprintf("%s[%d]", name, i)
			}
			childDebug := a.Debug(childID, children, indent+2, skipNodeIDs)
			childDebug = strings.TrimPrefix(childDebug, childPrefix)
			lines = append(lines, fmt.Sprintf("%s%s=%s", childPrefix, name, childDebug))
		}
	}
	return strings.Join(lines, "\n")
}

func (a *Tree) unlinkChild(parent *Node, childID NodeID) { //nolint:funlen,gocyclo
	required := func(id NodeID) {
		if id == childID {
			panic(base.Errorf("cannot delete node %s: required child of %s (%T)",
				childID, parent.ID, parent.Kind))
		}
	}
	removeFromSlice := func(s []NodeID) []NodeID {
		for i := len(s) - 1; i >= 0; i-- {
			if s[i] == childID {
				s = slices.Delete(s, i, i+1)
			}
		}
		return s
	}
	// A list that runs parallel to another (`ArgNames` beside `Args`,
	// `NoescapeParams` and `NostoreParams` beside `ParamTypes`) loses the
	// entry at the same index, or from there on each entry would describe its
	// neighbour. ArgNames is nil when no argument is named.
	switch k := parent.Kind.(type) {
	case Discard:
		required(k.Value)
	case Assign:
		required(k.LHS)
		required(k.RHS)
	case Binary:
		required(k.LHS)
		required(k.RHS)
	case Unary:
		required(k.Expr)
	case Call:
		required(k.Callee)
		if i := slices.Index(k.Args, childID); i >= 0 && k.ArgNames != nil {
			k.ArgNames = slices.Delete(k.ArgNames, i, i+1)
		}
		k.Args = removeFromSlice(k.Args)
		parent.Kind = k
	case Deref:
		required(k.Expr)
	case If:
		required(k.Cond)
		required(k.Then)
		if k.Else != nil && *k.Else == childID {
			k.Else = nil
			parent.Kind = k
		}
	case For:
		required(k.Body)
		if k.Cond != nil && *k.Cond == childID {
			k.Cond = nil
			parent.Kind = k
		}
	case Match:
		required(k.Expr)
		for i, arm := range k.Arms {
			for _, p := range arm.Patterns {
				required(p)
			}
			required(arm.Body)
			if arm.Guard != nil && *arm.Guard == childID {
				arm.Guard = nil
				k.Arms[i] = arm
				parent.Kind = k
			}
		}
		if k.Else != nil {
			required(k.Else.Body)
		}
	case When:
		for _, c := range k.Cases {
			required(c.Cond)
			required(c.Body)
		}
		if k.Else != nil && *k.Else == childID {
			k.Else = nil
			parent.Kind = k
		}
	case ValueWhen:
		required(k.Subject)
		for i, arm := range k.Arms {
			for _, p := range arm.Patterns {
				required(p)
			}
			required(arm.Body)
			if arm.Guard != nil && *arm.Guard == childID {
				arm.Guard = nil
				k.Arms[i] = arm
				parent.Kind = k
			}
		}
		if k.Else != nil && *k.Else == childID {
			k.Else = nil
			parent.Kind = k
		}
	case ValuePattern:
		required(k.Lo)
		if k.Hi != nil && *k.Hi == childID {
			k.Hi = nil
			parent.Kind = k
		}
	case Block:
		k.Exprs = removeFromSlice(k.Exprs)
		parent.Kind = k
	case Module:
		k.Decls = removeFromSlice(k.Decls)
		parent.Kind = k
	case FunDecl:
		required(k.ReturnType)
		k.TypeParams = removeFromSlice(k.TypeParams)
		k.Params = removeFromSlice(k.Params)
		parent.Kind = k
	case Fun:
		required(k.Block)
		required(k.ReturnType)
		k.TypeParams = removeFromSlice(k.TypeParams)
		k.Params = removeFromSlice(k.Params)
		parent.Kind = k
	case FunLit:
		required(k.Block)
		required(k.ReturnType)
		k.Captures = removeFromSlice(k.Captures)
		k.Params = removeFromSlice(k.Params)
		parent.Kind = k
	case FunType:
		required(k.ReturnType)
		if i := slices.Index(k.ParamTypes, childID); i >= 0 {
			k.NoescapeParams = slices.Delete(k.NoescapeParams, i, i+1)
			k.NostoreParams = slices.Delete(k.NostoreParams, i, i+1)
		}
		k.ParamTypes = removeFromSlice(k.ParamTypes)
		parent.Kind = k
	case FunParam:
		required(k.Type)
		if k.Default != nil && *k.Default == childID {
			k.Default = nil
			parent.Kind = k
		}
	case Struct:
		k.TypeParams = removeFromSlice(k.TypeParams)
		k.Fields = removeFromSlice(k.Fields)
		parent.Kind = k
	case Shape:
		k.TypeParams = removeFromSlice(k.TypeParams)
		k.Funs = removeFromSlice(k.Funs)
		parent.Kind = k
	case Union:
		k.TypeParams = removeFromSlice(k.TypeParams)
		k.Variants = removeFromSlice(k.Variants)
		parent.Kind = k
	case Enum:
		required(k.Backing)
		k.Params = removeFromSlice(k.Params)
		k.Variants = removeFromSlice(k.Variants)
		parent.Kind = k
	case EnumVariant:
		if i := slices.Index(k.Args, childID); i >= 0 && k.ArgNames != nil {
			k.ArgNames = slices.Delete(k.ArgNames, i, i+1)
		}
		k.Args = removeFromSlice(k.Args)
		if k.Tag != nil && *k.Tag == childID {
			k.Tag = nil
		}
		parent.Kind = k
	case TypeParam:
		if k.Constraint != nil && *k.Constraint == childID {
			k.Constraint = nil
			parent.Kind = k
		}
		if k.Default != nil && *k.Default == childID {
			k.Default = nil
			parent.Kind = k
		}
	case StructField:
		required(k.Type)
	case FieldAccess:
		required(k.Target)
		k.TypeArgs = removeFromSlice(k.TypeArgs)
		parent.Kind = k
	case TypeConstruction:
		required(k.Target)
		if i := slices.Index(k.Args, childID); i >= 0 && k.ArgNames != nil {
			k.ArgNames = slices.Delete(k.ArgNames, i, i+1)
		}
		k.Args = removeFromSlice(k.Args)
		parent.Kind = k
	case ArrayConstruction:
		required(k.Len)
		if k.Fill != nil {
			required(*k.Fill)
		}
		if k.Elem != nil {
			required(*k.Elem)
		}
	case AllocatorVar:
		required(k.Expr)
	case ArrayType:
		required(k.Len)
		required(k.Elem)
	case SliceType:
		required(k.Elem)
	case ArrayLiteral:
		k.Elems = removeFromSlice(k.Elems)
		parent.Kind = k
	case Index:
		required(k.Target)
		required(k.Index)
	case SubSlice:
		required(k.Target)
		required(k.Range)
	case Range:
		if k.Lo != nil && *k.Lo == childID {
			k.Lo = nil
			parent.Kind = k
		}
		if k.Hi != nil && *k.Hi == childID {
			k.Hi = nil
			parent.Kind = k
		}
	case Return:
		required(k.Expr)
	case Defer:
		required(k.Block)
	case Ident:
		k.TypeArgs = removeFromSlice(k.TypeArgs)
		parent.Kind = k
	case Var:
		required(k.Expr)
		if k.Type != nil && *k.Type == childID {
			k.Type = nil
			parent.Kind = k
		}
	case SimpleType:
		k.TypeArgs = removeFromSlice(k.TypeArgs)
		parent.Kind = k
	case QualifiedType:
		k.TypeArgs = removeFromSlice(k.TypeArgs)
		parent.Kind = k
	case TypeProjection:
		required(k.Base)
		k.TypeArgs = removeFromSlice(k.TypeArgs)
		parent.Kind = k
	case VariantPattern:
		required(k.Type)
	case OptionType:
		required(k.Elem)
	case ResultType:
		required(k.Elem)
	case Ref:
		required(k.Target)
	case RefType:
		required(k.Type)
	case CompIf:
		required(k.Cond)
		k.Body = removeFromSlice(k.Body)
		parent.Kind = k
	case Export:
		required(k.Target)
	case Try:
		required(k.Expr)
		if k.Is != nil && *k.Is == childID {
			k.Is = nil
			parent.Kind = k
		}
		if k.Else != nil {
			required(k.Else.Body)
		}
	case FString:
		k.Parts = removeFromSlice(k.Parts)
		parent.Kind = k
	case FStringExpr:
		required(k.Expr)
		if i := slices.Index(k.Args, childID); i >= 0 && k.ArgNames != nil {
			k.ArgNames = slices.Delete(k.ArgNames, i, i+1)
		}
		k.Args = removeFromSlice(k.Args)
		parent.Kind = k
	case Import, Break, Continue, EmptySlice, Capture, Int, Float, Bool, String, RuneLiteral, InferredType:
		// no NodeID children
	default:
		panic(base.Errorf("unlinkChild: unknown node kind %T", k))
	}
}

func (a *Tree) node(kind Kind, span base.Span) NodeID {
	id := a.nextID_
	a.nodes[id] = &Node{ID: id, Span: span, Kind: kind}
	a.nextID_++
	return id
}
