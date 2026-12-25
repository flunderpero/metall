package types

import (
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
)

// Registry creates and interns types. Structural types (refs, slices,
// arrays, fun types) are interned so equal types are pointer-equal. Nominal
// types (structs, unions, enums, shapes) are created once per declaration
// via New and identified by that pointer.
type Registry struct {
	nextID uint64

	Void  *Type
	Never *Type
	Error *Type
	Bool  *Type

	builtins map[string]*Type // I8..U128, Int, Rune, Float, F32, Bool
	errors   map[string]*Type // one per written form that could not be read
	refs     map[refKey]*Type
	slices   map[refKey]*Type
	ptrs     map[refKey]*Type
	arrays   map[arrayKey]*Type
	values   map[string]*Type // one per integer value, keyed by its digits
	funs     map[string]*Type
	// Interned projections: the type standing for `S.Item` where S is a
	// constrained type param. One per (param, associated type).
	assocs map[projectionKey]*Type
	// What a CONCRETE type fixes an associated type to: Counter fixes
	// Source's Item to Int. A type's methods decide it, so it belongs to the
	// type and reads the same wherever the type turns up. This is a separate
	// table from assocs, and not a field of AssocType, because one `S.Item`
	// is shared by every instantiation while the answer differs per type.
	// Shape satisfaction is the only writer (check/shapes.go).
	assocValues map[resolvedAssocKey]*Type

	// Generic machinery (subst.go): registered generic declarations, interned
	// nominal instances, and the deferred-completion queue active while a
	// batch of type declarations completes.
	generics   map[*Type][]*Type
	instances  map[string]*Type
	instanceOf map[*Type]instanceInfo
	pending    []*Type
	deferring  int
	overflowed []*Type
}

type refKey struct {
	elem *Type
	mut  bool
}

// projectionKey identifies one projection: the constrained type param it
// reaches through, and the shape declaration's own param being projected.
type projectionKey struct {
	param *Type
	assoc *Type
}

// resolvedAssocKey identifies one answer: the concrete type that satisfied
// the shape, and the shape declaration's own param it fixed.
type resolvedAssocKey struct {
	concrete *Type
	assoc    *Type
}

type arrayKey struct {
	elem *Type
	len  *Type
}

func NewRegistry() *Registry {
	r := &Registry{
		nextID:   1,
		Void:     nil,
		Never:    nil,
		Error:    nil,
		Bool:     nil,
		builtins: map[string]*Type{},
		errors:   map[string]*Type{},
		refs:     map[refKey]*Type{},
		slices:   map[refKey]*Type{},
		ptrs:     map[refKey]*Type{},
		arrays:   map[arrayKey]*Type{},
		values:   map[string]*Type{},
		funs:     map[string]*Type{},
		assocs:   map[projectionKey]*Type{},

		assocValues: map[resolvedAssocKey]*Type{},

		generics:   map[*Type][]*Type{},
		instances:  map[string]*Type{},
		instanceOf: map[*Type]instanceInfo{},
		pending:    nil,
		deferring:  0,
		overflowed: nil,
	}
	r.Void = r.New(base.Origin{}, VoidType{})
	r.Never = r.New(base.Origin{}, NeverType{})
	r.Error = r.ErrorNamed("", base.Origin{})
	r.Bool = r.New(base.Origin{}, BoolType{})
	r.builtins["Bool"] = r.Bool
	for _, k := range intTypes {
		r.builtins[k.Name] = r.New(base.Origin{}, k)
	}
	for _, k := range floatTypes {
		r.builtins[k.Name] = r.New(base.Origin{}, k)
	}
	return r
}

// New allocates a fresh type. Nominal types are created with their kind
// incomplete and filled in by the checker's second declaration phase.
func (r *Registry) New(origin base.Origin, kind TypeKind) *Type {
	t := &Type{ID: r.nextID, Origin: origin, Kind: kind}
	r.nextID++
	return t
}

