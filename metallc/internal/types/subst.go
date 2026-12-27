package types

import (
	"fmt"
	"slices"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
)

// This file is the type half of generics: nominal instance interning and
// type substitution. A declaration's base type is the one type it has before
// any argument is supplied (`Box` for `struct Box<T>`), and `Box<Int>` is an
// instance interned from it. The division of labor with the rest of the
// compiler:
//
//   - The checker completes a generic declaration ONCE, generically: the base
//     type's fields/variants reference TypeParamType values, and the base type
//     is registered here via DeclareGeneric with those params in order.
//   - Instance demands (Option<Int>, Box<T> inside a generic body) intern
//     through Instance: one *Type per (declaration, type-arg tuple), with the
//     members substituted from the base type. Interning doubles as the
//     memoization of substitution: the nominal step is computed once per
//     tuple, and the structural rebuilds below go through the registry's
//     existing ref/slice/array/fun tables, so repeated substitution of the
//     same type is cheap and yields pointer-identical results.
//   - Substitute maps a type containing TypeParamType onto a concrete type
//     under an explicit param-to-argument map. The checker uses it for call
//     signatures; MIR lowering uses it for every type it reads out of the
//     checker's Info while lowering a monomorphic instance.
//
// Type params that the map does not cover pass through unchanged: inside a
// generic body a demand like Box<T> substitutes to Box<U> under an outer
// map, and only the final monomorphization (which asserts no TypeParamType
// survives) needs every param resolved.

type instanceInfo struct {
	baseType *Type
	args     []*Type
}

// DeclareGeneric registers a generic declaration's base type with its type
// params (TypeParamType values, in declaration order). The base type's members
// may still be incomplete; Instance reads them lazily.
func (r *Registry) DeclareGeneric(baseType *Type, params []*Type) {
	r.generics[baseType] = params
}

// GenericParams returns a generic declaration's type params, or ok=false for
// a non-generic type.
func (r *Registry) GenericParams(t *Type) ([]*Type, bool) {
	params, ok := r.generics[t]
	return params, ok
}

// InstanceArgs returns the base type and type arguments of an interned
// instance, or ok=false when t is not an instance.
func (r *Registry) InstanceArgs(t *Type) (baseType *Type, args []*Type, ok bool) {
	info, ok := r.instanceOf[t]
	return info.baseType, info.args, ok
}

// BeginTypeDecls defers instance member completion. During the checker's
// type-completion phase a mentioned declaration may not be completed yet
// (declaration order inside a module does not matter), so instances created
// while a batch of declarations completes must fill their members only after
// the whole batch is done. EndTypeDecls closes the batch. Batches nest
// (block-local declarations complete while the module-level batch model is
// long sealed).
func (r *Registry) BeginTypeDecls() {
	r.batch = nil
	r.deferring++
}

func (r *Registry) EndTypeDecls() {
	r.deferring--
	if r.deferring > 0 {
		return
	}
	r.UpdateInstances()
}

// UpdateInstances fills in the members of every instance created since the
// last batch of declarations began.
//
// The checker calls it a second time once the constraints of that batch are
// checked. Only then is it known what `S.Item` stands for in the members of
// `Peek<Count>`.
func (r *Registry) UpdateInstances() {
	// An instance that this creates is completed on the spot, see Instance.
	for _, t := range r.batch {
		r.completeInstance(t)
	}
}

// Instance interns one nominal instance of a generic declaration per
// type-arg tuple. Mentioning the declaration with its own params (the
// self-type inside its own members, `&Node<T>` in `struct Node<T>`) yields
// the base type itself. A base type never registered as generic (a shape used
// as a constraint) interns memberless: a constraint's fun signatures are
// always read off the base type's declaration, with the instance's arguments
// substituted in by the checker.
func (r *Registry) Instance(baseType *Type, args []*Type, origin base.Origin) *Type {
	params := r.generics[baseType]
	if len(params) == len(args) {
		identity := true
		for i, p := range params {
			if args[i] != p {
				identity = false
				break
			}
		}
		if identity && len(params) > 0 {
			return baseType
		}
	}
	key := buildInstanceKey(baseType, args)
	if t, ok := r.instances[key]; ok {
		return t
	}
	if r.areArgsNestingTooDeep(args) {
		r.registerOverflow(baseType)
		return r.Never
	}
	var kind TypeKind
	switch k := baseType.Kind.(type) {
	case StructType:
		kind = StructType{Name: k.Name, Fields: nil, TypeArgs: args}
	case UnionType:
		kind = UnionType{Name: k.Name, Variants: nil, TypeArgs: args}
	case ShapeType:
		kind = ShapeType{Name: k.Name, DeclName: k.DeclName, Funs: nil, TypeArgs: args}
	default:
		panic(base.Errorf("cannot instantiate %T", baseType.Kind))
	}
	t := r.New(origin, kind)
	r.instances[key] = t
	r.instanceOf[t] = instanceInfo{baseType: baseType, args: args}
	r.batch = append(r.batch, t)
	if r.deferring == 0 {
		r.completeInstance(t)
	}
	return t
}

