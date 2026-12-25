package hir

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/flunderpero/metall/metallc/internal/base"
)

// PrintMetall renders HIR as Metall source, the primary way to inspect what
// lowering did. The output is valid Metall wherever the surface language can
// express the form. HIR-only forms print in <angle-bracket> pseudo syntax:
// the try success pattern prints as `case <try>`, an inferred fun-literal
// type as `<inferred>`.
func PrintMetall(m *Module) string {
	p := &metallPrinter{}
	for i, d := range m.Decls {
		if i > 0 {
			p.writeLine("")
		}
		p.writeDecl(d)
	}
	return strings.TrimRight(p.sb.String(), "\n") + "\n"
}

// PrintMetallExpr renders a single expression statement-style, the entry
// point for stmt-level tests and dumps.
func PrintMetallExpr(e Expr) string {
	p := &metallPrinter{}
	p.writeStmt(e)
	return strings.TrimRight(p.sb.String(), "\n") + "\n"
}

// PrintMetallType renders one type expression the way it is written in Metall.
func PrintMetallType(t TypeExpr) string {
	p := &metallPrinter{}
	return p.formatTypeExpr(t)
}

// PrintMetallPattern renders one pattern of a `when` arm the way it is written
// in Metall.
func PrintMetallPattern(pattern *ValuePattern) string {
	p := &metallPrinter{}
	return p.formatValuePattern(pattern)
}

type metallPrinter struct {
	sb     strings.Builder
	indent int
}

func (p *metallPrinter) writeLine(s string) {
	if s == "" {
		p.sb.WriteString("\n")
		return
	}
	p.sb.WriteString(strings.Repeat("    ", p.indent))
	p.sb.WriteString(s)
	p.sb.WriteString("\n")
}

func (p *metallPrinter) writeDecl(d Decl) {
	switch d := d.(type) {
	case *Import:
		s := "use "
		if d.Pub {
			s = "pub use "
		}
		if d.Alias.Name != "" {
			s += d.Alias.Name + " = "
		}
		p.writeLine(s + strings.Join(d.Segments, "."))
	case *Export:
		p.writeLine("export " + d.Name.Name + " = " + p.formatExpr(d.Target, 0))
	case *Fun:
		p.writeFun(d)
	case *Struct:
		p.writeStruct(d)
	case *Union:
		p.writeLine(p.formatMods(d.Pub, d.Nocopy, d.Unsafe, d.Sync) + "union " + d.Name.Name +
			p.formatTypeParams(d.TypeParams) + " = " + p.formatTypeList(d.Variants, " | "))
	case *Enum:
		p.writeEnum(d)
	case *Shape:
		p.writeLine(p.formatMods(d.Pub, false, false, SyncNone) + "shape " + d.Name.Name +
			p.formatTypeParams(d.TypeParams) + " {")
		p.indent++
		for _, f := range d.Funs {
			p.writeLine(p.formatFunSignature(f))
		}
		p.indent--
		p.writeLine("}")
	case *GlobalLet:
		p.writeLine(
			p.formatLetHead(
				d.Pub,
				d.Mut,
				joinOwner(d.Owner.Name, d.Name.Name),
				d.Type,
			) + " = " + p.formatExpr(
				d.Value,
				0,
			),
		)
	default:
		panic(base.Errorf("cannot print decl %T", d))
	}
}

func joinOwner(owner, name string) string {
	if owner == "" {
		return name
	}
	return owner + "." + name
}

// Render the modifiers of a type declaration in the one order the parser
// takes them: `pub nocopy unsafe sync struct`.
func (p *metallPrinter) formatMods(pub bool, nocopy bool, unsafe bool, sync SyncMode) string {
	s := ""
	if pub {
		s += "pub "
	}
	if nocopy {
		s += "nocopy "
	}
	if unsafe {
		s += "unsafe "
	}
	switch sync {
	case SyncSync:
		s += "sync "
	case SyncUnsync:
		s += "unsync "
	case SyncNone:
	}
	return s
}

func (p *metallPrinter) formatLetHead(pub bool, mut bool, name string, type_ TypeExpr) string {
	s := ""
	if pub {
		s = "pub "
	}
	if mut {
		s += "mut " + name
	} else {
		s += "let " + name
	}
	if type_ != nil {
		s += " " + p.formatTypeExpr(type_)
	}
	return s
}

