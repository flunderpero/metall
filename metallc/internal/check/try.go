package check

import (
	"slices"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// CheckedTry is the checker's verdict on one try: everything MIR lowering
// needs to build the dispatch and the failure path.
type CheckedTry struct {
	// Enum is the matched enum type for an enum subject, nil for a union.
	Enum *types.Type
	// Tag is the union variant the success case dispatches to, with the enum
	// variants it accepts inside it (union subject only).
	Tag CheckedUnionTag
	// Variants covers the enum variants the `is` subset accepts (enum
	// subject only).
	Variants []EnumVariantRef
	// SuccessType is what the try yields.
	SuccessType *types.Type
	// ErrType is what the failure path holds: the single variant the success
	// case leaves uncovered, or the whole subject (ErrBindsSubject).
	ErrType         *types.Type
	ErrBindsSubject bool
	// ElseBinding is the else arm's binding (its Decl is the else body
	// block), nil when there is no else or it binds nothing.
	ElseBinding *Binding
	// PropagateWrap is the union auto-wrap the implicit return applies to
	// the error value, nil when the value returns as-is. Only the else-less
	// form has one.
	PropagateWrap *UnionAutoWrap
}

// checkTry types a try on a union or enum subject. The success case yields
// its variant's value: the subject's first variant, or the variant or enum
// subset an `is` pattern names. Everything else takes the failure path: the
// else arm, which must break control flow, or without one an implicit return
// that hands the error value to the caller of the enclosing function.
func (c *Checker) checkTry(t *hir.Try, hint *types.Type) (*types.Type, bool) { //nolint:funlen // linear rules
	// The failure path hands a value back to the caller of the function the
	// try stands in, and there is no function here. Everything written is
	// still read; nothing comes of it, so nothing that reads the value asks
	// anything of it: a module-level constant is not held to being constant.
	if c.fun == nil {
		c.errorf(t, "try outside of a function")
		_, _ = c.check(t.Subject, nil)
		_, _ = c.checkTryElseAlone(t)
		return c.reg.Never, false
	}
	subject, ok := c.check(t.Subject, nil)
	if !ok || !c.checkNocopyTemporary(t.Subject) {
		return c.checkTryElseAlone(t)
	}
	matched := subject
	var refMut *bool
	if ref, isRef := subject.Kind.(types.RefType); isRef {
		matched = ref.Elem
		mut := ref.Mut
		refMut = &mut
	}
	info := &CheckedTry{
		Enum: nil, Tag: CheckedUnionTag{Variant: nil, Variants: nil}, Variants: nil,
		SuccessType: nil, ErrType: nil, ErrBindsSubject: false, ElseBinding: nil, PropagateWrap: nil,
	}
	var successBase *types.Type
	switch kind := matched.Kind.(type) {
	case types.EnumType:
		info.Enum = matched
		if t.Is == nil {
			c.errorf(t, "`try` on an enum requires a subset pattern, e.g. `try e is IOErr`")
			return c.checkTryElseAlone(t)
		}
		patType, patOK := c.resolveType(t.Is)
		if !patOK {
			return c.checkTryElseAlone(t)
		}
		patEnum, isEnum := patType.Kind.(types.EnumType)
		if !isEnum {
			c.errorf(t.Is, "%s is not an enum variant or subset of %s", patType, matched)
			return c.checkTryElseAlone(t)
		}
		if !kind.IsOpen || patEnum.Root != matched {
			c.errorf(t.Is, "%s is not a subset of %s", patType, matched)
			return c.checkTryElseAlone(t)
		}
		info.Variants = make([]EnumVariantRef, len(patEnum.Variants))
		for i := range patEnum.Variants {
			info.Variants[i] = EnumVariantRef{Enum: patType, Variant: i}
		}
		successBase = patType
		// The failure path always holds the whole enum value: the subset
		// narrows the success case, the rest of the family stays one pool.
		info.ErrType, info.ErrBindsSubject = matched, true
	case types.UnionType:
		if len(kind.Variants) == 0 {
			// A generic union instance is completed at instantiation (M3), so
			// until then its variants are unknown here.
			_, _ = c.unsupported(t, "try on generic unions")
			return c.checkTryElseAlone(t)
		}
		// Without a pattern the success case takes the union's first variant,
		// which for `!T` is the T it was built from.
		keys := buildWholeVariantKeys(kind.Variants[0])
		successBase = kind.Variants[0]
		info.Tag = CheckedUnionTag{Variant: kind.Variants[0], Variants: nil}
		if t.Is != nil {
			var patOK, isVariant bool
			info.Tag, keys, successBase, patOK, isVariant = c.resolveUnionArmTag(t.Is, kind)
			if patOK && !isVariant {
				// A variant that could not be read stands for whatever was
				// meant of it, so the pattern is reported only when it is none
				// of the variants even at that.
				matches := func(v *types.Type) bool { return c.isSameType(successBase, v) }
				if !slices.ContainsFunc(kind.Variants, matches) {
					c.errorf(t.Is, "type %s is not a variant of %s", successBase, matched)
				}
			}
			if !patOK || !isVariant {
				return c.checkTryElseAlone(t)
			}
		}
		keySet := map[string]bool{}
		for _, k := range keys {
			keySet[k] = true
		}
		uncovered := make([]*types.Type, 0, len(kind.Variants))
		for _, v := range kind.Variants {
			if v == info.Tag.Variant && isVariantCovered(keySet, v) {
				continue
			}
			uncovered = append(uncovered, v)
		}
		info.ErrType, info.ErrBindsSubject = matched, true
		if len(uncovered) == 1 {
			info.ErrType, info.ErrBindsSubject = uncovered[0], false
		}
	default:
		c.errorf(t.Subject, "try expression must be a union or enum type, got %s", subject)
		return c.checkTryElseAlone(t)
	}
	successType, bindOK := c.resolveMatchBindingType(t, successBase, false, false, refMut)
	if !bindOK || !c.checkPayloadCopy(t.Span(), t.Subject, successType) {
		return c.checkTryElseAlone(t)
	}
	info.SuccessType = successType

	if t.Else == nil {
		// A mismatch is the propagation's error alone. The try still yields
		// its success value.
		ret := base.Cast[types.FunType](c.fun.Kind).Return
		if ret != nil && !c.resolveTryPropagation(info, ret) {
			c.reportTypeMismatch(t, "type mismatch", ret, info.ErrType)
		}
		c.checkPayloadCopy(t.Span(), t.Subject, info.ErrType)
	} else {
		if t.Else.Binding.Name != "" {
			bindType, elseOK := c.resolveMatchBindingType(t, info.ErrType, false, false, refMut)
			if !elseOK {
				return c.checkTryElseAlone(t)
			}
			c.checkPayloadCopy(t.Else.Binding.Span, t.Subject, bindType)
			info.ElseBinding = &Binding{
				Name: t.Else.Binding.Name, Type: bindType, Decl: t.Else.Body, Mut: false, Module: c.module,
				Shape: nil,
			}
		}
		c.enterScope()
		if info.ElseBinding != nil {
			c.bind(t.Else.Body, info.ElseBinding)
		}
		els, elsOK := c.check(t.Else.Body, hint)
		c.leaveScope()
		if !elsOK {
			return c.reg.Error, false
		}
		if !isNever(els) {
			c.errorf(t.Else.Body, "try else block must break control flow")
			return c.reg.Error, false
		}
	}
	c.info.Tries[t] = info
	return successType, !isError(successType)
}

// resolveTryPropagation settles how the error value of a try without an else
// arm leaves through the return type `ret`. The value is wrapped where it is a
// variant of `ret`. It returns false if `ret` cannot hold the value.
func (c *Checker) resolveTryPropagation(info *CheckedTry, ret *types.Type) bool {
	if c.isAssignable(ret, info.ErrType) {
		return true
	}
	if union, isUnion := ret.Kind.(types.UnionType); isUnion {
		for _, v := range union.Variants {
			if c.isAssignable(v, info.ErrType) {
				info.PropagateWrap = &UnionAutoWrap{Union: ret, Variant: v}
				return true
			}
		}
	}
	return false
}

// checkTryElseAlone checks the else arm of a try whose subject or pattern
// offers nothing to dispatch on, and types the try.
//
// The arm is written beside the subject and its body is an expression of its
// own, so it still reports what is wrong inside it. The binding takes the
// error type, so a read of it hands that on instead of reporting an unknown
// name.
func (c *Checker) checkTryElseAlone(t *hir.Try) (*types.Type, bool) {
	if t.Else == nil {
		return c.reg.Error, false
	}
	c.enterScope()
	if t.Else.Binding.Name != "" {
		c.bind(t.Else.Body, &Binding{
			Name: t.Else.Binding.Name, Type: c.reg.Error, Decl: t.Else.Body, Mut: false, Module: c.module,
			Shape: nil,
		})
	}
	_, _ = c.check(t.Else.Body, nil)
	c.leaveScope()
	return c.reg.Error, false
}
