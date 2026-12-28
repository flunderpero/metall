package check

import (
	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// CheckedClosure is the checker's verdict on one closure literal: one entry
// per declared capture, in declaration order. MIR lowering builds the env
// struct from it, one field per entry.
type CheckedClosure struct {
	Captures []CheckedCapture
}

// One resolved capture: the binding the closure body sees (Inner, declared by
// the *hir.Capture, so its Decl carries name, mode, and span) and the enclosing
// binding it captures (Outer, whose storage the construction site reads or
// borrows).
//
// Outer is nil for a capture of an f-string, which holds the value of an
// interpolation and captures no binding.
type CheckedCapture struct {
	Inner *Binding
	Outer *Binding
}

// checkClosure types a closure literal as its fun type. An omitted param or
// return type fills in from a fun-type hint (the parameter the literal is
// passed to, a let's declared type). A hinted return that still contains a
// type param (a generic call still inferring its args) is instead inferred
// from the body, and the call's unification consumes the result. The body
// checks in a fun-boundary scope where only the declared captures and the
// params bind, so referencing any other enclosing local keeps the
// outer-scope error.
func (c *Checker) checkClosure(e *hir.Closure, hint *types.Type) (*types.Type, bool) { //nolint:funlen // one pass
	d := e.Fun
	// The fun type this literal was written for may be one that could not be
	// read where it was declared. Anything the literal leaves out would have
	// been filled in from there, so it stays the error type rather than sending
	// the reader off to write out a type that points at the wrong thing. The
	// captures and the body are written independently of that declaration and
	// still report for themselves.
	hintRejected := hint != nil && isError(hint)
	if hintRejected {
		hint = nil
	}
	var hintSig *types.FunType
	if hint != nil {
		if ft, isFun := hint.Kind.(types.FunType); isFun {
			hintSig = &ft
		}
	}
	params := make([]*types.Type, 0, len(d.Params))
	noescape := make([]bool, 0, len(d.Params))
	anyNoescape := false
	nostore := make([]bool, 0, len(d.Params))
	anyNostore := false
	for i, p := range d.Params {
		var paramType *types.Type
		ok := true
		if _, inferred := p.Type.(*hir.InferredType); inferred {
			switch {
			case hintSig != nil && i < len(hintSig.Params):
				paramType = hintSig.Params[i]
			case hintRejected:
				paramType, ok = c.reg.Error, false
			default:
				// The captures and the body are written out here and report
				// for themselves, so the parameter is kept with no type
				// rather than taking the literal down with it.
				c.errorf(p, "cannot infer type of parameter '%s'", p.Name)
				paramType, ok = c.reg.Error, false
			}
		} else {
			paramType, ok = c.resolveType(p.Type)
		}
		// A parameter whose type could not be read is kept, so the captures
		// and the body are still checked and still report what is wrong in
		// them. The rest resolve too: each names a type of its own.
		params = append(params, paramType)
		if p.Default != nil {
			// A literal is only ever called through its fun type, which carries
			// no defaults, so no call can leave this argument out. The value is
			// an expression of its own and is read all the same.
			c.errorf(p, "function literal parameters cannot have defaults: a fun value is called with every argument")
			_, _ = c.check(p.Default, nil)
		}
		// A literal written where a `noescape` or a `nostore` parameter is
		// expected adopts the annotation, exactly as it adopts the expected
		// parameter type. It is then checked against the promise like any
		// declaration, so adopting it asserts nothing:
		//
		//	fun with_lock(f fun(noescape nostore &mut Int) void) void { ... }
		//	with_lock(fun[](v &mut Int) void { ... })
		wanted := p.Noescape || (hintSig != nil && hintSig.IsNoescape(i))
		noescape = append(noescape, wanted)
		anyNoescape = anyNoescape || wanted
		wantedNostore := p.Nostore || (hintSig != nil && hintSig.IsNostore(i))
		nostore = append(nostore, wantedNostore)
		anyNostore = anyNostore || wantedNostore
		if ok {
			c.checkAllocatorNaming(p, p.Name.Name, p.Name.At, paramType)
		}
	}
	if !anyNoescape {
		noescape = nil
	}
	if !anyNostore {
		nostore = nil
	}
	if d.NostoreReturn && !d.NoescapeReturn {
		c.errorf(d.Return, "a result cannot be nostore without noescape")
	}
	var ret *types.Type
	inferRet := false
	if _, inferred := d.Return.(*hir.InferredType); inferred {
		switch {
		case hintSig != nil && c.reg.ContainsTypeParam(hintSig.Return):
			inferRet = true
		case hintSig != nil:
			ret = hintSig.Return
		case hintRejected:
			ret = c.reg.Error
		default:
			// The body is written out here and reports for itself, so the
			// literal is kept with no return type rather than the body going
			// unread.
			c.errorf(e, "cannot infer return type of function literal")
			ret = c.reg.Error
		}
	} else {
		var ok bool
		ret, ok = c.resolveType(d.Return)
		if ok && holdsAllocator(ret) {
			// A return type that resolved but broke a rule is as unusable as
			// one that did not resolve, and the body must not be held to it
			// either way.
			c.errorf(d.Return, "cannot return an allocator from a function")
			ret = c.reg.Error
		}
	}

	// Captures resolve in the enclosing scope, then bind afresh inside the
	// closure's own fun-boundary scope. A capture in error binds too, to
	// the error type, so the body's reads of the name hand it on instead of
	// reporting the name a second time.
	cc := &CheckedClosure{Captures: nil}
	inner := make([]*Binding, 0, len(e.Captures))
	for _, capture := range e.Captures {
		outer, capType, ok := c.resolveCapture(capture)
		if !ok {
			capType = c.reg.Error
		}
		binding := &Binding{
			Name:   capture.Name.Name,
			Type:   capType,
			Decl:   capture,
			Mut:    false,
			Module: c.module,
			Shape:  nil,
		}
		inner = append(inner, binding)
		if ok {
			cc.Captures = append(cc.Captures, CheckedCapture{Inner: binding, Outer: outer})
		}
	}

	c.enterScope()
	c.scope.funBoundary = true
	for _, binding := range inner {
		c.bind(e, binding)
	}
	for i, p := range d.Params {
		c.bind(p, &Binding{Name: p.Name.Name, Type: params[i], Decl: p, Mut: false, Module: c.module, Shape: nil})
	}
	// A closure body is a control scope of its own: a break inside it cannot
	// target a loop the literal sits in.
	if inferRet {
		// This type has no return type yet, so it must not reach the registry.
		prevFun := c.fun
		c.fun = &types.Type{ID: 0, Origin: e.Origin(), Kind: types.FunType{
			Params: params, Return: nil,
			Sync: c.isFunSync(d.Sync, cc.Captures), Unsafe: d.Unsafe,
			NoescapeParams: noescape, NostoreParams: nostore, NoescapeReturn: d.NoescapeReturn,
			NostoreReturn: d.NostoreReturn,
		}}
		body, ok := c.check(d.Body, nil)
		c.fun = prevFun
		c.leaveScope()
		if ok {
			c.checkNocopy(findLastExprOrBlock(d.Body))
		}
		c.settleMoves(d.Body)
		if !ok {
			// Nothing fixes the literal's return type, so there is no fun
			// type to hand the context.
			return c.reg.Error, false
		}
		type result struct {
			at    hir.Node
			value hir.Expr
			typ   *types.Type
		}
		results := []result{{findLastExprOrBlock(d.Body), d.Body, body}}
		tries := []*hir.Try{}
		hir.Walk(d.Body, func(n hir.Node) bool {
			switch n := n.(type) {
			case *hir.Closure, *hir.Fun:
				// What is in there leaves another function.
				return false
			case *hir.Try:
				if n.Else == nil {
					tries = append(tries, n)
				}
			case *hir.Return:
				got := c.info.Types[n.Value]
				if got != nil && !isError(got) {
					results = append(results, result{n, n.Value, got})
				}
			}
			return true
		})
		// The last expression and every `return` give the literal its return
		// type. If one of them is a union, the others are wrapped into it. A
		// `try` does not take part. It is held to the type that comes out.
		ret = body
		for _, r := range results {
			if _, isUnion := r.typ.Kind.(types.UnionType); isUnion {
				ret = r.typ
				break
			}
		}
		for _, r := range results {
			var joined bool
			ret, joined = c.unifyBranches(r.at, ret, c.resolveUnionAutoWrap(r.value, r.typ, ret))
			if !joined {
				return c.reg.Error, false
			}
		}
		for _, t := range tries {
			info, checked := c.info.Tries[t]
			if checked && !c.resolveTryPropagation(info, ret) {
				c.errorf(t, "a function literal that returns %s cannot return %s: write out its return type",
					ret, info.ErrType)
			}
		}
	} else {
		sig := c.reg.Fun(types.FunType{
			Params: params, Return: ret,
			Sync: c.isFunSync(d.Sync, cc.Captures), Unsafe: d.Unsafe,
			NoescapeParams: noescape, NostoreParams: nostore, NoescapeReturn: d.NoescapeReturn,
			NostoreReturn: d.NostoreReturn,
		}, e.Origin())
		prevFun := c.fun
		c.fun = sig
		got, ok := c.check(d.Body, ret)
		c.fun = prevFun
		c.leaveScope()
		// A body in error leaves the literal's declared type standing: the
		// signature is what the context reads, and it was written out here.
		// A void literal is held to it like a void function: a tail value
		// has nowhere to go.
		if ok && !c.isAssignable(ret, got) && !isNever(got) {
			c.reportTypeMismatch(findLastExprOrBlock(d.Body), "type mismatch", ret, got)
		}
		if ok && !isVoid(ret) {
			c.checkNocopy(findLastExprOrBlock(d.Body))
		}
		c.settleMoves(d.Body)
	}

	sig := c.reg.Fun(types.FunType{
		Params: params, Return: ret,
		Sync: c.isFunSync(d.Sync, cc.Captures), Unsafe: d.Unsafe,
		NoescapeParams: noescape, NostoreParams: nostore, NoescapeReturn: d.NoescapeReturn,
		NostoreReturn: d.NostoreReturn,
	}, e.Origin())
	c.info.Closures[e] = cc
	c.info.Funs[d] = sig
	// A capture is not part of the fun type, so where the context wants a
	// sync fun and a capture is all that stands in the way, a type mismatch
	// would show two types that differ in `sync` alone. The capture is what
	// has to change, and it is what is reported.
	if hintSig != nil && hintSig.Sync {
		asSync := base.Cast[types.FunType](sig.Kind)
		asSync.Sync = true
		capture, found := c.findUnsyncCapture(cc.Captures)
		if found && c.isAssignable(hint, c.reg.Fun(asSync, sig.Origin)) {
			c.errorf(capture.Inner.Decl, "capture `%s` keeps this function from being sync: "+
				"a sync function captures only sync values, by value", capture.Inner.Name)
			return sig, false
		}
	}
	// A literal that wrote its own signature out has that type whatever the
	// context required, so it reports it. A part of the signature that could
	// not be read travels as the error type, exactly as a declaration's does:
	// isAssignable takes anything for it, so nothing is held to it, while
	// everything else the literal states (how many parameters it takes, that
	// it is a fun at all) still reads at the call.
	return sig, true
}

// Resolve one declared capture in the enclosing scope: the binding whose
// storage the construction site reads or borrows, and the type the closure
// body sees it at (the binding's own type by value, a reference to it for a
// `&`/`&mut` capture).
//
// A capture of an f-string has no such binding. It holds the value of an
// interpolation, and its type is that value's.
func (c *Checker) resolveCapture(capture *hir.Capture) (*Binding, *types.Type, bool) {
	if capture.Interpolation != nil {
		// The interpolation is evaluated where the f-string stands, and its
		// value is kept the way a `let` keeps one.
		t, ok := c.check(capture.Interpolation, nil)
		if !ok || !c.checkNocopy(capture.Interpolation) {
			return nil, nil, false
		}
		return nil, t, true
	}
	outer, crossed, found := c.scope.lookupCrossing(capture.Name.Name)
	if !found {
		c.errorf(capture, "capture: symbol not defined: %s", capture.Name)
		return nil, nil, false
	}
	if crossed && isLocalBinding(outer) {
		c.errorf(capture, "cannot reference %q from outer scope", capture.Name)
		return nil, nil, false
	}
	if isError(outer.Type) {
		// The declaration this name resolves to has an error reported where
		// it was written, and capturing it hands the error type on.
		return nil, nil, false
	}
	// A captured fun is a fun value, so it carries the value restrictions.
	if c.isGenericFun(outer.Decl) {
		c.unsupported(capture, "generic functions as values")
		return nil, nil, false
	}
	if fun, isFun := outer.Decl.(*hir.Fun); isFun && fun.Builtin && fun.Owner.Name == "" && fun.Name.Name == "panic" {
		c.unsupported(capture, "panic as a value")
		return nil, nil, false
	}
	if _, isAlloc := outer.Type.Kind.(types.AllocatorType); isAlloc && capture.Mode != hir.CaptureByValue {
		c.errorf(capture, "allocator captures must be by value, not by reference")
		return nil, nil, false
	}
	switch capture.Mode {
	case hir.CaptureByValue:
		// A by-value capture copies the outer binding into the closure's
		// context, which leaves two owners of a nocopy value.
		if !c.info.IsCopyable(c.reg, outer.Type) {
			c.errorf(capture, "cannot copy value of nocopy type %s", c.qualify(outer.Type))
			return nil, nil, false
		}
		c.registerTypeParamCopies(c.funDecl, capture.Span(), outer.Type)
		return outer, outer.Type, true
	case hir.CaptureByRef:
		return outer, c.reg.Ref(outer.Type, false, capture.Origin()), true
	case hir.CaptureByMutRef:
		if !outer.Mut {
			c.errorf(capture, "cannot take mutable reference to immutable value")
			return nil, nil, false
		}
		return outer, c.reg.Ref(outer.Type, true, capture.Origin()), true
	}
	panic(base.Errorf("unknown capture mode %v", capture.Mode))
}

// isLocalBinding reports whether a binding names function-local storage: a
// let, a parameter, an allocator binding, a capture, or a match or for-in
// binding. Those are exactly the bindings a nested function can only reach by
// capturing them. Everything else (functions, globals, types, modules, enum
// variants) is reachable from any scope.
func isLocalBinding(b *Binding) bool {
	switch b.Decl.(type) {
	case *hir.Param, *hir.Capture:
		return true
	}
	// Every remaining local kind declares through an expression node: Let and
	// AllocatorLet directly, a match binding through its arm's Block, a
	// for-in binding through the ForIn (or its iterable, for the counter).
	_, isExpr := b.Decl.(hir.Expr)
	return isExpr
}
