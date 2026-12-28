package check

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// This file enforces shape constraints. A constraint is checked wherever a
// type argument binds a constrained param: at a generic call (explicit or
// inferred args) and at a generic type instantiation. A concrete argument
// must provide every fun the shape declares (checkSatisfies), and a type-param
// argument must carry a constraint that covers the required shape
// (isTypeParamSatisfying), because the concrete type is not known while the
// enclosing generic body checks. Inside a generic body, member access
// through a constrained param resolves against the constraint's declared
// signatures (findShapeMemberBinding), and MIR lowering later resolves each
// instance's concrete member.
//
// The built-in `Enum` shape (declared in the prelude, no funs) is special:
// any enum type satisfies it, and it provides the associated type `T.Item`,
// the enum's backing integer (typeParamProjection).

// checkConstraints verifies resolved type arguments against their params'
// shape constraints, in order, stopping at the first failure. Every argument
// enters the substitution map first, so a constraint mentioning another param
// of the same declaration (`I Iter<A>`) is checked with A's argument in place.
// from skips the leading params without checking them, which is how a shape
// member's owner params are passed for substitution but not re-verified.
func (c *Checker) checkConstraints(
	params []*types.Type, args []*types.Type, from int, at hir.Node,
) (map[*types.Type]*types.Type, bool) {
	m := make(map[*types.Type]*types.Type, len(params))
	for i, p := range params {
		m[p] = args[i]
	}
	for i := from; i < len(params); i++ {
		tp := base.Cast[types.TypeParamType](params[i].Kind)
		if isError(args[i]) {
			// The argument could not be read where it was written, so there is
			// no type to hold to anything. The params beside it were read and
			// are still checked.
			continue
		}
		// A value parameter takes a value and a type parameter takes a type.
		if tp.Value != nil && !types.IsValue(args[i]) {
			c.errorf(at, "type argument %s must be a value, got %s", tp.Name, args[i])
			return nil, false
		}
		if tp.Value == nil && types.IsValue(args[i]) {
			c.errorf(at, "type argument %s must be a type, got %s", tp.Name, args[i])
			return nil, false
		}
		// A literal must fit the parameter's type, and a forwarded value
		// parameter must have been declared with that type, or a literal that
		// fit the forwarding declaration could reach this one.
		if tp.Value != nil && !isError(tp.Value) {
			switch ak := args[i].Kind.(type) {
			case types.ValueType:
				k := base.Cast[types.IntType](tp.Value.Kind)
				if ak.Value.Cmp(k.Min) < 0 || ak.Value.Cmp(k.Max) > 0 {
					c.errorf(at, "literal %s out of range for %s", ak.Value, tp.Value)
					return nil, false
				}
			case types.TypeParamType:
				if ak.Value != tp.Value && !isError(ak.Value) {
					c.errorf(at, "type mismatch: expected %s, got %s", tp.Value, ak.Value)
					return nil, false
				}
			}
		}
		// A `sync` param promises that whatever binds it is safe to share
		// across threads, and the declaration's body relies on the promise.
		// The answer is read off the fields of the argument, which are not
		// all known while declaring (see checkPendingConstraints).
		if tp.Sync && !c.declaring && !c.isSync(args[i]) {
			c.errorf(at, "type argument %s must be sync, got %s", tp.Name, args[i])
			return nil, false
		}
		if tp.Shape == nil {
			continue
		}
		if !c.checkSatisfies(args[i], c.reg.Substitute(tp.Shape, m), at) {
			return nil, false
		}
	}
	return m, true
}

// PendingConstraint is a set of type arguments written in a declaration, which
// checkPendingConstraints holds to the constraints of their params. Instance
// is the type they were written for, nil for the default of a type param.
type PendingConstraint struct {
	Instance *types.Type
	Params   []*types.Type
	Args     []*types.Type
	At       hir.Node
}

// checkPendingConstraints checks the type arguments that the declarations of a
// module or a block are written with.
//
// Whether a type satisfies a shape is read off the signatures of its methods,
// and those name types themselves. So every declaration is read first, and
// only then is any constraint checked. That way the order of the declarations
// does not matter:
//
//	struct Client { w Wrap<Conn> }   -- Wrap<R Reader> asks for Conn.read
//	fun Conn.read(c &mut Conn, ..)   -- which is declared down here
//
// There are two rounds, because the shapes also settle the associated types,
// and a field may have one as its type (`peeked S.Item`). `sync` is read off
// the fields, so it has to wait for the second round.
func (c *Checker) checkPendingConstraints(declared []TypeDecl) {
	isViolated := func(d PendingConstraint) bool {
		if _, ok := c.checkConstraints(d.Params, d.Args, 0, d.At); ok {
			return false
		}
		// Whatever names this instance already holds the type itself, so the
		// type becomes the error type. Its uses then stay quiet about a
		// mistake that is reported here.
		if _, _, isInstance := c.reg.InstanceArgs(d.Instance); isInstance {
			d.Instance.Kind = types.ErrorType{Name: types.Display(d.Instance)}
		}
		return true
	}
	c.pendingConstraints = slices.DeleteFunc(c.pendingConstraints, isViolated)
	// A struct can contain itself through an associated type.
	c.checkFiniteSizes(declared)
	c.reg.UpdateInstances()
	c.declaring = false
	for _, d := range c.pendingConstraints {
		isViolated(d)
	}
	c.pendingConstraints = nil
}

