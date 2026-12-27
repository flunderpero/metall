package lifetime

import (
	"encoding/binary"
	"iter"
	"math/bits"
	"slices"

	"github.com/flunderpero/metall/metallc/internal/base"
)

// A set of regions of one graph, one bit per region. A nil set is empty and
// can be read.
//
// In a run that traces, every region is tagged with the step that brought it
// here. Merging keeps the tag of a region that is already present, so the
// first step recorded wins.
type Regions struct {
	g     *graph
	words []uint64
	hops  map[*Region]*Hop
}

func (g *graph) none() *Regions {
	return &Regions{g: g, words: nil, hops: nil}
}

func (g *graph) just(r *Region, hop *Hop) *Regions {
	out := g.none()
	out.put(r, hop)
	return out
}

func (r *Regions) has(x *Region) bool {
	return r != nil && x.index/64 < len(r.words) && r.words[x.index/64]&(1<<(x.index%64)) != 0
}

// The step that brought the region here. It is nil in a run that does not
// trace.
func (r *Regions) hop(x *Region) *Hop {
	if r == nil {
		return nil
	}
	return r.hops[x]
}

// Add one region. Reports whether it was missing.
func (r *Regions) put(x *Region, hop *Hop) bool {
	if r.has(x) {
		return false
	}
	r.reserve(x.index/64 + 1)
	r.words[x.index/64] |= 1 << (x.index % 64)
	if r.g.trace && hop != nil {
		if r.hops == nil {
			r.hops = map[*Region]*Hop{}
		}
		r.hops[x] = hop
	}
	return true
}

func (r *Regions) remove(x *Region) {
	if r.has(x) {
		r.words[x.index/64] &^= 1 << (x.index % 64)
		delete(r.hops, x)
	}
}

func (r *Regions) reserve(words int) {
	if words > len(r.words) {
		r.words = append(r.words, make([]uint64, words-len(r.words))...)
	}
}

// The regions in the order they were made, so that nothing depends on the
// order of a map.
func (r *Regions) each() iter.Seq[*Region] {
	return func(yield func(*Region) bool) {
		if r == nil {
			return
		}
		for i, word := range r.words {
			for ; word != 0; word &= word - 1 {
				if !yield(r.g.all[i*64+bits.TrailingZeros64(word)]) {
					return
				}
			}
		}
	}
}

// The regions that are not in other, in the same order. The caller may add a
// region to other as soon as it gets it.
func (r *Regions) without(other *Regions) iter.Seq[*Region] {
	return func(yield func(*Region) bool) {
		if r == nil {
			return
		}
		for i, word := range r.words {
			if i < len(other.words) {
				word &^= other.words[i]
			}
			for ; word != 0; word &= word - 1 {
				if !yield(r.g.all[i*64+bits.TrailingZeros64(word)]) {
					return
				}
			}
		}
	}
}

func (r *Regions) len() int {
	n := 0
	if r != nil {
		for _, word := range r.words {
			n += bits.OnesCount64(word)
		}
	}
	return n
}

// Add every region of other that is missing. Reports whether any was.
func (r *Regions) add(other *Regions) bool {
	if other == nil {
		return false
	}
	grew := false
	if r.g.trace {
		for x := range other.each() {
			grew = r.put(x, other.hop(x)) || grew
		}
		return grew
	}
	r.reserve(len(other.words))
	for i, word := range other.words {
		grew = grew || word&^r.words[i] != 0
		r.words[i] |= word
	}
	return grew
}

func (r *Regions) union(other *Regions) *Regions {
	if r == nil && other == nil {
		return nil
	}
	of := r
	if of == nil {
		of = other
	}
	out := of.g.none()
	out.add(r)
	out.add(other)
	return out
}

// The regions that are in the mask as well.
func (r *Regions) and(mask *Regions) *Regions {
	if r == nil {
		return nil
	}
	out := r.g.none()
	n := min(len(r.words), len(mask.words))
	out.words = slices.Clone(r.words[:n])
	for i := range out.words {
		out.words[i] &= mask.words[i]
	}
	r.copyHops(out)
	return out
}

