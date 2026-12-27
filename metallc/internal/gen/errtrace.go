package gen

import (
	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/mir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// This file emits the automatic error return trace: at every return of a
// function whose result can carry an `Err`, a tag test that calls into
// std.errors when the returned value really is one, and on main's failure
// edge the dump of what was recorded. std.errors owns the buffer and the
// printing; gen only says "this frame, here".

// One step of the tag-test chain that decides, at a return, whether the
// returned value is actually an Err.
//
// A plain `!T` needs one step (is the union tag the Err variant?); a nested
// carrier like `?!T` (Option<Result<T>>) needs one step per layer. Tag is
// the index to match here: the Err variant at the leaf, otherwise the
// variant holding the next layer down.
type errTraceLevel struct {
	unionIR string
	tag     int
	leaf    bool
}

// Build the tag-test chain from a return type down to its Err variant, one
// level per union layer, or nil when the type cannot carry an error.
//
// Only union variants are followed, never struct fields or array elements:
// an Err stored in a field is data, not a propagating error.
func (g *IRGen) buildErrTraceShape(t *types.Type) []errTraceLevel {
	union, isUnion := t.Kind.(types.UnionType)
	if !isUnion {
		return nil
	}
	for i, v := range union.Variants {
		if isErrEnum(v) {
			return []errTraceLevel{{unionIR: g.buildTypeIR(t), tag: i, leaf: true}}
		}
	}
	for i, v := range union.Variants {
		if sub := g.buildErrTraceShape(v); sub != nil {
			return append([]errTraceLevel{{unionIR: g.buildTypeIR(t), tag: i, leaf: false}}, sub...)
		}
	}
	return nil
}

// Report whether t is an enum of the `Err` family: the open `Err` root
// itself, or any subset of it.
func isErrEnum(t *types.Type) bool {
	enum, isEnum := t.Kind.(types.EnumType)
	if !isEnum {
		return false
	}
	if enum.Name == "Err" {
		return true
	}
	if enum.Root != nil {
		root, isEnum := enum.Root.Kind.(types.EnumType)
		return isEnum && root.Name == "Err"
	}
	return false
}

// Emit the tag test at one return and, only when the returned value really
// is an Err, the call that records this frame.
//
// origin picks restart_trace (the error is raised here: reset, then record)
// over record_frame (the error passes through: append). value is the address
// of the returned union, and span the location the frame reports. A no-op
// when tracing is off or this function's result cannot carry an error.
//
// Often the returned expression e builds the result on the spot, for example
// in `return Err.not_found`. Then we already know whether it is an Err, and
// the program does not have to check the tag.
func (f *funGen) recordErrTraceReturn(e mir.Expr, value string, span base.Span, origin bool) {
	if !f.g.opts.ErrorTracing || len(f.errtrace) == 0 || value == "" {
		return
	}
	callee := "@std$errors.record_frame"
	if origin {
		callee = "@std$errors.restart_trace"
	}
	record := func() {
		f.writeLinef("call void %s(ptr byval(%%Str) %s, ptr byval(%%Str) %s)",
			callee, f.g.internStrConst(span.String()), f.g.internStrConst(f.fun.Name))
	}
	for block, isBlock := e.(*mir.Block); isBlock; block, isBlock = e.(*mir.Block) {
		e = block.Exprs[len(block.Exprs)-1]
	}
	if made, isMade := e.(*mir.UnionMake); isMade {
		if made.Tag != f.errtrace[0].tag {
			return
		}
		if f.errtrace[0].leaf {
			record()
			return
		}
	}
	cont := f.newLabel("errtrace_cont")
	ptr := value
	for _, level := range f.errtrace {
		tagPtr := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 0", tagPtr, level.unionIR, ptr)
		tag := f.allocReg()
		f.writeLinef("%s = load i64, ptr %s", tag, tagPtr)
		match := f.allocReg()
		f.writeLinef("%s = icmp eq i64 %s, %d", match, tag, level.tag)
		if level.leaf {
			rec := f.newLabel("errtrace_rec")
			f.writeTerminatorf("br i1 %s, label %%%s, label %%%s", match, rec, cont)
			f.writeLabel(rec)
			record()
			f.writeTerminatorf("br label %%%s", cont)
			continue
		}
		next := f.newLabel("errtrace_next")
		f.writeTerminatorf("br i1 %s, label %%%s, label %%%s", match, next, cont)
		f.writeLabel(next)
		payload := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 2", payload, level.unionIR, ptr)
		ptr = payload
	}
	f.writeLabel(cont)
}

// Emit the dump of the recorded trace, which main's failure edge prints
// under its "failed: <name>" line.
func (f *funGen) emitErrTraceMainDump() {
	if !f.g.opts.ErrorTracing {
		return
	}
	f.writeLinef("call void @std$errors.dump()")
}
