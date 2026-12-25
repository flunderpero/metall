package hir

import (
	"fmt"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/parsetree"
)

// Lower rewrites one parsed module into HIR. It is total: every tree the
// parser accepts lowers without diagnostics (semantic errors are the
// checker's job), and a parse shape it does not know is a compiler bug and
// panics. Comptime #if must be resolved before lowering.
func Lower(tree *parsetree.Tree, moduleID parsetree.NodeID) *Module {
	lw := &lowerer{tree: tree, funLits: 0, loops: nil}
	return lw.lowerModule(moduleID)
}

// LowerExpr rewrites a single parsed statement or expression, the entry point
// for stmt-level tests and dumps.
func LowerExpr(tree *parsetree.Tree, id parsetree.NodeID) Expr {
	lw := &lowerer{tree: tree, funLits: 0, loops: nil}
	return lw.lowerExpr(id)
}

type lowerer struct {
	tree *parsetree.Tree
	// funLits numbers the functions synthesized from fun literals
	// (`__fun_lit_N`), innermost first, module-wide.
	funLits int
	// loops holds the loops being lowered, innermost last, so a break or a
	// continue can name the one it leaves.
	loops []Expr
}

func kind[T parsetree.Kind](lw *lowerer, id parsetree.NodeID) T {
	return base.Cast[T](lw.tree.Node(id).Kind)
}

// buildOrigin is the base.Origin pair of a parse-tree node, what every lowered
// node is stamped with.
func (lw *lowerer) buildOrigin(id parsetree.NodeID) base.Origin {
	return base.Origin{Node: id, Span: lw.tree.Node(id).Span}
}

// lowerName carries a written name into HIR unchanged.
func lowerName(n parsetree.Name) Name {
	return Name{n.Name, n.Span, n.At}
}

// lowerOptName is lowerName for an optional name, the zero Name when absent.
func lowerOptName(n *parsetree.Name) Name {
	if n == nil {
		return Name{}
	}
	return lowerName(*n)
}

// markMutArray marks a binding's value when it slices an array written out
// right there: `mut xs = [3 of 0][..]` puts the array in the binding's own
// storage and writes through the slice reach it, which is the one way an
// array written at a use site is ever written. Every other form copies it,
// so the array itself stays immutable and may be shared.
//
// A written slice type says whether writes reach it, and takes the `mut`
// back where it says they do not: `mut xs []Int = [3 of 0][..]` rebinds xs
// and writes nothing through it.
func markMutArray(mut bool, typ TypeExpr, value Expr) Expr {
	sub, isSub := value.(*SubSlice)
	if !mut || !isSub {
		return value
	}
	if slice, isSlice := typ.(*SliceType); isSlice && !slice.Mut {
		return value
	}
	switch subject := sub.Subject.(type) {
	case *ArrayLit:
		subject.Mut = true
	case *ArrayConstruct:
		subject.Mut = true
	}
	return value
}

func (lw *lowerer) lowerModule(id parsetree.NodeID) *Module {
	m := kind[parsetree.Module](lw, id)
	out := &Module{origin{lw.buildOrigin(id)}, m.FileName, m.Name, m.Main, nil}
	for _, d := range m.Decls {
		out.Decls = append(out.Decls, lw.lowerDecl(d))
	}
	return out
}

func (lw *lowerer) lowerDecl(id parsetree.NodeID) Decl {
	switch k := lw.tree.Node(id).Kind.(type) {
	case parsetree.Import:
		return &Import{origin{lw.buildOrigin(id)}, lowerOptName(k.Alias), k.Segments, k.Pub}
	case parsetree.Export:
		return &Export{origin{lw.buildOrigin(id)}, lowerName(k.Name), lw.lowerExpr(k.Target)}
	case parsetree.Fun:
		return lw.lowerFun(id, k)
	case parsetree.FunDecl:
		return lw.lowerFunSignature(id, k, nil)
	case parsetree.Struct:
		return lw.lowerStruct(id, k)
	case parsetree.Union:
		return lw.lowerUnion(id, k)
	case parsetree.Enum:
		return lw.lowerEnum(id, k)
	case parsetree.Shape:
		return lw.lowerShape(id, k)
	case parsetree.AllocatorVar:
		// A module-level `let @a = ...` is a global, so the checker rejects
		// it where it rejects every other global.
		return &GlobalLet{
			origin{lw.buildOrigin(id)},
			Name{},
			lowerName(k.Name),
			nil, lw.lowerExpr(k.Expr), false, false,
		}
	case parsetree.Var:
		typ := lw.lowerOptTypeExpr(k.Type)
		return &GlobalLet{
			origin{lw.buildOrigin(id)},
			lowerOptName(k.Owner), lowerName(k.Name),
			typ, markMutArray(k.Mut, typ, lw.lowerExpr(k.Expr)), k.Pub, k.Mut,
		}
	default:
		panic(base.Errorf("cannot lower module decl %T (a macro invocation or unresolved comptime #if?)", k))
	}
}