// checkSatisfies reports whether one type argument satisfies a shape
// constraint, and diagnoses why it does not.
//
// The one verdict it reaches silently is a shape one of whose signatures
// could not be read where it was written: nothing can be held to that
// signature, so nothing was, and the name that does not exist is reported at
// the shape's own declaration. Everything reading this has to go on reporting
// for itself all the same, because the reader is told only that.
func (c *Checker) checkSatisfies(arg *types.Type, constraint *types.Type, at hir.Node) bool {
	if isError(arg) || isError(constraint) {
		// One side could not be read at all where it was written: either the
		// type that is supposed to provide the contract, or the contract
		// itself. There is nothing left to hold anything to, and reporting
		// "does not satisfy" would sink every use of the declaration for a
		// mistake already reported elsewhere. A side with an unknown type in
		// one CORNER of it (`Show<Nope>`, `Box<Nope>`) is not that: which
		// methods a shape declares and which ones a type has are both settled
		// by their declarations, and only the comparisons that would have to
		// read the unknown corner stand down, one slot at a time.
		return true
	}
	if tp, isParam := arg.Kind.(types.TypeParamType); isParam {
		return c.isTypeParamSatisfying(tp, arg, constraint, at)
	}
	baseType, args, _ := c.resolveConstraintBaseType(constraint)
	if c.isEnumShape(baseType) {
		return c.satisfiesEnum(arg, baseType, args, at)
	}
	// Methods live on the underlying type, not its ref form.
	lookup := arg
	if ref, isRef := lookup.Kind.(types.RefType); isRef {
		lookup = ref.Elem
	}
	decl := base.Cast[*hir.Shape](c.typeDecls[baseType])
	// associated carries shape-param values inferred from one member's
	// signature into the next, so every member must agree on them.
	associated := map[*types.Type]*types.Type{}
	rejected := false
	for _, f := range decl.Funs {
		satisfied, unreadable := c.satisfiesFun(arg, lookup, baseType, args, f, associated, at)
		if unreadable {
			// This signature could not be read where it was written, so
			// nothing beyond what satisfiesFun already checked without it
			// can be held against the type. The other funs are separate
			// requirements and are still checked.
			rejected = true
			continue
		}
		if !satisfied {
			return false
		}
	}
	// What this type's methods implied belongs to the type: it reads the same
	// wherever the type turns up, so it is recorded here, where it was found,
	// rather than at whichever use site reached it first.
	for assoc, value := range associated {
		c.reg.UpdateAssocValue(lookup, assoc, value)
	}
	// A shape may constrain its own associated type (`shape Holder<Inner
	// Cell>`), and nothing else ever checks that: the use site writes
	// `H.Inner.Value` and never names the type Inner came out as. Checking it
	// here also records what THAT type fixes its own associated types to,
	// which is what the rest of a chained projection resolves through.
	for _, p := range c.shapeParams[baseType] {
		value, inferred := associated[p]
		constraint, isConstrained := resolveConstraint(p)
		if !inferred || !isConstrained {
			continue
		}
		key := [2]*types.Type{value, constraint}
		if c.satisfying[key] {
			continue // already in progress further up, assume it holds
		}
		c.satisfying[key] = true
		ok := c.checkSatisfies(value, constraint, at)
		delete(c.satisfying, key)
		if !ok {
			return false
		}
	}
	// A skipped fun is a requirement nothing was checked against, and it may
	// have been the one that fixes an associated type. Reporting the shape as
	// satisfied would hand every use of that projection a type parameter no
	// argument ever replaces, so it does not satisfy, and the reason was
	// reported where the signature was written.
	return !rejected
}

