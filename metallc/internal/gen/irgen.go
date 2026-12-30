// Package gen emits LLVM IR from MIR. Because MIR is fully explicit (typed
// nodes, resolved calls, numbered locals), every case here maps one MIR node
// onto one LLVM construct: there is no name dispatch, no type re-derivation,
// and no post-hoc patching of emitted text. All locals are known up front, so
// allocas are emitted at function entry directly.
//
// The value convention is fixed: scalars are SSA values, aggregates travel
// as pointers (byval at call sites). The runtime
// (builtins*.ll) is appended to the module and defines the DebugIntern.*
// symbols MIR runtime funs reference.
package gen

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/mir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

//go:embed builtins.ll
var builtinsLL string

//go:embed builtins_posix.ll
var builtinsPosixLL string

//go:embed builtins_wasm.ll
var builtinsWasmLL string

//go:embed builtins_wasm32.ll
var builtinsWasm32LL string

//go:embed builtins_wasm64.ll
var builtinsWasm64LL string

type IROpts struct {
	Target     Target
	Triple     string
	DataLayout string
	// ArithmeticOverflowCheck emits the overflow, shift-range, and
	// INT_MIN-division checks mir.Binary and mir.Unary prescribe. The
	// compiler drops them at -opt fast. The division-by-zero and Rune
	// scalar-range checks are emitted regardless.
	ArithmeticOverflowCheck bool
	// AlignmentCheck panics "misaligned pointer" on a read or write through a
	// raw pointer whose address does not meet the pointee's alignment. Only a
	// raw pointer can be misaligned: every other place is an address the
	// compiler computed.
	AlignmentCheck bool
	// The arena sizing policy every ArenaCreate is emitted with: the stack
	// buffer holding the first page, and the min/max overflow page sizes the
	// runtime doubles between. ArenaDebug turns on the runtime's allocation
	// tracing.
	ArenaDebug        bool
	ArenaStackBufSize int
	ArenaPageMinSize  int
	ArenaPageMaxSize  int
	// ErrorTracing records, at every return that hands an Err out of a
	// function, where that happened, and prints the chain when main fails.
	// The driver compiles std.errors into the program to make it work.
	ErrorTracing bool
}

func GenIR(p *mir.Program, opts IROpts) []byte { //nolint:funlen // linear emission phases
	g := &IRGen{
		opts: opts, sb: strings.Builder{}, strs: map[string]string{}, strOrder: nil,
		typeNames: map[*types.Type]string{}, funValWrappers: map[*mir.Fun]string{}, funValNames: map[string]int{},
		wrappers:    strings.Builder{},
		constArrays: map[*mir.ArrayMake]string{}, arrayDefs: nil,
		enumTables: map[*types.Type]*mir.EnumTable{},
		eqFuns:     map[*types.Type]string{}, eqDefs: strings.Builder{},
	}
	g.writeLinef("target triple = %q", opts.Triple)
	g.writeLinef("target datalayout = %q", opts.DataLayout)
	g.writeLinef("")
	g.writeLinef("%%Str = type { {ptr, i64} }")
	g.writeLinef("%%CStr = type { {ptr, i64} }")
	// User struct and union types are emitted as %<Name>: modules share one
	// namespace until multi-module support qualifies the name. Distinct types
	// sharing a name (a local struct shadowing a module struct) stay
	// distinct: the later one is suffixed @<N>, and every type reference goes
	// through g.typeIR so it uses the disambiguated name.
	named := collectNamedTypes(p)
	counts := map[string]int{}
	for _, t := range named {
		var name string
		switch k := t.Kind.(type) {
		case types.StructType:
			name = k.Name
		case types.UnionType:
			name = k.Name
		}
		counts[name]++
		if n := counts[name]; n > 1 {
			name = fmt.Sprintf("%s@%d", name, n)
		}
		g.typeNames[t] = buildTypeNameToken(name)
	}
	for _, t := range named {
		token := g.typeNames[t]
		if token == "%Str" || token == "%CStr" {
			continue // part of the runtime ABI, emitted by hand above
		}
		switch k := t.Kind.(type) {
		case types.StructType:
			fields := make([]string, 0, len(k.Fields))
			for _, field := range k.Fields {
				fields = append(fields, g.buildTypeIR(field.Type))
			}
			if len(fields) == 0 {
				g.writeLinef("%s = type {}", token)
				continue
			}
			g.writeLinef("%s = type { %s }", token, strings.Join(fields, ", "))
		case types.UnionType:
			// LLVM has no native union type; a union is { i64 tag, padding,
			// payload }, so the payload is always field 2.
			// The payload is a word array rather than the largest variant's
			// own type because a variant like {ptr, i64} has internal padding
			// on wasm32 (ptr=4, pad=4, i64=8); SROA would then split a store
			// of an 8-byte scalar variant into the 4-byte ptr sub-slot and
			// truncate the value. Uniform words give SROA clean,
			// padding-free slots. Rounding the byte count up to 8 costs
			// nothing because the tag already forces at least 8-byte struct
			// alignment.
			wordIR, wordSize := g.buildUnionWordIR()
			g.writeLinef(
				"%s = type { i64, %s, [%d x %s] }",
				token,
				g.buildUnionPaddingIR(t),
				alignUp(g.measureUnionPayloadSize(k), 8)/wordSize,
				wordIR,
			)
		}
	}
	g.writeLinef("")
	for _, tbl := range p.Enums {
		g.enumTables[tbl.Enum] = tbl
		g.genEnumTable(tbl)
	}
	g.writeLinef("")
	g.genExternDecls(p)
	// A module-level let that some place borrows owns a global, filled by
	// @__const_init before main's body runs.
	for _, global := range p.Globals {
		g.writeLinef("@%s = internal global %s zeroinitializer", buildFunSym(global.Name), g.buildTypeIR(global.Type))
	}
	g.genEnsureInit(p)
	var funs strings.Builder
	if p.ConstInit == nil {
		g.writeLinef("define internal void @__const_init() {")
		g.writeLinef("    ret void")
		g.writeLinef("}")
	} else {
		fg := &funGen{
			g: g, fun: p.ConstInit, sb: strings.Builder{}, entry: strings.Builder{},
			locals: map[*mir.Local]string{}, regN: 0, labelN: 0, loops: nil, terminated: false,
			errtrace: nil,
		}
		fg.genFun()
		funs.WriteString(fg.text())
	}
	for _, f := range p.Funs {
		fg := &funGen{
			g: g, fun: f, sb: strings.Builder{}, entry: strings.Builder{},
			locals: map[*mir.Local]string{}, regN: 0, labelN: 0, loops: nil, terminated: false,
			errtrace: g.buildErrTraceShape(f.Return),
		}
		fg.genFun()
		funs.WriteString(fg.text())
	}
	// String and const-array globals are collected while functions generate,
	// so they are written after the loop but appear before the functions in
	// the module.
	for _, name := range g.strOrder {
		g.sb.WriteString(name)
	}
	for _, def := range g.arrayDefs {
		g.sb.WriteString(def)
	}
	g.sb.WriteString(funs.String())
	g.sb.WriteString(g.wrappers.String())
	g.sb.WriteString(g.eqDefs.String())
	for _, exp := range p.Exports {
		g.writeLinef("")
		g.genExport(exp)
	}
	g.sb.WriteString("\n")
	g.sb.WriteString(g.buildRuntimeIR(p))
	return []byte(g.sb.String())
}

// Emit the once-only module setup.
//
// It gives the wasm allocator its memory, because constant initializers may
// allocate. Then it runs @__const_init and detects the CPU features if the
// program uses std.cpu.
//
// main calls it, and so does every export, because a host can call an export
// without main ever running.
func (g *IRGen) genEnsureInit(p *mir.Program) {
	g.writeLinef("@__init_done = internal global i1 false")
	g.writeLinef("define internal void @__ensure_init() {")
	g.writeLinef("    %%done = load i1, ptr @__init_done")
	g.writeLinef("    br i1 %%done, label %%ret, label %%init")
	g.writeLinef("init:")
	g.writeLinef("    store i1 true, ptr @__init_done")
	if g.opts.Target.IsWasm() {
		g.writeLinef("    %%heap_end = call i64 @__wasm_heap_end()")
		g.writeLinef("    call {} @runtime$wasmalloc.init(ptr @__heap_base, i64 %%heap_end)")
	}
	g.writeLinef("    call void @__const_init()")
	for _, f := range p.Funs {
		if f.Name == "std$cpu.init" {
			g.writeLinef("    call {} @std$cpu.init()")
		}
	}
	g.writeLinef("    br label %%ret")
	g.writeLinef("ret:")
	g.writeLinef("    ret void")
	g.writeLinef("}")
}

// buildRuntimeIR is the hand-written IR appended to every module: the shared
// builtins plus the ones the target needs.
func (g *IRGen) buildRuntimeIR(p *mir.Program) string {
	switch g.opts.Target {
	case TargetNative:
		return buildRuntimeBuiltinsLL(p) + builtinsPosixLL
	case TargetWasm32:
		return buildRuntimeBuiltinsLL(p) + builtinsWasmLL + builtinsWasm32LL
	case TargetWasm64:
		return buildRuntimeBuiltinsLL(p) + builtinsWasmLL + builtinsWasm64LL
	default:
		panic(base.Errorf("unknown target %v", g.opts.Target))
	}
}

// buildProvidedSymbols collects the top-level symbols the appended runtime IR
// defines or declares, so an extern declaration never repeats one.
func buildProvidedSymbols(ir string) map[string]bool {
	out := map[string]bool{}
	for line := range strings.SplitSeq(ir, "\n") {
		if !strings.HasPrefix(line, "define") && !strings.HasPrefix(line, "declare") {
			continue
		}
		_, rest, found := strings.Cut(line, "@")
		if !found {
			continue
		}
		name, _, _ := strings.Cut(rest, "(")
		out[strings.Trim(strings.TrimSpace(name), `"`)] = true
	}
	return out
}

// buildRuntimeBuiltinsLL is builtins.ll, minus __fun_ptr_ctx_copy when the arena
// runtime module is not part of the program: the helper is the one builtins
// symbol that calls into that runtime, and a program that links no runtime (it
// never uses an arena) must still link. It cannot need the helper either,
// because boxing a closure context requires an arena.
func buildRuntimeBuiltinsLL(p *mir.Program) string {
	for _, f := range p.Funs {
		if f.Name == "runtime$arena.arena_alloc" {
			return builtinsLL
		}
	}
	start := strings.Index(builtinsLL, "; __fun_ptr_ctx_copy")
	if start < 0 {
		panic(base.Errorf("__fun_ptr_ctx_copy not found in builtins.ll"))
	}
	end := strings.Index(builtinsLL[start:], "\n}\n")
	if end < 0 {
		panic(base.Errorf("__fun_ptr_ctx_copy block in builtins.ll does not end in a definition"))
	}
	return builtinsLL[:start] + builtinsLL[start+end+len("\n}\n"):]
}

// Gathers every struct and union the program mentions, the types LLVM needs
// a named declaration for. An enum contributes the assoc struct its constant
// table is built from, not itself: an enum value is its discriminant. The
// pseudo-instances of Program.Abstract are left out, since nothing emits
// them.
func collectNamedTypes(p *mir.Program) []*types.Type {
	var order []*types.Type
	seen := map[*types.Type]bool{}
	var addType func(t *types.Type)
	addType = func(t *types.Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		switch k := t.Kind.(type) {
		case types.StructType:
			order = append(order, t)
			for _, f := range k.Fields {
				addType(f.Type)
			}
		case types.UnionType:
			order = append(order, t)
			for _, v := range k.Variants {
				addType(v)
			}
		case types.EnumType:
			addType(k.Assoc)
		case types.RefType:
			addType(k.Elem)
		case types.SliceType:
			addType(k.Elem)
		case types.PtrType:
			addType(k.Elem)
		case types.ArrayType:
			addType(k.Elem)
		case types.FunType:
			for _, param := range k.Params {
				addType(param)
			}
			addType(k.Return)
		}
	}
	funs := append(slices.Concat(p.Funs, p.Runtime), p.ConstInit)
	for _, f := range funs {
		if f == nil {
			continue
		}
		mir.WalkTypes(f, addType)
	}
	for _, tbl := range p.Enums {
		addType(tbl.Enum)
		for _, row := range tbl.Rows {
			for _, field := range row.Fields {
				addType(field.Type())
			}
		}
	}
	return order
}

type IRGen struct {
	opts IROpts
	sb   strings.Builder
	// strs dedups string constants by content; strOrder keeps emission order
	// (each entry is the full global definition text).
	strs     map[string]string
	strOrder []string
	// typeNames maps every named struct and union type to its emitted name
	// token ("%Foo", or "%\"Foo@2\"" when a name is shared by distinct types).
	typeNames map[*types.Type]string
	// funValWrappers memoizes the __fn_val_<name> wrapper per target fun;
	// wrappers collects their definitions, appended after the functions.
	funValWrappers map[*mir.Fun]string
	// funValNames counts the wrappers named after each target name. Two
	// extern declarations of one C symbol are two targets of one name.
	funValNames map[string]int
	wrappers    strings.Builder
	// constArrays memoizes the shared global of each Const ArrayMake, so a
	// literal inside a loop is one global; arrayDefs collects the definitions.
	constArrays map[*mir.ArrayMake]string
	arrayDefs   []string
	// enumTables maps each enum family owner (a standalone closed enum or an
	// open root) to its emitted associated-data table.
	enumTables map[*types.Type]*mir.EnumTable
	// The name of the equality function emitted for each compared type
	// (internEqFun). eqDefs collects their definitions, appended after the
	// functions.
	eqFuns map[*types.Type]string
	eqDefs strings.Builder
}

// buildTypeNameToken renders a struct type name as an LLVM type token, quoting
// when the disambiguating @ makes that necessary.
func buildTypeNameToken(name string) string {
	if strings.ContainsRune(name, '@') {
		return "%\"" + name + "\""
	}
	return "%" + name
}

