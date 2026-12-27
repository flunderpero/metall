package check

import (
	"math/big"
	"slices"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// CheckedForIn is the checker's verdict on a for-in: the bindings MIR
// lowering creates locals for when it rewrites the loop (an index loop for
// arrays and slices, a next() loop for iterators). The element binding's
// Decl is the ForIn node itself, the index binding's Decl is the iterable
// expression, so the two become distinct locals.
type CheckedForIn struct {
	// Form is which loop this lowers to, fixed by the iterand's type here so
	// lowering never re-classifies it.
	Form ForInForm
	// Elem is the element binding: the element type for a value binding, a
	// `&`/`&mut` reference to it for a ref binding.
	Elem *Binding
	// Index is the optional loop-counter binding (Int), nil if absent.
	Index *Binding
	// Next is the next() declaration an iterator loop calls, nil for array
	// and slice loops. Also nil for a type-parameter iterand: its concrete
	// next resolves from the member table per instance, during lowering.
	Next *hir.Fun
	// NextTypeArgs are the type arguments Next is instantiated with, in the
	// order of Info.FunTypeParams, when Next belongs to a generic
	// declaration (`fun SliceIter.next(it &mut SliceIter) ?T` iterating a
	// `SliceIter<Int>` instantiates it with Int). Empty for a plain next.
	NextTypeArgs []*types.Type
	// BySlice is whether the loop takes its elements from next_slice()
	// instead of next(). NextSlice and NextSliceTypeArgs then say which
	// declaration that is, in the same way as Next and NextTypeArgs do.
	BySlice           bool
	NextSlice         *hir.Fun
	NextSliceTypeArgs []*types.Type
}

// ForInForm is which loop a for-in lowers to.
type ForInForm int

const (
	// ForInArray counts an index over the array's own place.
	ForInArray ForInForm = iota
	// ForInSlice counts an index over a copy of the slice header.
	ForInSlice
	// ForInIterator advances the iterator by calling next().
	ForInIterator
)

// Type `[a, b, c]`.
//
// An array or slice the context expects flows its element type into every
// element. Without one the first element gives the type and the rest must be
// assignable to it. A slice does so because the literal may be the array a
// subslice is taken of: `[1, 2][..]` where a `[]U8` is expected holds U8.
func (c *Checker) checkArrayLit(e *hir.ArrayLit, hint *types.Type) (*types.Type, bool) {
	if len(e.Elems) == 0 {
		c.errorf(e, "array literal cannot be empty")
		return c.reg.Error, false
	}
	var elem *types.Type
	if hint != nil {
		switch k := hint.Kind.(type) {
		case types.ArrayType:
			elem = k.Elem
		case types.SliceType:
			elem = k.Elem
		}
	}
	rest := e.Elems
	var first *types.Type
	firstOK := true
	if elem == nil {
		// The first element gives the array its element type. Where it is in
		// error, or diverges, the array has no element type and there is
		// nothing to hold the rest to.
		first, firstOK = c.check(e.Elems[0], nil)
		rest = e.Elems[1:]
		if firstOK && !isNever(first) {
			elem = first
			c.checkNocopy(e.Elems[0])
		}
	}
	for _, el := range rest {
		// Every element is checked. They are separate expressions, so an
		// error in one has nothing to do with the others.
		got, ok := c.check(el, elem)
		if !ok || elem == nil {
			continue
		}
		if !c.isAssignable(elem, got) {
			c.reportTypeMismatch(el, "array literal element type mismatch", elem, got)
		}
		c.checkNocopy(el)
	}
	if !firstOK {
		return c.reg.Error, false
	}
	if elem == nil {
		return first, true
	}
	return c.reg.Array(elem, c.reg.Value(big.NewInt(int64(len(e.Elems))), e.Origin()), e.Origin()), true
}

// Type `[N of v]` and the unsafe `[N uninit T]`.
func (c *Checker) checkArrayConstruct(e *hir.ArrayConstruct, hint *types.Type) (*types.Type, bool) {
	length, lengthOK := c.resolveLength(e.Len)
	if e.Elem != nil {
		elem, ok := c.resolveType(e.Elem)
		if !e.Unsafe {
			// Leaving the elements unwritten is what the keyword is required
			// for, and both are read off the form `[N uninit T]`, so an
			// unknown element type does not excuse a missing unsafe.
			c.errorf(e, "uninitialized array requires unsafe: write [N of v] to fill it")
			return c.reg.Error, false
		}
		if !ok || !lengthOK {
			return c.reg.Error, false
		}
		return c.reg.Array(elem, length, e.Origin()), true
	}
	if e.Unsafe {
		c.errorf(e, "unsafe applies only to an uninitialized array [N uninit T]")
		// The fill value is written out, so it is checked all the same. What
		// is wrong with the form around it has nothing to do with it.
		_, _ = c.check(e.Fill, nil)
		return c.reg.Error, false
	}
	// An array or slice the context expects flows its element type into the
	// fill value, so `[32 of 1]` against a `[32]U8` context fills with U8, not
	// Int, and so does `[32 of 1][..]` against a `[]U8` one.
	var elemHint *types.Type
	if hint != nil {
		switch k := hint.Kind.(type) {
		case types.ArrayType:
			elemHint = k.Elem
		case types.SliceType:
			elemHint = k.Elem
		}
	}
	val, ok := c.check(e.Fill, elemHint)
	if !ok || !lengthOK {
		return c.reg.Error, false
	}
	if isNever(val) {
		return val, true
	}
	// Every element is a copy of the one fill value, which is the one thing a
	// nocopy type rules out. What is copied is the value as written, before
	// it is wrapped into the element type: `[4 of None()]` copies a None.
	fill := c.info.Types[e.Fill]
	if !c.info.IsCopyable(c.reg, fill) {
		c.errorf(e, "cannot fill an array with nocopy type %s; use unsafe [N uninit T] and set each element",
			c.qualify(fill))
		return c.reg.Error, false
	}
	c.registerTypeParamCopies(c.funDecl, e.Span(), fill)
	return c.reg.Array(val, length, e.Origin()), true
}

// checkIndex types `xs[i]`: the subject must be an array or slice (possibly
// through one reference level) and the index an Int. The result is the
// element type.
func (c *Checker) checkIndex(e *hir.Index) (*types.Type, bool) {
	t, subjectOK := c.check(e.Subject, nil)
	elemContainer := t
	if ref, isRef := t.Kind.(types.RefType); isRef {
		elemContainer = ref.Elem
	}
	var elem *types.Type
	switch k := elemContainer.Kind.(type) {
	case types.ArrayType:
		elem = k.Elem
		subjectOK = subjectOK && c.checkNocopyTemporary(e.Subject)
	case types.SliceType:
		elem = k.Elem
	default:
		// Only a subject that read, and that does not leave the function
		// before it is indexed, can be held to being an array or a slice.
		if subjectOK && !isNever(t) {
			c.errorf(e.Subject, "not an array or slice: %s", t)
			subjectOK = false
		}
	}
	// The index is checked whatever the subject turned out to be. They are
	// separate expressions, so an error in one has nothing to do with the
	// other.
	intT, _ := c.reg.Builtin("Int")
	idx, indexOK := c.check(e.Index, intT)
	if indexOK && idx != intT {
		c.errorf(e.Index, "index type mismatch: expected Int, got %s", idx)
		indexOK = false
	}
	if isNever(t) {
		return t, true
	}
	if !subjectOK || !indexOK {
		return c.reg.Error, false
	}
	// Indexing yields the array's or slice's element type, so an unknown
	// element type is this expression's error too, exactly as reading a field
	// of unknown type is.
	return elem, !isError(elem)
}

// Type `xs[lo..hi]`, a slice of the subject's elements.
//
// Its mutability follows the subject: for an array the place's mutability
// (through a reference, the reference's), for a slice the slice type's own Mut
// (and-ed with the reference's when accessed through one).
func (c *Checker) checkSubSlice(e *hir.SubSlice, hint *types.Type) (*types.Type, bool) {
	// A slice the context expects says what the subject holds, so it reaches
	// the subject, where it gives an array written out right here its element
	// type: `[1, 2][..]` for a `[]U8` is an array of U8. Nothing else does: a
	// non-slice hint (say the union a `?[]U8` binding expects) must not
	// trigger coercions like union auto-wrap on the subject, which is never
	// that union.
	if hint != nil {
		if _, isSlice := hint.Kind.(types.SliceType); !isSlice {
			hint = nil
		}
	}
	t, subjectOK := c.check(e.Subject, hint)
	elemContainer := t
	var throughRef *types.RefType
	if ref, isRef := t.Kind.(types.RefType); isRef {
		throughRef = &ref
		elemContainer = ref.Elem
	}
	var elem *types.Type
	var mut bool
	switch k := elemContainer.Kind.(type) {
	case types.ArrayType:
		elem = k.Elem
		subjectOK = subjectOK && c.checkNocopyTemporary(e.Subject)
		if throughRef != nil {
			mut = throughRef.Mut
			break
		}
		isPlace, placeMut := c.isPlaceMutable(e.Subject)
		mut = placeMut
		if !isPlace {
			// An array written out right here has no place of its own. It
			// lands in the storage of the binding it initializes, so that
			// binding's mutability is the slice's, which is what HIR marks:
			//
			//	mut scratch = [48 of U8(0)][..]   -- []mut U8
			//	let sep = [U8('/')][..]           -- []U8
			//
			// Anything else that produced the array put it in storage of its
			// own, which the binding does not own, so a slice of it stays
			// immutable.
			mut = isMutArray(e.Subject)
		}
	case types.SliceType:
		elem = k.Elem
		mut = k.Mut
		if throughRef != nil {
			mut = throughRef.Mut && k.Mut
		}
	default:
		// Only a subject that read, and that does not leave the function
		// before it is sliced, can be held to being an array or a slice.
		if subjectOK && !isNever(t) {
			c.errorf(e.Subject, "not an array or slice: %s", t)
			subjectOK = false
		}
	}
	// The range is checked whatever the subject turned out to be. They are
	// separate expressions, so an error in one has nothing to do with the
	// other.
	_, rangeOK := c.check(e.Range, nil)
	if isNever(t) {
		return t, true
	}
	if !subjectOK || !rangeOK {
		return c.reg.Error, false
	}
	return c.reg.Slice(elem, mut, e.Origin()), true
}

// checkRangeLit types `a..b` / `a..=b` as a value of the prelude's Range
// struct. Bounds must be Int. Open bounds only parse inside a subslice,
// where checkSubSlice consumes them, so a range value always has both.
func (c *Checker) checkRangeLit(e *hir.RangeLit) (*types.Type, bool) {
	intT, _ := c.reg.Builtin("Int")
	ok := true
	for _, bound := range []hir.Expr{e.Lo, e.Hi} {
		if bound == nil {
			continue
		}
		// Both bounds are checked. They are separate expressions, so an error
		// in one has nothing to do with the other.
		got, boundOK := c.check(bound, intT)
		if !boundOK {
			ok = false
			continue
		}
		if got != intT {
			c.errorf(bound, "range bound must be Int, got %s", got)
		}
	}
	if !ok {
		return c.reg.Error, false
	}
	return c.resolveNamedType(e, "Range"), true
}

// checkForIn types `for x in xs`. Arrays and slices iterate by index, any
// other iterand uses the iterator protocol: a next() method returning ?T
// yields the elements (resolveForInNext). A `&`/`&mut` binding binds the
// element address and exists only for arrays and slices, and `&mut` requires
// mutable elements: a mutable array place or a `[]mut` slice. The optional
// second binding is the Int loop counter, which counts iterations on every
// form.
func (c *Checker) checkForIn(e *hir.ForIn) (*types.Type, bool) { //nolint:funlen // one pass over the loop's parts
	if r, isRange := e.Iter.(*hir.RangeLit); isRange && (r.Lo == nil || r.Hi == nil) {
		c.errorf(e.Iter, "for-in range requires both lower and upper bound")
		// The bound that was written is an expression of its own and reports
		// what is wrong inside it, whether or not the other one is there.
		_, _ = c.check(e.Iter, nil)
		return c.checkForInBodyAlone(e)
	}
	t, ok := c.check(e.Iter, nil)
	if !ok {
		return c.checkForInBodyAlone(e)
	}
	if isNever(t) {
		// Control leaves inside the header, so the loop has no iterand: there
		// is no element type to bind and nothing for lowering to walk.
		c.errorf(e.Iter, "cannot iterate over %s: control leaves before there is anything to iterate", t)
		return c.checkForInBodyAlone(e)
	}
	info := &CheckedForIn{
		Form: ForInArray, Elem: nil, Index: nil, Next: nil, NextTypeArgs: nil,
		BySlice: false, NextSlice: nil, NextSliceTypeArgs: nil,
	}
	var elem *types.Type
	var elemMut bool
	switch k := t.Kind.(type) {
	case types.ArrayType:
		if !c.checkNocopyTemporary(e.Iter) {
			return c.checkForInBodyAlone(e)
		}
		info.Form = ForInArray
		elem = k.Elem
		_, elemMut = c.isPlaceMutable(e.Iter)
	case types.SliceType:
		info.Form = ForInSlice
		elem = k.Elem
		elemMut = k.Mut
	default:
		info.Form = ForInIterator
		iterT := t
		isPlace, mut := c.isPlaceMutable(e.Iter)
		ref, throughRef := t.Kind.(types.RefType)
		if throughRef {
			iterT, isPlace, mut = ref.Elem, true, ref.Mut
		}
		var self *types.Type
		var found bool
		elem, self, found = c.resolveForInNext(e, iterT, info)
		if !found || !c.checkNocopyTemporary(e.Iter) {
			return c.checkForInBodyAlone(e)
		}
		selfRef, takesRef := self.Kind.(types.RefType)
		switch {
		case !takesRef && throughRef:
			c.reportTypeMismatch(e.Iter, "type mismatch", self, t)
			return c.checkForInBodyAlone(e)
		case !takesRef:
			// Every call of next() gets a copy of the iterator.
			if !c.info.IsCopyable(c.reg, t) {
				c.errorf(e.Iter, "cannot iterate over nocopy iterator %s: its next() takes it by value", c.qualify(t))
				return c.checkForInBodyAlone(e)
			}
			c.registerTypeParamCopies(c.funDecl, e.Iter.Span(), t)
		case selfRef.Mut && isPlace && !mut:
			c.errorf(e.Iter, "cannot iterate over immutable %s: its next() takes a %s", iterT, self)
		}
		// next_slice() takes elements out of the iterator before the body gets to
		// them. Whoever can still use the iterator would miss them after a `break`.
		if !isPlace {
			c.resolveForInNextSlice(e, t, elem, info)
		}
	}
	bindType := elem
	if e.Ref {
		if info.Form == ForInIterator {
			c.errorf(e, "for-in over an iterator cannot bind a reference; have next() yield one")
			return c.checkForInBodyAlone(e)
		}
		if e.Mut && !elemMut {
			c.errorf(e, "`for &mut` requires a mutable slice ([]mut T) or a mutable array, got %s", t)
			return c.checkForInBodyAlone(e)
		}
		bindType = c.reg.Ref(elem, e.Mut, e.Origin())
	} else {
		if !c.info.IsCopyable(c.reg, elem) {
			c.errorAt(e.Binding.Span,
				"cannot copy value of nocopy type %s; iterate by reference with `for &`", c.qualify(elem))
			return c.checkForInBodyAlone(e)
		}
		c.registerTypeParamCopies(c.funDecl, e.Binding.Span, elem)
	}
	info.Elem = &Binding{Name: e.Binding.Name, Type: bindType, Decl: e, Mut: false, Module: c.module, Shape: nil}
	if e.Index.Name != "" {
		intT, _ := c.reg.Builtin("Int")
		info.Index = &Binding{Name: e.Index.Name, Type: intT, Decl: e.Iter, Mut: false, Module: c.module, Shape: nil}
	}
	c.info.ForIns[e] = info
	c.enterScope()
	c.bind(e, info.Elem)
	if info.Index != nil {
		c.bind(e, info.Index)
	}
	c.checkLoopBody(e, e.Body)
	c.leaveScope()
	return c.reg.Void, true
}

// checkForInBodyAlone checks the body of a loop whose header is in error, and
// types the loop.
//
// The body is written beside the header and is an expression of its own, so it
// still reports what is wrong inside it, exactly as the branches of an `if`
// with a broken condition do. The element name binds to the error type, so a
// read of it hands that on instead of reporting an unknown name. The counter
// is an Int however the iterand turned out, since it counts iterations rather
// than elements.
func (c *Checker) checkForInBodyAlone(e *hir.ForIn) (*types.Type, bool) {
	c.enterScope()
	c.bind(e, &Binding{Name: e.Binding.Name, Type: c.reg.Error, Decl: e, Mut: false, Module: c.module, Shape: nil})
	if e.Index.Name != "" {
		intT, _ := c.reg.Builtin("Int")
		c.bind(e, &Binding{Name: e.Index.Name, Type: intT, Decl: e.Iter, Mut: false, Module: c.module, Shape: nil})
	}
	c.checkLoopBody(e, e.Body)
	c.leaveScope()
	return c.reg.Error, false
}

// resolveForInNext resolves the iterator protocol for a for-in whose iterand is
// neither array nor slice: t must have a next() method taking only the
// iterator and returning ?T. A concrete iterand resolves next through the
// ordinary member table and records the declaration for lowering. A
// type-parameter iterand resolves the signature through its shape
// constraint, and lowering finds each instantiation's concrete next. Returns
// the element type, which is the ?T union's payload, and the type of the
// parameter that takes the iterator.
func (c *Checker) resolveForInNext( //nolint:funlen // one linear pass over the protocol
	e *hir.ForIn, t *types.Type, info *CheckedForIn,
) (elem *types.Type, self *types.Type, ok bool) {
	var nextSig *types.Type
	// next is the declaration a concrete iterand's method resolves to, and
	// nil for a type-parameter iterand: which declaration runs follows from
	// the instance and is resolved during lowering, so there is none here to
	// instantiate or to demand a body from.
	var next *hir.Fun
	if tp, isParam := t.Kind.(types.TypeParamType); isParam {
		if tp.Shape == nil {
			c.errorf(e.Iter, "unconstrained type parameter has no fields or methods: %s", t)
			return nil, nil, false
		}
		if isError(tp.Shape) {
			// The constraint could not be read where it was written, and it is
			// the only thing that could state this param has a next().
			return nil, nil, false
		}
		sig, found := c.resolveShapeFun(tp.Shape, t, "next")
		if !found {
			c.errorf(e.Iter, "unknown field: %s.next", t)
			return nil, nil, false
		}
		nextSig = sig
		c.shapeUses = append(c.shapeUses, ShapeUse{Self: t, Sig: sig, Name: "next", In: c.funDecl})
	} else {
		b, found := c.info.FindMember(c.reg, t, "next")
		if found {
			next, _ = b.Decl.(*hir.Fun)
		}
		if next == nil {
			c.errorf(e.Iter, "unknown field: %s.next", t)
			return nil, nil, false
		}
		info.Next = next
		nextSig = b.Type
	}
	if params := c.info.FunTypeParams[next]; len(params) > 0 {
		// next() belongs to a generic declaration (`fun SliceIter.next(it
		// &mut SliceIter) ?T`). The iterand pins every param, which gives
		// both the element type here and the instance lowering has to call.
		info.NextTypeArgs = c.info.BuildMemberTypeArgs(c.reg, next, t)
		if info.NextTypeArgs == nil {
			c.errorf(e.Iter, "cannot iterate over %s: its next() is generic in more than the iterator",
				c.qualify(t))
			return nil, nil, false
		}
		m := make(map[*types.Type]*types.Type, len(params))
		for i, p := range params {
			m[p] = info.NextTypeArgs[i]
		}
		nextSig = c.reg.Substitute(nextSig, m)
		c.genericUses = append(c.genericUses,
			GenericUse{Fun: next, Args: info.NextTypeArgs, At: e.Iter, In: c.funDecl})
	}
	c.demandPreludeBody(next)
	ft := base.Cast[types.FunType](nextSig.Kind)
	// A loop is driven by a return that says both what an element is and
	// that there is none, which is an instance of a generic union listing its
	// own first type argument among its variants (?T, in every real program).
	// A union that does not list it (possible when the parameter goes unused)
	// cannot drive one. Which variant that is stays open here: an instance
	// can leave fewer variants than the declaration wrote, so lowering reads
	// it off the concrete next().
	yields := false
	if union, isUnion := ft.Return.Kind.(types.UnionType); isUnion && len(union.TypeArgs) > 0 {
		yields = slices.Contains(union.Variants, union.TypeArgs[0])
	}
	if !yields {
		if isError(ft.Return) {
			// The return type could not be read where next() was written, and
			// it is the only thing that states what this loop yields. A type
			// that is unknown only in a corner of itself still reads: whether
			// it is an optional at all comes off its outermost form.
			return nil, nil, false
		}
		c.errorf(e.Iter, "cannot iterate over %s: its next() must return an optional ?T", t)
		return nil, nil, false
	}
	if len(ft.Params) != 1 {
		c.errorf(e.Iter, "cannot iterate over %s: its next() must take exactly one parameter, the iterator", t)
		return nil, nil, false
	}
	return base.Cast[types.UnionType](ft.Return.Kind).TypeArgs[0], ft.Params[0], true
}

// resolveForInNextSlice decides whether a for-in over the iterator t takes its
// elements from next_slice(), see the shape ChunkedIter in the prelude.
//
// This is an optimization, so it has no diagnostics. A method that has the
// name but not the signature is a method like any other, and the loop calls
// next(). The method is looked up like next(): on a concrete iterand by its
// name, on a type parameter in the shape that constrains it.
func (c *Checker) resolveForInNextSlice(e *hir.ForIn, t *types.Type, elem *types.Type, info *CheckedForIn) {
	const name = "next_slice"
	var sig *types.Type
	var fun *hir.Fun
	var typeArgs []*types.Type
	tp, isParam := t.Kind.(types.TypeParamType)
	if isParam {
		shapeSig, found := c.resolveShapeFun(tp.Shape, t, name)
		if !found {
			return
		}
		sig = shapeSig
	} else {
		b, found := c.info.FindMember(c.reg, t, name)
		if !found {
			return
		}
		method, isFun := b.Decl.(*hir.Fun)
		if !isFun {
			return
		}
		fun, sig = method, b.Type
		if params := c.info.FunTypeParams[fun]; len(params) > 0 {
			typeArgs = c.info.BuildMemberTypeArgs(c.reg, fun, t)
			if typeArgs == nil {
				return
			}
			m := make(map[*types.Type]*types.Type, len(params))
			for i, p := range params {
				m[p] = typeArgs[i]
			}
			sig = c.reg.Substitute(sig, m)
		}
	}
	ft, isFunType := sig.Kind.(types.FunType)
	if !isFunType || ft.Unsafe || len(ft.Params) != 1 {
		return
	}
	recv, isRef := ft.Params[0].Kind.(types.RefType)
	if !isRef || !recv.Mut || recv.Elem != t {
		return
	}
	union, isUnion := ft.Return.Kind.(types.UnionType)
	if !isUnion || len(union.TypeArgs) == 0 || !slices.Contains(union.Variants, union.TypeArgs[0]) {
		return
	}
	if slice, isSlice := union.TypeArgs[0].Kind.(types.SliceType); !isSlice || slice.Elem != elem {
		return
	}
	info.BySlice = true
	if isParam {
		c.shapeUses = append(c.shapeUses, ShapeUse{Self: t, Sig: sig, Name: name, In: c.funDecl})
		return
	}
	info.NextSlice = fun
	info.NextSliceTypeArgs = typeArgs
	if len(typeArgs) > 0 {
		c.genericUses = append(c.genericUses, GenericUse{Fun: fun, Args: typeArgs, At: e.Iter, In: c.funDecl})
	}
	c.demandPreludeBody(fun)
}

// constness is whether an expression means the same thing at every place it is
// spliced into: yes, no, or undecided.
//
// Undecided is what a name that did not resolve leaves behind, whether it
// named a value or a type. Const-ness is read off what a name is bound to,
// never off how it is spelled, so an unknown name settles nothing. Calling it
// "not a constant" would send the author to const-ness when the fix is the
// name.
type constness int

const (
	constUndecided constness = iota
	constYes
	constNo
)

// combineConstness combines the const-ness of two parts an expression is built
// from. The whole is constant only when both parts are, it is not constant as
// soon as one part is not, and an undecided part leaves the whole undecided.
func combineConstness(a constness, b constness) constness {
	switch {
	case a == constNo || b == constNo:
		return constNo
	case a == constUndecided || b == constUndecided:
		return constUndecided
	default:
		return constYes
	}
}

// resolveConstness reports whether the expression means the same thing at
// every place it is spliced into.
//
// A module-level let and a parameter default are both written once and
// inlined at every use, so neither may read storage, call anything, or
// otherwise depend on when it runs. Literals, negation, arithmetic, enum
// variant references, construction, and reads of other module-level
// constants all qualify. Conservative by design: a false negative only
// reports a program that could have been accepted.
func (c *Checker) resolveConstness(e hir.Expr) constness { //nolint:funlen // one case per expression kind
	switch e := e.(type) {
	case *hir.IntLit, *hir.FloatLit, *hir.BoolLit, *hir.StrLit, *hir.RuneLit:
		return constYes
	case *hir.Ident:
		if _, isVariant := c.info.EnumVariantRefs[e]; isVariant {
			return constYes
		}
		b, bound := c.info.Bindings[e]
		if !bound {
			return constUndecided
		}
		if _, isGlobal := b.Decl.(*hir.GlobalLet); isGlobal {
			return constYes
		}
		return constNo
	case *hir.Unary:
		return c.resolveConstness(e.Operand)
	case *hir.Binary:
		return combineConstness(c.resolveConstness(e.LHS), c.resolveConstness(e.RHS))
	case *hir.RefExpr:
		// The address of a constant place is itself a constant. `&mut` never
		// is, because writing through it makes the value depend on when it is
		// read.
		if e.Mut {
			return constNo
		}
		return c.resolveConstness(e.Place)
	case *hir.FieldAccess:
		// A variant reference, a namespaced constant, or an imported constant
		// is reached through a field access whose subject is a type or a
		// module, neither of which is a value.
		if _, isVariant := c.info.EnumVariantRefs[e]; isVariant {
			return constYes
		}
		if m, isMember := c.info.FieldMembers[e]; isMember {
			if _, isGlobal := m.Decl.(*hir.GlobalLet); isGlobal {
				return constYes
			}
			return constNo
		}
		return c.resolveConstness(e.Subject)
	case *hir.Index:
		return combineConstness(c.resolveConstness(e.Subject), c.resolveConstness(e.Index))
	case *hir.SubSlice:
		return combineConstness(c.resolveConstness(e.Subject), c.resolveConstness(e.Range))
	case *hir.RangeLit:
		verdict := constYes
		if e.Lo != nil {
			verdict = combineConstness(verdict, c.resolveConstness(e.Lo))
		}
		if e.Hi != nil {
			verdict = combineConstness(verdict, c.resolveConstness(e.Hi))
		}
		return verdict
	case *hir.ArrayConstruct:
		if e.Fill == nil {
			return constNo
		}
		return c.resolveConstness(e.Fill)
	case *hir.ArrayLit:
		verdict := constYes
		for _, el := range e.Elems {
			verdict = combineConstness(verdict, c.resolveConstness(el))
		}
		return verdict
	case *hir.Construct:
		switch c.info.Types[e].Kind.(type) {
		case types.ErrorType:
			// The type being built is unknown, which settles nothing about
			// when its value is worked out, exactly as an unknown name does.
			return constUndecided
		case types.IntType, types.FloatType, types.StructType, types.UnionType, types.EnumType:
		default:
			return constNo
		}
		verdict := constYes
		for _, a := range e.Args {
			verdict = combineConstness(verdict, c.resolveConstness(a.Value))
		}
		return verdict
	default:
		return constNo
	}
}

// isMutArray reports whether an array written out at a use site has its own
// storage written through a slice of it (hir.ArrayLit.Mut).
func isMutArray(e hir.Expr) bool {
	switch e := e.(type) {
	case *hir.ArrayLit:
		return e.Mut
	case *hir.ArrayConstruct:
		return e.Mut
	default:
		return false
	}
}
