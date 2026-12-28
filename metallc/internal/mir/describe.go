package mir

import (
	"fmt"

	"github.com/flunderpero/metall/metallc/internal/types"
)

// Every node of the MIR tree describes itself: the attributes it carries and
// the children below it, in the order they are written. One method per node
// is what the printer, the walk and the monomorphism check all read, so a
// node that gains a field is extended in one place. A field left out of a
// node's describe is caught by TestDescribe.
//
// Anything the tree is built of: the program, a function, a local, an
// expression, a place. Every kind implements this, and the Expr and Place
// interfaces require describe, so a new kind cannot compile without one.
type describer interface {
	describe(v visitor)
}

// Receives what a node describes: attr one attribute it carries, child one
// node below it.
type visitor interface {
	attr(label string, value any)
	child(label string, c describer)
}

// Calls visit for everything reachable from n, n included, and descends into
// the children only where visit returns true.
func walk(n describer, visit func(describer) bool) {
	if !visit(n) {
		return
	}
	n.describe(&walker{visit: visit})
}

type walker struct {
	visit func(describer) bool
}

func (w *walker) attr(string, any) {}

func (w *walker) child(_ string, c describer) {
	walk(c, w.visit)
}

// Calls yield for the type of everything in f that carries one: its slots,
// its return, and every expression and place of its body. A caller that
// needs the types a program mentions asks each function rather than walking
// the tree itself.
func WalkTypes(f *Fun, yield func(*types.Type)) {
	for _, l := range f.Locals {
		yield(l.Type)
	}
	yield(f.Return)
	if f.Body == nil {
		return
	}
	walk(f.Body, func(n describer) bool {
		if e, isExpr := n.(Expr); isExpr {
			yield(e.Type())
		}
		if pl, isPlace := n.(Place); isPlace {
			yield(pl.Type())
		}
		return true
	})
}

// Calls yield for every expression in the body of f. The body of a function
// that f calls, or of a closure that f makes, is not part of it.
func WalkExprs(f *Fun, yield func(Expr)) {
	if f.Body == nil {
		return
	}
	walk(f.Body, func(n describer) bool {
		if e, isExpr := n.(Expr); isExpr {
			yield(e)
		}
		return true
	})
}

func (n *Program) describe(v visitor) {
	for i, c := range n.Funs {
		v.child(fmt.Sprintf("funs[%d]", i), c)
	}
	for i, c := range n.Runtime {
		v.child(fmt.Sprintf("runtime[%d]", i), c)
	}
	for i, c := range n.Enums {
		v.child(fmt.Sprintf("enums[%d]", i), c)
	}
	for i, c := range n.Abstract {
		v.child(fmt.Sprintf("abstract[%d]", i), c)
	}
	for i, c := range n.Globals {
		v.child(fmt.Sprintf("globals[%d]", i), c)
	}
	v.attr("constInit", n.ConstInit)
	for i, c := range n.Exports {
		v.child(fmt.Sprintf("exports[%d]", i), c)
	}
}

func (n *Export) describe(v visitor) {
	v.attr("name", n.Name)
	v.attr("fun", n.Fun)
}

func (n *Global) describe(v visitor) {
	v.attr("name", n.Name)
	v.attr("type", n.Type)
}

func (n *EnumTable) describe(v visitor) {
	v.attr("enum", n.Enum)
	for i, c := range n.Rows {
		v.child(fmt.Sprintf("rows[%d]", i), c)
	}
}

func (n *EnumRow) describe(v visitor) {
	v.attr("tag", n.Tag)
	for i, c := range n.Fields {
		v.child(fmt.Sprintf("fields[%d]", i), c)
	}
}

func (n *Fun) describe(v visitor) {
	v.attr("name", n.Name)
	for i, c := range n.Params {
		v.child(fmt.Sprintf("params[%d]", i), c)
	}
	v.attr("return", n.Return)
	for i, c := range n.Locals {
		v.child(fmt.Sprintf("locals[%d]", i), c)
	}
	if n.Body != nil {
		v.child("body", n.Body)
	}
	v.attr("main", n.Main)
	v.attr("runtime", n.Runtime)
	v.attr("extern", n.Extern)
	v.attr("variadic", n.Variadic)
	v.attr("closure", n.Closure)
	v.attr("noescape", n.Noescape)
	v.attr("nostore", n.Nostore)
	v.attr("noescapeReturn", n.NoescapeReturn)
	v.attr("nostoreReturn", n.NostoreReturn)
}