// GenericDepthLimit bounds how deeply one generic's type arguments may nest.
//
// A declaration that mentions itself with a bigger argument (`Nest<Box<T>>`
// inside `Nest<T>`) has infinitely many instances, and each one is a real
// type with real storage, so nothing later can collapse them. The limit is
// far above any hand-written nesting and stops instantiation before it runs
// out of stack.
const GenericDepthLimit = 64

// Overflowed lists every generic base type whose instantiation hit the nesting
// limit, in the order they were attempted. The checker turns each into a
// diagnostic: the registry has no diagnostics of its own.
func (r *Registry) Overflowed() []*Type { return r.overflowed }

// areArgsNestingTooDeep is whether any argument already nests as deep as an
// instantiation is allowed to go.
func (r *Registry) areArgsNestingTooDeep(args []*Type) bool {
	for _, arg := range args {
		if r.measureNestingDepth(arg, GenericDepthLimit) >= GenericDepthLimit {
			return true
		}
	}
	return false
}

// registerOverflow adds a base type to the list Overflowed hands the checker.
func (r *Registry) registerOverflow(baseType *Type) {
	if !slices.Contains(r.overflowed, baseType) {
		r.overflowed = append(r.overflowed, baseType)
	}
}

// measureNestingDepth counts how many type constructors one type is built out of,
// stopping at budget so a type that is already too deep costs no more than
// the limit to measure.
func (r *Registry) measureNestingDepth(t *Type, budget int) int {
	if budget <= 0 {
		return 0
	}
	var args []*Type
	switch k := t.Kind.(type) {
	case StructType:
		args = k.TypeArgs
	case UnionType:
		args = k.TypeArgs
	case SliceType:
		args = []*Type{k.Elem}
	case ArrayType:
		args = []*Type{k.Elem}
	case RefType:
		args = []*Type{k.Elem}
	case PtrType:
		args = []*Type{k.Elem}
	default:
		return 0
	}
	deepest := 0
	for _, arg := range args {
		if d := r.measureNestingDepth(arg, budget-1); d > deepest {
			deepest = d
		}
	}
	return 1 + deepest
}

func buildInstanceKey(baseType *Type, args []*Type) string {
	var key strings.Builder
	fmt.Fprintf(&key, "%d", baseType.ID)
	for _, a := range args {
		fmt.Fprintf(&key, ",%d", a.ID)
	}
	return key.String()
}

// completeInstance substitutes the base type's members into an instance.
// The instance is already interned, so a self-referential declaration
// (`struct Node<T> { next &Node<T> }`) resolves its recursive mention to the
// same pointer and terminates.
func (r *Registry) completeInstance(t *Type) {
	info := r.instanceOf[t]
	params, isGeneric := r.generics[info.baseType]
	if !isGeneric {
		return // a shape constraint instance stays memberless (see Instance)
	}
	m := make(map[*Type]*Type, len(params))
	for i, p := range params {
		m[p] = info.args[i]
	}
	switch k := t.Kind.(type) {
	case StructType:
		baseKind := base.Cast[StructType](info.baseType.Kind)
		fields := make([]StructField, 0, len(baseKind.Fields))
		for _, f := range baseKind.Fields {
			fields = append(fields, StructField{Name: f.Name, Type: r.Substitute(f.Type, m), Pub: f.Pub})
		}
		k.Fields = fields
		t.Kind = k
	case UnionType:
		baseKind := base.Cast[UnionType](info.baseType.Kind)
		variants := make([]*Type, 0, len(baseKind.Variants))
		seen := make(map[*Type]bool, len(baseKind.Variants))
		for _, v := range baseKind.Variants {
			// Two variants the declaration keeps apart can substitute to one
			// type (`union U<T> = Int | T` at T=Int). A value built from one
			// takes the first matching variant, so the second could never be
			// told from it and is dropped.
			variant := r.Substitute(v, m)
			if seen[variant] {
				continue
			}
			seen[variant] = true
			variants = append(variants, variant)
		}
		k.Variants = variants
		t.Kind = k
	}
}

