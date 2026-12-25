// Package types is the semantic type model: what expressions and
// declarations mean, as opposed to the syntactic TypeExprs in package hir.
// The checker (package check) turns TypeExprs into *Type values interned in a
// Registry, so two mentions of the same type are pointer-equal.
//
// Types are passed as *Type everywhere. The numeric ID exists only for dumps
// and debug output. Mutability is structural (RefType.Mut, SliceType.Mut),
// never encoded in IDs.
package types

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
)

type Type struct {
	ID uint64
	// Origin is the declaration this type came from (the struct decl, the
	// fun literal, ...), or the node that forced the type into existence for
	// structural types like refs and slices. Built-in types have no source
	// and carry the zero Origin.
	Origin base.Origin
	Kind   TypeKind
}

func (t *Type) String() string {
	return Display(t)
}

type TypeKind interface {
	isTypeKind()
}

type IntType struct {
	Name   string
	Signed bool
	Bits   int
	Min    *big.Int
	Max    *big.Int
}

func (IntType) isTypeKind() {}

type FloatType struct {
	Name string
	Bits int
}

func (FloatType) isTypeKind() {}

type BoolType struct{}

func (BoolType) isTypeKind() {}

type VoidType struct{}

func (VoidType) isTypeKind() {}

type NeverType struct{}

func (NeverType) isTypeKind() {}

// ErrorType is what the checker hands back for a type it could not read and
// has reported. Name is what was written there, so a diagnostic about the
// shape around it says `&Nope` instead of inventing something the author never
// wrote, and two different spellings stay two different types. It is empty
// where nothing was written to carry, which is every expression the checker
// rejected: `f()` has a type it could not work out, not a type spelling.
//
// It is not a Metall type and cannot be written; the bottom type a program can
// name is `never`. It exists only where a diagnostic was emitted, and
// compilation stops while diagnostics exist, so nothing downstream sees it.
type ErrorType struct {
	Name string
}

func (ErrorType) isTypeKind() {}

type RefType struct {
	Elem *Type
	Mut  bool
}

func (RefType) isTypeKind() {}

type FunType struct {
	Params         []*Type
	Return         *Type
	Sync           bool
	Unsafe         bool
	NoescapeParams []bool // nil if no params are noescape
	NostoreParams  []bool // nil if no params are nostore
	NoescapeReturn bool
	NostoreReturn  bool
}

func (f FunType) IsNoescape(paramIdx int) bool {
	return paramIdx < len(f.NoescapeParams) && f.NoescapeParams[paramIdx]
}

func (f FunType) IsNostore(paramIdx int) bool {
	return paramIdx < len(f.NostoreParams) && f.NostoreParams[paramIdx]
}

func (FunType) isTypeKind() {}

type StructField struct {
	Name string
	Type *Type
	Pub  bool
}

// StructType is a nominal struct. Fields are filled in after the type is
// created (two-phase declaration), so recursive references through refs and
// slices work.
type StructType struct {
	Name     string
	Fields   []StructField
	TypeArgs []*Type
}

func (StructType) isTypeKind() {}

// A fixed-size array `[N]T`.
//
// Len is a ValueType for a concrete array and a value parameter (a
// TypeParamType with Value set) inside a generic declaration, so a length
// substitutes, unifies and interns like any other argument.
type ArrayType struct {
	Elem *Type
	Len  *Type
}

// Read the concrete length.
//
// A length that still holds a value parameter panics.
func (a ArrayType) Length() int64 {
	return base.Cast[ValueType](a.Len.Kind).Value.Int64()
}

func (ArrayType) isTypeKind() {}

// A value standing where a type argument does: the 32 in `Digest<32>` and in
// `[32]U8`.
//
// It is an untyped integer constant interned by its value, so `[32]U8`
// written anywhere is one type. The parameter it binds says what type it is
// read as inside the body (TypeParamType.Value).
type ValueType struct {
	Value *big.Int
}

func (ValueType) isTypeKind() {}

type SliceType struct {
	Elem *Type
	Mut  bool
}

func (SliceType) isTypeKind() {}

type UnionType struct {
	Name     string
	Variants []*Type
	TypeArgs []*Type
}

func (UnionType) isTypeKind() {}

