package hir

import (
	"reflect"
	"testing"

	"github.com/flunderpero/metall/metallc/internal/base"
)

func TestDescribe(t *testing.T) {
	t.Parallel()
	// A field added to a node fails here, and whoever adds it decides whether
	// describe should report it.
	t.Run("every node of the tree, with the fields it carries", func(t *testing.T) {
		t.Parallel()
		assert := base.NewAssert(t)
		shapes := []struct {
			typ    reflect.Type
			fields []string
		}{
			{reflect.TypeFor[Name](), []string{"Name string", "Span base.Span", "At bool"}},
			{
				reflect.TypeFor[Module](),
				[]string{"origin hir.origin", "FileName string", "Name string", "Main bool", "Decls []hir.Decl"},
			},
			{
				reflect.TypeFor[Import](),
				[]string{"origin hir.origin", "Alias hir.Name", "Segments []string", "Pub bool"},
			},
			{reflect.TypeFor[Export](), []string{"origin hir.origin", "Name hir.Name", "Target hir.Expr"}},
			{
				reflect.TypeFor[Fun](),
				[]string{
					"origin hir.origin",
					"Owner hir.Name",
					"Name hir.Name",
					"ExternName string",
					"TypeParams []*hir.TypeParam",
					"Params []*hir.Param",
					"Variadic *int",
					"Return hir.TypeExpr",
					"Body *hir.Block",
					"Pub bool",
					"Extern bool",
					"Builtin bool",
					"Unsafe bool",
					"Sync hir.SyncMode",
					"NoescapeReturn bool",
					"NostoreReturn bool",
					"TailReturn hir.TailReturn",
				},
			},
			{reflect.TypeFor[TailReturn](), []string{"Origin base.Origin", "Propagates bool"}},
			{
				reflect.TypeFor[Param](),
				[]string{
					"origin hir.origin",
					"Name hir.Name",
					"Type hir.TypeExpr",
					"Default hir.Expr",
					"Noescape bool",
					"Nostore bool",
				},
			},
			{
				reflect.TypeFor[TypeParam](),
				[]string{
					"origin hir.origin",
					"Name hir.Name",
					"Constraint hir.TypeExpr",
					"Default hir.TypeExpr",
					"Sync hir.SyncMode",
					"Value bool",
				},
			},
			{
				reflect.TypeFor[Struct](),
				[]string{
					"origin hir.origin",
					"Name hir.Name",
					"TypeParams []*hir.TypeParam",
					"Fields []*hir.Field",
					"Pub bool",
					"Nocopy bool",
					"Sync hir.SyncMode",
					"Unsafe bool",
					"Builtin bool",
				},
			},
			{reflect.TypeFor[Field](), []string{"origin hir.origin", "Name hir.Name", "Type hir.TypeExpr", "Pub bool"}},
			{
				reflect.TypeFor[Union](),
				[]string{
					"origin hir.origin",
					"Name hir.Name",
					"TypeParams []*hir.TypeParam",
					"Variants []hir.TypeExpr",
					"Pub bool",
					"Nocopy bool",
					"Sync hir.SyncMode",
					"Unsafe bool",
				},
			},
			{
				reflect.TypeFor[Enum](),
				[]string{
					"origin hir.origin",
					"Name hir.Name",
					"Backing hir.TypeExpr",
					"Params []*hir.Param",
					"Variants []*hir.EnumVariant",
					"Open bool",
					"Pub bool",
				},
			},
			{
				reflect.TypeFor[EnumVariant](),
				[]string{"origin hir.origin", "Name hir.Name", "Args []hir.Arg", "Tag hir.Expr"},
			},
			{
				reflect.TypeFor[Shape](),
				[]string{
					"origin hir.origin",
					"Name hir.Name",
					"TypeParams []*hir.TypeParam",
					"Funs []*hir.Fun",
					"Pub bool",
				},
			},
			{
				reflect.TypeFor[GlobalLet](),
				[]string{
					"origin hir.origin",
					"Owner hir.Name",
					"Name hir.Name",
					"Type hir.TypeExpr",
					"Value hir.Expr",
					"Pub bool",
					"Mut bool",
				},
			},
			{reflect.TypeFor[Block](), []string{"origin hir.origin", "Exprs []hir.Expr"}},
			{reflect.TypeFor[DeclStmt](), []string{"origin hir.origin", "Decl hir.Decl"}},
			{
				reflect.TypeFor[Let](),
				[]string{"origin hir.origin", "Name hir.Name", "Mut bool", "Type hir.TypeExpr", "Value hir.Expr"},
			},
			{reflect.TypeFor[AllocatorLet](), []string{"origin hir.origin", "Name hir.Name", "Value hir.Expr"}},
			{reflect.TypeFor[Discard](), []string{"origin hir.origin", "Value hir.Expr"}},
			{
				reflect.TypeFor[Assign](),
				[]string{"origin hir.origin", "Place hir.Expr", "Value hir.Expr", "Op hir.BinaryOp"},
			},
			{
				reflect.TypeFor[If](),
				[]string{"origin hir.origin", "Cond hir.Expr", "Then *hir.Block", "Else *hir.Block"},
			},
			{reflect.TypeFor[Loop](), []string{"origin hir.origin", "Body *hir.Block"}},
			{
				reflect.TypeFor[ForIn](),
				[]string{
					"origin hir.origin",
					"Binding hir.Name",
					"Ref bool",
					"Mut bool",
					"Index hir.Name",
					"Iter hir.Expr",
					"Body *hir.Block",
				},
			},
			{reflect.TypeFor[Break](), []string{"origin hir.origin", "Target hir.Expr"}},
			{reflect.TypeFor[Continue](), []string{"origin hir.origin", "Target hir.Expr"}},
			{reflect.TypeFor[Return](), []string{"origin hir.origin", "Value hir.Expr"}},
			{
				reflect.TypeFor[Try](),
				[]string{"origin hir.origin", "Subject hir.Expr", "Is hir.TypeExpr", "Else *hir.TryElse"},
			},
			{reflect.TypeFor[TryElse](), []string{"Binding hir.Name", "Body *hir.Block"}},
			{reflect.TypeFor[Defer](), []string{"origin hir.origin", "Body *hir.Block"}},
			{
				reflect.TypeFor[Match](),
				[]string{"origin hir.origin", "Subject hir.Expr", "Arms []*hir.MatchArm", "Else *hir.MatchElse"},
			},
			{
				reflect.TypeFor[MatchArm](),
				[]string{
					"Patterns []hir.TypeExpr",
					"Binding hir.Name",
					"Ref bool",
					"Mut bool",
					"Guard hir.Expr",
					"Body *hir.Block",
				},
			},
			{reflect.TypeFor[MatchElse](), []string{"Binding hir.Name", "Ref bool", "Mut bool", "Body *hir.Block"}},
			{
				reflect.TypeFor[ValueWhen](),
				[]string{"origin hir.origin", "Subject hir.Expr", "Arms []*hir.ValueWhenArm", "Else *hir.Block"},
			},
			{
				reflect.TypeFor[ValueWhenArm](),
				[]string{"Patterns []*hir.ValuePattern", "Guard hir.Expr", "Body *hir.Block"},
			},
			{
				reflect.TypeFor[ValuePattern](),
				[]string{"origin hir.origin", "Lo hir.Expr", "Hi hir.Expr", "Inclusive bool"},
			},
			{
				reflect.TypeFor[Call](),
				[]string{"origin hir.origin", "Callee hir.Expr", "Args []hir.Arg", "Unsafe bool"},
			},
			{reflect.TypeFor[Arg](), []string{"Name string", "Value hir.Expr"}},
			{reflect.TypeFor[Construct](), []string{"origin hir.origin", "Type hir.TypeExpr", "Args []hir.Arg"}},
			{reflect.TypeFor[ArrayLit](), []string{"origin hir.origin", "Elems []hir.Expr", "Mut bool"}},
			{
				reflect.TypeFor[ArrayConstruct](),
				[]string{
					"origin hir.origin",
					"Len hir.TypeExpr",
					"Fill hir.Expr",
					"Elem hir.TypeExpr",
					"Unsafe bool",
					"Mut bool",
				},
			},
			{reflect.TypeFor[EmptySlice](), []string{"origin hir.origin"}},
			{reflect.TypeFor[Index](), []string{"origin hir.origin", "Subject hir.Expr", "Index hir.Expr"}},
			{reflect.TypeFor[SubSlice](), []string{"origin hir.origin", "Subject hir.Expr", "Range *hir.RangeLit"}},
			{
				reflect.TypeFor[RangeLit](),
				[]string{"origin hir.origin", "Lo hir.Expr", "Hi hir.Expr", "Inclusive bool"},
			},
			{
				reflect.TypeFor[FieldAccess](),
				[]string{
					"origin hir.origin", "Subject hir.Expr", "Name hir.Name",
					"TypeArgs []hir.TypeExpr", "Callee bool",
				},
			},
			{
				reflect.TypeFor[Ident](),
				[]string{"origin hir.origin", "Name string", "TypeArgs []hir.TypeExpr", "Callee bool"},
			},
			{reflect.TypeFor[IntLit](), []string{"origin hir.origin", "Value *big.Int"}},
			{reflect.TypeFor[FloatLit](), []string{"origin hir.origin", "F64Value *float64", "F32Value *float32"}},
			{reflect.TypeFor[BoolLit](), []string{"origin hir.origin", "Value bool"}},
			{reflect.TypeFor[StrLit](), []string{"origin hir.origin", "Value string", "Bytes bool"}},
			{reflect.TypeFor[RuneLit](), []string{"origin hir.origin", "Value uint32"}},
			{
				reflect.TypeFor[Binary](),
				[]string{"origin hir.origin", "Op hir.BinaryOp", "LHS hir.Expr", "RHS hir.Expr"},
			},
			{reflect.TypeFor[Unary](), []string{"origin hir.origin", "Op hir.UnaryOp", "Operand hir.Expr"}},
			{reflect.TypeFor[RefExpr](), []string{"origin hir.origin", "Mut bool", "Place hir.Expr"}},
			{reflect.TypeFor[Deref](), []string{"origin hir.origin", "Subject hir.Expr"}},
			{
				reflect.TypeFor[Closure](),
				[]string{"origin hir.origin", "Fun *hir.Fun", "Captures []*hir.Capture", "FString bool"},
			},
			{
				reflect.TypeFor[Capture](),
				[]string{"origin hir.origin", "Name hir.Name", "Mode hir.CaptureMode", "Interpolation hir.Expr"},
			},
			{
				reflect.TypeFor[NamedType](),
				[]string{"origin hir.origin", "Name string", "TypeArgs []hir.TypeExpr", "NamesShape bool"},
			},
			{reflect.TypeFor[ProjectionType](), []string{"origin hir.origin", "Base hir.TypeExpr", "Name string"}},
			{
				reflect.TypeFor[QualifiedType](),
				[]string{"origin hir.origin", "Module string", "Name string", "TypeArgs []hir.TypeExpr"},
			},
			{reflect.TypeFor[RefType](), []string{"origin hir.origin", "Mut bool", "Elem hir.TypeExpr"}},
			{reflect.TypeFor[SliceType](), []string{"origin hir.origin", "Mut bool", "Elem hir.TypeExpr"}},
			{reflect.TypeFor[ArrayType](), []string{"origin hir.origin", "Len hir.TypeExpr", "Elem hir.TypeExpr"}},
			{reflect.TypeFor[ValueType](), []string{"origin hir.origin", "Value *big.Int"}},
			{
				reflect.TypeFor[FunType](),
				[]string{
					"origin hir.origin",
					"Params []hir.TypeExpr",
					"Return hir.TypeExpr",
					"Sync hir.SyncMode",
					"NoescapeParams []bool",
					"NostoreParams []bool",
					"NoescapeReturn bool",
					"NostoreReturn bool",
				},
			},
			{reflect.TypeFor[VariantType](), []string{"origin hir.origin", "Enum hir.TypeExpr", "Variant string"}},
			{reflect.TypeFor[InferredType](), []string{"origin hir.origin"}},
		}
		for _, s := range shapes {
			assert.Fields(s.fields, s.typ, s.typ.Name())
		}
		assert.Equal(68, len(shapes), "every node type is pinned")
	})
}
