package mir

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/types"
)

// Renders MIR as an indented tree, mirroring hir.DebugTree: what a node
// describes as an attribute prints inline, what it describes as a child
// prints as a labeled node below it, and zero values are skipped. Every value-typed expression additionally shows its semantic type
// after a colon:
//
//	Store()
//	  place=LocalPlace(): Int
//	    local=Local(name="x"): Int
//	  value=IntConst(value=1): Int
func DebugTree(root any) string {
	n, describes := root.(describer)
	if !describes {
		panic(fmt.Sprintf("mir.DebugTree: %T is not a node", root))
	}
	var sb strings.Builder
	writeTree(&sb, n, "", 0)
	return strings.TrimRight(sb.String(), "\n")
}

// Takes what a node describes: its attributes already formatted, and its
// children with the labels the node gave them.
type collector struct {
	attrs    []string
	children []treeChild
}

type treeChild struct {
	label string
	node  describer
}

func (c *collector) attr(label string, value any) {
	if s, isZero := formatAttr(value); !isZero {
		c.attrs = append(c.attrs, fmt.Sprintf("%s=%s", label, s))
	}
}

func (c *collector) child(label string, child describer) {
	c.children = append(c.children, treeChild{label, child})
}

func writeTree(sb *strings.Builder, n describer, label string, indent int) {
	var described collector
	n.describe(&described)
	suffix := ""
	if e, isExpr := n.(Expr); isExpr {
		if t := e.Type(); t != nil && !isVoidOrNever(t) {
			suffix = ": " + types.Display(t)
		}
	}
	// The node's own name is its Go type, which is how the parse tree's dump
	// names a kind too.
	name := strings.TrimPrefix(fmt.Sprintf("%T", n), "*mir.")
	fmt.Fprintf(sb, "%s%s%s(%s)%s\n",
		strings.Repeat("  ", indent), label, name, strings.Join(described.attrs, ","), suffix)
	for _, c := range described.children {
		writeTree(sb, c.node, c.label+"=", indent+1)
	}
}

// Formats one scalar a node carries, and reports whether it is the zero
// value, which the dump leaves out. A type and a function reference print by
// name rather than by their contents.
func formatAttr(value any) (formatted string, isZero bool) {
	switch v := value.(type) {
	case *types.Type:
		if v == nil {
			return "", true
		}
		return types.Display(v), false
	case *Fun:
		if v == nil {
			return "", true
		}
		return v.Name, false
	case *big.Int:
		if v == nil {
			return "", true
		}
		return v.String(), false
	case []int:
		return fmt.Sprintf("%v", v), len(v) == 0
	case []bool:
		return fmt.Sprintf("%v", v), len(v) == 0
	case []*big.Int:
		return fmt.Sprintf("%v", v), len(v) == 0
	case []string:
		return fmt.Sprintf("%q", v), len(v) == 0
	case string:
		return fmt.Sprintf("%q", v), v == ""
	case BinOp:
		return fmt.Sprintf("%q", string(v)), v == ""
	case UnOp:
		return fmt.Sprintf("%q", string(v)), v == ""
	case bool:
		return "true", !v
	case int:
		return fmt.Sprintf("%d", v), v == 0
	case *int:
		if v == nil {
			return "", true
		}
		return fmt.Sprintf("%d", *v), false
	case int64:
		return fmt.Sprintf("%d", v), v == 0
	case float64:
		return fmt.Sprintf("%g", v), v == 0
	default:
		panic(fmt.Sprintf("mir.DebugTree: cannot format a %T", value))
	}
}

func isVoidOrNever(t *types.Type) bool {
	switch t.Kind.(type) {
	case types.VoidType, types.NeverType:
		return true
	default:
		return false
	}
}