// satisfiesFun verifies that lookup provides one fun the shape declares.
// arg is the original argument (only its display differs from lookup, which
// has any ref stripped).
//
// unreadable is true when a signature could not be read where it was written,
// on either side, which leaves every rule below it with nothing to check. The
// rules above it read the two declarations rather than their types, so they
// are applied and reported first: whether the type has a method by this name
// at all, and whether the two agree about being public.
func (c *Checker) satisfiesFun( //nolint:gocognit,funlen // linear per-rule checks
	arg *types.Type, lookup *types.Type, baseType *types.Type, args []*types.Type,
	f *hir.Fun, associated map[*types.Type]*types.Type, at hir.Node,
) (satisfied bool, unreadable bool) {
	shapeName := base.Cast[types.ShapeType](baseType.Kind).DeclName
	member, hasMember := c.info.FindMember(c.reg, lookup, f.Name.Name)
	var memberFun *hir.Fun
	if hasMember {
		memberFun, _ = member.Decl.(*hir.Fun)
	}
	if memberFun == nil {
		c.errorf(at, "type %s does not satisfy shape %s: missing method %s", c.qualify(arg), shapeName, f.Name)
		return false, false
	}
	if f.Pub != memberFun.Pub {
		requirement := "must be public"
		if !f.Pub {
			requirement = "must not be public"
		}
		c.errorf(at, "type %s does not satisfy shape %s: method %s %s", c.qualify(arg), shapeName, f.Name, requirement)
		return false, false
	}
	declared := buildShapeFunType(baseType, f.Name.Name)
	memberType := c.resolveConcreteMemberType(memberFun, member.Type, lookup)
	if holdsError(declared) || holdsError(memberType) {
		// One of the two signatures could not be read where it was written,
		// so there is nothing to compare, and nothing this member could have
		// fixed the shape's params to can be read off it either.
		return false, true
	}
	// Infer the shape's params from the concrete signature (self bound to
	// lookup, params left open), so an instance argument the concrete type
	// contradicts reports as a whole-shape mismatch rather than a
	// method-signature diff.
	inferred := map[*types.Type]*types.Type{}
	maps.Copy(inferred, associated)
	raw := c.reg.Substitute(declared, c.buildShapeSubst(baseType, nil, lookup))
	unifyTypeArg(c.reg, raw, memberType, inferred)
	params := c.shapeParams[baseType]
	for i, p := range params {
		if i >= len(args) {
			break
		}
		if _, isParam := args[i].Kind.(types.TypeParamType); isParam {
			continue // an unbound associated type constrains nothing
		}
		if holdsError(args[i]) {
			continue // nothing to contradict, and the contradiction would name it back
		}
		bound, isBound := inferred[p]
		if isBound && bound != args[i] {
			c.errorf(at, "type mismatch: expected %s, got %s",
				c.qualify(c.reg.Instance(baseType, args, baseType.Origin)),
				c.formatShapeInferred(baseType, args, inferred))
			return false, false
		}
	}
	maps.Copy(associated, inferred)
	// The full expected signature: self bound to `arg`, params bound to the
	// instance arguments (or to what the members so far inferred for an
	// unbound one). Types are interned, so a match is pointer equality.
	//
	// If `arg` is a `&Foo`, every `Show` in the contract of `Show` stands for a
	// `&Foo`. A method that takes or returns a `Foo` there does not fit.
	m := c.buildShapeSubst(baseType, args, arg)
	for _, p := range params {
		if _, mapped := m[p]; !mapped {
			if bound, isBound := associated[p]; isBound {
				m[p] = bound
			}
		}
	}
	expected := c.reg.Substitute(declared, m)
	if argRef, argIsRef := arg.Kind.(types.RefType); argIsRef {
		// If `arg` is a `&Foo`, a `&Show` in the contract is a `&Foo` too and
		// not a `&&Foo`. A `&mut Show` is a `&mut Foo` only if `arg` is one,
		// because nothing may change a `Foo` through a `&Foo`.
		sig := base.Cast[types.FunType](expected.Kind)
		sig.Params = slices.Clone(sig.Params)
		for i, p := range base.Cast[types.FunType](declared.Kind).Params {
			if ref, isRef := p.Kind.(types.RefType); isRef && ref.Elem == baseType {
				sig.Params[i] = c.reg.Ref(lookup, ref.Mut && argRef.Mut, p.Origin)
			}
		}
		expected = c.reg.Fun(sig, expected.Origin)
	}
	if holdsError(expected) {
		// The instance's own type argument could not be read, and it is what
		// the contract puts into this signature. A fun of the contract that
		// never mentions that param is unaffected and is still compared.
		return false, true
	}
	if !c.isShapeSignatureProviding(expected, memberType) && !c.isGenericMemberProviding(memberFun, lookup, expected) {
		// Both sides are shown as they apply to THIS type, so the only thing
		// that differs between them is the thing that is wrong. Rendering the
		// contract with the shape as its own self type would show a second
		// difference the reader has to learn to ignore, and so would `sync`,
		// which is inferred and which a member is free to have when the
		// contract does not ask for it.
		c.errorf(at, "type %s does not satisfy shape %s: method %s has signature %s, expected %s",
			c.qualify(arg), shapeName, f.Name,
			c.qualify(c.resolveAsContractShows(memberType, expected)), c.qualify(expected))
		return false, false
	}
	// A member with type params of its own stands in with them bound to what
	// the shape fun demands, so its own constraints must hold for those
	// arguments: `fun Slice.eq<U HasEq>(s []U, other []U) Bool` provides eq
	// for `[]Rune` only when Rune has an eq of its own. The owner's params
	// lead the list and are not re-verified, the receiver's instance already
	// checked them.
	if own := len(memberFun.TypeParams); own > 0 {
		memberParams := c.info.FunTypeParams[memberFun]
		memberArgs, unpinned := c.info.BuildShapeMemberTypeArgs(c.reg, memberFun, lookup, expected)
		if unpinned != nil {
			c.errorf(at, "type %s does not satisfy shape %s: method %s has a type parameter %s "+
				"the contract does not determine",
				c.qualify(arg), shapeName, f.Name, types.Display(unpinned))
			return false, false
		}
		if _, ok := c.checkConstraints(memberParams, memberArgs, len(memberParams)-own, at); !ok {
			return false, false
		}
	}
	c.demandPreludeBody(memberFun)
	return true, false
}

// resolveAsContractShows drops the modifiers a member may carry that the contract
// does not ask for, so a signature comparison shows only what is wrong.
// `sync` is inferred, and a sync member satisfies a contract that does not
// demand sync, so printing it next to a contract without it invents a
// difference.
func (c *Checker) resolveAsContractShows(member *types.Type, contract *types.Type) *types.Type {
	mk, isFun := member.Kind.(types.FunType)
	ck, contractIsFun := contract.Kind.(types.FunType)
	if !isFun || !contractIsFun || !mk.Sync || ck.Sync {
		return member
	}
	mk.Sync = false
	return c.reg.Fun(mk, member.Origin)
}