// buildTypeIR maps a semantic type onto its LLVM value type. Named struct and
// union types go through the disambiguated name map, arrays recurse for
// their element; everything else is structural.
func (g *IRGen) buildTypeIR(t *types.Type) string {
	switch k := t.Kind.(type) {
	case types.StructType, types.UnionType:
		name, ok := g.typeNames[t]
		if !ok {
			panic(base.Errorf("named type %s was not collected for emission", t))
		}
		return name
	case types.ArrayType:
		return fmt.Sprintf("[%d x %s]", k.Length(), g.buildTypeIR(k.Elem))
	}
	return buildValueTypeIR(t)
}

func (g *IRGen) writeLinef(format string, args ...any) {
	fmt.Fprintf(&g.sb, format+"\n", args...)
}

// internStrConst interns one string literal and returns the name of its {ptr, i64}
// global, which is layout-compatible with both %Str and []U8.
func (g *IRGen) internStrConst(value string) string {
	if name, ok := g.strs[value]; ok {
		return name
	}
	n := len(g.strs)
	data := fmt.Sprintf("@.str.%d.data", n)
	name := fmt.Sprintf("@.str.%d", n)
	def := fmt.Sprintf("%s = private unnamed_addr constant [%d x i8] c\"%s\"\n", data, len(value), escapeIR(value)) +
		fmt.Sprintf("%s = private unnamed_addr constant {ptr, i64} { ptr %s, i64 %d }\n", name, data, len(value))
	g.strs[value] = name
	g.strOrder = append(g.strOrder, def)
	return name
}

// genEnumTable emits one enum family's associated-data table as a constant
// global, one assoc-struct row per variant, indexed by genEnumRowPtr.
func (g *IRGen) genEnumTable(tbl *mir.EnumTable) {
	et := base.Cast[types.EnumType](tbl.Enum.Kind)
	assocIR := g.buildTypeIR(et.Assoc)
	if len(tbl.Rows) == 0 {
		g.writeLinef("@enum.%d = internal constant [0 x %s] zeroinitializer", tbl.Enum.ID, assocIR)
		return
	}
	assoc := base.Cast[types.StructType](et.Assoc.Kind)
	rows := make([]string, 0, len(tbl.Rows))
	for _, row := range tbl.Rows {
		fields := make([]string, 0, len(row.Fields))
		for i, field := range row.Fields {
			fields = append(fields, g.buildTypeIR(assoc.Fields[i].Type)+" "+g.buildConstIR(field))
		}
		rows = append(rows, fmt.Sprintf("%s { %s }", assocIR, strings.Join(fields, ", ")))
	}
	g.writeLinef("@enum.%d = internal constant [%d x %s] [ %s ]",
		tbl.Enum.ID, len(tbl.Rows), assocIR, strings.Join(rows, ", "))
}

// genExternDecls emits an LLVM declare for every extern Runtime fun, except
// symbols the program itself already provides: the appended runtime files
// declare or define some, and an `extern("name")` alias may name a Metall
// function compiled into this very module (arena.met reaches the wasm
// allocator that way). Re-declaring either collides.
//
// A narrow integer carries the C ABI's extension attribute here and at every
// call: a `U8` of 200 reaching an `int` parameter is 200 only if the caller
// zero-extends it, and the callee only reads the extension if its own
// declaration says so.
func (g *IRGen) genExternDecls(p *mir.Program) {
	provided := buildProvidedSymbols(g.buildRuntimeIR(p))
	for _, f := range p.Funs {
		provided[f.Name] = true
	}
	emitted := false
	for _, f := range p.Runtime {
		if !f.Extern || provided[f.Name] {
			continue
		}
		// A variadic function declares the parameters before its `...` and
		// leaves the rest to each call.
		fixed := f.Params
		if f.Variadic != nil {
			fixed = f.Params[:*f.Variadic]
		}
		params := make([]string, 0, len(fixed)+1)
		for _, param := range fixed {
			params = append(params, g.buildTypeIR(param.Type)+buildCABIExtAttr(param.Type))
		}
		if f.Variadic != nil {
			params = append(params, "...")
		}
		retIR := g.buildTypeIR(f.Return)
		retAttr := buildCABIExtAttr(f.Return)
		if isVoid(f.Return) || isNever(f.Return) {
			retIR, retAttr = "void", ""
		}
		g.writeLinef("declare%s %s @%s(%s)", retAttr, retIR, buildFunSym(f.Name), strings.Join(params, ", "))
		emitted = true
		// One declare names the symbol for every declaration of it. A call
		// writes the types of the declaration it reaches, not of this one.
		provided[f.Name] = true
	}
	if emitted {
		g.writeLinef("")
	}
}

// buildConstIR renders a constant MIR expression as an LLVM constant initializer
// body (the caller prefixes the type). Enum table rows and Const arrays are
// the only constant contexts; the checker restricted their values to these
// shapes.
func (g *IRGen) buildConstIR(e mir.Expr) string {
	switch e := e.(type) {
	case *mir.IntConst:
		return e.Value.String()
	case *mir.FloatConst:
		return buildLLVMFloatConst(e.Value, base.Cast[types.FloatType](e.Type().Kind).Bits)
	case *mir.BoolConst:
		if e.Value {
			return "true"
		}
		return "false"
	case *mir.StrConst:
		data := fmt.Sprintf("{ ptr %s.data, i64 %d }", g.internStrConst(e.Value), len(e.Value))
		if _, isSlice := e.Type().Kind.(types.SliceType); isSlice {
			return data // a b"..." byte string is the bare {ptr, i64}
		}
		return "{ {ptr, i64} " + data + " }" // %Str wraps the {ptr, i64}
	case *mir.StructMake:
		st := base.Cast[types.StructType](e.Type().Kind)
		if len(e.Fields) == 0 {
			return "zeroinitializer"
		}
		fields := make([]string, 0, len(e.Fields))
		for i, field := range e.Fields {
			fields = append(fields, g.buildTypeIR(st.Fields[i].Type)+" "+g.buildConstIR(field))
		}
		return "{ " + strings.Join(fields, ", ") + " }"
	case *mir.ArrayMake:
		elemIR := g.buildTypeIR(base.Cast[types.ArrayType](e.Type().Kind).Elem)
		elems := make([]string, 0, len(e.Elems))
		for _, el := range e.Elems {
			elems = append(elems, elemIR+" "+g.buildConstIR(el))
		}
		return "[ " + strings.Join(elems, ", ") + " ]"
	case *mir.UnionMake:
		// The union type is { i64 tag, padding, payload }, so the payload
		// value's bytes are re-read as words (little-endian, like every
		// supported target).
		k := base.Cast[types.UnionType](e.Type().Kind)
		wordIR, wordSize := g.buildUnionWordIR()
		buf := make([]byte, alignUp(g.measureUnionPayloadSize(k), 8))
		ptrs := map[int64]string{}
		if e.Value != nil {
			g.encodeConstBytes(e.Value, buf, 0, ptrs)
		}
		words := make([]string, int64(len(buf))/wordSize)
		for i := range words {
			at := int64(i) * wordSize
			if p, isPtr := ptrs[at]; isPtr {
				words[i] = fmt.Sprintf("%s ptrtoint (ptr %s to %s)", wordIR, p, wordIR)
				continue
			}
			// A word is a bit reinterpretation of the payload's bytes, so the
			// unsigned-to-signed conversion is the point.
			if wordSize == 4 {
				words[i] = fmt.Sprintf("i32 %d", int32(binary.LittleEndian.Uint32(buf[at:]))) //nolint:gosec
				continue
			}
			words[i] = fmt.Sprintf("i64 %d", int64(binary.LittleEndian.Uint64(buf[at:]))) //nolint:gosec
		}
		padIR := g.buildUnionPaddingIR(e.Type())
		if len(words) == 0 {
			return fmt.Sprintf("{ i64 %d, %s zeroinitializer, [0 x %s] zeroinitializer }", e.Tag, padIR, wordIR)
		}
		return fmt.Sprintf("{ i64 %d, %s zeroinitializer, [%d x %s] [ %s ] }",
			e.Tag, padIR, len(words), wordIR, strings.Join(words, ", "))
	default:
		panic(base.Errorf("cannot render %T as a constant", e))
	}
}

// encodeConstBytes writes a constant's store bytes at offset into buf, so a
// union payload can be re-read as words. A pointer (a string's data) cannot
// be spelled as bytes; it lands in ptrs under its byte offset instead, which
// is always a word boundary because a pointer-holding type is pointer-aligned
// and a word is one pointer wide.
func (g *IRGen) encodeConstBytes(e mir.Expr, buf []byte, offset int64, ptrs map[int64]string) {
	switch e := e.(type) {
	case *mir.IntConst:
		size := g.measureIRTypeSize(e.Type())
		// And with 2^(8*size)-1 yields the two's-complement store bits for
		// negative values too (big.Int bitwise ops act on infinite
		// two's complement).
		mask := new(big.Int).Lsh(big.NewInt(1), uint(8*size)) //nolint:gosec // size is 1..16
		mask.Sub(mask, big.NewInt(1))
		bigEndian := new(big.Int).And(e.Value, mask).FillBytes(make([]byte, size))
		for i, b := range bigEndian {
			buf[offset+size-1-int64(i)] = b
		}
	case *mir.BoolConst:
		if e.Value {
			buf[offset] = 1
		}
	case *mir.FloatConst:
		if base.Cast[types.FloatType](e.Type().Kind).Bits == 32 {
			binary.LittleEndian.PutUint32(buf[offset:], math.Float32bits(float32(e.Value)))
			return
		}
		binary.LittleEndian.PutUint64(buf[offset:], math.Float64bits(e.Value))
	case *mir.StrConst:
		// %Str and []U8 both lay out as {data ptr, i64 len}, the len padded
		// up to its own 8-byte alignment.
		ptrs[offset] = g.internStrConst(e.Value) + ".data"
		binary.LittleEndian.PutUint64(buf[offset+8:], uint64(len(e.Value)))
	case *mir.StructMake:
		st := base.Cast[types.StructType](e.Type().Kind)
		var fieldOffset int64
		for i, field := range e.Fields {
			fieldOffset = alignUp(fieldOffset, g.measureIRTypeAlign(st.Fields[i].Type))
			g.encodeConstBytes(field, buf, offset+fieldOffset, ptrs)
			fieldOffset += g.measureIRTypeSize(st.Fields[i].Type)
		}
	case *mir.UnionMake:
		binary.LittleEndian.PutUint64(buf[offset:], uint64(e.Tag)) //nolint:gosec // tags are variant indexes >= 0
		if e.Value != nil {
			g.encodeConstBytes(e.Value, buf, offset+g.measureIRTypeAlign(e.Type()), ptrs)
		}
	default:
		panic(base.Errorf("cannot encode %T into a constant union payload", e))
	}
}

// buildLLVMFloatConst renders a float constant as the 16-hex-digit IEEE-754 double
// bit pattern LLVM requires. For F32 the value is first rounded to single
// precision so the widened double pattern is exact for the `float` type.
func buildLLVMFloatConst(value float64, bits int) string {
	if bits == 32 {
		value = float64(float32(value))
	}
	return fmt.Sprintf("0x%016x", math.Float64bits(value))
}

func escapeIR(s string) string {
	var sb strings.Builder
	for _, b := range []byte(s) {
		if b >= 0x20 && b <= 0x7e && b != '"' && b != '\\' {
			sb.WriteByte(b)
			continue
		}
		fmt.Fprintf(&sb, "\\%02X", b)
	}
	return sb.String()
}

type loopLabels struct {
	head string
	end  string
}

type funGen struct {
	g      *IRGen
	fun    *mir.Fun
	sb     strings.Builder // body instructions
	entry  strings.Builder // entry-block allocas
	locals map[*mir.Local]string
	regN   int
	labelN int
	loops  []loopLabels
	// terminated is true right after an instruction that ended the current
	// basic block (br, ret); nothing may be emitted until the next label.
	terminated bool
	// errtrace is the tag-test chain that recognizes an Err in this
	// function's result, empty when the result cannot carry one.
	errtrace []errTraceLevel
}

func (f *funGen) text() string {
	var sb strings.Builder
	retIR := f.buildRetTypeIR()
	params := make([]string, 0, len(f.fun.Params)+1)
	rest := f.fun.Params
	if f.fun.Closure {
		// The env pointer leads even an sret slot: indirect calls pass the
		// ctx first for every fun value, wrapper or closure alike.
		params = append(params, fmt.Sprintf("ptr %%p%d", rest[0].Index))
		rest = rest[1:]
	}
	// main is the process entry point, whose only result is the exit code, so
	// even an aggregate-returning one (`fun main() !void`) has no sret slot:
	// genReturn renders its union as the exit code instead.
	if isAggregate(f.fun.Return) && !f.fun.Main {
		params = append(params, fmt.Sprintf("ptr sret(%s) %%out_ptr", f.g.buildTypeIR(f.fun.Return)))
	}
	for _, p := range rest {
		if isAggregate(p.Type) {
			params = append(params, fmt.Sprintf("ptr byval(%s) %%p%d", f.g.buildTypeIR(p.Type), p.Index))
			continue
		}
		params = append(params, fmt.Sprintf("%s %%p%d", f.g.buildTypeIR(p.Type), p.Index))
	}
	name := buildFunSym(f.fun.Name)
	if f.fun.Main {
		name = "main"
		retIR = "i32"
		if !f.g.opts.Target.IsWasm() {
			params = []string{"i32 %argc", "ptr %argv"}
		}
	}
	// arena_alloc's return is marked noalias (it is a bump allocator, so each
	// result is fresh and aliases no prior pointer). This lets LLVM's alias
	// analysis prove a List's backing store does not alias its header,
	// unblocking register promotion and vectorization of hot loops.
	// arena_realloc gets no such attribute: its in-place-extend path returns
	// its own input pointer, so a noalias return would be a false promise.
	// noinline keeps the promise reachable. LLVM carries a noalias *argument*
	// into an inlined body as scoped-noalias metadata, but a noalias return has
	// no such carrier and is simply lost, leaving the caller unable to tell the
	// fresh block from the memory it points at.
	attrs := ""
	if f.fun.Name == "runtime$arena.arena_alloc" {
		retIR = "noalias " + retIR
		attrs = " noinline"
	}
	// destroy_subs has a single call site, so LLVM would always inline it into
	// arena_destroy. That makes arena_destroy too big to be inlined itself, and
	// every arena without sub-arenas would pay for a call.
	if f.fun.Name == "runtime$arena.destroy_subs" {
		attrs = " noinline"
	}
	linkage := "internal "
	if f.fun.Main {
		linkage = ""
	}
	fmt.Fprintf(&sb, "\ndefine %s%s @%s(%s)%s {\n", linkage, retIR, name, strings.Join(params, ", "), attrs)
	sb.WriteString("entry:\n")
	sb.WriteString(f.entry.String())
	sb.WriteString(f.sb.String())
	sb.WriteString("}\n")
	return sb.String()
}

