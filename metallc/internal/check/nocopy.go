package check

import (
	"slices"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// A nocopy value has exactly one owner, so every use site that would
// duplicate it is reported here.
//
// Duplication is what the declaration forbids, not movement: a value that
// nothing else still owns may be handed on freely. An expression therefore
// falls into one of two groups. A FRESH value (a construction, a call
// result, an array built in place, a `try` of a fresh value) has no other
// owner yet and may be stored, passed, or captured. A PLACE (a name, a field
// read, an element read) is owned by whatever it was read out of, and reading
// it out again would leave two owners of one resource, which is exactly the
// mistake `nocopy` exists to catch. Borrowing a place with `&` is always fine:
// a reference is not a second owner.
//
// A name that owns its value is a place that can give it away. A by-value use
// of the name moves the value out of it, like a fresh value is handed on. The
// name holds nothing afterwards, so a use of it that may run after the move
// is the error:
//
//	let h = Handle(1)
//	h.peek()
//	take(h)               -- moves the value out of h
//	h.peek()              -- error: h was moved
//
// A field can give its value away too when structs hold it by value all the
// way from such a name. Nothing else owns the struct, so nothing else misses
// the field:
//
//	let pair = Pair(Handle(1), Handle(2))
//	take(pair.left)       -- moves the value out of pair.left
//	take(r.left)          -- error when r is a `&Pair`: a copy, r does not own the Pair

// checkNocopy reports an expression that would copy a value whose type forbids
// it, and returns whether the use is allowed.
//
// A by-value use of a name that owns its value, or of a field of such a name,
// is a move, which is allowed here.
func (c *Checker) checkNocopy(e hir.Expr) bool {
	allowed := true
	for _, copied := range c.findNocopyCopies(e, nil) {
		if c.recordMove(copied, copied.Span(), c.info.Types[copied]) {
			continue
		}
		allowed = c.checkCopy(copied.Span(), c.info.Types[copied]) && allowed
	}
	return allowed
}

// Report a nocopy value that is needed as a place although it is none, and
// return whether the use is allowed.
//
// Anything but a name, a field, an element or what a reference points at is
// stored in a temporary first, and storing it keeps the value the way a `let`
// does:
//
//	{ r.* }.bump()   -- bumps a temporary copy of r.*
//	&{ r.* }         -- points at a temporary copy of r.*
func (c *Checker) checkNocopyTemporary(e hir.Expr) bool {
	switch e.(type) {
	case *hir.Ident, *hir.FieldAccess, *hir.Deref, *hir.Index:
		return true
	}
	return c.checkNocopy(e)
}

// Report a nocopy value that a `match` or `try` takes by value out of a subject
// that goes on owning it, and return whether taking it is allowed.
//
// A fresh subject owns nothing afterwards. A name, a field, an element or what
// a reference points at still holds the value, so what was taken would be a
// second owner:
//
//	match r.* { case Res res: res.id }   -- r is a `&?Res`: res is a copy
//
// A subject that is a name owning its value, or a field of such a name, moves
// it into the binding, like any by-value use of it.
func (c *Checker) checkPayloadCopy(at base.Span, subject hir.Expr, t *types.Type) bool {
	copies := c.findNocopyCopies(subject, nil)
	if len(copies) == 0 || (len(copies) == 1 && c.recordMove(copies[0], at, t)) {
		return true
	}
	return c.checkCopy(at, t)
}

// A by-value use of a name that owns its value, or of a field of such a name.
type Move struct {
	// The function the use is written in, and where the value is taken.
	fun *hir.Fun
	at  base.Span
	// The type of what the use takes: the place's own, or the payload that a
	// `match` or a `try` takes out of it.
	t *types.Type
	// The position of the use among the copies a generic body makes.
	seq int
}

// Record a by-value use as a move, and report whether it is one.
//
// It is one when the use names a place whose name owns its value: the name
// itself, or a field that structs hold by value all the way from it.
//
// A `match` takes one payload per arm out of its subject, and a `try` takes
// the payload it yields and the one it hands back. The use is recorded with
// the payload that is hardest to copy: one that cannot be copied, before one
// that a type param may keep from being copied, before one that can.
func (c *Checker) recordMove(copied hir.Expr, at base.Span, t *types.Type) bool {
	place, _, isPlace := c.findPlace(copied)
	if !isPlace || !isOwnedName(place.name) {
		return false
	}
	if known, isKnown := c.moves[copied]; isKnown {
		copyable, knownCopyable := c.info.IsCopyable(c.reg, t), c.info.IsCopyable(c.reg, known.t)
		harder := (knownCopyable && !copyable) || (!c.mayBeNocopy(known.t) && c.mayBeNocopy(t))
		if !harder {
			return true
		}
	}
	c.copySeq++
	c.moves[copied] = Move{fun: c.funDecl, at: at, t: t, seq: c.copySeq}
	return true
}

// isOwnedName reports whether a binding owns its value: a local, a parameter,
// or a match or try-else binding. A global outlives every use of it, and a
// capture lives in a closure that may run again and read it once more. A
// for-in binding never holds a nocopy value: iterating one by value is
// refused.
func isOwnedName(b *Binding) bool {
	switch b.Decl.(type) {
	case *hir.Let, *hir.Param, *hir.Block:
		return true
	default:
		return false
	}
}

// Report a copy of a value whose type forbids it, and return whether the copy
// is allowed.
//
// A copy that a type param allows only by standing for a copyable type is
// registered instead, to be held against what each instance binds it to.
func (c *Checker) checkCopy(at base.Span, t *types.Type) bool {
	if !c.info.IsCopyable(c.reg, t) {
		c.errorAt(at, "cannot copy value of nocopy type %s", c.qualify(t))
		return false
	}
	c.registerTypeParamCopies(c.funDecl, at, t)
	return true
}

// Reports whether a value of the type may be duplicated.
//
// It may not for a declaration marked nocopy and for anything that contains
// one by value. A reference, a slice, or a raw pointer to a nocopy value is
// copyable: it duplicates the way to the value, never the value.
func (info *Info) IsCopyable(reg *types.Registry, t *types.Type) bool {
	switch k := t.Kind.(type) {
	case types.StructType:
		if info.isDeclaredNocopy(reg, t) {
			return false
		}
		for _, f := range k.Fields {
			if !info.IsCopyable(reg, f.Type) {
				return false
			}
		}
		return true
	case types.UnionType:
		if info.isDeclaredNocopy(reg, t) {
			return false
		}
		for _, v := range k.Variants {
			if !info.IsCopyable(reg, v) {
				return false
			}
		}
		return true
	case types.ArrayType:
		return info.IsCopyable(reg, k.Elem)
	default:
		return true
	}
}

// Reports whether a value of the type may be one that cannot be copied.
//
// Either IsCopyable does not hold for it, or it holds a type param by value,
// whose argument decides that for each instance.
func (c *Checker) mayBeNocopy(t *types.Type) bool {
	return !c.info.IsCopyable(c.reg, t) || len(findHeldTypeParams(t, nil)) > 0
}

// Find the type params and associated types a value of the type holds by
// value, whose arguments decide whether IsCopyable holds for an instance.
func findHeldTypeParams(t *types.Type, found []*types.Type) []*types.Type {
	switch k := t.Kind.(type) {
	case types.TypeParamType, types.AssocType:
		return append(found, t)
	case types.StructType:
		for _, f := range k.Fields {
			found = findHeldTypeParams(f.Type, found)
		}
		return found
	case types.UnionType:
		for _, v := range k.Variants {
			found = findHeldTypeParams(v, found)
		}
		return found
	case types.ArrayType:
		return findHeldTypeParams(k.Elem, found)
	default:
		return found
	}
}

// Reports whether the declaration a nominal type came from carries the nocopy
// keyword.
//
// A generic instance inherits the answer from the base type it came from.
func (info *Info) isDeclaredNocopy(reg *types.Registry, t *types.Type) bool {
	if info.Nocopy[t] {
		return true
	}
	baseType, _, isInstance := reg.InstanceArgs(t)
	return isInstance && info.Nocopy[baseType]
}

// Find the parts of an expression that would copy a nocopy value out of
// something that goes on owning it, and append them to found.
//
// A part counts only when its own type, the type it has before the context
// wraps it into a union, is nocopy or holds a type param that may stand for a
// nocopy type: `OpenErr.denied` returned from a function returning `!Handle`
// is a copyable enum value. A construction, a call result and an array built
// here are fresh, a `try` has checked its own payload, and an expression that
// never produces a value hands nothing on. A block, an `if`, a `match` and a
// `when` hand on what their branches produce, so each branch is a part of
// its own:
//
//	let h = if ok { Handle(1) } else { return Handle(2) }   -- fresh
//	let h = if ok { r.* } else { Handle(2) }                -- copies r.*
func (c *Checker) findNocopyCopies(e hir.Expr, found []hir.Expr) []hir.Expr {
	t := c.info.Types[e]
	if isNever(t) || !c.mayBeNocopy(t) {
		return found
	}
	switch e := e.(type) {
	case *hir.Construct, *hir.Call, *hir.ArrayConstruct:
		return found
	case *hir.ArrayLit:
		// The array itself is built here whatever its elements are. Each
		// element is checked where it is written, so the aggregate never
		// reports a copy its parts did not.
		return found
	case *hir.Try:
		// The try checks taking its payload out of the subject where it is
		// written, so what it hands on is accounted for already.
		return found
	case *hir.Block:
		if len(e.Exprs) == 0 {
			return found
		}
		return c.findNocopyCopies(e.Exprs[len(e.Exprs)-1], found)
	case *hir.If:
		found = c.findNocopyCopies(e.Then, found)
		if e.Else == nil {
			return found
		}
		return c.findNocopyCopies(e.Else, found)
	case *hir.Match:
		for _, arm := range e.Arms {
			found = c.findNocopyCopies(arm.Body, found)
		}
		if e.Else == nil {
			return found
		}
		return c.findNocopyCopies(e.Else.Body, found)
	case *hir.ValueWhen:
		for _, arm := range e.Arms {
			found = c.findNocopyCopies(arm.Body, found)
		}
		if e.Else == nil {
			return found
		}
		return c.findNocopyCopies(e.Else, found)
	}
	return append(found, e)
}

// A type param, or an associated type reached through one, that a generic
// body copies a value of, and where it first does.
type TypeParamCopy struct {
	Held *types.Type
	At   base.Span
	// When the checker found the copy, which decides which one is first.
	seq int
}

// One generic function instantiated with Args, in FunTypeParams order, where
// At is written inside the body of In (nil outside any).
type GenericUse struct {
	Fun  *hir.Fun
	Args []*types.Type
	At   hir.Node
	In   *hir.Fun
}

// A member named through the shape constraint of Self, a type param or an
// associated type, inside the body of In. Sig is the shape fun's signature
// for Self.
type ShapeUse struct {
	Self *types.Type
	Sig  *types.Type
	Name string
	In   *hir.Fun
}

// Register where fun's body copies a value of type t for each type param or
// associated type t holds by value, keeping the first copy of each, and return
// whether one was new.
func (c *Checker) registerTypeParamCopies(fun *hir.Fun, at base.Span, t *types.Type) bool {
	c.copySeq++
	return c.registerTypeParamCopiesAt(fun, at, t, c.copySeq)
}

// Register a copy like registerTypeParamCopies does, for one found when seq was
// counted. That may be before a copy registered already, which it then
// replaces as the first.
func (c *Checker) registerTypeParamCopiesAt(fun *hir.Fun, at base.Span, t *types.Type, seq int) bool {
	registered := false
	for _, held := range findHeldTypeParams(t, nil) {
		i := slices.IndexFunc(c.typeParamCopies[fun], func(p TypeParamCopy) bool { return p.Held == held })
		switch {
		case i < 0:
			c.typeParamCopies[fun] = append(c.typeParamCopies[fun], TypeParamCopy{Held: held, At: at, seq: seq})
			registered = true
		case seq < c.typeParamCopies[fun][i].seq:
			c.typeParamCopies[fun][i] = TypeParamCopy{Held: held, At: at, seq: seq}
		}
	}
	return registered
}

// Register the copies a generic body makes by handing its type params on to
// another generic.
//
// `f<T>` calling `g<U>` with U := T copies T wherever g copies U, and so does
// U := Box<T>, which holds a T. A member g names through U's constraint is
// one more generic it hands U on to: with U := Box<T> it is Box's own member,
// instantiated with T, and with U := T it is named through T's constraint in
// f. One use can depend on a copy that another use registers, so the uses are
// gone through until none registers anything new.
func (c *Checker) completeTypeParamCopies() {
	resolved := map[[2]int]bool{}
	for registered := true; registered; {
		registered = false
		for i := 0; i < len(c.genericUses); i++ {
			use := c.genericUses[i]
			m := c.buildUseSubst(use)
			for _, copied := range c.typeParamCopies[use.Fun] {
				held := c.reg.Substitute(copied.Held, m)
				registered = c.registerTypeParamCopies(use.In, use.At.Span(), held) || registered
			}
			for j := 0; j < len(c.shapeUses); j++ {
				su := c.shapeUses[j]
				if su.In != use.Fun || resolved[[2]int{i, j}] {
					continue
				}
				resolved[[2]int{i, j}] = true
				registered = true
				self, sig := c.reg.Substitute(su.Self, m), c.reg.Substitute(su.Sig, m)
				if ref, isRef := self.Kind.(types.RefType); isRef {
					self = ref.Elem
				}
				if isOpenType(self) {
					// A recursive generic hands a param on to itself, so a
					// member it already names stays a single entry.
					handed := ShapeUse{Self: self, Sig: sig, Name: su.Name, In: use.In}
					if !slices.Contains(c.shapeUses, handed) {
						c.shapeUses = append(c.shapeUses, handed)
					}
					continue
				}
				b, found := c.info.FindMember(c.reg, self, su.Name)
				if !found {
					// A type argument in error has no members, and it is
					// reported already.
					continue
				}
				// A member of no generic declaration was checked as written.
				member := base.Cast[*hir.Fun](b.Decl)
				args, _ := c.info.BuildShapeMemberTypeArgs(c.reg, member, self, sig)
				// A body that names one member twice, or on two params bound
				// to one type, reaches one member instance, which is one use.
				known := slices.ContainsFunc(c.genericUses, func(u GenericUse) bool {
					return u.Fun == member && u.At == use.At && u.In == use.In && slices.Equal(u.Args, args)
				})
				if args != nil && !known {
					c.genericUses = append(c.genericUses, GenericUse{Fun: member, Args: args, At: use.At, In: use.In})
				}
			}
		}
	}
}

// Report each nocopy type a generic function copies a value of in one of its
// instances, where the instance is written.
//
// The uses are dropped once reported, so a statement checked after its modules
// reports only its own.
func (c *Checker) reportNocopyTypeArgs() {
	for _, use := range c.genericUses {
		// A method is named with its owner: `List.swap` copies where it calls
		// `Slice.swap`, and two bare `swap`s would read as one.
		name := use.Fun.Name.Name
		if use.Fun.Owner.Name != "" {
			name = use.Fun.Owner.Name + "." + name
		}
		m := c.buildUseSubst(use)
		for _, copied := range c.typeParamCopies[use.Fun] {
			if arg := c.reg.Substitute(copied.Held, m); !c.info.IsCopyable(c.reg, arg) {
				c.errorf(use.At, "cannot copy value of nocopy type %s: %s copies its %s at %s",
					c.qualify(arg), name, copied.Held, copied.At)
			}
		}
	}
	c.genericUses = nil
}

// Build the substitution that maps a use's function's type params onto the
// arguments the use binds them to.
func (c *Checker) buildUseSubst(use GenericUse) map[*types.Type]*types.Type {
	params := c.info.FunTypeParams[use.Fun]
	m := make(map[*types.Type]*types.Type, len(params))
	for i, p := range params {
		m[p] = use.Args[i]
	}
	return m
}
