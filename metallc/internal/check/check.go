// Package check is the type checker. It runs on HIR, after every
// type-independent desugar, so it only ever sees the core language: no when,
// no loop variants besides Loop/ForIn, no compound assignment, no fun-literal
// encodings.
//
// The checker never mutates HIR. Everything it learns lands in Info, side
// tables keyed by node pointer, which typed lowering (HIR to MIR) consumes.
// Declarations are checked in phases so order inside a module never matters:
//
//  1. declare: every type declaration gets an empty *types.Type, bound by
//     name. That type is the declaration's base type: `struct Box<T>` gets
//     `Box`, and `Box<Int>` is interned from it later.
//  2. complete: struct fields, union variants, enum variants are resolved
//     (possible now that every name has a type).
//  3. signatures: function types are built and bound, including namespaced
//     members (`fun Str.len` binds "len" under owner "Str").
//  4. bodies: function bodies and global initializers are checked in order.
//
// Generic function bodies are checked once, generically (type params bound to
// TypeParamType). Instantiation happens later, during MIR lowering.
package check

import (
	"math/big"
	"slices"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// Info is the checker's output: what every expression means.
type Info struct {
	// Types holds the type of every checked expression.
	Types map[hir.Expr]*types.Type
	// Bindings resolves every Ident to what it names.
	Bindings map[*hir.Ident]*Binding
	// Funs holds the signature of every function declaration, which is also
	// what its name binds to. A parameter or return type that could not be
	// read is the error type, so everything else the signature states still
	// reads.
	Funs map[*hir.Fun]*types.Type
	// Members maps an owner type to its namespaced members (`fun Str.len`,
	// `let I8.min_value`). The key is the owner's base type, never its
	// name: a program that declares its own `Ordering` must not shadow the
	// prelude's for the prelude's own bodies.
	Members map[*types.Type]map[string]*Binding
	// SliceOwner, PtrOwner and PtrMutOwner are the prelude placeholder types
	// whose member tables every slice and raw pointer resolves against. A
	// `[]Int` value is not the `Slice` placeholder's own type, so the lookup
	// needs the detour. Nothing else does, because an Int value IS the type
	// the `Int` placeholder bound and a generic instance leads to its
	// base type.
	SliceOwner  *types.Type
	PtrOwner    *types.Type
	PtrMutOwner *types.Type
	// FieldMembers resolves field accesses that named a member (a method
	// reference like `s.len`), as opposed to a struct field.
	FieldMembers map[*hir.FieldAccess]*Binding
	// FieldAccesses holds the checker's verdict on every field access: which
	// form `x.y` turned out to be and the field index the form needs
	// (expr.go). MIR lowering switches on it, so no stage after this one
	// looks at the subject's type to find out what `x.y` means.
	FieldAccesses map[*hir.FieldAccess]CheckedFieldAccess
	// Lets holds the binding created by each let, carrying the resolved type.
	Lets map[*hir.Let]*Binding
	// AllocatorLets holds the binding created by each `let @a = ...`.
	AllocatorLets map[*hir.AllocatorLet]*Binding
	// Builtins holds the prelude declarations whose calls MIR lowering
	// intercepts and turns into explicit nodes (the arena methods), keyed by
	// declaration identity so any way of reaching the declaration
	// intercepts. Lowering itself adds the ffi intrinsics of the module the
	// driver hands it.
	Builtins map[*hir.Fun]BuiltinKind
	// Calls holds the checker's verdict on every call: the form it takes,
	// the resolved target, and the arguments in parameter order.
	Calls map[*hir.Call]*CheckedCall
	// Constructs holds each construction's arguments in field declaration
	// order, named arguments resolved (like CheckedCall.Args).
	Constructs map[*hir.Construct]*CheckedConstruct
	// UnionAutoWraps records every union auto-wrap: the expression's value
	// (whose entry in Types stays the variant type) is wrapped into Union
	// with the variant's declaration index as the tag. MIR lowering makes
	// the wrap an explicit node.
	UnionAutoWraps map[hir.Expr]UnionAutoWrap
	// MatchArms holds the checker's verdict on each union match: the variant
	// tags every arm dispatches on and what every binding means (match.go).
	MatchArms map[*hir.Match]*CheckedMatch
	// PatternInts holds the integers each pattern of a `when` arm takes,
	// where the pattern is one the checker worked out (when.go). A pattern
	// that is no integer, or whose value is only known at run time, has no
	// entry.
	PatternInts map[*hir.ValuePattern]IntRange
	// Tries holds the checker's verdict on each try: its dispatch and its
	// failure path (try.go).
	Tries map[*hir.Try]*CheckedTry
	// EnumVariantRefs resolves every reference to an enum variant: a
	// reference through the enum's name in expression position (`Color.red`),
	// a bare name bound to a variant, and a VariantType match pattern. The
	// referenced value is a plain integer of the backing type.
	EnumVariantRefs map[hir.Node]EnumVariantRef
	// Enums lists every enum type the program declares (module-level and
	// local), in completion order. MIR lowering emits one associated-data
	// table per family from it.
	Enums []*types.Type
	// EnumAssocArgs holds, per enum type, each variant's associated-data
	// values in param order (outer index parallels EnumType.Variants).
	EnumAssocArgs map[*types.Type][][]hir.Expr
	// ConstFolds holds the value of every number expression the checker
	// evaluated at compile time (`1.5 / 240.0` in an enum's associated
	// data), so lowering emits the result instead of recomputing it.
	ConstFolds map[hir.Expr]ConstNum
	// ForIns holds the checker's verdict on each for-in: the bindings MIR
	// lowering's loop rewrite creates locals for, plus the resolved next()
	// for iterator loops.
	ForIns map[*hir.ForIn]*CheckedForIn
	// PreludeFuns marks the prelude functions with real bodies the checked
	// program reaches (through calls or the iterator protocol). Exactly
	// those bodies are checked, and MIR lowering emits them like user
	// code. A runtime-implemented prelude builtin is never in here.
	PreludeFuns map[*hir.Fun]bool
	// Closures holds the checker's verdict on each closure literal: what
	// every declared capture binds, in declaration order (closures.go).
	Closures map[*hir.Closure]*CheckedClosure
	// FunTypeParams holds the TypeParamType created for each generic
	// function's type params, in declaration order: the keys of an
	// instance's substitution map. (Generic struct/union params live in the
	// type registry, keyed by their base type.)
	FunTypeParams map[*hir.Fun][]*types.Type
	// FunValues records every reference to a generic function used as a
	// VALUE with its type arguments spelled out (`let f = id<Int>`): the
	// instance MIR lowering has to take the code pointer of. A generic call
	// records its demand in CheckedCall.Demand instead.
	FunValues map[hir.Expr]*Instantiation
	// Exports holds every `export <c_name> = <fun>` declaration of the main
	// module, in source order: the functions that also get an unmangled
	// entry point for a C or JavaScript host.
	Exports []Export
	// This set holds the struct and union types that are declared `nocopy`.
	// An instance of a generic one is found under its base type.
	Nocopy map[*types.Type]bool
	// This map holds the uses of names that a move has to answer for, for
	// every body that moves a value out of a name. The key is the body: a
	// function's or a closure's, or a statement that stands alone.
	MoveUses map[hir.Expr][]MoveUse
	// This set holds the values that an expression has read and still holds
	// while a later part of it moves a name. MIR lowering gives each one a
	// local of its own, which the MoveUse recorded for it names.
	Held map[hir.Expr]bool
}

// CheckedCall is the checker's verdict on one call: everything MIR lowering
// needs to emit it short of the per-instance facts (a shape target's
// concrete member, substituted types).
type CheckedCall struct {
	Form CallForm
	// Target is the resolved declaration, nil for CallIndirect, CallDiverges
	// and CallSubArena. For CallShape it is the shape's own fun; the concrete
	// member resolves per instance during lowering.
	Target *hir.Fun
	// Args are the arguments in parameter order: the method receiver first
	// if there is one, nil for a parameter taking its declared default.
	Args []hir.Expr
	// Eval lists the provided arguments' parameter indices in the order
	// they are written, the receiver leading. nil when reading Args in
	// parameter order already evaluates them as written; otherwise lowering
	// evaluates each into a temporary in this order first.
	Eval []int
	// Demand is the generic instantiation this call demands, nil unless
	// Form is CallGeneric or CallGenericExtern.
	Demand *Instantiation
}

// CallForm is how a call reaches its target.
type CallForm int

const (
	// CallIndirect calls a fun-typed value; there is no target declaration.
	CallIndirect CallForm = iota
	// CallDiverges is written as a call on a callee that diverges before it
	// can yield a fun, so no call happens and the arguments are never
	// reached.
	CallDiverges
	// CallDirect calls a non-generic declaration.
	CallDirect
	// CallGeneric calls a generic declaration: Demand names the instance.
	CallGeneric
	// CallGenericExtern calls a generic extern: one C symbol serves every
	// type argument, so there is no instance, only Demand's signature.
	CallGenericExtern
	// CallShape calls through a type parameter's shape constraint; the
	// concrete member is a per-instance fact.
	CallShape
	// CallSubArena is `@a.arena()`, which creates an arena inside `@a`. There
	// is no declaration behind it. The parent is the subject of the callee.
	CallSubArena
)

// CheckedConstruct is the checker's verdict on one construction: what is
// being built, the arguments in field declaration order with named ones
// resolved, and the evaluation order where it differs (like CheckedCall.Eval).
type CheckedConstruct struct {
	Form ConstructForm
	Args []hir.Expr
	Eval []int
}

// ConstructForm is what a construction builds. Substitution never changes it:
// it can only fill a kind's arguments, never turn one kind into another.
type ConstructForm int

const (
	// ConstructArena creates an arena, which takes no arguments.
	ConstructArena ConstructForm = iota
	// ConstructNumber builds a number of a named integer or float type from
	// the one argument.
	ConstructNumber
	// ConstructStruct fills every field of a struct.
	ConstructStruct
	// ConstructUnion wraps its one argument into a union.
	ConstructUnion
)

// Instantiation is one recorded generic-call demand: the callee declaration,
// the resolved type-arg tuple (which may still contain the enclosing
// function's type params when the call sits inside a generic body), and the
// signature with the type args substituted in.
type Instantiation struct {
	Fun      *hir.Fun
	TypeArgs []*types.Type
	Sig      *types.Type
}

// EnumVariantRef identifies one enum variant: the enum type declaring it (a
// subset for open-pool variants) and its index in that type's Variants.
type EnumVariantRef struct {
	Enum    *types.Type
	Variant int
}

// One number the checker folded to a compile-time constant.
//
// Int carries the value of an integer-typed expression and Float that of a
// float-typed one, so Int is nil exactly when the expression is a float.
type ConstNum struct {
	Int   *big.Int
	Float float64
}

// UnionAutoWrap is one recorded union auto-wrap: which union the value
// coerces into and which of its variants it fills.
//
// The variant by type, not by its place in the declaration: an instance can
// substitute two variants to one type and keep only the first, so where a
// variant sits is a fact about the instance, and only lowering has one.
type UnionAutoWrap struct {
	Union   *types.Type
	Variant *types.Type
}

// Binding is one named thing a scope can resolve: a local, a parameter, a
// function, a global, or a type.
type Binding struct {
	Name string
	Type *types.Type
	// Decl is the declaring node: *hir.Let, *hir.Param, *hir.Fun,
	// *hir.GlobalLet, a type declaration, or, for a match binding, the
	// *hir.Block of the arm it scopes to.
	Decl hir.Node
	Mut  bool
	// Shape is the type parameter a member named through a constraint was
	// reached on (`t.first` and `T.zero` under `T Sh`), nil everywhere else.
	// Decl is then the shape's own fun, a contract: which function that
	// stands for is settled per instance, by substituting the parameter and
	// resolving the name in the concrete type's member table.
	Shape *types.Type
	// Module names the module whose checking installed the binding, which is
	// not always the module that declared what it points at: a symbol import
	// binds the source module's declaration under the importing module. Two
	// bindings of one name in one scope collide only when this agrees, so a
	// program may declare a name the prelude also uses.
	Module string
}

type Checker struct {
	reg   *types.Registry
	info  *Info
	diags base.Diagnostics
	scope *scope

	// imports is the resolver's verdict per `use` declaration (CheckProgram).
	// moduleExports holds each checked module's top-level bindings, keyed by
	// canonical module name, which imports of that module bind from.
	imports       Imports
	moduleExports map[string]map[string]*Binding

	// symbolImports records, per canonical module name, which of the module's
	// top-level names are symbol imports and whether `pub use` re-exports
	// them. An imported symbol's binding IS the foreign declaration, so its
	// own pub does not state whether it is reachable through this module.
	// This map does (visibleExport).
	symbolImports map[string]map[string]bool

	// declModule records each module-level declaration's module name, the
	// basis for cross-module visibility checks. Prelude declarations map to
	// "" and are visible everywhere.
	declModule map[hir.Node]string

	// typeDecls maps each base type to its declaration, so a
	// resolved *types.Type leads back to its module (structModule).
	typeDecls map[*types.Type]hir.Decl

	// checkPreludeBodies is off during the M1 buildup: prelude function
	// bodies exercise language features the checker does not cover yet.
	// The declarations are always checked.
	checkPreludeBodies bool

	// fun is the function whose body is being checked (return type context).
	// Its return type is nil while a function literal infers it from the body.
	fun *types.Type
	// The declaration whose body is being checked, nil outside any.
	//
	// A function literal, and a local fun inside a generic body, do not change
	// it: either is instantiated together with the function it is written in.
	funDecl *hir.Fun

	// Where each generic function's body first copies a value of one of its
	// type params, or of an associated type reached through one.
	//
	// The body accepts such a copy because the param stands for a copyable
	// type there. Whether an instance may make it depends on what the param is
	// bound to, which genericUses records, so both are read once every body is
	// checked.
	typeParamCopies map[*hir.Fun][]TypeParamCopy
	genericUses     []GenericUse
	// Members named through a shape constraint, each one more generic that an
	// instance of the body hands its params on to.
	shapeUses []ShapeUse
	// Counts what the checker found that copies a type param's value, so the
	// copy found first stays first however late it is registered.
	copySeq int

	// The by-value uses of names that own their value, and of fields of such
	// names. Each one moves the value out of its place. Once the body around
	// it is checked, everything that may run after the move is held to it.
	moves map[hir.Expr]Move

	// module is the name of the module whose declarations are being checked,
	// the namespace open-enum-subset variant debug names are qualified with.
	module string

	// mainModule reports whether the module being checked is the program's
	// own, which is the only one that may declare exports.
	mainModule bool

	// reportedExports marks, per recorded export, whether a later duplicate
	// already blamed it, so a name spelled three times reports the first
	// spelling once.
	reportedExports map[int]bool

	// typeParams memoizes the TypeParamType values created per generic
	// declaration, so every phase (signatures, bodies, completion) binds the
	// same identities. One identity per param is what makes an instance's
	// substitution map cover the whole body.
	typeParams map[hir.Node][]*types.Type
	// Declarations whose type params have had their constraints resolved.
	// Creating a param records what the declaration writes. Resolving its
	// constraint is a separate step because a constraint is a shape.
	typeParamsResolved map[hir.Node]bool

	// genericParams holds the type params of every generic function whose
	// body is currently being checked, innermost last. A local declaration
	// that mentions one of them becomes generic over it.
	genericParams [][]*types.Type

	// genericFun is > 0 while a generic function's body is checked. Local
	// declarations inside such a body must stay concrete: declareLocals
	// reports one that declares its own type params or whose declared types
	// mention an enclosing param, because those would need per-instance
	// identities, which the check-once model avoids.
	genericFun int

	// preludeSkipped holds the prelude functions with real bodies whose body
	// check was skipped. demandPreludeBody moves an entry into
	// Info.PreludeFuns and onto demandedPrelude the first time the program
	// reaches it, and the queued bodies are checked after every module.
	preludeSkipped  map[*hir.Fun]bool
	demandedPrelude []*hir.Fun

	// enumsCompleted marks the enums completeEnum has already run for. A
	// subset pulls its root in ahead of itself, so the same enum is reached
	// from more than one place, and an enum that subsets itself is reached
	// from inside its own completion.
	enumsCompleted map[*hir.Enum]bool

	// shapeParams holds each shape declaration's type params, keyed by its
	// base type, so a constraint instance's arguments can be mapped onto
	// the params its declared fun signatures mention.
	shapeParams map[*types.Type][]*types.Type
	// Constraint checks in progress, so a shape constrained through its own
	// associated type stops instead of recursing forever.
	satisfying map[[2]*types.Type]bool

	// declaring is true from the first type of a module or a block until all
	// its types and signatures are read. A type argument written in that time
	// is collected in pendingConstraints, and checkPendingConstraints ends it.
	declaring          bool
	pendingConstraints []PendingConstraint

	// selfBinding is the owner-name binding bindOwnerTypeParams installed for
	// the method currently being declared or checked. Only through that one
	// binding does a bare generic name mean an instance: `fun Box.get(b Box)
	// T` on `struct Box<T>` reads `Box` as `Box<T>`, while a bare `Box`
	// anywhere else is still a missing type argument.
	selfBinding *Binding

	// checkedRoots holds everything the checker was handed: every module, plus
	// every free-standing statement. It is what
	// assertEveryExpressionWasChecked walks.
	checkedRoots []hir.Node
}

// CheckExpr types one free-standing statement or expression after
// CheckModules declared the surrounding program, the entry point for
// stmt-level tests and dumps.
func (c *Checker) CheckExpr(e hir.Expr) *types.Type {
	// A free-standing declaration has no block to hoist it, so it is declared
	// and checked here the way a block would do it.
	if ds, ok := e.(*hir.DeclStmt); ok {
		c.declareDecls([]hir.Decl{ds.Decl})
	}
	// Nothing consumes this type, so there is no error to hand on. The caller
	// reads the diagnostics to tell a statement in error from a checked one,
	// and the type is only what a dump prints.
	t, _ := c.check(e, nil)
	// A statement can demand prelude bodies (a for-in's Range.next) and
	// declare enums like a module can, so both are finished here and
	// downstream lowering sees a complete Info.
	c.checkDemandedPreludeBodies()
	c.settleMoves(e)
	c.completeTypeParamCopies()
	c.reportNocopyTypeArgs()
	c.updateEnumTags()
	c.checkedRoots = append(c.checkedRoots, e)
	c.assertEveryExpressionWasChecked()
	return t
}

type scope struct {
	parent   *scope
	bindings map[string]*Binding
	// funBoundary marks the scope a function body opens. Value bindings
	// (lets, params) beyond it are invisible from within: a named fun does
	// not capture enclosing locals.
	funBoundary bool
}

func (s *scope) lookup(name string) (*Binding, bool) {
	b, _, ok := s.lookupCrossing(name)
	return b, ok
}

// lookupCrossing resolves a name and reports whether the walk crossed a
// function boundary before finding it, which makes enclosing value bindings
// off limits (checkIdent reports those).
func (s *scope) lookupCrossing(name string) (b *Binding, crossedFun bool, ok bool) {
	crossed := false
	for cur := s; cur != nil; cur = cur.parent {
		if b, ok := cur.bindings[name]; ok {
			return b, crossed, true
		}
		if cur.funBoundary {
			crossed = true
		}
	}
	return nil, false, false
}

func (s *scope) bind(b *Binding) {
	s.bindings[b.Name] = b
}

func New(reg *types.Registry) *Checker { //nolint:funlen // one initializer per field
	return &Checker{
		reg: reg,
		info: &Info{
			Types:           map[hir.Expr]*types.Type{},
			Bindings:        map[*hir.Ident]*Binding{},
			Funs:            map[*hir.Fun]*types.Type{},
			Members:         map[*types.Type]map[string]*Binding{},
			SliceOwner:      nil,
			PtrOwner:        nil,
			PtrMutOwner:     nil,
			FieldMembers:    map[*hir.FieldAccess]*Binding{},
			FieldAccesses:   map[*hir.FieldAccess]CheckedFieldAccess{},
			Lets:            map[*hir.Let]*Binding{},
			AllocatorLets:   map[*hir.AllocatorLet]*Binding{},
			Builtins:        map[*hir.Fun]BuiltinKind{},
			Calls:           map[*hir.Call]*CheckedCall{},
			Constructs:      map[*hir.Construct]*CheckedConstruct{},
			UnionAutoWraps:  map[hir.Expr]UnionAutoWrap{},
			MatchArms:       map[*hir.Match]*CheckedMatch{},
			PatternInts:     map[*hir.ValuePattern]IntRange{},
			Tries:           map[*hir.Try]*CheckedTry{},
			EnumVariantRefs: map[hir.Node]EnumVariantRef{},
			Enums:           nil,
			EnumAssocArgs:   map[*types.Type][][]hir.Expr{},
			ConstFolds:      map[hir.Expr]ConstNum{},
			ForIns:          map[*hir.ForIn]*CheckedForIn{},
			PreludeFuns:     map[*hir.Fun]bool{},
			Closures:        map[*hir.Closure]*CheckedClosure{},
			FunTypeParams:   map[*hir.Fun][]*types.Type{},
			FunValues:       map[hir.Expr]*Instantiation{},
			Exports:         nil,
			Nocopy:          map[*types.Type]bool{},
			MoveUses:        map[hir.Expr][]MoveUse{},
			Held:            map[hir.Expr]bool{},
		},
		diags:              nil,
		scope:              &scope{parent: nil, bindings: map[string]*Binding{}, funBoundary: false},
		imports:            nil,
		moduleExports:      map[string]map[string]*Binding{},
		symbolImports:      map[string]map[string]bool{},
		declModule:         map[hir.Node]string{},
		typeDecls:          map[*types.Type]hir.Decl{},
		reportedExports:    map[int]bool{},
		mainModule:         false,
		checkPreludeBodies: false,
		fun:                nil,
		funDecl:            nil,
		typeParamCopies:    map[*hir.Fun][]TypeParamCopy{},
		genericUses:        nil,
		shapeUses:          nil,
		copySeq:            0,
		moves:              map[hir.Expr]Move{},
		module:             "",
		typeParams:         map[hir.Node][]*types.Type{},
		typeParamsResolved: map[hir.Node]bool{},
		genericFun:         0,
		genericParams:      nil,
		preludeSkipped:     map[*hir.Fun]bool{},
		demandedPrelude:    nil,
		enumsCompleted:     map[*hir.Enum]bool{},
		shapeParams:        map[*types.Type][]*types.Type{},
		satisfying:         map[[2]*types.Type]bool{},
		declaring:          false,
		pendingConstraints: nil,
		selfBinding:        nil,
		checkedRoots:       nil,
	}
}

func (c *Checker) Info() *Info                   { return c.info }
func (c *Checker) Diagnostics() base.Diagnostics { return c.diags }

// CheckModules runs all phases over the given modules (the prelude first,
// then the program), sharing one global scope. Struct and union completion
// runs inside a BeginTypeDecls/EndTypeDecls batch: generic instances
// mentioned by one declaration may reference a declaration that completes
// later, so instance members fill in only after the whole batch. Enums
// complete afterwards, outside the batch, because matching a variant's values
// to the enum's params needs completed instances (a `?Int` field's wrap needs
// Option<Int>'s variants). What those values ARE is settled later still, in
// checkDeclaredValues, once every name is bound.
func (c *Checker) CheckModules(mods ...*hir.Module) {
	c.checkModules(mods...)
	c.checkDemandedPreludeBodies()
	c.completeTypeParamCopies()
	c.reportNocopyTypeArgs()
	c.updateEnumTags()
	c.reportGenericOverflow()
	c.assertEveryExpressionWasChecked()
}

// Imports carries module resolution's verdict on every `use` declaration:
// the canonical name of the resolved module, plus the imported symbol for a
// symbol import (`use std.ffi.Ptr`), "" for a whole-module import, and
// whether `pub use` re-exports it. The driver builds it from the resolver's
// output. Without it (stmt-level tests) no import resolves.
type Imports map[*hir.Import]ImportRef

type ImportRef struct {
	Module string
	Symbol string
	Pub    bool
	// Macro marks an import of a macro module. Such a module is compile-time
	// code that no stage after macro expansion checks, so it exports nothing.
	Macro bool
}

// CheckProgram is the driver's entry point: the prelude in the global scope,
// then every imported module in a scope of its own (its declarations reach
// other modules only through imports), then the program, also in its own
// scope. mods is in dependency order (an importer follows its imports), so
// every module's imports bind from the exports of already-checked modules.
func (c *Checker) CheckProgram(prelude *hir.Module, mods []*hir.Module, program *hir.Module, imports Imports) {
	c.imports = imports
	c.checkModules(prelude)
	for _, m := range mods {
		c.enterScope()
		c.module = m.Name
		c.bindImports(m)
		c.checkModules(m)
		c.moduleExports[m.Name] = c.scope.bindings
		c.leaveScope()
	}
	c.enterScope()
	c.module = program.Name
	c.bindImports(program)
	c.checkModules(program)
	c.leaveScope()
	c.checkDemandedPreludeBodies()
	c.completeTypeParamCopies()
	c.reportNocopyTypeArgs()
	c.updateEnumTags()
	c.reportGenericOverflow()
	c.assertRejectionsWereReported()
	c.assertEveryExpressionWasChecked()
}

// The error type exists only where a diagnostic was emitted, so finding one
// with a clean diagnostic list means some rule returned it without reporting
// why.
// Compilation would then continue into MIR carrying a type nothing can lower,
// so this fails loudly instead.
//
// A composite keeps a part that could not be read (a struct field, an enum's
// associated data, a parameter), so an expression can be typed something that
// is unknown only in a corner of itself, and that is just as unlowerable.
func (c *Checker) assertRejectionsWereReported() {
	if len(c.diags) > 0 {
		return
	}
	for node, t := range c.info.Types {
		if holdsError(t) {
			panic(base.Errorf("%s typed %s with no diagnostic reported", node.Span(), t))
		}
	}
}

// Every expression written in the source is checked and has a type, whatever
// else the program gets wrong. A mistake in one place never makes another
// expression stop being read: an expression with no type is one some rule
// walked away from, so whatever is written inside it goes unreported and
// whoever wrote it is told half of what is wrong.
//
// Two things carry no type, and they are the only exceptions:
//
//   - the body of a builtin or an extern function. The `{}` written after such
//     a signature stands for an implementation that is not Metall, so there is
//     nothing in it to check.
//   - the body of a prelude function the program never calls. The prelude is
//     compiled with every program, and only the parts a program reaches are
//     checked and emitted.
//
// Anything else is a hole in the guarantee, so it fails loudly here.
func (c *Checker) assertEveryExpressionWasChecked() {
	unchecked := map[hir.Node]bool{}
	for fun := range c.preludeSkipped {
		unchecked[fun.Body] = true
	}
	for _, root := range c.checkedRoots {
		hir.Walk(root, func(n hir.Node) bool {
			if fun, isFun := n.(*hir.Fun); isFun && (fun.Builtin || fun.Extern) {
				unchecked[fun.Body] = true
			}
			if unchecked[n] {
				return false
			}
			e, isExpr := n.(hir.Expr)
			if !isExpr {
				return true
			}
			if _, typed := c.info.Types[e]; !typed {
				panic(base.Errorf("%s: %T was never checked", e.Span(), e))
			}
			return true
		})
	}
}

// Report the generic declaration whose instantiation ran away.
//
// The registry creates instances during substitution, far from any expression
// that could be blamed, so it only counts the nesting and names the base type.
// The declaration is what a reader has to change, and it is what gets
// underlined. Only the first runaway is reported: every later one is a type
// the first one dragged along, down to the prelude's own generics.
func (c *Checker) reportGenericOverflow() {
	for _, baseType := range c.reg.Overflowed() {
		decl, declared := c.typeDecls[baseType]
		if !declared {
			continue
		}
		c.errorf(decl, "generic type %s nests deeper than %d levels; likely unbounded recursion",
			c.qualify(baseType), types.GenericDepthLimit)
		return
	}
}

func (c *Checker) checkModules(mods ...*hir.Module) {
	for _, m := range mods {
		c.checkedRoots = append(c.checkedRoots, m)
		for _, d := range m.Decls {
			c.declModule[d] = m.Name
		}
	}
	declared := make([][]TypeDecl, len(mods))
	for i, m := range mods {
		c.module = m.Name
		declared[i] = c.declareTypes(m.Decls)
	}
	c.declaring = true
	c.reg.BeginTypeDecls()
	for i, m := range mods {
		c.module = m.Name
		c.completeTypes(declared[i])
	}
	for i, m := range mods {
		c.module = m.Name
		c.checkFiniteSizes(declared[i])
	}
	c.reg.EndTypeDecls()
	for i, m := range mods {
		c.module = m.Name
		c.completeEnums(declared[i])
	}
	for _, m := range mods {
		c.module = m.Name
		c.mainModule = m.Main
		c.declareSignatures(m.Decls)
	}
	for i, m := range mods {
		c.module = m.Name
		c.declareEnumEq(declared[i])
	}
	c.checkPendingConstraints(slices.Concat(declared...))
	for _, m := range mods {
		c.module = m.Name
		c.declareValues(m.Decls)
	}
	for i, m := range mods {
		c.module = m.Name
		c.checkDeclaredValues(declared[i])
	}
	for _, m := range mods {
		c.module = m.Name
		c.mainModule = m.Main
		c.checkBodies(m)
	}
}

// checkDeclaredValues reads the values a type declaration is written with: an
// enum's associated-data field defaults, its variants' tags and their
// associated values, and a shape fun's parameter default.
//
// Every type completes before any signature is declared, so a value read where
// its declaration completes would report an unknown identifier for a function
// that exists. They are read here, once every name is bound. The associated
// values go through checkEnumAssocValues, which holds each to the param
// completion matched it to. A value some rule already held to a type is left
// alone: it is read once. What makes that test reliable is that check records
// info.Types for every expression on every path out of it, so one it already
// read always says so.
//
// A shape fun's body is the one value slot left out. The parser refuses a body
// on a shape fun, so the field is always nil. Were that to change, the
// expression census fails loudly instead of a value quietly going unread.
func (c *Checker) checkDeclaredValues(declared []TypeDecl) {
	read := func(e hir.Expr) {
		if e == nil {
			return
		}
		if _, checked := c.info.Types[e]; checked {
			return
		}
		_, _ = c.check(e, nil)
	}
	for _, td := range declared {
		switch d := td.Decl.(type) {
		case *hir.Enum:
			c.checkEnumAssocValues(td.BaseType)
			for _, p := range d.Params {
				read(p.Default)
			}
			for _, v := range d.Variants {
				read(v.Tag)
				for _, a := range v.Args {
					read(a.Value)
				}
			}
		case *hir.Shape:
			for _, f := range d.Funs {
				for _, p := range f.Params {
					read(p.Default)
				}
			}
		}
	}
}

func (c *Checker) errorf(at hir.Node, msg string, args ...any) {
	c.errorAt(at.Span(), msg, args...)
}

// errorAt reports a diagnostic under a span the caller picked, for the
// diagnostics that underline a part of a node (a member name inside a field
// access) instead of the whole node.
func (c *Checker) errorAt(span base.Span, msg string, args ...any) {
	c.diags = append(c.diags, *base.NewDiagnostic(span, msg, args...))
}

// reportTypeMismatch reports a diagnostic that contrasts an expected type with the
// type actually found, prefixed by what kind of mismatch it is ("type
// mismatch", "match arm type mismatch", ...).
func (c *Checker) reportTypeMismatch(at hir.Node, what string, want *types.Type, got *types.Type) {
	wantText, gotText := c.contrast(want, got)
	c.errorf(at, "%s: expected %s, got %s", what, wantText, gotText)
}

// contrast renders two types for a diagnostic that puts them side by side,
// so the reader can always tell them apart.
//
// A program that declares its own `Ordering` next to the prelude's would
// otherwise produce "expected Ordering, got Ordering". Distinct types
// sharing a name get their declaring module ("expected Ordering, got
// test.Ordering"), and two declarations of one name in one module get their
// source locations.
func (c *Checker) contrast(want *types.Type, got *types.Type) (wantText, gotText string) {
	wantText, gotText = types.Display(want), types.Display(got)
	if want == got || wantText != gotText {
		return wantText, gotText
	}
	wantText, gotText = c.qualify(want), c.qualify(got)
	if wantText != gotText {
		return wantText, gotText
	}
	return wantText + " (" + want.Origin.Span.String() + ")", gotText + " (" + got.Origin.Span.String() + ")"
}

// unsupported reports a construct the checker does not cover yet. It is a
// diagnostic, not a panic, so md suites fail visibly on unsupported cases
// during the buildup.
func (c *Checker) unsupported(at hir.Node, what string) (*types.Type, bool) {
	c.errorf(at, "metallc checker does not support %s yet", what)
	return c.reg.Error, false
}

// bind installs a binding in the current scope, reporting a name that shadows
// a declaration of the minimal prelude.
//
// The built-in declarations are reached by name from constructs that never
// spell them: a range literal builds `Range`, an f-string builds a
// `StrWriter`, a fallible call builds `Result`. A program that redeclared
// one would silently change what those constructs mean, so the name is
// reserved in every scope. The stdlib prelude carries no such rule: a
// program may declare its own `Ordering`, and both types keep their own
// members.
func (c *Checker) bind(at hir.Node, b *Binding) {
	c.bindAt(findDeclNameSpan(at), b)
}

// bindAt installs a binding, reporting a name the enclosing scope already
// carries under the span the caller picked.
//
// Shadowing stays legal: only the innermost scope is consulted, so an inner
// block, a function body, or a match arm may reuse an outer name. Two
// bindings collide only when the same module installed both, which keeps a
// program free to declare a name the prelude also declares.
func (c *Checker) bindAt(span base.Span, b *Binding) {
	b.Module = c.module
	if existing, found := c.scope.lookup(b.Name); found && isReservedName(existing) && !isInMinPrelude(b.Decl) {
		c.errorAt(span, "reserved symbol: %s (defined in prelude)", b.Name)
		return
	}
	if existing, found := c.scope.bindings[b.Name]; found && existing.Module == b.Module && b.Name != "_" {
		c.errorAt(span, "symbol already defined: %s", b.Name)
		return
	}
	c.scope.bind(b)
}

// findDeclNameSpan picks the span a diagnostic about a declared name underlines:
// the name itself where the node records it, the whole node otherwise.
func findDeclNameSpan(n hir.Node) base.Span {
	switch n := n.(type) {
	case *hir.Let:
		return n.Name.Span
	case *hir.Fun:
		// A method's written name is owner and member together.
		if n.Owner.Name != "" {
			return n.Owner.Span.Combine(n.Name.Span)
		}
		return n.Name.Span
	case *hir.Struct:
		return n.Name.Span
	case *hir.Union:
		return n.Name.Span
	case *hir.Enum:
		return n.Name.Span
	case *hir.Shape:
		return n.Name.Span
	case *hir.GlobalLet:
		if n.Owner.Name != "" {
			return n.Owner.Span.Combine(n.Name.Span)
		}
		return n.Name.Span
	case *hir.TypeParam:
		return n.Name.Span
	case *hir.Param:
		return n.Name.Span
	default:
		return n.Span()
	}
}

// isReservedName reports whether a binding is a minimal-prelude declaration
// whose name no program may reuse.
func isReservedName(b *Binding) bool {
	switch b.Decl.(type) {
	case *hir.Struct, *hir.Union, *hir.Enum, *hir.Shape, *hir.Fun:
		return isInMinPrelude(b.Decl)
	default:
		return false
	}
}

// isInMinPrelude reports whether a node came from prelude_min.met, the source
// of the built-in declarations.
func isInMinPrelude(n hir.Node) bool {
	if n == nil {
		return false
	}
	src := n.Span().Source
	return src != nil && src.Prelude == base.MinPrelude
}

func (c *Checker) enterScope() {
	c.scope = &scope{parent: c.scope, bindings: map[string]*Binding{}, funBoundary: false}
}

func (c *Checker) leaveScope() {
	c.scope = c.scope.parent
}

// --- Phase 1: declare types ---

// TypeDecl is one type declaration together with the base type phase 1 bound
// to its name, which is the type phase 2 fills. Not every one starts out
// empty: a builtin like `pub struct I8 {}` binds a type the registry already
// had. The type a declaration got is not always the one its name binds: a
// name binds one declaration, and a second declaration of that name still
// writes out fields, variants and signatures that are read like anyone else's.
type TypeDecl struct {
	Decl     hir.Decl
	BaseType *types.Type
}

// declareTypes runs over the declarations of a module or, via declareLocals,
// of a block. Bindings land in the current scope, and the types come back for
// phase 2 to complete.
func (c *Checker) declareTypes(decls []hir.Decl) []TypeDecl {
	declared := make([]TypeDecl, 0, len(decls))
	for _, d := range decls {
		var baseType *types.Type
		switch d := d.(type) {
		case *hir.Struct:
			baseType = c.declareStruct(d)
			if d.Nocopy {
				c.info.Nocopy[baseType] = true
			}
		case *hir.Union:
			c.checkSyncUnsafe(d, d.Sync, d.Unsafe, "union")
			baseType = c.reg.New(d.Origin(), types.UnionType{Name: d.Name.Name, Variants: nil, TypeArgs: nil})
			c.bindType(d.Name.Name, baseType, d)
			if d.Nocopy {
				c.info.Nocopy[baseType] = true
			}
		case *hir.Enum:
			baseType = c.reg.New(d.Origin(), types.EnumType{
				Name: d.Name.Name, Module: c.module, Backing: nil, Params: nil,
				Variants: nil, Root: nil, IsOpen: d.Open, Assoc: nil,
			})
			c.bindType(d.Name.Name, baseType, d)
		case *hir.Shape:
			baseType = c.reg.New(d.Origin(),
				types.ShapeType{Name: d.Name.Name, DeclName: d.Name.Name, Funs: nil, TypeArgs: nil})
			c.bindType(d.Name.Name, baseType, d)
		default:
			continue
		}
		declared = append(declared, TypeDecl{Decl: d, BaseType: baseType})
	}
	return declared
}

// declareStruct binds a struct declaration. A prelude placeholder (Builtin)
// binds the built-in type it stands for: `pub struct I8 {}` binds "I8" to the
// IntType, so every later mention of I8 means the built-in.
func (c *Checker) declareStruct(d *hir.Struct) *types.Type {
	if d.Builtin {
		if t, ok := c.reg.Builtin(d.Name.Name); ok {
			return c.bindType(d.Name.Name, t, d)
		}
		switch d.Name.Name {
		case "void":
			return c.bindType(d.Name.Name, c.reg.Void, d)
		case "never":
			return c.bindType(d.Name.Name, c.reg.Never, d)
		case "Arena":
			return c.bindType(d.Name.Name, c.reg.New(d.Origin(), types.AllocatorType{}), d)
		case "Ptr":
			// The raw-pointer placeholders (std.ffi, flagged builtin at module
			// load) bind elem-less PtrType placeholders, and resolveType turns
			// Ptr<T> into the structural raw-pointer type, like refs and
			// slices.
			c.info.PtrOwner = c.reg.New(d.Origin(), types.PtrType{Elem: nil, Mut: false})
			return c.bindType(d.Name.Name, c.info.PtrOwner, d)
		case "PtrMut":
			c.info.PtrMutOwner = c.reg.New(d.Origin(), types.PtrType{Elem: nil, Mut: true})
			return c.bindType(d.Name.Name, c.info.PtrMutOwner, d)
		}
		// The remaining placeholders (Str, DebugIntern, Option, Slice, ...)
		// are declared as ordinary nominal types whose layout codegen owns.
	}
	c.checkSyncUnsafe(d, d.Sync, d.Unsafe, "struct")
	baseType := c.reg.New(d.Origin(), types.StructType{Name: d.Name.Name, Fields: nil, TypeArgs: nil})
	if d.Builtin && d.Name.Name == "Slice" {
		// The `Slice` placeholder owns every slice type's members.
		c.info.SliceOwner = baseType
	}
	return c.bindType(d.Name.Name, baseType, d)
}

// checkSyncUnsafe holds `sync` and `unsafe` on a type declaration to each
// other: the two only appear as the pair `unsafe sync`.
//
// Everything else about sync is inferred from what a type can reach. Writing
// `sync` overrides that inference, a soundness claim only the author can make
// and only in writing. And the claim is the only thing `unsafe` means on a
// type, so `unsafe` without `sync` claims nothing.
func (c *Checker) checkSyncUnsafe(d hir.Decl, sync hir.SyncMode, unsafe bool, what string) {
	if isInPrelude(d) {
		return
	}
	if sync == hir.SyncSync && !unsafe {
		c.errorf(d, "a sync %s must be declared `unsafe sync %s`: "+
			"asserting it is safe to share across threads is a soundness claim", what, what)
	}
	if unsafe && sync != hir.SyncSync {
		c.errorf(d, "`unsafe` on a %s only accompanies `sync`: write `unsafe sync %s`", what, what)
	}
}

// bindType binds a type declaration's name and hands the type back, so a
// caller that has one type per branch binds and returns in one step.
func (c *Checker) bindType(name string, t *types.Type, decl hir.Decl) *types.Type {
	c.typeDecls[t] = decl
	c.bind(decl, &Binding{Name: name, Type: t, Decl: decl, Mut: false, Module: c.module, Shape: nil})
	return t
}

// --- Phase 2: complete type declarations ---

// completeTypes fills struct and union declarations. A generic declaration
// completes ONCE, generically: its type params bind as TypeParamType and its
// members reference them, and the base type registers as generic so
// instances (interned in the registry) substitute the members per type-arg
// tuple.
func (c *Checker) completeTypes(declared []TypeDecl) { //nolint:funlen // four phases whose order is the point
	// Register every generic before resolving anything, so a declaration may
	// name one written further down (`next &Bar<T>` above `struct Bar<T>`).
	// Creating a param needs nothing, which is what makes this possible.
	for _, td := range declared {
		tps, isGeneric := buildGenericDecl(td.Decl)
		if !isGeneric {
			continue
		}
		c.reg.DeclareGeneric(td.BaseType, c.registerTypeParams(td.Decl, tps))
	}
	// Shapes complete next: they may name a generic (`?T` is `Option<T>`),
	// which the pass above registered, and every constraint below is one.
	for _, td := range declared {
		if d, isShape := td.Decl.(*hir.Shape); isShape {
			c.completeShape(d, td.BaseType)
		}
	}
	// Now the constraints resolve, and only then can fields, which may
	// mention a constrained instance.
	for _, td := range declared {
		tps, isGeneric := buildGenericDecl(td.Decl)
		if !isGeneric {
			continue
		}
		c.enterScope()
		c.bindTypeParams(td.Decl, tps)
		c.leaveScope()
	}
	for _, td := range declared {
		baseType := td.BaseType
		switch d := td.Decl.(type) {
		case *hir.Struct:
			st, isStruct := baseType.Kind.(types.StructType)
			if !isStruct {
				continue // a builtin placeholder (I8, Arena, ...) has no fields to fill
			}
			c.enterScope()
			if params := c.bindTypeParams(d, d.TypeParams); len(params) > 0 {
				c.reg.DeclareGeneric(baseType, params)
			}
			seen := map[string]bool{}
			for _, f := range d.Fields {
				// A field whose type is unknown is kept, so the struct still
				// takes the arguments it was written with. Every read of the
				// field hands the error type on. A second field of a name
				// already taken names a type too, and that type is read the
				// same way: only the struct's layout keeps the first field.
				fieldType, ok := c.resolveType(f.Type)
				if ok {
					c.checkAllocatorNaming(f, f.Name.Name, f.Name.At, fieldType)
				}
				if seen[f.Name.Name] {
					c.errorf(f, "duplicate field: %s", f.Name)
					continue
				}
				seen[f.Name.Name] = true
				// A field holding the struct by value has no finite size. It
				// keeps its slot with the error type, so no later walk over the
				// fields can follow the cycle forever.
				if c.isValueContaining(fieldType, baseType, map[*types.Type]bool{}) {
					c.errorf(f,
						"recursive type %s has infinite size; break the cycle with a reference (`&` or `?&`)",
						d.Name)
					fieldType = c.reg.Error
				}
				st.Fields = append(st.Fields, types.StructField{
					Name: f.Name.Name, Type: fieldType, Pub: f.Pub,
				})
			}
			c.leaveScope()
			baseType.Kind = st
		case *hir.Union:
			ut := base.Cast[types.UnionType](baseType.Kind)
			c.enterScope()
			if params := c.bindTypeParams(d, d.TypeParams); len(params) > 0 {
				c.reg.DeclareGeneric(baseType, params)
			}
			seen := map[*types.Type]bool{}
			for _, v := range d.Variants {
				// A variant keeps what could be read of it, the same way a
				// struct keeps a field: `&Nope` is still a reference, so a
				// value that is not one does not auto-wrap into the union, and
				// `&Other` is a different variant because the two carry the
				// names they were written with. A bare `Nope` has nothing left
				// to keep and stands for whatever was meant, so every value is
				// one.
				variant, _ := c.resolveType(v)
				// Whether the author listed the same variant twice is a
				// question about what they wrote, and a type that could not be
				// read stands for the form it was written as, so identity
				// answers it: `Int<Int>` and `Str<Str>` are two mistakes, the
				// `Nope<Int>` beside a `Nope` is not that `Nope` again, and
				// `&Nope` listed twice is one variant listed twice.
				if seen[variant] {
					c.errorf(v, "duplicate union variant: %s", variant)
					continue
				}
				// A variant holding the union by value has no finite size. It
				// keeps its slot with the error type, the way a struct field
				// does, so no later walk over the variants can follow the cycle
				// forever.
				if c.isValueContaining(variant, baseType, map[*types.Type]bool{}) {
					c.errorf(v,
						"recursive type %s has infinite size; break the cycle with a reference (`&` or `?&`)",
						d.Name)
					variant = c.reg.Error
				}
				seen[variant] = true
				ut.Variants = append(ut.Variants, variant)
				c.checkVariantVisibility(d, v, variant)
			}
			c.leaveScope()
			baseType.Kind = ut
		default:
		}
	}
}

// Report a struct or union that stores itself by value, and cut the cycle.
//
// A value field's storage is part of the struct's own storage, so a field
// that reaches the struct again without a reference in between demands a
// struct whose size is its own size plus something. A reference, a slice or a
// pointer is one word wide whatever it points at, which is what breaks the
// cycle.
//
// completeTypes cuts a cycle as soon as the declaration that closes it
// completes. The ones left run through a generic declaration that completes
// later, `struct A { w W<A> }` above `struct W<T> { t T }`, and they are cut
// here the same way: the field or variant keeps its slot with the error type.
// This runs before the declaration batch closes, so every instance of a
// generic declaration completes from the members that are left.
func (c *Checker) checkFiniteSizes(declared []TypeDecl) {
	for _, td := range declared {
		switch d := td.Decl.(type) {
		case *hir.Struct:
			st, isStructType := td.BaseType.Kind.(types.StructType)
			if !isStructType {
				continue
			}
			for i, f := range st.Fields {
				if !c.isValueContaining(f.Type, td.BaseType, map[*types.Type]bool{}) {
					continue
				}
				// A duplicate field is dropped from the resolved list, so the
				// written field is found by name, not by index.
				at := hir.Node(d)
				if j := slices.IndexFunc(d.Fields, func(g *hir.Field) bool { return g.Name.Name == f.Name }); j >= 0 {
					at = d.Fields[j]
				}
				c.errorf(at,
					"recursive type %s has infinite size; break the cycle with a reference (`&` or `?&`)",
					d.Name)
				st.Fields[i].Type = c.reg.Error
			}
		case *hir.Union:
			ut, isUnionType := td.BaseType.Kind.(types.UnionType)
			if !isUnionType {
				continue
			}
			cut := false
			for i, v := range ut.Variants {
				if c.isValueContaining(v, td.BaseType, map[*types.Type]bool{}) {
					ut.Variants[i] = c.reg.Error
					cut = true
				}
			}
			if cut {
				c.errorf(d,
					"recursive type %s has infinite size; break the cycle with a reference (`&` or `?&`)",
					d.Name)
			}
		}
	}
}

// isValueContaining reports whether target's storage is part of t's storage.
//
// An instance mentioned while a batch of declarations completes has no members
// until the batch closes, so an instance's members are read off its
// declaration. Any other type is read as it is: a struct declared in a generic
// function's body names the function's type params but is generic only once
// its batch closes, and substituting into it before then fails.
func (c *Checker) isValueContaining(t *types.Type, target *types.Type, seen map[*types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	baseType := c.resolveBaseType(t)
	if baseType == target {
		return true
	}
	m := map[*types.Type]*types.Type{}
	_, args, isInstance := c.reg.InstanceArgs(t)
	if isInstance {
		params, _ := c.reg.GenericParams(baseType)
		for i, p := range params {
			m[p] = args[i]
		}
	}
	switch k := baseType.Kind.(type) {
	case types.StructType:
		for _, f := range k.Fields {
			member := f.Type
			if isInstance {
				member = c.reg.Substitute(member, m)
			}
			if c.isValueContaining(member, target, seen) {
				return true
			}
		}
	case types.UnionType:
		for _, v := range k.Variants {
			if isInstance {
				v = c.reg.Substitute(v, m)
			}
			if c.isValueContaining(v, target, seen) {
				return true
			}
		}
	case types.ArrayType:
		return c.isValueContaining(k.Elem, target, seen)
	}
	return false
}

// Report a public union that names a variant type the outside cannot see.
//
// Every user of the union has to be able to spell every variant to match on
// it, so a public union whose variant is private is a type nobody outside the
// declaring module can take apart.
func (c *Checker) checkVariantVisibility(d *hir.Union, at hir.TypeExpr, variant *types.Type) {
	if !d.Pub {
		return
	}
	decl, declared := c.typeDecls[c.resolveBaseType(variant)]
	if !declared || isDeclPub(decl) {
		return
	}
	c.errorf(at, "public union %s contains non-public variant type %s", d.Name, c.qualify(variant))
}

// completeShape fills a shape's declared fun signatures. The shape's own type
// params bind for the resolution, and the shape's name resolves to the base
// type itself, the self type its receivers are spelled with (`fun
// Iter.next(it &mut Iter) ?T`). The params are kept per base type so a
// constraint instance's arguments can substitute into these signatures.
func (c *Checker) completeShape(d *hir.Shape, baseType *types.Type) {
	st := base.Cast[types.ShapeType](baseType.Kind)
	c.enterScope()
	params := c.bindTypeParams(d, d.TypeParams)
	c.shapeParams[baseType] = params
	for _, f := range d.Funs {
		if len(f.TypeParams) > 0 {
			span := f.TypeParams[0].Span().Combine(f.TypeParams[len(f.TypeParams)-1].Span())
			c.errorAt(span, "a shape's fun cannot declare type parameters")
		}
		params := make([]*types.Type, 0, len(f.Params))
		noescape := make([]bool, 0, len(f.Params))
		nostore := make([]bool, 0, len(f.Params))
		for _, p := range f.Params {
			paramType, _ := c.resolveType(p.Type)
			params = append(params, paramType)
			noescape = append(noescape, p.Noescape)
			nostore = append(nostore, p.Nostore)
			if p.Default != nil {
				c.unsupported(p, "shape fun parameter defaults")
			}
		}
		ret, _ := c.resolveType(f.Return)
		if f.NostoreReturn && !f.NoescapeReturn {
			c.errorf(f.Return, "a result cannot be nostore without noescape")
		}
		// A parameter or return type that could not be read is kept, exactly
		// as a declared function's is, so the rest of the contract stays
		// readable: how many parameters the method takes, and that it returns
		// something. That one type is the only thing missing, and the rules
		// that would have to read it (satisfaction, coverage) stand down for
		// it alone.
		//
		// Which types a second fun of a name already taken was written with is
		// read the same way, and only the shape's contract keeps the first.
		if slices.ContainsFunc(st.Funs, func(g types.StructField) bool { return g.Name == f.Name.Name }) {
			c.errorAt(findDeclNameSpan(f), "symbol already defined: %s.%s", d.Name, f.Name)
			continue
		}
		sig := c.reg.Fun(types.FunType{
			Params: params, Return: ret,
			Sync: f.Sync == hir.SyncSync, Unsafe: f.Unsafe,
			NoescapeParams: noescape, NostoreParams: nostore, NoescapeReturn: f.NoescapeReturn,
			NostoreReturn: f.NostoreReturn,
		}, f.Origin())
		st.Funs = append(st.Funs, types.StructField{Name: f.Name.Name, Type: sig, Pub: f.Pub})
	}
	c.leaveScope()
	baseType.Kind = st
	c.checkAssociatedTypes(d, baseType)
}

// Report an associated type the contract never mentions.
//
// An associated type is what a satisfying type fills in, and only a signature
// in the contract can require a filling. One no signature names is
// unfillable: nothing at a use site could ever determine it. The built-in
// `Enum` constraint is the exception: its associated type is bound to the
// enum's backing type, so no contract has to name it.
func (c *Checker) checkAssociatedTypes(d *hir.Shape, baseType *types.Type) {
	if c.isEnumShape(baseType) {
		return
	}
	if hasRejectedFun(baseType) {
		// A signature that could not be read might have been the one naming
		// the param, and nothing is left of it to tell.
		return
	}
	st := base.Cast[types.ShapeType](baseType.Kind)
	for i, param := range c.shapeParams[baseType] {
		used := slices.ContainsFunc(st.Funs, func(f types.StructField) bool {
			return c.reg.MentionsTypeParam(f.Type, param)
		})
		if !used {
			c.errorAt(d.TypeParams[i].Name.Span,
				"unused associated type: %s is not used by the shape contract", d.TypeParams[i].Name)
		}
	}
}

// resolveShapeFun resolves a declared fun of a shape constraint: the signature with
// the shape's type params replaced by the constraint's arguments and every
// self-mention of the shape replaced by self (the constrained type param, so
// `fun HasZero.zero() HasZero` reads as `fun() T` under `T HasZero`). A bare
// generic shape used as a constraint leaves its params open, so they show up
// unbound in the result. A nil self keeps the shape's self type, the form
// satisfaction messages display.
func (c *Checker) resolveShapeFun(shape *types.Type, self *types.Type, name string) (*types.Type, bool) {
	baseType, args, isInstance := c.reg.InstanceArgs(shape)
	if !isInstance {
		baseType, args = shape, nil
	}
	st, isShape := baseType.Kind.(types.ShapeType)
	if !isShape {
		return nil, false
	}
	for _, f := range st.Funs {
		if f.Name != name {
			continue
		}
		return c.reg.Substitute(f.Type, c.buildShapeSubst(baseType, args, self)), true
	}
	return nil, false
}

// buildShapeSubst builds the substitution map a shape constraint applies to
// the declared fun signatures: the shape's params onto the constraint's
// arguments (none for a bare generic shape, whose params stay open) and the
// base type itself onto self (unless self is nil).
func (c *Checker) buildShapeSubst(
	baseType *types.Type, args []*types.Type, self *types.Type,
) map[*types.Type]*types.Type {
	params := c.shapeParams[baseType]
	m := make(map[*types.Type]*types.Type, len(params)+1)
	switch {
	case len(params) == len(args):
		for i, p := range params {
			m[p] = args[i]
		}
	case self != nil && isOpenType(self):
		// A constraint written without its arguments still names them: `S
		// Source` means `S Source<S.Item>`. Without this the shape's own
		// param would reach the body as itself, and a diagnostic about the
		// user's code would print the shape's private name.
		for _, p := range params {
			m[p] = c.reg.Assoc(self, p, self.Origin)
		}
	}
	if self != nil {
		m[baseType] = self
	}
	return m
}

// isOpenType reports whether a type is not concrete yet: a type param, or an
// associated type no concrete type has fixed. Both stand for "whatever this
// turns out to be", which is what a bare constraint projects through.
func isOpenType(t *types.Type) bool {
	switch t.Kind.(type) {
	case types.TypeParamType, types.AssocType:
		return true
	}
	return false
}

// completeEnums fills enum declarations, after completeTypes' batch so the
// associated-data params name completed types. A subset reads its root's
// backing and params, and completeEnum brings the root in ahead of itself, so
// source order does not change what a subset finds.
func (c *Checker) completeEnums(declared []TypeDecl) {
	for _, td := range declared {
		if d, isEnum := td.Decl.(*hir.Enum); isEnum {
			c.completeEnum(d, td.BaseType)
		}
	}
}

// enumDeclRoot returns the enum an enum's backing names, with the type bound
// for it, before completion resolves it. A backing that names an integer type,
// or a name that is not declared, has no root.
func (c *Checker) enumDeclRoot(d *hir.Enum) (*hir.Enum, *types.Type) {
	named, isNamed := d.Backing.(*hir.NamedType)
	if !isNamed {
		return nil, nil
	}
	b, ok := c.scope.lookup(named.Name)
	if !ok {
		return nil, nil
	}
	root, isEnum := b.Decl.(*hir.Enum)
	if !isEnum {
		return nil, nil
	}
	return root, b.Type
}

// --- Phase 3: signatures ---

func (c *Checker) declareSignatures(decls []hir.Decl) {
	for _, d := range decls {
		if fun, isFun := d.(*hir.Fun); isFun {
			c.declareFun(fun)
		}
	}
}

// declareEnumEq makes the prelude's `Enum.eq` a member of every enum.
//
// An enum cannot declare its own, because `a.eq(b)` and `a == b` could then
// give different answers.
func (c *Checker) declareEnumEq(declared []TypeDecl) {
	enum, ok := c.scope.lookup("Enum")
	if !ok {
		panic(base.Errorf("prelude shape Enum is not declared"))
	}
	eq := c.info.Members[enum.Type]["eq"]
	for _, td := range declared {
		d, isEnum := td.Decl.(*hir.Enum)
		if !isEnum {
			continue
		}
		if own, exists := c.info.Members[td.BaseType]["eq"]; exists {
			c.errorAt(findDeclNameSpan(own.Decl),
				"cannot declare `eq` on `%s`: every enum has an `eq`, and it is the same as `==`", d.Name)
		}
		if c.info.Members[td.BaseType] == nil {
			c.info.Members[td.BaseType] = map[string]*Binding{}
		}
		c.info.Members[td.BaseType]["eq"] = eq
	}
}

// declareValues reads the values that stand beside the signatures: the
// constants, and the defaults of function parameters. A value is an ordinary
// expression, so every type it uses has to be checked by now.
func (c *Checker) declareValues(decls []hir.Decl) {
	for _, d := range decls {
		switch d := d.(type) {
		case *hir.Fun:
			c.checkParamDefaults(d)
		case *hir.GlobalLet:
			c.declareGlobalLet(d)
		default:
		}
	}
}

// declareFun builds one function's signature and binds its name.
//
// A parameter or return type that could not be read is kept, exactly as a
// struct field is, so the rest of the signature stays readable: how many
// parameters there are, what they are called, which have defaults, whether the
// function is unsafe, and what it returns. A call site reads all of that and
// still reports on it. That one type is the only thing missing, and
// isAssignable takes anything for it, so an argument measured against it is
// not reported.
//
// The body is checked in the same signature, so a parameter's name is bound
// however its type turned out.
func (c *Checker) declareFun(d *hir.Fun) { //nolint:funlen,gocognit // one linear pass over the signature
	c.enterScope()
	prevSelf := c.selfBinding
	defer func() { c.selfBinding = prevSelf }()
	ownerParams := c.bindOwnerTypeParams(d)
	ownParams := c.bindTypeParams(d, d.TypeParams)
	params := make([]*types.Type, 0, len(d.Params))
	noescape := make([]bool, 0, len(d.Params))
	anyNoescape := false
	nostore := make([]bool, 0, len(d.Params))
	anyNostore := false
	for i, p := range d.Params {
		paramType, ok := c.resolveType(p.Type)
		// A parameter whose type could not be read is kept, so the body still
		// binds every name it was written with. The rest resolve too: each
		// names a type of its own, so one being unknown has nothing to do
		// with the others.
		params = append(params, paramType)
		noescape = append(noescape, p.Noescape)
		anyNoescape = anyNoescape || p.Noescape
		nostore = append(nostore, p.Nostore)
		anyNostore = anyNostore || p.Nostore
		if ok {
			c.checkAllocatorNaming(p, p.Name.Name, p.Name.At, paramType)
		}
		if d.Extern {
			c.checkExternCABI(p.Name.Span, paramType, "parameter type")
		}
		if !ok {
			continue
		}
		if d.Variadic != nil && i >= *d.Variadic {
			// C widens a smaller integer to int and a float to double before
			// it passes either in `...`, and the callee reads the widened
			// value. So the parameter is declared at the widened type.
			//
			//	extern fun fcntl(fd I32, cmd I32, ... flags I32) I32   -- read as the int it is
			//	extern fun printf(format ffi.Ptr<U8>, ... c U8) I32    -- refused: declare it as U32
			const msg = "a parameter after `...` cannot be %s: C passes it widened, declare it as %s"
			kind := paramType.Kind
			if e, isEnum := kind.(types.EnumType); isEnum {
				// An enum value passes as its backing integer.
				kind = e.Backing.Kind
			}
			switch k := kind.(type) {
			case types.IntType:
				if k.Bits < 32 && k.Signed {
					c.errorf(p.Type, msg, c.qualify(paramType), "I32")
				}
				if k.Bits < 32 && !k.Signed {
					c.errorf(p.Type, msg, c.qualify(paramType), "U32")
				}
			case types.BoolType:
				c.errorf(p.Type, msg, c.qualify(paramType), "I32")
			case types.FloatType:
				if k.Bits < 64 {
					c.errorf(p.Type, msg, c.qualify(paramType), "Float")
				}
			default:
			}
		}
		if p.Noescape && carriesNoReference(c.reg, paramType) {
			c.errorf(p, "noescape is meaningless on a parameter that cannot carry a reference")
		}
		if p.Nostore && carriesNoReference(c.reg, paramType) {
			c.errorf(p, "nostore is meaningless on a parameter that cannot carry a reference")
		}
	}
	if !anyNoescape {
		noescape = nil
	}
	if !anyNostore {
		nostore = nil
	}
	// A return type that could not be read is kept exactly as a parameter is,
	// so a call still reads that the function returns something. An allocator
	// is the one return type that resolves and is still unusable, and there is
	// nothing of it worth keeping.
	ret, retOK := c.resolveType(d.Return)
	if retOK && holdsAllocator(ret) {
		c.errorf(d.Return, "cannot return an allocator from a function")
		ret, retOK = c.reg.Error, false
	}
	if retOK && d.NoescapeReturn && d.Return != nil && carriesNoReference(c.reg, ret) {
		c.errorf(d.Return, "noescape is meaningless on a return type that cannot carry a reference")
	}
	if d.NostoreReturn && !d.NoescapeReturn {
		c.errorf(d.Return, "a result cannot be nostore without noescape")
	}
	if d.Extern && d.Return != nil {
		c.checkExternCABI(d.Return.Span(), ret, "return type")
	}
	if c.mainModule && d.Owner.Name == "" && d.Name.Name == "main" {
		c.checkMainSignature(d, ret)
	}
	c.leaveScope()

	header := c.reg.Fun(types.FunType{
		Params: params, Return: ret,
		Sync: c.isFunSync(d.Sync, nil), Unsafe: d.Unsafe,
		NoescapeParams: noescape, NostoreParams: nostore, NoescapeReturn: d.NoescapeReturn,
		NostoreReturn: d.NostoreReturn,
	}, d.Origin())
	// One extern declaration is one C symbol, emitted once however many type
	// arguments call sites supply, so nothing in its signature may change with
	// T. A pointer is one machine word for every T, so `ffi.PtrMut<T>` is the
	// typed Metall face of a C function taking void*. Anywhere else T decides a
	// layout this declaration never gets.
	if d.Extern {
		// A method writes no list of its own and takes its owner's, so those
		// decide a layout here exactly as its own would.
		for _, p := range slices.Concat(ownerParams, ownParams) {
			if !c.reg.MentionsTypeParamOutsidePtr(header, p) {
				continue
			}
			span := findDeclNameSpan(d)
			if len(d.TypeParams) > 0 {
				span = d.TypeParams[0].Span().Combine(d.TypeParams[len(d.TypeParams)-1].Span())
			}
			name := base.Cast[types.TypeParamType](p.Kind).Name
			c.errorAt(span, "an extern function may only use %s as ffi.Ptr<%s> or ffi.PtrMut<%s>",
				name, name, name)
			break
		}
	}
	// An owner param the header never mentions is no param of this method:
	// `fun List.eq<U>(l &List<U>, other &List<U>) Bool` spells its receiver
	// with its own U, so the owner's T can neither be inferred nor matter.
	tps := make([]*types.Type, 0, len(ownerParams)+len(ownParams))
	for _, p := range ownerParams {
		if c.reg.MentionsTypeParam(header, p) {
			tps = append(tps, p)
		}
	}
	tps = append(tps, ownParams...)
	if len(tps) > 0 {
		c.info.FunTypeParams[d] = tps
	}
	if d.Builtin {
		if kind, isIntrinsic := resolvePreludeBuiltinKind(d); isIntrinsic {
			c.info.Builtins[d] = kind
		}
	}

	c.info.Funs[d] = header
	c.declareFunName(d, &Binding{Name: d.Name.Name, Type: header, Decl: d, Mut: false, Module: c.module, Shape: nil})
}

// declareFunName binds a function under its own name, or under its owner's
// namespace for a method.
func (c *Checker) declareFunName(d *hir.Fun, binding *Binding) {
	if d.Owner.Name == "" {
		c.bind(d, binding)
		return
	}
	c.declareMember(d.Owner.Name, d.Name.Name, binding)
}

// checkParamDefaults checks the default values of a function's parameters, with
// the function's type params in scope as they are in its signature.
//
// What checkParamDefault requires of a default is read off the default itself,
// so a parameter whose type could not be read does not excuse it.
func (c *Checker) checkParamDefaults(d *hir.Fun) {
	sig := base.Cast[types.FunType](c.info.Funs[d].Kind)
	c.enterScope()
	prevSelf := c.selfBinding
	c.bindOwnerTypeParams(d)
	c.bindTypeParams(d, d.TypeParams)
	for i, p := range d.Params {
		if p.Default != nil {
			c.checkParamDefault(p, sig.Params[i])
		}
	}
	c.selfBinding = prevSelf
	c.leaveScope()
}

// checkParamDefault holds a parameter's default value to the parameter's type
// and to what a call site can materialize.
func (c *Checker) checkParamDefault(p *hir.Param, paramType *types.Type) {
	got, ok := c.check(p.Default, paramType)
	// A default is a value the call site materializes, and there is nothing at
	// a call site for a reference default to point at.
	if _, isRef := paramType.Kind.(types.RefType); isRef {
		c.errorf(p.Default, "default parameters cannot be references")
	} else if ok && !c.isAssignable(paramType, got) {
		c.reportTypeMismatch(p.Default, "type mismatch", paramType, got)
	}
	// Every call that omits the argument receives a value of its own, so a
	// default read out of a module-level constant copies the constant.
	if ok {
		c.checkNocopy(p.Default)
	}
	// The default is filled in at every call site that omits the argument, so
	// it has to mean the same thing at all of them. A value built out of a
	// name that did not resolve is neither constant nor non-constant, and that
	// name is what the author has to fix, so only a value that resolves is
	// held to this.
	if c.resolveConstness(p.Default) == constNo {
		c.errorf(p.Default, "default value must be a constant expression")
	}
}

// checkMainSignature holds the program's entry point to the shape the
// runtime calls it with.
//
// The startup code passes nothing and turns the result into an exit status,
// so main takes no arguments and returns either nothing or a failure with no
// value attached. Neither `void` nor `!void` is written as a name, so a
// return type that could not be read is still not one of them.
func (c *Checker) checkMainSignature(d *hir.Fun, ret *types.Type) {
	// Nothing calls the entry point, so nothing supplies its type arguments
	// and no instance of it is emitted. Left alone, a program that wrote one
	// is told it has no main at all.
	if len(d.TypeParams) > 0 {
		span := d.TypeParams[0].Span().Combine(d.TypeParams[len(d.TypeParams)-1].Span())
		c.errorAt(span, "main function cannot be generic")
	}
	if len(d.Params) > 0 {
		span := d.Params[0].Span().Combine(d.Params[len(d.Params)-1].Span())
		c.errorAt(span, "main function cannot take arguments")
	}
	if isVoid(ret) {
		return
	}
	if u, isUnion := ret.Kind.(types.UnionType); isUnion && u.Name == "Result" &&
		len(u.TypeArgs) > 0 && isVoid(u.TypeArgs[0]) {
		return
	}
	at := hir.Node(d)
	if d.Return != nil {
		at = d.Return
	}
	c.errorf(at, "main function must return void or !void")
}

// checkExternCABI reports an aggregate crossing the C ABI by value.
//
// Metall has no portable by-value C ABI for a struct or a union: how one is
// passed depends on its fields and on the platform, so what the extern
// declaration promises and what the C side does would only agree by luck.
// A pointer (ffi.Ptr) is one word on every target and says what it means.
//
// Being an aggregate is the type's own shape, so `Box<Nope>` is one whatever
// `Nope` was meant to be.
func (c *Checker) checkExternCABI(at base.Span, t *types.Type, role string) {
	switch t.Kind.(type) {
	case types.SliceType:
		// A slice is a pointer and a length together, which is two C
		// arguments, not one.
		c.errorAt(at, "extern function %s '%s' cannot be passed by value across the C ABI: "+
			"pass a pointer (ffi.Ptr) and the length beside it", role, c.qualify(t))
	case types.FunType:
		// A fun value is a code pointer and a context together, and C has
		// only the code pointer.
		c.errorAt(at, "extern function %s '%s' cannot be passed by value across the C ABI: "+
			"pass a function pointer (ffi.fun_ptr)", role, c.qualify(t))
	case types.StructType, types.UnionType, types.ArrayType:
		c.errorAt(at, "extern function %s '%s' cannot be passed by value across the C ABI: "+
			"pass it by pointer (ffi.Ptr)", role, c.qualify(t))
	default:
	}
}

// isFunSync reports whether one function is safe to hand to another thread.
//
// `sync` is inferred, not declared. A function qualifies when it brings
// nothing along from the thread it came from. That means every capture is
// taken by value (a reference would point back into the other thread's frame)
// and is of a sync type. The parameters and the result do not count. They
// belong to the call and not to the function. Code that hands a result to
// another thread has to require a sync result type itself. An explicit
// `unsync` on the declaration overrides the inference and makes it not sync.
//
//	fun[greeting]() Str { greeting }   -- sync: Str is sync, taken by value
//	fun(r &Int) &Int { r }             -- sync: it captures nothing
//	fun[&counter]() Int { counter.* }  -- not sync: a reference capture
func (c *Checker) isFunSync(mode hir.SyncMode, captures []CheckedCapture) bool {
	if mode == hir.SyncUnsync {
		return false
	}
	_, found := c.findUnsyncCapture(captures)
	return !found
}

// Find a capture that keeps a function from being sync: one taken by
// reference, which points back into the frame it came from, or one of a type
// that is not sync.
func (c *Checker) findUnsyncCapture(captures []CheckedCapture) (CheckedCapture, bool) {
	for _, capture := range captures {
		if _, byRef := capture.Inner.Type.Kind.(types.RefType); byRef {
			return capture, true
		}
		if !c.isSync(capture.Inner.Type) {
			return capture, true
		}
	}
	return CheckedCapture{}, false
}

// isSync reports whether a value of the type is safe to share across
// threads.
//
// Scalars and enums are always sync because they hold no storage anybody
// else can reach. An aggregate is sync when everything it holds is, unless
// its declaration states it with `sync` or `unsync`. Anything
// pointing into storage the type does not own (a reference, a slice, an
// allocator) is never sync, and neither is a bare type parameter: what will
// bind it is unknown unless it was declared `sync`. A type that could not be
// read stands for whatever was meant, so it is not held against anything.
func (c *Checker) isSync(t *types.Type) bool { //nolint:gocyclo // one case per type kind
	switch k := t.Kind.(type) {
	case types.VoidType, types.NeverType, types.BoolType, types.IntType, types.FloatType, types.EnumType,
		types.ValueType, types.ErrorType:
		return true
	case types.StructType:
		if decl, isStruct := c.typeDecls[c.resolveBaseType(t)].(*hir.Struct); isStruct &&
			decl.Sync != hir.SyncNone {
			return decl.Sync == hir.SyncSync
		}
		for _, f := range k.Fields {
			if !c.isSync(f.Type) {
				return false
			}
		}
		return true
	case types.UnionType:
		if decl, isUnion := c.typeDecls[c.resolveBaseType(t)].(*hir.Union); isUnion && decl.Sync != hir.SyncNone {
			return decl.Sync == hir.SyncSync
		}
		for _, v := range k.Variants {
			if !c.isSync(v) {
				return false
			}
		}
		return true
	case types.ArrayType:
		return c.isSync(k.Elem)
	case types.TypeParamType:
		return k.Sync
	case types.FunType:
		return k.Sync
	default:
		return false
	}
}

// resolveBaseType is the type whose declaration typeDecls holds: an instance
// is registered under the base type it was interned from (`Box<Int>` under
// `Box`), every other type under itself.
func (c *Checker) resolveBaseType(t *types.Type) *types.Type {
	if baseType, _, isInstance := c.reg.InstanceArgs(t); isInstance {
		return baseType
	}
	return t
}

// BuiltinKind names a builtin declaration MIR lowering intercepts and turns
// into an explicit node. It is always keyed by the *hir.Fun declaration and
// assigned once where the declaring module is known: declareFun maps the
// prelude's arena methods (into Info.Builtins), MIR lowering maps the ffi
// intrinsics of the module the driver identifies. No stage matches call-site
// spellings, so symbol imports and aliases reach the same interception.
type BuiltinKind int

const (
	BuiltinArenaNew BuiltinKind = iota + 1
	BuiltinArenaSlice
	BuiltinArenaSliceUninit
	BuiltinArenaGrow
	BuiltinArenaGrowUninit
	// BuiltinArenaClosure is `@a.closure(lit)`: the closure's capture context
	// is boxed into the arena at construction, so the value outlives the
	// constructing frame. Only a closure literal is accepted (checkGenericCall
	// verifies): a fun value's context already lives on some frame and cannot
	// be relocated.
	BuiltinArenaClosure
	// BuiltinRefPtr converts a reference to a raw pointer, a reinterpretation
	// like BuiltinPtrCast, kept separate because its argument is a ref.
	BuiltinRefPtr
	// BuiltinSlicePtr reads the data pointer out of a slice header.
	BuiltinSlicePtr
	BuiltinPtrAsU64
	BuiltinPtrNull
	// BuiltinPtrCast covers every reinterpretation between pointer-shaped
	// values (cast_ptr, as_ptr, and fun_ptr's fun-value-to-FunPtr, which
	// share the fat-pointer layout): the value passes through, only the type
	// changes.
	BuiltinPtrCast
	BuiltinPtrWrite
	BuiltinPtrRead
	BuiltinPtrOffset
	// BuiltinPtrIsNull is ffi's Ptr.is_null/PtrMut.is_null: whether the raw
	// pointer holds the null address.
	BuiltinPtrIsNull
	// BuiltinPtrAsSlice is ffi's as_slice: a slice header built from a raw
	// pointer and a caller-vouched length.
	BuiltinPtrAsSlice
	// BuiltinFunPtrCall is ffi's FunPtr.call: an ordinary indirect call
	// through the FunPtr reinterpreted as the fun value it was built from.
	BuiltinFunPtrCall
	// BuiltinSizeOf and BuiltinAlignOf are ffi's sizeof<T>/alignof<T>: the
	// type argument's store size and alignment as compile-time constants.
	BuiltinSizeOf
	BuiltinAlignOf
	// BuiltinEnumVariants and BuiltinEnumFromTag are std.enums'
	// variants<T Enum>() and from_tag<T Enum>(tag): per-instance enum
	// intrinsics whose MIR nodes carry the type argument's variant set.
	BuiltinEnumVariants
	BuiltinEnumFromTag
	// BuiltinReplace is std.mem's replace(place, value): the old value is
	// read out of the place and the new one stored in its stead.
	BuiltinReplace
	// BuiltinSliceAddress is the prelude's Slice.address: the address of the
	// first element as a number.
	BuiltinSliceAddress
	// BuiltinAsm is std.asm's asm: inline assembly.
	BuiltinAsm
)

// resolvePreludeBuiltinKind identifies the prelude's intrinsics by their
// declaration, the same load-time mapping declareStruct applies to the
// prelude's placeholder type names.
func resolvePreludeBuiltinKind(d *hir.Fun) (BuiltinKind, bool) {
	if d.Owner.Name == "Slice" && d.Name.Name == "address" {
		return BuiltinSliceAddress, true
	}
	if d.Owner.Name != "Arena" {
		return 0, false
	}
	switch d.Name.Name {
	case "new":
		return BuiltinArenaNew, true
	case "slice":
		return BuiltinArenaSlice, true
	case "slice_uninit":
		return BuiltinArenaSliceUninit, true
	case "grow":
		return BuiltinArenaGrow, true
	case "grow_uninit":
		return BuiltinArenaGrowUninit, true
	case "closure":
		return BuiltinArenaClosure, true
	default:
		return 0, false
	}
}

// Reports whether `noescape` or `nostore` on the type can never say anything.
//
// `noescape` binds a reference to the call it was passed to (or returned
// from), and `nostore` keeps references out of what the parameter reaches. A
// type that holds no reference has nothing to confine and nothing to store
// into, so the annotation is almost certainly a mistake. A type mentioning a
// type param is exempt: it may hold a reference once bound.
//
//	fun a(n noescape Int) void      -- meaningless
//	fun b(r noescape &Int) void     -- confines r
//	fun c<T>(x noescape T) void     -- T may be bound to &Int
//	fun d(n nostore Int) void       -- meaningless
//	fun e(b nostore &mut Box) void  -- keeps references out of the Box
func carriesNoReference(reg *types.Registry, t *types.Type) bool {
	return !reg.ContainsTypeParam(t) && !carriesReference(t)
}

// Reports whether a value of the type can hold a borrow: a reference, an
// allocator, a raw pointer, a slice (which borrows its backing), a fun value
// (it may capture references), or an aggregate holding one of those. A type
// that could not be read stands for whatever was meant, which may be one too.
func carriesReference(t *types.Type) bool {
	switch k := t.Kind.(type) {
	case types.RefType, types.AllocatorType, types.PtrType, types.SliceType, types.FunType, types.ErrorType:
		return true
	case types.StructType:
		return slices.ContainsFunc(k.Fields, func(f types.StructField) bool { return carriesReference(f.Type) })
	case types.UnionType:
		return slices.ContainsFunc(k.Variants, carriesReference)
	case types.ArrayType:
		return carriesReference(k.Elem)
	}
	return false
}

// A wrapper counts: `?Arena` still names an allocator capability, so it stays
// @-bound.
func holdsAllocator(t *types.Type) bool {
	switch kind := t.Kind.(type) {
	case types.AllocatorType:
		return true
	case types.UnionType:
		return slices.ContainsFunc(kind.Variants, holdsAllocator)
	}
	return false
}

// checkAllocatorNaming enforces that allocator-holding params and fields use
// an @-identifier and that @-identifiers only ever name allocator-holding
// values. (`let` has its own pair of messages: checkExpr's Let and
// AllocatorLet cases.)
func (c *Checker) checkAllocatorNaming(at hir.Node, name string, atName bool, t *types.Type) {
	isAlloc := holdsAllocator(t)
	if isAlloc && !atName {
		c.errorf(at, "allocator '%s' must be bound to an @-identifier", name)
	}
	if atName && !isAlloc {
		c.errorf(at, "@-identifier '%s' must hold an allocator, got %s", name, t)
	}
}

// declareGlobalLet builds one module-level constant and binds its name. The
// name binds whatever was wrong with the declaration, to as much of its type
// as could be read, so every later read hands the error type on instead of
// reporting an unknown name, and still counts what the type states around it.
func (c *Checker) declareGlobalLet(d *hir.GlobalLet) {
	want, _ := c.resolveOptType(d.Type)
	var got *types.Type
	var ok bool
	if c.isArenaCreation(d.Value) {
		got, ok = c.checkArenaCreation(d.Value, want)
	} else {
		got, ok = c.check(d.Value, want)
	}
	// A written type is the constant's type even where the value is in error,
	// exactly as a local let's is, so every read of the name is held to what
	// the author declared.
	t := got
	if want != nil {
		if ok && !c.isAssignable(want, got) {
			c.reportTypeMismatch(d.Value, "type mismatch", want, got)
		}
		t = want
	}
	// A module-level arena would hide where allocations come from, so an
	// allocator is bound in the function that uses it and nowhere else.
	// Neither spelling is allowed here, and the @ is the one the author
	// wrote, so it is the one reported.
	// A module-level constant is initialized before anything runs, so its
	// value has to be one that can be worked out at compile time. An arena is
	// never such a value, and it also has to be created inside the function
	// that uses it or nothing shows where an allocation came from, so it says
	// that instead. A value built out of a name that did not resolve is
	// neither constant nor non-constant, and that name is what the author has
	// to fix, so only a value that resolves is held to this.
	switch {
	case d.Name.At:
		c.errorf(d, "an @-identifier is only valid inside a function")
	case holdsAllocator(got):
		c.errorf(d, "an allocator cannot be a module-level constant: create it inside a function")
	case !isNever(got) && c.resolveConstness(d.Value) == constNo:
		c.errorf(d.Value, "module-level constant must be a constant expression")
	}
	binding := &Binding{Name: d.Name.Name, Type: t, Decl: d, Mut: d.Mut, Module: c.module, Shape: nil}
	if d.Owner.Name == "" {
		c.bind(d, binding)
		return
	}
	c.declareMember(d.Owner.Name, d.Name.Name, binding)
}

// declareMember registers a namespaced member under the type that owns it. An
// owner name that names no type registers nothing: no expression can reach
// the member, and the use site reports the unknown name.
func (c *Checker) declareMember(owner string, name string, b *Binding) {
	ownerBinding, ok := c.scope.lookup(owner)
	if !ok {
		if _, isFun := b.Decl.(*hir.Fun); isFun {
			c.errorAt(findDeclNameSpan(b.Decl), "method receiver type not found: %s", owner)
		}
		return
	}
	// A type has one member table, and every module that has the type reads
	// it, so a member declared outside the owner's own module reaches modules
	// that never named this one. Under a name the owner already carries it
	// stands in for the owner's own member, and which of the two a call
	// reaches depends on the order the modules happen to be checked in.
	//
	// Seeing the type is not owning it: an imported symbol and a "_test"
	// companion's subject are both declared elsewhere. A binding that is no
	// module-level declaration at all (a type param, a local) has no module
	// and is left to the rule below.
	if from, declared := c.declModule[ownerBinding.Decl]; declared && from != c.module {
		where := "the prelude"
		if from != "" {
			where = "module " + from
		}
		what := "method"
		if _, isConst := b.Decl.(*hir.GlobalLet); isConst {
			what = "constant"
		}
		c.errorAt(findDeclNameSpan(b.Decl),
			"cannot declare a %s on `%s`: %s declares it", what, owner, where)
		return
	}
	// A namespaced constant is initialized where its owner is declared, so
	// declaring one anywhere else would give the type a member that only
	// exists for part of the program.
	if _, isConst := b.Decl.(*hir.GlobalLet); isConst && c.scope.bindings[owner] == nil {
		c.errorAt(findDeclNameSpan(b.Decl),
			"a namespaced constant must be declared in the same scope as `%s`", owner)
		return
	}
	c.declareMemberOn(ownerBinding.Type, name, b)
}

// declareMemberOn registers a namespaced member under the type that owns it,
// reporting a name the type already carries.
//
// A member and a field are read the same way (`x.name`), so one name cannot
// mean both. A variant is the exception: it is only read off the type
// (`Op.label`), and a field only off a value. Two members of one name are a plain redefinition, and the one
// registration that is not is the same declaration arriving twice, which a
// generic instance does for the members it inherits.
func (c *Checker) declareMemberOn(owner *types.Type, name string, b *Binding) {
	members, ok := c.info.Members[owner]
	if !ok {
		members = map[string]*Binding{}
		c.info.Members[owner] = members
	}
	if b.Decl != nil {
		if existing, dup := members[name]; dup && existing.Decl != b.Decl {
			c.errorAt(findDeclNameSpan(b.Decl), "symbol already defined: %s.%s", c.qualify(owner), name)
			return
		}
		if _, isVariant := b.Decl.(*hir.EnumVariant); !isVariant && hasField(owner, name) {
			what := "method"
			if _, isConst := b.Decl.(*hir.GlobalLet); isConst {
				what = "constant"
			}
			c.errorAt(findDeclNameSpan(b.Decl), "%s name conflicts with field: %s.%s", what, c.qualify(owner), name)
			return
		}
	}
	b.Module = c.module
	members[name] = b
}

// hasField reports whether a type carries the name as a declared field rather
// than a member: a struct field, an enum's associated data, or the debug name
// every enum value carries.
func hasField(t *types.Type, name string) bool {
	switch k := t.Kind.(type) {
	case types.StructType:
		for _, f := range k.Fields {
			if f.Name == name {
				return true
			}
		}
	case types.EnumType:
		if name == "debug_name" {
			return true
		}
		for _, f := range k.Params {
			if f.Name == name {
				return true
			}
		}
	default:
	}
	return false
}

// bindOwnerTypeParams makes a method implicitly generic over the type params
// its owner declares.
//
// `fun Box.get(b Box) T` on `struct Box<T>` reads as `fun Box.get<T>(b
// Box<T>) T`: the owner's params bind by name (so a bare `T` in the signature
// resolves) and the owner's name rebinds to the self type. The returned
// params lead the function's type-param list, so a call infers them from the
// receiver like any other type argument. The param identities are memoized
// per owner declaration, so every method of one owner and the owner's own
// completion speak the same params.
//
// The raw-pointer placeholders (`struct Ptr<T>`, flagged builtin) take the
// same route, except that their self type is the structural `Ptr<T>` the
// placeholder stands for rather than a nominal base type.
func (c *Checker) bindOwnerTypeParams(d *hir.Fun) []*types.Type {
	if d.Owner.Name == "" {
		return nil
	}
	b, ok := c.scope.lookup(d.Owner.Name)
	if !ok {
		return nil
	}
	if pt, isPtr := b.Type.Kind.(types.PtrType); isPtr && pt.Elem == nil {
		owner := base.Cast[*hir.Struct](b.Decl)
		params := c.bindTypeParams(owner, owner.TypeParams)
		if len(params) != 1 {
			panic(base.Errorf("raw-pointer placeholder %s must declare exactly one type param", d.Owner))
		}
		c.selfBinding = &Binding{
			Name: d.Owner.Name, Type: c.reg.Ptr(params[0], pt.Mut, b.Type.Origin),
			Decl: owner, Mut: false, Module: c.module,
			Shape: nil,
		}
		c.scope.bind(c.selfBinding)
		return params
	}
	if _, isGeneric := c.reg.GenericParams(b.Type); !isGeneric {
		return nil
	}
	params := c.bindTypeParams(b.Decl, findOwnerTypeParams(b.Decl))
	// Instantiating a generic with its own params hands the base type back
	// unchanged, so the base type already IS the self type `Box` stands for
	// inside `fun Box.get`. selfBinding is what lets the bare name mean it.
	c.selfBinding = &Binding{Name: d.Owner.Name, Type: b.Type, Decl: b.Decl, Mut: false, Module: c.module, Shape: nil}
	c.scope.bind(c.selfBinding)
	return params
}

// findOwnerTypeParams lists the type params a method owner declares.
func findOwnerTypeParams(d hir.Node) []*hir.TypeParam {
	switch d := d.(type) {
	case *hir.Struct:
		return d.TypeParams
	case *hir.Union:
		return d.TypeParams
	default:
		return nil
	}
}

// buildGenericDecl is the type params of a declaration that can be generic,
// ok false for one that is not.
func buildGenericDecl(decl hir.Decl) (tps []*hir.TypeParam, ok bool) {
	switch d := decl.(type) {
	case *hir.Struct:
		return d.TypeParams, len(d.TypeParams) > 0
	case *hir.Union:
		return d.TypeParams, len(d.TypeParams) > 0
	}
	return nil, false
}

// registerTypeParams creates a declaration's type params, recording only what
// the declaration writes: their names, and how many. It resolves nothing and
// binds nothing, which is what lets every generic register before any of them
// is resolved, so a declaration may name one written further down.
func (c *Checker) registerTypeParams(decl hir.Node, tps []*hir.TypeParam) []*types.Type {
	params, ok := c.typeParams[decl]
	if ok || len(tps) == 0 {
		return params
	}
	for _, tp := range tps {
		params = append(params, c.reg.New(tp.Origin(), types.TypeParamType{
			Name: tp.Name.Name, Shape: nil, Default: nil, Value: nil, Sync: tp.Sync == hir.SyncSync,
		}))
	}
	c.typeParams[decl] = params
	return params
}

// bindTypeParams binds a declaration's type params in the current scope,
// resolving each one's constraint the first time round.
//
// A param is introduced as it is bound, so a constraint sees only the params
// before it: `<T, R RC<T>>` resolves, and `<R RC<T>, T>` reports T as unknown
// rather than pretending it is there but unconstrained. Resolution happens
// here rather than where the params are created because a constraint is a
// SHAPE, and shapes are completed between the two.
func (c *Checker) bindTypeParams(decl hir.Node, tps []*hir.TypeParam) []*types.Type {
	params := c.registerTypeParams(decl, tps)
	// A name clash among the params, and each constraint, is reported once.
	first := !c.typeParamsResolved[decl]
	c.typeParamsResolved[decl] = true
	for i, tp := range tps {
		if i >= len(params) {
			break
		}
		if first {
			c.checkTypeParamName(tp, tps[:i])
			constraint := tp.Constraint
			if isSelfBound(constraint, tp.Name.Name) {
				c.errorAt(tp.Name.Span,
					"type parameter %q may not appear in its own bound; "+
						"use a self-type shape (e.g. `<T Comparable>`)", tp.Name)
				constraint = nil
			}
			kind := base.Cast[types.TypeParamType](params[i].Kind)
			if tp.Value {
				// A value parameter's constraint is the value's type, kept
				// even when it could not be read: the param still IS a value
				// parameter, so an argument is still held to being a value.
				valueType, ok := c.resolveType(constraint)
				if ok && !isIntType(valueType) {
					c.errorf(constraint, "value parameter %s must have an integer type, got %s", tp.Name, valueType)
					valueType = c.reg.Error
				}
				kind.Value = valueType
			} else {
				kind.Shape = c.resolveConstraintShape(constraint)
				// With `T Source<Int>`, `T.Item` is an Int for everything that T
				// is handed on to.
				if shape, args, isInstance := c.reg.InstanceArgs(kind.Shape); isInstance {
					decl := base.Cast[*hir.Shape](c.typeDecls[shape])
					for j, assoc := range c.registerTypeParams(decl, decl.TypeParams) {
						c.reg.UpdateAssocValue(params[i], assoc, args[j])
					}
				}
			}
			// A default whose type could not be read is kept: the param still
			// HAS a default, so a use site that leaves it out does not have
			// to spell out an argument it was never meant to write.
			if tp.Default != nil {
				kind.Default, _ = c.resolveTypeArg(tp.Default)
			}
			params[i].Kind = kind
			// A default stands in wherever the param is left out, so it is
			// held to everything a written argument is.
			if kind.Default != nil {
				c.pendingConstraints = append(c.pendingConstraints, PendingConstraint{
					Instance: nil, Params: params[i : i+1], Args: []*types.Type{kind.Default}, At: tp.Default,
				})
			}
		}
		c.scope.bind(&Binding{Name: tp.Name.Name, Type: params[i], Decl: tp, Mut: false, Module: c.module, Shape: nil})
	}
	return params
}

// isSelfBound reports whether a type parameter's own name appears inside its
// bound.
//
// The bound is resolved before the parameter exists, so `<T Comparable<T>>`
// would otherwise report the parameter as an unknown type, which names the
// wrong thing to fix. What was meant is a shape whose contract speaks of the
// self type, and that is what a bare `<T Comparable>` says.
func isSelfBound(t hir.TypeExpr, name string) bool {
	switch t := t.(type) {
	case nil:
		return false
	case *hir.NamedType:
		if t.Name == name {
			return true
		}
		for _, a := range t.TypeArgs {
			if isSelfBound(a, name) {
				return true
			}
		}
	case *hir.QualifiedType:
		for _, a := range t.TypeArgs {
			if isSelfBound(a, name) {
				return true
			}
		}
	case *hir.RefType:
		return isSelfBound(t.Elem, name)
	case *hir.SliceType:
		return isSelfBound(t.Elem, name)
	case *hir.ArrayType:
		return isSelfBound(t.Elem, name)
	case *hir.FunType:
		for _, p := range t.Params {
			if isSelfBound(p, name) {
				return true
			}
		}
		return isSelfBound(t.Return, name)
	}
	return false
}

// checkTypeParamName reports a type parameter whose name is already taken.
//
// Two params of one declaration spelled alike would give the same name two
// identities. A method param that reuses one of the owner's is worse than
// ambiguous: the owner's param is what ties the receiver to the instance, so
// a method that shadows it can never see the receiver's own argument.
func (c *Checker) checkTypeParamName(tp *hir.TypeParam, earlier []*hir.TypeParam) {
	for _, prev := range earlier {
		if prev.Name.Name == tp.Name.Name {
			c.errorAt(tp.Name.Span, "duplicate type parameter: %s", tp.Name)
			return
		}
	}
	existing, found := c.scope.bindings[tp.Name.Name]
	if !found {
		return
	}
	if _, isTypeParam := existing.Decl.(*hir.TypeParam); isTypeParam {
		c.errorAt(tp.Name.Span, "type parameter %s shadows owner type parameter", tp.Name)
	}
}

// resolveConstraintShape resolves a type param's constraint, which must name a
// shape.
//
// `fun f<T Foo>(t T) Int { t.x }` with a `struct Foo` names a type where a
// contract belongs, and every member lookup in f's body would have no
// declared signature to resolve against. An unusable constraint drops to
// nil, so the param reads as unconstrained and the body reports its member
// accesses instead of resolving them against the wrong declaration.
func (c *Checker) resolveConstraintShape(t hir.TypeExpr) *types.Type {
	if t == nil {
		return nil
	}
	resolved, ok := c.resolveType(t)
	// A constraint was written, so the param is not unconstrained: it carries
	// the error type instead of a contract. That is what keeps a member call,
	// a projection or a satisfaction check on the param from reporting a
	// parameter that promises nothing, which is not what was written.
	//
	// A constraint whose TYPE ARGUMENT could not be read still names the
	// shape (`Show<Nope>` is Show), and which funs Show declares is settled
	// where Show was declared, so the contract is kept and only the
	// comparisons that read the argument stand down.
	if !ok && isError(resolved) {
		return c.reg.Error
	}
	baseType, _, _ := c.resolveConstraintBaseType(resolved)
	if _, isShape := baseType.Kind.(types.ShapeType); !isShape {
		c.errorf(t, "constraint must be a shape")
		return c.reg.Error
	}
	return resolved
}

// --- Phase 4: bodies ---

func (c *Checker) checkBodies(m *hir.Module) {
	for _, d := range m.Decls {
		fun, isFun := d.(*hir.Fun)
		if !isFun || fun.Body == nil {
			continue
		}
		if fun.Builtin || fun.Extern {
			continue
		}
		if isInPrelude(fun) && !c.checkPreludeBodies {
			c.preludeSkipped[fun] = true
			continue
		}
		c.checkFunBody(fun)
	}
	// Exports resolve after the bodies, so their targets are declared
	// however far down the module they sit.
	for _, d := range m.Decls {
		if export, isExport := d.(*hir.Export); isExport {
			c.checkExport(export)
		}
	}
}

// demandPreludeBody queues a prelude function whose body check was skipped:
// the program reaches it, so its body is checked (and later emitted) like
// ordinary code. Anything else, including the runtime-implemented prelude
// builtins, passes through untouched.
func (c *Checker) demandPreludeBody(d *hir.Fun) {
	if !c.preludeSkipped[d] {
		return
	}
	delete(c.preludeSkipped, d)
	c.info.PreludeFuns[d] = true
	c.demandedPrelude = append(c.demandedPrelude, d)
}

// checkDemandedPreludeBodies checks the queued prelude function bodies, in
// the scope the prelude was declared in. A demanded body can demand further
// prelude functions, which append to the queue and drain here too.
func (c *Checker) checkDemandedPreludeBodies() {
	for len(c.demandedPrelude) > 0 {
		d := c.demandedPrelude[0]
		c.demandedPrelude = c.demandedPrelude[1:]
		c.checkFunBody(d)
	}
}

func (c *Checker) checkFunBody(d *hir.Fun) {
	header := c.info.Funs[d]
	sig := base.Cast[types.FunType](header.Kind)
	c.enterScope()
	c.scope.funBoundary = true
	prevSelf := c.selfBinding
	// The owner's params and self type must be in scope exactly as they were
	// when the header was declared, or the body would speak different param
	// identities than its own header.
	c.bindOwnerTypeParams(d)
	c.bindTypeParams(d, d.TypeParams)
	for i, p := range d.Params {
		c.bind(p, &Binding{Name: p.Name.Name, Type: sig.Params[i], Decl: p, Mut: false, Module: c.module, Shape: nil})
	}
	prevFun, prevDecl := c.fun, c.funDecl
	c.fun = header
	// A local fun inside a generic body keeps the declaration it is written
	// in, see funDecl. Anywhere else a local fun is a declaration of its own,
	// generic when it declares type params or belongs to a generic local
	// struct.
	if c.genericFun == 0 {
		c.funDecl = d
	}
	generic := len(c.info.FunTypeParams[d]) > 0
	if generic {
		c.genericFun++
		c.genericParams = append(c.genericParams, c.info.FunTypeParams[d])
	}
	// The body opens a scope of its own so a local may shadow a parameter.
	got, bodyOK := c.check(d.Body, sig.Return)
	if bodyOK {
		c.checkNocopy(findLastExprOrBlock(d.Body))
	}
	c.settleMoves(d.Body)
	if generic {
		c.genericFun--
		c.genericParams = c.genericParams[:len(c.genericParams)-1]
	}
	c.fun, c.funDecl = prevFun, prevDecl
	c.selfBinding = prevSelf
	c.leaveScope()

	// A void function's body is held to its return type like any other: a
	// tail expression that produces a value has nowhere to put it.
	if bodyOK && !c.isAssignable(sig.Return, got) && !isNever(got) {
		c.reportTypeMismatch(findLastExprOrBlock(d.Body), "type mismatch", sig.Return, got)
	}
}

func findLastExprOrBlock(b *hir.Block) hir.Expr {
	if len(b.Exprs) > 0 {
		return b.Exprs[len(b.Exprs)-1]
	}
	return b
}

func isVoid(t *types.Type) bool {
	_, ok := t.Kind.(types.VoidType)
	return ok
}

func isNever(t *types.Type) bool {
	_, ok := t.Kind.(types.NeverType)
	return ok
}

// isError reports whether whatever produced this type was already reported.
//
// An expression hands its own error on through check's ok, so this is only
// consulted where an error cannot travel that way: a DECLARATION hands its
// type to sites far from where it was written, and a name or a field bound to
// that declaration is what turns the read back into an error.
func isError(t *types.Type) bool {
	_, ok := t.Kind.(types.ErrorType)
	return ok
}

// holdsError reports whether the error type sits anywhere in this type: the
// type itself, or any of the parts a composite is made of.
//
// A composite keeps a part that could not be read so the rest of it stays
// readable (a function's arity, a slice's length, which generic an instance
// came from), which puts the error type inside a type that is otherwise fine.
// Only the parts a type is MADE of are walked. A nominal type's fields are not
// part of it, they are what it stores, and a struct can store itself.
func holdsError(t *types.Type) bool {
	if t == nil {
		return false // an elem-less pointer placeholder, and other unset parts
	}
	switch k := t.Kind.(type) {
	case types.ErrorType:
		return true
	case types.RefType:
		return holdsError(k.Elem)
	case types.SliceType:
		return holdsError(k.Elem)
	case types.PtrType:
		return holdsError(k.Elem)
	case types.ArrayType:
		return holdsError(k.Elem)
	case types.FunType:
		return slices.ContainsFunc(k.Params, holdsError) || holdsError(k.Return)
	case types.StructType:
		return slices.ContainsFunc(k.TypeArgs, holdsError)
	case types.UnionType:
		return slices.ContainsFunc(k.TypeArgs, holdsError)
	case types.ShapeType:
		return slices.ContainsFunc(k.TypeArgs, holdsError)
	}
	return false
}

// isSameType reports whether two types stand for the same thing, with a part
// that could not be read standing for whatever was meant in its place.
//
// Types are interned, so identity settles every pair with no rejection
// anywhere in it, and only a pair carrying one is walked. `fun(Nope, Int) Int`
// and `fun(Int, Int) Int` differ in the one corner nobody can name and agree
// everywhere else, which is what leaves the parameter COUNT countable: they
// are two parameters against one, not two unrelated types.
func (c *Checker) isSameType(a *types.Type, b *types.Type) bool { //nolint:gocyclo // one case per kind
	if a == nil || b == nil {
		return a == b
	}
	if a == b || isError(a) || isError(b) {
		return true
	}
	if !holdsError(a) && !holdsError(b) {
		return false
	}
	switch x := a.Kind.(type) {
	case types.RefType:
		y, isRef := b.Kind.(types.RefType)
		return isRef && x.Mut == y.Mut && c.isSameType(x.Elem, y.Elem)
	case types.SliceType:
		y, isSlice := b.Kind.(types.SliceType)
		return isSlice && x.Mut == y.Mut && c.isSameType(x.Elem, y.Elem)
	case types.PtrType:
		y, isPtr := b.Kind.(types.PtrType)
		return isPtr && x.Mut == y.Mut && c.isSameType(x.Elem, y.Elem)
	case types.ArrayType:
		y, isArray := b.Kind.(types.ArrayType)
		return isArray && x.Len == y.Len && c.isSameType(x.Elem, y.Elem)
	case types.FunType:
		y, isFun := b.Kind.(types.FunType)
		if !isFun || len(x.Params) != len(y.Params) || x.Sync != y.Sync || x.Unsafe != y.Unsafe ||
			x.NoescapeReturn != y.NoescapeReturn || x.NostoreReturn != y.NostoreReturn ||
			!c.isSameType(x.Return, y.Return) {
			return false
		}
		for i, p := range x.Params {
			if x.IsNoescape(i) != y.IsNoescape(i) || x.IsNostore(i) != y.IsNostore(i) ||
				!c.isSameType(p, y.Params[i]) {
				return false
			}
		}
		return true
	case types.StructType, types.UnionType, types.ShapeType:
		// A nominal type is the declaration it names plus its arguments, and
		// the registry is what remembers which declaration an instance came
		// from.
		baseType, args, isInstance := c.reg.InstanceArgs(a)
		otherBaseType, otherArgs, otherIsInstance := c.reg.InstanceArgs(b)
		if !isInstance || !otherIsInstance || baseType != otherBaseType || len(args) != len(otherArgs) {
			return false
		}
		for i, arg := range args {
			if !c.isSameType(arg, otherArgs[i]) {
				return false
			}
		}
		return true
	}
	return false
}