// EnumVariantInfo describes one variant. The variant's associated-data value
// expressions stay in the checker's side tables: types never reference
// syntax, so this package stays free of hir.
type EnumVariantInfo struct {
	Name      string
	Tag       *big.Int // assigned by the tag pass, nil before then
	DebugName string   // bare name for closed enums, dotted FQN for open
}

type EnumType struct {
	Name string
	// Module is the module the enum is declared in, empty for the prelude.
	// With Name it is the enum's unique name, `std::io.IOErr`, which a bare
	// Name is not: two modules may each declare `enum Sub Err`.
	Module   string
	Backing  *Type // an IntType (inherited from the root for a subset)
	Params   []StructField
	Variants []EnumVariantInfo // empty for an open root
	Root     *Type             // nil unless this is a subset of an open root
	IsOpen   bool
	// Assoc is the synthesized associated-data struct every value's generated
	// members read through: {debug_name Str, tag Backing, params...}. Subsets
	// share their root's struct.
	Assoc *Type
}

// VariantIndex returns the index of the named variant, or -1.
func (e EnumType) VariantIndex(name string) int {
	for i, v := range e.Variants {
		if v.Name == name {
			return i
		}
	}
	return -1
}

func (EnumType) isTypeKind() {}

type TypeParamType struct {
	Name    string
	Shape   *Type // nil = unconstrained
	Default *Type // nil = no default
	// The type a value parameter is read as in the body (`Int` for `<size
	// Int>`), nil for a type parameter.
	//
	// A value parameter binds a ValueType where a type parameter binds a type.
	Value *Type
	// Sync is the `sync` modifier on the declared param (`struct Mutex<sync
	// T>`): only a type safe to share across threads may bind it. Nothing
	// else is known about the param, so a body that needs sync-ness has to
	// read it off the declaration.
	Sync bool
}

func (TypeParamType) isTypeKind() {}

// AssocType is a shape's associated type reached through a constrained type
// param, `S.Item` for `<S Source>`. It exists only while Param is still a
// type parameter: the concrete type that satisfies the shape is what fixes
// the value, and shape satisfaction records it into the substitution map
// that later resolves this projection (check/shapes.go).
type AssocType struct {
	Param *Type // a TypeParamType carrying the shape constraint
	Assoc *Type // the shape declaration's own type param, e.g. Source's Item
}

func (AssocType) isTypeKind() {}

type ShapeType struct {
	Name     string // namespaced name (e.g. "test.HasFields")
	DeclName string // declared local name (e.g. "HasFields")
	Funs     []StructField
	TypeArgs []*Type
}

func (ShapeType) isTypeKind() {}

type ModuleType struct {
	Name string
}

func (ModuleType) isTypeKind() {}

type AllocatorType struct{}

func (AllocatorType) isTypeKind() {}

// PtrType is a raw FFI pointer (std.ffi's Ptr<T> / PtrMut<T>): a bare address
// with no lifetime and, unlike RefType, no place semantics of its own. It is
// a scalar `ptr` in IR. Elem is nil only in the two placeholder types the name
// bindings "Ptr"/"PtrMut" carry before type arguments are applied.
type PtrType struct {
	Elem *Type
	Mut  bool
}

func (PtrType) isTypeKind() {}

// Report whether t stands for a value rather than a type: a ValueType, or a
// value parameter that will bind one.
func IsValue(t *Type) bool {
	switch k := t.Kind.(type) {
	case ValueType:
		return true
	case TypeParamType:
		return k.Value != nil
	}
	return false
}

// Display renders a type the way error messages spell it.
func Display(t *Type) string {
	return DisplayWith(t, nil)
}