// ErrorNamed is the type standing for the written form it could not read.
// Interned by that form, so `Nope` written twice is one type while `Nope` and
// `Nope<Int>` are two. The empty name is Error, what an expression with no
// spelling of its own hands back.
func (r *Registry) ErrorNamed(name string, origin base.Origin) *Type {
	if t, ok := r.errors[name]; ok {
		return t
	}
	t := r.New(origin, ErrorType{Name: name})
	r.errors[name] = t
	return t
}

// Builtin returns the built-in type a prelude placeholder struct of that
// name stands for (I8, Int, Float, Bool, Rune, ...).
func (r *Registry) Builtin(name string) (*Type, bool) {
	t, ok := r.builtins[name]
	return t, ok
}

func (r *Registry) Ref(elem *Type, mut bool, origin base.Origin) *Type {
	key := refKey{elem, mut}
	if t, ok := r.refs[key]; ok {
		return t
	}
	t := r.New(origin, RefType{elem, mut})
	r.refs[key] = t
	return t
}

func (r *Registry) Slice(elem *Type, mut bool, origin base.Origin) *Type {
	key := refKey{elem, mut}
	if t, ok := r.slices[key]; ok {
		return t
	}
	t := r.New(origin, SliceType{elem, mut})
	r.slices[key] = t
	return t
}

func (r *Registry) Ptr(elem *Type, mut bool, origin base.Origin) *Type {
	key := refKey{elem, mut}
	if t, ok := r.ptrs[key]; ok {
		return t
	}
	t := r.New(origin, PtrType{elem, mut})
	r.ptrs[key] = t
	return t
}

func (r *Registry) Array(elem *Type, length *Type, origin base.Origin) *Type {
	key := arrayKey{elem, length}
	if t, ok := r.arrays[key]; ok {
		return t
	}
	t := r.New(origin, ArrayType{elem, length})
	r.arrays[key] = t
	return t
}

// Intern the integer constant standing as a type argument or an array length,
// so equal values are one type.
func (r *Registry) Value(value *big.Int, origin base.Origin) *Type {
	key := value.String()
	if t, ok := r.values[key]; ok {
		return t
	}
	t := r.New(origin, ValueType{value})
	r.values[key] = t
	return t
}

// Assoc interns the `param.Name` projection for one of a shape's associated
// types. assoc is the shape declaration's own type param, which is what tells
// two associated types of one shape apart.
func (r *Registry) Assoc(param *Type, assoc *Type, origin base.Origin) *Type {
	key := projectionKey{param, assoc}
	if t, ok := r.assocs[key]; ok {
		return t
	}
	t := r.New(origin, AssocType{Param: param, Assoc: assoc})
	r.assocs[key] = t
	return t
}

// UpdateAssocValue records what a concrete type fixes one of a shape's associated
// types to, so `S.Item` resolves once S is known to be that type.
func (r *Registry) UpdateAssocValue(concrete *Type, assoc *Type, value *Type) {
	r.assocValues[resolvedAssocKey{concrete, assoc}] = value
}

func (r *Registry) Fun(kind FunType, origin base.Origin) *Type {
	// An all-false flag list says the same as no list, and the two must not
	// disagree: a type is interned once, so whichever form arrives first is
	// the one every later reader of this type sees.
	if !slices.Contains(kind.NoescapeParams, true) {
		kind.NoescapeParams = nil
	}
	if !slices.Contains(kind.NostoreParams, true) {
		kind.NostoreParams = nil
	}
	key := buildFunKey(kind)
	if t, ok := r.funs[key]; ok {
		return t
	}
	t := r.New(origin, kind)
	r.funs[key] = t
	return t
}

func buildFunKey(k FunType) string {
	var key strings.Builder
	for i, p := range k.Params {
		fmt.Fprintf(&key, "p%d ", p.ID)
		if k.IsNoescape(i) {
			key.WriteString("ne ")
		}
		if k.IsNostore(i) {
			key.WriteString("ns ")
		}
	}
	fmt.Fprintf(&key, "r%d", k.Return.ID)
	if k.Sync {
		key.WriteString(" sync")
	}
	if k.Unsafe {
		key.WriteString(" unsafe")
	}
	if k.NoescapeReturn {
		key.WriteString(" ner")
	}
	if k.NostoreReturn {
		key.WriteString(" nsr")
	}
	return key.String()
}