func (f *funGen) buildRetTypeIR() string {
	ir := f.g.buildTypeIR(f.fun.Return)
	if isVoid(f.fun.Return) || isNever(f.fun.Return) || isAggregate(f.fun.Return) {
		// Aggregate returns travel through the sret out-pointer, and the
		// signature must say `void` (not the `{}` of valueTypeIR) so call
		// sites, which emit `void`, match the callee's type; a mismatch
		// makes LLVM treat every call as signature-incompatible and refuse
		// to inline it.
		return "void"
	}
	return ir
}

func (f *funGen) writeLinef(format string, args ...any) {
	if f.terminated {
		panic(base.Errorf("emitting into a terminated block: "+format, args...))
	}
	fmt.Fprintf(&f.sb, "    "+format+"\n", args...)
}

// writeTerminatorf emits a block-ending instruction (br, ret, unreachable).
func (f *funGen) writeTerminatorf(format string, args ...any) {
	f.writeLinef(format, args...)
	f.terminated = true
}

func (f *funGen) writeLabel(l string) {
	fmt.Fprintf(&f.sb, "%s:\n", l)
	f.terminated = false
}

func (f *funGen) allocReg() string {
	f.regN++
	return fmt.Sprintf("%%r%d", f.regN)
}

func (f *funGen) newLabel(stem string) string {
	f.labelN++
	return fmt.Sprintf("%s.%d", stem, f.labelN)
}

// allocSlot emits an entry-block alloca and returns its register.
func (f *funGen) allocSlot(name string, irType string) string {
	reg := fmt.Sprintf("%%%s", name)
	fmt.Fprintf(&f.entry, "    %s = alloca %s\n", reg, irType)
	return reg
}

func (f *funGen) genFun() {
	byvalParam := map[*mir.Local]bool{}
	for _, p := range f.fun.Params {
		if isAggregate(p.Type) {
			// A byval parameter is already a pointer to the callee's own
			// copy, so it doubles as the local's slot.
			byvalParam[p] = true
			f.locals[p] = fmt.Sprintf("%%p%d", p.Index)
		}
	}
	for _, local := range f.fun.Locals {
		if byvalParam[local] {
			continue
		}
		f.locals[local] = f.allocSlot(
			fmt.Sprintf("l%d.%s", local.Index, sanitize(local.Name)),
			f.g.buildTypeIR(local.Type),
		)
	}
	for _, p := range f.fun.Params {
		if byvalParam[p] {
			continue
		}
		f.writeLinef("store %s %%p%d, ptr %s", f.g.buildTypeIR(p.Type), p.Index, f.locals[p])
	}
	if f.fun.Main {
		if !f.g.opts.Target.IsWasm() {
			f.writeLinef("call void @__os_args_init(i32 %%argc, ptr %%argv)")
		}
		f.writeLinef("call void @__ensure_init()")
	}
	result := f.genExpr(f.fun.Body)
	if f.terminated {
		return
	}
	f.recordErrTraceReturn(f.fun.Body, result, f.fun.TailReturn.Origin.Span, !f.fun.TailReturn.Propagates)
	f.genReturn(f.fun.Body.Type(), result)
}

// genExpr emits one expression and returns its value: an SSA register or
// constant for scalars, a pointer for aggregates, "" for void/never.
func (f *funGen) genExpr(e mir.Expr) string { //nolint:funlen // one case per node
	switch e := e.(type) {
	case *mir.Block:
		result := ""
		for _, inner := range e.Exprs {
			result = f.genExpr(inner)
			if f.terminated {
				// Everything after a diverging expression is unreachable.
				return ""
			}
		}
		return result
	case *mir.Store:
		value := f.genExpr(e.Value)
		f.store(value, f.genPlace(e.Place), e.Place.Type())
		return ""
	case *mir.Load:
		if isVoid(e.Type()) {
			// A void local (`let x = returns_void()`) holds nothing.
			return ""
		}
		addr := f.genPlace(e.Place)
		if isAggregate(e.Type()) {
			return addr
		}
		reg := f.allocReg()
		f.writeLinef("%s = load %s, ptr %s", reg, f.g.buildTypeIR(e.Type()), addr)
		return reg
	case *mir.AddrOf:
		return f.genPlace(e.Place)
	case *mir.StructMake:
		return f.genStructMake(e)
	case *mir.UnionMake:
		return f.genUnionMake(e)
	case *mir.ArrayMake:
		return f.genArrayMake(e)
	case *mir.ArrayFill:
		return f.genArrayFill(e)
	case *mir.EmptySliceMake:
		slot := f.allocSlot(f.newLabel("slice"), "{ptr, i64}")
		f.writeLinef("store {ptr, i64} zeroinitializer, ptr %s", slot)
		return slot
	case *mir.Len:
		return f.genLen(e)
	case *mir.SliceMake:
		return f.genSliceMake(e)
	case *mir.EnumData:
		return f.genEnumData(e)
	case *mir.EnumFromTag:
		return f.genEnumFromTag(e)
	case *mir.If:
		return f.genIf(e)
	case *mir.Switch:
		return f.genSwitch(e)
	case *mir.Loop:
		head := f.newLabel("loop")
		end := head + ".end"
		f.loops = append(f.loops, loopLabels{head, end})
		f.writeTerminatorf("br label %%%s", head)
		f.writeLabel(head)
		f.genExpr(e.Body)
		if !f.terminated {
			f.writeTerminatorf("br label %%%s", head)
		}
		f.writeLabel(end)
		if isNever(e.Type()) {
			f.writeTerminatorf("unreachable")
		}
		f.loops = f.loops[:len(f.loops)-1]
		return ""
	case *mir.Break:
		f.writeTerminatorf("br label %%%s", f.loops[len(f.loops)-1].end)
		return ""
	case *mir.Continue:
		f.writeTerminatorf("br label %%%s", f.loops[len(f.loops)-1].head)
		return ""
	case *mir.Return:
		value := f.genExpr(e.Value)
		f.recordErrTraceReturn(e.Value, value, e.Span(), !e.Propagates)
		f.genReturn(e.Value.Type(), value)
		return ""
	case *mir.Panic:
		f.genPanic(f.genExpr(e.Message), e.Span())
		return ""
	case *mir.ArenaCreate:
		return f.genArenaCreate()
	case *mir.ArenaDestroy:
		arena := f.genExpr(e.Arena)
		f.writeLinef("call i64 @runtime$arena.arena_destroy(ptr %s)", arena)
		return ""
	case *mir.ArenaSub:
		parent := f.genExpr(e.Arena)
		// The first page is taken out of the parent's page, so it is a quarter
		// of a stack page. It is a multiple of 16 bytes, like every allocation,
		// and the first 16 hold the pointer to the previous page.
		firstPageSize := max((f.g.opts.ArenaStackBufSize+63)/64*16, 32)
		reg := f.allocReg()
		f.writeLinef("%s = call ptr @runtime$arena.arena_sub(ptr %s, i64 %d, i64 %d)",
			reg, parent, firstPageSize, f.g.opts.ArenaPageMinSize)
		return reg
	case *mir.ArenaAlloc:
		return f.genArenaAlloc(e)
	case *mir.ArenaSliceNew:
		return f.genArenaSliceNew(e)
	case *mir.ArenaGrow:
		return f.genArenaGrow(e)
	case *mir.PtrToInt:
		value := f.genExpr(e.Value)
		reg := f.allocReg()
		f.writeLinef("%s = ptrtoint ptr %s to i64", reg, value)
		return reg
	case *mir.PtrNull:
		return "null"
	case *mir.PtrCast:
		// One IR representation for refs and raw pointers; only the semantic
		// type changed.
		return f.genExpr(e.Value)
	case *mir.PtrOffset:
		ptr := f.genExpr(e.Ptr)
		offset := f.genExpr(e.Offset)
		elemIR := f.g.buildTypeIR(base.Cast[types.PtrType](e.Type().Kind).Elem)
		reg := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i64 %s", reg, elemIR, ptr, offset)
		return reg
	case *mir.SlicePtr:
		slice := f.genExpr(e.Slice)
		field := f.allocReg()
		f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 0", field, slice)
		reg := f.allocReg()
		f.writeLinef("%s = load ptr, ptr %s", reg, field)
		return reg
	case *mir.PtrAsSlice:
		ptr := f.genExpr(e.Ptr)
		length := f.genExpr(e.Len)
		slot := f.allocSlot(f.newLabel("slice"), "{ptr, i64}")
		dataField := f.allocReg()
		f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 0", dataField, slot)
		f.writeLinef("store ptr %s, ptr %s", ptr, dataField)
		lenField := f.allocReg()
		f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 1", lenField, slot)
		f.writeLinef("store i64 %s, ptr %s", length, lenField)
		return slot
	case *mir.TypeLayout:
		if e.Align {
			return fmt.Sprintf("%d", f.g.measureIRTypeAlign(e.Of))
		}
		return fmt.Sprintf("%d", f.g.measureIRTypeSize(e.Of))
	case *mir.Asm:
		return f.genAsm(e)
	case *mir.Call:
		return f.genCall(e)
	case *mir.CallIndirect:
		return f.genCallIndirect(e)
	case *mir.FunValue:
		return f.genFunValue(e)
	case *mir.ClosureMake:
		return f.genClosureMake(e)
	case *mir.IntConst:
		return e.Value.String()
	case *mir.FloatConst:
		return buildLLVMFloatConst(e.Value, base.Cast[types.FloatType](e.Type().Kind).Bits)
	case *mir.BoolConst:
		if e.Value {
			return "true"
		}
		return "false"
	case *mir.StrConst:
		return f.g.internStrConst(e.Value)
	case *mir.Binary:
		return f.genBinary(e)
	case *mir.Unary:
		return f.genUnary(e)
	default:
		panic(base.Errorf("irgen does not support %T yet", e))
	}
}

// genPlace emits the address computation of a place and returns the address
// register.
func (f *funGen) genPlace(p mir.Place) string {
	switch p := p.(type) {
	case *mir.LocalPlace:
		return f.locals[p.Local]
	case *mir.GlobalPlace:
		return "@" + buildFunSym(p.Global.Name)
	case *mir.FieldPlace:
		addr := f.genPlace(p.Base)
		reg := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 %d", reg, f.g.buildTypeIR(p.Base.Type()), addr, p.Field)
		return reg
	case *mir.DerefPlace:
		// A scalar load of the ref value produces the address.
		addr := f.genExpr(p.Ptr)
		f.genAlignmentCheck(p, addr)
		return addr
	case *mir.IndexPlace:
		return f.genIndexPlace(p)
	default:
		panic(base.Errorf("irgen does not support place %T yet", p))
	}
}

// genIndexPlace computes an element address: directly into array storage,
// or through the slice header the base place holds. The bounds check the
// node's semantics prescribe compares unsigned, so a negative index panics
// like an overlong one.
func (f *funGen) genIndexPlace(p *mir.IndexPlace) string {
	baseAddr := f.genPlace(p.Base)
	idx := f.genExpr(p.Index)
	var lenIR, dataPtr, elemIR string
	switch k := p.Base.Type().Kind.(type) {
	case types.ArrayType:
		lenIR = fmt.Sprintf("%d", k.Length())
		dataPtr = baseAddr // &arr is &arr[0]
		elemIR = f.g.buildTypeIR(k.Elem)
	case types.SliceType:
		dataPtr = f.allocReg()
		f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 0", dataPtr+"_field", baseAddr)
		f.writeLinef("%s = load ptr, ptr %s", dataPtr, dataPtr+"_field")
		lenIR = f.allocReg()
		f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 1", lenIR+"_field", baseAddr)
		f.writeLinef("%s = load i64, ptr %s", lenIR, lenIR+"_field")
		elemIR = f.g.buildTypeIR(k.Elem)
	default:
		panic(base.Errorf("index into %s reached irgen", p.Base.Type()))
	}
	if !p.Unchecked {
		oob := f.allocReg()
		f.writeLinef("%s = icmp uge i64 %s, %s", oob, idx, lenIR)
		f.genPanicIf(oob, "@str_index_out_of_bounds", p.Origin().Span)
	}
	elemPtr := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i64 %s", elemPtr, elemIR, dataPtr, idx)
	return elemPtr
}

// genUnionMake fills a fresh union slot: the tag at field 0, the variant
// value stored through the payload pointer at field 2 (opaque pointers make
// the payload's [N x i64] type irrelevant to the store). The value is the
// slot pointer, following the aggregates-as-pointers convention.
func (f *funGen) genUnionMake(e *mir.UnionMake) string {
	value := f.genExpr(e.Value)
	ir := f.g.buildTypeIR(e.Type())
	slot := f.allocSlot(f.newLabel("union"), ir)
	tagPtr := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 0", tagPtr, ir, slot)
	f.writeLinef("store i64 %d, ptr %s", e.Tag, tagPtr)
	payloadPtr := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 2", payloadPtr, ir, slot)
	f.store(value, payloadPtr, e.Value.Type())
	return slot
}

// genArrayMake fills an entry slot element by element; the value is the
// slot pointer, following the aggregates-as-pointers convention. A Const
// array is one shared immutable global instead (memoized per node), whose
// rows render as constant initializers; per the node's contract nothing
// ever writes it, and stores out of it copy.
func (f *funGen) genArrayMake(e *mir.ArrayMake) string {
	ir := f.g.buildTypeIR(e.Type())
	if e.Const {
		if name, ok := f.g.constArrays[e]; ok {
			return name
		}
		name := fmt.Sprintf("@.arr.%d", len(f.g.constArrays))
		f.g.constArrays[e] = name
		f.g.arrayDefs = append(f.g.arrayDefs,
			fmt.Sprintf("%s = private unnamed_addr constant %s %s\n", name, ir, f.g.buildConstIR(e)))
		return name
	}
	slot := f.allocSlot(f.newLabel("array"), ir)
	elemT := base.Cast[types.ArrayType](e.Type().Kind).Elem
	for i, el := range e.Elems {
		value := f.genExpr(el)
		reg := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i64 0, i64 %d", reg, ir, slot, i)
		f.store(value, reg, elemT)
	}
	return slot
}

