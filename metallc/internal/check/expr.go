package check

import (
	"maps"
	"math/big"
	"slices"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// check types one expression. hint is the type the surrounding context
// requires (a let's declared type, a parameter's type at a call site, the
// function's return type for a body's tail expression) or nil. Literals take
// their concrete type from it. The result is recorded in Info.Types.
//
// ok is false exactly when the expression is in error and the diagnostic that
// found it is already reported. What comes back is still as much of the
// expression's type as could be read, with the error type standing where it
// could not: `&mut x` over a place with no type is still a `&mut`. Every
// caller hands that on rather than checking or reporting anything more that
// reads it, the same way resolveType's callers treat a written type.
func (c *Checker) check(e hir.Expr, hint *types.Type) (*types.Type, bool) {
	exprHint := hint
	if hint != nil && isUntyped(e) {
		if union, isUnion := hint.Kind.(types.UnionType); isUnion {
			exprHint = c.findVariantForUntyped(e, union)
		}
	}
	t, ok := c.checkExpr(e, exprHint)
	if ok && c.isBehindImmutable(e) {
		t = c.withoutMut(t, e.Origin())
	}
	c.info.Types[e] = t
	if !ok {
		return t, false
	}
	if hint != nil {
		return c.resolveUnionAutoWrap(e, t, hint), true
	}
	return t, true
}

// resolveUnionAutoWrap coerces a value of a variant type into the union the
// context requires. The expression's entry in Types stays the variant type,
// the value the wrap consumes. Only the context sees the union.
func (c *Checker) resolveUnionAutoWrap(e hir.Expr, t *types.Type, hint *types.Type) *types.Type {
	union, isUnion := hint.Kind.(types.UnionType)
	if !isUnion || t == hint || isNever(t) {
		return t
	}
	for _, v := range union.Variants {
		if c.isAssignable(v, t) {
			c.info.UnionAutoWraps[e] = UnionAutoWrap{Union: hint, Variant: v}
			return hint
		}
	}
	return t
}

func (c *Checker) checkExpr(e hir.Expr, hint *types.Type) (*types.Type, bool) { //nolint:funlen,gocyclo // per kind
	switch e := e.(type) {
	case *hir.Block:
		c.enterScope()
		t, ok := c.checkBlock(e, hint)
		c.leaveScope()
		return t, ok
	case *hir.Let:
		return c.checkLet(e)
	case *hir.Discard:
		// `_ = expr` discards the value: the right-hand side is checked with
		// no hint and nothing is bound. Only a value can be discarded, so a
		// diverging expression is an error.
		got, ok := c.check(e.Value, nil)
		if ok && isNever(got) {
			c.errorf(e.Value, "cannot discard expression of type %s", got)
		}
		return c.reg.Void, true
	case *hir.Assign:
		return c.checkAssign(e)
	case *hir.If:
		return c.checkIf(e, hint)
	case *hir.Loop:
		c.checkLoopBody(e, e.Body)
		// `for cond { .. }` arrives here as `for { if cond { .. } else { break } }`.
		// So a loop without a `break` is one that has no condition either.
		if !hasBreak(e) {
			return c.reg.Never, true
		}
		return c.reg.Void, true
	case *hir.Break:
		if e.Target == nil {
			c.errorf(e, "break statement outside of loop")
		}
		return c.reg.Never, true
	case *hir.Continue:
		if e.Target == nil {
			c.errorf(e, "continue statement outside of loop")
		}
		return c.reg.Never, true
	case *hir.Return:
		if c.fun == nil {
			// There is no function to leave, so this does not diverge. What
			// is handed back was still written, and no return type holds it
			// to anything, so it is read on its own terms.
			c.errorf(e, "return outside of a function")
			_, _ = c.check(e.Value, nil)
			return c.reg.Error, false
		}
		ret := base.Cast[types.FunType](c.fun.Kind).Return
		got, ok := c.check(e.Value, ret)
		if ok {
			if ret != nil && !c.isAssignable(ret, got) {
				c.reportTypeMismatch(e.Value, "type mismatch", ret, got)
			}
			c.checkNocopy(e.Value)
		}
		// A return leaves the function whatever the value it hands back turned
		// out to be, so it produces no value and what follows it is
		// unreachable either way.
		return c.reg.Never, true
	case *hir.Ident:
		return c.checkIdent(e)
	case *hir.FieldAccess:
		return c.checkFieldAccess(e)
	case *hir.Call:
		t, ok := c.checkCall(e)
		if ok && c.info.Calls[e].Form == CallSubArena {
			// The `let` that names a sub-arena types the call itself
			// (checkArenaCreation). One that arrives here stands somewhere else.
			c.errorf(e, "a sub-arena cannot be created without a name: write `let @name = @a.arena()`")
			return t, false
		}
		return t, ok
	case *hir.Construct:
		t, ok := c.checkConstruct(e, hint)
		// Every argument is an expression written out on its own, so any one
		// the construction never reached is checked here. Which type is being
		// built, and how many arguments it takes, has nothing to do with what
		// is written inside them.
		for _, a := range e.Args {
			if _, typed := c.info.Types[a.Value]; !typed {
				_, _ = c.check(a.Value, nil)
			}
		}
		return t, ok
	case *hir.IntLit:
		return c.checkIntLit(e, hint)
	case *hir.FloatLit:
		if hint != nil {
			if f, ok := hint.Kind.(types.FloatType); ok && (f.Bits == 64 || e.F32Value != nil) {
				return hint, true
			}
		}
		f, _ := c.reg.Builtin("Float")
		return f, true
	case *hir.BoolLit:
		return c.reg.Bool, true
	case *hir.StrLit:
		if e.Bytes {
			u8, _ := c.reg.Builtin("U8")
			return c.reg.Slice(u8, false, e.Origin()), true
		}
		return c.resolveNamedType(e, "Str"), true
	case *hir.RuneLit:
		// A rune literal doubles as an integer literal of its code point where
		// the context requires an integer type it fits (`let x U8 = 'c'`).
		// Out of range it stays a Rune and the caller reports the mismatch.
		if hint != nil {
			if k, isInt := hint.Kind.(types.IntType); isInt {
				v := big.NewInt(int64(e.Value))
				if v.Cmp(k.Min) >= 0 && v.Cmp(k.Max) <= 0 {
					return hint, true
				}
			}
		}
		return c.resolveNamedType(e, "Rune"), true
	case *hir.Binary:
		return c.checkBinary(e, hint)
	case *hir.Unary:
		return c.checkUnary(e, hint)
	case *hir.RefExpr:
		place, ok := c.check(e.Place, nil)
		ok = ok && c.checkNocopyTemporary(e.Place)
		if e.Mut {
			// Mutability comes from the binding the place names, not from its
			// type, so it is checked even where the place has no type.
			c.checkMutPlace(e.Place)
		}
		// A reference to a place whose type could not be read is still a
		// reference, and still the `&` or `&mut` that was written, exactly as
		// a written `&mut Nope` stays one. Only what it points at is unknown,
		// so `r` in `let r = &mut h` goes on being a mutable reference.
		return c.reg.Ref(place, e.Mut, e.Origin()), ok
	case *hir.Deref:
		t, ok := c.check(e.Subject, nil)
		if !ok {
			return c.reg.Error, false
		}
		ref, isRef := t.Kind.(types.RefType)
		if !isRef {
			c.errorf(e, "cannot dereference %s", t)
			return c.reg.Error, false
		}
		// A dereference yields the reference's element type, so an unknown
		// element type is this expression's error too, exactly as reading a
		// field whose type is unknown is.
		return ref.Elem, !isError(ref.Elem)
	case *hir.DeclStmt:
		// The declaration itself was handled when its block hoisted it.
		return c.reg.Void, true
	case *hir.Match:
		return c.checkMatch(e, hint)
	case *hir.ValueWhen:
		return c.checkValueWhen(e, hint)
	case *hir.Try:
		return c.checkTry(e, hint)
	case *hir.ForIn:
		return c.checkForIn(e)
	case *hir.Index:
		return c.checkIndex(e)
	case *hir.SubSlice:
		return c.checkSubSlice(e, hint)
	case *hir.RangeLit:
		return c.checkRangeLit(e)
	case *hir.ArrayLit:
		return c.checkArrayLit(e, hint)
	case *hir.ArrayConstruct:
		return c.checkArrayConstruct(e, hint)
	case *hir.EmptySlice:
		if hint != nil {
			if _, isSlice := hint.Kind.(types.SliceType); isSlice {
				return hint, true
			}
			if isError(hint) {
				// The type this slice was written for is unknown, reported
				// where it was written, and an empty slice carries no element
				// type of its own.
				return c.reg.Error, false
			}
		}
		c.errorf(e, "cannot infer type of empty slice []")
		return c.reg.Error, false
	case *hir.Closure:
		return c.checkClosure(e, hint)
	case *hir.Defer:
		return c.checkDefer(e)
	case *hir.AllocatorLet:
		var got *types.Type
		var ok bool
		if c.isArenaCreation(e.Value) {
			got, ok = c.checkArenaCreation(e.Value, nil)
		} else {
			got, ok = c.check(e.Value, nil)
		}
		if ok && !holdsAllocator(got) {
			c.errorf(e.Value, "allocator binding '%s' must be initialized with an allocator, got %s", e.Name, got)
			got, ok = c.reg.Error, false
		}
		// The name binds even where the value is in error, so a later read
		// hands the error type on instead of reporting an unknown name.
		binding := &Binding{Name: e.Name.Name, Type: got, Decl: e, Mut: false, Module: c.module, Shape: nil}
		c.bind(e, binding)
		if ok {
			c.info.AllocatorLets[e] = binding
		}
		return c.reg.Void, true
	default:
		panic(base.Errorf("cannot check %T", e))
	}
}

// Report whether an expression is written like the creation of an arena, which
// is `Arena()` or `@a.arena()`.
//
// A `let` asks this about its initializer before it checks it. Nothing is
// reported and nothing is recorded: the type name is only looked up, so a name
// that does not exist is reported once, by the check that follows.
//
// Another type may have a method `arena` of its own. Its call is written the
// same way, and checkArenaCreation types it like any other call.
func (c *Checker) isArenaCreation(e hir.Expr) bool {
	if call, isCall := e.(*hir.Call); isCall {
		access, isAccess := call.Callee.(*hir.FieldAccess)
		return isAccess && access.Name.Name == "arena"
	}
	construct, isConstruct := e.(*hir.Construct)
	if !isConstruct {
		return false
	}
	named, isNamed := construct.Type.(*hir.NamedType)
	if !isNamed || len(named.TypeArgs) > 0 {
		return false
	}
	b, bound := c.scope.lookup(named.Name)
	if !bound {
		return false
	}
	_, isArena := b.Type.Kind.(types.AllocatorType)
	return isArena
}

// Type an `Arena()` or an `@a.arena()` that is the whole initializer of a `let`.
//
// This is the one place where an arena may be created, so every arena has a
// name. An `Arena()` lives as long as the block of its `let`, and a sub-arena
// as long as its parent:
//
//	let @a = Arena()        -- typed here
//	let @sub = @a.arena()   -- typed here
//	fill(Arena())           -- an error, reported by checkConstruct
//	fill(@a.arena())        -- an error, reported by checkExpr
//
// The general check reports every arena creation it meets, so this one does not
// go through it. What the general check does is done here by hand: the type and
// the creation are recorded, every argument is checked, and the arena is
// wrapped into the union that the `let` declares, if any.
//
// Whether the name may hold an arena is for each kind of `let` to say.
func (c *Checker) checkArenaCreation(value hir.Expr, hint *types.Type) (*types.Type, bool) {
	var t *types.Type
	var ok bool
	switch e := value.(type) {
	case *hir.Call:
		t, ok = c.checkCall(e)
	case *hir.Construct:
		t, ok = c.resolveType(e.Type)
		if len(e.Args) != 0 {
			c.errorf(e, "expected 0 arguments, got %d", len(e.Args))
		}
		for _, a := range e.Args {
			_, _ = c.check(a.Value, nil)
		}
		c.info.Constructs[e] = &CheckedConstruct{Form: ConstructArena, Args: nil, Eval: nil}
	default:
		panic(base.Errorf("an arena creation is a call or a construction, got %T", value))
	}
	c.info.Types[value] = t
	if !ok {
		return t, false
	}
	if hint != nil {
		return c.resolveUnionAutoWrap(value, t, hint), true
	}
	return t, true
}

// checkLet types `let x = v` against the declared type, if any, and holds the
// binding to the rules a name must satisfy: an allocator is @-bound, and a
// nocopy value has exactly one owner.
//
// A let is a statement, so its own type is void however the initializer turned
// out. The name binds either way, so that every later read hands the error
// type on instead of reporting an unknown name.
func (c *Checker) checkLet(e *hir.Let) (*types.Type, bool) {
	want, wantOK := c.resolveOptType(e.Type)
	var got *types.Type
	var ok bool
	if c.isArenaCreation(e.Value) {
		got, ok = c.checkArenaCreation(e.Value, want)
	} else {
		got, ok = c.check(e.Value, want)
	}
	// A written annotation is the binding's type even where the value is in
	// error, so every later read of the name sees what the author declared and
	// is held to it. Without one the value's type binds. An annotation stands
	// as far as it could be read, with the error type where a name did not
	// resolve, so `let f fun(Int) Nope = ...` still binds a function of one
	// parameter, and the initializer is held to everything written around the
	// slot that could not be read.
	if want != nil {
		if ok && !c.isAssignable(want, got) {
			c.reportTypeMismatch(e.Value, "type mismatch", want, got)
		}
		got = want
	}
	ok = ok && wantOK
	if ok && holdsAllocator(got) {
		c.errorf(e, "allocators must be bound to an @-identifier (e.g. `let @%s = ...`)", e.Name)
		ok = false
	}
	if ok && !c.checkNocopy(e.Value) {
		ok = false
	}
	binding := &Binding{Name: e.Name.Name, Type: got, Decl: e, Mut: e.Mut, Module: c.module, Shape: nil}
	c.bind(e, binding)
	if !ok {
		return c.reg.Void, true
	}
	c.info.Lets[e] = binding
	if isNever(got) {
		// The initializer diverges, so the binding never happens and neither
		// does anything written after it.
		return got, true
	}
	return c.reg.Void, true
}

// checkAssign types `place = v` and the compound `place op= v`. Both are
// statements, so the result is void whatever the operands turned out to be. A
// compound assignment holds the value to the place's type like a plain one
// does, and adds the operator's own domain, which the place names because the
// operator applies to it.
func (c *Checker) checkAssign(e *hir.Assign) (*types.Type, bool) {
	place, placeOK := c.check(e.Place, nil)
	// The value is a separate expression whose own errors have nothing to do
	// with the place, so it is checked whatever the place turned out to be. It
	// is still checked against the place, so a value that takes its type from
	// the place (an empty slice's element type) takes as much of it as could
	// be read.
	got, ok := c.check(e.Value, place)
	if placeOK && e.Op != "" {
		c.checkOperandDomain(e.Op, e.Place, place)
	}
	if placeOK && ok {
		// A place of type never is already a reported error, and a second
		// message about the value adds nothing. A real place never has
		// type never.
		if !isNever(place) && !c.isAssignable(place, got) {
			c.reportTypeMismatch(e.Value, "type mismatch", place, got)
		}
		c.checkNocopy(e.Value)
	}
	// Mutability comes from the binding the place names, not from its type, so
	// it is checked even where the place has no type.
	c.checkPlace(e.Place)
	return c.reg.Void, true
}

// checkBlock types the statements of a block in order, after hoisting the
// block's declarations. The block's type is its last expression's type
// (hinted by the context), void when empty.
//
// check is its only caller, so every block is typed through the one place the
// union auto-wrap lives: an empty block has no last expression to carry a wrap,
// so the block node carries it instead. Anything that owns a block hands it to
// check, which is also where the block's scope opens: a body is a scope inside
// everything its header binds, so a fun body may shadow a parameter, a match
// arm's body its binding, and a for-in body its element.
func (c *Checker) checkBlock(b *hir.Block, hint *types.Type) (*types.Type, bool) {
	c.declareLocals(b)
	t := c.reg.Void
	ok := true
	diverged := false
	for i, e := range b.Exprs {
		// Everything behind an expression that never produces a value is dead
		// code. Only the first statement past the divergence is blamed: the
		// rest is dead for the same reason and saying so again adds nothing.
		if diverged {
			c.errorf(e, "unreachable code")
			diverged = false
		}
		if i == len(b.Exprs)-1 {
			t, ok = c.check(e, hint)
			continue
		}
		// Statements are independent, so an error in one does not stop the
		// block. What follows it is checked and reported on its own.
		got, stmtOK := c.check(e, nil)
		if !stmtOK {
			continue
		}
		diverged = isNever(got)
		c.checkUnusedResult(e, got)
	}
	c.info.Types[b] = t
	return t, ok
}

// Report a statement whose value nothing reads.
//
// Only the block's last expression is its result, so every earlier one that
// is not void throws its value away. `_ = f()` is how a program says the
// throw-away is deliberate. A declaration is exempt: it stands in the
// statement list to declare a name, and the type it carries is the declared
// thing, not a produced value.
func (c *Checker) checkUnusedResult(e hir.Expr, got *types.Type) {
	if isVoid(got) || isNever(got) {
		return
	}
	if _, isDecl := e.(*hir.DeclStmt); isDecl {
		return
	}
	c.errorf(e, "expression result of type %s is unused, assign to _ to discard", got)
}

// Check the body of a loop, which yields nothing.
//
// The type of a loop does not depend on the type of its body, so an error
// inside the body does not change it. Nothing reads what the body's last expression
// produces either, so a value there is held to void exactly as an else-less
// if's branch is, and `_ =` is how a program says the throw-away is
// deliberate.
func (c *Checker) checkLoopBody(loop hir.Expr, body *hir.Block) {
	t, ok := c.check(body, nil)
	if ok && !isVoid(t) && !isNever(t) {
		c.errorf(loop, "loop body type mismatch: expected void, got %s", t)
	}
}

// hasBreak reports whether a `break` leaves the loop.
func hasBreak(loop *hir.Loop) bool {
	found := false
	hir.Walk(loop.Body, func(n hir.Node) bool {
		if b, isBreak := n.(*hir.Break); isBreak && b.Target == loop {
			found = true
		}
		return !found
	})
	return found
}

// declareLocals runs the module-level declaration phases over the
// declarations of one block, so their order inside the block does not
// matter. They bind into the current scope and vanish with it. Local fun
// bodies are checked eagerly, before the statement walk, so the block's
// let bindings do not exist yet from their point of view.
//
// Inside a generic function's body only concrete local declarations are
// supported: one that declares its own type params, or whose declared types
// mention an enclosing type param (a local struct with a T field has a
// different layout per instance), would need one identity per instance,
// which the check-once model deliberately avoids. A concrete declaration is
// checked once here like any declaration. MIR lowering declares and lowers its
// funs per instance, so a body mentioning T (through a call or an intrinsic)
// still resolves under each instance's substitution.
func (c *Checker) declareLocals(b *hir.Block) {
	var decls []hir.Decl
	for _, e := range b.Exprs {
		if ds, ok := e.(*hir.DeclStmt); ok {
			decls = append(decls, ds.Decl)
		}
	}
	c.declareDecls(decls)
}

// generalizeLocal makes a local struct or union that mentions the enclosing
// generic function's type params generic over exactly those params.
//
// `fun wrap<T>(v T) Int { struct W { inner T } ... }` needs one W per
// instantiation, because W's layout differs per T. Registering W as generic
// over T gives it that: the bare `W` inside the body means `W<T>`, which
// interns back to the base type, so every per-instance substitution creates
// (and interns) the concrete `W<Int>` through the ordinary machinery.
//
// Reports false when the type reaches no enclosing param, which leaves the
// caller's own rule to apply.
func (c *Checker) generalizeLocal(t *types.Type) bool {
	var over []*types.Type
	for _, params := range c.genericParams {
		for _, p := range params {
			if c.reg.MentionsTypeParam(t, p) {
				over = append(over, p)
			}
		}
	}
	if len(over) == 0 {
		return false
	}
	c.reg.DeclareGeneric(t, over)
	return true
}

// declareDecls is declareLocals' worker, also the entry for a free-standing
// declaration statement (CheckExpr), which has no block to hoist it.
func (c *Checker) declareDecls(decls []hir.Decl) { //nolint:funlen,gocognit // linear per-kind rules
	if len(decls) == 0 {
		return
	}
	// The declarations already reported as unsupported, so the rule below,
	// which a declaration with its own type params also breaks, does not say
	// the same thing about one of them a second time.
	reported := map[hir.Decl]bool{}
	if c.genericFun > 0 {
		for _, d := range decls {
			generic := false
			switch d := d.(type) {
			case *hir.Struct:
				generic = len(d.TypeParams) > 0
			case *hir.Union:
				generic = len(d.TypeParams) > 0
			case *hir.Shape:
				generic = len(d.TypeParams) > 0
			case *hir.Fun:
				generic = len(d.TypeParams) > 0
			}
			if generic {
				// One declaration the model cannot carry says nothing about
				// the others in the block, and each of them, and every body
				// among them, is still written here. The program does not
				// compile either way, so the declaration goes on through the
				// phases below like any other rather than stopping them.
				c.unsupported(d, "declarations inside generic functions")
				reported[d] = true
			}
		}
	}
	declared := c.declareTypes(decls)
	c.declaring = true
	c.reg.BeginTypeDecls()
	c.completeTypes(declared)
	c.checkFiniteSizes(declared)
	c.reg.EndTypeDecls()
	c.completeEnums(declared)
	c.declareSignatures(decls)
	c.declareEnumEq(declared)
	c.checkPendingConstraints(declared)
	c.declareValues(decls)
	c.checkDeclaredValues(declared)
	if c.genericFun > 0 {
		for _, d := range decls {
			if reported[d] {
				continue
			}
			mentions := false
			switch d := d.(type) {
			case *hir.Struct:
				b, ok := c.scope.lookup(d.Name.Name)
				mentions = ok && c.reg.ContainsTypeParam(b.Type) && !c.generalizeLocal(b.Type)
			case *hir.Union:
				b, ok := c.scope.lookup(d.Name.Name)
				mentions = ok && c.reg.ContainsTypeParam(b.Type) && !c.generalizeLocal(b.Type)
			case *hir.Shape:
				// ContainsTypeParam reports true for every shape kind, so a
				// local shape is unsupported inside a generic body whatever
				// it mentions.
				b, ok := c.scope.lookup(d.Name.Name)
				mentions = ok && c.reg.ContainsTypeParam(b.Type)
			case *hir.Enum:
				// The backing is integer by completion's rules, so only the
				// associated-data fields can reach an enclosing param.
				b, ok := c.scope.lookup(d.Name.Name)
				if ok {
					et := base.Cast[types.EnumType](b.Type.Kind)
					mentions = et.Assoc != nil && c.reg.ContainsTypeParam(et.Assoc)
				}
			case *hir.Fun:
				// A local fun's signature may name the enclosing params. It
				// has no identity of its own, and MIR lowering declares and
				// lowers one copy per instance of the enclosing function.
			}
			if mentions {
				c.unsupported(d, "declarations inside generic functions")
			}
		}
	}
	for _, d := range decls {
		if fun, ok := d.(*hir.Fun); ok && fun.Body != nil {
			c.checkFunBody(fun)
		}
	}
}

// checkDefer types a defer statement: a void body in its own scope. The body
// is duplicated at every exit of its enclosing scope during MIR lowering, so
// it must not transfer control out of the defer. At a synthesized exit there
// is no surrounding loop or return target for it to mean.
func (c *Checker) checkDefer(e *hir.Defer) (*types.Type, bool) {
	transfers := isDeferTransferringControl(e.Body, map[hir.Expr]bool{})
	if transfers {
		c.errorf(e, "defer block cannot transfer control: no return, break, continue, or try")
	}
	t, ok := c.check(e.Body, nil)
	// What the body yields only matters where the body may run to its end. The
	// statement that leaves is what has to change first, and it is reported.
	if ok && !transfers && !isVoid(t) && !isNever(t) {
		c.errorf(e, "defer block must not yield a value, got %s", t)
	}
	return c.reg.Void, true
}

// Reports whether the subtree transfers control out of a defer body.
// `return` always does, and so does an else-less `try` (its failure path is a
// return). A `break` or `continue` does unless the loop it names is one of
// the loops inside the defer, which is what inner collects on the way down.
// Nested functions are their own control scope.
func isDeferTransferringControl(e hir.Expr, inner map[hir.Expr]bool) bool {
	switch e := e.(type) {
	case *hir.Return:
		return true
	case *hir.Try:
		if e.Else == nil {
			return true
		}
	case *hir.Break:
		return !inner[e.Target]
	case *hir.Continue:
		return !inner[e.Target]
	case *hir.DeclStmt, *hir.Closure:
		return false
	case *hir.Loop:
		inner[e] = true
	case *hir.ForIn:
		inner[e] = true
	}
	found := false
	visitChildExprs(e, func(child hir.Expr) {
		if !found && isDeferTransferringControl(child, inner) {
			found = true
		}
	})
	return found
}

// visitChildExprs invokes fn on every hir.Expr reachable from e without
// crossing another Expr (fn owns the recursion into the child's subtree).
func visitChildExprs(e hir.Expr, fn func(hir.Expr)) {
	hir.Walk(e, func(n hir.Node) bool {
		child, isExpr := n.(hir.Expr)
		if !isExpr || child == e {
			return true
		}
		fn(child)
		return false
	})
}

func (c *Checker) checkIf(e *hir.If, hint *types.Type) (*types.Type, bool) {
	cond, ok := c.check(e.Cond, c.reg.Bool)
	if ok && !c.isAssignable(c.reg.Bool, cond) {
		c.errorf(e.Cond, "type mismatch: expected Bool, got %s", cond)
	}
	if e.Else == nil {
		// Nothing produces a value when the condition is false, so an else-less
		// `if` is void whatever its branch holds, and the branch has no context
		// type to meet. A union the context wants wraps the `if` itself.
		then, thenOK := c.check(e.Then, nil)
		if thenOK && !isVoid(then) && !isNever(then) {
			c.errorf(e, "if branch type mismatch: expected void, got %s", then)
		}
		return c.reg.Void, true
	}
	then, thenOK := c.check(e.Then, hint)
	els, elseOK := c.check(e.Else, hint)
	if !thenOK || !elseOK {
		return c.reg.Error, false
	}
	if hint != nil && isError(hint) {
		// Both branches were written for a type that does not exist, reported
		// where it was written. It is what they would have met in (a union
		// takes a variant from either side), so there is no meeting point.
		return c.reg.Error, false
	}
	return c.unifyBranches(e, then, els)
}

// unifyBranches joins the types of two branches. A never branch takes the
// other side's type, otherwise the two must agree.
func (c *Checker) unifyBranches(at hir.Node, a *types.Type, b *types.Type) (*types.Type, bool) {
	switch {
	case isNever(a):
		return b, true
	case isNever(b):
		return a, true
	case c.isAssignable(a, b):
		return a, true
	case c.isAssignable(b, a):
		return b, true
	default:
		c.reportTypeMismatch(at, "branch type mismatch", a, b)
		return c.reg.Error, false
	}
}

func (c *Checker) checkIdent(e *hir.Ident) (*types.Type, bool) { //nolint:funlen // one case per binding kind
	if e.Name == "_" {
		c.errorf(e, "_ can only be used as the left-hand side of an assignment")
		return c.reg.Error, false
	}
	b, crossedFun, ok := c.scope.lookupCrossing(e.Name)
	if !ok {
		c.errorf(e, "unknown identifier: %s", e.Name)
		return c.reg.Error, false
	}
	if crossedFun && isLocalBinding(b) {
		c.errorf(e, "cannot reference %q from outer scope", e.Name)
		return c.reg.Error, false
	}
	// Which declaration a name resolves to is settled here and read elsewhere:
	// the mutability rules, the const-ness rules and MIR lowering all look the
	// name up rather than re-resolve it. It is recorded before any rule below
	// stands down, so a name whose declaration is in error is still a name that
	// resolved.
	c.info.Bindings[e] = b
	if isError(b.Type) {
		// The declaration this name resolves to has an error of its own,
		// reported where it was written. Reading it hands that same type on,
		// the name the declaration wrote included, so `&x` on `let x Nope`
		// reads `&Nope` exactly as a written `&Nope` does.
		return b.Type, false
	}
	// A type names no value, `void` excepted: it is its own only one. A struct
	// is compared against Void because that is how `void` arrives: a built-in
	// still needs somewhere to be declared, so the prelude writes the
	// placeholder `pub struct Void_ {}` and declareStruct binds the name to the
	// built-in type.
	switch b.Decl.(type) {
	case *hir.Struct, *hir.Union, *hir.Enum, *hir.Shape:
		if b.Type != c.reg.Void {
			c.errorf(e, "%s is a type, not a value", e.Name)
			return c.reg.Error, false
		}
	case *hir.TypeParam:
		if !types.IsValue(b.Type) {
			c.errorf(e, "%s is a type, not a value", e.Name)
			return c.reg.Error, false
		}
		// A value parameter is the constant an instance was made with, so it
		// is readable only where it is one of the function's own params. A
		// method whose signature never mentions the owner has no instance to
		// take it from.
		if !c.areParamsInScope([]*types.Type{b.Type}) {
			c.errorf(e, "%s belongs to %s, but this method has no %s parameter to read it from: add `d &%s`",
				e.Name, c.selfBinding.Name, c.selfBinding.Name, c.selfBinding.Name)
			return c.reg.Error, false
		}
		value := base.Cast[types.TypeParamType](b.Type.Kind).Value
		return value, !isError(value)
	}
	if fun, isFun := b.Decl.(*hir.Fun); isFun {
		c.demandPreludeBody(fun)
	}
	if variant, isVariant := b.Decl.(*hir.EnumVariant); isVariant {
		et := base.Cast[types.EnumType](b.Type.Kind)
		c.info.EnumVariantRefs[e] = EnumVariantRef{Enum: b.Type, Variant: et.VariantIndex(variant.Name.Name)}
	}
	if fun, isFun := b.Decl.(*hir.Fun); isFun && c.isGenericFun(fun) && !e.Callee {
		// A generic function's value type would carry unresolved type params,
		// unless the reference spells every one of them out.
		sig, spelled, sigOK := c.resolveGenericFunValue(e, e.TypeArgs, fun)
		if !spelled {
			return c.unsupported(e, "generic functions as values")
		}
		if !sigOK {
			return c.reg.Error, false
		}
		return sig, true
	}
	if c.isGenericFun(b.Decl) && !e.Callee {
		return c.unsupported(e, "generic functions as values")
	}
	if fun, isFun := b.Decl.(*hir.Fun); isFun && !e.Callee &&
		fun.Builtin && fun.Owner.Name == "" && fun.Name.Name == "panic" {
		// Surface panic weaves the call site's location into the call. As a
		// value there would be no site to render it from.
		return c.unsupported(e, "panic as a value")
	}
	return b.Type, true
}

// findMemberOf resolves a namespaced member (`I8.min_value`, `Str.len`) of a
// type binding. Members register under the owner's type, so the lookup goes
// through the binding's type rather than its name: a symbol import may bind
// the type under another local name (`use Pt = a.Point`), and two modules may
// declare types of the same name.
func (c *Checker) findMemberOf(owner *Binding, name string) (*Binding, bool) {
	b, ok := c.info.Members[owner.Type][name]
	return b, ok
}

// findTypeRefBinding reports whether the expression names a type (rather than
// producing a value) and returns the type's binding: a bare name a type
// declaration bound, or a module member that resolved to one.
func (c *Checker) findTypeRefBinding(e hir.Expr) (*Binding, bool) {
	var b *Binding
	switch e := e.(type) {
	case *hir.Ident:
		mb, ok := c.info.Bindings[e]
		if !ok {
			return nil, false
		}
		b = mb
	case *hir.FieldAccess:
		mb, ok := c.info.FieldMembers[e]
		if !ok {
			return nil, false
		}
		b = mb
	default:
		return nil, false
	}
	switch b.Decl.(type) {
	case *hir.Struct, *hir.Union, *hir.Enum, *hir.Shape, *hir.TypeParam:
		return b, true
	default:
		return nil, false
	}
}

// FieldAccessKind names one of the forms `x.y` can take.
type FieldAccessKind int

const (
	// FieldAccessField reads a struct field, Index positions it.
	FieldAccessField FieldAccessKind = iota
	// FieldAccessEnumData reads an enum value's associated data, Index
	// positions the field in the family's assoc struct.
	FieldAccessEnumData
	// FieldAccessLen reads an array's or a slice's length.
	FieldAccessLen
	// FieldAccessMember names a namespaced member: a method value, a module
	// export, a namespaced constant, or a member through a shape constraint.
	// Info.FieldMembers holds which one.
	FieldAccessMember
	// FieldAccessVariant names an enum variant through its type
	// (`mod.Color.red`). Info.EnumVariantRefs holds which one.
	FieldAccessVariant
	// FieldAccessSubArena is the callee of `@a.arena()`.
	FieldAccessSubArena
)

// CheckedFieldAccess is the checker's verdict on one field access: the form it
// took and, where the form has one, the field's index. Index is -1 otherwise.
type CheckedFieldAccess struct {
	Kind  FieldAccessKind
	Index int
}

func (c *Checker) checkFieldAccess(e *hir.FieldAccess) (*types.Type, bool) { //nolint:funlen,gocyclo // per subject kind
	// A member through the type's own name (`Color.red`, `Str.len` as a
	// value, `T.zero`): the subject names a type rather than producing a
	// value, so it resolves here instead of being checked as an expression.
	if b, isTypeName := c.resolveTypeNameSubject(e.Subject); isTypeName {
		if _, isParam := b.Type.Kind.(types.TypeParamType); isParam {
			// A static member through the param's shape constraint (`T.zero`).
			member, memberOK := c.findShapeMemberBinding(b.Type, e.Name.Name, e)
			if !memberOK {
				return c.reg.Error, false
			}
			c.shapeUses = append(c.shapeUses,
				ShapeUse{Self: b.Type, Sig: member.Type, Name: e.Name.Name, In: c.funDecl})
			c.info.FieldMembers[e] = member
			c.info.FieldAccesses[e] = CheckedFieldAccess{Kind: FieldAccessMember, Index: -1}
			return member.Type, true
		}
		return c.resolveTypeMember(e, b)
	}
	t, ok := c.check(e.Subject, nil)
	if !ok {
		return c.reg.Error, false
	}
	// A module qualifier resolves through the module's exports. The error
	// wording uses the module's spelled (possibly renamed) name.
	if mt, isModule := t.Kind.(types.ModuleType); isModule {
		spelled := mt.Name
		if ident, isIdent := e.Subject.(*hir.Ident); isIdent {
			spelled = ident.Name
		}
		b, exported := c.findModuleExport(mt.Name, e.Name.Name)
		if !exported {
			c.errorf(e, "symbol not defined in %s: %s", spelled, e.Name)
			return c.reg.Error, false
		}
		if !c.isExportVisible(mt.Name, e.Name.Name, b, c.module) {
			c.errorf(e, "%s::%s is not public", spelled, e.Name)
			return c.reg.Error, false
		}
		return c.resolveMemberRef(e, b)
	}
	// A qualified type reference (`mod.Foo.origin`, `mod.Color.red`): the
	// subject resolved to a type, so the access is a namespaced member or an
	// enum variant, exactly like the bare type-name form above.
	if owner, isTypeRef := c.findTypeRefBinding(e.Subject); isTypeRef {
		return c.resolveTypeMember(e, owner)
	}
	// Auto-deref: one level of reference is looked through, `p.x` works on
	// `p &Point`.
	if ref, isRef := t.Kind.(types.RefType); isRef {
		t = ref.Elem
	}
	// Arrays and slices have exactly one field, their length.
	switch t.Kind.(type) {
	case types.ArrayType, types.SliceType:
		if e.Name.Name == "len" {
			intT, _ := c.reg.Builtin("Int")
			c.info.FieldAccesses[e] = CheckedFieldAccess{Kind: FieldAccessLen, Index: -1}
			return intT, true
		}
	}
	if st, isStruct := t.Kind.(types.StructType); isStruct {
		for i, f := range st.Fields {
			if f.Name == e.Name.Name {
				if mod := c.findStructModule(t); !f.Pub && c.isForeignModule(mod) {
					c.errorAt(e.Name.Span, "field %s.%s.%s is not public", mod, st.Name, f.Name)
					return c.reg.Error, false
				}
				c.info.FieldAccesses[e] = CheckedFieldAccess{Kind: FieldAccessField, Index: i}
				// The field is read where the value lives, which needs a
				// place. A field of unknown type was reported at the
				// declaration, so reading the field hands the error type on.
				return f.Type, c.checkNocopyTemporary(e.Subject) && !isError(f.Type)
			}
		}
	}
	// An enum value's generated members (debug_name, tag) and associated-data
	// fields resolve through the synthesized assoc struct.
	if et, isEnum := t.Kind.(types.EnumType); isEnum && et.Assoc != nil {
		for i, f := range base.Cast[types.StructType](et.Assoc.Kind).Fields {
			if f.Name == e.Name.Name {
				c.info.FieldAccesses[e] = CheckedFieldAccess{Kind: FieldAccessEnumData, Index: i}
				return f.Type, !isError(f.Type)
			}
		}
	}
	// A sub-arena has no declaration to find, because no function may return an
	// allocator.
	if _, isArena := t.Kind.(types.AllocatorType); isArena && e.Name.Name == "arena" {
		if !e.Callee {
			c.errorf(e, "`arena` cannot be used as a value: write `let @name = @a.arena()`")
			return c.reg.Error, false
		}
		if got := c.info.Types[e.Subject]; got != t {
			// Like every arena method, this one takes the arena and no reference
			// to it.
			c.reportTypeMismatch(e.Subject, "type mismatch", t, got)
			return c.reg.Error, false
		}
		c.info.FieldAccesses[e] = CheckedFieldAccess{Kind: FieldAccessSubArena, Index: -1}
		return c.reg.Fun(types.FunType{
			Params: nil, Return: t, Sync: false, Unsafe: false,
			NoescapeParams: nil, NostoreParams: nil, NoescapeReturn: false, NostoreReturn: false,
		}, e.Origin()), true
	}
	// A member function or constant of the receiver's type (`s.len()` on
	// Str finds `fun Str.len`).
	if b, declared := c.info.FindMember(c.reg, t, e.Name.Name); declared {
		if !c.checkMemberVisible(e.Name.Span, t, b) {
			return c.reg.Error, false
		}
		if c.isGenericFun(b.Decl) && !e.Callee {
			return c.unsupported(e, "generic functions as values")
		}
		if isError(b.Type) {
			// The member's own declaration has an error reported where it
			// was written, and reading it hands the error type on.
			return c.reg.Error, false
		}
		if fun, isFun := b.Decl.(*hir.Fun); isFun {
			c.demandPreludeBody(fun)
		}
		c.info.FieldMembers[e] = b
		c.info.FieldAccesses[e] = CheckedFieldAccess{Kind: FieldAccessMember, Index: -1}
		return b.Type, true
	}
	if isOpenType(t) {
		// A member through the constraint of a type that is not concrete
		// yet: a type param (`t.first()`), or an associated type carrying a
		// constraint of its own (`h.inner().get()`). An unconstrained type
		// comes here too, and findShapeMemberBinding reports that it has no
		// constraint to name a member through.
		member, found := c.findShapeMemberBinding(t, e.Name.Name, e)
		if !found {
			return c.reg.Error, false
		}
		c.shapeUses = append(c.shapeUses, ShapeUse{Self: t, Sig: member.Type, Name: e.Name.Name, In: c.funDecl})
		c.info.FieldMembers[e] = member
		c.info.FieldAccesses[e] = CheckedFieldAccess{Kind: FieldAccessMember, Index: -1}
		return member.Type, true
	}
	if isError(t) {
		// The subject's type is unknown, reported where it was written, and
		// there is no member set left to look the name up in. A type that
		// merely CARRIES an unknown part still has one: which members
		// `Refs<Nope>` has is settled by the declaration of Refs.
		return c.reg.Error, false
	}
	c.errorf(e, "unknown field or member: %s on %s", e.Name, t)
	return c.reg.Error, false
}

// resolveTypeNameSubject reports whether a field access's subject is a bare
// name that names a type (`Color` in `Color.red`, `T` in `T.zero`), and
// resolves it. The subject is recorded like any checked expression, so its
// name resolves once and everything downstream reads the record, but it is
// not checked as a value: a type name produces none, it holds members.
func (c *Checker) resolveTypeNameSubject(subject hir.Expr) (*Binding, bool) {
	ident, isIdent := subject.(*hir.Ident)
	if !isIdent {
		return nil, false
	}
	b, found := c.scope.lookup(ident.Name)
	if !found {
		return nil, false
	}
	switch b.Decl.(type) {
	case *hir.Struct, *hir.Union, *hir.Enum, *hir.Shape, *hir.TypeParam:
	default:
		return nil, false
	}
	c.info.Bindings[ident] = b
	// The name with its arguments is the instance (`List<Int>.new(..)`),
	// which is what fixes the owner's parameters for a member reached through
	// it. Arguments left out leave the base type, whose members are the same.
	t := b.Type
	if len(ident.TypeArgs) > 0 {
		t, _ = c.resolveTypeBindingWithArgs(b, ident.TypeArgs, ident)
	}
	c.info.Types[ident] = t
	return b, true
}

// resolveTypeMember resolves `x.y` where x names a type: an enum variant
// reference, or a namespaced member (a method value, a constant).
func (c *Checker) resolveTypeMember(e *hir.FieldAccess, owner *Binding) (*types.Type, bool) {
	b, declared := c.findMemberOf(owner, e.Name.Name)
	if !declared {
		c.errorf(e, "unknown member: %s.%s", owner.Name, e.Name)
		return c.reg.Error, false
	}
	if !c.checkMemberVisible(e.Name.Span, nil, b) {
		return c.reg.Error, false
	}
	if variant, isVariant := b.Decl.(*hir.EnumVariant); isVariant {
		et := base.Cast[types.EnumType](b.Type.Kind)
		c.info.EnumVariantRefs[e] = EnumVariantRef{Enum: b.Type, Variant: et.VariantIndex(variant.Name.Name)}
		c.info.FieldAccesses[e] = CheckedFieldAccess{Kind: FieldAccessVariant, Index: -1}
		return b.Type, true
	}
	return c.resolveMemberRef(e, b)
}

// resolveMemberRef records a field access that resolved to a namespaced member
// (a method, a module export, a namespaced constant) and yields the member's
// type. A generic function is only a value when the reference spells out every
// type argument. A member whose own declaration is in error hands the error
// type on.
func (c *Checker) resolveMemberRef(e *hir.FieldAccess, b *Binding) (*types.Type, bool) {
	if isError(b.Type) {
		return c.reg.Error, false
	}
	if fun, isFun := b.Decl.(*hir.Fun); isFun {
		c.demandPreludeBody(fun)
	}
	if fun, isFun := b.Decl.(*hir.Fun); isFun && c.isGenericFun(fun) && !e.Callee {
		sig, spelled, ok := c.resolveGenericFunValue(e, e.TypeArgs, fun)
		if !spelled {
			return c.unsupported(e, "generic functions as values")
		}
		if !ok {
			return c.reg.Error, false
		}
		c.info.FieldMembers[e] = b
		c.info.FieldAccesses[e] = CheckedFieldAccess{Kind: FieldAccessMember, Index: -1}
		return sig, true
	}
	c.info.FieldMembers[e] = b
	c.info.FieldAccesses[e] = CheckedFieldAccess{Kind: FieldAccessMember, Index: -1}
	if _, isTypeRef := c.findTypeRefBinding(e); isTypeRef && len(e.TypeArgs) > 0 {
		// A qualified type with its arguments, `mod.List<Int>`, is the
		// instance, exactly as the bare name form is (resolveTypeNameSubject).
		t, _ := c.resolveTypeBindingWithArgs(b, e.TypeArgs, e)
		return t, true
	}
	return b.Type, true
}

// FindMember resolves a namespaced member of a receiver type (`fun Str.len`,
// `let I8.min_value`) through the member table. MIR lowering uses the same
// lookup to resolve a shape constraint's fun on each instantiation's
// concrete type.
//
// A subset of an open enum falls back to the members of its root: the family
// declares them once (`fun Err.hash(e Err) U64`) and every subset value is one
// of the family's values, so `IOErr.not_found.hash()` reaches the same
// declaration.
func (i *Info) FindMember(reg *types.Registry, t *types.Type, name string) (*Binding, bool) {
	owner, hasOwner := i.findMemberOwner(reg, t)
	if !hasOwner {
		return nil, false
	}
	if b, declared := i.Members[owner][name]; declared {
		return b, true
	}
	if enum, isEnum := owner.Kind.(types.EnumType); isEnum && enum.Root != nil {
		b, declared := i.Members[enum.Root][name]
		return b, declared
	}
	return nil, false
}

// findMemberOwner maps a value's type to the type its namespaced members are
// registered on.
//
// A generic instance leads to its base type, because a declaration's methods
// are declared once for every instance. Slices and raw pointers lead to the
// prelude placeholders they stand for (`fun Slice.iter(s []T)` serves every
// slice type). Every other type owns its own members.
func (i *Info) findMemberOwner(reg *types.Registry, t *types.Type) (*types.Type, bool) {
	switch k := t.Kind.(type) {
	case types.StructType, types.UnionType:
		if baseType, _, isInstance := reg.InstanceArgs(t); isInstance {
			return baseType, true
		}
		return t, true
	case types.EnumType, types.IntType, types.FloatType, types.BoolType, types.AllocatorType:
		return t, true
	case types.SliceType:
		return i.SliceOwner, i.SliceOwner != nil
	case types.PtrType:
		if k.Mut {
			return i.PtrMutOwner, i.PtrMutOwner != nil
		}
		return i.PtrOwner, i.PtrOwner != nil
	default:
		return nil, false
	}
}

// isGenericFun reports whether decl is a generic function: it declares type
// params, or a generic signature is registered for it (an ffi intrinsic, whose
// surface declaration binds its owner's param implicitly).
func (c *Checker) isGenericFun(decl hir.Node) bool {
	fun, isFun := decl.(*hir.Fun)
	return isFun && (len(fun.TypeParams) > 0 || len(c.info.FunTypeParams[fun]) > 0)
}

func (c *Checker) checkCall(e *hir.Call) (*types.Type, bool) {
	// Only in callee position may a name reference a generic function.
	// checkIdent and checkFieldAccess report one written anywhere else.
	callee, calleeOK := c.check(e.Callee, nil)
	sig, isFun := callee.Kind.(types.FunType)
	if !isFun {
		// Nothing callable, so there is no signature to hold the arguments to
		// and nothing more to say about the call itself. An argument is an
		// expression of its own all the same, written independently of
		// whatever the callee turned out to be, so each is checked against
		// the error type: what is wrong inside it is still reported, and nothing
		// is read off a parameter. A type argument between the angle brackets
		// is written here too, and either names a type or is reported.
		diverges := isNever(callee)
		if !diverges && calleeOK {
			c.errorf(e.Callee, "cannot call %s", callee)
		}
		for _, a := range findCalleeTypeArgs(e.Callee) {
			_, _ = c.resolveTypeArg(a)
		}
		for _, arg := range e.Args {
			_, _ = c.check(arg.Value, c.reg.Error)
		}
		if diverges {
			c.info.Calls[e] = &CheckedCall{Form: CallDiverges, Target: nil, Args: nil, Eval: nil, Demand: nil}
			return callee, true
		}
		return c.reg.Error, false
	}
	c.checkUnsafeCall(e, sig)
	fun, receiver, form := c.resolveCallee(e.Callee)
	if form == CallGeneric {
		t, ok := c.checkGenericCall(e, fun, receiver)
		if !ok {
			return c.reg.Error, false
		}
		return t, !isError(t)
	}
	if typeArgs := findCalleeTypeArgs(e.Callee); len(typeArgs) > 0 {
		c.errorf(e.Callee, "type argument count mismatch: expected 0, got %d", len(typeArgs))
		// The call's shape is wrong, so nothing here is held to anything. Each
		// type argument and each argument is written at the call all the same,
		// so each still reports what is wrong inside it.
		for _, a := range typeArgs {
			_, _ = c.resolveTypeArg(a)
		}
		for _, arg := range e.Args {
			_, _ = c.check(arg.Value, nil)
		}
		return c.reg.Error, false
	}
	args, ordered := c.orderArgs(e, fun, sig, receiver)
	if !ordered {
		// The call's shape is wrong, so no argument has a parameter to be
		// held to. Each is an expression of its own all the same, so each
		// still reports what is wrong inside it.
		for _, arg := range e.Args {
			_, _ = c.check(arg.Value, nil)
		}
		return c.reg.Error, false
	}
	c.info.Calls[e] = &CheckedCall{Form: form, Target: fun, Args: args, Eval: buildEvalOrder(args, e.Args), Demand: nil}
	c.checkCallArgs(args, sig.Params, receiver)
	// The call produces what the declaration returns, so an unknown return
	// type is this expression's error too, exactly as reading a field of
	// unknown type is. That is what keeps the error type from travelling on as
	// though it were a value.
	return sig.Return, !isError(sig.Return)
}

// checkUnsafeCall enforces that the `unsafe` keyword and the callee's
// `unsafe` declaration agree.
//
// The keyword is how a call site takes on the obligations an unsafe function
// puts on it, so an unsafe callee needs one and only an unsafe callee
// tolerates one. Writing it where nothing is unsafe would train readers to
// skip over it.
func (c *Checker) checkUnsafeCall(e *hir.Call, sig types.FunType) {
	if sig.Unsafe && !e.Unsafe {
		c.errorf(e, "calling unsafe function requires the unsafe keyword")
	}
	if e.Unsafe && !sig.Unsafe {
		c.errorf(e, "unsafe keyword can only be used on unsafe functions")
	}
}

// checkCallArgs holds each argument to the parameter it fills.
//
// A receiver is one of them: it fills the self parameter the way every other
// argument fills its own. Two things set it apart, and only two. It was
// checked already, as the subject the member was named on, so its type is
// read back rather than asked for. And a `&self` parameter borrows it, which
// no other parameter does for a plain value.
//
// An argument a generic call typed while it was inferring the type arguments
// is read back the same way, and its coercion to the substituted parameter
// applies after the fact.
func (c *Checker) checkCallArgs(args []hir.Expr, params []*types.Type, receiver hir.Expr) {
	for i, arg := range args {
		if arg == nil {
			continue // a defaulted parameter, filled during MIR lowering
		}
		want := params[i]
		got, typed := c.info.Types[arg]
		switch {
		case !typed:
			// An argument in error does not stop the ones after it. Each is a
			// separate expression and carries errors of its own.
			var argOK bool
			if got, argOK = c.check(arg, want); !argOK {
				continue
			}
		case arg != receiver:
			got = c.resolveUnionAutoWrap(arg, got, want)
		}
		fits := c.isAssignable(want, got)
		if arg == receiver && !fits && c.needsAutoRefReceiver(arg, got, want) {
			// The receiver is borrowed where it is, which needs a place.
			fits = true
			c.checkNocopyTemporary(arg)
		}
		if !fits {
			c.reportTypeMismatch(arg, "type mismatch", want, got)
		}
		// A ref parameter borrows what it is given and every other one takes
		// a copy, so the parameter is what says whether this is a copy at
		// all: a receiver's borrow is implicit and nowhere in its own type.
		if _, borrowed := want.Kind.(types.RefType); !borrowed {
			c.checkNocopy(arg)
		}
	}
}

// resolveCallee digs out what a call reaches: the function declaration a
// callee expression refers to, nil for an indirect call through a fun value;
// the expression that becomes the self argument of a method call through a
// value (`x.to_u8_wrapping()`); and the form the declaration is reached in.
//
// A member named through a type parameter's constraint is the shape's own
// declaration, a contract with no body and no signature of its own. Only the
// form tells it apart from the function it stands for, so the form is settled
// here, where the binding it came from is still in hand.
func (c *Checker) resolveCallee(callee hir.Expr) (fun *hir.Fun, receiver hir.Expr, form CallForm) {
	var b *Binding
	switch callee := callee.(type) {
	case *hir.Ident:
		b = c.info.Bindings[callee]
	case *hir.FieldAccess:
		if c.info.FieldAccesses[callee].Kind == FieldAccessSubArena {
			return nil, nil, CallSubArena
		}
		if member, ok := c.info.FieldMembers[callee]; ok {
			b = member
			receiver = callee.Subject
			// A module qualifier (`ffi.slice_ptr(s)`) and a qualified type
			// (`mod.Point.sum(p)`, a static call) are namespaces, not
			// receiver values.
			if _, isModule := c.info.Types[callee.Subject].Kind.(types.ModuleType); isModule {
				receiver = nil
			}
			if _, isTypeRef := c.findTypeRefBinding(callee.Subject); isTypeRef {
				receiver = nil
			}
		}
	}
	if b == nil {
		return nil, nil, CallIndirect
	}
	f, isFun := b.Decl.(*hir.Fun)
	if !isFun {
		return nil, nil, CallIndirect
	}
	switch {
	case b.Shape != nil:
		return f, receiver, CallShape
	case c.isGenericFun(f):
		return f, receiver, CallGeneric
	}
	return f, receiver, CallDirect
}

// orderArgs matches call arguments to parameters: the method receiver first
// (if any), then positional, then named, then defaults. A nil entry means the
// parameter takes its declared default. Returns false after reporting when the
// call's shape is wrong.
func (c *Checker) orderArgs(e *hir.Call, fun *hir.Fun, sig types.FunType, receiver hir.Expr) ([]hir.Expr, bool) {
	if fun == nil {
		// Indirect call: only positional arguments are possible.
		if len(e.Args) != len(sig.Params) {
			c.errorf(e, "expected %d arguments, got %d", len(sig.Params), len(e.Args))
			return nil, false
		}
		args := make([]hir.Expr, 0, len(e.Args))
		for _, a := range e.Args {
			if a.Name != "" {
				c.errorf(a.Value, "named arguments require a direct function call")
				return nil, false
			}
			args = append(args, a.Value)
		}
		return args, true
	}
	args := make([]hir.Expr, len(sig.Params))
	pos := 0
	if receiver != nil {
		if len(args) == 0 {
			c.errorf(e, "%s takes no self parameter", fun.Name)
			return nil, false
		}
		args[0] = receiver
		pos = 1
	}
	for _, a := range e.Args {
		if a.Name == "" {
			if pos >= len(args) {
				// The receiver is a parameter but never an argument, so it
				// has to come off the expected count for the two numbers to
				// be counting the same things.
				want := len(sig.Params)
				if receiver != nil {
					want--
				}
				c.errorf(e, "expected at most %d arguments, got %d", want, len(e.Args))
				return nil, false
			}
			args[pos] = a.Value
			pos++
			continue
		}
		idx := findParamIndex(fun, a.Name)
		if idx < 0 {
			c.errorf(a.Value, "unknown parameter: %s", a.Name)
			return nil, false
		}
		if args[idx] != nil {
			c.errorf(a.Value, "parameter %s given twice", a.Name)
			return nil, false
		}
		args[idx] = a.Value
	}
	for i, arg := range args {
		if arg == nil && fun.Params[i].Default == nil {
			c.errorf(e, "missing argument: %s", fun.Params[i].Name)
			return nil, false
		}
	}
	return args, true
}

// buildEvalOrder computes CheckedCall.Eval from the ordered arguments and the
// written argument list: the provided arguments' parameter indices in the
// order they evaluate, a receiver (ordered but not written) leading because
// it stands leftmost. nil when reading args in parameter order already
// evaluates them as written, which is the ordinary call without reordered
// named arguments.
func buildEvalOrder(args []hir.Expr, written []hir.Arg) []int {
	srcIdx := make(map[hir.Expr]int, len(written))
	for i, a := range written {
		srcIdx[a.Value] = i
	}
	inOrder, prev := true, -1
	for _, arg := range args {
		if idx, provided := srcIdx[arg]; provided {
			if idx < prev {
				inOrder = false
			}
			prev = idx
		}
	}
	if inOrder {
		return nil
	}
	paramOf := make(map[hir.Expr]int, len(args))
	eval := make([]int, 0, len(args))
	for i, arg := range args {
		if arg == nil {
			continue // a defaulted parameter evaluates with the call itself
		}
		paramOf[arg] = i
		if _, provided := srcIdx[arg]; !provided {
			eval = append(eval, i) // the method receiver
		}
	}
	for _, a := range written {
		eval = append(eval, paramOf[a.Value])
	}
	return eval
}

func findParamIndex(fun *hir.Fun, name string) int {
	for i, p := range fun.Params {
		if p.Name.Name == name {
			return i
		}
	}
	return -1
}

// checkConstruct types `Type(args)`. Number construction (`I8(-128)`) yields
// the number type, struct construction matches arguments to fields.
func (c *Checker) checkConstruct( //nolint:funlen,gocyclo // one case per constructed kind
	e *hir.Construct, hint *types.Type,
) (*types.Type, bool) {
	t, checked, ok := c.resolveConstructType(e, hint)
	if !ok && isError(t) {
		// The type being built is unknown, so there is no field to hold an
		// argument to.
		return t, false
	}
	// A type that could only be read in part still names its declaration, and
	// that is what says how many fields there are and what they are called.
	// `Cell<fun(Int) Nope>(1)` is a Cell of a function of one parameter, so
	// the construction is held to Cell as written.
	if isNever(t) {
		return t, true
	}
	switch k := t.Kind.(type) {
	case types.AllocatorType:
		// An arena is created by a `let`, which types an `Arena()` that is
		// its whole initializer itself (checkArenaCreation). One that arrives
		// here stands somewhere else.
		c.errorf(e, "an arena cannot be created without a name: write `let @name = Arena()`")
		return t, false
	case types.IntType, types.FloatType:
		// Rune carries an invariant a raw integer does not, that it is a
		// valid code point, so the prelude builds one through a named
		// function that establishes it.
		if k, isInt := t.Kind.(types.IntType); isInt && k.Name == "Rune" && !isInPrelude(e) {
			c.errorf(e, "Rune cannot be constructed directly; use Rune.from_u32_lossy() instead")
			return t, true
		}
		if len(e.Args) != 1 {
			c.errorf(e, "expected 1 argument, got %d", len(e.Args))
			return t, true
		}
		c.info.Constructs[e] = &CheckedConstruct{
			Form: ConstructNumber, Args: []hir.Expr{e.Args[0].Value}, Eval: nil,
		}
		got, argOK := c.check(e.Args[0].Value, t)
		if argOK && !c.isAssignable(t, got) && !isPreludeRuneConversion(e, t, got) {
			// Naming a number type does not convert to it, and saying only
			// that the types differ leaves the reader looking for a cast that
			// does not exist.
			wantText, gotText := c.contrast(t, got)
			c.errorf(e.Args[0].Value, "cannot use %s as %s; use conversion methods instead",
				gotText, wantText)
		}
		return t, true
	case types.StructType:
		// A built-in whose fields codegen owns has no meaningful constructor.
		// The prelude builds one through a named function that establishes
		// the invariants (Str's utf8 validity).
		if d, isStruct := c.typeDecls[c.resolveBaseType(t)].(*hir.Struct); isStruct &&
			d.Builtin && d.Name.Name == "Str" && !isInPrelude(e) {
			c.errorf(e, "Str cannot be constructed directly; use Str.from_utf8_lossy() instead")
			return t, true
		}
		// Construction fills every field, so from outside the declaring
		// module it requires every field to be public.
		if mod := c.findStructModule(t); c.isForeignModule(mod) {
			for _, f := range k.Fields {
				if !f.Pub {
					c.errorf(e, "cannot construct %s.%s from outside its module: field %s is not public",
						mod, k.Name, f.Name)
					return t, true
				}
			}
		}
		// More arguments than fields is the one shortfall with no field to
		// blame, so it is the one that stays a count.
		if len(e.Args) > len(k.Fields) {
			c.errorf(e, "expected %d arguments, got %d", len(k.Fields), len(e.Args))
			return t, true
		}
		// Which field an argument fills follows from the form of the call, so
		// it is settled before any type checking. That ordering is what lets
		// an unfilled field name itself rather than surface as a count.
		args := make([]hir.Expr, len(k.Fields))
		for i, a := range e.Args {
			idx := i
			if a.Name != "" {
				idx = findFieldIndex(k, a.Name)
				if idx < 0 {
					c.errorf(a.Value, "unknown field: %s", a.Name)
					continue
				}
			}
			if args[idx] != nil {
				c.errorf(a.Value, "field %s given twice", k.Fields[idx].Name)
				continue
			}
			args[idx] = a.Value
		}
		for i, arg := range args {
			if arg == nil {
				// A construction missing a field has no type to hand on, and
				// blaming what reads it would bury this.
				c.errorf(e, "missing argument for field: %s", k.Fields[i].Name)
				return c.reg.Error, false
			}
		}
		for i, arg := range args {
			want := k.Fields[i].Type
			// An argument inference already checked keeps that type, with the
			// field's coercion applied after the fact, the way a generic call
			// treats the arguments it inferred from.
			got, pre := checked[arg]
			if pre {
				got = c.resolveUnionAutoWrap(arg, got, want)
			} else {
				var argOK bool
				got, argOK = c.check(arg, want)
				if !argOK {
					continue
				}
			}
			if !c.isAssignable(want, got) {
				c.reportTypeMismatch(arg, "type mismatch", want, got)
			}
			c.checkNocopy(arg)
		}
		c.info.Constructs[e] = &CheckedConstruct{Form: ConstructStruct, Args: args, Eval: buildEvalOrder(args, e.Args)}
		return t, true
	case types.UnionType:
		if len(e.Args) != 1 {
			c.errorf(e, "union constructor takes exactly 1 argument, got %d", len(e.Args))
			return t, true
		}
		if e.Args[0].Name != "" {
			// A union variant has no name, so there is nothing to match a name to.
			c.errorf(e, "named arguments are only supported when constructing a struct")
			return t, true
		}
		// Checking with the union as hint runs the auto-wrap above, so a
		// variant-typed argument comes back as the union already.
		arg := e.Args[0].Value
		got, pre := checked[arg]
		if !pre {
			var argOK bool
			got, argOK = c.check(arg, t)
			if !argOK {
				return c.reg.Error, false
			}
		} else {
			got = c.resolveUnionAutoWrap(arg, got, t)
		}
		if got != t && !isNever(got) {
			c.errorf(arg, "type %s is not a variant of %s", got, t)
		}
		c.checkNocopy(arg)
		c.info.Constructs[e] = &CheckedConstruct{Form: ConstructUnion, Args: []hir.Expr{arg}, Eval: nil}
		return t, true
	default:
		// Only a struct, a union, a number, or an arena is built by calling
		// its name. Every other type name in call position is a mistake.
		c.errorf(e.Type, "not a struct or union: %s", t)
		return c.reg.Error, false
	}
}

// isPreludeRuneConversion allows `Rune(x)` to take any integer of the same
// width, but only inside the prelude.
//
// The prelude's utf8 decoder assembles a code point with U32 arithmetic and
// hands the result to Rune(). Everywhere else a conversion between integer
// types must be spelled with a conversion method.
func isPreludeRuneConversion(at hir.Node, want *types.Type, got *types.Type) bool {
	wantInt, wantIsInt := want.Kind.(types.IntType)
	gotInt, gotIsInt := got.Kind.(types.IntType)
	if !wantIsInt || !gotIsInt {
		return false
	}
	return wantInt.Name == "Rune" && wantInt.Bits == gotInt.Bits && isInPrelude(at)
}

// isInPrelude reports whether a node came from one of the two prelude sources.
func isInPrelude(n hir.Node) bool {
	src := n.Span().Source
	return src != nil && src.Prelude != base.NotPrelude
}

// resolveConstructType resolves the type a construction names, inferring type
// arguments a bare generic mention leaves out.
//
// `SliceIter(s, 0)` on `struct SliceIter<T> { data []T pos Int }` takes T
// from s, and `Option(42)` takes Option's T from 42. A spelled-out mention
// (`SliceIter<Int>(s, 0)`) resolves like any other type expression.
//
// The owner's own name inside its methods infers too, unlike in type
// position where it means the self type. `fun Box.map<U>(b Box, f fun(T) U)
// Box<U> { Box(f(b.v)) }` builds a `Box<U>`, not another `Box<T>`.
//
// An argument that pins nothing leaves the type argument to the context.
// `Option(None())` fixes nothing about what the Option holds, so it becomes
// the `?Int` the surrounding function returns.
//
// The argument types it worked out on the way come back with the type, so the
// construction does not check those arguments again and double their
// diagnostics. They come back when the type does not resolve too, so the
// arguments this never reached can still be checked once.
func (c *Checker) resolveConstructType( //nolint:funlen,gocognit // one inference source per kind
	e *hir.Construct, hint *types.Type,
) (*types.Type, map[hir.Expr]*types.Type, bool) {
	named, isNamed := e.Type.(*hir.NamedType)
	if !isNamed || len(named.TypeArgs) > 0 {
		t, ok := c.resolveType(e.Type)
		return t, nil, ok
	}
	b, bound := c.scope.lookup(named.Name)
	if !bound {
		t, ok := c.resolveType(e.Type)
		return t, nil, ok
	}
	params, isGeneric := c.reg.GenericParams(b.Type)
	if !isGeneric {
		t, ok := c.resolveType(e.Type)
		return t, nil, ok
	}
	bindings := map[*types.Type]*types.Type{}
	checked := map[hir.Expr]*types.Type{}
	rejected := false
	argsResolved := true

	switch k := b.Type.Kind.(type) {
	case types.StructType:
		// How many arguments a struct takes does not depend on any type
		// argument, and a construction short of them is WHY a parameter goes
		// undetermined. So the arity is the cause: hand back the base type and
		// let the construction report the argument it is missing, rather than
		// report a parameter nothing could have determined.
		if len(e.Args) != len(k.Fields) {
			return b.Type, nil, true
		}
		for i, a := range e.Args {
			idx := i
			if a.Name != "" {
				idx = findFieldIndex(k, a.Name)
			}
			if idx >= 0 && idx < len(k.Fields) && isError(k.Fields[idx].Type) {
				// The field's declared type is unknown, reported where it
				// was written, so whatever type argument it names stays
				// undetermined.
				rejected = true
				continue
			}
			if idx < 0 || idx >= len(k.Fields) || !c.reg.ContainsTypeParam(k.Fields[idx].Type) {
				continue
			}
			got, ok := c.check(a.Value, nil)
			// An argument in error counts as checked like any other, so the
			// construction below does not check it, and report it, twice.
			checked[a.Value] = got
			if !ok {
				rejected = true
				continue
			}
			unifyTypeArg(c.reg, k.Fields[idx].Type, got, bindings)
		}
	case types.UnionType:
		if len(e.Args) != 1 {
			t, ok := c.resolveType(e.Type)
			return t, nil, ok
		}
		got, ok := c.check(e.Args[0].Value, nil)
		// An argument in error counts as checked like any other, so the
		// construction does not check it, and report it, twice.
		checked[e.Args[0].Value] = got
		if !ok {
			return c.reg.Error, checked, false
		}
		// A value one of the union's spelled-out variants already accepts
		// pins nothing: `Option(None())` is an empty Option of whatever the
		// context holds, never an `Option<None>`, and `Result(SomeErr.x)`
		// is a failed Result of whatever the context holds.
		fits := false
		for _, v := range k.Variants {
			if !c.reg.ContainsTypeParam(v) && c.isAssignable(v, got) {
				fits = true
			}
		}
		if !fits {
			// Each variant is one candidate for what the value is, so one that
			// does not unify must not leave what it bound behind for the next.
			for _, v := range k.Variants {
				if !c.reg.ContainsTypeParam(v) {
					continue
				}
				trial := maps.Clone(bindings)
				if unifyTypeArg(c.reg, v, got, trial) {
					maps.Copy(bindings, trial)
					break
				}
			}
		}
	default:
		t, ok := c.resolveType(e.Type)
		return t, nil, ok
	}
	// A type param the fields leave open can still follow from a bound one's
	// shape constraint: `struct Pipeline<A, I PipeIter<A>> { it I }` takes A from
	// what I's constraint says its members do.
	c.inferFromShapeConstraints(bindings, params)
	var hintArgs []*types.Type
	if hint != nil {
		if isError(hint) {
			// The type this construction was written for is unknown,
			// reported where it was written, and it is what an argument
			// that pins nothing would have left the type arguments to.
			rejected = true
		}
		if baseType, args, isInstance := c.reg.InstanceArgs(hint); isInstance && baseType == b.Type {
			hintArgs = args
		}
	}
	args := make([]*types.Type, 0, len(params))
	for i, p := range params {
		concrete, isBound := bindings[p]
		if !isBound && hintArgs != nil {
			concrete, isBound = hintArgs[i], true
		}
		// A type param the arguments leave open falls back to what it declared.
		if def := base.Cast[types.TypeParamType](p.Kind).Default; !isBound && def != nil {
			concrete, isBound = def, true
		}
		if !isBound {
			if rejected {
				// What would have determined this param is itself in error,
				// reported where it was written. Falling back to the base type
				// would hold the arguments to the declaration's own params
				// instead.
				return c.reg.Error, checked, false
			}
			if c.areParamsInScope(params) {
				// Inside the declaration's own body the bare name means the
				// base type, so an unbound type param is not a failure to
				// infer.
				t, ok := c.resolveType(e.Type)
				return t, nil, ok
			}
			// This is the one place that has WHICH type param nothing
			// determined, so this is where it is reported. A phantom
			// parameter, one no field mentions, can never be inferred and
			// comes here every time. An argument that is itself in error
			// explains nothing about the type arguments it left open.
			if !rejected {
				c.errorf(e.Type, "cannot infer type argument %s for %s",
					base.Cast[types.TypeParamType](p.Kind).Name, named.Name)
			}
			return c.reg.Error, checked, false
		}
		if isError(concrete) {
			// This argument is unknown, reported where it was written. The
			// instance keeps it, exactly as a written `S<Int, Nope>` is kept:
			// how many arguments the construction takes and which fields it
			// names never read it.
			argsResolved = false
		}
		args = append(args, concrete)
	}
	t, ok := c.resolveInstance(b, args, argsResolved, e.Type)
	return t, checked, ok
}

func findFieldIndex(st types.StructType, name string) int {
	for i, f := range st.Fields {
		if f.Name == name {
			return i
		}
	}
	return -1
}

// checkIntLit types a number literal, which takes the integer type its context
// requires. A literal the type cannot hold is reported, and the type still
// stands: it is what the author wrote the value as.
func (c *Checker) checkIntLit(e *hir.IntLit, hint *types.Type) (*types.Type, bool) {
	t := hint
	if t == nil || !isIntType(t) {
		t, _ = c.reg.Builtin("Int")
	}
	k := base.Cast[types.IntType](t.Kind)
	if e.Value.Cmp(k.Min) < 0 || e.Value.Cmp(k.Max) > 0 {
		c.errorf(e, "literal %s out of range for %s", e.Value, t)
	}
	return t, true
}

func isIntType(t *types.Type) bool {
	_, ok := t.Kind.(types.IntType)
	return ok
}

func (c *Checker) checkBinary(e *hir.Binary, hint *types.Type) (*types.Type, bool) {
	switch e.Op { //nolint:exhaustive // everything else is arithmetic
	case hir.BinaryOpAnd, hir.BinaryOpOr:
		return c.checkBoolOp(e)
	case hir.BinaryOpEq, hir.BinaryOpNeq, hir.BinaryOpLt,
		hir.BinaryOpLte, hir.BinaryOpGt, hir.BinaryOpGte:
		lhs, rhs, ok := c.checkOperands(e.LHS, e.RHS, nil)
		if !ok {
			return c.reg.Error, false
		}
		c.checkOperandDomain(e.Op, e.LHS, lhs)
		if !c.isAssignable(lhs, rhs) && !c.isAssignable(rhs, lhs) && !isSameEnumFamily(lhs, rhs) {
			c.reportTypeMismatch(e, "type mismatch", lhs, rhs)
		}
		return c.reg.Bool, true
	default:
		return c.checkArithOp(e, hint)
	}
}

func (c *Checker) checkBoolOp(e *hir.Binary) (*types.Type, bool) {
	// Both operands are checked whatever happens to either. They are separate
	// expressions, so an error in one has nothing to do with the other.
	ok := true
	for _, operand := range []hir.Expr{e.LHS, e.RHS} {
		got, operandOK := c.check(operand, c.reg.Bool)
		if !operandOK {
			ok = false
			continue
		}
		if !c.isAssignable(c.reg.Bool, got) {
			c.errorf(operand, "type mismatch: expected Bool, got %s", got)
		}
	}
	if !ok {
		return c.reg.Error, false
	}
	return c.reg.Bool, true
}

// Type both operands of a binary operator, letting an operand with no type of
// its own take its type from the other side.
//
// A number literal falls back to Int or Float when nothing else fixes its
// type, so checking left to right would give `1.0 - t` the type of `1.0` and
// report a mismatch on an F32 `t`. Whichever side has no type of its own is
// therefore typed last, hinted by the side that carries a real type:
//
//	let u = 1.0 - t   -- t is F32, so 1.0 is too
//	1 + 2 == n        -- n is U8, so 1 and 2 are too
//	[1, 2] == bytes   -- bytes is [2]U8, so 1 and 2 are U8
func (c *Checker) checkOperands(
	lhs hir.Expr, rhs hir.Expr, hint *types.Type,
) (lhsType *types.Type, rhsType *types.Type, ok bool) {
	if isUntyped(lhs) && !isUntyped(rhs) {
		rhsType, ok = c.check(rhs, hint)
		if !ok {
			// The left operand is checked all the same. It is a separate
			// expression, and an error in the right one has nothing to do
			// with it.
			_, _ = c.check(lhs, hint)
			return nil, nil, false
		}
		lhsType, ok = c.check(lhs, rhsType)
		return lhsType, rhsType, ok
	}
	lhsType, ok = c.check(lhs, hint)
	if !ok {
		// The right operand is checked all the same. It is a separate
		// expression, and an error in it has nothing to do with the left one.
		_, _ = c.check(rhs, nil)
		return nil, nil, false
	}
	rhsType, ok = c.check(rhs, lhsType)
	return lhsType, rhsType, ok
}

// Report whether the expression has no type of its own and takes the type its
// context requires.
//
// A number literal is one. So is a rune literal: it doubles as an integer
// literal of its code point, so `' ' == byte` types the literal as the other
// operand's integer type. Arithmetic has the type of its operands, so it has
// none of its own exactly when neither operand has. An array literal takes its
// element type from its first element, so it follows that element, and a
// slice of an array follows the array. The empty slice has no element to take
// a type from at all.
//
//	1, 1.5, 'a'          -- number literals
//	1 + 2, -(1 + 2)      -- arithmetic on them
//	[1, 2], [[1], [2]]   -- array literals that start with one
//	[4 of 0]             -- an array filled with one
//	[1, 2][..]           -- a slice of one of those
//	[]                   -- the empty slice
func isUntyped(e hir.Expr) bool {
	switch e := e.(type) {
	case *hir.IntLit, *hir.FloatLit, *hir.RuneLit, *hir.EmptySlice:
		return true
	case *hir.Unary:
		return e.Op != hir.UnaryOpNot && isUntyped(e.Operand)
	case *hir.Binary:
		switch e.Op { //nolint:exhaustive // everything else is arithmetic
		case hir.BinaryOpAnd, hir.BinaryOpOr, hir.BinaryOpEq, hir.BinaryOpNeq,
			hir.BinaryOpLt, hir.BinaryOpLte, hir.BinaryOpGt, hir.BinaryOpGte:
			// A comparison is a Bool whatever its operands are.
			return false
		default:
			return isUntyped(e.LHS) && isUntyped(e.RHS)
		}
	case *hir.ArrayLit:
		return len(e.Elems) > 0 && isUntyped(e.Elems[0])
	case *hir.ArrayConstruct:
		return e.Fill != nil && isUntyped(e.Fill)
	case *hir.SubSlice:
		return isUntyped(e.Subject)
	default:
		return false
	}
}

// findVariantForUntyped returns the variant that an expression without a type of
// its own takes its type from, or nil if the union does not settle it:
//
//	let a ?U8 = 7            -- U8
//	let b ?[2]U8 = [1, 2]    -- [2]U8
//	union Foo = U8 | U16
//	let c Foo = 7            -- nil, two variants are integers
//	union Bar = U8 | Rune
//	let d Bar = 'a'          -- nil, the literal is a Rune already
func (c *Checker) findVariantForUntyped(e hir.Expr, union types.UnionType) *types.Type {
	var isCandidate func(*types.Type) bool
	switch literal := findFirstLiteral(e).(type) {
	case *hir.IntLit:
		isCandidate = isIntType
	case *hir.FloatLit:
		isCandidate = func(v *types.Type) bool { return isNumeric(v) && !isIntType(v) }
	case *hir.RuneLit:
		if slices.Contains(union.Variants, c.resolveNamedType(literal, "Rune")) {
			return nil
		}
		isCandidate = isIntType
	case *hir.ArrayLit, *hir.ArrayConstruct:
		isCandidate = func(v *types.Type) bool { _, isArray := v.Kind.(types.ArrayType); return isArray }
	default:
		isCandidate = func(v *types.Type) bool { _, isSlice := v.Kind.(types.SliceType); return isSlice }
	}
	var found *types.Type
	for _, v := range union.Variants {
		if !isCandidate(v) {
			continue
		}
		if found != nil {
			return nil
		}
		found = v
	}
	return found
}

// findFirstLiteral returns the leftmost operand of arithmetic on literals, and
// any other expression as it is.
func findFirstLiteral(e hir.Expr) hir.Expr {
	switch e := e.(type) {
	case *hir.Unary:
		return findFirstLiteral(e.Operand)
	case *hir.Binary:
		return findFirstLiteral(e.LHS)
	default:
		return e
	}
}

func (c *Checker) checkArithOp(e *hir.Binary, hint *types.Type) (*types.Type, bool) {
	// Only a numeric hint reaches the operands: a non-numeric one (say the
	// union a `match` result feeds) must not trigger coercions like union
	// auto-wrap on an operand, which can never be a union.
	if hint != nil && !isNumeric(hint) {
		hint = nil
	}
	lhs, rhs, ok := c.checkOperands(e.LHS, e.RHS, hint)
	if !ok {
		return c.reg.Error, false
	}
	c.checkOperandDomain(e.Op, e.LHS, lhs)
	if !c.isAssignable(lhs, rhs) {
		c.reportTypeMismatch(e, "type mismatch", lhs, rhs)
	}
	return lhs, true
}

// Report a binary operator applied to a type it has no meaning for, naming
// the domain the operator does accept.
//
// The left operand names the domain: it was typed first and the right one was
// checked against it, so a domain error on the left explains the whole
// expression. In `x op= v` the place is that left operand.
//
// Equality takes more than the ordering operators do (isEqComparable): a
// Bool, an enum, a Str, a slice and an array compare but do not order.
func (c *Checker) checkOperandDomain(op hir.BinaryOp, left hir.Expr, lhs *types.Type) {
	if isNever(lhs) {
		return
	}
	var ok bool
	var expected string
	switch op {
	case hir.BinaryOpEq, hir.BinaryOpNeq:
		ok = c.isEqComparable(lhs)
		expected = "an integer, float, Bool, enum, Str, or a slice or array of those"
	case hir.BinaryOpLt, hir.BinaryOpLte, hir.BinaryOpGt, hir.BinaryOpGte,
		hir.BinaryOpAdd, hir.BinaryOpSub, hir.BinaryOpMul, hir.BinaryOpDiv:
		ok = isNumeric(lhs)
		expected = "an integer or float"
	case hir.BinaryOpAnd, hir.BinaryOpOr:
		ok = lhs == c.reg.Bool
		expected = "Bool"
	case hir.BinaryOpMod, hir.BinaryOpWrapAdd, hir.BinaryOpWrapSub, hir.BinaryOpWrapMul,
		hir.BinaryOpBitAnd, hir.BinaryOpBitOr, hir.BinaryOpBitXor, hir.BinaryOpShl, hir.BinaryOpShr:
		ok = isIntType(lhs)
		expected = "an integer"
	default:
		panic(base.Errorf("unknown binary operator %q", op))
	}
	if !ok {
		c.errorf(left, "type mismatch: binary operation '%s' expects %s, got %s", op, expected, lhs)
	}
}

func isNumeric(t *types.Type) bool {
	switch t.Kind.(type) {
	case types.IntType, types.FloatType:
		return true
	default:
		return false
	}
}

// Report whether `==` and `!=` compare two values of the type.
//
// A number, a Bool and an enum compare as the value they are. A Str, a slice
// and an array compare by content, so they are comparable exactly when what
// they hold is:
//
//	[]Str, [4][]U8   -- comparable
//	[]Point, []&Int  -- not: a struct and a reference have no `==`
//
// A type parameter is comparable if its constraint is `Enum`, because every
// enum is.
func (c *Checker) isEqComparable(t *types.Type) bool {
	switch k := t.Kind.(type) {
	case types.IntType, types.FloatType, types.BoolType, types.EnumType:
		return true
	case types.SliceType:
		return c.isEqComparable(k.Elem)
	case types.ArrayType:
		return c.isEqComparable(k.Elem)
	case types.StructType:
		d, isStruct := c.typeDecls[c.resolveBaseType(t)].(*hir.Struct)
		return isStruct && d.Builtin && d.Name.Name == "Str"
	case types.TypeParamType:
		if k.Shape == nil {
			return false
		}
		if isError(k.Shape) {
			// A constraint that could not be read might have been `Enum`.
			return true
		}
		constraint, _, _ := c.resolveConstraintBaseType(k.Shape)
		return c.isEnumShape(constraint)
	case types.ErrorType:
		// A type that could not be read might have been a comparable one.
		return true
	default:
		return false
	}
}

func (c *Checker) checkUnary(e *hir.Unary, hint *types.Type) (*types.Type, bool) {
	// Only a hint that fits the operand reaches it. That is Bool for `not`
	// and a numeric type for the other operators. A union hint would wrap
	// the operand into the union, and the operator would then refuse it.
	switch {
	case e.Op == hir.UnaryOpNot:
		hint = c.reg.Bool
	case hint != nil && !isNumeric(hint):
		hint = nil
	}
	got, ok := c.check(e.Operand, hint)
	if !ok {
		return c.reg.Error, false
	}
	switch e.Op {
	case hir.UnaryOpNot:
		if !c.isAssignable(c.reg.Bool, got) {
			c.errorf(e.Operand, "type mismatch: expected Bool, got %s", got)
		}
		return c.reg.Bool, true
	case hir.UnaryOpNeg:
		// Negating an unsigned integer has no representable result, so it is
		// a type error rather than a wrap.
		intType, isInt := got.Kind.(types.IntType)
		if _, isFloat := got.Kind.(types.FloatType); !isFloat && (!isInt || !intType.Signed) && !isNever(got) {
			c.errorf(e.Operand, "type mismatch: unary minus expects a signed integer or float, got %s", got)
		}
		return got, true
	case hir.UnaryOpBitNot:
		if !isIntType(got) && !isNever(got) {
			c.errorf(e.Operand, "type mismatch: bitwise NOT expects an integer, got %s", got)
		}
		return got, true
	default:
		panic(base.Errorf("unknown unary operator %q", e.Op))
	}
}

// needsAutoRefReceiver implicitly borrows a method receiver passed by value to
// a `&`/`&mut` self parameter, so `x.foo()` works where foo takes `&mut X`.
// Only the receiver is auto-borrowed, never a regular argument. A `&mut`
// borrow needs a mutable place. A temporary receiver (a call result) is copied
// into fresh storage during lowering, so it borrows freely. Reports the
// mutability error itself (and returns true) for a `&mut` borrow of an
// immutable place. False means no borrow applies and the caller reports the
// mismatch.
func (c *Checker) needsAutoRefReceiver(recv hir.Expr, got *types.Type, param *types.Type) bool {
	ref, isRef := param.Kind.(types.RefType)
	if !isRef {
		return false
	}
	if _, gotIsRef := got.Kind.(types.RefType); gotIsRef {
		return false
	}
	if !ref.Mut {
		return c.isAssignable(ref.Elem, got)
	}
	// A `&mut` receiver writes the place back through `self.*`, so the
	// receiver type must equal the pointee exactly.
	if got != ref.Elem {
		return false
	}
	if isPlace, mut := c.isPlaceMutable(recv); isPlace && !mut {
		c.errorf(recv, "cannot call a method requiring a mutable receiver on an immutable value")
	}
	return true
}

// Return whether `e` is a place that is reached through a `&` or a `[]T`. What
// is read from such a place is immutable as well:
//
//	struct View { bytes []mut U8 }
//
//	fun f(v &View) void { v.bytes[0] = 1 }   -- error: `v.bytes` is a `[]U8`
//	fun g(v View) void { v.bytes[0] = 1 }    -- fine
//
// A `let` or a parameter does not count. It only protects the value it holds,
// not what a reference in that value points at.
func (c *Checker) isBehindImmutable(e hir.Expr) bool {
	var subject hir.Expr
	switch e := e.(type) {
	case *hir.FieldAccess:
		subject = e.Subject
	case *hir.Index:
		subject = e.Subject
	case *hir.Deref:
		subject = e.Subject
	default:
		return false
	}
	t := c.info.Types[subject]
	ref, isRef := t.Kind.(types.RefType)
	if isRef {
		if !ref.Mut {
			return true
		}
		t = ref.Elem
	}
	if slice, isSlice := t.Kind.(types.SliceType); isSlice {
		return !slice.Mut
	}
	// Looking at the first reference is enough. If it was read from behind a `&`,
	// it is not a `&mut` anymore.
	return !isRef && c.isBehindImmutable(subject)
}

// Turn a `&mut T` into a `&T` and a `[]mut T` into a `[]T`. Every other type
// stays the same.
func (c *Checker) withoutMut(t *types.Type, origin base.Origin) *types.Type {
	switch k := t.Kind.(type) {
	case types.RefType:
		return c.reg.Ref(k.Elem, false, origin)
	case types.SliceType:
		return c.reg.Slice(k.Elem, false, origin)
	default:
		return t
	}
}

// isPlaceMutable reports whether e is a place expression and whether that
// place may be written. A field access inherits its root's mutability, and
// through a reference the reference's own mutability applies. A non-place
// expression (a temporary) reports isPlace false.
func (c *Checker) isPlaceMutable(e hir.Expr) (isPlace bool, mut bool) {
	switch e := e.(type) {
	case *hir.Ident:
		b, ok := c.info.Bindings[e]
		return true, ok && b.Mut
	case *hir.FieldAccess:
		if ref, isRef := c.info.Types[e.Subject].Kind.(types.RefType); isRef {
			return true, ref.Mut
		}
		return c.isPlaceMutable(e.Subject)
	case *hir.Deref:
		ref, isRef := c.info.Types[e.Subject].Kind.(types.RefType)
		return true, isRef && ref.Mut
	case *hir.Index:
		return c.isIndexMutable(e)
	default:
		return false, false
	}
}

// isIndexMutable reports element mutability for `xs[i]`. An array element
// inherits the array place's mutability, or the reference's where the subject
// is a reference. A slice element follows the slice type's own Mut whatever
// binding holds the header, and-ed with the reference's through one. A
// non-place slice subject still indexes mutably, the write goes through the
// returned header. A subject the index check already reported on counts as
// mutable, so one mistake yields one message.
func (c *Checker) isIndexMutable(e *hir.Index) (isPlace bool, mut bool) {
	t := c.info.Types[e.Subject]
	var throughRef *types.RefType
	if ref, isRef := t.Kind.(types.RefType); isRef {
		throughRef = &ref
		t = ref.Elem
	}
	switch k := t.Kind.(type) {
	case types.ArrayType:
		if throughRef != nil {
			return true, throughRef.Mut
		}
		_, mut = c.isPlaceMutable(e.Subject)
		return true, mut
	case types.SliceType:
		if throughRef != nil {
			return true, throughRef.Mut && k.Mut
		}
		return true, k.Mut
	default:
		return true, true
	}
}

// checkPlace verifies an assignment target is a place expression the binding
// rules allow writing: a mutable ident, a field of a mutable place (or of a
// `&mut` reference), or a dereference of a `&mut` reference.
func (c *Checker) checkPlace(e hir.Expr) {
	switch e := e.(type) {
	case *hir.Ident:
		b, ok := c.info.Bindings[e]
		switch {
		case ok && !b.Mut:
			c.errorf(e, "cannot assign to immutable %s", e.Name)
		case ok:
			// A module-level let is inlined at every use by MIR lowering, so
			// there is no storage a write could target yet.
			if _, isGlobal := b.Decl.(*hir.GlobalLet); isGlobal {
				c.unsupported(e, "assigning to module-level variables")
			}
		}
	case *hir.FieldAccess:
		kind := c.info.FieldAccesses[e].Kind
		if kind == FieldAccessMember || kind == FieldAccessLen {
			// A namespaced constant is a binding with a name to report;
			// any other member and a length are computed from the subject,
			// not storage inside it.
			if m, isMember := c.info.FieldMembers[e]; isMember {
				if _, isConst := m.Decl.(*hir.GlobalLet); isConst {
					if subject, isIdent := e.Subject.(*hir.Ident); isIdent && !m.Mut {
						c.errorf(e, "cannot assign to immutable %s.%s", subject.Name, e.Name)
						return
					}
					if m.Mut {
						c.unsupported(e, "assigning to module-level variables")
						return
					}
				}
			}
			c.errorf(e, "cannot assign to this expression")
			return
		}
		if c.isEnumFieldInChain(e) {
			// An enum member reads a constant table rather than storage.
			c.errorf(e, "cannot assign to this expression")
			return
		}
		isPlace, mut := c.isPlaceMutable(e)
		switch {
		case !isPlace:
			c.errorf(e, "cannot assign to this expression")
		case !mut:
			c.errorf(e, "cannot assign to field of immutable value")
		}
	case *hir.Deref:
		if ref, isRef := c.info.Types[e.Subject].Kind.(types.RefType); isRef && !ref.Mut {
			c.errorf(e, "cannot assign through dereference: expected mutable reference, got %s",
				c.info.Types[e.Subject])
		}
	case *hir.Index:
		if _, mut := c.isIndexMutable(e); !mut {
			c.errorf(e, "cannot assign to element of immutable array or slice")
		}
	default:
		c.errorf(e, "cannot assign to this expression")
	}
}

// isEnumFieldInChain reports whether a field-access chain reads an enum
// value's generated member anywhere along the way (`c.cents`,
// `s.info.label`). Such an access is a value from the constant table, never
// storage, so it cannot be an assignment target.
func (c *Checker) isEnumFieldInChain(e *hir.FieldAccess) bool {
	for {
		t := c.info.Types[e.Subject]
		if ref, isRef := t.Kind.(types.RefType); isRef {
			t = ref.Elem
		}
		if _, isEnum := t.Kind.(types.EnumType); isEnum {
			return true
		}
		next, isFieldAccess := e.Subject.(*hir.FieldAccess)
		if !isFieldAccess {
			return false
		}
		e = next
	}
}

// checkMutPlace verifies `&mut place`: the place must be writable. A
// temporary (a call result, a literal) is copied into fresh storage during
// lowering and may always be borrowed.
func (c *Checker) checkMutPlace(e hir.Expr) {
	if ident, isIdent := e.(*hir.Ident); isIdent {
		if b, ok := c.info.Bindings[ident]; ok && !b.Mut {
			c.errorf(e, "cannot borrow %s mutably: it is immutable", ident.Name)
		}
		return
	}
	if isPlace, mut := c.isPlaceMutable(e); isPlace && !mut {
		c.errorf(e, "cannot take mutable reference to immutable value")
	}
}

// resolveNamedType resolves a type the checker itself needs by name (Str, Rune).
func (c *Checker) resolveNamedType(at hir.Node, name string) *types.Type {
	b, ok := c.scope.lookup(name)
	if !ok {
		panic(base.Errorf("prelude type %s is not declared", name))
	}
	_ = at
	return b.Type
}

// --- Type resolution ---

// resolveOptType resolves a type expression the source may leave out, yielding
// a nil type (and ok) where nothing was written.
func (c *Checker) resolveOptType(t hir.TypeExpr) (*types.Type, bool) {
	if t == nil {
		return nil, true
	}
	return c.resolveType(t)
}

// resolveType resolves one written type expression. ok is false exactly when
// the type could not be read and the diagnostic is already reported, so no
// caller may describe the result.
//
// What comes back is still as much of the type as could be read, with the
// error type where a name did not resolve: `&Nope` is a reference to it, and
// `Pair<T, Nope>` still names Pair and still mentions T. A declaration keeps
// it in that one position, so a call site goes on reading everything around
// it.
//
// A type that could not be read at all stands for what was written in its
// place, down to the spelling: `Nope` and `Nope<Int>` are two types, and
// `Nope` written twice is one type. That is what lets a rule about writing the
// same type twice ask plain identity and get the written question answered.
func (c *Checker) resolveType(t hir.TypeExpr) (*types.Type, bool) {
	resolved, ok := c.resolveTypeArg(t)
	if ok && types.IsValue(resolved) {
		c.errorf(t, "%s is a value, not a type", hir.PrintMetallType(t))
		return c.reg.ErrorNamed(hir.PrintMetallType(t), t.Origin()), false
	}
	return resolved, ok
}

// Resolve what stands in an argument slot of a generic, which is a type or a
// value.
//
// `Int` and `32` in `Ring<Int, 32>`, or a value parameter forwarded from the
// enclosing declaration. Every other position wants one of the two and goes
// through resolveType or resolveLength, which reject the other kind.
func (c *Checker) resolveTypeArg(t hir.TypeExpr) (*types.Type, bool) {
	resolved, ok := c.resolveTypeExpr(t)
	if ok || !isError(resolved) {
		return resolved, ok
	}
	return c.reg.ErrorNamed(hir.PrintMetallType(t), t.Origin()), false
}

// Resolve an array length, which is a value that fits Int, the type `.len`
// reads it back as.
func (c *Checker) resolveLength(t hir.TypeExpr) (*types.Type, bool) {
	resolved, ok := c.resolveTypeArg(t)
	if !ok {
		return resolved, false
	}
	if !types.IsValue(resolved) {
		c.errorf(t, "array length must be an integer literal or a value parameter, got %s", resolved)
		return c.reg.Error, false
	}
	intT, _ := c.reg.Builtin("Int")
	if v, isValue := resolved.Kind.(types.ValueType); isValue &&
		v.Value.Cmp(base.Cast[types.IntType](intT.Kind).Max) > 0 {
		c.errorf(t, "literal %s out of range for %s", v.Value, intT)
		return c.reg.Error, false
	}
	return resolved, true
}

//nolint:funlen,gocyclo // one case per type expr
func (c *Checker) resolveTypeExpr(t hir.TypeExpr) (*types.Type, bool) {
	switch t := t.(type) {
	case *hir.NamedType:
		switch t.Name {
		case "void":
			return c.reg.Void, true
		case "never":
			return c.reg.Never, true
		}
		b, bound := c.scope.lookup(t.Name)
		if !bound {
			c.errorf(t, "unknown type: %s", t.Name)
			return c.reg.ErrorNamed(t.Name, t.Origin()), false
		}
		if _, isShape := b.Type.Kind.(types.ShapeType); isShape && !t.NamesShape {
			c.errorf(t, "%s is a shape, so it constrains a type parameter (`<T %s>`) rather than typing a value",
				t.Name, t.Name)
			return c.reg.ErrorNamed(t.Name, t.Origin()), false
		}
		return c.resolveTypeBindingWithArgs(b, t.TypeArgs, t)
	case *hir.ProjectionType:
		// A projection reads an associated type off a type that is not
		// concrete yet (`T.Item` under `T Source`), and a chain projects each
		// segment through what the one before resolved to. A base that
		// resolved to a concrete type has no associated types to read.
		base_, ok := c.resolveType(t.Base)
		if !ok {
			return base_, false
		}
		if isNever(base_) {
			return base_, true
		}
		if !isOpenType(base_) {
			c.errorf(t, "unknown type: %s", hir.PrintMetallType(t))
			return c.reg.ErrorNamed(hir.PrintMetallType(t), t.Origin()), false
		}
		return c.resolveTypeParamProjection(base_, t.Name, t)
	// A ref, a slice and an array keep an element type that could not be read,
	// the same way a struct keeps a field and a function keeps a parameter.
	// Everything they are apart from that element still reads: that a slice
	// has a length, and which type parameters `&Pair<T, Nope>` still names, so
	// a call can go on inferring T from its argument.
	case *hir.RefType:
		elem, ok := c.resolveType(t.Elem)
		return c.reg.Ref(elem, t.Mut, t.Origin()), ok
	case *hir.SliceType:
		elem, ok := c.resolveType(t.Elem)
		return c.reg.Slice(elem, t.Mut, t.Origin()), ok
	case *hir.ArrayType:
		length, lengthOK := c.resolveLength(t.Len)
		elem, ok := c.resolveType(t.Elem)
		return c.reg.Array(elem, length, t.Origin()), ok && lengthOK
	case *hir.ValueType:
		return c.reg.Value(t.Value, t.Origin()), true
	case *hir.FunType:
		return c.resolveFunType(t)
	case *hir.VariantType:
		// A variant reference in type position (`Color.red`, a match
		// pattern): types as the enum, recorded in EnumVariantRefs.
		enumType, ok := c.resolveType(t.Enum)
		if !ok {
			return c.reg.Error, false
		}
		written := types.Display(enumType) + "." + t.Variant
		et, isEnum := enumType.Kind.(types.EnumType)
		if !isEnum {
			// `never` is a type like any other here: it declares no variants,
			// so naming one of them is the same mistake as naming a variant
			// of a struct, and it is reported the same way.
			c.errorf(t, "%s is not an enum", enumType)
			return c.reg.ErrorNamed(written, t.Origin()), false
		}
		idx := et.VariantIndex(t.Variant)
		if idx < 0 {
			c.errorf(t, "unknown member: %s.%s", enumType, t.Variant)
			return c.reg.ErrorNamed(written, t.Origin()), false
		}
		c.info.EnumVariantRefs[t] = EnumVariantRef{Enum: enumType, Variant: idx}
		return enumType, true
	case *hir.QualifiedType:
		written := t.Module + "." + t.Name
		mb, isBound := c.scope.lookup(t.Module)
		if !isBound {
			c.errorf(t, "module not found: %s", t.Module)
			return c.reg.ErrorNamed(written, t.Origin()), false
		}
		mt, isModule := mb.Type.Kind.(types.ModuleType)
		if !isModule {
			c.errorf(t, "module not found: %s", t.Module)
			return c.reg.ErrorNamed(written, t.Origin()), false
		}
		b, exported := c.findModuleExport(mt.Name, t.Name)
		if !exported {
			c.errorf(t, "symbol not defined in %s: %s", t.Module, t.Name)
			return c.reg.ErrorNamed(written, t.Origin()), false
		}
		if !c.isExportVisible(mt.Name, t.Name, b, c.module) {
			c.errorf(t, "%s::%s is not public", t.Module, t.Name)
			return c.reg.ErrorNamed(written, t.Origin()), false
		}
		return c.resolveTypeBindingWithArgs(b, t.TypeArgs, t)
	case *hir.InferredType:
		return c.unsupported(t, "this type expression")
	default:
		panic(base.Errorf("cannot resolve type expr %T", t))
	}
}

// resolveFunType resolves a written fun type. It applies the
// meaningless-noescape and meaningless-nostore rules the same way a
// declaration does, so every place a fun type can be written is covered:
// parameters, fields, lets, return types, type arguments.
func (c *Checker) resolveFunType(t *hir.FunType) (*types.Type, bool) {
	params := make([]*types.Type, 0, len(t.Params))
	ok := true
	for i, p := range t.Params {
		// A parameter whose type could not be read is kept, exactly as a
		// declared function's is, so how many parameters were written is
		// still there for a call to count. Every written parameter resolves:
		// each names a type of its own, so an unknown one has nothing to do
		// with the ones beside it.
		paramType, paramOK := c.resolveType(p)
		params = append(params, paramType)
		if !paramOK {
			ok = false
			continue
		}
		if i < len(t.NoescapeParams) && t.NoescapeParams[i] && carriesNoReference(c.reg, paramType) {
			c.errorf(p, "noescape is meaningless on a parameter that cannot carry a reference")
		}
		if i < len(t.NostoreParams) && t.NostoreParams[i] && carriesNoReference(c.reg, paramType) {
			c.errorf(p, "nostore is meaningless on a parameter that cannot carry a reference")
		}
	}
	// The return type is kept the same way, so the type still reads as a
	// function of so many parameters returning something.
	ret, retOK := c.resolveType(t.Return)
	if retOK && t.NoescapeReturn && carriesNoReference(c.reg, ret) {
		c.errorf(t.Return, "noescape is meaningless on a return type that cannot carry a reference")
	}
	if t.NostoreReturn && !t.NoescapeReturn {
		c.errorf(t.Return, "a result cannot be nostore without noescape")
	}
	return c.reg.Fun(types.FunType{
		Params: params, Return: ret,
		Sync: t.Sync == hir.SyncSync, Unsafe: false,
		NoescapeParams: t.NoescapeParams, NostoreParams: t.NostoreParams, NoescapeReturn: t.NoescapeReturn,
		NostoreReturn: t.NostoreReturn,
	}, t.Origin()), ok && retOK
}

// Resolve a type binding plus its (possibly absent) type arguments.
//
// Shared by the plain and module-qualified name forms, in type position and
// as the subject of a member access.
func (c *Checker) resolveTypeBindingWithArgs(
	b *Binding, typeArgs []hir.TypeExpr, at hir.Node,
) (*types.Type, bool) {
	if b == c.selfBinding && len(typeArgs) == 0 {
		// Inside `fun Box.get(b Box) T` the bare owner name is the self type
		// (`Box<T>`), the only place a generic name may go unapplied.
		return b.Type, true
	}
	if pt, isPtr := b.Type.Kind.(types.PtrType); isPtr {
		// A raw-pointer name: structural like a ref, not a nominal generic
		// instance. Bare use resolves only where the name means a concrete
		// pointer already (the self type inside the owner's methods). The
		// elem-less placeholder needs its type argument.
		if len(typeArgs) == 1 {
			elem, ok := c.resolveType(typeArgs[0])
			return c.reg.Ptr(elem, pt.Mut, at.Origin()), ok
		}
		if len(typeArgs) == 0 && pt.Elem != nil {
			return b.Type, true
		}
		c.errorf(at, "type argument count mismatch: expected 1, got %d", len(typeArgs))
		return c.reg.Error, false
	}
	if len(typeArgs) > 0 {
		args := make([]*types.Type, 0, len(typeArgs))
		ok := true
		for _, a := range typeArgs {
			// An argument that could not be read is kept, so how many were
			// written is still there to be counted. The rest resolve too:
			// each names a type of its own, so one being unknown has nothing
			// to do with the others.
			arg, argOK := c.resolveTypeArg(a)
			ok = ok && argOK
			args = append(args, arg)
		}
		return c.resolveInstance(b, args, ok, at)
	}
	if params, isGeneric := c.reg.GenericParams(b.Type); isGeneric {
		if c.areParamsInScope(params) {
			// A local declaration generic over the enclosing function's own
			// params (`struct W { inner T }` inside `fun wrap<T>`) is spelled
			// bare inside that body, where it means the instance whose
			// arguments ARE those params: the base type itself.
			return b.Type, true
		}
		c.errorf(at, "type argument count mismatch: expected %d, got 0", len(params))
		return c.reg.Error, false
	}
	return b.Type, true
}

// areParamsInScope reports whether every one of these type params belongs to a
// generic function whose body is being checked right now.
func (c *Checker) areParamsInScope(params []*types.Type) bool {
	for _, p := range params {
		found := false
		for _, enclosing := range c.genericParams {
			if slices.Contains(enclosing, p) {
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return len(params) > 0
}

// resolveInstance resolves one nominal instance of a generic declaration,
// interned in the registry with its members substituted
// (types.Registry.Instance). A shape used with type args interns memberless
// (its funs are always read off the base type). Shape-constrained params
// verify their arguments here, so `RawEnum<Int>` under
// `struct RawEnum<T Enum>` is reported where the type is spelled.
//
// argsResolved is false when one of the arguments could not be read. Whether
// the declaration takes type arguments at all, and how many, are read off the
// declaration and off how many were written, so both are still checked. What
// each argument must satisfy, and the instance named after them, are made of
// the arguments and are not.
func (c *Checker) resolveInstance(
	b *Binding, args []*types.Type, argsResolved bool, at hir.Node,
) (*types.Type, bool) {
	params, isGeneric := c.reg.GenericParams(b.Type)
	if !isGeneric {
		if _, isShape := b.Type.Kind.(types.ShapeType); isShape {
			// An argument that could not be read is kept here too: the
			// instance still names the shape, and which funs that shape
			// declares (and so which methods it demands, and whether they
			// are public) is settled where the shape was declared.
			return c.reg.Instance(b.Type, args, b.Type.Origin), argsResolved
		}
		c.errorf(at, "%s does not take type arguments", b.Name)
		return c.reg.Error, false
	}
	// A trailing param the use site left out takes the default it declared,
	// which the param itself carries.
	for i := len(args); i < len(params); i++ {
		def := base.Cast[types.TypeParamType](params[i].Kind).Default
		if def == nil {
			break
		}
		if holdsError(def) {
			// The default's type is unknown, reported where the param was
			// declared. A default stands where a written argument would, so
			// the instance keeps it and the rules that do not read the argument
			// hold exactly as they do for `S<Int, Nope>`.
			argsResolved = false
		}
		args = append(args, def)
	}
	if len(args) != len(params) {
		c.errorf(at, "type argument count mismatch: expected %d, got %d", len(params), len(args))
		return c.reg.Error, false
	}
	if !argsResolved {
		// The argument that could not be read is kept, the same way a struct
		// keeps a field: the instance still names the declaration it is of,
		// which is what a field storing `Node<Nope>` needs for the cycle
		// through it to be seen at all. That one argument is the only thing
		// missing, so no constraint is checked against it.
		return c.reg.Instance(b.Type, args, b.Type.Origin), false
	}
	if c.declaring {
		t := c.reg.Instance(b.Type, args, b.Type.Origin)
		c.pendingConstraints = append(c.pendingConstraints,
			PendingConstraint{Instance: t, Params: params, Args: args, At: at})
		return t, true
	}
	if _, ok := c.checkConstraints(params, args, 0, at); !ok {
		return c.reg.Error, false
	}
	return c.reg.Instance(b.Type, args, b.Type.Origin), true
}

// isAssignable reports whether a value of type src can be used where dst is
// expected. Types are interned, so identity covers the common case. never
// coerces to everything, and a mutable ref or slice coerces to its immutable
// counterpart.
func (c *Checker) isAssignable(dst *types.Type, src *types.Type) bool {
	// An unknown type stands in for whatever was meant, in both directions,
	// but only in the SLOT it was written in. An expression hands its own
	// error on through check's ok, but a DECLARATION's does not travel that
	// way: a function whose return type is unknown still checks its body, and
	// every `return` in it would otherwise be blamed for not matching a type
	// that was never read. Everything written around that slot is still
	// there, so it is still compared.
	if c.isSameType(dst, src) {
		return true
	}
	switch d := dst.Kind.(type) {
	case types.RefType:
		s, ok := src.Kind.(types.RefType)
		return ok && c.isRefAssignable(d.Mut, s.Mut, d.Elem, s.Elem)
	case types.SliceType:
		s, ok := src.Kind.(types.SliceType)
		return ok && c.isRefAssignable(d.Mut, s.Mut, d.Elem, s.Elem)
	case types.EnumType:
		// A subset of an open enum widens to its root: same backing int and
		// the same whole-program tag.
		s, ok := src.Kind.(types.EnumType)
		return ok && s.Root == dst
	case types.FunType:
		s, ok := src.Kind.(types.FunType)
		return ok && c.isFunAssignable(d, s)
	default:
		return false
	}
}

// isRefAssignable is the rule refs and slices share: a mutable one may drop
// its mut, and an immutable one may also take a more permissive element.
//
// Covariance needs BOTH sides immutable. `[]mut` is invariant because two
// aliases of one slice would otherwise disagree about the element: widening
// `[]mut &mut Int` to `[]mut &Int` lets a value be stored through the wider
// alias and read back at the narrower type through the other. Nothing can be
// written through an immutable one, so reading a mut element as immutable is
// safe however deep it sits.
func (c *Checker) isRefAssignable(dstMut, srcMut bool, dstElem, srcElem *types.Type) bool {
	if dstMut {
		return false
	}
	if srcMut {
		return c.isSameType(dstElem, srcElem)
	}
	return c.isAssignable(dstElem, srcElem)
}

// isFunAssignable reports whether a fun value of type src can be used where
// dst is expected.
//
// Parameter and return types must match exactly. `noescape` is what makes
// the two sides directional, and its two positions point opposite ways
// because they bind opposite sides of a call.
//
// A `noescape` PARAMETER is a promise BY the function: it will not let the
// argument outlive the call. Whoever holds the destination type relies on
// that promise, so a function making none cannot stand there, while one
// promising more than the destination requires can.
//
//	fun with_lock(f fun(noescape &mut Int) void) void { ... }
//	with_lock(stash_it)   -- stash_it must promise it too
//
// A `nostore` PARAMETER is a promise BY the function in the same way: it
// will store nothing into what the argument reaches.
//
//	fun with_lock(f fun(nostore &mut Box) void) void { ... }
//	with_lock(fill_it)    -- fill_it must promise it too
//
// A `noescape` RETURN is a restriction ON THE CALLER: the result must not
// outlive the call. Callers honor exactly what the destination type says, so
// a function whose result needs confining may only go where the destination
// confines it, while one whose result needs none may go anywhere.
//
//	fun apply(f fun() &Int) void { ... }   -- callers keep what f returns
//	apply(borrow)   -- reported when borrow returns `noescape &Int`
//
// A `nostore` RETURN is a restriction ON THE CALLER as well: nothing from
// outside the object is stored through the result. So it goes the way a
// `noescape` return goes.
//
//	fun apply(f fun() noescape &mut Box) void { ... }   -- callers store through what f returns
//	apply(view)   -- reported when view returns `noescape nostore &mut Box`
//
// `sync` is directional the same way a noescape parameter is: it is a
// promise BY the function that it reaches nothing thread-local, and the
// destination relies on it. A sync function may stand where none is required,
// a plain one may not stand where sync is.
func (c *Checker) isFunAssignable(dst types.FunType, src types.FunType) bool {
	if len(dst.Params) != len(src.Params) || !c.isSameType(dst.Return, src.Return) {
		return false
	}
	if dst.Sync && !src.Sync {
		return false
	}
	if dst.Unsafe != src.Unsafe {
		return false
	}
	if src.NoescapeReturn && !dst.NoescapeReturn {
		return false
	}
	if src.NostoreReturn && !dst.NostoreReturn {
		return false
	}
	for i, p := range dst.Params {
		if !c.isSameType(p, src.Params[i]) || (dst.IsNoescape(i) && !src.IsNoescape(i)) ||
			(dst.IsNostore(i) && !src.IsNostore(i)) {
			return false
		}
	}
	return true
}

// isSameEnumFamily reports whether two enum types share one discriminant pool,
// which makes their values comparable: a subset and its root, two subsets of
// one root, or the same enum.
func isSameEnumFamily(a *types.Type, b *types.Type) bool {
	return findEnumFamilyRoot(a) != nil && findEnumFamilyRoot(a) == findEnumFamilyRoot(b)
}

// findEnumFamilyRoot is the open root of a subset, or the enum itself for a
// standalone enum or open root. nil for a non-enum.
func findEnumFamilyRoot(t *types.Type) *types.Type {
	et, ok := t.Kind.(types.EnumType)
	if !ok {
		return nil
	}
	if et.Root != nil {
		return et.Root
	}
	return t
}