// lowerFun lowers a function that has a body. Extern functions and shape method
// signatures are bare parsetree.FunDecl nodes and go through lowerFunSignature.
func (lw *lowerer) lowerFun(id parsetree.NodeID, k parsetree.Fun) *Fun {
	f := lw.lowerFunSignature(id, k.FunDecl, lw.lowerFunBody(k.Block))
	f.TailReturn = lw.lowerTailReturn(k.Block)
	return f
}

// lowerTailReturn reads a body's implicit-return marker: whether the block's
// last expression is a call, which error tracing treats as one more frame.
func (lw *lowerer) lowerTailReturn(block parsetree.NodeID) TailReturn {
	if body, isBlock := lw.tree.Node(block).Kind.(parsetree.Block); isBlock && len(body.Exprs) > 0 {
		last := body.Exprs[len(body.Exprs)-1]
		_, isCall := lw.tree.Node(last).Kind.(parsetree.Call)
		return TailReturn{Origin: lw.buildOrigin(last), Propagates: isCall}
	}
	return TailReturn{Origin: lw.buildOrigin(block), Propagates: false}
}

func (lw *lowerer) lowerFunSignature(id parsetree.NodeID, d parsetree.FunDecl, body *Block) *Fun {
	externName := ""
	if d.Extern {
		externName = d.ExternName
	}
	f := &Fun{
		origin: origin{
			lw.buildOrigin(id),
		}, Owner: lowerOptName(d.Owner), Name: lowerName(d.Name), ExternName: externName,
		TypeParams: nil, Params: nil, Variadic: d.Variadic,
		Return: lw.lowerTypeExpr(d.ReturnType), Body: body,
		Pub: d.Pub, Extern: d.Extern, Builtin: d.Builtin, Unsafe: d.Unsafe, Sync: SyncMode(d.Sync),
		NoescapeReturn: d.NoescapeReturn, NostoreReturn: d.NostoreReturn, TailReturn: TailReturn{},
	}
	for _, tp := range d.TypeParams {
		f.TypeParams = append(f.TypeParams, lw.lowerTypeParam(tp))
	}
	for _, p := range d.Params {
		f.Params = append(f.Params, lw.lowerParam(p))
	}
	return f
}

func (lw *lowerer) lowerParam(id parsetree.NodeID) *Param {
	k := kind[parsetree.FunParam](lw, id)
	p := &Param{
		origin{lw.buildOrigin(id)},
		lowerName(k.Name),
		lw.lowerTypeExpr(k.Type),
		nil,
		k.Noescape,
		k.Nostore,
	}
	if k.Default != nil {
		p.Default = lw.lowerExpr(*k.Default)
	}
	return p
}

func (lw *lowerer) lowerTypeParam(id parsetree.NodeID) *TypeParam {
	k := kind[parsetree.TypeParam](lw, id)
	constraint := lw.lowerOptTypeExpr(k.Constraint)
	// A type parameter's constraint itself names a shape. Its type arguments
	// do not: they fill the shape's own parameters, which type values like
	// any other. A value parameter's constraint is the value's type.
	if named, isNamed := constraint.(*NamedType); isNamed && !k.Value {
		named.NamesShape = true
	}
	return &TypeParam{
		origin{lw.buildOrigin(id)},
		lowerName(k.Name),
		constraint, lw.lowerOptTypeExpr(k.Default), SyncMode(k.Sync), k.Value,
	}
}

func (lw *lowerer) lowerStruct(id parsetree.NodeID, k parsetree.Struct) *Struct {
	s := &Struct{
		origin: origin{lw.buildOrigin(id)}, Name: lowerName(k.Name), TypeParams: nil, Fields: nil,
		Pub: k.Pub, Nocopy: k.Nocopy, Sync: SyncMode(k.Sync), Unsafe: k.Unsafe,
		Builtin: k.Builtin,
	}
	for _, tp := range k.TypeParams {
		s.TypeParams = append(s.TypeParams, lw.lowerTypeParam(tp))
	}
	for _, f := range k.Fields {
		fk := kind[parsetree.StructField](lw, f)
		field := &Field{origin{lw.buildOrigin(f)}, lowerName(fk.Name), lw.lowerTypeExpr(fk.Type), fk.Pub}
		s.Fields = append(s.Fields, field)
	}
	return s
}

