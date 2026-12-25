package hir

import "fmt"

// Every node of the HIR tree describes itself: the attributes it carries and
// the children below it, in the order they are written. One method per node
// is what the dump, the walk and the checker's census all read, so a node
// that gains a field is extended in one place. A field left out of a node's
// describe is caught by TestDescribe.

// Anything the tree is built of. Every node is one, and so are the few parts
// that carry no origin of their own and are therefore not nodes: an argument,
// a match arm, a try's else.
type describer interface {
	describe(v visitor)
}

// Receives what a node describes: attr one attribute it carries, child one
// node below it.
type visitor interface {
	attr(label string, value any)
	child(label string, c describer)
}

// Calls visit for every node reachable from n, n included, and descends into
// the children only where visit returns true. The parts that are not nodes
// are walked through without being visited.
func Walk(n describer, visit func(Node) bool) {
	if node, isNode := n.(Node); isNode && !visit(node) {
		return
	}
	n.describe(&walker{visit: visit})
}

type walker struct {
	visit func(Node) bool
}

func (w *walker) attr(string, any) {}

func (w *walker) child(_ string, c describer) {
	Walk(c, w.visit)
}

func (n *Module) describe(v visitor) {
	v.attr("fileName", n.FileName)
	v.attr("name", n.Name)
	v.attr("main", n.Main)
	for i, c := range n.Decls {
		v.child(fmt.Sprintf("decls[%d]", i), c)
	}
}

func (n *Import) describe(v visitor) {
	v.attr("alias", n.Alias)
	v.attr("segments", n.Segments)
	v.attr("pub", n.Pub)
}

func (n *Export) describe(v visitor) {
	v.attr("name", n.Name)
	if n.Target != nil {
		v.child("target", n.Target)
	}
}

func (n *Fun) describe(v visitor) {
	v.attr("owner", n.Owner)
	v.attr("name", n.Name)
	v.attr("externName", n.ExternName)
	for i, c := range n.TypeParams {
		v.child(fmt.Sprintf("typeParams[%d]", i), c)
	}
	for i, c := range n.Params {
		v.child(fmt.Sprintf("params[%d]", i), c)
	}
	v.attr("variadic", n.Variadic)
	if n.Return != nil {
		v.child("return", n.Return)
	}
	if n.Body != nil {
		v.child("body", n.Body)
	}
	v.attr("pub", n.Pub)
	v.attr("extern", n.Extern)
	v.attr("builtin", n.Builtin)
	v.attr("unsafe", n.Unsafe)
	v.attr("sync", n.Sync)
	v.attr("noescapeReturn", n.NoescapeReturn)
	v.attr("nostoreReturn", n.NostoreReturn)
}

func (n *Param) describe(v visitor) {
	v.attr("name", n.Name)
	if n.Type != nil {
		v.child("type", n.Type)
	}
	if n.Default != nil {
		v.child("default", n.Default)
	}
	v.attr("noescape", n.Noescape)
	v.attr("nostore", n.Nostore)
}

func (n *TypeParam) describe(v visitor) {
	v.attr("name", n.Name)
	v.attr("value", n.Value)
	if n.Constraint != nil {
		v.child("constraint", n.Constraint)
	}
	if n.Default != nil {
		v.child("default", n.Default)
	}
	v.attr("sync", n.Sync)
}

func (n *Struct) describe(v visitor) {
	v.attr("name", n.Name)
	for i, c := range n.TypeParams {
		v.child(fmt.Sprintf("typeParams[%d]", i), c)
	}
	for i, c := range n.Fields {
		v.child(fmt.Sprintf("fields[%d]", i), c)
	}
	v.attr("pub", n.Pub)
	v.attr("nocopy", n.Nocopy)
	v.attr("sync", n.Sync)
	v.attr("unsafe", n.Unsafe)
	v.attr("builtin", n.Builtin)
}

