package check

import (
	"slices"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// checkGenericCall types a call whose callee is a generic function. The body
// is never touched: the type-arg tuple is resolved (explicit args, or
// inferred by unifying each parameter's generic type against its argument's
// checked type), substituted into the signature, the arguments are checked
// against the substituted parameters, and the demand is recorded in the
// call's CheckedCall for MIR lowering's worklist. Substitution results are
// memoized through the registry's interning, so repeated calls with the same
// tuple share every type.
func (c *Checker) checkGenericCall( //nolint:funlen // one linear pass over a generic call
	e *hir.Call, fun *hir.Fun, receiver hir.Expr,
) (*types.Type, bool) {
	if _, intercepted := c.info.Builtins[fun]; fun.Builtin && !intercepted {
		// A builtin has no body anywhere, so without an interception kind
		// the call cannot lower.
		return c.unsupported(e, "calling generic builtin functions")
	}
	sig := base.Cast[types.FunType](c.info.Funs[fun].Kind)
	args, ordered := c.orderArgs(e, fun, sig, receiver)
	if !ordered {
		// The call's shape is wrong, so nothing is left to infer from and no
		// argument has a parameter to be held to. A type argument and an
		// argument are both written here all the same, so each still reports
		// what is wrong inside it.
		for _, a := range findCalleeTypeArgs(e.Callee) {
			_, _ = c.resolveTypeArg(a)
		}
		for _, arg := range e.Args {
			_, _ = c.check(arg.Value, nil)
		}
		return c.reg.Error, false
	}
	if c.info.Builtins[fun] == BuiltinArenaClosure {
		// Boxing relocates the capture context at construction, which only a
		// literal built right here allows: a fun VALUE's context already
		// lives on some frame.
		if _, isLiteral := args[1].(*hir.Closure); !isLiteral {
			c.errorf(e, "Arena.closure() requires a closure literal, e.g. fun[c]() Int { c.* }")
			// What was handed over instead is an expression of its own and
			// still reports what is wrong inside it.
			_, _ = c.check(args[1], nil)
			return c.reg.Error, false
		}
	}
	params := c.info.FunTypeParams[fun]
	// Shape constraints are verified per resolved argument. The diagnostic
	// points at the callee where the type args are explicit, and at the whole
	// call where they were inferred, so it underlines what the author wrote.
	var constraintAt hir.Node = e
	if len(findCalleeTypeArgs(e.Callee)) > 0 {
		constraintAt = e.Callee
	}
	typeArgs, checked, ok := c.resolveCallTypeArgs(e, fun, sig, args, receiver)
	// The map checkConstraints built is the substitution map: the params bound
	// to their arguments, plus whatever each argument's methods fixed the
	// shape's associated types to.
	var m map[*types.Type]*types.Type
	if ok {
		m, ok = c.checkConstraints(params, typeArgs, 0, constraintAt)
	}
	if !ok {
		// Either the type arguments are undetermined or one of them does not
		// provide what the declaration requires of it. Either way there is no
		// parameter left to hold an argument to. An argument is an expression
		// of its own all the same, so each one the inference above left alone
		// is checked against the error type, which still reports what is wrong
		// inside it.
		for _, arg := range args {
			if arg == nil || arg == receiver {
				continue
			}
			if _, alreadyChecked := checked[arg]; alreadyChecked {
				continue
			}
			_, _ = c.check(arg, c.reg.Error)
		}
		return c.reg.Error, false
	}
	instSig := c.reg.Substitute(c.info.Funs[fun], m)
	instKind := base.Cast[types.FunType](instSig.Kind)
	c.checkCallArgs(args, instKind.Params, receiver)
	// Every element the call adds starts as a copy of the one fill value, the
	// way `[N of v]` fills an array. A slice copies only the fill as written,
	// before it is wrapped into the element type: `false` fills a
	// `[]MapSlot<K, V>` with copies of a Bool. A grow also copies every
	// element it carries over, so there the element type is what is copied.
	if kind := c.info.Builtins[fun]; kind == BuiltinArenaSlice || kind == BuiltinArenaGrow {
		copied := typeArgs[0]
		if kind == BuiltinArenaSlice {
			copied = c.info.Types[args[2]]
		}
		if !c.info.IsCopyable(c.reg, copied) {
			c.errorf(e, "cannot fill a slice with nocopy type %s: use unsafe `%s.%s_uninit` and set each element",
				c.qualify(copied), fun.Owner, fun.Name)
			return c.reg.Error, false
		}
		c.registerTypeParamCopies(c.funDecl, e.Span(), copied)
	}
	form := CallGeneric
	if fun.Extern {
		form = CallGenericExtern
	}
	c.info.Calls[e] = &CheckedCall{
		Form: form, Target: fun, Args: args, Eval: buildEvalOrder(args, e.Args),
		Demand: &Instantiation{Fun: fun, TypeArgs: typeArgs, Sig: instSig},
	}
	c.genericUses = append(c.genericUses, GenericUse{Fun: fun, Args: typeArgs, At: e, In: c.funDecl})
	return instKind.Return, true
}

// resolveCallTypeArgs resolves a generic call's type-arg tuple. Explicit args
// (`id<Int>(x)`) bind the function's declared params. The implicit owner
// params of a raw-pointer method may either be spelled after them or, like
// any param the explicit args leave open, be inferred by unifying each
// parameter's generic type against its argument's hintless type. Those
// pre-checked argument types are returned so checkGenericCall does not check
// them twice, and they come back even when the tuple does not resolve, so the
// arguments it did not reach can still be checked once. Inference reads the
// arguments only, never the return-type hint.
func (c *Checker) resolveCallTypeArgs( //nolint:funlen // one linear pass per inference source
	e *hir.Call, fun *hir.Fun, sig types.FunType, args []hir.Expr, receiver hir.Expr,
) (typeArgs []*types.Type, checked map[hir.Expr]*types.Type, ok bool) {
	params := c.info.FunTypeParams[fun]
	bindings := map[*types.Type]*types.Type{}
	rejected := false
	if explicit := findCalleeTypeArgs(e.Callee); len(explicit) > 0 {
		declared := len(fun.TypeParams)
		if len(explicit) != declared {
			c.errorf(e.Callee, "type argument count mismatch: expected %d, got %d", declared, len(explicit))
			// However many were written, each one either names a type or is
			// reported, which is about what stands between the brackets and
			// not about how many of them there are.
			for _, a := range explicit {
				_, _ = c.resolveTypeArg(a)
			}
			return nil, checked, false
		}
		// FunTypeParams leads with the owner params, and explicit args fill
		// the function's own, which come last.
		own := params[len(params)-declared:]
		// Each argument names a type of its own, and which param it fills in
		// is the position it stands in, so one that could not be read says
		// nothing about the next. All of them are read and all of them bind:
		// in `g.<Nope, Str>(1, 2)` the second argument is still Str and the
		// second parameter still holds `2` to it. The position that could not
		// be read binds the error type, and the rules that would have to read
		// it stand down.
		for i, a := range explicit {
			arg, _ := c.resolveTypeArg(a)
			bindings[own[i]] = arg
		}
	}
	c.bindSubjectArgs(e.Callee, params, bindings)
	checked = map[hir.Expr]*types.Type{}
	if len(bindings) < len(params) {
		// Arguments that carry a type of their own go first, closure literals
		// after, because a closure takes its omitted parameter types FROM the
		// bindings instead of contributing to them. In between, the shape
		// constraints close what the plain arguments left open, which is what
		// gives `countf(it, fun(a) { .. })` the element type its iterator's
		// constraint names.
		for _, closurePass := range []bool{false, true} {
			for i, arg := range args {
				if arg == nil {
					continue // a defaulted parameter takes no part in inference
				}
				if _, isClosure := arg.(*hir.Closure); isClosure != closurePass {
					continue
				}
				if closurePass && rejected {
					// An argument in error left the bindings short, and a
					// literal takes the types it leaves out FROM them. It
					// would be blamed for what is missing there.
					continue
				}
				// A parameter of concrete type is no inference source (it
				// checks later, with the parameter as hint), and neither is
				// one the bindings so far already resolve: checking its
				// argument hintless would mistype a literal. `p.write(0)` on
				// `fun PtrMut.write(p PtrMut, v T)` takes T from the receiver,
				// so 0 must see I32 as its hint.
				if !c.reg.ContainsTypeParam(sig.Params[i]) {
					continue
				}
				// A parameter the bindings resolved to ONE enum of an open
				// family is not settled: a later argument from the same
				// family lifts the binding to the family's root, which is
				// how `eq(IOErr.not_found, e)` with `e Err` infers T = Err
				// no matter which side comes first.
				resolved := c.reg.Substitute(sig.Params[i], bindings)
				if !c.reg.ContainsTypeParam(resolved) && !isEnumSubset(resolved) {
					continue
				}
				got := c.info.Types[arg] // the receiver, checked as the field-access subject
				if arg == receiver {
					got = coerceReceiver(c.reg, sig.Params[i], got)
				} else {
					var hint *types.Type
					if closurePass {
						// `transform(42, fun(a) { .. })` gets a's Int from x.
						// A return the bindings leave open infers from the
						// body, and the unification below consumes it.
						hint = c.reg.Substitute(sig.Params[i], bindings)
					}
					var argOK bool
					got, argOK = c.check(arg, hint)
					// An argument in error counts as checked like any other,
					// so the pass below does not check it, and report it,
					// twice.
					checked[arg] = got
					if !argOK {
						// The remaining arguments still check and still pin
						// what they can. A type param this one was to fill
						// stays undetermined, for a reason already reported.
						rejected = true
						continue
					}
				}
				// A conflicting argument pins what it can and the ones after
				// it still pin theirs, so the post-substitution argument
				// check reports the conflict, rather than inference reporting
				// a param the conflict left open.
				unifyTypeArg(c.reg, sig.Params[i], got, bindings)
			}
			if len(bindings) < len(params) {
				rejected = c.inferFromShapeConstraints(bindings, params) || rejected
			}
		}
	}
	typeArgs = make([]*types.Type, 0, len(params))
	for _, p := range params {
		pk := base.Cast[types.TypeParamType](p.Kind)
		concrete, bound := bindings[p]
		// A param no argument reached falls back to what it declared.
		if !bound && pk.Default != nil {
			concrete, bound = pk.Default, true
		}
		if !bound {
			// An argument that is itself in error explains nothing about the
			// type arguments it left open.
			if !rejected {
				c.errorf(e, "cannot infer type argument %s for %s", pk.Name, fun.Name)
			}
			return nil, checked, false
		}
		typeArgs = append(typeArgs, concrete)
	}
	return typeArgs, checked, true
}

// resolveGenericFunValue types a reference to a generic function used as a VALUE,
// which works only when the reference spells out every type argument
// (`let f = id<Int>`).
//
// A fun value carries a code pointer and there is one body per
// instantiation, so the value's type has to be concrete. With the arguments
// in hand the signature substitutes exactly as at a call, and the demand is
// recorded so MIR lowering reaches the same instance a call would. spelled is
// false when the reference leaves any type argument out, which is the case the
// caller reports. ok is false when the spelled-out reference has an error of
// its own, already reported.
func (c *Checker) resolveGenericFunValue(
	e hir.Expr, args []hir.TypeExpr, fun *hir.Fun,
) (sig *types.Type, spelled bool, ok bool) {
	params := c.info.FunTypeParams[fun]
	bindings := map[*types.Type]*types.Type{}
	c.bindSubjectArgs(e, params, bindings)
	// However many were written, each one either names a type or is reported,
	// which is about what stands between the brackets and not about how many
	// of them there are. The written ones fill the function's own params,
	// which come last.
	own := params[len(params)-len(fun.TypeParams):]
	explicit := make([]*types.Type, 0, len(args))
	read := true
	for _, a := range args {
		arg, argOK := c.resolveTypeArg(a)
		read = read && argOK
		explicit = append(explicit, arg)
	}
	if len(explicit) != len(own) {
		return nil, false, false
	}
	for i, arg := range explicit {
		bindings[own[i]] = arg
	}
	typeArgs := make([]*types.Type, 0, len(params))
	for _, p := range params {
		bound, isBound := bindings[p]
		if !isBound {
			return nil, false, false
		}
		typeArgs = append(typeArgs, bound)
	}
	if !read {
		return nil, true, false
	}
	m, satisfied := c.checkConstraints(params, typeArgs, 0, e)
	if !satisfied {
		return nil, true, false
	}
	sig = c.reg.Substitute(c.info.Funs[fun], m)
	c.info.FunValues[e] = &Instantiation{Fun: fun, TypeArgs: typeArgs, Sig: sig}
	c.genericUses = append(c.genericUses, GenericUse{Fun: fun, Args: typeArgs, At: e, In: c.funDecl})
	return sig, true, true
}

// Bind the owner params a member's subject fixes.
//
// Through an instance of the owner (`List<Int>.new(..)`, `Digest<32>.zero`)
// the instance's arguments are the owner's, the way a receiver's type is for
// a method call. A bare base type or anything else fixes nothing, and an
// owner param that is no param of the member is left alone.
func (c *Checker) bindSubjectArgs(callee hir.Expr, params []*types.Type, bindings map[*types.Type]*types.Type) {
	access, isAccess := callee.(*hir.FieldAccess)
	if !isAccess {
		return
	}
	subject := c.info.Types[access.Subject]
	var ownerParams, args []*types.Type
	if pt, isPtr := subject.Kind.(types.PtrType); isPtr && pt.Elem != nil {
		// A raw pointer is structural, so `Ptr<U8>` carries its one argument
		// on the type itself, and the placeholder declaration has the param.
		b, isTypeRef := c.findTypeRefBinding(access.Subject)
		if !isTypeRef {
			return
		}
		ownerParams, args = c.typeParams[b.Decl], []*types.Type{pt.Elem}
	} else if baseType, instanceArgs, isInstance := c.reg.InstanceArgs(subject); isInstance {
		ownerParams, _ = c.reg.GenericParams(baseType)
		args = instanceArgs
	} else if len(findCalleeTypeArgs(access.Subject)) > 0 {
		// Inside a member of Box<T>, `Box<T>` is the base type itself. A bare
		// `Box` is the same type, so only what was written tells them apart.
		ownerParams, _ = c.reg.GenericParams(subject)
		args = ownerParams
	}
	for i, p := range ownerParams {
		if slices.Contains(params, p) {
			bindings[p] = args[i]
		}
	}
}

// isEnumSubset reports whether the type is one enum of an open family, the
// only kind of resolved type argument a later argument can still widen.
func isEnumSubset(t *types.Type) bool {
	enum, isEnum := t.Kind.(types.EnumType)
	return isEnum && enum.Root != nil
}

// inferFromShapeConstraints closes inference over shape-constrained params:
// a param bound to a concrete type can determine others through its
// constraint's type arguments. In `count<A, I Iter<A>>(it I)` the argument
// binds I, and A occurs only inside I's constraint: each of the shape's fun
// signatures (under the constraint's arguments) unifies against the
// concrete type's same-named member. The receiver parameter is skipped: it
// is the constrained param itself, which the binding already covers.
//
// Reports whether a constraint it needed could not be read, which is what
// explains a type argument it left undetermined.
func (c *Checker) inferFromShapeConstraints( //nolint:funlen // one linear pass per constrained param
	bindings map[*types.Type]*types.Type, params []*types.Type,
) (rejected bool) {
	for _, p := range params {
		concrete, bound := bindings[p]
		if !bound {
			continue
		}
		shape := base.Cast[types.TypeParamType](p.Kind).Shape
		if shape == nil {
			continue
		}
		if isError(shape) {
			rejected = true
			continue
		}
		if argParam, argIsParam := concrete.Kind.(types.TypeParamType); argIsParam {
			// The argument is itself a type param of the enclosing generic.
			// It has no members to read, but its own constraint states the
			// same things. `IterToPipeIter(it)` inside `fun pipe<A, In
			// Iter<A>>` takes the struct's A from In's constraint that way.
			if argParam.Shape != nil {
				unifyTypeArg(c.reg, shape, argParam.Shape, bindings)
			}
			continue
		}
		baseType, _, isInstance := c.reg.InstanceArgs(shape)
		if !isInstance {
			baseType = shape
		}
		st, isShape := baseType.Kind.(types.ShapeType)
		if !isShape {
			continue
		}
		if hasRejectedFun(baseType) {
			// A signature is what an argument's member unifies against, and
			// this contract is missing one.
			rejected = true
		}
		// Methods live on the underlying type, not its ref form, so a param
		// bound to `&Buf<Int>` reads its members off Buf<Int>.
		lookup := concrete
		if ref, isRef := lookup.Kind.(types.RefType); isRef {
			lookup = ref.Elem
		}
		for _, f := range st.Funs {
			member, hasMember := c.info.FindMember(c.reg, lookup, f.Name)
			if !hasMember {
				continue
			}
			memberFun, memberIsFun := member.Decl.(*hir.Fun)
			if !memberIsFun {
				continue
			}
			if isError(member.Type) {
				// The member's own signature could not be read where it was
				// written, and it is the side of the unification that carries
				// the concrete types.
				rejected = true
				continue
			}
			sig, found := c.resolveShapeFun(shape, p, f.Name)
			if !found {
				continue
			}
			want := base.Cast[types.FunType](sig.Kind)
			// The member's declaration leaves its owner's params open
			// (`fun IterToPipeIter.next(it &mut IterToPipeIter) PipeIterVal<A>`).
			// Reading it off the concrete receiver binds them, without which
			// the shape's associated type would take the owner's own param
			// instead of what the receiver puts in it.
			got, isFun := c.resolveConcreteMemberType(memberFun, member.Type, lookup).Kind.(types.FunType)
			if !isFun || len(got.Params) != len(want.Params) {
				continue
			}
			unifyTypeArg(c.reg, want.Return, got.Return, bindings)
			for i := 1; i < len(want.Params); i++ {
				unifyTypeArg(c.reg, want.Params[i], got.Params[i], bindings)
			}
		}
	}
	return rejected
}

// unifyTypeArg unifies one parameter's generic type against a concrete
// argument type, binding every TypeParamType it meets. An already-bound
// param must agree, except that two enum types of one family unify to their
// shared open root. Concrete leaves must match exactly, coercions are the
// argument check's business, after substitution.
//
// A reference, slice or pointer unifies its element before comparing `mut`,
// so an argument that differs only in that still pins the params it names:
// `&Box<Int>` against `&mut Box<T>` binds T, and the argument check reports
// the missing `mut` as it would for a function that is not generic.
func unifyTypeArg(
	reg *types.Registry, pattern *types.Type, got *types.Type, bindings map[*types.Type]*types.Type,
) bool {
	switch pk := pattern.Kind.(type) {
	case types.TypeParamType:
		bound, isBound := bindings[pattern]
		if !isBound {
			bindings[pattern] = got
			return true
		}
		if bound == got {
			return true
		}
		if isSameEnumFamily(bound, got) {
			bindings[pattern] = findEnumFamilyRoot(bound)
			return true
		}
		return false
	case types.RefType:
		gk, isRef := got.Kind.(types.RefType)
		return isRef && unifyTypeArg(reg, pk.Elem, gk.Elem, bindings) && pk.Mut == gk.Mut
	case types.SliceType:
		gk, isSlice := got.Kind.(types.SliceType)
		return isSlice && unifyTypeArg(reg, pk.Elem, gk.Elem, bindings) && pk.Mut == gk.Mut
	case types.PtrType:
		gk, isPtr := got.Kind.(types.PtrType)
		return isPtr && unifyTypeArg(reg, pk.Elem, gk.Elem, bindings) && pk.Mut == gk.Mut
	case types.ArrayType:
		gk, isArray := got.Kind.(types.ArrayType)
		return isArray && unifyTypeArg(reg, pk.Len, gk.Len, bindings) && unifyTypeArg(reg, pk.Elem, gk.Elem, bindings)
	case types.FunType:
		gk, isFun := got.Kind.(types.FunType)
		if !isFun || len(pk.Params) != len(gk.Params) {
			return false
		}
		for i, p := range pk.Params {
			if !unifyTypeArg(reg, p, gk.Params[i], bindings) {
				return false
			}
		}
		return unifyTypeArg(reg, pk.Return, gk.Return, bindings)
	case types.StructType, types.UnionType, types.ShapeType:
		pBaseType, pArgs, pIsInstance := resolveNominalArgs(reg, pattern)
		gBaseType, gArgs, gIsInstance := resolveNominalArgs(reg, got)
		if !pIsInstance || !gIsInstance {
			// Nothing generic on either side: the nominal type is its own
			// only match. This is where a plain shape self-mention lands.
			return pattern == got
		}
		if pBaseType != gBaseType || len(pArgs) != len(gArgs) {
			return false
		}
		for i, p := range pArgs {
			if !unifyTypeArg(reg, p, gArgs[i], bindings) {
				return false
			}
		}
		return true
	case types.AssocType:
		// A projection is something inference produces, never something it
		// reads: whatever the constrained param turns out to be fixes it. So
		// this position pins nothing, and pinning nothing must not stop the
		// positions that do. A wrong argument is still caught afterwards,
		// when the substituted signature meets it.
		return true
	default:
		return pattern == got
	}
}

// coerceReceiver rewrites a receiver's type into the shape its self
// parameter is spelled in, so inference sees the type the argument check
// will accept.
//
// A method call performs three coercions the type checker allows afterwards
// but plain unification would trip over: an implicit borrow (`p.sum()` on
// `fun Point.sum(p &Point)`), an auto-deref (a `&Point` receiver on `fun
// Point.sum(p Point)`), and dropping mutability (`&mut Box<Int>` reaching
// `fun Box.len(b &Box)`, `[]mut Int` reaching `fun Slice.copy(s []T)`).
// Only the outermost level is touched: everything below it must match as
// written.
func coerceReceiver(reg *types.Registry, param *types.Type, got *types.Type) *types.Type {
	switch pk := param.Kind.(type) {
	case types.RefType:
		gk, isRef := got.Kind.(types.RefType)
		if !isRef {
			return reg.Ref(got, pk.Mut, got.Origin)
		}
		if gk.Mut && !pk.Mut {
			return reg.Ref(gk.Elem, false, got.Origin)
		}
		return got
	case types.SliceType:
		gk, isSlice := got.Kind.(types.SliceType)
		if isSlice && gk.Mut && !pk.Mut {
			return reg.Slice(gk.Elem, false, got.Origin)
		}
		return got
	default:
		if gk, isRef := got.Kind.(types.RefType); isRef {
			return gk.Elem
		}
		return got
	}
}

// resolveNominalArgs splits a nominal type into its base type and type
// arguments, treating a base type as the instance of its own params.
//
// A method's self type is spelled `Box` inside `struct Box<T>` and resolves
// to the base type, so unifying it against a `Box<Int>` argument has to see
// it as `Box<T>`.
func resolveNominalArgs(reg *types.Registry, t *types.Type) (baseType *types.Type, args []*types.Type, ok bool) {
	if baseType, args, isInstance := reg.InstanceArgs(t); isInstance {
		return baseType, args, true
	}
	if params, isGeneric := reg.GenericParams(t); isGeneric {
		return t, params, true
	}
	return nil, nil, false
}

func findCalleeTypeArgs(callee hir.Expr) []hir.TypeExpr {
	switch callee := callee.(type) {
	case *hir.Ident:
		return callee.TypeArgs
	case *hir.FieldAccess:
		return callee.TypeArgs
	default:
		return nil
	}
}
