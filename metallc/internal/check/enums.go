package check

import (
	"math"
	"math/big"
	"slices"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// completeEnum fills an enum declaration: the backing integer type (inherited
// from the root for a subset), the associated-data params and their
// synthesized struct, and the variants. Standalone closed enums get their tags
// (sequential or explicit), while subsets of an open root are numbered by the
// whole-program pool pass (assignEnumTags). Each variant is bound as a member
// of the enum (`Color.red`), so it resolves like any namespaced name.
func (c *Checker) completeEnum(d *hir.Enum, baseType *types.Type) { //nolint:gocognit // linear per-rule checks
	if c.enumsCompleted[d] {
		return
	}
	c.enumsCompleted[d] = true
	et := base.Cast[types.EnumType](baseType.Kind)
	// An enum that does not complete keeps the error type as its backing rather
	// than nothing at all, so whatever reads the integer behind it (a subset
	// of it, `T.Item` through the Enum shape, a `tag` field) finds a type and
	// hands the error on instead of a hole.
	et.Backing = c.reg.Error
	baseType.Kind = et
	// The root is the only enum this one reads, so it completes first and its
	// backing is recorded by the time the subset rules below read it. Marking
	// d completed above is what stops an enum that subsets itself, directly or
	// round a ring of them: every enum in such a ring is open, and the rule
	// that a subset must have variants reports each one from how it is
	// written, without reading the next one along.
	if root, rootBaseType := c.enumDeclRoot(d); root != nil {
		c.completeEnum(root, rootBaseType)
	}
	backing, _ := c.resolveType(d.Backing)
	switch k := backing.Kind.(type) {
	// A backing that could not be read is kept as the enum's, the way a struct
	// keeps a field it could not read: what the params and the variants must
	// look like is written out on the declaration and never reads it, and the
	// two rules that do read it (a tag fits, the variants fit) stand down on
	// their own.
	case types.IntType, types.ErrorType:
		et.Backing = backing
		if !c.resolveEnumParams(d, &et) {
			return
		}
		et.Assoc = c.reg.New(d.Origin(), types.StructType{
			Name: d.Name.Name + "$assoc", Fields: c.buildAssocFields(et), TypeArgs: nil,
		})
	case types.EnumType:
		if !k.IsOpen {
			c.errorf(d.Backing, "enum %s: %s is not an open enum and cannot be subsetted", d.Name, backing)
			return
		}
		if len(d.Params) > 0 {
			c.errorf(d, "subset enum %s cannot declare its own associated-data params", d.Name)
			return
		}
		if d.Open {
			// Which variants of the root this one picks out is what the
			// subset is, and that is read off the declaration, so a subset
			// naming none is reported here whatever became of the root.
			c.errorf(d, "enum %s: a subset of an open enum must have variants", d.Name)
			return
		}
		et.Root = backing
		et.Backing = k.Backing
		et.Params = k.Params
		et.Assoc = k.Assoc
	default:
		c.errorf(d.Backing, "enum %s must be backed by an integer type or an open enum, got %s",
			d.Name, backing)
		return
	}
	// checkEnumAssocValues holds each recorded value to the param it was matched
	// to, reading the params off the type, and the record is written variant by
	// variant, so the params go on the type before that starts. The rest of what
	// the enum is waits for it to complete.
	incomplete := base.Cast[types.EnumType](baseType.Kind)
	incomplete.Params = et.Params
	baseType.Kind = incomplete
	if !d.Open && !c.resolveEnumVariants(d, baseType, &et) {
		return
	}
	baseType.Kind = et
	for i, v := range d.Variants {
		c.declareMemberOn(
			baseType,
			v.Name.Name,
			&Binding{Name: v.Name.Name, Type: baseType, Decl: d.Variants[i], Mut: false, Module: c.module, Shape: nil},
		)
	}
	c.info.Enums = append(c.info.Enums, baseType)
}

func (c *Checker) resolveEnumParams(d *hir.Enum, et *types.EnumType) bool {
	seen := map[string]bool{}
	for _, p := range d.Params {
		if seen[p.Name.Name] {
			c.errorf(p, "duplicate associated-data field: %s", p.Name)
			return false
		}
		seen[p.Name.Name] = true
		if p.Name.Name == "debug_name" || p.Name.Name == "tag" || p.Name.Name == "eq" {
			c.errorf(p, "%s is a reserved associated-data field name", p.Name)
			return false
		}
		if p.Default != nil {
			c.errorf(p.Default, "associated-data field defaults are not supported; use ?T for an optional field")
			return false
		}
		if p.Noescape {
			c.errorf(p, "noescape applies to function parameters, not to an enum's associated data")
		}
		if p.Nostore {
			c.errorf(p, "nostore applies to function parameters, not to an enum's associated data")
		}
		// A field whose type is unknown is kept, so the enum still completes
		// and its variants still bind as members. Every read of the field
		// hands the error type on.
		t, _ := c.resolveType(p.Type)
		et.Params = append(et.Params, types.StructField{Name: p.Name.Name, Type: t, Pub: true})
	}
	return true
}

func (c *Checker) buildAssocFields(et types.EnumType) []types.StructField {
	str, ok := c.scope.lookup("Str")
	if !ok {
		panic(base.Errorf("prelude type Str is not declared"))
	}
	fields := make([]types.StructField, 0, len(et.Params)+2)
	fields = append(fields,
		types.StructField{Name: "debug_name", Type: str.Type, Pub: true},
		types.StructField{Name: "tag", Type: et.Backing, Pub: true})
	return append(fields, et.Params...)
}

// resolveEnumVariants checks a closed enum's variants: unique names and the
// explicit-tag rules (all-or-none, in backing range, unique, never on a
// subset). A standalone enum without explicit tags is numbered 0..n-1 here,
// and each variant's associated values are matched to the params and recorded,
// variant by variant, in Info.EnumAssocArgs for checkEnumAssocValues to read.
func (c *Checker) resolveEnumVariants( //nolint:funlen,gocognit // linear per-rule checks
	d *hir.Enum, enumType *types.Type, et *types.EnumType,
) bool {
	backing, backingKnown := et.Backing.Kind.(types.IntType)
	isSubset := et.Root != nil
	explicitCount := 0
	seen := map[string]bool{}
	seenValue := map[string]bool{}
	assocArgs := make([][]hir.Expr, len(d.Variants))
	// Recorded before the loop and filled row by row, so the values matched
	// before a variant that stops the loop are still there to be checked.
	c.info.EnumAssocArgs[enumType] = assocArgs
	for i, v := range d.Variants {
		if v.Name.Name == "eq" {
			c.errorf(v, "eq is a reserved enum member name")
			return false
		}
		if seen[v.Name.Name] {
			c.errorf(v, "duplicate enum variant: %s", v.Name)
			return false
		}
		seen[v.Name.Name] = true
		debugName := v.Name.Name
		if isSubset {
			debugName = et.Module + "." + d.Name.Name + "." + v.Name.Name
		}
		info := types.EnumVariantInfo{Name: v.Name.Name, Tag: nil, DebugName: debugName}
		if v.Tag != nil {
			if isSubset {
				c.errorf(v.Tag, "subset enum variant %s cannot have an explicit tag", v.Name)
				return false
			}
			lit, isInt := v.Tag.(*hir.IntLit)
			if !isInt {
				c.errorf(v.Tag, "enum tag must be an integer literal")
				return false
			}
			// Which values a tag may take are the ones the integer type behind
			// the enum holds, so an unknown backing leaves nothing to hold it to.
			if backingKnown && (lit.Value.Cmp(backing.Min) < 0 || lit.Value.Cmp(backing.Max) > 0) {
				c.errorf(v.Tag, "tag %s does not fit backing type %s", lit.Value, backing.Name)
				return false
			}
			if seenValue[lit.Value.String()] {
				c.errorf(v.Tag, "duplicate enum tag: %s", lit.Value)
				return false
			}
			seenValue[lit.Value.String()] = true
			info.Tag = lit.Value
			explicitCount++
		}
		args, ok := c.resolveEnumAssocArgs(v, et.Params, backingKnown)
		if !ok {
			return false
		}
		assocArgs[i] = args
		et.Variants = append(et.Variants, info)
	}
	if explicitCount > 0 && explicitCount < len(et.Variants) {
		c.errorf(d, "enum %s: tags must be all-or-none", d.Name)
		return false
	}
	// Standalone closed enums get a self-contained 0..n numbering. Subset
	// tags come from the whole-program pool (assignEnumTags).
	if !isSubset && explicitCount == 0 {
		if backingKnown && big.NewInt(int64(len(et.Variants)-1)).Cmp(backing.Max) > 0 {
			c.errorf(d, "enum %s has %d variants, exceeding backing type %s", d.Name, len(et.Variants), backing.Name)
			return false
		}
		for i := range et.Variants {
			et.Variants[i].Tag = big.NewInt(int64(i))
		}
	}
	return true
}

// resolveEnumAssocArgs matches a variant's arguments (positional or named) to
// the enum's params, so the returned list holds each value in param order. An
// omitted optional param stays nil in it. What the values themselves may be is
// checkEnumAssocValues' business, once every name is bound.
//
// paramsKnown is false where the enum's backing could not be read: an
// integer-backed enum writes its params out and a subset takes the root's, and
// which of the two this is cannot be told without the backing.
func (c *Checker) resolveEnumAssocArgs(
	v *hir.EnumVariant, params []types.StructField, paramsKnown bool,
) ([]hir.Expr, bool) {
	if len(params) == 0 {
		if len(v.Args) > 0 && paramsKnown {
			c.errorf(v, "enum variant %s has associated data but the enum declares no params", v.Name)
			return nil, false
		}
		return nil, true
	}
	slots := make([]hir.Expr, len(params))
	pos := 0
	for _, a := range v.Args {
		idx := pos
		if a.Name != "" {
			idx = slices.IndexFunc(params, func(f types.StructField) bool { return f.Name == a.Name })
			if idx < 0 {
				c.errorf(a.Value, "unknown associated field: %s", a.Name)
				return nil, false
			}
		} else {
			if pos >= len(params) {
				c.errorf(a.Value, "enum variant %s: expected at most %d associated values", v.Name, len(params))
				return nil, false
			}
			pos++
		}
		if slots[idx] != nil {
			c.errorf(a.Value, "associated field %s given twice", params[idx].Name)
			return nil, false
		}
		slots[idx] = a.Value
	}
	for i, field := range params {
		// Whether a field may be left out is read off how it is written: only
		// a written `?T` may, and an unknown type is not one, so a field whose
		// type did not resolve still requires its value. An omitted optional
		// field stays nil, and its table cell becomes the option's None
		// constant during MIR lowering.
		if slots[i] == nil && !isOptionType(field.Type) {
			c.errorf(v, "enum variant %s: missing associated value for %s", v.Name, field.Name)
			return nil, false
		}
	}
	return slots, true
}

// checkEnumAssocValues holds every associated value completion recorded for an
// enum to its param's type, and to what a constant table cell can be: literals,
// negations of literals, bare variant references, and number or struct
// constructions of those.
//
// Which names a value may mention is only settled once every signature is
// declared, so this runs from checkDeclaredValues rather than from completion,
// where an enum written above the constant it names would be told the name does
// not exist. Each value is held to its own param, so one that is wrong says
// nothing about the next.
func (c *Checker) checkEnumAssocValues(enumType *types.Type) {
	params := base.Cast[types.EnumType](enumType.Kind).Params
	for _, slots := range c.info.EnumAssocArgs[enumType] {
		for i, value := range slots {
			if value == nil {
				continue
			}
			got, ok := c.check(value, params[i].Type)
			if ok && !c.isAssignable(params[i].Type, got) {
				c.reportTypeMismatch(value,
					"associated value type mismatch for "+params[i].Name, params[i].Type, got)
				continue
			}
			// The variant table is emitted as a constant global, so which forms
			// may stand here is read off the value as it is written, which holds
			// even for a value that is in error.
			//
			// A value the fold already reported on for the arithmetic itself (an
			// overflow, a division by zero) has its message. Only a form that
			// cannot become a table cell at all needs the general one.
			if c.checkConstAssocValue(value) == foldNotConstant {
				c.errorf(value, "enum associated value must be a constant expression")
			}
		}
	}
}

// Report whether MIR lowering can turn the expression into a constant table
// cell, folding the arithmetic it contains along the way.
//
// The table is emitted as a constant global, not filled at startup, so
// nothing here may compute at run time. Arithmetic on numbers is therefore
// evaluated now and the result recorded in Info.ConstFolds:
//
//	| cannon(rotation_speed=1.5 / 240.0, range=5.0)
//
// The other accepted forms are literals, bare variant references, and number
// or struct constructions of those. A read of a constant or a field stays out.
func (c *Checker) checkConstAssocValue(e hir.Expr) foldOutcome {
	switch e := e.(type) {
	case *hir.IntLit, *hir.FloatLit, *hir.BoolLit, *hir.StrLit, *hir.RuneLit:
		return foldOK
	case *hir.Unary, *hir.Binary:
		_, out := c.foldNum(e)
		return out
	case *hir.Ident, *hir.FieldAccess:
		if _, isVariant := c.info.EnumVariantRefs[e]; isVariant {
			return foldOK
		}
		return foldNotConstant
	case *hir.Construct:
		// Building a number, a struct or a union is a table cell as long as
		// every value it is built from is one. An arena needs no case here:
		// it is reported where it is written, like every arena without a name.
		for _, a := range e.Args {
			if out := c.checkConstAssocValue(a.Value); out != foldOK {
				return out
			}
		}
		return foldOK
	default:
		return foldNotConstant
	}
}

// foldOutcome is how a fold ended.
type foldOutcome int

const (
	// foldOK: the expression folded, and Info.ConstFolds holds its value.
	foldOK foldOutcome = iota
	// foldNotConstant: the expression is not a constant number. It may be
	// perfectly good code, so nothing is reported.
	foldNotConstant
	// foldRejected: the expression is constant but its arithmetic has no
	// result. The operation reported why, so a caller must not repeat it in
	// vaguer words.
	foldRejected
)

// Fold a number expression to a compile-time constant, recording it and
// every folded sub-expression in Info.ConstFolds.
//
// Integers fold as exact big.Ints and every step is range-checked against
// its own type, so the fold reports what the same arithmetic would panic
// with at run time instead of wrapping: `I8(100) + I8(100)` is an integer
// overflow, `1 / 0` a division by zero. The wrapping operators (`+%`) and
// the bit operators wrap by definition and are folded that way. An F32
// expression folds in single precision, so the constant is bit-for-bit what
// the target would compute.
//
// The outcome distinguishes the two ways a fold ends without a value, which
// a caller needs to phrase its own diagnostic.
func (c *Checker) foldNum(e hir.Expr) (ConstNum, foldOutcome) { //nolint:funlen // one case per operator
	t := c.info.Types[e]
	if t == nil || !isNumeric(t) {
		return ConstNum{}, foldNotConstant
	}
	var n ConstNum
	switch e := e.(type) {
	case *hir.IntLit:
		n = ConstNum{Int: e.Value, Float: 0}
	case *hir.FloatLit:
		// Pick the rounding by the checked type, see hir.FloatLit.
		if base.Cast[types.FloatType](t.Kind).Bits == 32 {
			if e.F32Value == nil {
				return ConstNum{}, foldNotConstant
			}
			n = ConstNum{Int: nil, Float: float64(*e.F32Value)}
		} else {
			n = ConstNum{Int: nil, Float: *e.F64Value}
		}
	case *hir.Construct:
		// A number construction only names the value's type (`F32(1.5)`),
		// so the folded argument is the whole result.
		if len(e.Args) != 1 {
			return ConstNum{}, foldNotConstant
		}
		operand, out := c.foldNum(e.Args[0].Value)
		if out != foldOK {
			return ConstNum{}, out
		}
		n = operand
	case *hir.Unary:
		operand, out := c.foldNum(e.Operand)
		if out != foldOK {
			return ConstNum{}, out
		}
		switch {
		case e.Op == hir.UnaryOpNeg && operand.Int != nil:
			n = ConstNum{Int: new(big.Int).Neg(operand.Int), Float: 0}
		case e.Op == hir.UnaryOpNeg:
			n = ConstNum{Int: nil, Float: -operand.Float}
		case e.Op == hir.UnaryOpBitNot && operand.Int != nil:
			// `~U8(0)` is 255, the bit pattern, not the exact -1.
			n = ConstNum{Int: wrapInt(new(big.Int).Not(operand.Int), base.Cast[types.IntType](t.Kind)), Float: 0}
		default:
			return ConstNum{}, foldNotConstant
		}
	case *hir.Binary:
		lhs, lhsOut := c.foldNum(e.LHS)
		rhs, rhsOut := c.foldNum(e.RHS)
		if lhsOut == foldRejected || rhsOut == foldRejected {
			return ConstNum{}, foldRejected
		}
		if lhsOut != foldOK || rhsOut != foldOK || (lhs.Int == nil) != (rhs.Int == nil) {
			return ConstNum{}, foldNotConstant
		}
		if lhs.Int == nil {
			var f float64
			switch e.Op { //nolint:exhaustive // the comparison and boolean operators do not yield a number
			case hir.BinaryOpAdd:
				f = lhs.Float + rhs.Float
			case hir.BinaryOpSub:
				f = lhs.Float - rhs.Float
			case hir.BinaryOpMul:
				f = lhs.Float * rhs.Float
			case hir.BinaryOpDiv:
				f = lhs.Float / rhs.Float
			case hir.BinaryOpMod:
				f = math.Mod(lhs.Float, rhs.Float)
			default:
				return ConstNum{}, foldNotConstant
			}
			// Rounding the double result down to F32 gives what the target
			// computes in single precision: for one `+ - * / %` on operands
			// that are already exact F32 values, double has enough bits
			// (53 >= 2*24+2) that the second rounding cannot change it.
			if base.Cast[types.FloatType](t.Kind).Bits == 32 {
				f = float64(float32(f))
			}
			n = ConstNum{Int: nil, Float: f}
		} else {
			k := base.Cast[types.IntType](t.Kind)
			switch e.Op { //nolint:exhaustive // the comparison and boolean operators do not yield a number
			case hir.BinaryOpAdd:
				n = ConstNum{Int: new(big.Int).Add(lhs.Int, rhs.Int), Float: 0}
			case hir.BinaryOpSub:
				n = ConstNum{Int: new(big.Int).Sub(lhs.Int, rhs.Int), Float: 0}
			case hir.BinaryOpMul:
				n = ConstNum{Int: new(big.Int).Mul(lhs.Int, rhs.Int), Float: 0}
			case hir.BinaryOpWrapAdd:
				n = ConstNum{Int: wrapInt(new(big.Int).Add(lhs.Int, rhs.Int), k), Float: 0}
			case hir.BinaryOpWrapSub:
				n = ConstNum{Int: wrapInt(new(big.Int).Sub(lhs.Int, rhs.Int), k), Float: 0}
			case hir.BinaryOpWrapMul:
				n = ConstNum{Int: wrapInt(new(big.Int).Mul(lhs.Int, rhs.Int), k), Float: 0}
			case hir.BinaryOpDiv, hir.BinaryOpMod:
				if rhs.Int.Sign() == 0 {
					c.errorf(e, "division by zero")
					return ConstNum{}, foldRejected
				}
				// The one signed division that overflows: the minimum divided
				// by -1 has no representation, and the remainder is computed
				// by the same instruction.
				if k.Signed && lhs.Int.Cmp(k.Min) == 0 && rhs.Int.Cmp(big.NewInt(-1)) == 0 {
					c.errorf(e, "integer overflow: %s %s %s", lhs.Int, e.Op, rhs.Int)
					return ConstNum{}, foldRejected
				}
				if e.Op == hir.BinaryOpDiv {
					n = ConstNum{Int: new(big.Int).Quo(lhs.Int, rhs.Int), Float: 0}
				} else {
					n = ConstNum{Int: new(big.Int).Rem(lhs.Int, rhs.Int), Float: 0}
				}
			case hir.BinaryOpBitAnd:
				n = ConstNum{Int: new(big.Int).And(lhs.Int, rhs.Int), Float: 0}
			case hir.BinaryOpBitOr:
				n = ConstNum{Int: new(big.Int).Or(lhs.Int, rhs.Int), Float: 0}
			case hir.BinaryOpBitXor:
				n = ConstNum{Int: new(big.Int).Xor(lhs.Int, rhs.Int), Float: 0}
			case hir.BinaryOpShl, hir.BinaryOpShr:
				if rhs.Int.Sign() < 0 || rhs.Int.Cmp(big.NewInt(int64(k.Bits))) >= 0 {
					c.errorf(e, "shift out of range: %s is not below the %d bits of %s", rhs.Int, k.Bits, k.Name)
					return ConstNum{}, foldRejected
				}
				if e.Op == hir.BinaryOpShl {
					// A left shift keeps only the bits that fit, like the target's.
					n = ConstNum{Int: wrapInt(new(big.Int).Lsh(lhs.Int, uint(rhs.Int.Uint64())), k), Float: 0}
				} else {
					n = ConstNum{Int: new(big.Int).Rsh(lhs.Int, uint(rhs.Int.Uint64())), Float: 0}
				}
			default:
				return ConstNum{}, foldNotConstant
			}
		}
	default:
		return ConstNum{}, foldNotConstant
	}
	if n.Int != nil {
		k := base.Cast[types.IntType](t.Kind)
		if n.Int.Cmp(k.Min) < 0 || n.Int.Cmp(k.Max) > 0 {
			c.errorf(e, "integer overflow: %s does not fit %s", n.Int, t)
			return ConstNum{}, foldRejected
		}
	}
	c.info.ConstFolds[e] = n
	return n, foldOK
}

// Reduce a value to the bit pattern the target's wrapping arithmetic leaves.
//
// `U8(255) +% U8(1)` is 0 and `I8(127) +% I8(1)` is -128: the exact result
// is taken modulo 2^bits and, for a signed type, the upper half of that
// range is folded back into the negative one.
func wrapInt(v *big.Int, k types.IntType) *big.Int {
	mod := new(big.Int).Lsh(big.NewInt(1), uint(k.Bits)) //nolint:gosec // an integer type is 8..128 bits wide
	wrapped := new(big.Int).Mod(v, mod)
	if wrapped.Cmp(k.Max) > 0 {
		wrapped.Sub(wrapped, mod)
	}
	return wrapped
}

func isOptionType(t *types.Type) bool {
	u, ok := t.Kind.(types.UnionType)
	return ok && (u.Name == "Option" || strings.HasPrefix(u.Name, "Option."))
}

// updateEnumTags packs every open enum's subset variants into one dense,
// whole-program tag pool sized by the root's integer type. Standalone closed
// enums were numbered at completion, so they are left untouched. Runs after
// all bodies checked (local enums included), before Info is consumed.
//
// The subsets are sorted first, so the numbers a program hands to C, and to
// anything that stored them, follow from the program and not from the order
// its modules happened to be checked in.
func (c *Checker) updateEnumTags() {
	rootSubsets := map[*types.Type][]*types.Type{}
	var roots []*types.Type
	for _, t := range c.info.Enums {
		et := base.Cast[types.EnumType](t.Kind)
		if et.Root == nil {
			continue
		}
		if _, seen := rootSubsets[et.Root]; !seen {
			roots = append(roots, et.Root)
		}
		rootSubsets[et.Root] = append(rootSubsets[et.Root], t)
	}
	slices.SortStableFunc(roots, compareEnumNames)
	for _, root := range roots {
		subsets := rootSubsets[root]
		slices.SortStableFunc(subsets, compareEnumNames)
		rootKind := base.Cast[types.EnumType](root.Kind)
		backing, backingKnown := rootKind.Backing.Kind.(types.IntType)
		var counter int64
		for _, subset := range subsets {
			et := base.Cast[types.EnumType](subset.Kind)
			for i := range et.Variants {
				et.Variants[i].Tag = big.NewInt(counter)
				counter++
			}
		}
		// How many variants the pool holds is what the root's integer type says,
		// and an unknown one says nothing.
		if backingKnown && counter > 0 && big.NewInt(counter-1).Cmp(backing.Max) > 0 {
			c.diags = append(c.diags, *base.NewDiagnostic(root.Origin.Span,
				"open enum %s has %d variants across all subsets, exceeding backing type %s",
				rootKind.Name, counter, backing.Name))
		}
	}
}

// compareEnumNames orders two enums by their unique name: what they are
// written as, then the module that declares it. The module is what tells
// `enum Sub Err` in one module from `enum Sub Err` in another, and without it
// the two compare equal and take whichever numbers the `use` lines lead to.
// The written name comes first because that is the order the pool already
// numbers in, and the numbers are ABI.
//
// Two enums can share even that: one module may declare `enum Sub Err` twice,
// once in each of two function bodies. A stable sort leaves those in the order
// that module writes them, which no other module's `use` lines can change.
func compareEnumNames(a, b *types.Type) int {
	ae := base.Cast[types.EnumType](a.Kind)
	be := base.Cast[types.EnumType](b.Kind)
	if n := strings.Compare(ae.Name, be.Name); n != 0 {
		return n
	}
	return strings.Compare(ae.Module, be.Module)
}