// resolveConcreteMemberType is a member's signature as it applies to one receiver
// type.
//
// A method of a generic owner is declared once with the owner's params open
// (`fun IterToPipeIter.next(it &mut IterToPipeIter) PipeIterVal<A>`). Read
// off a receiver of type `IterToPipeIter<Int, R>` those params take the
// receiver's arguments. Satisfaction compares against that reading, not
// against the open declaration. A method with type params of its own that
// the receiver does not determine keeps them open, which is what
// isGenericMemberProviding then resolves.
func (c *Checker) resolveConcreteMemberType(member *hir.Fun, memberType *types.Type, lookup *types.Type) *types.Type {
	typeParams := c.info.FunTypeParams[member]
	if len(typeParams) == 0 {
		return memberType
	}
	if bindings := bindInstanceArgs(c.reg, typeParams, lookup); len(bindings) > 0 {
		return c.reg.Substitute(memberType, bindings)
	}
	sig, isFun := memberType.Kind.(types.FunType)
	if !isFun || len(sig.Params) == 0 {
		return memberType
	}
	bindings := map[*types.Type]*types.Type{}
	if !unifyTypeArg(c.reg, sig.Params[0], coerceReceiver(c.reg, sig.Params[0], lookup), bindings) {
		return memberType
	}
	return c.reg.Substitute(memberType, bindings)
}

// bindInstanceArgs binds the params of a member's owner to the arguments of the
// instance `t`. The result is empty if `t` is not an instance.
//
// They are read off the type and not off the receiver, because
// `fun Box.new() Box<T>` has none. The params of the owner lead `typeParams`.
func bindInstanceArgs(
	reg *types.Registry, typeParams []*types.Type, t *types.Type,
) map[*types.Type]*types.Type {
	bindings := map[*types.Type]*types.Type{}
	_, args, _ := reg.InstanceArgs(t)
	for i, arg := range args {
		bindings[typeParams[i]] = arg
	}
	return bindings
}

// isShapeSignatureProviding reports whether a concrete method signature can
// stand in for the signature a shape fun demands.
//
// The two need not be identical. Every parameter the shape promises to pass
// must be usable where the method's parameter stands, which is what lets
// `fun Slice.eq(s []Int, other []Int) Bool` satisfy an eq demanded of
// `[]mut Int`. A method on `&Sut` does not satisfy `fun Sut.yes(s Sut) void`,
// because a `Sut` is not a `&Sut`. The return type must match exactly:
// the caller reads the result at the type the shape declares. `sync`, a
// `noescape` parameter and a `nostore` parameter are directional like
// everywhere else: a shape asking for one needs a method promising it, a
// shape not asking takes either. A `noescape` return and a `nostore` return
// restrict whoever calls through the shape, so a method may mark its result
// only where the shape does.
func (c *Checker) isShapeSignatureProviding(expected *types.Type, member *types.Type) bool {
	if expected == member {
		return true
	}
	want, expectedIsFun := expected.Kind.(types.FunType)
	got, memberIsFun := member.Kind.(types.FunType)
	if !expectedIsFun || !memberIsFun {
		return false
	}
	if len(want.Params) != len(got.Params) || !c.isSameType(want.Return, got.Return) {
		return false
	}
	if (want.Sync && !got.Sync) || want.Unsafe != got.Unsafe || (got.NoescapeReturn && !want.NoescapeReturn) ||
		(got.NostoreReturn && !want.NostoreReturn) {
		return false
	}
	for i, promised := range want.Params {
		if (want.IsNoescape(i) && !got.IsNoescape(i)) || (want.IsNostore(i) && !got.IsNostore(i)) {
			return false
		}
		if !c.isAssignable(got.Params[i], promised) {
			return false
		}
	}
	return true
}

// isGenericMemberProviding reports whether a generic member can stand in for a
// shape fun of the given concrete signature.
//
// `fun Slice.fmt<U HasFmt>(s []U, sw &mut StrWriter) void` provides
// `HasFmt.fmt` for `[]mut Int` with U bound to Int, so satisfaction cannot
// compare the signatures for equality. Every type param of the member must
// come out bound, and the self parameter may differ by the coercions a
// method call performs. MIR lowering redoes this binding per instantiation
// (Info.ShapeMemberTypeArgs) to pick the concrete instance.
func (c *Checker) isGenericMemberProviding(member *hir.Fun, owner *types.Type, expected *types.Type) bool {
	params := c.info.FunTypeParams[member]
	if len(params) == 0 {
		return false
	}
	bindings := bindInstanceArgs(c.reg, params, owner)
	if !unifyShapeMember(c.reg, c.info.Funs[member], expected, bindings) {
		return false
	}
	for _, p := range params {
		if _, bound := bindings[p]; !bound {
			return false
		}
	}
	// Binding is deliberately permissive about the ref and mut differences a
	// call site smooths over, so the substituted signature still has to
	// provide what the shape demands.
	return c.isShapeSignatureProviding(expected, c.reg.Substitute(c.info.Funs[member], bindings))
}