func (lw *lowerer) lowerUnion(id parsetree.NodeID, k parsetree.Union) *Union {
	u := &Union{
		origin: origin{lw.buildOrigin(id)}, Name: lowerName(k.Name), TypeParams: nil, Variants: nil,
		Pub: k.Pub, Nocopy: k.Nocopy, Sync: SyncMode(k.Sync), Unsafe: k.Unsafe,
	}
	for _, tp := range k.TypeParams {
		u.TypeParams = append(u.TypeParams, lw.lowerTypeParam(tp))
	}
	for _, v := range k.Variants {
		u.Variants = append(u.Variants, lw.lowerTypeExpr(v))
	}
	return u
}

func (lw *lowerer) lowerEnum(id parsetree.NodeID, k parsetree.Enum) *Enum {
	e := &Enum{
		origin: origin{lw.buildOrigin(id)}, Name: lowerName(k.Name),
		Backing: lw.lowerTypeExpr(k.Backing),
		Params:  nil, Variants: nil, Open: k.Open, Pub: k.Pub,
	}
	for _, p := range k.Params {
		e.Params = append(e.Params, lw.lowerParam(p))
	}
	for _, v := range k.Variants {
		vk := kind[parsetree.EnumVariant](lw, v)
		variant := &EnumVariant{
			origin: origin{lw.buildOrigin(v)},
			Name:   lowerName(vk.Name),
			Args:   lw.lowerArgs(vk.Args, vk.ArgNames),
			Tag:    nil,
		}
		if vk.Tag != nil {
			variant.Tag = lw.lowerExpr(*vk.Tag)
		}
		e.Variants = append(e.Variants, variant)
	}
	return e
}

func (lw *lowerer) lowerShape(id parsetree.NodeID, k parsetree.Shape) *Shape {
	s := &Shape{
		origin: origin{lw.buildOrigin(id)}, Name: lowerName(k.Name),
		TypeParams: nil, Funs: nil, Pub: k.Pub,
	}
	for _, tp := range k.TypeParams {
		s.TypeParams = append(s.TypeParams, lw.lowerTypeParam(tp))
	}
	for _, f := range k.Funs {
		fun := lw.lowerFunSignature(f, kind[parsetree.FunDecl](lw, f), nil)
		for _, p := range fun.Params {
			markSelfType(p.Type, s.Name.Name)
		}
		markSelfType(fun.Return, s.Name.Name)
		s.Funs = append(s.Funs, fun)
	}
	return s
}

// Marks a name written as the callee of a call, the one place a generic
// function may be named without spelling out what it is instantiated with.
func markCallee(callee Expr) {
	switch c := callee.(type) {
	case *Ident:
		c.Callee = true
	case *FieldAccess:
		c.Callee = true
	}
}

// Marks the shape's own name wherever a signature in its contract spells it,
// however deep it stands (`fun Iter.next(it &mut Iter) ?T`): inside a shape
// that name is the self type, the one place a shape names a value's type.
func markSelfType(t TypeExpr, name string) {
	if t == nil {
		return
	}
	Walk(t, func(n Node) bool {
		if named, isNamed := n.(*NamedType); isNamed && named.Name == name {
			named.NamesShape = true
		}
		return true
	})
}

func (lw *lowerer) lowerArgs(ids []parsetree.NodeID, names []*parsetree.Name) []Arg {
	out := make([]Arg, 0, len(ids))
	for i, id := range ids {
		arg := Arg{Name: "", Value: lw.lowerExpr(id)}
		if names != nil && names[i] != nil {
			arg.Name = names[i].Name
		}
		out = append(out, arg)
	}
	return out
}

func (lw *lowerer) lowerBlock(id parsetree.NodeID) *Block {
	k := kind[parsetree.Block](lw, id)
	out := &Block{origin{lw.buildOrigin(id)}, nil}
	for _, e := range k.Exprs {
		out.Exprs = append(out.Exprs, lw.lowerExpr(e))
	}
	return out
}