// Substitute rewrites every TypeParamType inside t according to m. Types
// without params return unchanged (pointer-identical); params missing from m
// pass through, so partially applied substitution composes across nested
// generic demands. Structural types rebuild through the registry's interning
// and nominal instances re-intern via Instance, so equal results are always
// pointer-equal.
//
// An explicit mapping for t itself always wins, whatever t's kind: that is
// how a shape's self type (a nominal base type, not a TypeParamType)
// substitutes to the constrained parameter in a shape fun's signature.
func (r *Registry) Substitute(t *Type, m map[*Type]*Type) *Type {
	if concrete, ok := m[t]; ok {
		return concrete
	}
	if !r.ContainsTypeParam(t) {
		return t
	}
	switch k := t.Kind.(type) {
	case TypeParamType:
		return t
	case AssocType:
		return r.substituteAssoc(t, k, m)
	case RefType:
		return r.Ref(r.Substitute(k.Elem, m), k.Mut, t.Origin)
	case SliceType:
		return r.Slice(r.Substitute(k.Elem, m), k.Mut, t.Origin)
	case PtrType:
		return r.Ptr(r.Substitute(k.Elem, m), k.Mut, t.Origin)
	case ArrayType:
		return r.Array(r.Substitute(k.Elem, m), r.Substitute(k.Len, m), t.Origin)
	case FunType:
		params := make([]*Type, 0, len(k.Params))
		for _, p := range k.Params {
			params = append(params, r.Substitute(p, m))
		}
		k.Params = params
		k.Return = r.Substitute(k.Return, m)
		return r.Fun(k, t.Origin)
	case ShapeType:
		// A shape self-mention m does not cover stays what it is; only shape
		// instances rebuild their arguments (a constraint like Iter<A> maps
		// onto Iter<Int> when A does).
		if _, _, isInstance := r.InstanceArgs(t); isInstance {
			return r.substituteNominal(t, m)
		}
		return t
	case StructType, UnionType:
		return r.substituteNominal(t, m)
	default:
		panic(base.Errorf("cannot substitute type params in %T", t.Kind))
	}
}

// substituteAssoc resolves an `S.Item` projection the substitution map does
// not already answer for. Shape satisfaction records what a concrete type
// fixes an associated type to, so the map normally holds the answer and
// Substitute returns it before reaching here. What is left is the built-in
// Enum constraint, whose associated type is the enum's backing integer and
// which has no contract to infer from, plus the cases where nothing is
// decided yet: mapping S onto another type param re-interns the projection
// on it, and an uncovered S keeps it open for a later substitution.
func (r *Registry) substituteAssoc(t *Type, k AssocType, m map[*Type]*Type) *Type {
	sub := r.Substitute(k.Param, m)
	if sub == k.Param {
		return t
	}
	if ref, isRef := sub.Kind.(RefType); isRef {
		sub = ref.Elem
	}
	if value, fixed := r.assocValues[resolvedAssocKey{sub, k.Assoc}]; fixed {
		return value
	}
	switch subKind := sub.Kind.(type) {
	case TypeParamType:
		return r.Assoc(sub, k.Assoc, t.Origin)
	case EnumType:
		if subKind.Backing == nil {
			return t // the enum's own declaration is not completed yet
		}
		return subKind.Backing
	default:
		// Nothing has fixed this associated type yet. Staying open lets a
		// later substitution resolve it; one that survives monomorphization
		// is caught by mir/verify.go rather than guessed at here.
		return t
	}
}

// substituteNominal maps an instance (or a base type standing for its own
// self-type) onto the instance of the substituted type arguments.
func (r *Registry) substituteNominal(t *Type, m map[*Type]*Type) *Type {
	baseType := t
	args, isInstance := []*Type(nil), false
	if info, ok := r.instanceOf[t]; ok {
		baseType, args, isInstance = info.baseType, info.args, true
	}
	if !isInstance {
		params, isGeneric := r.generics[t]
		if !isGeneric {
			panic(base.Errorf("non-generic %s contains a type param", Display(t)))
		}
		args = params
	}
	subArgs := make([]*Type, 0, len(args))
	for _, a := range args {
		subArgs = append(subArgs, r.Substitute(a, m))
	}
	return r.Instance(baseType, subArgs, t.Origin)
}