// unifyShapeMember unifies a member's declared signature against the signature a
// shape fun demands and adds the member's type-param bindings to `bindings`. It
// returns false when the two cannot match.
//
// Every parameter is first coerced the way a call site would coerce an
// argument to that parameter, because satisfaction tolerates the same
// differences: `fun Slice.eq(s []U, other []U) Bool` must bind U to Int for
// an eq demanded of `[]mut Int`.
func unifyShapeMember(
	reg *types.Registry,
	member *types.Type,
	expected *types.Type,
	bindings map[*types.Type]*types.Type,
) bool {
	want, isFun := expected.Kind.(types.FunType)
	got, memberIsFun := member.Kind.(types.FunType)
	if !isFun || !memberIsFun || len(want.Params) != len(got.Params) {
		return false
	}
	for i, param := range got.Params {
		promised := want.Params[i]
		// If `T` is a `&Box<Int>`, a `&T` in the shape is a `&&Box<Int>`. The call
		// passes the inner reference on.
		if outer, isRef := promised.Kind.(types.RefType); isRef {
			if _, isNested := outer.Elem.Kind.(types.RefType); isNested {
				promised = outer.Elem
			}
		}
		if !unifyTypeArg(reg, param, coerceReceiver(reg, param, promised), bindings) {
			return false
		}
	}
	return unifyTypeArg(reg, got.Return, want.Return, bindings)
}

// BuildShapeMemberTypeArgs resolves the type arguments of a generic member that
// implements a shape fun for one concrete type.
//
// MIR lowering calls this once per instantiation, with `required` the shape
// fun's signature after the instance's substitution and `owner` the concrete
// type, so it can intern the member instance the call must reach. Satisfaction
// already verified that the member provides the shape fun
// (isGenericMemberProviding).
//
// The second result names a param the required signature does not pin, which
// happens for a method whose param appears nowhere in its own signature. That
// program is reported during checking, so only the checker ever sees one.
func (i *Info) BuildShapeMemberTypeArgs(
	reg *types.Registry, member *hir.Fun, owner *types.Type, required *types.Type,
) ([]*types.Type, *types.Type) {
	params := i.FunTypeParams[member]
	if len(params) == 0 {
		return nil, nil
	}
	bindings := bindInstanceArgs(reg, params, owner)
	if !unifyShapeMember(reg, i.Funs[member], required, bindings) {
		return nil, params[0]
	}
	args := make([]*types.Type, 0, len(params))
	for _, p := range params {
		bound, ok := bindings[p]
		if !ok {
			return nil, p
		}
		args = append(args, bound)
	}
	return args, nil
}

// BuildMemberTypeArgs resolves the type arguments a generic member is
// instantiated with for one concrete receiver type, in the order of
// FunTypeParams.
//
// A method of a generic declaration is declared once with the owner's params
// open (`fun SliceIter.next(it &mut SliceIter) ?T`), and the receiver pins
// them: read off a `SliceIter<Int>` receiver the tuple is [Int]. nil when
// the member declares no type params, or when the receiver leaves one of
// them open.
func (i *Info) BuildMemberTypeArgs(reg *types.Registry, member *hir.Fun, recv *types.Type) []*types.Type {
	params := i.FunTypeParams[member]
	if len(params) == 0 {
		return nil
	}
	sig, isFun := i.Funs[member].Kind.(types.FunType)
	if !isFun || len(sig.Params) == 0 {
		return nil
	}
	bindings := map[*types.Type]*types.Type{}
	if !unifyTypeArg(reg, sig.Params[0], coerceReceiver(reg, sig.Params[0], recv), bindings) {
		return nil
	}
	args := make([]*types.Type, 0, len(params))
	for _, p := range params {
		arg, bound := bindings[p]
		if !bound {
			return nil
		}
		args = append(args, arg)
	}
	return args
}

// satisfiesEnum implements the built-in Enum constraint: the argument must
// be an enum type (through one ref level, like method lookup). If the constraint
// is written as `Enum<I32>`, the enum must be backed by an I32.
func (c *Checker) satisfiesEnum(arg *types.Type, baseType *types.Type, args []*types.Type, at hir.Node) bool {
	t := arg
	if ref, isRef := t.Kind.(types.RefType); isRef {
		t = ref.Elem
	}
	enum, isEnum := t.Kind.(types.EnumType)
	if !isEnum {
		c.errorf(at, "type %s does not satisfy Enum: not an enum type", c.qualify(arg))
		return false
	}
	if len(args) == 0 || holdsError(args[0]) || isError(enum.Backing) {
		return true
	}
	if enum.Backing != args[0] {
		c.errorf(at, "type mismatch: expected %s, got %s",
			c.qualify(c.reg.Instance(baseType, args, baseType.Origin)),
			c.qualify(c.reg.Instance(baseType, []*types.Type{enum.Backing}, baseType.Origin)))
		return false
	}
	return true
}

