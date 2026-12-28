package mir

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
			{
				reflect.TypeFor[Program](),
				[]string{
					"Funs []*mir.Fun",
					"Runtime []*mir.Fun",
					"Enums []*mir.EnumTable",
					"Abstract []*mir.Fun",
					"Globals []*mir.Global",
					"ConstInit *mir.Fun",
					"Exports []*mir.Export",
				},
			},
			{reflect.TypeFor[Export](), []string{"Name string", "Fun *mir.Fun"}},
			{reflect.TypeFor[Global](), []string{"Name string", "Type *types.Type", "Origin base.Origin"}},
			{reflect.TypeFor[EnumTable](), []string{"Enum *types.Type", "Rows []*mir.EnumRow"}},
			{reflect.TypeFor[EnumRow](), []string{"Tag *big.Int", "Fields []mir.Expr"}},
			{
				reflect.TypeFor[Fun](),
				[]string{
					"Name string",
					"Params []*mir.Local",
					"Return *types.Type",
					"Locals []*mir.Local",
					"Body *mir.Block",
					"Main bool",
					"Runtime bool",
					"Extern bool",
					"Variadic *int",
					"Closure bool",
					"Noescape []bool",
					"Nostore []bool",
					"NoescapeReturn bool",
					"NostoreReturn bool",
					"TailReturn mir.TailReturn",
					"Origin base.Origin",
					"MoveUses []mir.MoveUse",
				},
			},
			{reflect.TypeFor[TailReturn](), []string{"Origin base.Origin", "Propagates bool"}},
			{
				reflect.TypeFor[Local](),
				[]string{"Index int", "Name string", "Type *types.Type", "Origin base.Origin", "DeclaredIn *mir.Block"},
			},
			{reflect.TypeFor[Block](), []string{"node mir.node", "Exprs []mir.Expr", "Scope bool"}},
			{reflect.TypeFor[LocalPlace](), []string{"node mir.node", "Local *mir.Local"}},
			{reflect.TypeFor[GlobalPlace](), []string{"node mir.node", "Global *mir.Global"}},
			{reflect.TypeFor[FieldPlace](), []string{"node mir.node", "Base mir.Place", "Field int"}},
			{reflect.TypeFor[DerefPlace](), []string{"node mir.node", "Ptr mir.Expr"}},
			{
				reflect.TypeFor[IndexPlace](),
				[]string{"node mir.node", "Base mir.Place", "Index mir.Expr", "Unchecked bool"},
			},
			{reflect.TypeFor[Load](), []string{"node mir.node", "Place mir.Place"}},
			{reflect.TypeFor[Store](), []string{"node mir.node", "Place mir.Place", "Value mir.Expr"}},
			{reflect.TypeFor[AddrOf](), []string{"node mir.node", "Place mir.Place", "Mut bool"}},
			{reflect.TypeFor[StructMake](), []string{"node mir.node", "Fields []mir.Expr"}},
			{reflect.TypeFor[UnionMake](), []string{"node mir.node", "Value mir.Expr", "Tag int"}},
			{reflect.TypeFor[ArrayMake](), []string{"node mir.node", "Elems []mir.Expr", "Const bool"}},
			{reflect.TypeFor[ArrayFill](), []string{"node mir.node", "Len int64", "Value mir.Expr"}},
			{reflect.TypeFor[EmptySliceMake](), []string{"node mir.node"}},
			{reflect.TypeFor[Len](), []string{"node mir.node", "Value mir.Expr"}},
			{reflect.TypeFor[SliceMake](), []string{"node mir.node", "Base mir.Expr", "Lo mir.Expr", "Hi mir.Expr"}},
			{reflect.TypeFor[If](), []string{"node mir.node", "Cond mir.Expr", "Then *mir.Block", "Else *mir.Block"}},
			{
				reflect.TypeFor[Switch](),
				[]string{"node mir.node", "Subject mir.Expr", "Cases []*mir.SwitchCase", "Else *mir.SwitchElse"},
			},
			{reflect.TypeFor[SwitchCase](), []string{"Tags []int", "Candidates []*mir.SwitchCandidate"}},
			{
				reflect.TypeFor[SwitchCandidate](),
				[]string{
					"Binding *mir.Local",
					"BindRef bool",
					"BindSubject bool",
					"Discr *mir.SwitchDiscr",
					"Guard mir.Expr",
					"Body *mir.Block",
				},
			},
			{reflect.TypeFor[SwitchDiscr](), []string{"Enum *types.Type", "Values []int"}},
			{
				reflect.TypeFor[SwitchElse](),
				[]string{"Binding *mir.Local", "BindRef bool", "BindSubject bool", "Body *mir.Block"},
			},
			{reflect.TypeFor[Loop](), []string{"node mir.node", "Body *mir.Block"}},
			{reflect.TypeFor[Break](), []string{"node mir.node"}},
			{reflect.TypeFor[Continue](), []string{"node mir.node"}},
			{reflect.TypeFor[Return](), []string{"node mir.node", "Value mir.Expr", "Propagates bool"}},
			{reflect.TypeFor[Panic](), []string{"node mir.node", "Message mir.Expr"}},
			{reflect.TypeFor[ArenaCreate](), []string{"node mir.node"}},
			{reflect.TypeFor[ArenaDestroy](), []string{"node mir.node", "Arena mir.Expr"}},
			{reflect.TypeFor[ArenaSub](), []string{"node mir.node", "Arena mir.Expr"}},
			{reflect.TypeFor[ArenaAlloc](), []string{"node mir.node", "Arena mir.Expr", "Value mir.Expr"}},
			{
				reflect.TypeFor[ArenaSliceNew](),
				[]string{"node mir.node", "Arena mir.Expr", "Len mir.Expr", "Default mir.Expr"},
			},
			{
				reflect.TypeFor[ArenaGrow](),
				[]string{"node mir.node", "Arena mir.Expr", "Slice mir.Expr", "NewLen mir.Expr", "Default mir.Expr"},
			},
			{reflect.TypeFor[PtrToInt](), []string{"node mir.node", "Value mir.Expr"}},
			{reflect.TypeFor[PtrNull](), []string{"node mir.node"}},
			{reflect.TypeFor[PtrCast](), []string{"node mir.node", "Value mir.Expr"}},
			{reflect.TypeFor[PtrOffset](), []string{"node mir.node", "Ptr mir.Expr", "Offset mir.Expr"}},
			{reflect.TypeFor[SlicePtr](), []string{"node mir.node", "Slice mir.Expr"}},
			{reflect.TypeFor[PtrAsSlice](), []string{"node mir.node", "Ptr mir.Expr", "Len mir.Expr"}},
			{reflect.TypeFor[TypeLayout](), []string{"node mir.node", "Of *types.Type", "Align bool"}},
			{
				reflect.TypeFor[Asm](),
				[]string{"node mir.node", "Code string", "Values mir.Expr", "Scratch []string"},
			},
			{reflect.TypeFor[Call](), []string{"node mir.node", "Fun *mir.Fun", "Args []mir.Expr"}},
			{reflect.TypeFor[FunValue](), []string{"node mir.node", "Fun *mir.Fun"}},
			{
				reflect.TypeFor[ClosureMake](),
				[]string{"node mir.node", "Fun *mir.Fun", "Env *mir.StructMake", "Arena mir.Expr", "FString bool"},
			},
			{reflect.TypeFor[CallIndirect](), []string{"node mir.node", "Callee mir.Expr", "Args []mir.Expr"}},
			{
				reflect.TypeFor[EnumFromTag](),
				[]string{"node mir.node", "Value mir.Expr", "Tags []*big.Int", "SomeTag int", "NoneTag int"},
			},
			{reflect.TypeFor[EnumData](), []string{"node mir.node", "Value mir.Expr", "Field int"}},
			{reflect.TypeFor[IntConst](), []string{"node mir.node", "Value *big.Int"}},
			{reflect.TypeFor[FloatConst](), []string{"node mir.node", "Value float64"}},
			{reflect.TypeFor[BoolConst](), []string{"node mir.node", "Value bool"}},
			{reflect.TypeFor[StrConst](), []string{"node mir.node", "Value string"}},
			{reflect.TypeFor[Binary](), []string{"node mir.node", "Op mir.BinOp", "LHS mir.Expr", "RHS mir.Expr"}},
			{reflect.TypeFor[Unary](), []string{"node mir.node", "Op mir.UnOp", "Operand mir.Expr"}},
		}
		for _, s := range shapes {
			assert.Fields(s.fields, s.typ, s.typ.Name())
		}
		assert.Equal(61, len(shapes), "every node type is pinned")
	})
}