// genAsm emits inline assembly. Each value has a register of its own that is
// an output and also the input at the same number:
//
//	%5 = call {i64, i64} asm sideeffect alignstack "...", "=&r,=&r,0,1,~{x9},..."(i64 %3, i64 %4)
//
// alignstack is what lets the code push to the stack. Without it, LLVM can
// keep local variables below the stack pointer on x86_64.
func (f *funGen) genAsm(e *mir.Asm) string {
	ir := f.g.buildTypeIR(e.Type())
	count := int(base.Cast[types.ArrayType](e.Type().Kind).Length())
	values := f.genExpr(e.Values)
	args := make([]string, 0, count)
	inputs := make([]string, 0, count)
	resultTypes := make([]string, 0, count)
	constraints := make([]string, 0, 2*count+len(e.Scratch)+4)
	// In the text of LLVM, `$` starts an operand.
	code := strings.ReplaceAll(e.Code, "$", "$$")
	for i := range count {
		ptr := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i64 0, i64 %d", ptr, ir, values, i)
		reg := f.allocReg()
		f.writeLinef("%s = load i64, ptr %s", reg, ptr)
		args = append(args, "i64 "+reg)
		constraints = append(constraints, "=&r")
		inputs = append(inputs, strconv.Itoa(i))
		resultTypes = append(resultTypes, "i64")
		code = strings.ReplaceAll(code, fmt.Sprintf("{%d}", i), fmt.Sprintf("${%d}", i))
	}
	constraints = append(constraints, inputs...)
	for _, name := range e.Scratch {
		constraints = append(constraints, "~{"+name+"}")
	}
	constraints = append(constraints, "~{memory}")
	dialect := ""
	if strings.HasPrefix(f.g.opts.Triple, "x86_64") {
		dialect = "inteldialect "
		constraints = append(constraints, "~{dirflag}", "~{fpsr}", "~{flags}")
	} else {
		constraints = append(constraints, "~{cc}")
	}
	call := fmt.Sprintf("asm sideeffect alignstack %s\"%s\", \"%s\"(%s)",
		dialect, escapeIR(code), strings.Join(constraints, ","), strings.Join(args, ", "))

	slot := f.allocSlot(f.newLabel("asm"), ir)
	switch count {
	case 0:
		f.writeLinef("call void %s", call)
	case 1:
		result := f.allocReg()
		f.writeLinef("%s = call i64 %s", result, call)
		f.writeLinef("store i64 %s, ptr %s", result, slot)
	default:
		resultIR := "{" + strings.Join(resultTypes, ", ") + "}"
		result := f.allocReg()
		f.writeLinef("%s = call %s %s", result, resultIR, call)
		for i := range count {
			value := f.allocReg()
			f.writeLinef("%s = extractvalue %s %s, %d", value, resultIR, result, i)
			ptr := f.allocReg()
			f.writeLinef("%s = getelementptr %s, ptr %s, i64 0, i64 %d", ptr, ir, slot, i)
			f.writeLinef("store i64 %s, ptr %s", value, ptr)
		}
	}
	return slot
}

// genArrayFill allocates the array slot and, unless the value is nil (the
// unsafe uninit form), evaluates the fill value once and copies it into
// every slot with a counting loop.
func (f *funGen) genArrayFill(e *mir.ArrayFill) string {
	ir := f.g.buildTypeIR(e.Type())
	slot := f.allocSlot(f.newLabel("array"), ir)
	if e.Value == nil {
		return slot
	}
	value := f.genExpr(e.Value)
	elemT := base.Cast[types.ArrayType](e.Type().Kind).Elem
	idx := f.allocSlot(f.newLabel("fillidx"), "i64")
	f.writeLinef("store i64 0, ptr %s", idx)
	stem := f.newLabel("fill")
	f.writeTerminatorf("br label %%%s", stem)
	f.writeLabel(stem)
	i := f.allocReg()
	f.writeLinef("%s = load i64, ptr %s", i, idx)
	more := f.allocReg()
	f.writeLinef("%s = icmp slt i64 %s, %d", more, i, e.Len)
	f.writeTerminatorf("br i1 %s, label %%%s.body, label %%%s.end", more, stem, stem)
	f.writeLabel(stem + ".body")
	elemPtr := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i64 0, i64 %s", elemPtr, ir, slot, i)
	f.store(value, elemPtr, elemT)
	next := f.allocReg()
	f.writeLinef("%s = add i64 %s, 1", next, i)
	f.writeLinef("store i64 %s, ptr %s", next, idx)
	f.writeTerminatorf("br label %%%s", stem)
	f.writeLabel(stem + ".end")
	return slot
}

// genLen evaluates the array or slice value (for its effects) and yields
// its length: the array type's static Len, or the slice header's.
func (f *funGen) genLen(e *mir.Len) string {
	value := f.genExpr(e.Value)
	switch k := e.Value.Type().Kind.(type) {
	case types.ArrayType:
		return fmt.Sprintf("%d", k.Length())
	case types.SliceType:
		reg := f.allocReg()
		f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 1", reg+"_field", value)
		f.writeLinef("%s = load i64, ptr %s", reg, reg+"_field")
		return reg
	default:
		panic(base.Errorf("len of %s reached irgen", e.Value.Type()))
	}
}

// genSliceMake builds the subslice header {data + Lo, Hi - Lo} after the
// bounds check the node's semantics prescribe (unsigned comparisons, so a
// negative bound panics like an overlong one).
func (f *funGen) genSliceMake(e *mir.SliceMake) string {
	baseValue := f.genExpr(e.Base)
	lo := f.genExpr(e.Lo)
	hi := f.genExpr(e.Hi)
	var lenIR, dataPtr string
	switch k := e.Base.Type().Kind.(type) {
	case types.ArrayType:
		lenIR = fmt.Sprintf("%d", k.Length())
		dataPtr = baseValue // &arr is &arr[0]
	case types.SliceType:
		dataPtr = f.allocReg()
		f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 0", dataPtr+"_field", baseValue)
		f.writeLinef("%s = load ptr, ptr %s", dataPtr, dataPtr+"_field")
		lenIR = f.allocReg()
		f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 1", lenIR+"_field", baseValue)
		f.writeLinef("%s = load i64, ptr %s", lenIR, lenIR+"_field")
	default:
		panic(base.Errorf("subslice of %s reached irgen", e.Base.Type()))
	}
	loGtHi := f.allocReg()
	f.writeLinef("%s = icmp ugt i64 %s, %s", loGtHi, lo, hi)
	hiGtLen := f.allocReg()
	f.writeLinef("%s = icmp ugt i64 %s, %s", hiGtLen, hi, lenIR)
	oob := f.allocReg()
	f.writeLinef("%s = or i1 %s, %s", oob, loGtHi, hiGtLen)
	f.genPanicIf(oob, "@str_slice_out_of_bounds", e.Origin().Span)
	elemIR := f.g.buildTypeIR(base.Cast[types.SliceType](e.Type().Kind).Elem)
	data := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i64 %s", data, elemIR, dataPtr, lo)
	length := f.allocReg()
	f.writeLinef("%s = sub i64 %s, %s", length, hi, lo)
	slot := f.allocSlot(f.newLabel("slice"), "{ptr, i64}")
	ptrField := f.allocReg()
	f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 0", ptrField, slot)
	f.writeLinef("store ptr %s, ptr %s", data, ptrField)
	lenField := f.allocReg()
	f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 1", lenField, slot)
	f.writeLinef("store i64 %s, ptr %s", length, lenField)
	return slot
}

// genAlignmentCheck panics when a raw pointer's address does not meet the
// pointee's alignment.
//
// The hardware faults or reads garbage on such an access, and a raw pointer
// is the one address the program computed itself, so it is the one that can
// be wrong. A reference always points at storage the compiler laid out.
func (f *funGen) genAlignmentCheck(p *mir.DerefPlace, addr string) {
	if !f.g.opts.AlignmentCheck {
		return
	}
	if _, isRaw := p.Ptr.Type().Kind.(types.PtrType); !isRaw {
		return
	}
	align := f.g.measureIRTypeAlign(p.Type())
	if align <= 1 {
		return
	}
	asInt := f.allocReg()
	f.writeLinef("%s = ptrtoint ptr %s to i64", asInt, addr)
	rest := f.allocReg()
	f.writeLinef("%s = and i64 %s, %d", rest, asInt, align-1)
	misaligned := f.allocReg()
	f.writeLinef("%s = icmp ne i64 %s, 0", misaligned, rest)
	f.genPanicIf(misaligned, "@str_misaligned_pointer", p.Span())
}

// genPanicIf branches to a fresh panic block when cond is true; execution
// continues when it is false. msgGlobal names one of the %Str constants
// builtins.ll defines (@str_index_out_of_bounds, ...).
func (f *funGen) genPanicIf(cond string, msgGlobal string, span base.Span) {
	stem := f.newLabel("panic")
	f.writeTerminatorf("br i1 %s, label %%%s, label %%%s.ok", cond, stem, stem)
	f.writeLabel(stem)
	f.genPanic(msgGlobal, span)
	f.writeLabel(stem + ".ok")
}

// genPanic emits the aborting @panic call, the one emission path for gen's
// own checks and surface panic calls. The runtime prints "<loc>: <msg>" and
// aborts. msg is a pointer to the %Str message and loc renders from the
// offending node's source span.
func (f *funGen) genPanic(msg string, span base.Span) {
	loc := f.g.internStrConst(span.String())
	f.writeLinef("call void @panic(ptr %s, ptr %s)", msg, loc)
	f.writeTerminatorf("unreachable")
}

// genStructMake fills an entry slot field by field; the value is the slot
// pointer, following the aggregates-as-pointers convention.
func (f *funGen) genStructMake(e *mir.StructMake) string {
	slot := f.allocSlot(f.newLabel("struct"), f.g.buildTypeIR(e.Type()))
	f.genStructMakeInto(e, slot)
	return slot
}

// genStructMakeInto evaluates a StructMake's fields straight into the struct
// storage at ptr (a fresh slot, or an arena allocation).
func (f *funGen) genStructMakeInto(e *mir.StructMake, ptr string) {
	ir := f.g.buildTypeIR(e.Type())
	st := base.Cast[types.StructType](e.Type().Kind)
	for i, field := range e.Fields {
		value := f.genExpr(field)
		reg := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 %d", reg, ir, ptr, i)
		f.store(value, reg, st.Fields[i].Type)
	}
}

// genArenaCreate emits a fresh arena: the runtime's ArenaAllocator header and
// the first page's buffer both live on the stack, and arena_create wires them
// up. The value is the header pointer. The allocas are entry-block slots, so
// an arena constructed inside a loop reuses its storage: arena_create resets
// the header and the matching ArenaDestroy already freed the previous
// iteration's overflow pages.
func (f *funGen) genArenaCreate() string {
	// The ArenaAllocator struct layout, hard coded; see lib/runtime/arena.met.
	header := f.allocSlot(f.newLabel("arena"), "{ptr, ptr, ptr, ptr, i64, i64, i1, ptr, ptr}") //nolint:dupword
	// Declared as i128 words rather than bytes so the buffer gets the 16-byte
	// alignment the arena gives every allocation, the first page's included.
	words := (f.g.opts.ArenaStackBufSize + 15) / 16
	bufSize := words * 16
	buf := f.allocSlot(f.newLabel("arenabuf"), fmt.Sprintf("[%d x i128]", words))
	debug := 0
	if f.g.opts.ArenaDebug {
		debug = 1
	}
	f.writeLinef("call void @runtime$arena.arena_create(ptr %s, ptr %s, i64 %d, i64 %d, i64 %d, i1 %d)",
		header, buf, bufSize, f.g.opts.ArenaPageMinSize, f.g.opts.ArenaPageMaxSize, debug)
	return header
}

// genArenaAlloc allocates sizeof(value) bytes and stores the value into
// them; the result is the allocation pointer (the `&mut T`). A StructMake
// value constructs its fields directly into the allocation instead of
// filling a stack slot first.
func (f *funGen) genArenaAlloc(e *mir.ArenaAlloc) string {
	arena := f.genExpr(e.Arena)
	size := f.g.measureIRTypeSize(e.Value.Type())
	reg := f.allocReg()
	f.writeLinef("%s = call ptr @runtime$arena.arena_alloc(ptr %s, i64 %d)", reg, arena, size)
	if sm, isStructMake := e.Value.(*mir.StructMake); isStructMake {
		f.genStructMakeInto(sm, reg)
		return reg
	}
	value := f.genExpr(e.Value)
	f.store(value, reg, e.Value.Type())
	return reg
}

// genArenaSliceNew allocates Len elements and yields the {ptr, i64} header
// over them, filling every element with the default unless the node is the
// uninit form.
func (f *funGen) genArenaSliceNew(e *mir.ArenaSliceNew) string {
	arena := f.genExpr(e.Arena)
	length := f.genExpr(e.Len)
	elemT := base.Cast[types.SliceType](e.Type().Kind).Elem
	elemSize := f.g.measureIRTypeSize(elemT)
	f.genSliceLenCheck(length, elemSize, e.Span())
	size := f.allocReg()
	f.writeLinef("%s = mul i64 %d, %s", size, elemSize, length)
	data := f.allocReg()
	f.writeLinef("%s = call ptr @runtime$arena.arena_alloc(ptr %s, i64 %s)", data, arena, size)
	if e.Default != nil {
		value := f.genExpr(e.Default)
		f.genFillElems(data, elemT, value, length)
	}
	return f.genSliceHeader(data, length)
}

