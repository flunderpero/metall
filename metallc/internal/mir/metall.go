package mir

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// PrintMetall renders MIR as pseudo-Metall, the read-what-the-compiler-
// decided view. It is deliberately not surface Metall: local slots are
// declared up front (`mut i Int`), every store is a plain assignment, calls
// name their mangled target with the receiver and defaults already in the
// argument list, and short-circuiting has become `if`.
func PrintMetall(p *Program) string {
	out := &mirPrinter{sb: strings.Builder{}, indent: 0, names: nil}
	for _, g := range p.Globals {
		out.writeLine(fmt.Sprintf("global %s %s", g.Name, types.Display(g.Type)))
	}
	if len(p.Globals) > 0 {
		out.writeLine("")
	}
	for i, f := range p.Funs {
		if i > 0 {
			out.writeLine("")
		}
		out.writeFun(f)
	}
	if p.ConstInit != nil {
		out.writeLine("")
		out.writeFun(p.ConstInit)
	}
	return strings.TrimRight(out.sb.String(), "\n") + "\n"
}

type mirPrinter struct {
	sb     strings.Builder
	indent int
	names  map[*Local]string
}

func (p *mirPrinter) writeLine(s string) {
	if s == "" {
		p.sb.WriteString("\n")
		return
	}
	p.sb.WriteString(strings.Repeat("    ", p.indent))
	p.sb.WriteString(s)
	p.sb.WriteString("\n")
}

// buildLocalNames gives every slot a unique display name: the source name when
// unambiguous, name@index when two slots share it.
func buildLocalNames(f *Fun) map[*Local]string {
	seen := map[string]int{}
	for _, l := range f.Locals {
		seen[l.Name]++
	}
	names := map[*Local]string{}
	for _, l := range f.Locals {
		if seen[l.Name] > 1 {
			names[l] = fmt.Sprintf("%s@%d", l.Name, l.Index)
			continue
		}
		names[l] = l.Name
	}
	return names
}

func (p *mirPrinter) writeFun(f *Fun) {
	p.names = buildLocalNames(f)
	params := make([]string, 0, len(f.Params))
	isParam := map[*Local]bool{}
	for _, param := range f.Params {
		params = append(params, p.names[param]+" "+param.Type.String())
		isParam[param] = true
	}
	p.writeLine("fun " + f.Name + "(" + strings.Join(params, ", ") + ") " + f.Return.String() + " {")
	p.indent++
	for _, l := range f.Locals {
		if !isParam[l] {
			p.writeLine("mut " + p.names[l] + " " + l.Type.String())
		}
	}
	for _, e := range f.Body.Exprs {
		p.writeStmt(e)
	}
	p.indent--
	p.writeLine("}")
}

func (p *mirPrinter) writeBlockBody(b *Block) {
	p.indent++
	for _, e := range b.Exprs {
		p.writeStmt(e)
	}
	p.indent--
}

func (p *mirPrinter) writeStmt(e Expr) {
	switch e := e.(type) {
	case *Store:
		p.writeLine(p.formatPlace(e.Place) + " = " + p.formatExpr(e.Value, 0))
	case *If:
		p.writeLine("if " + p.formatExpr(e.Cond, 0) + " {")
		p.writeBlockBody(e.Then)
		if e.Else == nil {
			p.writeLine("}")
			break
		}
		p.writeLine("} else {")
		p.writeBlockBody(e.Else)
		p.writeLine("}")
	case *Switch:
		p.writeMatchBlock(e)
	case *Loop:
		p.writeLine("for {")
		p.writeBlockBody(e.Body)
		p.writeLine("}")
	case *Break:
		p.writeLine("break")
	case *Continue:
		p.writeLine("continue")
	case *Return:
		p.writeLine("return " + p.formatExpr(e.Value, 0))
	case *Block:
		p.writeLine("{")
		p.writeBlockBody(e)
		p.writeLine("}")
	default:
		p.writeLine(p.formatExpr(e, 0))
	}
}