// lowerFunLit converts a fun literal into the closure form HIR owns: a
// function the compiler names plus the captures as written.
func (lw *lowerer) lowerFunLit(id parsetree.NodeID, k parsetree.FunLit) *Closure {
	at := lw.buildOrigin(id)
	f := &Fun{
		origin: origin{at}, Owner: Name{}, Name: Name{"", at.Span, false}, ExternName: "",
		TypeParams: nil, Params: nil, Variadic: nil,
		Return: lw.lowerTypeExpr(k.ReturnType), Body: lw.lowerFunBody(k.Block),
		Pub: false, Extern: false, Builtin: false, Unsafe: false, Sync: SyncMode(k.Sync),
		NoescapeReturn: k.NoescapeReturn, NostoreReturn: k.NostoreReturn,
		TailReturn: lw.lowerTailReturn(k.Block),
	}
	for _, p := range k.Params {
		f.Params = append(f.Params, lw.lowerParam(p))
	}
	// Named after the body lowered, so a nested literal numbers before its
	// encloser.
	f.Name.Name = fmt.Sprintf("__fun_lit_%d", lw.funLits)
	lw.funLits++
	c := &Closure{origin: origin{at}, Fun: f, Captures: nil, FString: false}
	for _, capID := range k.Captures {
		ck := kind[parsetree.Capture](lw, capID)
		c.Captures = append(
			c.Captures,
			&Capture{origin{lw.buildOrigin(capID)}, lowerName(ck.Name), CaptureMode(ck.Mode), nil},
		)
	}
	return c
}

//nolint:funlen,gocyclo // one case per parse node, each a few lines
func (lw *lowerer) lowerExpr(id parsetree.NodeID) Expr {
	switch k := lw.tree.Node(id).Kind.(type) {
	case parsetree.Block:
		return lw.lowerBlock(id)
	case parsetree.FunLit:
		return lw.lowerFunLit(id, k)
	case parsetree.Var:
		// A namespaced name declares a member of the type, not a local: it is
		// read back as `Bar.k`, which is a member lookup wherever the type is
		// visible. Only the enclosing block's scope limits how far that is.
		typ := lw.lowerOptTypeExpr(k.Type)
		if k.Owner != nil {
			return &DeclStmt{origin{lw.buildOrigin(id)}, &GlobalLet{
				origin{lw.buildOrigin(id)},
				lowerOptName(k.Owner), lowerName(k.Name),
				typ, markMutArray(k.Mut, typ, lw.lowerExpr(k.Expr)), k.Pub, k.Mut,
			}}
		}
		return &Let{
			origin{lw.buildOrigin(id)},
			lowerName(k.Name), k.Mut,
			typ, markMutArray(k.Mut, typ, lw.lowerExpr(k.Expr)),
		}
	case parsetree.AllocatorVar:
		return &AllocatorLet{origin{lw.buildOrigin(id)}, lowerName(k.Name), lw.lowerExpr(k.Expr)}
	case parsetree.Discard:
		return &Discard{origin{lw.buildOrigin(id)}, lw.lowerExpr(k.Value)}
	case parsetree.Assign:
		out := &Assign{origin{lw.buildOrigin(id)}, lw.lowerExpr(k.LHS), lw.lowerExpr(k.RHS), ""}
		if k.Op != nil {
			out.Op = BinaryOp(*k.Op)
		}
		return out
	case parsetree.If:
		out := &If{origin{lw.buildOrigin(id)}, lw.lowerExpr(k.Cond), lw.lowerBlock(k.Then), nil}
		if k.Else != nil {
			out.Else = lw.lowerBlock(*k.Else)
		}
		return out
	case parsetree.For:
		return lw.lowerForLoop(id, k)
	case parsetree.When:
		return lw.lowerWhen(id, k)
	case parsetree.ValueWhen:
		return lw.lowerValueWhen(id, k)
	case parsetree.Match:
		return lw.lowerMatch(id, k)
	case parsetree.Try:
		out := &Try{origin{lw.buildOrigin(id)}, lw.lowerExpr(k.Expr), nil, nil}
		if k.Is != nil {
			out.Is = lw.lowerTypeExpr(*k.Is)
		}
		if k.Else != nil {
			out.Else = &TryElse{lowerOptName(k.Else.Binding), lw.lowerBlock(k.Else.Body)}
		}
		return out
	case parsetree.Return:
		return &Return{origin{lw.buildOrigin(id)}, lw.lowerExpr(k.Expr)}
	case parsetree.Break:
		return &Break{origin{lw.buildOrigin(id)}, lw.enclosingLoop()}
	case parsetree.Continue:
		return &Continue{origin{lw.buildOrigin(id)}, lw.enclosingLoop()}
	case parsetree.Defer:
		return &Defer{origin{lw.buildOrigin(id)}, lw.lowerBlock(k.Block)}
	case parsetree.Call:
		callee := lw.lowerExpr(k.Callee)
		markCallee(callee)
		return &Call{origin{lw.buildOrigin(id)}, callee, lw.lowerArgs(k.Args, k.ArgNames), k.Unsafe}
	case parsetree.TypeConstruction:
		return &Construct{origin{lw.buildOrigin(id)}, lw.lowerConstructType(k.Target), lw.lowerArgs(k.Args, k.ArgNames)}
	case parsetree.ArrayLiteral:
		out := &ArrayLit{origin: origin{lw.buildOrigin(id)}, Elems: nil, Mut: false}
		for _, e := range k.Elems {
			out.Elems = append(out.Elems, lw.lowerExpr(e))
		}
		return out
	case parsetree.ArrayConstruction:
		out := &ArrayConstruct{
			origin: origin{lw.buildOrigin(id)}, Len: lw.lowerTypeExpr(k.Len), Fill: nil, Elem: nil,
			Unsafe: k.Unsafe, Mut: false,
		}
		if k.Fill != nil {
			out.Fill = lw.lowerExpr(*k.Fill)
		}
		if k.Elem != nil {
			out.Elem = lw.lowerTypeExpr(*k.Elem)
		}
		return out
	case parsetree.EmptySlice:
		return &EmptySlice{origin{lw.buildOrigin(id)}}
	case parsetree.Index:
		return &Index{origin{lw.buildOrigin(id)}, lw.lowerExpr(k.Target), lw.lowerExpr(k.Index)}
	case parsetree.SubSlice:
		return &SubSlice{origin{lw.buildOrigin(id)}, lw.lowerExpr(k.Target), lw.lowerRangeLit(k.Range)}
	case parsetree.Range:
		return lw.lowerRangeLit(id)
	case parsetree.FieldAccess:
		return &FieldAccess{
			origin{lw.buildOrigin(id)},
			lw.lowerExpr(k.Target), lowerName(k.Field),
			lw.lowerTypeExprs(k.TypeArgs), false,
		}
	case parsetree.Ident:
		return &Ident{origin{lw.buildOrigin(id)}, k.Name, lw.lowerTypeExprs(k.TypeArgs), false}
	case parsetree.Int:
		return &IntLit{origin{lw.buildOrigin(id)}, k.Value}
	case parsetree.Float:
		return &FloatLit{origin{lw.buildOrigin(id)}, k.F64Value, k.F32Value}
	case parsetree.Bool:
		return &BoolLit{origin{lw.buildOrigin(id)}, k.Value}
	case parsetree.String:
		return &StrLit{origin{lw.buildOrigin(id)}, k.Value, k.Bytes}
	case parsetree.FString:
		return lw.lowerFString(id, k)
	case parsetree.RuneLiteral:
		return &RuneLit{origin{lw.buildOrigin(id)}, k.Value}
	case parsetree.Binary:
		return &Binary{origin{lw.buildOrigin(id)}, BinaryOp(k.Op), lw.lowerExpr(k.LHS), lw.lowerExpr(k.RHS)}
	case parsetree.Unary:
		return &Unary{origin{lw.buildOrigin(id)}, UnaryOp(k.Op), lw.lowerExpr(k.Expr)}
	case parsetree.Ref:
		return &RefExpr{origin{lw.buildOrigin(id)}, k.Mut, lw.lowerExpr(k.Target)}
	case parsetree.Deref:
		return &Deref{origin{lw.buildOrigin(id)}, lw.lowerExpr(k.Expr)}
	case parsetree.Fun:
		// A bare Fun in expression position is a local fun declaration; a fun
		// literal is its own parse kind (FunLit) and becomes a Closure.
		return &DeclStmt{origin{lw.buildOrigin(id)}, lw.lowerFun(id, k)}
	case parsetree.Struct:
		return &DeclStmt{origin{lw.buildOrigin(id)}, lw.lowerStruct(id, k)}
	case parsetree.Union:
		return &DeclStmt{origin{lw.buildOrigin(id)}, lw.lowerUnion(id, k)}
	case parsetree.Enum:
		return &DeclStmt{origin{lw.buildOrigin(id)}, lw.lowerEnum(id, k)}
	case parsetree.Shape:
		return &DeclStmt{origin{lw.buildOrigin(id)}, lw.lowerShape(id, k)}
	default:
		panic(base.Errorf("cannot lower expr %T", k))
	}
}