// isTypeParamSatisfying checks a type-param argument against a shape
// constraint: with no concrete type to inspect, the argument's own constraint
// must cover the required shape. The body is checked once rather than per
// instantiation, so an unconstrained (or insufficiently constrained) param is
// reported at the forwarding call even when the callee never uses the
// constraint.
func (c *Checker) isTypeParamSatisfying(
	tp types.TypeParamType, arg *types.Type, constraint *types.Type, at hir.Node,
) bool {
	if tp.Shape == nil {
		c.errorf(at, "type parameter %s without a constraint does not satisfy shape %s",
			types.Display(arg), c.qualify(constraint))
		return false
	}
	if isError(tp.Shape) {
		// The param's own constraint could not be read where it was written.
		// Coverage comes from comparing the two contracts, and one of them
		// is missing.
		return false
	}
	if tp.Shape == constraint {
		return true
	}
	reqBaseType, _, _ := c.resolveConstraintBaseType(constraint)
	if c.isEnumShape(reqBaseType) {
		haveBaseType, _, _ := c.resolveConstraintBaseType(tp.Shape)
		if haveBaseType == reqBaseType {
			covering, _ := c.isShapeCovering(tp.Shape, constraint)
			if !covering && !holdsError(constraint) && !holdsError(tp.Shape) {
				c.errorf(at, "type mismatch: expected %s, got %s",
					types.Display(constraint), types.Display(tp.Shape))
			}
			return covering
		}
		c.errorf(at, "type parameter %s with constraint %s does not satisfy shape %s",
			types.Display(arg), c.qualify(tp.Shape), c.qualify(constraint))
		return false
	}
	covering, unreadable := c.isShapeCovering(tp.Shape, constraint)
	if covering {
		return true
	}
	if unreadable {
		// Every demand the two declarations settle holds, and what is left to
		// compare is a signature that could not be read where it was declared.
		// The reason was reported there, and the constraint the argument
		// carries is not what is wrong.
		return false
	}
	// Same method names but a visibility or type-argument conflict reads
	// better as "type mismatch" than the longer "does not satisfy" wording.
	if c.areShapeNamesCovering(tp.Shape, constraint) {
		// Both contracts declare the same methods, so what they disagree
		// about is an argument, and a required argument that could not be
		// read is one nothing can be held against.
		if !holdsError(constraint) && !holdsError(tp.Shape) {
			c.errorf(at, "type mismatch: expected %s, got %s",
				types.Display(constraint), types.Display(tp.Shape))
		}
		return false
	}
	c.errorf(at, "type parameter %s with constraint %s does not satisfy shape %s",
		types.Display(arg), c.qualify(tp.Shape), c.qualify(constraint))
	return false
}

// isShapeCovering reports whether constraint `have` guarantees everything shape
// `required` demands.
//
// Coverage is structural: shapes are contracts, so which declaration a shape
// came from and what it is called never matter. `have` covers
// `required` when, for every fun `required` declares, `have` declares one of
// the same name and visibility whose signature matches with the shapes' own
// type params standing in for whatever no argument pinned. Two shapes
// declared under different names or in different modules therefore cover
// each other whenever their funs agree.
//
//	shape Reader { fun Reader.read(r &Reader) Int }
//	shape Source { fun Source.read(r &Source) Int }   -- covers Reader
//
// Only the associated types of `required` may be left open. A bare `T Source` is
// covered by a `T Source<Int>`, but it does not cover one, because nothing is
// known about its own Item.
//
// unreadable is true when a signature could not be read where it was
// declared, on either side, which leaves the two contracts uncomparable.
func (c *Checker) isShapeCovering(have *types.Type, required *types.Type) (covering bool, unreadable bool) {
	haveBaseType, haveArgs, _ := c.resolveConstraintBaseType(have)
	reqBaseType, reqArgs, reqIsInstance := c.resolveConstraintBaseType(required)
	if haveBaseType == reqBaseType {
		// One shape against itself: only the arguments can disagree, which is
		// cheaper to compare directly than through the signatures. A bare mention
		// has no arguments.
		if !reqIsInstance {
			return true, false // a bare mention demands nothing of the associated types
		}
		return slices.Equal(haveArgs, reqArgs), false
	}
	return c.areShapeFunsMatching(haveBaseType, haveArgs, reqBaseType, reqArgs)
}