func (n *Field) describe(v visitor) {
	v.attr("name", n.Name)
	if n.Type != nil {
		v.child("type", n.Type)
	}
	v.attr("pub", n.Pub)
}

func (n *Union) describe(v visitor) {
	v.attr("name", n.Name)
	for i, c := range n.TypeParams {
		v.child(fmt.Sprintf("typeParams[%d]", i), c)
	}
	for i, c := range n.Variants {
		v.child(fmt.Sprintf("variants[%d]", i), c)
	}
	v.attr("pub", n.Pub)
	v.attr("nocopy", n.Nocopy)
	v.attr("sync", n.Sync)
	v.attr("unsafe", n.Unsafe)
}

func (n *Enum) describe(v visitor) {
	v.attr("name", n.Name)
	if n.Backing != nil {
		v.child("backing", n.Backing)
	}
	for i, c := range n.Params {
		v.child(fmt.Sprintf("params[%d]", i), c)
	}
	for i, c := range n.Variants {
		v.child(fmt.Sprintf("variants[%d]", i), c)
	}
	v.attr("open", n.Open)
	v.attr("pub", n.Pub)
}

func (n *EnumVariant) describe(v visitor) {
	v.attr("name", n.Name)
	for i := range n.Args {
		v.child(fmt.Sprintf("args[%d]", i), &n.Args[i])
	}
	if n.Tag != nil {
		v.child("tag", n.Tag)
	}
}

func (n *Shape) describe(v visitor) {
	v.attr("name", n.Name)
	for i, c := range n.TypeParams {
		v.child(fmt.Sprintf("typeParams[%d]", i), c)
	}
	for i, c := range n.Funs {
		v.child(fmt.Sprintf("funs[%d]", i), c)
	}
	v.attr("pub", n.Pub)
}

func (n *GlobalLet) describe(v visitor) {
	v.attr("owner", n.Owner)
	v.attr("name", n.Name)
	if n.Type != nil {
		v.child("type", n.Type)
	}
	if n.Value != nil {
		v.child("value", n.Value)
	}
	v.attr("pub", n.Pub)
	v.attr("mut", n.Mut)
}

func (n *Block) describe(v visitor) {
	for i, c := range n.Exprs {
		v.child(fmt.Sprintf("exprs[%d]", i), c)
	}
}

func (n *DeclStmt) describe(v visitor) {
	if n.Decl != nil {
		v.child("decl", n.Decl)
	}
}