// writeMatchBlock renders a Switch in surface-match style: one `case` line per
// candidate naming its case's variants, the binding (with `&`/`&mut` for a
// ref binding), and the guard as a trailing `if`.
func (p *mirPrinter) writeMatchBlock(e *Switch) {
	ut := e.Subject.Type()
	if ref, isRef := ut.Kind.(types.RefType); isRef {
		ut = ref.Elem
	}
	p.writeLine("match " + p.formatExpr(e.Subject, 0) + " {")
	p.indent++
	for _, c := range e.Cases {
		names := make([]string, 0, len(c.Tags))
		for _, tag := range c.Tags {
			names = append(names, buildTagName(ut, tag))
		}
		for _, cand := range c.Candidates {
			patterns := names
			if cand.Discr != nil {
				patterns = make([]string, 0, len(cand.Discr.Values))
				for _, value := range cand.Discr.Values {
					patterns = append(patterns, buildTagName(cand.Discr.Enum, value))
				}
			}
			s := "case " + strings.Join(patterns, " or ") + p.buildBindingName(cand.Binding, cand.BindRef)
			if cand.Guard != nil {
				s += " if " + p.formatExpr(cand.Guard, 0)
			}
			p.writeLine(s + ":")
			p.writeBlockBody(cand.Body)
		}
	}
	if e.Else != nil {
		p.writeLine("else" + p.buildBindingName(e.Else.Binding, e.Else.BindRef) + ":")
		p.writeBlockBody(e.Else.Body)
	}
	p.indent--
	p.writeLine("}")
}

// Render one dispatch value.
//
// It is the union variant's type, the enum variant the discriminant names, or
// for a `when` the value itself. An open root's own type lists no variants,
// so the raw discriminant prints in marked pseudo syntax.
func buildTagName(subject *types.Type, tag int) string {
	switch k := subject.Kind.(type) {
	case types.UnionType:
		return k.Variants[tag].String()
	case types.EnumType:
		for _, v := range k.Variants {
			if v.Tag.Int64() == int64(tag) {
				return k.Name + "." + v.Name
			}
		}
		return fmt.Sprintf("%s(tag %d)", k.Name, tag)
	case types.IntType:
		return strconv.Itoa(tag)
	case types.BoolType:
		return strconv.FormatBool(tag != 0)
	default:
		panic(fmt.Sprintf("cannot print match subject type %T", subject.Kind))
	}
}

func (p *mirPrinter) buildBindingName(binding *Local, bindRef bool) string {
	if binding == nil {
		return ""
	}
	s := " "
	if bindRef {
		s += "&"
		if ref, isRef := binding.Type.Kind.(types.RefType); isRef && ref.Mut {
			s += "mut "
		}
	}
	return s + p.names[binding]
}

// buildBinPrec mirrors the surface precedence for the operators MIR kept, so the
// printer only parenthesizes where re-reading would bind differently.
func buildBinPrec(op BinOp) int {
	switch op {
	case BinOpEq, BinOpNeq, BinOpLt, BinOpLte, BinOpGt, BinOpGte:
		return 2
	case BinOpBitOr:
		return 3
	case BinOpBitXor:
		return 4
	case BinOpBitAnd:
		return 5
	case BinOpShl, BinOpShr:
		return 6
	case BinOpAdd, BinOpSub, BinOpWrapAdd, BinOpWrapSub:
		return 7
	case BinOpMul, BinOpDiv, BinOpMod, BinOpWrapMul:
		return 8
	}
	panic(fmt.Sprintf("unknown mir binary operator %q", op))
}

const unaryPrec = 9

// formatPlace renders a place as its access path (`p.x`, `c.inner.n`, `ptr.*`),
// with no extra ceremony.
func (p *mirPrinter) formatPlace(pl Place) string {
	switch pl := pl.(type) {
	case *LocalPlace:
		return p.names[pl.Local]
	case *GlobalPlace:
		return pl.Global.Name
	case *FieldPlace:
		st := base.Cast[types.StructType](pl.Base.Type().Kind)
		return p.formatPlace(pl.Base) + "." + st.Fields[pl.Field].Name
	case *DerefPlace:
		return p.formatExpr(pl.Ptr, unaryPrec) + ".*"
	case *IndexPlace:
		// An unchecked access is not expressible in surface Metall; mark it.
		idx := p.formatExpr(pl.Index, 0)
		if pl.Unchecked {
			idx += " unchecked"
		}
		return p.formatPlace(pl.Base) + "[" + idx + "]"
	default:
		panic(fmt.Sprintf("cannot print mir place %T", pl))
	}
}