// areShapeFunsMatching checks every fun `required` declares against `have`'s
// fun of that name.
//
// Which funs each contract declares, and which of them are public, is read off
// the two declarations, so those two demands are applied first and hold
// whatever became of the signatures. A pair of signatures that could not be
// read is what unreadable reports: there is nothing to compare, so the
// contracts do not cover each other and nothing beyond that can be told.
func (c *Checker) areShapeFunsMatching(
	haveBaseType *types.Type, haveArgs []*types.Type,
	reqBaseType *types.Type, reqArgs []*types.Type,
) (matching bool, unreadable bool) {
	haveDecl := base.Cast[*hir.Shape](c.typeDecls[haveBaseType])
	reqDecl := base.Cast[*hir.Shape](c.typeDecls[reqBaseType])
	haveFuns := map[string]*hir.Fun{}
	for _, f := range haveDecl.Funs {
		haveFuns[f.Name.Name] = f
	}
	bindings := map[*types.Type]*types.Type{}
	for _, reqFun := range reqDecl.Funs {
		haveFun, present := haveFuns[reqFun.Name.Name]
		if !present || haveFun.Pub != reqFun.Pub {
			return false, false
		}
		// Both selves map to the base type of `have`, so only the types of the
		// contracts matter.
		reqType := c.reg.Substitute(
			buildShapeFunType(reqBaseType, reqFun.Name.Name), c.buildShapeSubst(reqBaseType, reqArgs, haveBaseType))
		haveType := c.reg.Substitute(
			buildShapeFunType(haveBaseType, haveFun.Name.Name), c.buildShapeSubst(haveBaseType, haveArgs, haveBaseType))
		if holdsError(reqType) || holdsError(haveType) {
			unreadable = true
			continue
		}
		reqSig := base.Cast[types.FunType](reqType.Kind)
		haveSig := base.Cast[types.FunType](haveType.Kind)
		if len(reqSig.Params) != len(haveSig.Params) {
			return false, false
		}
		// `noescape` and `nostore` are directional exactly as they are for a
		// method: whatever is called through `required` relies on its
		// promises, so `have` has to make each of them, and may mark a
		// result only where `required` does.
		if haveSig.NoescapeReturn && !reqSig.NoescapeReturn {
			return false, false
		}
		if haveSig.NostoreReturn && !reqSig.NostoreReturn {
			return false, false
		}
		for i := range reqSig.Params {
			if reqSig.IsNoescape(i) && !haveSig.IsNoescape(i) {
				return false, false
			}
			if reqSig.IsNostore(i) && !haveSig.IsNostore(i) {
				return false, false
			}
		}
		for i := range reqSig.Params {
			// A receiver may be a `&` where `required` has a `&mut`.
			if i == 0 && c.isAssignable(haveSig.Params[0], reqSig.Params[0]) {
				continue
			}
			if !unifyTypeArg(c.reg, reqSig.Params[i], haveSig.Params[i], bindings) {
				return false, false
			}
		}
		if !unifyTypeArg(c.reg, reqSig.Return, haveSig.Return, bindings) {
			return false, false
		}
	}
	for p, bound := range bindings {
		// In `fun f<N, T Box<Int>>(..)`, a `Cup<N>` is not covered. N is whatever
		// the caller of f picks, so it cannot be taken to be the Int.
		if p != bound && !slices.Contains(c.shapeParams[reqBaseType], p) {
			return false, false
		}
	}
	return !unreadable, unreadable
}

// areShapeNamesCovering reports whether `have` declares every fun name `required`
// declares, the trigger for the terser "type mismatch" wording.
func (c *Checker) areShapeNamesCovering(have *types.Type, required *types.Type) bool {
	haveBaseType, _, _ := c.resolveConstraintBaseType(have)
	reqBaseType, _, _ := c.resolveConstraintBaseType(required)
	haveDecl := base.Cast[*hir.Shape](c.typeDecls[haveBaseType])
	reqDecl := base.Cast[*hir.Shape](c.typeDecls[reqBaseType])
	names := map[string]bool{}
	for _, f := range haveDecl.Funs {
		names[f.Name.Name] = true
	}
	for _, f := range reqDecl.Funs {
		if !names[f.Name.Name] {
			return false
		}
	}
	return true
}

// findShapeMemberBinding resolves member access through a type param's shape
// constraint (`t.first()`, `T.zero()` under `T Shape`): the member's
// signature comes from the constraint, with the param itself as the self
// type. The binding's Decl is the shape's fun declaration, and MIR lowering
// resolves each instance's concrete member from it. A signature with a part
// that could not be read comes back like any other: what the contract wrote
// around that part still holds a call to account.
func (c *Checker) findShapeMemberBinding(param *types.Type, name string, at hir.Node) (*Binding, bool) {
	constraint, isConstrained := resolveConstraint(param)
	if !isConstrained {
		c.errorf(at, "unconstrained type parameter has no fields or methods: %s", param)
		return nil, false
	}
	if isError(constraint) {
		// The constraint could not be read where it was written, and it is
		// the only thing that states what this param has.
		return nil, false
	}
	sig, found := c.resolveShapeFun(constraint, param, name)
	if !found {
		baseType, _, _ := c.resolveConstraintBaseType(constraint)
		decl := base.Cast[*hir.Shape](c.typeDecls[baseType])
		available := make([]string, 0, len(decl.Funs))
		for _, f := range decl.Funs {
			available = append(available, f.Name.Name)
		}
		c.errorf(at, "shape %s (constraint on %s) has no member %s; available: %v",
			c.formatConstraint(constraint), param, name, available)
		return nil, false
	}
	baseType, _, _ := c.resolveConstraintBaseType(constraint)
	decl := base.Cast[*hir.Shape](c.typeDecls[baseType])
	for _, f := range decl.Funs {
		if f.Name.Name == name {
			return &Binding{Name: name, Type: sig, Decl: f, Mut: false, Module: c.module, Shape: param}, true
		}
	}
	panic(base.Errorf("shape %s resolved fun %s without a declaration", c.formatConstraint(constraint), name))
}