// genArenaGrow grows a slice to NewLen elements through arena_realloc and
// yields the new {ptr, i64} header, filling the new tail [old_len..NewLen)
// with the default unless the node is the uninit form.
func (f *funGen) genArenaGrow(e *mir.ArenaGrow) string {
	arena := f.genExpr(e.Arena)
	slice := f.genExpr(e.Slice)
	elemT := base.Cast[types.SliceType](e.Type().Kind).Elem
	elemSize := f.g.measureIRTypeSize(elemT)
	oldPtr := f.allocReg()
	f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 0", oldPtr+"_field", slice)
	f.writeLinef("%s = load ptr, ptr %s", oldPtr, oldPtr+"_field")
	oldLen := f.allocReg()
	f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 1", oldLen+"_field", slice)
	f.writeLinef("%s = load i64, ptr %s", oldLen, oldLen+"_field")
	newLen := f.genExpr(e.NewLen)
	f.genSliceLenCheck(newLen, elemSize, e.Span())
	data := oldPtr
	// Elements without a size need no memory, however many there are.
	// arena_realloc panics if the size in bytes does not grow.
	if elemSize > 0 {
		oldSize := f.allocReg()
		f.writeLinef("%s = mul i64 %d, %s", oldSize, elemSize, oldLen)
		newSize := f.allocReg()
		f.writeLinef("%s = mul i64 %d, %s", newSize, elemSize, newLen)
		data = f.allocReg()
		f.writeLinef("%s = call ptr @runtime$arena.arena_realloc(ptr %s, ptr %s, i64 %s, i64 %s)",
			data, arena, oldPtr, oldSize, newSize)
	}
	if e.Default != nil {
		value := f.genExpr(e.Default)
		fillStart := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i64 %s", fillStart, f.g.buildTypeIR(elemT), data, oldLen)
		fillCount := f.allocReg()
		f.writeLinef("%s = sub i64 %s, %s", fillCount, newLen, oldLen)
		f.genFillElems(fillStart, elemT, value, fillCount)
	}
	return f.genSliceHeader(data, newLen)
}

// Emit a panic for a `length` that is negative or that needs more bytes than fit
// into an `Int`.
//
// Every bounds check trusts the length of a slice. So this check stays on at
// every opt level.
func (f *funGen) genSliceLenCheck(length string, elemSize int64, span base.Span) {
	outOfRange := f.allocReg()
	// The comparison is unsigned, so a negative length is a very large one.
	f.writeLinef("%s = icmp ugt i64 %s, %d", outOfRange, length, math.MaxInt64/max(elemSize, 1))
	f.genPanicIf(outOfRange, "@str_slice_length_out_of_range", span)
}

// genFillElems copies value into count consecutive elements starting at
// ptr, with a counting loop (count is a runtime i64).
func (f *funGen) genFillElems(ptr string, elemT *types.Type, value string, count string) {
	elemIR := f.g.buildTypeIR(elemT)
	idx := f.allocSlot(f.newLabel("fillidx"), "i64")
	f.writeLinef("store i64 0, ptr %s", idx)
	stem := f.newLabel("fill")
	f.writeTerminatorf("br label %%%s", stem)
	f.writeLabel(stem)
	i := f.allocReg()
	f.writeLinef("%s = load i64, ptr %s", i, idx)
	more := f.allocReg()
	f.writeLinef("%s = icmp slt i64 %s, %s", more, i, count)
	f.writeTerminatorf("br i1 %s, label %%%s.body, label %%%s.end", more, stem, stem)
	f.writeLabel(stem + ".body")
	elemPtr := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i64 %s", elemPtr, elemIR, ptr, i)
	f.store(value, elemPtr, elemT)
	next := f.allocReg()
	f.writeLinef("%s = add i64 %s, 1", next, i)
	f.writeLinef("store i64 %s, ptr %s", next, idx)
	f.writeTerminatorf("br label %%%s", stem)
	f.writeLabel(stem + ".end")
}

// genSliceHeader builds a {ptr, i64} slot from a data pointer and a length.
func (f *funGen) genSliceHeader(data string, length string) string {
	slot := f.allocSlot(f.newLabel("slice"), "{ptr, i64}")
	ptrField := f.allocReg()
	f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 0", ptrField, slot)
	f.writeLinef("store ptr %s, ptr %s", data, ptrField)
	lenField := f.allocReg()
	f.writeLinef("%s = getelementptr {ptr, i64}, ptr %s, i32 0, i32 1", lenField, slot)
	f.writeLinef("store i64 %s, ptr %s", length, lenField)
	return slot
}

func (f *funGen) store(value string, ptr string, t *types.Type) {
	if isVoid(t) || isNever(t) {
		return
	}
	ir := f.g.buildTypeIR(t)
	if isAggregate(t) {
		// Aggregates travel as pointers, so copy by value through a
		// load/store of the whole value, or memcpy past the threshold: a
		// first-class load/store of, say, a [1024 x %Cell] makes the LLVM
		// passes decompose the copy element-wise and never finish.
		if size := f.g.measureIRTypeSize(t); size > aggregateMemcpyThreshold {
			f.writeLinef("call void @llvm.memcpy.p0.p0.i64(ptr %s, ptr %s, i64 %d, i1 false)", ptr, value, size)
			return
		}
		tmp := f.allocReg()
		f.writeLinef("%s = load %s, ptr %s", tmp, ir, value)
		f.writeLinef("store %s %s, ptr %s", ir, tmp, ptr)
		return
	}
	f.writeLinef("store %s %s, ptr %s", ir, value, ptr)
}

const aggregateMemcpyThreshold = 128

func (f *funGen) genReturn(t *types.Type, value string) {
	switch {
	case f.fun.Main:
		if _, isUnion := f.fun.Return.Kind.(types.UnionType); isUnion {
			f.genMainResultCheck(value)
			return
		}
		f.writeTerminatorf("ret i32 0")
	case isNever(t) && !isVoid(f.fun.Return) && !isNever(f.fun.Return):
		// The value diverged, so control never arrives here to return it,
		// and the function's own result type has nothing to say about it.
		f.writeTerminatorf("unreachable")
	case isVoid(f.fun.Return) || isNever(f.fun.Return) || isVoid(t) || isNever(t):
		f.writeTerminatorf("ret void")
	case isAggregate(f.fun.Return):
		// An aggregate result is copied through the sret out-pointer and the
		// return itself is void.
		f.store(value, "%out_ptr", f.fun.Return)
		f.writeTerminatorf("ret void")
	default:
		f.writeTerminatorf("ret %s %s", f.g.buildTypeIR(f.fun.Return), value)
	}
}

// genMainResultCheck renders a union-returning main's result (`!void`) as
// the process exit code: the tag-0 variant (void, the success slot) exits 0,
// anything else is an error, prints "failed: <debug_name>" to stderr, and
// exits 1. The debug_name resolves through the error enum family's
// associated-data table like any EnumData read. value is the returned
// union's address.
func (f *funGen) genMainResultCheck(value string) {
	union := base.Cast[types.UnionType](f.fun.Return.Kind)
	unionIR := f.g.buildTypeIR(f.fun.Return)
	tagPtr := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 0", tagPtr, unionIR, value)
	tag := f.allocReg()
	f.writeLinef("%s = load i64, ptr %s", tag, tagPtr)
	isErr := f.allocReg()
	f.writeLinef("%s = icmp ne i64 %s, 0", isErr, tag)
	stem := f.newLabel("main_err")
	f.writeTerminatorf("br i1 %s, label %%%s, label %%%s.ok", isErr, stem, stem)
	f.writeLabel(stem)
	var errType *types.Type
	for _, v := range union.Variants {
		if _, isEnum := v.Kind.(types.EnumType); isEnum {
			errType = v
			break
		}
	}
	// An empty error family means no error value can be constructed: the
	// branch is dead but must stay valid IR, so exit non-zero without a name.
	if errType != nil && f.countEnumFamilyRows(errType) > 0 {
		et := base.Cast[types.EnumType](errType.Kind)
		payloadPtr := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 2", payloadPtr, unionIR, value)
		discr := f.allocReg()
		f.writeLinef("%s = load %s, ptr %s", discr, f.g.buildTypeIR(errType), payloadPtr)
		rowPtr := f.genEnumRowPtr(discr, errType)
		assoc := base.Cast[types.StructType](et.Assoc.Kind)
		namePtr := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 %d",
			namePtr, f.g.buildTypeIR(et.Assoc), rowPtr, findFieldIndex(assoc, "debug_name"))
		f.writeLinef("call void @__main_print_failed(ptr %s)", namePtr)
	}
	f.emitErrTraceMainDump()
	f.writeTerminatorf("ret i32 1")
	f.writeLabel(stem + ".ok")
	f.writeTerminatorf("ret i32 0")
}

// countEnumFamilyRows is the row count of an enum's family table, 0 when the
// family never got a table (nothing declared a variant).
func (f *funGen) countEnumFamilyRows(enumType *types.Type) int {
	et := base.Cast[types.EnumType](enumType.Kind)
	family := enumType
	if et.Root != nil {
		family = et.Root
	}
	tbl, ok := f.g.enumTables[family]
	if !ok {
		return 0
	}
	return len(tbl.Rows)
}

// findFieldIndex locates a struct field by name; the caller guarantees it exists.
func findFieldIndex(st types.StructType, name string) int {
	for i, field := range st.Fields {
		if field.Name == name {
			return i
		}
	}
	panic(base.Errorf("no field %s on %s", name, st.Name))
}

// genIf branches and, for a value-yielding if, merges the branch values
// through a stack slot (simpler than phi nodes and free after mem2reg).
func (f *funGen) genIf(e *mir.If) string {
	t := e.Type()
	hasValue := !isVoid(t) && !isNever(t)
	slot := ""
	if hasValue {
		slot = f.allocSlot(f.newLabel("ifval"), f.g.buildTypeIR(t))
	}
	thenLabel := f.newLabel("if")
	elseLabel := thenLabel + ".else"
	endLabel := thenLabel + ".end"
	cond := f.genExpr(e.Cond)
	falseTarget := endLabel
	if e.Else != nil {
		falseTarget = elseLabel
	}
	f.writeTerminatorf("br i1 %s, label %%%s, label %%%s", cond, thenLabel, falseTarget)
	f.writeLabel(thenLabel)
	thenValue := f.genExpr(e.Then)
	if !f.terminated {
		if hasValue {
			f.store(thenValue, slot, t)
		}
		f.writeTerminatorf("br label %%%s", endLabel)
	}
	if e.Else != nil {
		f.writeLabel(elseLabel)
		elseValue := f.genExpr(e.Else)
		if !f.terminated {
			if hasValue {
				f.store(elseValue, slot, t)
			}
			f.writeTerminatorf("br label %%%s", endLabel)
		}
	}
	f.writeLabel(endLabel)
	if isNever(t) {
		// Both branches diverged; the merge block is unreachable.
		f.writeTerminatorf("unreachable")
		return ""
	}
	if !hasValue {
		return ""
	}
	if isAggregate(t) {
		return slot
	}
	reg := f.allocReg()
	f.writeLinef("%s = load %s, ptr %s", reg, f.g.buildTypeIR(t), slot)
	return reg
}

// Emit a Switch as an LLVM `switch` on what the subject dispatches on.
//
// For a union, load the tag (GEP 0) and `switch i64`. For an enum, an integer
// or a Bool, the scalar subject value itself switches, with the variants'
// discriminants or the listed values as case values (loaded through the
// pointer for a reference subject). A case with several tags is several
// switch targets to one label. Then run the case's candidates: a binding
// initializes before the guard, a false guard branches to the next
// candidate's label, past the last one to else, and with no else the default
// target is `unreachable`. Values merge through a slot like genIf; diverging
// bodies store nothing.
func (f *funGen) genSwitch(e *mir.Switch) string { //nolint:funlen // linear emission
	subj := f.genExpr(e.Subject)
	ut := e.Subject.Type()
	byRef := false
	if ref, isRef := ut.Kind.(types.RefType); isRef {
		ut = ref.Elem
		byRef = true
	}
	// A union dispatches on the tag it stores. Everything else is a scalar
	// that dispatches on its own value: an enum, an integer or a Bool.
	_, isUnion := ut.Kind.(types.UnionType)
	var tag, tagIR, payloadPtr string
	if !isUnion {
		tagIR = f.g.buildTypeIR(ut)
		tag = subj
		if byRef {
			tag = f.allocReg()
			f.writeLinef("%s = load %s, ptr %s", tag, tagIR, subj)
		}
	} else {
		unionIR := f.g.buildTypeIR(ut)
		tagIR = "i64"
		tagPtr := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 0", tagPtr, unionIR, subj)
		tag = f.allocReg()
		f.writeLinef("%s = load i64, ptr %s", tag, tagPtr)
		payloadPtr = f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 2", payloadPtr, unionIR, subj)
	}

	t := e.Type()
	hasValue := !isVoid(t) && !isNever(t)
	slot := ""
	if hasValue {
		slot = f.allocSlot(f.newLabel("matchval"), f.g.buildTypeIR(t))
	}
	stem := f.newLabel("match")
	endLabel := stem + ".end"
	missLabel := stem + ".else" // the else body, or `unreachable` without one
	labels := make([][]string, len(e.Cases))
	var sw strings.Builder
	fmt.Fprintf(&sw, "switch %s %s, label %%%s [", tagIR, tag, missLabel)
	for i, c := range e.Cases {
		labels[i] = make([]string, len(c.Candidates))
		for j := range c.Candidates {
			labels[i][j] = fmt.Sprintf("%s.case%d.%d", stem, i, j)
		}
		for _, caseTag := range c.Tags {
			fmt.Fprintf(&sw, " %s %d, label %%%s", tagIR, caseTag, labels[i][0])
		}
	}
	sw.WriteString(" ]")
	f.writeTerminatorf("%s", sw.String())

	for i, c := range e.Cases {
		for j, cand := range c.Candidates {
			f.writeLabel(labels[i][j])
			// A candidate that does not accept the subject falls through to
			// the next one for the same tags, and past the last one to else.
			next := missLabel
			if j+1 < len(c.Candidates) {
				next = labels[i][j+1]
			}
			if cand.Discr != nil {
				f.genSwitchDiscr(cand.Discr, payloadPtr, labels[i][j]+".discr", next)
			}
			if !isUnion {
				f.genEnumSwitchBinding(cand.Binding, tag, tagIR, subj, cand.BindRef)
			} else {
				addr := payloadPtr
				if cand.BindSubject {
					addr = subj
				}
				f.genSwitchBinding(cand.Binding, addr, cand.BindRef)
			}
			if cand.Guard != nil {
				guard := f.genExpr(cand.Guard)
				bodyLabel := labels[i][j] + ".body"
				f.writeTerminatorf("br i1 %s, label %%%s, label %%%s", guard, bodyLabel, next)
				f.writeLabel(bodyLabel)
			}
			value := f.genExpr(cand.Body)
			if !f.terminated {
				if hasValue {
					f.store(value, slot, t)
				}
				f.writeTerminatorf("br label %%%s", endLabel)
			}
		}
	}
	f.writeLabel(missLabel)
	if e.Else == nil {
		f.writeTerminatorf("unreachable")
	} else {
		if !isUnion {
			f.genEnumSwitchBinding(e.Else.Binding, tag, tagIR, subj, e.Else.BindRef)
		} else {
			addr := payloadPtr
			if e.Else.BindSubject {
				addr = subj
			}
			f.genSwitchBinding(e.Else.Binding, addr, e.Else.BindRef)
		}
		value := f.genExpr(e.Else.Body)
		if !f.terminated {
			if hasValue {
				f.store(value, slot, t)
			}
			f.writeTerminatorf("br label %%%s", endLabel)
		}
	}
	f.writeLabel(endLabel)
	if isNever(t) {
		// Every arm diverged; the merge block is unreachable.
		f.writeTerminatorf("unreachable")
		return ""
	}
	if !hasValue {
		return ""
	}
	if isAggregate(t) {
		return slot
	}
	reg := f.allocReg()
	f.writeLinef("%s = load %s, ptr %s", reg, f.g.buildTypeIR(t), slot)
	return reg
}