// The name an f-string's closure binds its StrWriter to. Its captures are
// `$0`, `$1`, and so on. A `$` cannot stand in a name written in Metall, so
// nothing in the source can collide with them.
const fstrWriter = "$sw"

// Lower a format string to an FStr holding the closure that writes it.
//
//	f"hi {name}, {age:width=w}"
//	=>  FStr(fun[$0 = name, $1 = age, $2 = w]($sw noescape &mut StrWriter) void {
//	        $sw.write("hi ")
//	        $sw.write($0)
//	        $sw.write(", ")
//	        $1.fmt_ext($sw, width=$2)
//	    })
//
// Every interpolation is evaluated where the f-string stands, and one capture
// holds its value. The body therefore holds nothing the user wrote: a `try` in
// an interpolation leaves the enclosing function, and a temporary lives as
// long as the block the f-string stands in.
//
// A format setting is captured the same way, unless it is a literal: that one
// stays in the call, where it takes the type of the parameter it is passed
// for.
//
// A bytes f-string (`fb"..."`) lowers the same way to an FBStr, which builds
// bytes instead of a Str.
func (lw *lowerer) lowerFString(id parsetree.NodeID, k parsetree.FString) Expr { //nolint:funlen // one linear rule
	at := origin{lw.buildOrigin(id)}
	var captures []*Capture
	capture := func(valueID parsetree.NodeID) *Ident {
		o := origin{lw.buildOrigin(valueID)}
		name := fmt.Sprintf("$%d", len(captures))
		captures = append(captures, &Capture{o, Name{name, o.at.Span, false}, CaptureByValue, lw.lowerExpr(valueID)})
		return &Ident{o, name, nil, false}
	}
	body := &Block{at, nil}
	for _, partID := range k.Parts {
		o := origin{lw.buildOrigin(partID)}
		sw := &Ident{o, fstrWriter, nil, false}
		part, isExpr := lw.tree.Node(partID).Kind.(parsetree.FStringExpr)
		if isExpr && len(part.Args) > 0 {
			value := capture(part.Expr)
			args := make([]Arg, 0, len(part.Args)+1)
			args = append(args, Arg{"", sw})
			for i, argID := range part.Args {
				arg := Arg{"", nil}
				if part.ArgNames != nil && part.ArgNames[i] != nil {
					arg.Name = part.ArgNames[i].Name
				}
				switch lw.tree.Node(argID).Kind.(type) {
				case parsetree.Int, parsetree.Float, parsetree.Bool, parsetree.String, parsetree.RuneLiteral:
					arg.Value = lw.lowerExpr(argID)
				default:
					arg.Value = capture(argID)
				}
				args = append(args, arg)
			}
			fmtExt := &FieldAccess{o, value, Name{"fmt_ext", o.at.Span, false}, nil, true}
			body.Exprs = append(body.Exprs, &Call{o, fmtExt, args, false})
			continue
		}
		var written Expr
		if isExpr {
			written = capture(part.Expr)
		} else {
			written = lw.lowerExpr(partID)
		}
		write := &FieldAccess{o, sw, Name{"write", o.at.Span, false}, nil, true}
		body.Exprs = append(body.Exprs, &Call{o, write, []Arg{{"", written}}, false})
	}
	// Named after the interpolations lowered, like a fun literal after its
	// body, so a literal written in one numbers before this closure.
	f := &Fun{
		origin: at, Owner: Name{}, Name: Name{fmt.Sprintf("__fun_lit_%d", lw.funLits), at.at.Span, false},
		ExternName: "", TypeParams: nil,
		Params: []*Param{{
			at,
			Name{fstrWriter, at.at.Span, false},
			&RefType{at, true, &NamedType{at, "StrWriter", nil, false}}, nil, true, false,
		}},
		Variadic: nil, Return: &NamedType{at, "void", nil, false}, Body: body,
		Pub: false, Extern: false, Builtin: false, Unsafe: false, Sync: SyncNone,
		NoescapeReturn: false, NostoreReturn: false, TailReturn: TailReturn{Origin: at.at, Propagates: false},
	}
	lw.funLits++
	closure := &Closure{at, f, captures, true}
	holder := "FStr"
	if k.Bytes {
		holder = "FBStr"
	}
	return &Construct{at, &NamedType{at, holder, nil, false}, []Arg{{"", closure}}}
}