// resolveTypeParamProjection resolves `T.Name` in type position: one associated
// type of T's shape constraint. Writing the constraint out binds it directly
// (`T Source<Str>` makes T.Item mean Str); otherwise it stays a projection
// until the concrete type that satisfies the shape fixes it, which is what
// shape satisfaction records.
func (c *Checker) resolveTypeParamProjection(param *types.Type, name string, at hir.Node) (*types.Type, bool) {
	constraint, isConstrained := resolveConstraint(param)
	if !isConstrained {
		c.errorf(at, "type parameter %s is unconstrained: cannot project %s", types.Display(param), name)
		return c.reg.Error, false
	}
	if isError(constraint) {
		// The constraint could not be read where it was written, and an
		// associated type is something a contract declares.
		return c.reg.Error, false
	}
	baseType, args, isInstance := c.resolveConstraintBaseType(constraint)
	idx := -1
	for i, p := range c.shapeParams[baseType] {
		if base.Cast[types.TypeParamType](p.Kind).Name == name {
			idx = i
			break
		}
	}
	if idx < 0 {
		c.errorf(at, "unknown associated type: %s.%s", types.Display(param), name)
		return c.reg.Error, false
	}
	if isInstance {
		return args[idx], true
	}
	return c.reg.Assoc(param, c.shapeParams[baseType][idx], at.Origin()), true
}

// resolveConstraint is the shape constraint a type that is not yet known carries:
// a type param's own, and for an associated type the constraint its shape
// declared on it (`shape Holder<Inner Cell>` constrains Inner by Cell). That
// second one is what lets a projection be projected through again.
func resolveConstraint(t *types.Type) (*types.Type, bool) {
	var shape *types.Type
	switch k := t.Kind.(type) {
	case types.TypeParamType:
		shape = k.Shape
	case types.AssocType:
		shape = base.Cast[types.TypeParamType](k.Assoc.Kind).Shape
	}
	return shape, shape != nil
}

// resolveConstraintBaseType splits a constraint into the shape's base type
// and the instance arguments, isInstance false (and args nil) for a bare
// mention.
func (c *Checker) resolveConstraintBaseType(
	constraint *types.Type,
) (baseType *types.Type, args []*types.Type, isInstance bool) {
	baseType, args, isInstance = c.reg.InstanceArgs(constraint)
	if !isInstance {
		baseType = constraint
	}
	return baseType, args, isInstance
}

// isEnumShape reports whether the base type is the prelude's built-in `Enum`
// shape, identified by its declaration like every other prelude special.
// A shape a program declares under that name is an ordinary shape, so the
// test is where the declaration came from, not merely that it is nameless
// to the module table (a shape declared inside a block is too).
func (c *Checker) isEnumShape(baseType *types.Type) bool {
	decl, isShape := c.typeDecls[baseType].(*hir.Shape)
	return isShape && decl.Name.Name == "Enum" && isInPrelude(decl)
}

// buildShapeFunType is the shape's declared signature for one fun name.
// Callers take the name out of the shape's declaration, and completeShape
// recorded a signature for every name written there, so the lookup cannot
// miss. The result is the error type where the signature could not be read at
// the shape's declaration.
func buildShapeFunType(baseType *types.Type, name string) *types.Type {
	for _, f := range base.Cast[types.ShapeType](baseType.Kind).Funs {
		if f.Name == name {
			return f.Type
		}
	}
	panic(base.Errorf("shape %s has no fun %s", types.Display(baseType), name))
}

// hasRejectedFun reports whether any of the shape's declared funs has a
// signature that could not be read, which leaves that much of the contract
// unreadable. It counts wherever in the signature it sits, because that is
// the part a comparison would have to read.
func hasRejectedFun(baseType *types.Type) bool {
	return slices.ContainsFunc(base.Cast[types.ShapeType](baseType.Kind).Funs,
		func(f types.StructField) bool { return holdsError(f.Type) })
}

// qualify renders a type with its declaring module prefix (`test.Silent`),
// the form satisfaction diagnostics use. Prelude and block-local declarations
// stay bare.
func (c *Checker) qualify(t *types.Type) string {
	return types.DisplayWith(t, func(t *types.Type) string {
		if mod := c.findStructModule(t); mod != "" {
			return mod + "."
		}
		return ""
	})
}

// formatConstraint renders a constraint for diagnostics: an instance shows
// its arguments (`test.Source<Int>`), a bare generic shape its declared
// param names (`Enum<Item>`).
func (c *Checker) formatConstraint(constraint *types.Type) string {
	baseType, _, isInstance := c.resolveConstraintBaseType(constraint)
	if isInstance {
		return c.qualify(constraint)
	}
	name := c.qualify(baseType)
	params := c.shapeParams[baseType]
	if len(params) == 0 {
		return name
	}
	names := make([]string, 0, len(params))
	for _, p := range params {
		names = append(names, base.Cast[types.TypeParamType](p.Kind).Name)
	}
	return name + "<" + strings.Join(names, ", ") + ">"
}

// formatShapeInferred renders a shape instance with what the concrete
// type's members implied for each associated type, the "got" side of a
// whole-shape mismatch (`Source<Str>` against an expected `Source<Int>`).
func (c *Checker) formatShapeInferred(
	baseType *types.Type, args []*types.Type, inferred map[*types.Type]*types.Type,
) string {
	parts := make([]string, 0, len(args))
	for i, p := range c.shapeParams[baseType] {
		assoc := args[i]
		if bound, isBound := inferred[p]; isBound {
			assoc = bound
		}
		parts = append(parts, types.Display(assoc))
	}
	name := base.Cast[types.ShapeType](baseType.Kind).DeclName
	if len(parts) == 0 {
		return name
	}
	return fmt.Sprintf("%s<%s>", name, strings.Join(parts, ", "))
}