// genSwitchDiscr reads the enum the union variant's payload holds and
// branches to okLabel when its discriminant is one of the accepted ones, to
// missLabel otherwise. The enum is the payload's first bytes, so the payload
// address is the address to read it from.
func (f *funGen) genSwitchDiscr(discr *mir.SwitchDiscr, payloadPtr string, okLabel string, missLabel string) {
	discrIR := f.g.buildTypeIR(discr.Enum)
	value := f.allocReg()
	f.writeLinef("%s = load %s, ptr %s", value, discrIR, payloadPtr)
	test := ""
	for _, want := range discr.Values {
		eq := f.allocReg()
		f.writeLinef("%s = icmp eq %s %s, %d", eq, discrIR, value, want)
		if test == "" {
			test = eq
			continue
		}
		either := f.allocReg()
		f.writeLinef("%s = or i1 %s, %s", either, test, eq)
		test = either
	}
	f.writeTerminatorf("br i1 %s, label %%%s, label %%%s", test, okLabel, missLabel)
	f.writeLabel(okLabel)
}

// genSwitchBinding initializes a match binding's slot from addr (the payload
// or whole-subject address): a ref binding IS that address, stored as the
// ref's scalar value; a value binding copies out of it, which is what keeps
// the binding unaffected by later writes to the subject.
func (f *funGen) genSwitchBinding(binding *mir.Local, addr string, bindRef bool) {
	if binding == nil {
		return
	}
	slot := f.locals[binding]
	if bindRef {
		f.writeLinef("store ptr %s, ptr %s", addr, slot)
		return
	}
	t := binding.Type
	if isVoid(t) || isNever(t) {
		return
	}
	if isAggregate(t) {
		f.store(addr, slot, t)
		return
	}
	value := f.allocReg()
	f.writeLinef("%s = load %s, ptr %s", value, f.g.buildTypeIR(t), addr)
	f.writeLinef("store %s %s, ptr %s", f.g.buildTypeIR(t), value, slot)
}

// genEnumSwitchBinding initializes an enum match binding: the scalar subject
// value by copy or, for a ref binding, the subject's storage address. The
// binding's static type may be a narrowed subset; the value is the same
// discriminant either way.
func (f *funGen) genEnumSwitchBinding(binding *mir.Local, tag string, tagIR string, subj string, bindRef bool) {
	if binding == nil {
		return
	}
	slot := f.locals[binding]
	if bindRef {
		f.writeLinef("store ptr %s, ptr %s", subj, slot)
		return
	}
	f.writeLinef("store %s %s, ptr %s", tagIR, tag, slot)
}

// genEnumData maps the enum value's discriminant to its assoc-table row and
// reads the field: scalars load, aggregate fields (debug_name's Str, struct
// params) are the row field's address, per the aggregates-as-pointers
// convention (the table is constant and bindings copy on store).
func (f *funGen) genEnumData(e *mir.EnumData) string {
	value := f.genExpr(e.Value)
	et := base.Cast[types.EnumType](e.Value.Type().Kind)
	rowPtr := f.genEnumRowPtr(value, e.Value.Type())
	assoc := base.Cast[types.StructType](et.Assoc.Kind)
	fieldPtr := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 %d", fieldPtr, f.g.buildTypeIR(et.Assoc), rowPtr, e.Field)
	t := assoc.Fields[e.Field].Type
	if isAggregate(t) {
		return fieldPtr
	}
	reg := f.allocReg()
	f.writeLinef("%s = load %s, ptr %s", reg, f.g.buildTypeIR(t), fieldPtr)
	return reg
}

// genEnumFromTag fills a fresh option slot: dispatch the value over the
// node's valid tags, store the Some tag and the value itself on a hit, the
// None tag on a miss. The slot is zero-initialized first so the payload
// bytes are deterministic on the None path.
func (f *funGen) genEnumFromTag(e *mir.EnumFromTag) string {
	value := f.genExpr(e.Value)
	ir := f.g.buildTypeIR(e.Type())
	slot := f.allocSlot(f.newLabel("fromtag"), ir)
	f.writeLinef("store %s zeroinitializer, ptr %s", ir, slot)
	intIR := f.g.buildTypeIR(e.Value.Type())
	stem := f.newLabel("fromtag")
	var sb strings.Builder
	fmt.Fprintf(&sb, "switch %s %s, label %%%s.none [", intIR, value, stem)
	for _, tag := range e.Tags {
		fmt.Fprintf(&sb, " %s %s, label %%%s.some", intIR, tag.String(), stem)
	}
	sb.WriteString(" ]")
	f.writeTerminatorf("%s", sb.String())
	f.writeLabel(stem + ".some")
	tagPtr := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 0", tagPtr, ir, slot)
	f.writeLinef("store i64 %d, ptr %s", e.SomeTag, tagPtr)
	payloadPtr := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 2", payloadPtr, ir, slot)
	f.writeLinef("store %s %s, ptr %s", intIR, value, payloadPtr)
	f.writeTerminatorf("br label %%%s.cont", stem)
	f.writeLabel(stem + ".none")
	nonePtr := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 0", nonePtr, ir, slot)
	f.writeLinef("store i64 %d, ptr %s", e.NoneTag, nonePtr)
	f.writeTerminatorf("br label %%%s.cont", stem)
	f.writeLabel(stem + ".cont")
	return slot
}

// genEnumRowPtr maps the discriminant in tagReg to a pointer into the owning
// family's table via a switch + phi (discriminants may be sparse or
// negative, so the row index is not the value). The switch lists only the
// static type's variants; for an open root every row of the pool. A constant
// discriminant, as in `Color.red.tag`, needs no switch.
func (f *funGen) genEnumRowPtr(tagReg string, enumType *types.Type) string {
	et := base.Cast[types.EnumType](enumType.Kind)
	family := enumType
	if et.Root != nil {
		family = et.Root
	}
	tbl, ok := f.g.enumTables[family]
	if !ok {
		panic(base.Errorf("no enum table emitted for %s", family))
	}
	tableIR := fmt.Sprintf("[%d x %s]", len(tbl.Rows), f.g.buildTypeIR(base.Cast[types.EnumType](family.Kind).Assoc))
	ordOf := map[string]int{}
	for i, row := range tbl.Rows {
		ordOf[row.Tag.String()] = i
	}
	if row, ok := ordOf[tagReg]; ok {
		reg := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr @enum.%d, i32 0, i32 %d", reg, tableIR, tbl.Enum.ID, row)
		return reg
	}
	tags := make([]string, 0, len(et.Variants))
	for _, v := range et.Variants {
		tags = append(tags, v.Tag.String())
	}
	if len(tags) == 0 {
		for _, row := range tbl.Rows {
			tags = append(tags, row.Tag.String())
		}
	}
	intIR := f.g.buildTypeIR(enumType)
	stem := f.newLabel("enumrow")
	contLabel := stem + ".cont"
	caseLabels := make([]string, len(tags))
	var sw strings.Builder
	fmt.Fprintf(&sw, "switch %s %s, label %%%s.none [", intIR, tagReg, stem)
	for i, tag := range tags {
		caseLabels[i] = fmt.Sprintf("%s.%d", stem, i)
		fmt.Fprintf(&sw, " %s %s, label %%%s", intIR, tag, caseLabels[i])
	}
	sw.WriteString(" ]")
	f.writeTerminatorf("%s", sw.String())
	f.writeLabel(stem + ".none")
	f.writeTerminatorf("unreachable")
	entries := make([]string, len(tags))
	for i, tag := range tags {
		f.writeLabel(caseLabels[i])
		reg := f.allocReg()
		f.writeLinef("%s = getelementptr %s, ptr @enum.%d, i32 0, i32 %d", reg, tableIR, tbl.Enum.ID, ordOf[tag])
		entries[i] = fmt.Sprintf("[%s, %%%s]", reg, caseLabels[i])
		f.writeTerminatorf("br label %%%s", contLabel)
	}
	f.writeLabel(contLabel)
	phi := f.allocReg()
	f.writeLinef("%s = phi ptr %s", phi, strings.Join(entries, ", "))
	return phi
}

// Emit a binary operation, picking the instruction from the operand type.
//
// The operand types are already equal and known. The runtime checks are the
// ones the node's contract prescribes (mir.Binary): overflow-checked `+ - *`,
// zero- and INT_MIN-checked `/ %`, range-checked shifts, and the scalar-range
// check on a Rune result. `==` and `!=` on a Str, slice or array have no
// instruction and call the type's equality function (internEqFun).
// Short-circuiting `and`/`or` cannot occur: MIR has no such operators, they
// were lowered to ifs.
func (f *funGen) genBinary(e *mir.Binary) string {
	lhs := f.genExpr(e.LHS)
	rhs := f.genExpr(e.RHS)
	t := e.LHS.Type()
	ir := f.g.buildTypeIR(t)
	span := e.Span()
	intKind, isInt := t.Kind.(types.IntType)
	result := ""
	switch e.Op { //nolint:exhaustive // the remaining operators emit bare instructions
	case mir.BinOpEq, mir.BinOpNeq, mir.BinOpLt, mir.BinOpLte, mir.BinOpGt, mir.BinOpGte:
		// Comparisons yield i1; nothing to check, and no Rune result.
		reg := f.allocReg()
		if isAggregate(t) {
			// A Str, slice or array has no instruction that compares it. Its
			// type's equality function does, and `!=` is that result inverted.
			f.writeLinef("%s = call i1 @%s(ptr %s, ptr %s)", reg, f.g.internEqFun(t), lhs, rhs)
			if e.Op == mir.BinOpEq {
				return reg
			}
			differs := f.allocReg()
			f.writeLinef("%s = xor i1 %s, true", differs, reg)
			return differs
		}
		f.writeLinef("%s = %s %s %s, %s", reg, buildBinaryInstr(e.Op, t), ir, lhs, rhs)
		return reg
	case mir.BinOpAdd, mir.BinOpSub, mir.BinOpMul:
		if isInt {
			result = f.genCheckedArith(buildBinaryInstr(e.Op, t), ir, lhs, rhs, intKind.Signed, span)
		}
	case mir.BinOpDiv, mir.BinOpMod:
		if isInt {
			zero := f.allocReg()
			f.writeLinef("%s = icmp eq %s %s, 0", zero, ir, rhs)
			f.genPanicIf(zero, "@str_division_by_zero", span)
			if intKind.Signed && f.g.opts.ArithmeticOverflowCheck {
				// INT_MIN / -1 (and % -1) is the one signed division that
				// overflows: it is LLVM UB and SIGFPEs on x86.
				lhsMin := f.allocReg()
				f.writeLinef("%s = icmp eq %s %s, %s", lhsMin, ir, lhs, intKind.Min)
				rhsNegOne := f.allocReg()
				f.writeLinef("%s = icmp eq %s %s, -1", rhsNegOne, ir, rhs)
				both := f.allocReg()
				f.writeLinef("%s = and i1 %s, %s", both, lhsMin, rhsNegOne)
				f.genPanicIf(both, "@str_integer_overflow", span)
			}
		}
	case mir.BinOpShl, mir.BinOpShr:
		if f.g.opts.ArithmeticOverflowCheck {
			// Shifting by >= the bit width is undefined; the unsigned compare
			// catches a negative amount too (a huge unsigned value).
			oor := f.allocReg()
			f.writeLinef("%s = icmp uge %s %s, %d", oor, ir, rhs, intKind.Bits)
			f.genPanicIf(oor, "@str_shift_out_of_range", span)
		}
	}
	if result == "" {
		result = f.allocReg()
		f.writeLinef("%s = %s %s %s, %s", result, buildBinaryInstr(e.Op, t), ir, lhs, rhs)
	}
	if isInt && intKind.Name == "Rune" {
		f.genRuneCheck(result, span)
	}
	return result
}

// genCheckedArith emits integer `+ - *` (op is the bare LLVM instruction
// name) through the matching llvm.{s,u}<op>.with.overflow intrinsic and
// panics "integer overflow" when the carry bit is set. Without
// ArithmeticOverflowCheck it degrades to the bare instruction, which wraps.
func (f *funGen) genCheckedArith(op string, ir string, lhs, rhs string, signed bool, span base.Span) string {
	if !f.g.opts.ArithmeticOverflowCheck {
		reg := f.allocReg()
		f.writeLinef("%s = %s %s %s, %s", reg, op, ir, lhs, rhs)
		return reg
	}
	prefix := "s"
	if !signed {
		prefix = "u"
	}
	pair := f.allocReg()
	f.writeLinef("%s = call {%s, i1} @llvm.%s%s.with.overflow.%s(%s %s, %s %s)",
		pair, ir, prefix, op, ir, ir, lhs, ir, rhs)
	value := f.allocReg()
	f.writeLinef("%s = extractvalue {%s, i1} %s, 0", value, ir, pair)
	overflowed := f.allocReg()
	f.writeLinef("%s = extractvalue {%s, i1} %s, 1", overflowed, ir, pair)
	f.genPanicIf(overflowed, "@str_integer_overflow", span)
	return value
}