func (n *TailReturn) describe(v visitor) {
	v.attr("propagates", n.Propagates)
}

func (n *Local) describe(v visitor) {
	v.attr("index", n.Index)
	v.attr("name", n.Name)
	v.attr("type", n.Type)
}

func (n *Block) describe(v visitor) {
	for i, c := range n.Exprs {
		v.child(fmt.Sprintf("exprs[%d]", i), c)
	}
	v.attr("scope", n.Scope)
}

func (n *LocalPlace) describe(v visitor) {
	if n.Local != nil {
		v.child("local", n.Local)
	}
}

func (n *GlobalPlace) describe(v visitor) {
	if n.Global != nil {
		v.child("global", n.Global)
	}
}

func (n *FieldPlace) describe(v visitor) {
	if n.Base != nil {
		v.child("base", n.Base)
	}
	v.attr("field", n.Field)
}

func (n *DerefPlace) describe(v visitor) {
	if n.Ptr != nil {
		v.child("ptr", n.Ptr)
	}
}

func (n *IndexPlace) describe(v visitor) {
	if n.Base != nil {
		v.child("base", n.Base)
	}
	if n.Index != nil {
		v.child("index", n.Index)
	}
	v.attr("unchecked", n.Unchecked)
}

func (n *Load) describe(v visitor) {
	if n.Place != nil {
		v.child("place", n.Place)
	}
}

func (n *Store) describe(v visitor) {
	if n.Place != nil {
		v.child("place", n.Place)
	}
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *AddrOf) describe(v visitor) {
	if n.Place != nil {
		v.child("place", n.Place)
	}
	v.attr("mut", n.Mut)
}

func (n *StructMake) describe(v visitor) {
	for i, c := range n.Fields {
		v.child(fmt.Sprintf("fields[%d]", i), c)
	}
}

func (n *UnionMake) describe(v visitor) {
	if n.Value != nil {
		v.child("value", n.Value)
	}
	v.attr("tag", n.Tag)
}

func (n *ArrayMake) describe(v visitor) {
	for i, c := range n.Elems {
		v.child(fmt.Sprintf("elems[%d]", i), c)
	}
	v.attr("const", n.Const)
}

func (n *ArrayFill) describe(v visitor) {
	v.attr("len", n.Len)
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *EmptySliceMake) describe(v visitor) {
}

func (n *Len) describe(v visitor) {
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *SliceMake) describe(v visitor) {
	if n.Base != nil {
		v.child("base", n.Base)
	}
	if n.Lo != nil {
		v.child("lo", n.Lo)
	}
	if n.Hi != nil {
		v.child("hi", n.Hi)
	}
}

func (n *If) describe(v visitor) {
	if n.Cond != nil {
		v.child("cond", n.Cond)
	}
	if n.Then != nil {
		v.child("then", n.Then)
	}
	if n.Else != nil {
		v.child("else", n.Else)
	}
}

func (n *Switch) describe(v visitor) {
	if n.Subject != nil {
		v.child("subject", n.Subject)
	}
	for i, c := range n.Cases {
		v.child(fmt.Sprintf("cases[%d]", i), c)
	}
	if n.Else != nil {
		v.child("else", n.Else)
	}
}

func (n *SwitchCase) describe(v visitor) {
	v.attr("tags", n.Tags)
	for i, c := range n.Candidates {
		v.child(fmt.Sprintf("candidates[%d]", i), c)
	}
}

func (n *SwitchCandidate) describe(v visitor) {
	if n.Binding != nil {
		v.child("binding", n.Binding)
	}
	v.attr("bindRef", n.BindRef)
	v.attr("bindSubject", n.BindSubject)
	if n.Discr != nil {
		v.child("discr", n.Discr)
	}
	if n.Guard != nil {
		v.child("guard", n.Guard)
	}
	if n.Body != nil {
		v.child("body", n.Body)
	}
}

func (n *SwitchDiscr) describe(v visitor) {
	v.attr("enum", n.Enum)
	v.attr("values", n.Values)
}

func (n *SwitchElse) describe(v visitor) {
	if n.Binding != nil {
		v.child("binding", n.Binding)
	}
	v.attr("bindRef", n.BindRef)
	v.attr("bindSubject", n.BindSubject)
	if n.Body != nil {
		v.child("body", n.Body)
	}
}

func (n *Loop) describe(v visitor) {
	if n.Body != nil {
		v.child("body", n.Body)
	}
}

func (n *Break) describe(v visitor) {
}