// ContainsTypeParam reports whether a TypeParamType occurs anywhere inside
// t. The walk tolerates recursive types.
func (r *Registry) ContainsTypeParam(t *Type) bool {
	return r.containsTypeParam(t, &typeParamScan{want: nil, stopAtPtr: false, visiting: map[*Type]bool{}})
}

// MentionsTypeParam reports whether one particular type param occurs
// anywhere inside t.
//
// `fun List.eq<U>(l &List<U>, other &List<U>) Bool` mentions U but not the
// owner's own T, which is how the checker knows T is no type param of this
// method.
func (r *Registry) MentionsTypeParam(t *Type, param *Type) bool {
	return r.containsTypeParam(t, &typeParamScan{want: param, stopAtPtr: false, visiting: map[*Type]bool{}})
}

// MentionsTypeParamOutsidePtr reports whether one particular type param occurs
// anywhere inside t that a raw pointer does not cover.
//
// `Ptr<T>` is one machine word whatever T is, so a signature that only points
// at T says nothing about how T is laid out. `[]T` or a bare T does.
func (r *Registry) MentionsTypeParamOutsidePtr(t *Type, param *Type) bool {
	return r.containsTypeParam(t, &typeParamScan{want: param, stopAtPtr: true, visiting: map[*Type]bool{}})
}

// typeParamScan is one walk over a type's contents. A nil want matches any
// param, otherwise only that one param counts. stopAtPtr leaves a raw
// pointer's element unread. visiting is what lets the walk tolerate recursive
// types.
type typeParamScan struct {
	want      *Type
	stopAtPtr bool
	visiting  map[*Type]bool
}

func (r *Registry) containsTypeParam(t *Type, s *typeParamScan) bool { //nolint:gocyclo // one case per kind
	if s.visiting[t] {
		return false
	}
	s.visiting[t] = true
	switch k := t.Kind.(type) {
	case TypeParamType:
		return s.want == nil || t == s.want
	case AssocType:
		return s.want == nil || r.containsTypeParam(k.Param, s)
	case RefType:
		return r.containsTypeParam(k.Elem, s)
	case SliceType:
		return r.containsTypeParam(k.Elem, s)
	case PtrType:
		return !s.stopAtPtr && r.containsTypeParam(k.Elem, s)
	case ArrayType:
		return r.containsTypeParam(k.Elem, s) || r.containsTypeParam(k.Len, s)
	case FunType:
		for _, p := range k.Params {
			if r.containsTypeParam(p, s) {
				return true
			}
		}
		return r.containsTypeParam(k.Return, s)
	case StructType:
		return r.containsTypeParamInAny(r.buildSelfArgs(t, k.TypeArgs), s) ||
			r.containsTypeParamInFields(k.Fields, s)
	case UnionType:
		return r.containsTypeParamInAny(r.buildSelfArgs(t, k.TypeArgs), s) ||
			r.containsTypeParamInAny(k.Variants, s)
	case ShapeType:
		// A shape is never a concrete value type: as a self-mention in a shape
		// fun's signature it must always reach Substitute's direct-mapping
		// check, and one surviving to MIR is a monomorphization bug. Only its
		// arguments can name a particular param.
		if s.want == nil {
			return true
		}
		return r.containsTypeParamInAny(k.TypeArgs, s)
	default:
		return false
	}
}

// buildSelfArgs are the type arguments a nominal type stands for: its own for an
// instance, and the declaration's params for a base type, which is the
// self-type mention `Wrap` standing for `Wrap<A, I>`.
//
// A base type names every param it declares even when no field mentions one:
// `struct Wrap<A, I Src<A>> { it I }` has no field of type A, yet a method
// taking a bare `Wrap` receiver still has A among its type params, bound by
// the receiver's arguments at every call.
func (r *Registry) buildSelfArgs(t *Type, args []*Type) []*Type {
	if len(args) > 0 {
		return args
	}
	return r.generics[t]
}

func (r *Registry) containsTypeParamInAny(ts []*Type, s *typeParamScan) bool {
	for _, t := range ts {
		if r.containsTypeParam(t, s) {
			return true
		}
	}
	return false
}

func (r *Registry) containsTypeParamInFields(fields []StructField, s *typeParamScan) bool {
	for _, f := range fields {
		if r.containsTypeParam(f.Type, s) {
			return true
		}
	}
	return false
}
