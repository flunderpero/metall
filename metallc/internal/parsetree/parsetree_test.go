package parsetree

import (
	"slices"
	"testing"

	"github.com/flunderpero/metall/metallc/internal/base"
)

// makeSpan returns a span for tests where span content doesn't matter.
func makeSpan() base.Span {
	src := base.NewSource("test.met", "test", true, []rune(""))
	return base.NewSpan(src, 0, 0)
}

func TestTreeDelete(t *testing.T) {
	t.Parallel()
	assert := base.NewAssert(t)
	a := NewTree(1)
	inner1 := a.NewInt(nil, makeSpan())
	inner2 := a.NewInt(nil, makeSpan())
	inner3 := a.NewInt(nil, makeSpan())
	block := a.NewBlock([]NodeID{inner1, inner2}, makeSpan())
	outer := a.NewBlock([]NodeID{block, inner3}, makeSpan())
	a.DeleteNode(block)
	var left []NodeID
	a.Iter(func(id NodeID) bool {
		left = append(left, id)
		return true
	})
	slices.Sort(left)
	assert.Equal([]NodeID{inner3, outer}, left)
}
