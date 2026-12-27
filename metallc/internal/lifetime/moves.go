package lifetime

import (
	"fmt"
	"slices"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// Report every move of a value out of a local that something used around the
// move may point at.
//
// A moved value belongs to whoever got it. A pointer at the local it was moved
// out of still reaches it, so nothing may go through such a pointer any more:
//
//	let reader = Reader(&mut conn) -- the trace shows this line
//	conns.send(conn)               -- rejected here: reader may point at conn
//	reader.read()                  -- ... and is used afterwards
//
// The same holds for a pointer the moving expression itself has read already
// and still hands on:
//
//	let r = &conn
//	pair(r, conn)                  -- rejected here: r may point at conn
//
// A value that it has read may have no name. MIR stores such a value in a
// local, which is asked the same way:
//
//	pair(reader.conn, conn)        -- rejected here: the first argument may point at conn
//	pair(conn.label(), conn)       -- fine, the label does not point at conn
//
// The moved value may hold such a pointer itself. It goes on to a new place
// and still points at the one it left:
//
//	reader.rest = reader.buf[..]   -- the trace shows this store
//	drain(reader)                  -- rejected here: reader may point at itself
//
// A field of a local can be moved by itself. The other fields stay where they
// are, so only a pointer at the moved field counts:
//
//	let r = &pair.right
//	conns.send(pair.left)          -- fine, r points at the field that stays
//	r.close()
//
// A value that leaves the block of its local with such a pointer is reported
// as an escape already. That report covers the move:
//
//	n.me = &n.fd                   -- reported: the reference escapes
//	n                              -- the result of the function, not reported again
//
// MIR lists the uses a move has to answer for, and the move of a value that
// holds a pointer is one of them. What is decided here is whether the used
// local may point at the moved one, which is a walk from what its slot holds
// through everything that can be read from there.
//
// An arena handle is not walked through. It reaches everything allocated in
// its arena, and using the handle reads none of that:
//
//	let reader = @b.new(Reader(&mut conn))
//	conns.send(conn)
//	let n = @b.new(5)              -- fine, `@b` only allocates
//
// A generic function may make a move only for some of its type arguments. Its
// body is right for the others, so the use that asked for the instance is
// rejected, and what would be the report of a plain function is its first
// note:
//
//	fun forward<T>(x T) void {
//	    let r = &x
//	    send(x)                    -- the note: `x` cannot be moved, r may point at it
//	    peek(r)
//	}
//	forward(5)                     -- fine, `send(x)` takes a copy
//	forward(Conn(3))               -- rejected here: `forward<Conn>` cannot be used
func (g *graph) checkMoves() {
	for _, use := range g.fun.MoveUses {
		// The storage that the value is moved out of: the slot of the local, or
		// the part of it that the moved field is.
		moved := g.none()
		for _, r := range g.slot(use.Moved) {
			moved.put(r, nil)
		}
		t := use.Moved.Type
		for _, name := range strings.Split(use.Path, ".")[1:] {
			fields := base.Cast[types.StructType](t.Kind).Fields
			i := slices.IndexFunc(fields, func(f types.StructField) bool { return f.Name == name })
			moved = moved.selectPart([]fieldStep{{of: t, field: i}})
			t = fields[i].Type
		}
		// A used local may point there from any of its parts. The moved value
		// is only what was in that storage.
		from, read := g.slot(use.User), use.User.Type
		if use.Self {
			from, read = slices.Collect(moved.each()), t
		}
		at, made, points := g.pointsAt(read, from, moved)
		if !points || (use.User == use.Moved && at.escaped) {
			continue
		}
		var why string
		var notes []string
		switch {
		case use.Self:
			why = "it may point at itself"
		case use.Held:
			why = "an earlier part of the same expression may point at it"
			notes = noteLines(use.UsedAt, "held here")
		case use.Earlier:
			why = fmt.Sprintf("`%s` may point at it and is used earlier in the same expression", use.User.Name)
			notes = noteLines(use.UsedAt, "used here")
		default:
			why = fmt.Sprintf("`%s` may point at it and is used afterwards", use.User.Name)
			notes = noteLines(use.UsedAt, "used here")
		}
		notes = append(notes, traceLines(made, use.MovedAt)...)
		span, message := use.MovedAt, fmt.Sprintf("`%s%s` cannot be moved: %s", use.Moved.Name, use.Path, why)
		if use.Instance != nil {
			notes = append(noteLines(span, message), notes...)
			span, message = use.AskedAt, fmt.Sprintf("`%s` cannot be used with a nocopy type", use.Instance.Name)
		}
		g.reportAt(span, message, notes)
	}
}

// Render a place as a note: its position with a label, then its source lines.
func noteLines(span base.Span, label string) []string {
	source := strings.Split(strings.TrimRight(span.StringWithSource(0), "\n"), "\n")
	lines := make([]string, 0, len(source)+1)
	lines = append(lines, span.String()+": "+label)
	for _, l := range source {
		lines = append(lines, "    "+l)
	}
	return lines
}

// Find out whether a value of a type that is read out of some storage may
// point at other storage, directly or through what it points at.
//
// The part of the target that is pointed at is returned too, with the steps
// that made the pointer.
//
// Storage is read the way the type allows. A reference or a slice leads on to
// the pointers that the type behind it holds. An arena handle leads nowhere,
// because a handle only allocates.
//
// An arena is read through a reference into it. Such a reference points at
// something allocated there, and which allocation is not known. That is what
// a called fun value hands back when it got an arena:
//
//	let reader = make(@a, &conn)   -- make is a `fun(Arena, &Conn) &Reader`
//	let total = count(@a)          -- count is a `fun(Arena) &Int`
//	conns.send(conn)
//	total.*                        -- fine, an `&Int` reads no pointer
//	reader.read()                  -- rejected: a `&Reader` reads the `&Conn` in it
//
// A raw pointer, a fun value and a value of a type parameter do not say what
// is read through them. Everything behind them is followed.
func (g *graph) pointsAt(t *types.Type, from []*Region, target *Regions) (*Region, *Hop, bool) {
	// One pointer and the storage that it is read out of. A nil type is a
	// pointer that may be read as anything.
	type read struct {
		pointer *types.Type
		from    *Region
	}
	seen := map[read]bool{}
	var todo []read
	for _, leaf := range pointerLeaves(t) {
		for _, x := range from {
			todo = append(todo, read{pointer: leaf, from: x})
		}
	}
	for len(todo) > 0 {
		next := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if seen[next] {
			continue
		}
		seen[next] = true
		behind := []*types.Type{nil}
		if next.pointer != nil {
			switch k := next.pointer.Kind.(type) {
			case types.AllocatorType:
				continue
			case types.RefType:
				behind = pointerLeaves(k.Elem)
			case types.SliceType:
				behind = pointerLeaves(k.Elem)
			}
		}
		for y := range next.from.reach.each() {
			if target.has(y) {
				return y, next.from.reach.hop(y), true
			}
			for _, leaf := range behind {
				todo = append(todo, read{pointer: leaf, from: y})
			}
		}
	}
	return nil, nil, false
}