func (p *metallPrinter) writeFun(f *Fun) {
	if f.Body == nil {
		p.writeLine(p.formatFunSignature(f))
		return
	}
	if len(f.Body.Exprs) == 0 {
		p.writeLine(p.formatFunSignature(f) + " {}")
		return
	}
	p.writeLine(p.formatFunSignature(f) + " {")
	p.writeBlockBody(f.Body)
	p.writeLine("}")
}

func (p *metallPrinter) formatFunSignature(f *Fun) string {
	s := ""
	if f.Pub {
		s += "pub "
	}
	if f.Extern {
		s += "extern"
		if f.ExternName != joinOwner(f.Owner.Name, f.Name.Name) {
			s += "(" + strconv.Quote(f.ExternName) + ")"
		}
		s += " "
	}
	switch f.Sync {
	case SyncSync:
		s += "sync "
	case SyncUnsync:
		s += "unsync "
	case SyncNone:
	}
	// An extern fun is unsafe without writing it, and cannot write it.
	if f.Unsafe && !f.Extern {
		s += "unsafe "
	}
	params := make([]string, 0, len(f.Params)+1)
	for i, param := range f.Params {
		ps := param.Name.Name + " "
		if f.Variadic != nil && i == *f.Variadic {
			ps = "... " + ps
		}
		if param.Noescape {
			ps += "noescape "
		}
		if param.Nostore {
			ps += "nostore "
		}
		ps += p.formatTypeExpr(param.Type)
		if param.Default != nil {
			ps += " = " + p.formatExpr(param.Default, 0)
		}
		params = append(params, ps)
	}
	if f.Variadic != nil && *f.Variadic == len(f.Params) {
		params = append(params, "...")
	}
	s += "fun " + joinOwner(f.Owner.Name, f.Name.Name) + p.formatTypeParams(f.TypeParams) +
		"(" + strings.Join(params, ", ") + ") "
	if f.NoescapeReturn {
		s += "noescape "
	}
	if f.NostoreReturn {
		s += "nostore "
	}
	return s + p.formatTypeExpr(f.Return)
}

func (p *metallPrinter) formatTypeParams(tps []*TypeParam) string {
	if len(tps) == 0 {
		return ""
	}
	parts := make([]string, 0, len(tps))
	for _, tp := range tps {
		s := ""
		switch tp.Sync {
		case SyncSync:
			s = "sync "
		case SyncUnsync:
			s = "unsync "
		case SyncNone:
		}
		s += tp.Name.Name
		if tp.Constraint != nil {
			s += " " + p.formatTypeExpr(tp.Constraint)
		}
		if tp.Default != nil {
			s += " = " + p.formatTypeExpr(tp.Default)
		}
		parts = append(parts, s)
	}
	return "<" + strings.Join(parts, ", ") + ">"
}

func (p *metallPrinter) writeStruct(d *Struct) {
	head := p.formatMods(
		d.Pub,
		d.Nocopy,
		d.Unsafe,
		d.Sync,
	) + "struct " + d.Name.Name + p.formatTypeParams(
		d.TypeParams,
	)
	if len(d.Fields) == 0 {
		p.writeLine(head + " {}")
		return
	}
	p.writeLine(head + " {")
	p.indent++
	for _, f := range d.Fields {
		s := ""
		if f.Pub {
			s = "pub "
		}
		p.writeLine(s + f.Name.Name + " " + p.formatTypeExpr(f.Type))
	}
	p.indent--
	p.writeLine("}")
}

func (p *metallPrinter) writeEnum(d *Enum) {
	s := ""
	if d.Pub {
		s = "pub "
	}
	s += "enum " + d.Name.Name
	if len(d.Params) > 0 {
		parts := make([]string, 0, len(d.Params))
		for _, param := range d.Params {
			parts = append(parts, param.Name.Name+" "+p.formatTypeExpr(param.Type))
		}
		s += "(" + strings.Join(parts, ", ") + ")"
	}
	s += " " + p.formatTypeExpr(d.Backing)
	if len(d.Variants) == 0 {
		p.writeLine(s)
		return
	}
	var variants []string
	for _, v := range d.Variants {
		vs := v.Name.Name
		if len(v.Args) > 0 {
			vs += "(" + p.formatArgs(v.Args) + ")"
		}
		if v.Tag != nil {
			vs += " = " + p.formatExpr(v.Tag, 0)
		}
		variants = append(variants, vs)
	}
	p.writeLine(s + " = " + strings.Join(variants, " | "))
}