// genRuneCheck panics "illegal rune" when a Rune-typed arithmetic result
// leaves the Unicode scalar range: above 0x10FFFF, or a surrogate in
// 0xD800..0xDFFF. The check is unconditional, at every opt level.
func (f *funGen) genRuneCheck(reg string, span base.Span) {
	aboveMax := f.allocReg()
	f.writeLinef("%s = icmp ugt i32 %s, 1114111", aboveMax, reg)
	f.genPanicIf(aboveMax, "@str_illegal_rune", span)
	aboveSurrLo := f.allocReg()
	f.writeLinef("%s = icmp ugt i32 %s, 55295", aboveSurrLo, reg)
	belowSurrHi := f.allocReg()
	f.writeLinef("%s = icmp ult i32 %s, 57344", belowSurrHi, reg)
	inSurr := f.allocReg()
	f.writeLinef("%s = and i1 %s, %s", inSurr, aboveSurrLo, belowSurrHi)
	f.genPanicIf(inSurr, "@str_illegal_rune", span)
}

// buildBinaryInstr picks the LLVM instruction from the operator and operand type.
func buildBinaryInstr(op mir.BinOp, t *types.Type) string { //nolint:gocyclo // one case per operator
	intKind, isInt := t.Kind.(types.IntType)
	_, isFloat := t.Kind.(types.FloatType)
	signed := isInt && intKind.Signed
	pick := func(sInt, uInt, float string) string {
		switch {
		case isFloat:
			return float
		case signed:
			return sInt
		default:
			return uInt
		}
	}
	switch op {
	case mir.BinOpAdd, mir.BinOpWrapAdd:
		return pick("add", "add", "fadd")
	case mir.BinOpSub, mir.BinOpWrapSub:
		return pick("sub", "sub", "fsub")
	case mir.BinOpMul, mir.BinOpWrapMul:
		return pick("mul", "mul", "fmul")
	case mir.BinOpDiv:
		return pick("sdiv", "udiv", "fdiv")
	case mir.BinOpMod:
		return pick("srem", "urem", "frem")
	case mir.BinOpEq:
		return pick("icmp eq", "icmp eq", "fcmp oeq")
	case mir.BinOpNeq:
		// Unordered, so NaN != NaN is true per IEEE-754.
		return pick("icmp ne", "icmp ne", "fcmp une")
	case mir.BinOpLt:
		return pick("icmp slt", "icmp ult", "fcmp olt")
	case mir.BinOpLte:
		return pick("icmp sle", "icmp ule", "fcmp ole")
	case mir.BinOpGt:
		return pick("icmp sgt", "icmp ugt", "fcmp ogt")
	case mir.BinOpGte:
		return pick("icmp sge", "icmp uge", "fcmp oge")
	case mir.BinOpBitAnd:
		return "and"
	case mir.BinOpBitOr:
		return "or"
	case mir.BinOpBitXor:
		return "xor"
	case mir.BinOpShl:
		return "shl"
	case mir.BinOpShr:
		return pick("ashr", "lshr", "")
	}
	panic(base.Errorf("unknown binary operator %q", op))
}

// Emit the function `==` and `!=` call to compare two values of a Str, slice
// or array type, once per type, and return its name.
//
// The function takes a pointer to each value and yields whether they are
// equal: the same length, and every element equal to the one at its index.
// How a type is compared is decided here, so each emitted function contains
// exactly one of the two comparisons:
//
//   - Elements that are equal exactly when their bytes are (isBytewiseEq) are
//     compared all at once: a slice by @__slice_eq_bytes, an array by
//     @__bytes_eq over its whole storage.
//   - Any other element is compared one by one, stopping at the first
//     difference: a scalar by the instruction `==` emits for it, a Str, slice
//     or array by its own equality function.
//
// For example:
//
//	[]U8, Str, [4]Int   -- bytes
//	[]Float, [2]Str     -- element by element
func (g *IRGen) internEqFun(t *types.Type) string { //nolint:funlen // one function body, emitted top to bottom
	if name, ok := g.eqFuns[t]; ok {
		return name
	}
	var elem *types.Type
	isSlice := false
	switch k := t.Kind.(type) {
	case types.SliceType:
		elem, isSlice = k.Elem, true
	case types.ArrayType:
		elem = k.Elem
	case types.StructType:
		// Str is the only struct `==` takes. It is laid out as its one field,
		// the []U8 of its bytes, so that slice's function compares it.
		if g.typeNames[t] != "%Str" {
			panic(base.Errorf("equality of %s reached irgen", t))
		}
		name := g.internEqFun(k.Fields[0].Type)
		g.eqFuns[t] = name
		return name
	default:
		panic(base.Errorf("equality of %s reached irgen", t))
	}
	name := fmt.Sprintf("__eq.%d", t.ID)
	g.eqFuns[t] = name
	var sb strings.Builder
	fmt.Fprintf(&sb, "\ndefine internal i1 @%s(ptr %%a, ptr %%b) {\n", name)
	if isBytewiseEq(elem) {
		// A slice's bytes are counted from its length at run time, in elements
		// of this size. An array's are its whole storage.
		callee, size := "__slice_eq_bytes", g.measureIRTypeSize(elem)
		if !isSlice {
			callee, size = "__bytes_eq", g.measureIRTypeSize(t)
		}
		fmt.Fprintf(&sb, "    %%eq = call i1 @%s(ptr %%a, ptr %%b, i64 %d)\n", callee, size)
		sb.WriteString("    ret i1 %eq\n")
		sb.WriteString("}\n")
		g.eqDefs.WriteString(sb.String())
		return name
	}
	// The loop reads both runs of elements through aData, bData and length,
	// and is entered from the block named pred. An array is its own storage
	// with a static length. A slice says where its elements are and how many,
	// and two slices of different lengths differ without an element read.
	var aData, bData, length, pred string
	sb.WriteString("entry:\n")
	if isSlice {
		aData, bData, length, pred = "%a_data", "%b_data", "%a_len", "start"
		sb.WriteString("    %a_len_field = getelementptr {ptr, i64}, ptr %a, i32 0, i32 1\n")
		sb.WriteString("    %a_len = load i64, ptr %a_len_field\n")
		sb.WriteString("    %b_len_field = getelementptr {ptr, i64}, ptr %b, i32 0, i32 1\n")
		sb.WriteString("    %b_len = load i64, ptr %b_len_field\n")
		sb.WriteString("    %same_len = icmp eq i64 %a_len, %b_len\n")
		sb.WriteString("    br i1 %same_len, label %start, label %differ\n")
		sb.WriteString("start:\n")
		sb.WriteString("    %a_data_field = getelementptr {ptr, i64}, ptr %a, i32 0, i32 0\n")
		sb.WriteString("    %a_data = load ptr, ptr %a_data_field\n")
		sb.WriteString("    %b_data_field = getelementptr {ptr, i64}, ptr %b, i32 0, i32 0\n")
		sb.WriteString("    %b_data = load ptr, ptr %b_data_field\n")
	} else {
		aData, bData, pred = "%a", "%b", "entry"
		length = fmt.Sprintf("%d", base.Cast[types.ArrayType](t.Kind).Length())
	}
	elemIR := g.buildTypeIR(elem)
	sb.WriteString("    br label %loop\n")
	sb.WriteString("loop:\n")
	fmt.Fprintf(&sb, "    %%i = phi i64 [ 0, %%%s ], [ %%next, %%step ]\n", pred)
	fmt.Fprintf(&sb, "    %%more = icmp ult i64 %%i, %s\n", length)
	sb.WriteString("    br i1 %more, label %body, label %same\n")
	sb.WriteString("body:\n")
	fmt.Fprintf(&sb, "    %%a_elem = getelementptr %s, ptr %s, i64 %%i\n", elemIR, aData)
	fmt.Fprintf(&sb, "    %%b_elem = getelementptr %s, ptr %s, i64 %%i\n", elemIR, bData)
	if isAggregate(elem) {
		fmt.Fprintf(&sb, "    %%eq = call i1 @%s(ptr %%a_elem, ptr %%b_elem)\n", g.internEqFun(elem))
	} else {
		fmt.Fprintf(&sb, "    %%x = load %s, ptr %%a_elem\n", elemIR)
		fmt.Fprintf(&sb, "    %%y = load %s, ptr %%b_elem\n", elemIR)
		fmt.Fprintf(&sb, "    %%eq = %s %s %%x, %%y\n", buildBinaryInstr(mir.BinOpEq, elem), elemIR)
	}
	sb.WriteString("    br i1 %eq, label %step, label %differ\n")
	sb.WriteString("step:\n")
	sb.WriteString("    %next = add i64 %i, 1\n")
	sb.WriteString("    br label %loop\n")
	sb.WriteString("same:\n")
	sb.WriteString("    ret i1 true\n")
	sb.WriteString("differ:\n")
	sb.WriteString("    ret i1 false\n")
	sb.WriteString("}\n")
	g.eqDefs.WriteString(sb.String())
	return name
}

// Report whether two values of the type are equal exactly when their bytes
// are, which is what lets a whole run of them be compared at once.
//
// An integer and an enum are, and so is an array of them. A float is not: NaN
// differs from itself, and 0.0 equals -0.0 though their bytes differ. A Bool
// is not either: it is stored as an i1, and LLVM leaves the other seven bits
// of that byte unspecified. A slice and a Str hold a pointer to their
// elements, not the elements.
func isBytewiseEq(t *types.Type) bool {
	switch k := t.Kind.(type) {
	case types.IntType, types.EnumType:
		return true
	case types.ArrayType:
		return isBytewiseEq(k.Elem)
	default:
		return false
	}
}

func (f *funGen) genUnary(e *mir.Unary) string {
	operand := f.genExpr(e.Operand)
	t := e.Operand.Type()
	switch e.Op {
	case mir.UnOpNot:
		reg := f.allocReg()
		f.writeLinef("%s = xor i1 %s, true", reg, operand)
		return reg
	case mir.UnOpNeg:
		if _, isFloat := t.Kind.(types.FloatType); isFloat {
			reg := f.allocReg()
			f.writeLinef("%s = fneg %s %s", reg, f.g.buildTypeIR(t), operand)
			return reg
		}
		// Checked 0 - x per the Unary contract, always through the signed
		// intrinsic, so negating INT_MIN panics.
		return f.genCheckedArith("sub", f.g.buildTypeIR(t), "0", operand, true, e.Span())
	case mir.UnOpBitNot:
		reg := f.allocReg()
		f.writeLinef("%s = xor %s %s, -1", reg, f.g.buildTypeIR(t), operand)
		if k, isInt := t.Kind.(types.IntType); isInt && k.Name == "Rune" {
			f.genRuneCheck(reg, e.Span())
		}
		return reg
	default:
		panic(base.Errorf("unknown unary operator %q", e.Op))
	}
}

func (f *funGen) genCall(e *mir.Call) string {
	// A call into C carries the same extension attributes the declaration
	// does, so a narrow integer arrives widened the way the C side reads it.
	ext := func(t *types.Type) string {
		if !e.Fun.Extern {
			return ""
		}
		return buildCABIExtAttr(t)
	}
	args := make([]string, 0, len(e.Args)+1)
	for i, arg := range e.Args {
		value := f.genExpr(arg)
		t := e.Fun.Params[i].Type
		if isAggregate(t) {
			args = append(args, fmt.Sprintf("ptr byval(%s) %s", f.g.buildTypeIR(t), value))
			continue
		}
		if isVoid(t) {
			// A void argument is a real {} value at the call site; genExpr
			// yields no register for void.
			value = "zeroinitializer"
		}
		args = append(args, fmt.Sprintf("%s%s %s", f.g.buildTypeIR(t), ext(t), value))
	}
	retIR := f.g.buildTypeIR(e.Fun.Return)
	if isAggregate(e.Fun.Return) {
		// An aggregate return travels through an sret slot the caller
		// allocates, and the call itself is void.
		slot := f.allocSlot(f.newLabel("sret"), retIR)
		args = append([]string{fmt.Sprintf("ptr sret(%s) %s", retIR, slot)}, args...)
		f.writeLinef("call void @%s(%s)", buildFunSym(e.Fun.Name), strings.Join(args, ", "))
		return slot
	}
	if isVoid(e.Fun.Return) || isNever(e.Fun.Return) {
		f.writeLinef(
			"call %s @%s(%s)",
			f.g.buildCallType(e.Fun, "void"),
			buildFunSym(e.Fun.Name),
			strings.Join(args, ", "),
		)
		if isNever(e.Fun.Return) {
			f.writeTerminatorf("unreachable")
		}
		return ""
	}
	reg := f.allocReg()
	f.writeLinef("%s = call%s %s @%s(%s)",
		reg, ext(e.Fun.Return), f.g.buildCallType(e.Fun, retIR), buildFunSym(e.Fun.Name), strings.Join(args, ", "))
	return reg
}

// buildCallType renders what a direct call to f writes before the callee: the
// return type alone, or for a variadic function the whole function type. That
// type is how LLVM tells the parameters before `...` from the ones after it.
func (g *IRGen) buildCallType(f *mir.Fun, ret string) string {
	if f.Variadic == nil {
		return ret
	}
	params := make([]string, 0, *f.Variadic+1)
	for _, p := range f.Params[:*f.Variadic] {
		params = append(params, g.buildTypeIR(p.Type))
	}
	params = append(params, "...")
	return fmt.Sprintf("%s (%s)", ret, strings.Join(params, ", "))
}

// genFunValue materializes a named fun as the fat pointer {wrapper, null}:
// a two-field slot holding the __fn_val wrapper and a null context. Being an
// aggregate, the value is the slot pointer.
func (f *funGen) genFunValue(e *mir.FunValue) string {
	wrapper := f.g.internFunValWrapper(e.Fun)
	slot := f.allocSlot(f.newLabel("funval"), "{ptr, ptr}")
	fnField := f.allocReg()
	f.writeLinef("%s = getelementptr {ptr, ptr}, ptr %s, i32 0, i32 0", fnField, slot)
	f.writeLinef("store ptr @%s, ptr %s", buildFunSym(wrapper), fnField)
	ctxField := f.allocReg()
	f.writeLinef("%s = getelementptr {ptr, ptr}, ptr %s, i32 0, i32 1", ctxField, slot)
	f.writeLinef("store ptr null, ptr %s", ctxField)
	return slot
}