func (r *Regions) copyHops(out *Regions) {
	if !r.g.trace {
		return
	}
	for x := range out.each() {
		if hop := r.hop(x); hop != nil {
			if out.hops == nil {
				out.hops = map[*Region]*Hop{}
			}
			out.hops[x] = hop
		}
	}
}

// The regions that keep accepts. Only the ones in the mask are asked, the
// others stay.
func (r *Regions) filter(mask *Regions, keep func(*Region) bool) *Regions {
	var out *Regions
	if r == nil {
		return nil
	}
	for i, word := range r.words {
		if i < len(mask.words) {
			word &= mask.words[i]
		} else {
			word = 0
		}
		for ; word != 0; word &= word - 1 {
			x := r.g.all[i*64+bits.TrailingZeros64(word)]
			if keep(x) {
				continue
			}
			if out == nil {
				out = r.g.none()
				out.words = slices.Clone(r.words)
			}
			out.words[i] &^= 1 << (x.index % 64)
		}
	}
	if out == nil {
		return r
	}
	r.copyHops(out)
	return out
}

// Extend every tag by one step.
func (r *Regions) step(span base.Span, what string) *Regions {
	if r == nil || !r.g.trace {
		return r
	}
	out := r.g.none()
	for x := range r.each() {
		out.put(x, &Hop{prev: r.hop(x), span: span, what: what, inside: nil})
	}
	return out
}

// Dereference: where a value read out of this storage may point.
//
// A value read through a pointer got here the way the pointer did, after the
// way it got into that storage, so the two histories are spliced.
func (r *Regions) deref() *Regions {
	if r == nil {
		return nil
	}
	out := r.g.none()
	for x := range r.each() {
		if !r.g.trace {
			out.add(x.reach)
			continue
		}
		for y := range x.reach.without(out) {
			out.put(y, spliceHops(x.reach.hop(y), r.hop(x)))
		}
	}
	return out
}

// Keep what one part of a value can name, given the fields that lead to it.
//
// A region is dropped only when it stands for a different field of one of
// those structs. Everything else is storage a field read does not pick apart,
// and a field is part of its struct's storage, so it stays.
//
//	p.a      of {p.a, p.b}       {p.a}
//	r.a      of {the arena}      {the arena}
func (r *Regions) selectPart(path []fieldStep) *Regions {
	if r == nil || len(path) == 0 {
		return r
	}
	return r.filter(r.g.fields, func(x *Region) bool {
		for _, have := range x.path {
			for _, want := range path {
				if have.of == want.of && have.field != want.field {
					return false
				}
			}
		}
		return true
	})
}

// Everything reachable from the set through any number of dereferences, the
// set itself included.
//
// Each step continues the history of the step before it, the same way one
// dereference does, so a trace through it reads in flow order.
func (r *Regions) reachable() *Regions {
	if r == nil {
		return nil
	}
	out := r.g.none()
	out.add(r)
	todo := slices.Collect(r.each())
	for len(todo) > 0 {
		x := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for y := range x.reach.without(out) {
			out.put(y, spliceHops(x.reach.hop(y), out.hop(x)))
			todo = append(todo, y)
		}
	}
	return out
}

func (r *Regions) hasKind(kind regionKind) bool {
	for x := range r.each() {
		if x.kind == kind {
			return true
		}
	}
	return false
}

// Reports whether every region of the set is in other.
func (r *Regions) within(other *Regions) bool {
	for x := range r.each() {
		if !other.has(x) {
			return false
		}
	}
	return true
}

func (r *Regions) hasAny(other *Regions) bool {
	for x := range r.each() {
		if other.has(x) {
			return true
		}
	}
	return false
}

// The regions of the set as a map key. Two sets with the same regions have
// the same key.
func (r *Regions) key() string {
	if r == nil {
		return ""
	}
	n := len(r.words)
	for n > 0 && r.words[n-1] == 0 {
		n--
	}
	out := make([]byte, 0, n*8)
	for _, word := range r.words[:n] {
		out = binary.LittleEndian.AppendUint64(out, word)
	}
	return string(out)
}