// writeBlockBody prints the statements of a block at one deeper indent; the caller
// prints the braces so block-carrying forms (if, loops, funs) control their
// own head line.
func (p *metallPrinter) writeBlockBody(b *Block) {
	p.indent++
	for _, e := range b.Exprs {
		p.writeStmt(e)
	}
	p.indent--
}

func (p *metallPrinter) writeStmt(e Expr) { //nolint:funlen // one case per statement form
	switch e := e.(type) {
	case *Let:
		p.writeLine(p.formatLetHead(false, e.Mut, e.Name.Name, e.Type) + " = " + p.formatExpr(e.Value, 0))
	case *AllocatorLet:
		p.writeLine("let " + e.Name.Name + " = " + p.formatExpr(e.Value, 0))
	case *Discard:
		p.writeLine("_ = " + p.formatExpr(e.Value, 0))
	case *Assign:
		p.writeLine(p.formatExpr(e.Place, 0) + " " + string(e.Op) + "= " + p.formatExpr(e.Value, 0))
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
	case *Loop:
		p.writeLine("for {")
		p.writeBlockBody(e.Body)
		p.writeLine("}")
	case *ForIn:
		s := "for "
		if e.Ref {
			s += "&"
			if e.Mut {
				s += "mut "
			}
		}
		s += e.Binding.Name
		if e.Index.Name != "" {
			s += ", " + e.Index.Name
		}
		p.writeLine(s + " in " + p.formatExpr(e.Iter, 0) + " {")
		p.writeBlockBody(e.Body)
		p.writeLine("}")
	case *Break:
		p.writeLine("break")
	case *Continue:
		p.writeLine("continue")
	case *Return:
		p.writeLine("return " + p.formatExpr(e.Value, 0))
	case *Defer:
		p.writeLine("defer {")
		p.writeBlockBody(e.Body)
		p.writeLine("}")
	case *Match:
		p.writeMatch(e)
	case *ValueWhen:
		p.writeValueWhen(e)
	case *Try:
		p.writeTry(e)
	case *DeclStmt:
		p.writeDecl(e.Decl)
	case *Block:
		p.writeLine("{")
		p.writeBlockBody(e)
		p.writeLine("}")
	default:
		p.writeLine(p.formatExpr(e, 0))
	}
}

func (p *metallPrinter) writeTry(e *Try) {
	subject := p.formatExpr(e.Subject, 0)
	// A try inside a try is parenthesized, so an `is` or an `else` after it
	// stays with the try it was written for.
	if _, nested := e.Subject.(*Try); nested {
		subject = "(" + subject + ")"
	}
	s := "try " + subject
	if e.Is != nil {
		s += " is " + p.formatTypeExpr(e.Is)
	}
	if e.Else == nil {
		p.writeLine(s)
		return
	}
	s += " else"
	if e.Else.Binding.Name != "" {
		s += " " + e.Else.Binding.Name
	}
	p.writeLine(s + " {")
	p.writeBlockBody(e.Else.Body)
	p.writeLine("}")
}

func (p *metallPrinter) writeMatch(e *Match) {
	p.writeLine("match " + p.formatExpr(e.Subject, 0) + " {")
	p.indent++
	for _, arm := range e.Arms {
		s := "case " + p.formatTypeList(arm.Patterns, " or ")
		s += p.formatArmBinding(arm.Ref, arm.Mut, arm.Binding.Name)
		if arm.Guard != nil {
			s += " if " + p.formatExpr(arm.Guard, 0)
		}
		p.writeLine(s + ":")
		p.writeBlockBody(arm.Body)
	}
	if e.Else != nil {
		p.writeLine("else" + p.formatArmBinding(e.Else.Ref, e.Else.Mut, e.Else.Binding.Name) + ":")
		p.writeBlockBody(e.Else.Body)
	}
	p.indent--
	p.writeLine("}")
}