// genCallIndirect calls through a fat pointer: load {fn, ctx} and call fn,
// always passing ctx first (the fn of a non-capturing fun is a wrapper that
// ignores it), then the sret slot for an aggregate return, then the
// arguments, matching the wrapper signature.
func (f *funGen) genCallIndirect(e *mir.CallIndirect) string {
	sig := base.Cast[types.FunType](e.Callee.Type().Kind)
	callee := f.genExpr(e.Callee)
	fat := f.allocReg()
	f.writeLinef("%s = load {ptr, ptr}, ptr %s", fat, callee)
	fn := f.allocReg()
	f.writeLinef("%s = extractvalue {ptr, ptr} %s, 0", fn, fat)
	ctx := f.allocReg()
	f.writeLinef("%s = extractvalue {ptr, ptr} %s, 1", ctx, fat)
	args := []string{"ptr " + ctx}
	retIR := f.g.buildTypeIR(sig.Return)
	slot := ""
	if isAggregate(sig.Return) {
		slot = f.allocSlot(f.newLabel("sret"), retIR)
		args = append(args, fmt.Sprintf("ptr sret(%s) %s", retIR, slot))
	}
	for i, arg := range e.Args {
		value := f.genExpr(arg)
		t := sig.Params[i]
		if isAggregate(t) {
			args = append(args, fmt.Sprintf("ptr byval(%s) %s", f.g.buildTypeIR(t), value))
			continue
		}
		if isVoid(t) {
			// A void argument is a real {} value at the call site; genExpr
			// yields no register for void.
			value = "zeroinitializer"
		}
		args = append(args, fmt.Sprintf("%s %s", f.g.buildTypeIR(t), value))
	}
	switch {
	case isAggregate(sig.Return):
		f.writeLinef("call void %s(%s)", fn, strings.Join(args, ", "))
		return slot
	case isVoid(sig.Return) || isNever(sig.Return):
		f.writeLinef("call void %s(%s)", fn, strings.Join(args, ", "))
		if isNever(sig.Return) {
			f.writeTerminatorf("unreachable")
		}
		return ""
	default:
		reg := f.allocReg()
		f.writeLinef("%s = call %s %s(%s)", reg, retIR, fn, strings.Join(args, ", "))
		return reg
	}
}

// genClosureMake materializes a closure value: the {i64 size, env} context
// buffer with the env struct filled field by field, then the fat pointer
// {fn, ctx} with ctx pointing past the size prefix. The prefix holds the
// size of the prefix plus the env (8 + env bytes) so __fun_ptr_ctx_copy
// (builtins.ll) can relocate a context it only has the ctx pointer to,
// which is exactly what an arena-boxed closure (Arena set) does: the stack
// context is copied into the arena and the fat pointer takes the boxed ctx
// instead.
//
// The prefix is written at ctx-8 rather than into the buffer's first field:
// an env aligned wider than 8 (a 128-bit capture) starts at offset 16, and
// ctx-8 is where the copy looks for it.
func (f *funGen) genClosureMake(e *mir.ClosureMake) string {
	envIR := f.g.buildTypeIR(e.Env.Type())
	bufIR := fmt.Sprintf("{i64, %s}", envIR)
	buf := f.allocSlot(f.newLabel("closure"), bufIR)
	ctx := f.allocReg()
	f.writeLinef("%s = getelementptr %s, ptr %s, i32 0, i32 1", ctx, bufIR, buf)
	sizeField := f.allocReg()
	f.writeLinef("%s = getelementptr i8, ptr %s, i64 -8", sizeField, ctx)
	f.writeLinef("store i64 %d, ptr %s", 8+f.g.measureIRTypeSize(e.Env.Type()), sizeField)
	f.genStructMakeInto(e.Env, ctx)
	if e.Arena != nil {
		arena := f.genExpr(e.Arena)
		boxed := f.allocReg()
		f.writeLinef("%s = call ptr @__fun_ptr_ctx_copy(ptr %s, ptr %s)", boxed, arena, ctx)
		ctx = boxed
	}
	slot := f.allocSlot(f.newLabel("funval"), "{ptr, ptr}")
	fnField := f.allocReg()
	f.writeLinef("%s = getelementptr {ptr, ptr}, ptr %s, i32 0, i32 0", fnField, slot)
	f.writeLinef("store ptr @%s, ptr %s", buildFunSym(e.Fun.Name), fnField)
	ctxField := f.allocReg()
	f.writeLinef("%s = getelementptr {ptr, ptr}, ptr %s, i32 0, i32 1", ctxField, slot)
	f.writeLinef("store ptr %s, ptr %s", ctx, ctxField)
	return slot
}

// internFunValWrapper emits (once per target) the __fn_val_<name> wrapper that
// adapts a named fun to the uniform fat-pointer convention: it takes the
// ignored ptr %__ctx first and forwards everything else, sret included, to
// the real fun.
func (g *IRGen) internFunValWrapper(target *mir.Fun) string {
	if name, ok := g.funValWrappers[target]; ok {
		return name
	}
	name := "__fn_val_" + target.Name
	if n := g.funValNames[target.Name]; n > 0 {
		name = fmt.Sprintf("%s.%d", name, n)
	}
	g.funValNames[target.Name]++
	g.funValWrappers[target] = name
	retIR := g.buildTypeIR(target.Return)
	sig := []string{"ptr %__ctx"}
	var fwd []string
	if isAggregate(target.Return) {
		sret := fmt.Sprintf("ptr sret(%s) %%out_ptr", retIR)
		sig = append(sig, sret)
		fwd = append(fwd, sret)
	}
	// A wrapper around an extern forwards under the C ABI, so a narrow
	// integer is extended on the way into C. The wrapper's own signature
	// stays plain: it is reached through a Metall function pointer.
	ext := func(t *types.Type) string {
		if !target.Extern {
			return ""
		}
		return buildCABIExtAttr(t)
	}
	for _, p := range target.Params {
		arg := fmt.Sprintf("%s %%p%d", g.buildTypeIR(p.Type), p.Index)
		forwarded := fmt.Sprintf("%s%s %%p%d", g.buildTypeIR(p.Type), ext(p.Type), p.Index)
		if isAggregate(p.Type) {
			arg = fmt.Sprintf("ptr byval(%s) %%p%d", g.buildTypeIR(p.Type), p.Index)
			forwarded = arg
		}
		sig = append(sig, arg)
		fwd = append(fwd, forwarded)
	}
	w := &g.wrappers
	if isAggregate(target.Return) || isVoid(target.Return) || isNever(target.Return) {
		fmt.Fprintf(w, "\ndefine internal void @%s(%s) alwaysinline {\n", buildFunSym(name), strings.Join(sig, ", "))
		fmt.Fprintf(w, "    call %s @%s(%s)\n",
			g.buildCallType(target, "void"), buildFunSym(target.Name), strings.Join(fwd, ", "))
		w.WriteString("    ret void\n")
	} else {
		fmt.Fprintf(
			w,
			"\ndefine internal %s @%s(%s) alwaysinline {\n",
			retIR,
			buildFunSym(name),
			strings.Join(sig, ", "),
		)
		fmt.Fprintf(w, "    %%r = call%s %s @%s(%s)\n",
			ext(target.Return), g.buildCallType(target, retIR), buildFunSym(target.Name), strings.Join(fwd, ", "))
		fmt.Fprintf(w, "    ret %s %%r\n", retIR)
	}
	w.WriteString("}\n")
	return name
}

// buildFunSym renders a MIR function name as an LLVM symbol. Mangled generic
// instances keep their readable display form (`test.id<Int>`), which LLVM
// accepts as a quoted identifier; plain names stay unquoted.
func buildFunSym(name string) string {
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == '_' || r == '.' || r == '$' {
			continue
		}
		return fmt.Sprintf("%q", name)
	}
	return name
}

func sanitize(name string) string {
	var sb strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			sb.WriteRune(r)
			continue
		}
		sb.WriteRune('_')
	}
	return sb.String()
}

// buildValueTypeIR maps a structural type onto its LLVM value type. Named struct
// types must go through IRGen.typeIR, which disambiguates shared names.
func buildValueTypeIR(t *types.Type) string {
	switch k := t.Kind.(type) {
	case types.IntType:
		return fmt.Sprintf("i%d", k.Bits)
	case types.FloatType:
		if k.Bits == 32 {
			return "float"
		}
		return "double"
	case types.BoolType:
		return "i1"
	case types.VoidType:
		return "{}"
	case types.NeverType:
		return "{}"
	case types.RefType, types.AllocatorType, types.PtrType:
		return "ptr"
	case types.SliceType:
		return "{ptr, i64}"
	case types.FunType:
		return "{ptr, ptr}"
	case types.EnumType:
		// An enum value IS its backing integer. Everything else about a
		// variant lives in the assoc table.
		return buildValueTypeIR(k.Backing)
	case types.StructType, types.UnionType:
		panic(base.Errorf("named type %s must be rendered via IRGen.typeIR", t))
	default:
		panic(base.Errorf("no IR type for %s yet", t))
	}
}

// measureIRTypeSize is the store size in bytes of a value of type t: scalars
// by bit width, pointers by target, structs summed with field alignment,
// slices and unions padded to i64 alignment.
func (g *IRGen) measureIRTypeSize(t *types.Type) int64 {
	ptrSize := g.opts.Target.PointerSize()
	switch k := t.Kind.(type) {
	case types.IntType:
		return int64(k.Bits+7) / 8
	case types.FloatType:
		return int64(k.Bits) / 8
	case types.BoolType:
		return 1
	case types.VoidType, types.NeverType:
		return 0
	case types.RefType, types.AllocatorType, types.PtrType:
		return ptrSize
	case types.FunType:
		return 2 * ptrSize
	case types.StructType:
		var offset int64
		var maxAlign int64 = 1
		for _, field := range k.Fields {
			fieldAlign := g.measureIRTypeAlign(field.Type)
			offset = alignUp(offset, fieldAlign) + g.measureIRTypeSize(field.Type)
			if fieldAlign > maxAlign {
				maxAlign = fieldAlign
			}
		}
		return alignUp(offset, maxAlign)
	case types.UnionType:
		// The tag plus its padding put the payload at the union's
		// alignment (see the union type in GenIR).
		align := g.measureIRTypeAlign(t)
		return alignUp(align+g.measureUnionPayloadSize(k), align)
	case types.EnumType:
		return g.measureIRTypeSize(k.Backing)
	case types.ArrayType:
		return k.Length() * g.measureIRTypeSize(k.Elem)
	case types.SliceType:
		// {ptr, i64} padded up to i64 alignment.
		return alignUp(ptrSize, 8) + 8
	default:
		panic(base.Errorf("irTypeSize: no layout for %s", t))
	}
}

func (g *IRGen) measureIRTypeAlign(t *types.Type) int64 {
	ptrSize := g.opts.Target.PointerSize()
	switch k := t.Kind.(type) {
	case types.IntType:
		return int64(k.Bits+7) / 8
	case types.FloatType:
		return int64(k.Bits) / 8
	case types.BoolType, types.VoidType, types.NeverType:
		return 1
	case types.RefType, types.AllocatorType, types.PtrType, types.FunType:
		return ptrSize
	case types.StructType:
		var maxAlign int64 = 1
		for _, field := range k.Fields {
			if a := g.measureIRTypeAlign(field.Type); a > maxAlign {
				maxAlign = a
			}
		}
		return maxAlign
	case types.UnionType:
		var maxAlign int64 = 8
		for _, v := range k.Variants {
			if a := g.measureIRTypeAlign(v); a > maxAlign {
				maxAlign = a
			}
		}
		return maxAlign
	case types.SliceType:
		return 8
	case types.EnumType:
		return g.measureIRTypeAlign(k.Backing)
	case types.ArrayType:
		return g.measureIRTypeAlign(k.Elem)
	default:
		panic(base.Errorf("irTypeAlign: no layout for %s", t))
	}
}

func alignUp(size, align int64) int64 {
	return (size + align - 1) / align * align
}

// buildUnionWordIR gives the LLVM type of one union payload word, plus its size.
//
// A word is one pointer wide, so a pointer value fills exactly one word.
// That is what lets a constant union payload hold a pointer: a static
// initializer can relocate a whole word, never part of one, so on wasm32
// (pointers are 4 bytes) `i64 ptrtoint (ptr @s to i64)` has no encoding.
func (g *IRGen) buildUnionWordIR() (ir string, size int64) {
	if g.opts.Target.PointerSize() == 4 {
		return "i32", 4
	}
	return "i64", 8
}

// buildUnionPaddingIR gives the LLVM type of the padding between the tag and
// the payload of a union.
//
// The array has no elements and takes no space itself. LLVM still aligns it
// like its element type. If a variant is a 128-bit integer, this puts the
// payload at offset 16 and aligns the whole union to 16 bytes. Padding made of
// bytes would leave the union at 8, and x86-64 crashes on such a value.
func (g *IRGen) buildUnionPaddingIR(t *types.Type) string {
	if g.measureIRTypeAlign(t) == 16 {
		return "[0 x i128]"
	}
	return "[0 x i8]"
}

// measureUnionPayloadSize is the size of the largest variant, before rounding
// up to whole i64 words.
func (g *IRGen) measureUnionPayloadSize(k types.UnionType) int64 {
	var maxSize int64
	for _, v := range k.Variants {
		if size := g.measureIRTypeSize(v); size > maxSize {
			maxSize = size
		}
	}
	return maxSize
}

func isAggregate(t *types.Type) bool {
	switch t.Kind.(type) {
	case types.StructType, types.UnionType, types.SliceType, types.ArrayType, types.FunType:
		return true
	default:
		return false
	}
}

func isVoid(t *types.Type) bool {
	_, ok := t.Kind.(types.VoidType)
	return ok
}

func isNever(t *types.Type) bool {
	_, ok := t.Kind.(types.NeverType)
	return ok
}