func (n *Continue) describe(v visitor) {
}

func (n *Return) describe(v visitor) {
	if n.Value != nil {
		v.child("value", n.Value)
	}
	v.attr("propagates", n.Propagates)
}

func (n *Panic) describe(v visitor) {
	if n.Message != nil {
		v.child("message", n.Message)
	}
}

func (n *ArenaCreate) describe(v visitor) {
}

func (n *ArenaDestroy) describe(v visitor) {
	if n.Arena != nil {
		v.child("arena", n.Arena)
	}
}

func (n *ArenaSub) describe(v visitor) {
	if n.Arena != nil {
		v.child("arena", n.Arena)
	}
}

func (n *ArenaAlloc) describe(v visitor) {
	if n.Arena != nil {
		v.child("arena", n.Arena)
	}
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *ArenaSliceNew) describe(v visitor) {
	if n.Arena != nil {
		v.child("arena", n.Arena)
	}
	if n.Len != nil {
		v.child("len", n.Len)
	}
	if n.Default != nil {
		v.child("default", n.Default)
	}
}

func (n *ArenaGrow) describe(v visitor) {
	if n.Arena != nil {
		v.child("arena", n.Arena)
	}
	if n.Slice != nil {
		v.child("slice", n.Slice)
	}
	if n.NewLen != nil {
		v.child("newLen", n.NewLen)
	}
	if n.Default != nil {
		v.child("default", n.Default)
	}
}

func (n *PtrToInt) describe(v visitor) {
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *PtrNull) describe(v visitor) {
}

func (n *PtrCast) describe(v visitor) {
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *PtrOffset) describe(v visitor) {
	if n.Ptr != nil {
		v.child("ptr", n.Ptr)
	}
	if n.Offset != nil {
		v.child("offset", n.Offset)
	}
}

func (n *SlicePtr) describe(v visitor) {
	if n.Slice != nil {
		v.child("slice", n.Slice)
	}
}

func (n *PtrAsSlice) describe(v visitor) {
	if n.Ptr != nil {
		v.child("ptr", n.Ptr)
	}
	if n.Len != nil {
		v.child("len", n.Len)
	}
}

func (n *TypeLayout) describe(v visitor) {
	v.attr("of", n.Of)
	v.attr("align", n.Align)
}

func (n *Asm) describe(v visitor) {
	v.attr("code", n.Code)
	v.attr("scratch", n.Scratch)
	if n.Values != nil {
		v.child("values", n.Values)
	}
}

func (n *Call) describe(v visitor) {
	v.attr("fun", n.Fun)
	for i, c := range n.Args {
		v.child(fmt.Sprintf("args[%d]", i), c)
	}
}

func (n *FunValue) describe(v visitor) {
	v.attr("fun", n.Fun)
}

func (n *ClosureMake) describe(v visitor) {
	v.attr("fun", n.Fun)
	if n.Env != nil {
		v.child("env", n.Env)
	}
	if n.Arena != nil {
		v.child("arena", n.Arena)
	}
	v.attr("fString", n.FString)
}

func (n *CallIndirect) describe(v visitor) {
	if n.Callee != nil {
		v.child("callee", n.Callee)
	}
	for i, c := range n.Args {
		v.child(fmt.Sprintf("args[%d]", i), c)
	}
}

func (n *EnumFromTag) describe(v visitor) {
	if n.Value != nil {
		v.child("value", n.Value)
	}
	v.attr("tags", n.Tags)
	v.attr("someTag", n.SomeTag)
	v.attr("noneTag", n.NoneTag)
}

func (n *EnumData) describe(v visitor) {
	if n.Value != nil {
		v.child("value", n.Value)
	}
	v.attr("field", n.Field)
}

func (n *IntConst) describe(v visitor) {
	v.attr("value", n.Value)
}

func (n *FloatConst) describe(v visitor) {
	v.attr("value", n.Value)
}

func (n *BoolConst) describe(v visitor) {
	v.attr("value", n.Value)
}

func (n *StrConst) describe(v visitor) {
	v.attr("value", n.Value)
}

func (n *Binary) describe(v visitor) {
	v.attr("op", n.Op)
	if n.LHS != nil {
		v.child("lhs", n.LHS)
	}
	if n.RHS != nil {
		v.child("rhs", n.RHS)
	}
}

func (n *Unary) describe(v visitor) {
	v.attr("op", n.Op)
	if n.Operand != nil {
		v.child("operand", n.Operand)
	}
}