func (p *metallPrinter) writeValueWhen(e *ValueWhen) {
	p.writeLine("when " + p.formatExpr(e.Subject, 0) + " {")
	p.indent++
	for _, arm := range e.Arms {
		patterns := make([]string, 0, len(arm.Patterns))
		for _, pattern := range arm.Patterns {
			patterns = append(patterns, p.formatValuePattern(pattern))
		}
		s := "case " + strings.Join(patterns, " or ")
		if arm.Guard != nil {
			s += " if " + p.formatExpr(arm.Guard, 0)
		}
		p.writeLine(s + ":")
		p.writeBlockBody(arm.Body)
	}
	if e.Else != nil {
		p.writeLine("else:")
		p.writeBlockBody(e.Else)
	}
	p.indent--
	p.writeLine("}")
}

func (p *metallPrinter) formatValuePattern(pattern *ValuePattern) string {
	// A bound is written so that it holds no bare `or`, which separates the
	// patterns of one arm.
	s := p.formatExpr(pattern.Lo, 1)
	switch {
	case pattern.Hi == nil:
		return s
	case pattern.Inclusive:
		return s + "..=" + p.formatExpr(pattern.Hi, 1)
	default:
		return s + ".." + p.formatExpr(pattern.Hi, 1)
	}
}

func (p *metallPrinter) formatArmBinding(ref bool, mut bool, binding string) string {
	if binding == "" {
		return ""
	}
	s := " "
	if ref {
		s += "&"
		if mut {
			s += "mut "
		}
	}
	return s + binding
}

// buildBinPrec mirrors the parser's precedence table so the printer only
// parenthesizes where re-parsing would otherwise bind differently.
func buildBinPrec(op BinaryOp) int {
	switch op {
	case BinaryOpOr:
		return 0
	case BinaryOpAnd:
		return 1
	case BinaryOpEq, BinaryOpNeq, BinaryOpLt,
		BinaryOpLte, BinaryOpGt, BinaryOpGte:
		return 2
	case BinaryOpBitOr:
		return 3
	case BinaryOpBitXor:
		return 4
	case BinaryOpBitAnd:
		return 5
	case BinaryOpShl, BinaryOpShr:
		return 6
	case BinaryOpAdd, BinaryOpSub,
		BinaryOpWrapAdd, BinaryOpWrapSub:
		return 7
	case BinaryOpMul, BinaryOpDiv,
		BinaryOpMod, BinaryOpWrapMul:
		return 8
	}
	panic(base.Errorf("unknown binary operator %q", op))
}

const unaryPrec = 9