// lowerForLoop lowers the three surface loop forms:
//
//	for { body }          =>  loop { body }
//	for cond { body }     =>  loop { if cond { body } else { break } }
//	for x in xs { body }  =>  ForIn (lowered in MIR, needs the type of xs)
func (lw *lowerer) lowerForLoop(id parsetree.NodeID, k parsetree.For) Expr {
	at := origin{lw.buildOrigin(id)}
	if k.Binding != nil {
		out := &ForIn{at, lowerName(*k.Binding), k.Ref, k.Mut, lowerOptName(k.Index), nil, nil}
		out.Body = lw.lowerLoopBody(out, k.Body)
		// The iterand is evaluated before the loop runs, so a break written
		// in it leaves whichever loop encloses this one.
		out.Iter = lw.lowerExpr(*k.Cond)
		return out
	}
	if k.Cond == nil {
		out := &Loop{at, nil}
		out.Body = lw.lowerLoopBody(out, k.Body)
		return out
	}
	s := syn{lw.buildOrigin(id)}
	out := &Loop{at, nil}
	body := lw.lowerLoopBody(out, k.Body)
	out.Body = s.Block(s.If(lw.lowerExpr(*k.Cond), body, s.Block(s.Break(out))))
	return out
}

// Lowers a loop's body with the loop itself named, so every break and
// continue written in it says which loop it leaves.
func (lw *lowerer) lowerLoopBody(loop Expr, body parsetree.NodeID) *Block {
	lw.loops = append(lw.loops, loop)
	out := lw.lowerBlock(body)
	lw.loops = lw.loops[:len(lw.loops)-1]
	return out
}