// DisplayWith renders like Display but prepends prefix's result to nominal
// type names (structs, unions, enums, shapes), which is how satisfaction
// diagnostics qualify a type with its declaring module (`test.Silent`). A nil
// prefix, or one returning "", leaves the name bare.
func DisplayWith(t *Type, prefix func(*Type) string) string { //nolint:gocyclo,funlen // one case per kind
	if t == nil {
		return "<nil>"
	}
	pre := ""
	if prefix != nil {
		pre = prefix(t)
	}
	switch k := t.Kind.(type) {
	case IntType:
		return k.Name
	case FloatType:
		return k.Name
	case BoolType:
		return "Bool"
	case VoidType:
		return "void"
	case NeverType:
		return "never"
	case ErrorType:
		if k.Name == "" {
			// A type identifier is always capitalized, so `_` is a spelling no
			// type has and none can be confused with. `?` would read as the
			// optional it forms.
			return "_"
		}
		return k.Name
	case RefType:
		if k.Mut {
			return "&mut " + DisplayWith(k.Elem, prefix)
		}
		return "&" + DisplayWith(k.Elem, prefix)
	case SliceType:
		if k.Mut {
			return "[]mut " + DisplayWith(k.Elem, prefix)
		}
		return "[]" + DisplayWith(k.Elem, prefix)
	case ArrayType:
		return "[" + DisplayWith(k.Len, prefix) + "]" + DisplayWith(k.Elem, prefix)
	case ValueType:
		return k.Value.String()
	case FunType:
		// `noescape`, `nostore`, `sync` and `unsafe` are part of the type,
		// not decoration: each decides where a fun value may be assigned, so
		// a diagnostic that omits one would print two different types
		// identically.
		params := make([]string, 0, len(k.Params))
		for i, p := range k.Params {
			marks := ""
			if k.IsNoescape(i) {
				marks += "noescape "
			}
			if k.IsNostore(i) {
				marks += "nostore "
			}
			params = append(params, marks+DisplayWith(p, prefix))
		}
		ret := DisplayWith(k.Return, prefix)
		if k.NostoreReturn {
			ret = "nostore " + ret
		}
		if k.NoescapeReturn {
			ret = "noescape " + ret
		}
		head := ""
		if k.Unsafe {
			head += "unsafe "
		}
		if k.Sync {
			head += "sync "
		}
		return head + "fun(" + strings.Join(params, ", ") + ") " + ret
	case StructType:
		return pre + displayNamed(k.Name, k.TypeArgs, prefix)
	case UnionType:
		return pre + displayNamed(k.Name, k.TypeArgs, prefix)
	case EnumType:
		return pre + k.Name
	case ShapeType:
		return pre + displayNamed(k.DeclName, k.TypeArgs, prefix)
	case TypeParamType:
		return k.Name
	case AssocType:
		return DisplayWith(k.Param, prefix) + "." + base.Cast[TypeParamType](k.Assoc.Kind).Name
	case ModuleType:
		return "module " + k.Name
	case AllocatorType:
		return "Allocator"
	case PtrType:
		name := "Ptr"
		if k.Mut {
			name = "PtrMut"
		}
		if k.Elem == nil {
			return name
		}
		return name + "<" + DisplayWith(k.Elem, prefix) + ">"
	default:
		panic(fmt.Sprintf("types.Display: unhandled kind %T", k))
	}
}

//nolint:gochecknoglobals
var intTypes = []IntType{
	{"I8", true, 8, big.NewInt(-128), big.NewInt(127)},
	{"I16", true, 16, big.NewInt(-32768), big.NewInt(32767)},
	{"I32", true, 32, big.NewInt(-2147483648), big.NewInt(2147483647)},
	{"Int", true, 64, big.NewInt(-9223372036854775808), big.NewInt(9223372036854775807)},
	{"U8", false, 8, big.NewInt(0), big.NewInt(255)},
	{"U16", false, 16, big.NewInt(0), big.NewInt(65535)},
	{"U32", false, 32, big.NewInt(0), big.NewInt(4294967295)},
	{"U64", false, 64, big.NewInt(0), new(big.Int).SetUint64(18446744073709551615)},
	{
		"I128",
		true,
		128,
		new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 127)),
		new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 127), big.NewInt(1)),
	},
	{"U128", false, 128, big.NewInt(0), new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 128), big.NewInt(1))},
	{"Rune", false, 32, big.NewInt(0), big.NewInt(4294967295)},
}

//nolint:gochecknoglobals
var floatTypes = []FloatType{
	{"Float", 64},
	{"F32", 32},
}

func displayNamed(name string, args []*Type, prefix func(*Type) string) string {
	if len(args) == 0 {
		return name
	}
	parts := make([]string, 0, len(args))
	for _, a := range args {
		parts = append(parts, DisplayWith(a, prefix))
	}
	return name + "<" + strings.Join(parts, ", ") + ">"
}