// formatExpr renders an expression, parenthesizing it if its own precedence is
// below minPrec (the binding strength of the surrounding operator).
func (p *metallPrinter) formatExpr(e Expr, minPrec int) string { //nolint:funlen,gocyclo // one case per node
	switch e := e.(type) {
	case *Ident:
		return e.Name + p.formatNameArgs(e.Name, e.TypeArgs)
	case *IntLit:
		return e.Value.String()
	case *FloatLit:
		if e.F64Value == nil {
			return "<float>"
		}
		s := strconv.FormatFloat(*e.F64Value, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eE") {
			s += ".0"
		}
		return s
	case *BoolLit:
		if e.Value {
			return "true"
		}
		return "false"
	case *StrLit:
		if e.Bytes {
			return "b" + strconv.Quote(e.Value)
		}
		return strconv.Quote(e.Value)
	case *RuneLit:
		return strconv.QuoteRune(rune(e.Value))
	case *Binary:
		prec := buildBinPrec(e.Op)
		s := p.formatExpr(e.LHS, prec) + " " + string(e.Op) + " " + p.formatExpr(e.RHS, prec+1)
		if prec < minPrec {
			return "(" + s + ")"
		}
		return s
	case *Unary:
		op := string(e.Op)
		if e.Op == UnaryOpNot {
			op += " "
		}
		s := op + p.formatExpr(e.Operand, unaryPrec)
		if unaryPrec < minPrec {
			return "(" + s + ")"
		}
		return s
	case *RangeLit:
		s := ""
		if e.Lo != nil {
			s = p.formatExpr(e.Lo, 1)
		}
		s += ".."
		if e.Inclusive {
			s += "="
		}
		if e.Hi != nil {
			s += p.formatExpr(e.Hi, 1)
		}
		if minPrec > 0 {
			return "(" + s + ")"
		}
		return s
	case *Call:
		s := ""
		if e.Unsafe {
			s = "unsafe "
		}
		s += p.formatExpr(e.Callee, unaryPrec+1) + "(" + p.formatArgs(e.Args) + ")"
		// `unsafe` takes everything to its right, so an operator or a postfix
		// after the call would be read into it.
		if e.Unsafe && minPrec > 0 {
			return "(" + s + ")"
		}
		return s
	case *Construct:
		return p.formatTypeExpr(e.Type) + "(" + p.formatArgs(e.Args) + ")"
	case *FieldAccess:
		return p.formatExpr(e.Subject, unaryPrec+1) + "." + e.Name.Name + p.formatNameArgs(e.Name.Name, e.TypeArgs)
	case *Index:
		return p.formatExpr(e.Subject, unaryPrec+1) + "[" + p.formatExpr(e.Index, 0) + "]"
	case *SubSlice:
		return p.formatExpr(e.Subject, unaryPrec+1) + "[" + p.formatExpr(e.Range, 0) + "]"
	case *RefExpr:
		s := "&"
		if e.Mut {
			s += "mut "
		}
		return s + p.formatExpr(e.Place, unaryPrec)
	case *Deref:
		return p.formatExpr(e.Subject, unaryPrec+1) + ".*"
	case *ArrayLit:
		var parts []string
		for _, el := range e.Elems {
			parts = append(parts, p.formatExpr(el, 0))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *EmptySlice:
		return "[]"
	case *ArrayConstruct:
		s := ""
		if e.Unsafe {
			s = "unsafe "
		}
		if e.Fill != nil {
			s = fmt.Sprintf("%s[%s of %s]", s, p.formatTypeExpr(e.Len), p.formatExpr(e.Fill, 0))
		} else {
			s = fmt.Sprintf("%s[%s uninit %s]", s, p.formatTypeExpr(e.Len), p.formatTypeExpr(e.Elem))
		}
		// As for a call, `unsafe` would read a postfix after the array into it.
		if e.Unsafe && minPrec > 0 {
			return "(" + s + ")"
		}
		return s
	case *Closure:
		return p.formatClosure(e)
	case *If, *Match, *Try, *Loop, *ForIn, *Block, *Let, *AllocatorLet, *Assign,
		*Discard, *Return, *Break, *Continue, *Defer:
		// Statement-shaped forms in value position (say a match as a call
		// argument) print on their own lines via a nested renderer.
		nested := &metallPrinter{sb: strings.Builder{}, indent: p.indent}
		nested.writeStmt(e)
		s := strings.TrimSpace(strings.TrimPrefix(nested.sb.String(), strings.Repeat("    ", p.indent)))
		// A try takes everything to its right as its subject, so an operator
		// or a postfix after it would be read into it.
		if _, isTry := e.(*Try); isTry && minPrec > 0 {
			return "(" + s + ")"
		}
		return s
	default:
		panic(base.Errorf("cannot print expr %T", e))
	}
}

func (p *metallPrinter) formatClosure(e *Closure) string { //nolint:funlen // one literal, printed in one linear pass
	f := e.Fun
	s := ""
	switch f.Sync {
	case SyncSync:
		s = "sync "
	case SyncUnsync:
		s = "unsync "
	case SyncNone:
	}
	s += "fun"
	if len(e.Captures) > 0 {
		caps := make([]string, 0, len(e.Captures))
		for _, c := range e.Captures {
			cs := ""
			switch c.Mode {
			case CaptureByRef:
				cs = "&"
			case CaptureByMutRef:
				cs = "&mut "
			case CaptureByValue:
			}
			cs += c.Name.Name
			if c.Interpolation != nil {
				cs += " = " + p.formatExpr(c.Interpolation, 0)
			}
			caps = append(caps, cs)
		}
		s += "[" + strings.Join(caps, ", ") + "]"
	}
	params := make([]string, 0, len(f.Params))
	for _, param := range f.Params {
		ps := param.Name.Name
		if _, inferred := param.Type.(*InferredType); !inferred {
			if param.Noescape {
				ps += " noescape"
			}
			if param.Nostore {
				ps += " nostore"
			}
			ps += " " + p.formatTypeExpr(param.Type)
		}
		if param.Default != nil {
			ps += " = " + p.formatExpr(param.Default, 0)
		}
		params = append(params, ps)
	}
	s += "(" + strings.Join(params, ", ") + ")"
	if _, inferred := f.Return.(*InferredType); !inferred {
		if f.NoescapeReturn {
			s += " noescape"
		}
		if f.NostoreReturn {
			s += " nostore"
		}
		s += " " + p.formatTypeExpr(f.Return)
	}
	nested := &metallPrinter{sb: strings.Builder{}, indent: p.indent}
	nested.writeLine(s + " {")
	nested.writeBlockBody(f.Body)
	nested.writeLine("}")
	return strings.TrimSpace(strings.TrimPrefix(nested.sb.String(), strings.Repeat("    ", p.indent)))
}

func (p *metallPrinter) formatArgs(args []Arg) string {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		s := p.formatExpr(a.Value, 1)
		if a.Name != "" {
			s = a.Name + " = " + s
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, ", ")
}

func (p *metallPrinter) formatTypeArgs(args []TypeExpr) string {
	if len(args) == 0 {
		return ""
	}
	return "<" + p.formatTypeList(args, ", ") + ">"
}

// Spell the arguments a name in expression position takes.
//
// A type name takes them directly (`Box<Int>`), a function name after the `.`
// separator (`id.<Int>`), which is what keeps the `<` from being a comparison.
func (p *metallPrinter) formatNameArgs(name string, args []TypeExpr) string {
	if len(args) > 0 && !unicode.IsUpper(rune(name[0])) {
		return "." + p.formatTypeArgs(args)
	}
	return p.formatTypeArgs(args)
}

func (p *metallPrinter) formatTypeList(types []TypeExpr, sep string) string {
	parts := make([]string, 0, len(types))
	for _, t := range types {
		parts = append(parts, p.formatTypeExpr(t))
	}
	return strings.Join(parts, sep)
}

func (p *metallPrinter) formatTypeExpr(t TypeExpr) string { //nolint:funlen // one case per type form
	switch t := t.(type) {
	case *NamedType:
		// Lowering rewrites `?T` and `!T` to Option/Result; print the
		// surface sigils back so dumps stay parseable.
		if len(t.TypeArgs) == 1 {
			if t.Name == "Option" {
				return "?" + p.formatTypeExpr(t.TypeArgs[0])
			}
			if t.Name == "Result" {
				return "!" + p.formatTypeExpr(t.TypeArgs[0])
			}
		}
		return t.Name + p.formatTypeArgs(t.TypeArgs)
	case *QualifiedType:
		return t.Module + "." + t.Name + p.formatTypeArgs(t.TypeArgs)
	case *ProjectionType:
		return p.formatTypeExpr(t.Base) + "." + t.Name
	case *VariantType:
		return p.formatTypeExpr(t.Enum) + "." + t.Variant
	case *RefType:
		if t.Mut {
			return "&mut " + p.formatTypeExpr(t.Elem)
		}
		return "&" + p.formatTypeExpr(t.Elem)
	case *SliceType:
		if t.Mut {
			return "[]mut " + p.formatTypeExpr(t.Elem)
		}
		return "[]" + p.formatTypeExpr(t.Elem)
	case *ArrayType:
		return "[" + p.formatTypeExpr(t.Len) + "]" + p.formatTypeExpr(t.Elem)
	case *ValueType:
		return t.Value.String()
	case *FunType:
		s := ""
		switch t.Sync {
		case SyncSync:
			s = "sync "
		case SyncUnsync:
			s = "unsync "
		case SyncNone:
		}
		s += "fun("
		for i, param := range t.Params {
			if i > 0 {
				s += ", "
			}
			if i < len(t.NoescapeParams) && t.NoescapeParams[i] {
				s += "noescape "
			}
			if i < len(t.NostoreParams) && t.NostoreParams[i] {
				s += "nostore "
			}
			s += p.formatTypeExpr(param)
		}
		s += ") "
		if t.NoescapeReturn {
			s += "noescape "
		}
		if t.NostoreReturn {
			s += "nostore "
		}
		return s + p.formatTypeExpr(t.Return)
	case *InferredType:
		return "<inferred>"
	default:
		panic(base.Errorf("cannot print type expr %T", t))
	}
}