// Lowers a function's body on a fresh loop stack: a break written inside a
// function cannot leave a loop that encloses the function.
func (lw *lowerer) lowerFunBody(body parsetree.NodeID) *Block {
	prev := lw.loops
	lw.loops = nil
	out := lw.lowerBlock(body)
	lw.loops = prev
	return out
}

// The innermost loop being lowered, nil outside every loop.
func (lw *lowerer) enclosingLoop() Expr {
	if len(lw.loops) == 0 {
		return nil
	}
	return lw.loops[len(lw.loops)-1]
}

// lowerWhen lowers to nested ifs, folding the cases back to front:
//
//	when { case a: x case b: y else: z }
//	=>  if a { x } else { if b { y } else { z } }
//
// A later case lands in a block inside the previous else, which is the shape
// the surface can spell: `else` is always followed by `{`. The parser
// guarantees at least one case, so the fold always yields an if.
func (lw *lowerer) lowerWhen(id parsetree.NodeID, k parsetree.When) *If {
	s := syn{lw.buildOrigin(id)}
	var els *Block
	if k.Else != nil {
		els = lw.lowerBlock(*k.Else)
	}
	var out *If
	for i := len(k.Cases) - 1; i >= 0; i-- {
		c := k.Cases[i]
		out = s.If(lw.lowerExpr(c.Cond), lw.lowerBlock(c.Body), els)
		els = s.Block(out)
	}
	return out
}

func (lw *lowerer) lowerValueWhen(id parsetree.NodeID, k parsetree.ValueWhen) *ValueWhen {
	out := &ValueWhen{origin: origin{lw.buildOrigin(id)}, Subject: lw.lowerExpr(k.Subject), Arms: nil, Else: nil}
	for _, arm := range k.Arms {
		a := &ValueWhenArm{Patterns: nil, Guard: nil, Body: lw.lowerBlock(arm.Body)}
		for _, p := range arm.Patterns {
			pattern := kind[parsetree.ValuePattern](lw, p)
			vp := &ValuePattern{
				origin: origin{lw.buildOrigin(p)}, Lo: lw.lowerExpr(pattern.Lo), Hi: nil, Inclusive: pattern.Inclusive,
			}
			if pattern.Hi != nil {
				vp.Hi = lw.lowerExpr(*pattern.Hi)
			}
			a.Patterns = append(a.Patterns, vp)
		}
		if arm.Guard != nil {
			a.Guard = lw.lowerExpr(*arm.Guard)
		}
		out.Arms = append(out.Arms, a)
	}
	if k.Else != nil {
		out.Else = lw.lowerBlock(*k.Else)
	}
	return out
}

func (lw *lowerer) lowerMatch(id parsetree.NodeID, k parsetree.Match) *Match {
	out := &Match{
		origin:  origin{lw.buildOrigin(id)},
		Subject: lw.lowerExpr(k.Expr),
		Arms:    nil,
		Else:    nil,
	}
	for _, arm := range k.Arms {
		a := &MatchArm{
			Patterns: nil,
			Binding:  lowerOptName(arm.Binding),
			Ref:      arm.Ref,
			Mut:      arm.Mut,
			Guard:    nil,
			Body:     lw.lowerBlock(arm.Body),
		}
		for _, p := range arm.Patterns {
			a.Patterns = append(a.Patterns, lw.lowerTypeExpr(p))
		}
		if arm.Guard != nil {
			a.Guard = lw.lowerExpr(*arm.Guard)
		}
		out.Arms = append(out.Arms, a)
	}
	if k.Else != nil {
		out.Else = &MatchElse{
			Binding: lowerOptName(k.Else.Binding), Ref: k.Else.Ref, Mut: k.Else.Mut, Body: lw.lowerBlock(k.Else.Body),
		}
	}
	return out
}

func (lw *lowerer) lowerRangeLit(id parsetree.NodeID) *RangeLit {
	k := kind[parsetree.Range](lw, id)
	out := &RangeLit{origin: origin{lw.buildOrigin(id)}, Lo: nil, Hi: nil, Inclusive: k.Inclusive}
	if k.Lo != nil {
		out.Lo = lw.lowerExpr(*k.Lo)
	}
	if k.Hi != nil {
		out.Hi = lw.lowerExpr(*k.Hi)
	}
	return out
}