func (n *Let) describe(v visitor) {
	v.attr("name", n.Name)
	v.attr("mut", n.Mut)
	if n.Type != nil {
		v.child("type", n.Type)
	}
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *AllocatorLet) describe(v visitor) {
	v.attr("name", n.Name)
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *Discard) describe(v visitor) {
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *Assign) describe(v visitor) {
	if n.Place != nil {
		v.child("place", n.Place)
	}
	if n.Value != nil {
		v.child("value", n.Value)
	}
	v.attr("op", n.Op)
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

func (n *Loop) describe(v visitor) {
	if n.Body != nil {
		v.child("body", n.Body)
	}
}

func (n *ForIn) describe(v visitor) {
	v.attr("binding", n.Binding)
	v.attr("ref", n.Ref)
	v.attr("mut", n.Mut)
	v.attr("index", n.Index)
	if n.Iter != nil {
		v.child("iter", n.Iter)
	}
	if n.Body != nil {
		v.child("body", n.Body)
	}
}

func (n *Break) describe(visitor) {}

func (n *Continue) describe(visitor) {}

func (n *Return) describe(v visitor) {
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *Try) describe(v visitor) {
	if n.Subject != nil {
		v.child("subject", n.Subject)
	}
	if n.Is != nil {
		v.child("is", n.Is)
	}
	if n.Else != nil {
		v.child("else", n.Else)
	}
}

func (n *TryElse) describe(v visitor) {
	v.attr("binding", n.Binding)
	if n.Body != nil {
		v.child("body", n.Body)
	}
}

func (n *Defer) describe(v visitor) {
	if n.Body != nil {
		v.child("body", n.Body)
	}
}

func (n *Match) describe(v visitor) {
	if n.Subject != nil {
		v.child("subject", n.Subject)
	}
	for i, c := range n.Arms {
		v.child(fmt.Sprintf("arms[%d]", i), c)
	}
	if n.Else != nil {
		v.child("else", n.Else)
	}
}

func (n *MatchArm) describe(v visitor) {
	for i, c := range n.Patterns {
		v.child(fmt.Sprintf("patterns[%d]", i), c)
	}
	v.attr("binding", n.Binding)
	v.attr("ref", n.Ref)
	v.attr("mut", n.Mut)
	if n.Guard != nil {
		v.child("guard", n.Guard)
	}
	if n.Body != nil {
		v.child("body", n.Body)
	}
}

func (n *MatchElse) describe(v visitor) {
	v.attr("binding", n.Binding)
	v.attr("ref", n.Ref)
	v.attr("mut", n.Mut)
	if n.Body != nil {
		v.child("body", n.Body)
	}
}

func (n *ValueWhen) describe(v visitor) {
	if n.Subject != nil {
		v.child("subject", n.Subject)
	}
	for i, c := range n.Arms {
		v.child(fmt.Sprintf("arms[%d]", i), c)
	}
	if n.Else != nil {
		v.child("else", n.Else)
	}
}

func (n *ValueWhenArm) describe(v visitor) {
	for i, c := range n.Patterns {
		v.child(fmt.Sprintf("patterns[%d]", i), c)
	}
	if n.Guard != nil {
		v.child("guard", n.Guard)
	}
	if n.Body != nil {
		v.child("body", n.Body)
	}
}

func (n *ValuePattern) describe(v visitor) {
	if n.Lo != nil {
		v.child("lo", n.Lo)
	}
	if n.Hi != nil {
		v.child("hi", n.Hi)
	}
	v.attr("inclusive", n.Inclusive)
}

func (n *Call) describe(v visitor) {
	if n.Callee != nil {
		v.child("callee", n.Callee)
	}
	for i := range n.Args {
		v.child(fmt.Sprintf("args[%d]", i), &n.Args[i])
	}
	v.attr("unsafe", n.Unsafe)
}

func (n *Arg) describe(v visitor) {
	v.attr("name", n.Name)
	if n.Value != nil {
		v.child("value", n.Value)
	}
}

func (n *Construct) describe(v visitor) {
	if n.Type != nil {
		v.child("type", n.Type)
	}
	for i := range n.Args {
		v.child(fmt.Sprintf("args[%d]", i), &n.Args[i])
	}
}

func (n *ArrayLit) describe(v visitor) {
	for i, c := range n.Elems {
		v.child(fmt.Sprintf("elems[%d]", i), c)
	}
	v.attr("mut", n.Mut)
}

func (n *ArrayConstruct) describe(v visitor) {
	v.child("len", n.Len)
	if n.Fill != nil {
		v.child("fill", n.Fill)
	}
	if n.Elem != nil {
		v.child("elem", n.Elem)
	}
	v.attr("unsafe", n.Unsafe)
	v.attr("mut", n.Mut)
}

func (n *EmptySlice) describe(visitor) {}

func (n *Index) describe(v visitor) {
	if n.Subject != nil {
		v.child("subject", n.Subject)
	}
	if n.Index != nil {
		v.child("index", n.Index)
	}
}

func (n *SubSlice) describe(v visitor) {
	if n.Subject != nil {
		v.child("subject", n.Subject)
	}
	if n.Range != nil {
		v.child("range", n.Range)
	}
}

func (n *RangeLit) describe(v visitor) {
	if n.Lo != nil {
		v.child("lo", n.Lo)
	}
	if n.Hi != nil {
		v.child("hi", n.Hi)
	}
	v.attr("inclusive", n.Inclusive)
}

func (n *FieldAccess) describe(v visitor) {
	if n.Subject != nil {
		v.child("subject", n.Subject)
	}
	v.attr("name", n.Name)
	for i, c := range n.TypeArgs {
		v.child(fmt.Sprintf("typeArgs[%d]", i), c)
	}
}

func (n *Ident) describe(v visitor) {
	v.attr("name", n.Name)
	for i, c := range n.TypeArgs {
		v.child(fmt.Sprintf("typeArgs[%d]", i), c)
	}
}

func (n *IntLit) describe(v visitor) {
	v.attr("value", n.Value)
}

func (n *FloatLit) describe(v visitor) {
	v.attr("f64Value", n.F64Value)
	v.attr("f32Value", n.F32Value)
}

func (n *BoolLit) describe(v visitor) {
	v.attr("value", n.Value)
}

func (n *StrLit) describe(v visitor) {
	v.attr("value", n.Value)
	v.attr("bytes", n.Bytes)
}

func (n *RuneLit) describe(v visitor) {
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

func (n *RefExpr) describe(v visitor) {
	v.attr("mut", n.Mut)
	if n.Place != nil {
		v.child("place", n.Place)
	}
}

func (n *Deref) describe(v visitor) {
	if n.Subject != nil {
		v.child("subject", n.Subject)
	}
}

func (n *Closure) describe(v visitor) {
	if n.Fun != nil {
		v.child("fun", n.Fun)
	}
	for i, c := range n.Captures {
		v.child(fmt.Sprintf("captures[%d]", i), c)
	}
	v.attr("fString", n.FString)
}

func (n *Capture) describe(v visitor) {
	v.attr("name", n.Name)
	v.attr("mode", n.Mode)
	if n.Interpolation != nil {
		v.child("interpolation", n.Interpolation)
	}
}

func (n *NamedType) describe(v visitor) {
	v.attr("name", n.Name)
	for i, c := range n.TypeArgs {
		v.child(fmt.Sprintf("typeArgs[%d]", i), c)
	}
	v.attr("namesShape", n.NamesShape)
}

func (n *ProjectionType) describe(v visitor) {
	if n.Base != nil {
		v.child("base", n.Base)
	}
	v.attr("name", n.Name)
}

func (n *QualifiedType) describe(v visitor) {
	v.attr("module", n.Module)
	v.attr("name", n.Name)
	for i, c := range n.TypeArgs {
		v.child(fmt.Sprintf("typeArgs[%d]", i), c)
	}
}

func (n *RefType) describe(v visitor) {
	v.attr("mut", n.Mut)
	if n.Elem != nil {
		v.child("elem", n.Elem)
	}
}

func (n *SliceType) describe(v visitor) {
	v.attr("mut", n.Mut)
	if n.Elem != nil {
		v.child("elem", n.Elem)
	}
}

func (n *ArrayType) describe(v visitor) {
	v.child("len", n.Len)
	if n.Elem != nil {
		v.child("elem", n.Elem)
	}
}

func (n *ValueType) describe(v visitor) {
	v.attr("value", n.Value)
}

func (n *FunType) describe(v visitor) {
	for i, c := range n.Params {
		v.child(fmt.Sprintf("params[%d]", i), c)
	}
	if n.Return != nil {
		v.child("return", n.Return)
	}
	v.attr("sync", n.Sync)
	v.attr("noescapeParams", n.NoescapeParams)
	v.attr("nostoreParams", n.NostoreParams)
	v.attr("noescapeReturn", n.NoescapeReturn)
	v.attr("nostoreReturn", n.NostoreReturn)
}

func (n *VariantType) describe(v visitor) {
	if n.Enum != nil {
		v.child("enum", n.Enum)
	}
	v.attr("variant", n.Variant)
}

func (n *InferredType) describe(visitor) {}