func (p *mirPrinter) formatExpr(e Expr, minPrec int) string { //nolint:funlen // one case per node
	switch e := e.(type) {
	case *Load:
		return p.formatPlace(e.Place)
	case *AddrOf:
		if e.Mut {
			return "&mut " + p.formatPlace(e.Place)
		}
		return "&" + p.formatPlace(e.Place)
	case *StructMake:
		st := base.Cast[types.StructType](e.Type().Kind)
		args := make([]string, 0, len(e.Fields))
		for _, f := range e.Fields {
			args = append(args, p.formatExpr(f, 0))
		}
		return st.Name + "(" + strings.Join(args, ", ") + ")"
	case *UnionMake:
		ut := base.Cast[types.UnionType](e.Type().Kind)
		return ut.Name + "(" + p.formatExpr(e.Value, 0) + ")"
	case *ArrayMake:
		elems := make([]string, 0, len(e.Elems))
		for _, el := range e.Elems {
			elems = append(elems, p.formatExpr(el, 0))
		}
		return "[" + strings.Join(elems, ", ") + "]"
	case *ArrayFill:
		if e.Value == nil {
			elem := base.Cast[types.ArrayType](e.Type().Kind).Elem
			return fmt.Sprintf("[%d uninit %s]", e.Len, elem)
		}
		return fmt.Sprintf("[%d of %s]", e.Len, p.formatExpr(e.Value, 0))
	case *EmptySliceMake:
		return "[]"
	case *Len:
		return p.formatExpr(e.Value, unaryPrec) + ".len"
	case *SliceMake:
		return p.formatExpr(e.Base, unaryPrec) + "[" + p.formatExpr(e.Lo, 0) + ".." + p.formatExpr(e.Hi, 0) + "]"
	case *EnumData:
		et := base.Cast[types.EnumType](e.Value.Type().Kind)
		assoc := base.Cast[types.StructType](et.Assoc.Kind)
		return p.formatExpr(e.Value, unaryPrec) + "." + assoc.Fields[e.Field].Name
	case *EnumFromTag:
		enum := base.Cast[types.UnionType](e.Type().Kind).Variants[e.SomeTag]
		return "enums.from_tag<" + types.Display(enum) + ">(" + p.formatExpr(e.Value, 0) + ")"
	case *IntConst:
		if et, isEnum := e.Type().Kind.(types.EnumType); isEnum {
			for _, v := range et.Variants {
				if v.Tag != nil && v.Tag.Cmp(e.Value) == 0 {
					return et.Name + "." + v.Name
				}
			}
		}
		return e.Value.String()
	case *FloatConst:
		return fmt.Sprintf("%g", e.Value)
	case *BoolConst:
		if e.Value {
			return "true"
		}
		return "false"
	case *StrConst:
		return fmt.Sprintf("%q", e.Value)
	case *Panic:
		return "panic(" + p.formatExpr(e.Message, 0) + ")"
	case *ArenaCreate:
		return "Arena()"
	case *ArenaDestroy:
		// Not expressible in surface Metall: destruction is implicit there.
		return "__arena_destroy(" + p.formatExpr(e.Arena, 0) + ")"
	case *ArenaSub:
		return p.formatExpr(e.Arena, unaryPrec) + ".arena()"
	case *ArenaAlloc:
		return p.formatExpr(e.Arena, unaryPrec) + ".new(" + p.formatExpr(e.Value, 0) + ")"
	case *ArenaSliceNew:
		if e.Default == nil {
			return p.formatExpr(e.Arena, unaryPrec) + ".slice_uninit(" + p.formatExpr(e.Len, 0) + ")"
		}
		return p.formatExpr(
			e.Arena,
			unaryPrec,
		) + ".slice(" + p.formatExpr(
			e.Len,
			0,
		) + ", " + p.formatExpr(
			e.Default,
			0,
		) + ")"
	case *ArenaGrow:
		if e.Default == nil {
			return p.formatExpr(
				e.Arena,
				unaryPrec,
			) + ".grow_uninit(" + p.formatExpr(
				e.Slice,
				0,
			) + ", " + p.formatExpr(
				e.NewLen,
				0,
			) + ")"
		}
		return p.formatExpr(e.Arena, unaryPrec) + ".grow(" +
			p.formatExpr(e.Slice, 0) + ", " + p.formatExpr(e.NewLen, 0) + ", " + p.formatExpr(e.Default, 0) + ")"
	case *PtrToInt:
		return p.formatExpr(e.Value, unaryPrec) + ".as_u64()"
	case *PtrNull:
		return types.Display(e.Type()) + ".null()"
	case *PtrCast:
		// Which reinterpretation it was (cast_ptr/as_ptr/ref_ptr) is gone;
		// only the resulting type matters.
		return "__ptr_cast(" + p.formatExpr(e.Value, 0) + ")"
	case *PtrOffset:
		return p.formatExpr(e.Ptr, unaryPrec) + ".offset(" + p.formatExpr(e.Offset, 0) + ")"
	case *SlicePtr:
		return "ffi.slice_ptr(" + p.formatExpr(e.Slice, 0) + ")"
	case *PtrAsSlice:
		return p.formatExpr(e.Ptr, unaryPrec) + ".as_slice(" + p.formatExpr(e.Len, 0) + ")"
	case *TypeLayout:
		if e.Align {
			return "ffi.alignof<" + types.Display(e.Of) + ">()"
		}
		return "ffi.sizeof<" + types.Display(e.Of) + ">()"
	case *Asm:
		return fmt.Sprintf("asm.asm(%q, %s, %q)", e.Code, p.formatExpr(e.Values, 0), e.Scratch)
	case *Call:
		args := make([]string, 0, len(e.Args))
		for _, a := range e.Args {
			args = append(args, p.formatExpr(a, 0))
		}
		return e.Fun.Name + "(" + strings.Join(args, ", ") + ")"
	case *FunValue:
		return e.Fun.Name
	case *ClosureMake:
		// Not expressible in surface Metall: the pseudo form names the
		// lowered body fun and lists the env fields in capture order.
		fields := make([]string, 0, len(e.Env.Fields))
		for _, f := range e.Env.Fields {
			fields = append(fields, p.formatExpr(f, 0))
		}
		s := "closure " + e.Fun.Name + "[" + strings.Join(fields, ", ") + "]"
		if e.Arena != nil {
			return p.formatExpr(e.Arena, unaryPrec) + ".closure(" + s + ")"
		}
		return s
	case *CallIndirect:
		args := make([]string, 0, len(e.Args))
		for _, a := range e.Args {
			args = append(args, p.formatExpr(a, 0))
		}
		return p.formatExpr(e.Callee, unaryPrec+1) + "(" + strings.Join(args, ", ") + ")"
	case *Binary:
		prec := buildBinPrec(e.Op)
		s := p.formatExpr(e.LHS, prec) + " " + string(e.Op) + " " + p.formatExpr(e.RHS, prec+1)
		if prec < minPrec {
			return "(" + s + ")"
		}
		return s
	case *Unary:
		op := string(e.Op)
		if e.Op == UnOpNot {
			op += " "
		}
		s := op + p.formatExpr(e.Operand, unaryPrec)
		if unaryPrec < minPrec {
			return "(" + s + ")"
		}
		return s
	case *If, *Switch, *Block, *Loop, *Store, *Return, *Break, *Continue:
		// Statement-shaped forms in value position print on their own lines.
		nested := &mirPrinter{sb: strings.Builder{}, indent: p.indent, names: p.names}
		nested.writeStmt(e)
		return strings.TrimSpace(strings.TrimPrefix(nested.sb.String(), strings.Repeat("    ", p.indent)))
	default:
		panic(fmt.Sprintf("cannot print mir expr %T", e))
	}
}