// lowerConstructType turns a TypeConstruction target, which the parser stores as
// an expression (`Point(..)` is an Ident, `io.Printer(..)` a FieldAccess),
// into the type reference being constructed.
func (lw *lowerer) lowerConstructType(id parsetree.NodeID) TypeExpr {
	switch k := lw.tree.Node(id).Kind.(type) {
	case parsetree.Ident:
		return &NamedType{origin{lw.buildOrigin(id)}, k.Name, lw.lowerTypeExprs(k.TypeArgs), false}
	case parsetree.SimpleType:
		return &NamedType{origin{lw.buildOrigin(id)}, k.Name.Name, lw.lowerTypeExprs(k.TypeArgs), false}
	case parsetree.FieldAccess:
		mod := kind[parsetree.Ident](lw, k.Target)
		return &QualifiedType{
			origin{lw.buildOrigin(id)},
			mod.Name,
			k.Field.Name,
			lw.lowerTypeExprs(k.TypeArgs),
		}
	default:
		panic(base.Errorf("cannot lower construction target %T", k))
	}
}

func (lw *lowerer) lowerOptTypeExpr(id *parsetree.NodeID) TypeExpr {
	if id == nil {
		return nil
	}
	return lw.lowerTypeExpr(*id)
}

func (lw *lowerer) lowerTypeExprs(ids []parsetree.NodeID) []TypeExpr {
	out := make([]TypeExpr, 0, len(ids))
	for _, id := range ids {
		out = append(out, lw.lowerTypeExpr(id))
	}
	return out
}

func (lw *lowerer) lowerTypeExpr(id parsetree.NodeID) TypeExpr {
	switch k := lw.tree.Node(id).Kind.(type) {
	case parsetree.InferredType:
		return &InferredType{origin{lw.buildOrigin(id)}}
	case parsetree.SimpleType:
		return &NamedType{origin{lw.buildOrigin(id)}, k.Name.Name, lw.lowerTypeExprs(k.TypeArgs), false}
	case parsetree.QualifiedType:
		return &QualifiedType{
			origin{lw.buildOrigin(id)},
			k.Module.Name,
			k.Name.Name,
			lw.lowerTypeExprs(k.TypeArgs),
		}
	case parsetree.TypeProjection:
		// Arguments written after a projection are dropped: no rule gives
		// them meaning yet.
		return &ProjectionType{origin{lw.buildOrigin(id)}, lw.lowerTypeExpr(k.Base), k.Name.Name}
	case parsetree.VariantPattern:
		return &VariantType{origin{lw.buildOrigin(id)}, lw.lowerTypeExpr(k.Type), k.Variant.Name}
	case parsetree.OptionType:
		elem := lw.lowerTypeExpr(k.Elem)
		return &NamedType{origin{lw.buildOrigin(id)}, "Option", []TypeExpr{elem}, false}
	case parsetree.ResultType:
		elem := lw.lowerTypeExpr(k.Elem)
		return &NamedType{origin{lw.buildOrigin(id)}, "Result", []TypeExpr{elem}, false}
	case parsetree.RefType:
		return &RefType{origin{lw.buildOrigin(id)}, k.Mut, lw.lowerTypeExpr(k.Type)}
	case parsetree.SliceType:
		return &SliceType{origin{lw.buildOrigin(id)}, k.Mut, lw.lowerTypeExpr(k.Elem)}
	case parsetree.ArrayType:
		return &ArrayType{origin{lw.buildOrigin(id)}, lw.lowerTypeExpr(k.Len), lw.lowerTypeExpr(k.Elem)}
	// A value standing as an argument or a length: a literal, or the name of
	// a value parameter, which reads as a named type and resolves to it.
	case parsetree.Int:
		return &ValueType{origin{lw.buildOrigin(id)}, k.Value}
	case parsetree.Ident:
		return &NamedType{origin{lw.buildOrigin(id)}, k.Name, lw.lowerTypeExprs(k.TypeArgs), false}
	case parsetree.FunType:
		out := &FunType{
			origin: origin{lw.buildOrigin(id)}, Params: nil, Return: lw.lowerTypeExpr(k.ReturnType),
			Sync: SyncMode(k.Sync), NoescapeParams: k.NoescapeParams, NostoreParams: k.NostoreParams,
			NoescapeReturn: k.NoescapeReturn, NostoreReturn: k.NostoreReturn,
		}
		for _, p := range k.ParamTypes {
			out.Params = append(out.Params, lw.lowerTypeExpr(p))
		}
		return out
	default:
		panic(base.Errorf("cannot lower type expr %T", k))
	}
}
