package mir

import (
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/check"
	"github.com/flunderpero/metall/metallc/internal/hir"
	"github.com/flunderpero/metall/metallc/internal/types"
)

// The stdlib modules whose declarations lowering does not take at face
// value, identified by the driver so that no stage here matches on a module
// name.
//
// Each may be nil: a program that never imports the module has none.
//
//	std.ffi     pointer and sizeof intrinsics
//	std.enums   the variants and from_tag intrinsics
//	std.os      args, which reads what main's prologue stored
//	std.debug   location, which is the call site's own span
//	std.mem     replace, which moves a value out of a place
//	std.asm     asm, which is inline assembly
type Intrinsics struct {
	FFI   *hir.Module
	Enums *hir.Module
	OS    *hir.Module
	Debug *hir.Module
	Mem   *hir.Module
	Asm   *hir.Module
}

// Lower turns the checked program into MIR. The prelude contributes only its
// runtime-implemented declarations (Builtin funs, defined in builtins.ll);
// the program module contributes the functions to emit. The imported modules
// (user modules and the runtime set alike, dependency-ordered) contribute
// both: their `extern fun` declarations become Runtime funs named by their
// extern symbol, and their function bodies are emitted like user code under
// their module's mangled name ("::" becomes "$", so runtime::arena's
// arena_alloc is the runtime$arena.arena_alloc symbol gen's arena nodes
// call). Lowering runs only on a diagnostic-free program, so every
// resolution it needs is present in Info, and a missing one is a compiler
// bug and panics.
//
// Generic functions lower through a worklist: their declarations are skipped
// here, and every recorded Instantiation demand (a call site) interns one
// monomorphic instance per (declaration, type-arg tuple), whose body lowers
// exactly once from the same checked Info the generic body got. The worklist
// diagnoses only two things: polymorphic recursion, which the
// instantiation-depth guard catches, and inline assembly that is no constant.
func Lower( //nolint:funlen // linear declaration and lowering phases
	info *check.Info, reg *types.Registry,
	prelude *hir.Module, modules []*hir.Module, intrinsics Intrinsics, program *hir.Module,
) (*Program, base.Diagnostics) {
	lw := &mirLowerer{
		info: info,
		reg:  reg,
		out: &Program{
			Funs: nil, Runtime: nil, Enums: nil, Abstract: nil, Globals: nil, ConstInit: nil,
			Exports: nil,
		},
		funOf:             map[*hir.Fun]*Fun{},
		module:            program.Name,
		declModule:        map[*hir.Fun]string{},
		builtins:          map[*hir.Fun]check.BuiltinKind{},
		runtimeIntrinsic:  map[*hir.Fun]bool{},
		locationIntrinsic: map[*hir.Fun]bool{},
		unlowered:         map[base.Span]bool{},
		instances:         map[string]*funInstance{},
		queue:             nil,
		inst:              nil,
		funNames:          map[string]int{},
		diags:             nil,
		localFunOwner:     map[*hir.Fun]*funInstance{},
		instantiated:      map[*hir.Fun]bool{},
		abstract:          false,
		globalOf:          map[*hir.GlobalLet]*Global{},
		globalPrefix:      map[*hir.GlobalLet]string{},
		fun:               nil,
		localOf:           nil,
		temps:             0,
		envs:              0,
		env:               nil,
		deferScopes:       nil,
		loopBases:         nil,
		openBlocks:        nil,
	}
	maps.Copy(lw.builtins, info.Builtins)
	lw.registerFFIBuiltins(intrinsics.FFI)
	lw.registerEnumsBuiltins(intrinsics.Enums)
	lw.registerOSBuiltins(intrinsics.OS)
	lw.registerDebugBuiltins(intrinsics.Debug)
	lw.registerMemBuiltins(intrinsics.Mem)
	lw.registerAsmBuiltins(intrinsics.Asm)
	lw.lowerEnumTables()
	for _, d := range prelude.Decls {
		if g, isGlobal := d.(*hir.GlobalLet); isGlobal {
			lw.globalPrefix[g] = "prelude"
		}
		fun, isFun := d.(*hir.Fun)
		if !isFun {
			continue
		}
		switch {
		case fun.Extern:
			// The stdlib prelude declares externs of its own (the float
			// formatting helpers, the llvm math intrinsics).
			lw.declareExtern(fun)
		case fun.Builtin && len(fun.TypeParams) == 0:
			lw.declareRuntime(fun)
		}
	}
	for _, d := range program.Decls {
		if g, isGlobal := d.(*hir.GlobalLet); isGlobal {
			lw.globalPrefix[g] = program.Name
			continue
		}
		fun, isFun := d.(*hir.Fun)
		if !isFun {
			continue
		}
		lw.declModule[fun] = program.Name
		switch {
		case fun.Extern:
			lw.declareExtern(fun)
		case lw.isEmittable(fun):
			main := program.Main && fun.Owner.Name == "" && fun.Name.Name == "main"
			lw.declareFun(program.Name, main, fun)
		}
	}
	for _, m := range modules {
		prefix := strings.ReplaceAll(m.Name, "::", "$")
		for _, d := range m.Decls {
			if g, isGlobal := d.(*hir.GlobalLet); isGlobal {
				lw.globalPrefix[g] = prefix
				continue
			}
			fun, isFun := d.(*hir.Fun)
			if !isFun {
				continue
			}
			lw.declModule[fun] = prefix
			switch {
			case fun.Extern:
				lw.declareExtern(fun)
			case lw.isEmittable(fun):
				lw.declareFun(prefix, false, fun)
			}
		}
	}
	// Prelude functions with real bodies (Range.next and friends) are
	// ordinary code: the checker checked exactly those the program reaches,
	// and they emit like user functions under the "prelude" prefix.
	for _, d := range prelude.Decls {
		if fun, ok := d.(*hir.Fun); ok && info.PreludeFuns[fun] && lw.isEmittable(fun) {
			lw.declareFun("prelude", false, fun)
		}
	}
	for _, d := range program.Decls {
		if fun, ok := d.(*hir.Fun); ok && lw.isEmittable(fun) {
			lw.lowerBody(lw.funOf[fun], fun)
		}
	}
	for _, m := range modules {
		for _, d := range m.Decls {
			if fun, ok := d.(*hir.Fun); ok && lw.isEmittable(fun) {
				lw.lowerBody(lw.funOf[fun], fun)
			}
		}
	}
	for _, d := range prelude.Decls {
		if fun, ok := d.(*hir.Fun); ok && info.PreludeFuns[fun] && lw.isEmittable(fun) {
			lw.lowerBody(lw.funOf[fun], fun)
		}
	}
	// Drain the monomorphization worklist. Lowering an instance body can
	// demand further instances (generic calls inside generic bodies), which
	// append to the queue; the depth guard bounds the growth.
	for len(lw.queue) > 0 {
		inst := lw.queue[0]
		lw.queue = lw.queue[1:]
		lw.inst = inst
		lw.lowerBody(inst.fun, inst.decl)
		lw.inst = nil
	}
	lw.lowerAbstract(program, modules)
	for _, exp := range info.Exports {
		lw.out.Exports = append(lw.out.Exports, &Export{Name: exp.Name, Fun: lw.funOf[exp.Fun]})
	}
	if len(lw.diags) > 0 {
		return lw.out, lw.diags
	}
	assertMonomorphic(reg, lw.out)
	return lw.out, nil
}

// LowerExpr lowers one checked free-standing statement, the entry point for
// stmt-level tests: the statement becomes the body of a synthetic function
// (test.__stmt), and the prelude contributes declarations and demanded
// bodies exactly like Lower.
func LowerExpr( //nolint:funlen // Lower's phases, once each
	info *check.Info, reg *types.Registry, prelude *hir.Module, e hir.Expr,
) (*Program, base.Diagnostics) {
	lw := &mirLowerer{
		info: info,
		reg:  reg,
		out: &Program{
			Funs: nil, Runtime: nil, Enums: nil, Abstract: nil, Globals: nil, ConstInit: nil,
			Exports: nil,
		},
		funOf:             map[*hir.Fun]*Fun{},
		module:            "test",
		declModule:        map[*hir.Fun]string{},
		builtins:          map[*hir.Fun]check.BuiltinKind{},
		runtimeIntrinsic:  map[*hir.Fun]bool{},
		locationIntrinsic: map[*hir.Fun]bool{},
		unlowered:         map[base.Span]bool{},
		instances:         map[string]*funInstance{},
		queue:             nil,
		inst:              nil,
		funNames:          map[string]int{},
		diags:             nil,
		localFunOwner:     map[*hir.Fun]*funInstance{},
		instantiated:      map[*hir.Fun]bool{},
		abstract:          false,
		globalOf:          map[*hir.GlobalLet]*Global{},
		globalPrefix:      map[*hir.GlobalLet]string{},
		fun:               nil,
		localOf:           nil,
		temps:             0,
		envs:              0,
		env:               nil,
		deferScopes:       nil,
		loopBases:         nil,
		openBlocks:        nil,
	}
	maps.Copy(lw.builtins, info.Builtins)
	lw.lowerEnumTables()
	for _, d := range prelude.Decls {
		if g, isGlobal := d.(*hir.GlobalLet); isGlobal {
			lw.globalPrefix[g] = "prelude"
		}
		if fun, ok := d.(*hir.Fun); ok && fun.Builtin && len(fun.TypeParams) == 0 {
			lw.declareRuntime(fun)
		}
	}
	for _, d := range prelude.Decls {
		if fun, ok := d.(*hir.Fun); ok && info.PreludeFuns[fun] && lw.isEmittable(fun) {
			lw.declareFun("prelude", false, fun)
		}
	}
	f := &Fun{
		Name: "test.__stmt", Params: nil, Return: nil, Locals: nil, Body: nil,
		Main: false, Runtime: false, Extern: false, Variadic: nil, Closure: false,
		Noescape: nil, Nostore: nil, NoescapeReturn: false, NostoreReturn: false,
		TailReturn: TailReturn{Origin: e.Origin(), Propagates: false}, Origin: e.Origin(),
		MoveUses: nil,
	}
	lw.emit(f)
	lw.fun = f
	lw.localOf = map[hir.Node]*Local{}
	lw.deferScopes = append(lw.deferScopes, nil)
	// A free-standing declaration is not an expression: lower a declared fun
	// like a local fun and give the synthetic wrapper an empty body.
	var body Expr
	if ds, isDecl := e.(*hir.DeclStmt); isDecl {
		if fun, isFun := ds.Decl.(*hir.Fun); isFun && lw.isEmittable(fun) {
			lw.declareFun(lw.module, false, fun)
			lw.lowerBody(lw.funOf[fun], fun)
		}
		body = &Block{node: newNode(lw.reg.Void, e.Origin()), Exprs: nil, Scope: false}
	} else {
		body = lw.lowerExpr(e)
	}
	f.Return = body.Type()
	cleanups := lw.exitDefers(0)
	if blk, isBlock := body.(*Block); isBlock && len(cleanups) == 0 {
		f.Body = blk
	} else {
		f.Body = &Block{
			node: newNode(body.Type(), e.Origin()), Exprs: append([]Expr{body}, cleanups...), Scope: false,
		}
	}
	f.MoveUses = lw.lowerMoveUses(e)
	lw.fun, lw.localOf, lw.deferScopes = nil, nil, nil
	for _, d := range prelude.Decls {
		if fun, ok := d.(*hir.Fun); ok && info.PreludeFuns[fun] && lw.isEmittable(fun) {
			lw.lowerBody(lw.funOf[fun], fun)
		}
	}
	for len(lw.queue) > 0 {
		inst := lw.queue[0]
		lw.queue = lw.queue[1:]
		lw.inst = inst
		lw.lowerBody(inst.fun, inst.decl)
		lw.inst = nil
	}
	if len(lw.diags) > 0 {
		return lw.out, lw.diags
	}
	assertMonomorphic(reg, lw.out)
	return lw.out, nil
}

type mirLowerer struct {
	info   *check.Info
	reg    *types.Registry
	out    *Program
	funOf  map[*hir.Fun]*Fun
	module string
	// declModule holds each module-level fun's mangled name prefix, so a
	// generic instance is named after its declaring module wherever the
	// demanding call sits. Local funs are absent and fall back to the
	// program prefix.
	declModule map[*hir.Fun]string

	// instances interns one MIR fun per (generic fun, type-arg tuple), keyed
	// by declaration pointer plus type IDs; queue holds the instances whose
	// bodies still need lowering, and inst is the instance whose body is
	// being lowered right now (nil in concrete functions), carrying the
	// substitution every type read applies. funNames disambiguates mangled
	// names that collide (same-named generic funs in different scopes).
	// diags holds the errors that lowering reports, see Lower.
	instances map[string]*funInstance
	queue     []*funInstance
	inst      *funInstance
	funNames  map[string]int
	diags     base.Diagnostics

	// localFunOwner records which instance a local fun's current funOf entry
	// was declared for (nil inside concrete functions). A generic body's
	// local funs are concrete (the checker's rule), but each instance still
	// declares and lowers its own copy under its mangled prefix: the local
	// body may mention enclosing type params (through calls or intrinsics),
	// which resolve under the instance's substitution.
	localFunOwner map[*hir.Fun]*funInstance

	// instantiated marks every generic declaration a call site demanded, so
	// the abstract phase can find the ones nothing demanded. abstract is set
	// while that phase runs: everything it lowers is analysis-only and goes
	// to Program.Abstract instead of Program.Funs.
	instantiated map[*hir.Fun]bool
	abstract     bool

	// globalOf interns the storage a borrowed module-level let got, and
	// globalPrefix holds each one's mangled name prefix (its declaring
	// module), recorded where the module is known. A let never borrowed has
	// no entry: its initializer only ever inlines.
	globalOf     map[*hir.GlobalLet]*Global
	globalPrefix map[*hir.GlobalLet]string
	// builtins holds every declaration whose calls lower to explicit nodes
	// instead of Calls, keyed by declaration identity: the prelude's arena
	// methods (the checker's verdict, Info.Builtins) plus the ffi intrinsics
	// mapFFIBuiltins identifies.
	builtins map[*hir.Fun]check.BuiltinKind
	// runtimeIntrinsic holds every declaration whose calls do not reach the
	// declaration's own body, so that body, a placeholder, is never emitted.
	// locationIntrinsic is the subset whose calls lower to their own source
	// location rather than to a call at all.
	runtimeIntrinsic  map[*hir.Fun]bool
	locationIntrinsic map[*hir.Fun]bool
	// The guards and bodies of `when` arms that never run, by where they are
	// written. Nothing in them is lowered, so no value in them has a local.
	unlowered map[base.Span]bool

	// Per-function state: which Local each HIR declaration (param or let)
	// became. The checker resolved every name, so lowering never looks names
	// up, it follows Decl pointers. temps numbers materialized temporaries.
	// env is set while a closure body lowers (nil elsewhere): capture
	// references resolve through it instead of localOf. envs numbers the
	// synthesized env struct types (__env_N) across the program.
	fun     *Fun
	localOf map[hir.Node]*Local
	temps   int
	envs    int
	env     *closureEnv
	// deferScopes holds the armed cleanups per enclosing block scope, in
	// arming order: user defer bodies, and the destroy of every arena
	// constructed in the scope. An exit runs the defers of a scope before it
	// destroys the scope's arenas.
	// Defer does not exist in MIR: every exit an armed cleanup covers
	// duplicates it (block fall-through, and via exitDefers for
	// break/continue/return). loopBases records the deferScopes depth at each
	// enclosing loop entry, the duplication cutoff for break and continue.
	deferScopes [][]deferItem
	loopBases   []int
	// openBlocks holds the scope blocks being lowered, innermost last: a
	// local declared now belongs to the innermost one. Empty while a
	// function's parameters are declared, which is what makes a parameter's
	// block nil.
	openBlocks []*Block
}

// deferItem is one armed scope cleanup: a user defer body, or the destroy of
// an arena constructed in the scope (body nil, arena set to the local slot
// holding the arena's header pointer).
type deferItem struct {
	body  *hir.Block
	arena *Local
}

// closureEnv is the capture context of the closure body being lowered: the
// leading env-pointer param and the env-struct field each *hir.Capture
// declaration occupies.
type closureEnv struct {
	local  *Local
	fields map[hir.Node]int
}

// funInstance is one monomorphic instance of a generic function: the
// declaration, the MIR fun it lowers into, and the substitution map from the
// declaration's TypeParamType values to the concrete type args. parent and
// origin record which instantiation demanded this one (the backtrace of the
// depth guard); depth is the length of that chain.
type funInstance struct {
	decl   *hir.Fun
	fun    *Fun
	subst  map[*types.Type]*types.Type
	parent *funInstance
	origin base.Origin
	depth  int
}

// genericDepthLimit bounds how deep instantiation demands may chain before
// the worklist gives up. Polymorphic recursion (`f<Box<T>>` inside `f<T>`)
// would otherwise instantiate forever, and no real program chains this deep.
const genericDepthLimit = 64

func (lw *mirLowerer) buildSig(d *hir.Fun) types.FunType {
	return base.Cast[types.FunType](lw.substType(lw.info.Funs[d]).Kind)
}

// substType maps a type the checker recorded for a generic body onto the
// current instance's concrete type; outside an instance it is the identity.
// Every type lowering reads out of Info goes through here (mostly via
// typeOf), which is how the tables the checker wrote ONCE for the generic
// body are reused per instance.
func (lw *mirLowerer) substType(t *types.Type) *types.Type {
	if lw.inst == nil {
		return t
	}
	return lw.reg.Substitute(t, lw.inst.subst)
}

// registerFFIBuiltins assigns interception kinds to the intrinsic declarations of
// the std.ffi module the driver identified, by declaration, once, at load.
// Only the intrinsics the runtime path calls are mapped; every other
// ffi function keeps its source body (a placeholder that panics with
// "this is implemented by the runtime") and compiles like ordinary code.
func (lw *mirLowerer) registerFFIBuiltins(ffi *hir.Module) {
	if ffi == nil {
		return
	}
	kinds := map[string]check.BuiltinKind{
		".ref_ptr":        check.BuiltinRefPtr,
		".ref_ptr_mut":    check.BuiltinRefPtr,
		".slice_ptr":      check.BuiltinSlicePtr,
		".slice_ptr_mut":  check.BuiltinSlicePtr,
		".fun_ptr":        check.BuiltinPtrCast,
		".sizeof":         check.BuiltinSizeOf,
		".alignof":        check.BuiltinAlignOf,
		"Ptr.as_u64":      check.BuiltinPtrAsU64,
		"PtrMut.as_u64":   check.BuiltinPtrAsU64,
		"Ptr.is_null":     check.BuiltinPtrIsNull,
		"PtrMut.is_null":  check.BuiltinPtrIsNull,
		"Ptr.null":        check.BuiltinPtrNull,
		"PtrMut.null":     check.BuiltinPtrNull,
		"Ptr.cast":        check.BuiltinPtrCast,
		"PtrMut.cast":     check.BuiltinPtrCast,
		"Ptr.cast_ptr":    check.BuiltinPtrCast,
		"PtrMut.cast_ptr": check.BuiltinPtrCast,
		"PtrMut.as_ptr":   check.BuiltinPtrCast,
		"Ptr.read":        check.BuiltinPtrRead,
		"PtrMut.write":    check.BuiltinPtrWrite,
		"PtrMut.read":     check.BuiltinPtrRead,
		"Ptr.offset":      check.BuiltinPtrOffset,
		"PtrMut.offset":   check.BuiltinPtrOffset,
		"Ptr.as_slice":    check.BuiltinPtrAsSlice,
		"PtrMut.as_slice": check.BuiltinPtrAsSlice,
		"FunPtr.call":     check.BuiltinFunPtrCall,
	}
	for _, d := range ffi.Decls {
		if fun, isFun := d.(*hir.Fun); isFun {
			if kind, isIntrinsic := kinds[fun.Owner.Name+"."+fun.Name.Name]; isIntrinsic {
				lw.builtins[fun] = kind
			}
		}
	}
}

// Point the std.os module's `args` at the runtime symbol that reads the
// argument vector main's prologue stored, by declaration, once, at load.
//
// Its source body is a placeholder that panics "implemented by the runtime",
// so the declaration must not be emitted from it.
func (lw *mirLowerer) registerOSBuiltins(os *hir.Module) {
	if os == nil {
		return
	}
	for _, d := range os.Decls {
		fun, isFun := d.(*hir.Fun)
		if !isFun || fun.Owner.Name != "" || fun.Name.Name != "args" {
			continue
		}
		lw.runtimeIntrinsic[fun] = true
		lw.declareRuntimeAs(fun, "__os_args_get")
	}
}

// Record the std.debug module's `location`, whose calls lower to the
// rendered span of the call itself, by declaration, once, at load.
//
// Its source body is a placeholder returning the empty string.
func (lw *mirLowerer) registerDebugBuiltins(debug *hir.Module) {
	if debug == nil {
		return
	}
	for _, d := range debug.Decls {
		fun, isFun := d.(*hir.Fun)
		if !isFun || fun.Owner.Name != "" || fun.Name.Name != "location" {
			continue
		}
		lw.runtimeIntrinsic[fun] = true
		lw.locationIntrinsic[fun] = true
	}
}

// registerEnumsBuiltins assigns interception kinds to the intrinsics of the
// std.enums module the driver identified, by declaration, once, at load.
// Their source bodies are placeholders (they panic "implemented by the
// compiler"); every call lowers to a per-instance node instead, so no
// instance of the declarations themselves is ever demanded.
func (lw *mirLowerer) registerEnumsBuiltins(enums *hir.Module) {
	if enums == nil {
		return
	}
	for _, d := range enums.Decls {
		fun, isFun := d.(*hir.Fun)
		if !isFun || fun.Owner.Name != "" {
			continue
		}
		switch fun.Name.Name {
		case "variants":
			lw.builtins[fun] = check.BuiltinEnumVariants
		case "from_tag":
			lw.builtins[fun] = check.BuiltinEnumFromTag
		}
	}
}

// registerMemBuiltins assigns the interception kind to std.mem's replace.
func (lw *mirLowerer) registerMemBuiltins(mem *hir.Module) {
	if mem == nil {
		return
	}
	for _, d := range mem.Decls {
		if fun, isFun := d.(*hir.Fun); isFun && fun.Owner.Name == "" && fun.Name.Name == "replace" {
			lw.builtins[fun] = check.BuiltinReplace
		}
	}
}

// registerAsmBuiltins assigns the interception kind to std.asm's asm.
func (lw *mirLowerer) registerAsmBuiltins(asm *hir.Module) {
	if asm == nil {
		return
	}
	for _, d := range asm.Decls {
		if fun, isFun := d.(*hir.Fun); isFun && fun.Owner.Name == "" && fun.Name.Name == "asm" {
			lw.builtins[fun] = check.BuiltinAsm
		}
	}
}

// isEmittable reports whether a declaration lowers into an emitted function
// here: it has a body, is not a runtime-implemented builtin or extern, and
// is not generic (generic funs, including methods made implicitly generic by
// their owner's params, exist only through demanded instances).
func (lw *mirLowerer) isEmittable(d *hir.Fun) bool {
	return d.Body != nil && !d.Builtin && !d.Extern && !lw.runtimeIntrinsic[d] &&
		len(lw.info.FunTypeParams[d]) == 0
}

// declareRuntime registers a prelude builtin under exactly the symbol name
// builtins.ll defines (`DebugIntern.print_str`, `panic_`).
func (lw *mirLowerer) declareRuntime(d *hir.Fun) {
	name := d.Name.Name
	if d.Owner.Name != "" {
		name = d.Owner.Name + "." + d.Name.Name
	}
	lw.declareRuntimeAs(d, name)
}

// Register a declaration under the runtime symbol name, so every call site
// reaches builtins.ll instead of the declaration's own body.
func (lw *mirLowerer) declareRuntimeAs(d *hir.Fun, name string) {
	sig := lw.buildSig(d)
	f := &Fun{
		Name: name, Params: nil, Return: sig.Return, Locals: nil, Body: nil,
		Main: false, Runtime: true, Extern: false, Variadic: nil, Closure: false,
		Noescape: sig.NoescapeParams, Nostore: sig.NostoreParams, NoescapeReturn: sig.NoescapeReturn,
		NostoreReturn: sig.NostoreReturn, TailReturn: buildTailReturn(d), Origin: d.Origin(), MoveUses: nil,
	}
	for i, p := range d.Params {
		f.Params = append(
			f.Params,
			&Local{Index: i, Name: p.Name.Name, Type: sig.Params[i], Origin: p.Origin(), DeclaredIn: nil},
		)
	}
	lw.out.Runtime = append(lw.out.Runtime, f)
	lw.funOf[d] = f
}

// declareExtern registers an `extern fun` under its extern symbol. Two
// declarations of one symbol (two libraries that declare the same C function)
// each get a Fun of their own, so every call is passed as its own declaration
// says.
func (lw *mirLowerer) declareExtern(d *hir.Fun) {
	sig := lw.buildSig(d)
	f := &Fun{
		Name: d.ExternName, Params: nil, Return: sig.Return, Locals: nil, Body: nil,
		Main: false, Runtime: true, Extern: true, Variadic: d.Variadic, Closure: false,
		Noescape: sig.NoescapeParams, Nostore: sig.NostoreParams, NoescapeReturn: sig.NoescapeReturn,
		NostoreReturn: sig.NostoreReturn, TailReturn: buildTailReturn(d), Origin: d.Origin(), MoveUses: nil,
	}
	for i, p := range d.Params {
		f.Params = append(
			f.Params,
			&Local{Index: i, Name: p.Name.Name, Type: sig.Params[i], Origin: p.Origin(), DeclaredIn: nil},
		)
	}
	lw.out.Runtime = append(lw.out.Runtime, f)
	lw.funOf[d] = f
}

// declareFun registers a function for emission. prefix is the module name
// for module-level functions and the enclosing function's mangled name for
// local ones (`test.main.double`), which keeps same-named local funs of
// different enclosing functions apart.
func (lw *mirLowerer) declareFun(prefix string, main bool, d *hir.Fun) {
	sig := lw.buildSig(d)
	name := prefix + "."
	if d.Owner.Name != "" {
		name += d.Owner.Name + "."
	}
	name += d.Name.Name
	f := &Fun{
		Name: lw.buildUniqueName(name), Params: nil, Return: sig.Return, Locals: nil, Body: nil,
		Main: main, Runtime: false, Extern: false, Variadic: nil, Closure: false,
		Noescape: sig.NoescapeParams, Nostore: sig.NostoreParams, NoescapeReturn: sig.NoescapeReturn,
		NostoreReturn: sig.NostoreReturn, TailReturn: buildTailReturn(d), Origin: d.Origin(), MoveUses: nil,
	}
	lw.emit(f)
	lw.funOf[d] = f
}

// lowerGlobalPlace gives a module-level let real storage and yields the place
// naming it.
//
// The let's value normally inlines at every use, which leaves a borrow of it
// pointing at a function-local temporary that dies with the call. The first
// borrow therefore creates a Global and appends its initializing store to the
// const-init function, so `&x` is one program-lifetime address wherever it
// is taken.
//
//	let x = 42
//	fun get() &Int { &x }
func (lw *mirLowerer) lowerGlobalPlace(d *hir.GlobalLet, origin base.Origin) Place {
	if g, built := lw.globalOf[d]; built {
		return &GlobalPlace{newNode(g.Type, origin), g}
	}
	name := lw.globalPrefix[d]
	if name == "" {
		name = lw.module
	}
	name += "."
	if d.Owner.Name != "" {
		name += d.Owner.Name + "."
	}
	name += d.Name.Name
	// The value is recorded at its own type, and the storage holds whatever
	// the value is wrapped into: `let nothing ?Int = None()` stores a `?Int`.
	t := lw.lookupType(d.Value)
	if wrap, wrapped := lw.info.UnionAutoWraps[d.Value]; wrapped {
		t = wrap.Union
	}
	g := &Global{Name: name, Type: t, Origin: d.Origin()}
	lw.globalOf[d] = g
	lw.out.Globals = append(lw.out.Globals, g)
	// The initializer belongs to no instance and to no enclosing function:
	// it lowers in the const-init function with the per-function state (and
	// any generic substitution) parked.
	prevFun, prevLocals, prevTemps, prevEnv := lw.fun, lw.localOf, lw.temps, lw.env
	prevDefers, prevLoops, prevInst := lw.deferScopes, lw.loopBases, lw.inst
	init := lw.buildConstInit(d.Origin())
	lw.fun, lw.localOf, lw.temps, lw.env = init, map[hir.Node]*Local{}, len(init.Locals), nil
	lw.deferScopes, lw.loopBases, lw.inst = nil, nil, nil
	value := lw.lowerExpr(d.Value)
	lw.fun, lw.localOf, lw.temps, lw.env = prevFun, prevLocals, prevTemps, prevEnv
	lw.deferScopes, lw.loopBases, lw.inst = prevDefers, prevLoops, prevInst
	// A let whose own initializer borrows another one appended that one's
	// store while lowering, so stores land in dependency order.
	place := &GlobalPlace{newNode(g.Type, d.Origin()), g}
	init.Body.Exprs = append(
		init.Body.Exprs,
		&Store{node: newNode(lw.reg.Void, d.Origin()), Place: place, Value: value},
	)
	return &GlobalPlace{newNode(g.Type, origin), g}
}

// buildConstInit returns the function that fills every Global, creating it on the
// first demand.
//
// It is not part of Funs: gen emits it under the fixed symbol main calls
// before running its body.
func (lw *mirLowerer) buildConstInit(origin base.Origin) *Fun {
	if lw.out.ConstInit != nil {
		return lw.out.ConstInit
	}
	f := &Fun{
		Name: "__const_init", Params: nil, Return: lw.reg.Void, Locals: nil,
		Body: &Block{node: newNode(lw.reg.Void, origin), Exprs: nil, Scope: true},
		Main: false, Runtime: false, Extern: false, Variadic: nil, Closure: false,
		Noescape: nil, Nostore: nil, NoescapeReturn: false, NostoreReturn: false,
		TailReturn: TailReturn{Origin: origin, Propagates: false}, Origin: origin,
		MoveUses: nil,
	}
	lw.out.ConstInit = f
	return f
}

// buildUniqueName reserves an emitted function name, suffixing @<N> when distinct
// functions map to the same one (a local generic fun shadowing a module-level
// one instantiates at the same displayed name).
func (lw *mirLowerer) buildUniqueName(name string) string {
	lw.funNames[name]++
	if n := lw.funNames[name]; n > 1 {
		return fmt.Sprintf("%s@%d", name, n)
	}
	return name
}

// lowerBody fills a declared function's body. It saves and restores the
// per-function state because local funs lower in the middle of their
// enclosing function's body.
func (lw *mirLowerer) lowerBody(f *Fun, d *hir.Fun) {
	prevFun, prevLocals, prevTemps, prevEnv := lw.fun, lw.localOf, lw.temps, lw.env
	prevDefers, prevLoops, prevBlocks := lw.deferScopes, lw.loopBases, lw.openBlocks
	lw.fun = f
	lw.localOf = map[hir.Node]*Local{}
	lw.temps = 0
	lw.env = nil
	lw.deferScopes, lw.loopBases, lw.openBlocks = nil, nil, nil
	sig := lw.buildSig(d)
	for i, p := range d.Params {
		local := lw.declareLocal(p.Name.Name, sig.Params[i], p.Origin())
		f.Params = append(f.Params, local)
		lw.localOf[p] = local
	}
	f.Body = lw.lowerBlockValue(d.Body)
	f.MoveUses = lw.lowerMoveUses(d.Body)
	lw.fun, lw.localOf, lw.temps, lw.env = prevFun, prevLocals, prevTemps, prevEnv
	lw.deferScopes, lw.loopBases, lw.openBlocks = prevDefers, prevLoops, prevBlocks
}

// Read the uses that a move in a body has to answer for, each with the locals
// of its two names.
//
// The body is lowered by then, so every name has its local. A use of a name
// that has no local in this function is left out: a capture, a module-level
// let, a function. So is every use recorded for a move of a type param's
// value, in an instance that can copy the value.
//
// A value that the moving expression holds got its local where it was
// lowered. It has none in an arm of a `when` that never runs, and its use is
// left out.
//
// A move that an instance makes only because of its type arguments names the
// use that is to blame for it, and the instance that this use asked for.
func (lw *mirLowerer) lowerMoveUses(body hir.Expr) []MoveUse {
	var uses []MoveUse
	for _, use := range lw.info.MoveUses[body] {
		moved, isMovedLocal := lw.localOf[use.Moved]
		user, isUserLocal := lw.localOf[use.User]
		if use.Held && !isUserLocal {
			at := use.UsedAt
			neverRuns := false
			for arm := range lw.unlowered {
				neverRuns = neverRuns || (arm.Source == at.Source && arm.Start <= at.Start && at.End <= arm.End)
			}
			if !neverRuns {
				panic(base.Errorf("the value held at %s has no local (checker/lowering out of sync)", at))
			}
		}
		if !isMovedLocal || !isUserLocal || lw.info.IsCopyable(lw.reg, lw.substType(use.Taken)) {
			continue
		}
		out := MoveUse{
			Moved: moved, Path: use.Path, MovedAt: use.MovedAt, User: user, UsedAt: use.UsedAt, Earlier: use.Earlier,
			Held: use.Held, Self: use.Self, Instance: nil, AskedAt: base.Span{},
		}
		// The type as the body declares it can be copied, so only the type
		// arguments of this instance make the move. The use to blame is the
		// first one, coming from code that is not generic, that gives a
		// function a type that cannot be copied. When no function got one, it
		// is the use that started the chain. The abstract phase lowers code
		// that nothing calls, so no use started a chain there.
		if lw.info.IsCopyable(lw.reg, use.Taken) {
			var asked *funInstance
			first := lw.inst
			for inst := lw.inst; inst != nil; inst = inst.parent {
				first = inst
				for _, arg := range inst.subst {
					if !lw.info.IsCopyable(lw.reg, arg) {
						asked = inst
					}
				}
			}
			if asked == nil && !lw.abstract {
				asked = first
			}
			if asked != nil {
				out.Instance, out.AskedAt = asked.fun, asked.origin.Span
			}
		}
		uses = append(uses, out)
	}
	return uses
}

// lowerClosure lowers a closure literal: synthesize the env struct type (one
// field per capture, in declaration order), lower the body once as a
// top-level fun whose first param is the env pointer, and yield the closure
// value with the env's field values read from the enclosing frame.
func (lw *mirLowerer) lowerClosure(e *hir.Closure) Expr {
	cc, ok := lw.info.Closures[e]
	if !ok {
		panic(base.Errorf("no checked closure recorded (checker/lowering out of sync)"))
	}
	origin := e.Origin()
	fields := make([]types.StructField, 0, len(cc.Captures))
	values := make([]Expr, 0, len(cc.Captures))
	for _, capture := range cc.Captures {
		capType := lw.substType(capture.Inner.Type)
		fields = append(fields, types.StructField{Name: capture.Inner.Name, Type: capType, Pub: false})
		values = append(values, lw.captureValue(capture, capType))
	}
	envType := lw.reg.New(origin, types.StructType{
		Name: fmt.Sprintf("__env_%d", lw.envs), Fields: fields, TypeArgs: nil,
	})
	lw.envs++
	sig := lw.buildSig(e.Fun)
	f := &Fun{
		Name: lw.buildUniqueName(lw.fun.Name + "." + e.Fun.Name.Name), Params: nil, Return: sig.Return,
		Locals: nil, Body: nil, Main: false, Runtime: false, Extern: false, Variadic: nil, Closure: true,
		Noescape: buildEnvParamFlags(sig.NoescapeParams), Nostore: buildEnvParamFlags(sig.NostoreParams),
		NoescapeReturn: sig.NoescapeReturn, NostoreReturn: sig.NostoreReturn,
		TailReturn: buildTailReturn(e.Fun), Origin: e.Fun.Origin(), MoveUses: nil,
	}
	lw.emit(f)
	lw.lowerClosureBody(f, e.Fun, envType, cc)
	env := &StructMake{newNode(envType, origin), values}
	return &ClosureMake{node: newNode(lw.lookupType(e), origin), Fun: f, Env: env, Arena: nil, FString: e.FString}
}

// Carry a declaration's implicit-return marker into MIR.
func buildTailReturn(d *hir.Fun) TailReturn {
	return TailReturn{Origin: d.TailReturn.Origin, Propagates: d.TailReturn.Propagates}
}

// Shift the `noescape` or `nostore` flags of a closure signature by one, for
// the env pointer that leads a lowered closure's parameters.
func buildEnvParamFlags(flags []bool) []bool {
	if flags == nil {
		return nil
	}
	return append([]bool{false}, flags...)
}

// Build one env field's value at the construction site: the captured place's
// value for a by-value capture (the raw arena pointer for an allocator), its
// address for a ref capture.
//
// A storage-less binding (a module-level let, which inlines at every use, or a
// named fun) contributes its value directly, and a `&` capture of one borrows
// a private copy, which is equivalent because such bindings are immutable. A
// capture of an f-string contributes the value of its interpolation, evaluated
// here.
func (lw *mirLowerer) captureValue(capture check.CheckedCapture, capType *types.Type) Expr {
	capNode := base.Cast[*hir.Capture](capture.Inner.Decl)
	if capNode.Interpolation != nil {
		return lw.lowerExpr(capNode.Interpolation)
	}
	origin := capNode.Origin()
	place, hasPlace := lw.lowerBindingPlace(capture.Outer.Decl, origin)
	if hasPlace {
		if capNode.Mode == hir.CaptureByValue {
			return &Load{newNode(capType, origin), place}
		}
		return &AddrOf{newNode(capType, origin), place, capNode.Mode == hir.CaptureByMutRef}
	}
	var value Expr
	switch decl := capture.Outer.Decl.(type) {
	case *hir.GlobalLet:
		value = lw.lowerExpr(decl.Value)
	case *hir.Fun:
		target, declared := lw.funOf[decl]
		if !declared {
			panic(base.Errorf("captured fun %s was not declared for emission", decl.Name))
		}
		value = &FunValue{newNode(lw.substType(capture.Outer.Type), origin), target}
	default:
		panic(base.Errorf("capture %q has no storage to capture (checker/lowering out of sync)", capNode.Name))
	}
	switch capNode.Mode {
	case hir.CaptureByValue:
		return value
	case hir.CaptureByMutRef:
		// Only a mut module-level binding reaches here, and it has no storage
		// (assigning one is an error), so there is nothing to borrow mutably.
		panic(base.Errorf("capture %q: mutable borrow of a module-level binding is not supported", capNode.Name))
	case hir.CaptureByRef:
	}
	local := lw.declareTemp(value.Type(), origin)
	slot := &LocalPlace{newNode(local.Type, origin), local}
	store := &Store{node: newNode(lw.reg.Void, origin), Place: slot, Value: value}
	addr := &AddrOf{newNode(capType, origin), slot, false}
	return &Block{node: newNode(capType, origin), Exprs: []Expr{store, addr}, Scope: false}
}

// lowerClosureBody lowers a closure's body as a top-level fun, mirroring
// lowerBody with the capture context added: the env pointer leads the
// params, and every capture reference resolves to its env field through it.
func (lw *mirLowerer) lowerClosureBody(f *Fun, d *hir.Fun, envType *types.Type, cc *check.CheckedClosure) {
	prevFun, prevLocals, prevTemps, prevEnv := lw.fun, lw.localOf, lw.temps, lw.env
	prevDefers, prevLoops, prevBlocks := lw.deferScopes, lw.loopBases, lw.openBlocks
	lw.fun = f
	lw.localOf = map[hir.Node]*Local{}
	lw.temps = 0
	lw.deferScopes, lw.loopBases, lw.openBlocks = nil, nil, nil
	envLocal := lw.declareLocal("__ctx", lw.reg.Ref(envType, false, envType.Origin), d.Origin())
	f.Params = append(f.Params, envLocal)
	fields := make(map[hir.Node]int, len(cc.Captures))
	for i, capture := range cc.Captures {
		fields[capture.Inner.Decl] = i
	}
	lw.env = &closureEnv{local: envLocal, fields: fields}
	sig := lw.buildSig(d)
	for i, p := range d.Params {
		local := lw.declareLocal(p.Name.Name, sig.Params[i], p.Origin())
		f.Params = append(f.Params, local)
		lw.localOf[p] = local
	}
	body := lw.lowerExpr(d.Body)
	blk, isBlock := body.(*Block)
	if !isBlock {
		blk = &Block{node: newNode(body.Type(), body.Origin()), Exprs: []Expr{body}, Scope: false}
	}
	f.Body = blk
	f.MoveUses = lw.lowerMoveUses(d.Body)
	lw.fun, lw.localOf, lw.temps, lw.env = prevFun, prevLocals, prevTemps, prevEnv
	lw.deferScopes, lw.loopBases, lw.openBlocks = prevDefers, prevLoops, prevBlocks
}

// lowerBindingPlace resolves a declared binding to its storage in the function
// being lowered: the local slot the declaration got or, inside a closure
// body, the env-struct field its capture occupies (a fresh place chain
// through the env param per use). ok=false when the binding has no storage
// here (a module-level let, a named fun).
func (lw *mirLowerer) lowerBindingPlace(decl hir.Node, origin base.Origin) (Place, bool) {
	if local, isLocal := lw.localOf[decl]; isLocal {
		return &LocalPlace{newNode(local.Type, origin), local}, true
	}
	if lw.env != nil {
		if idx, isCapture := lw.env.fields[decl]; isCapture {
			envRef := lw.env.local.Type
			envType := base.Cast[types.RefType](envRef.Kind).Elem
			load := &Load{newNode(envRef, origin), &LocalPlace{newNode(envRef, origin), lw.env.local}}
			deref := &DerefPlace{newNode(envType, origin), load}
			field := base.Cast[types.StructType](envType.Kind).Fields[idx]
			return &FieldPlace{newNode(field.Type, origin), deref, idx}, true
		}
	}
	return nil, false
}

func (lw *mirLowerer) declareLocal(name string, t *types.Type, origin base.Origin) *Local {
	var block *Block
	if len(lw.openBlocks) > 0 {
		block = lw.openBlocks[len(lw.openBlocks)-1]
	}
	local := &Local{Index: len(lw.fun.Locals), Name: name, Type: t, Origin: origin, DeclaredIn: block}
	lw.fun.Locals = append(lw.fun.Locals, local)
	return local
}

func (lw *mirLowerer) lookupType(e hir.Expr) *types.Type {
	t, ok := lw.info.Types[e]
	if !ok {
		panic(base.Errorf("no type recorded for %T (checker/lowering out of sync)", e))
	}
	return lw.substType(t)
}

// lowerBlock lowers a block's statements. Declarations contribute no statements:
// local types have no runtime footprint and local funs are emitted as
// top-level MIR functions. All of a block's local funs are declared before
// any body lowers, so mutually recursive local funs resolve. A defer body
// is lowered once per exit it covers, so a local fun inside one is guarded
// against re-declaration and lowers only the first time.
//
// A defer statement contributes no statement where it stands; it arms its
// body for every exit of this block that comes after it. The fall-through
// exit is handled here: the armed bodies are duplicated at the end of the
// block, last armed first. A diverging block has no fall-through (its exits
// were handled at the break/continue/return), and a value-yielding block
// evaluates its value before the defers run, so the value moves through a
// temporary and a defer mutating what the value read changes nothing.
func (lw *mirLowerer) lowerBlock(b *hir.Block) *Block {
	for _, e := range b.Exprs {
		if ds, ok := e.(*hir.DeclStmt); ok {
			// A local generic fun is not declared here: like any generic fun
			// it only exists through the instances its call sites demand.
			// Inside a generic instance a previous instance's declaration
			// does not count: each instance owns a copy (see localFunOwner).
			if fun, isFun := ds.Decl.(*hir.Fun); isFun && lw.isEmittable(fun) {
				if _, declared := lw.funOf[fun]; !declared || lw.localFunOwner[fun] != lw.inst {
					lw.declareFun(lw.fun.Name, false, fun)
					lw.localFunOwner[fun] = lw.inst
				}
			}
		}
	}
	lw.deferScopes = append(lw.deferScopes, nil)
	out := &Block{node: newNode(lw.lookupType(b), b.Origin()), Exprs: nil, Scope: true}
	lw.openBlocks = append(lw.openBlocks, out)
	for _, e := range b.Exprs {
		switch e := e.(type) {
		case *hir.DeclStmt:
			if fun, isFun := e.Decl.(*hir.Fun); isFun && lw.isEmittable(fun) && lw.funOf[fun].Body == nil {
				lw.lowerBody(lw.funOf[fun], fun)
			}
		case *hir.Defer:
			top := len(lw.deferScopes) - 1
			lw.deferScopes[top] = append(lw.deferScopes[top], deferItem{body: e.Body, arena: nil})
		default:
			out.Exprs = append(out.Exprs, lw.lowerExpr(e))
			continue
		}
		// A declaration or a defer lowers to nothing where it stands, but one
		// that ends a block typed as a union still yields the void it stands
		// for, wrapped.
		if wrap, wrapped := lw.info.UnionAutoWraps[e]; wrapped {
			void := &Block{node: newNode(lw.reg.Void, e.Origin()), Exprs: nil, Scope: false}
			out.Exprs = append(out.Exprs, lw.lowerUnionMake(wrap, void, e.Origin()))
		}
	}
	armed := lw.deferScopes[len(lw.deferScopes)-1]
	if _, diverges := out.Type().Kind.(types.NeverType); len(armed) > 0 && !diverges {
		var result *LocalPlace
		if _, void := out.Type().Kind.(types.VoidType); !void {
			last := out.Exprs[len(out.Exprs)-1]
			local := lw.declareTemp(last.Type(), last.Origin())
			result = &LocalPlace{newNode(local.Type, last.Origin()), local}
			out.Exprs[len(out.Exprs)-1] = &Store{node: newNode(lw.reg.Void, last.Origin()), Place: result, Value: last}
		}
		out.Exprs = append(out.Exprs, lw.lowerScopeCleanups(armed)...)
		if result != nil {
			out.Exprs = append(out.Exprs, &Load{newNode(result.Type(), result.Origin()), result})
		}
	}
	lw.deferScopes = lw.deferScopes[:len(lw.deferScopes)-1]
	lw.openBlocks = lw.openBlocks[:len(lw.openBlocks)-1]
	return out
}

// exitDefers lowers every armed cleanup an exit duplicates, down to scope
// depth base, innermost scope first. A return passes 0 (every scope of the
// function), break and continue pass their loop's recorded depth (only the
// scopes inside the loop).
func (lw *mirLowerer) exitDefers(base int) []Expr {
	var out []Expr
	for i := len(lw.deferScopes) - 1; i >= base; i-- {
		out = append(out, lw.lowerScopeCleanups(lw.deferScopes[i])...)
	}
	return out
}

// lowerScopeCleanups lowers the armed cleanups of one scope for one exit:
// every defer body, last armed first, and then every arena destroy, last
// constructed first.
//
// An arena is always destroyed last. A defer can then read what any arena of
// its scope holds, also one that was constructed after the defer was written.
//
//	mut p = &zero
//	defer { print(p.*) }
//	let @a = Arena()
//	p = @a.new(5)          -- the defer prints 5, then `@a` is destroyed
func (lw *mirLowerer) lowerScopeCleanups(armed []deferItem) []Expr {
	var out []Expr
	for i := len(armed) - 1; i >= 0; i-- {
		if armed[i].body != nil {
			out = append(out, lw.lowerCleanup(armed[i]))
		}
	}
	for i := len(armed) - 1; i >= 0; i-- {
		if armed[i].arena != nil {
			out = append(out, lw.lowerCleanup(armed[i]))
		}
	}
	return out
}

// lowerCleanup lowers one armed deferItem for one exit: a user defer body lowers
// afresh (each exit gets its own copy), an arena destroy reads the header
// out of the construction's slot.
func (lw *mirLowerer) lowerCleanup(item deferItem) Expr {
	if item.body != nil {
		return lw.lowerBlock(item.body)
	}
	origin := item.arena.Origin
	place := &LocalPlace{newNode(item.arena.Type, origin), item.arena}
	return &ArenaDestroy{node: newNode(lw.reg.Void, origin), Arena: &Load{newNode(item.arena.Type, origin), place}}
}

// lowerExpr lowers one expression and applies the union auto-wrap the checker
// recorded for it, the mirror of the checker's single interception point:
// the node's own value lowers with its variant type, then wraps explicitly.
func (lw *mirLowerer) lowerExpr(e hir.Expr) Expr {
	out := lw.lowerExprInner(e)
	if wrap, ok := lw.info.UnionAutoWraps[e]; ok {
		out = lw.lowerUnionMake(wrap, out, e.Origin())
	}
	if !lw.info.Held[e] {
		return out
	}
	// A later part of the expression around this value moves a name. The value
	// gets a local of its own, so lifetime analysis can say what it points at.
	local := lw.declareTemp(out.Type(), e.Origin())
	lw.localOf[e] = local
	place := &LocalPlace{newNode(local.Type, e.Origin()), local}
	return &Block{node: newNode(local.Type, e.Origin()), Scope: false, Exprs: []Expr{
		&Store{node: newNode(lw.reg.Void, e.Origin()), Place: place, Value: out},
		&Load{newNode(local.Type, e.Origin()), place},
	}}
}

// lowerUnionMake builds the union value a recorded auto-wrap asks for, at
// this instance's types.
func (lw *mirLowerer) lowerUnionMake(wrap check.UnionAutoWrap, value Expr, origin base.Origin) *UnionMake {
	union := lw.substType(wrap.Union)
	return &UnionMake{node: newNode(union, origin), Value: value, Tag: lw.resolveTag(union, wrap.Variant)}
}

// resolveTag is where a variant the checker named sits among the ones this
// instance's union has. Two variants the declaration keeps apart can
// substitute to one type, and only the first of them survives, so the place
// is a fact about the instance. A union reached through a reference is
// matched on the union itself.
func (lw *mirLowerer) resolveTag(union *types.Type, variant *types.Type) int {
	u := lw.substType(union)
	if r, isRef := u.Kind.(types.RefType); isRef {
		u = r.Elem
	}
	v := lw.substType(variant)
	tag := slices.Index(base.Cast[types.UnionType](u.Kind).Variants, v)
	if tag < 0 {
		panic(base.Errorf("union %s has no variant %s (checker/lowering out of sync)", u, v))
	}
	return tag
}

// lowerBlockValue lowers a block that must stay a Block in the tree, keeping
// the union auto-wrap the checker recorded on the block itself. Only an empty
// block carries one, having no expression of its own to hold it: the body of
// `fun f() !void {}` wraps void into the Result, and so does an empty branch of
// an `if` or an empty arm of a `match` under that return type. A wrap is not a
// Block, so it moves into a fresh one.
func (lw *mirLowerer) lowerBlockValue(b *hir.Block) *Block {
	out := lw.lowerExpr(b)
	if blk, isBlock := out.(*Block); isBlock {
		return blk
	}
	return &Block{node: newNode(out.Type(), out.Origin()), Exprs: []Expr{out}, Scope: false}
}

func (lw *mirLowerer) lowerExprInner(e hir.Expr) Expr { //nolint:funlen // one case per node
	switch e := e.(type) {
	case *hir.Block:
		return lw.lowerBlock(e)
	case *hir.Let:
		binding := lw.info.Lets[e]
		local := lw.declareLocal(e.Name.Name, lw.substType(binding.Type), e.Origin())
		lw.localOf[e] = local
		return &Store{
			node:  newNode(lw.reg.Void, e.Origin()),
			Place: &LocalPlace{newNode(local.Type, e.Origin()), local},
			Value: lw.lowerExpr(e.Value),
		}
	case *hir.AllocatorLet:
		// `let @a = ...` binds like a let. A fresh `Arena()` on the right was
		// already materialized (and its destroy armed) by construct; the slot
		// here only names the header pointer, so aliases (`let @b = @a`)
		// share the arena and destroy nothing. A sub-arena (`@a.arena()`)
		// destroys nothing either, its parent does.
		binding := lw.info.AllocatorLets[e]
		local := lw.declareLocal(e.Name.Name, lw.substType(binding.Type), e.Origin())
		lw.localOf[e] = local
		return &Store{
			node:  newNode(lw.reg.Void, e.Origin()),
			Place: &LocalPlace{newNode(local.Type, e.Origin()), local},
			Value: lw.lowerExpr(e.Value),
		}
	case *hir.Discard:
		// The value is evaluated for its effects and stored nowhere. The
		// void block keeps the statement's type.
		return &Block{node: newNode(lw.reg.Void, e.Origin()), Exprs: []Expr{lw.lowerExpr(e.Value)}, Scope: false}
	case *hir.Assign:
		// The target can need temporaries of its own: indexing into a
		// non-place subject (`make()[0] = v` on a mut slice) is a legal
		// assignment, so the subject materializes like anywhere else.
		var stores []Expr
		place := lw.lowerPlace(e.Place, &stores)
		if e.Op != "" {
			return wrapStores(stores, lw.lowerCompoundAssign(e, place))
		}
		return wrapStores(stores, &Store{
			node:  newNode(lw.reg.Void, e.Origin()),
			Place: place,
			Value: lw.lowerExpr(e.Value),
		})
	case *hir.If:
		out := &If{
			node: newNode(lw.lookupType(e), e.Origin()),
			Cond: lw.lowerExpr(e.Cond),
			Then: lw.lowerBlockValue(e.Then),
			Else: nil,
		}
		if e.Else != nil {
			out.Else = lw.lowerBlockValue(e.Else)
		}
		return out
	case *hir.Loop:
		lw.loopBases = append(lw.loopBases, len(lw.deferScopes))
		body := lw.lowerBlock(e.Body)
		lw.loopBases = lw.loopBases[:len(lw.loopBases)-1]
		return &Loop{newNode(lw.lookupType(e), e.Origin()), body}
	case *hir.Match:
		return lw.lowerMatch(e)
	case *hir.ValueWhen:
		return lw.lowerValueWhen(e)
	case *hir.Try:
		return lw.lowerTry(e)
	case *hir.Break:
		defers := lw.exitDefers(lw.loopBases[len(lw.loopBases)-1])
		return wrapStores(defers, &Break{newNode(lw.reg.Never, e.Origin())})
	case *hir.Continue:
		defers := lw.exitDefers(lw.loopBases[len(lw.loopBases)-1])
		return wrapStores(defers, &Continue{newNode(lw.reg.Never, e.Origin())})
	case *hir.Return:
		return lw.lowerReturn(lw.lowerExpr(e.Value), false, e.Origin())
	case *hir.Call:
		return lw.lowerCall(e)
	case *hir.Construct:
		return lw.lowerConstruct(e)
	case *hir.Ident:
		return lw.lowerIdent(e)
	case *hir.FieldAccess:
		access := lw.info.FieldAccesses[e]
		switch access.Kind {
		case check.FieldAccessVariant:
			// A variant reference through the enum's name (`Color.red`,
			// `mod.Color.red`) is a constant discriminant, like the bare
			// name lowerIdent handles.
			return &IntConst{newNode(lw.lookupType(e), e.Origin()), buildVariantTag(lw.info.EnumVariantRefs[e])}
		case check.FieldAccessMember:
			member := lw.info.FieldMembers[e]
			// A member reference through a value (`f.get`) is the unbound
			// fun value, so the receiver is not evaluated.
			if fun, isFun := member.Decl.(*hir.Fun); isFun {
				if resolved, typeArgs := lw.resolveShapeTarget(e, fun.Name.Name); resolved != nil {
					return lw.lowerShapeFunValue(resolved, typeArgs, e)
				}
				return lw.lowerFunValue(fun, e)
			}
			// A module-level constant reached through its module or type
			// (`mod.answer`) inlines its initializer, like ident does.
			if global, isGlobal := member.Decl.(*hir.GlobalLet); isGlobal {
				return lw.lowerExpr(global.Value)
			}
			panic(base.Errorf("member %s as a value is not supported by mir lowering yet", e.Name))
		case check.FieldAccessEnumData:
			return lw.lowerEnumData(e, access.Index)
		case check.FieldAccessLen:
			return lw.lowerLenAccess(e)
		case check.FieldAccessField:
			var stores []Expr
			place := lw.lowerPlace(e, &stores)
			return wrapStores(stores, &Load{newNode(place.Type(), e.Origin()), place})
		case check.FieldAccessSubArena:
			panic(base.Errorf("`arena` is no value, lowerCall lowers its call (checker/lowering out of sync)"))
		default:
			panic(base.Errorf("field access kind %d has no mir lowering (checker/lowering out of sync)", access.Kind))
		}
	case *hir.RefExpr:
		var stores []Expr
		place := lw.lowerPlace(e.Place, &stores)
		return wrapStores(stores, &AddrOf{newNode(lw.lookupType(e), e.Origin()), place, e.Mut})
	case *hir.Deref:
		t := lw.lookupType(e)
		return &Load{newNode(t, e.Origin()), &DerefPlace{newNode(t, e.Origin()), lw.lowerExpr(e.Subject)}}
	case *hir.ArrayLit:
		elems := make([]Expr, 0, len(e.Elems))
		// An immutable array whose elements all render as constants is one
		// shared global, which keeps a slice of it valid beyond the
		// enclosing function. Whether gen can render an element is only
		// knowable once it is lowered, so that is settled here. An array
		// that misses out is filled in element by element, always correct
		// and only scoped to the function.
		constant := !e.Mut
		for _, el := range e.Elems {
			lowered := lw.lowerExpr(el)
			if !isConstNode(lowered) {
				constant = false
			}
			elems = append(elems, lowered)
		}
		return &ArrayMake{node: newNode(lw.lookupType(e), e.Origin()), Elems: elems, Const: constant}
	case *hir.ArrayConstruct:
		var fill Expr
		if e.Fill != nil {
			fill = lw.lowerExpr(e.Fill)
		}
		length := base.Cast[types.ArrayType](lw.lookupType(e).Kind).Length()
		return &ArrayFill{node: newNode(lw.lookupType(e), e.Origin()), Len: length, Value: fill}
	case *hir.EmptySlice:
		return &EmptySliceMake{newNode(lw.lookupType(e), e.Origin())}
	case *hir.Index:
		var stores []Expr
		place := lw.lowerPlace(e, &stores)
		return wrapStores(stores, &Load{newNode(place.Type(), e.Origin()), place})
	case *hir.SubSlice:
		return lw.lowerSubSlice(e)
	case *hir.RangeLit:
		return lw.lowerRange(e)
	case *hir.ForIn:
		return lw.lowerForIn(e)
	case *hir.IntLit:
		return &IntConst{newNode(lw.lookupType(e), e.Origin()), e.Value}
	case *hir.RuneLit:
		return &IntConst{newNode(lw.lookupType(e), e.Origin()), big.NewInt(int64(e.Value))}
	case *hir.FloatLit:
		// Pick the rounding by the checked type; see hir.FloatLit.
		t := lw.lookupType(e)
		if base.Cast[types.FloatType](t.Kind).Bits == 32 {
			return &FloatConst{newNode(t, e.Origin()), float64(*e.F32Value)}
		}
		return &FloatConst{newNode(t, e.Origin()), *e.F64Value}
	case *hir.BoolLit:
		return &BoolConst{newNode(lw.lookupType(e), e.Origin()), e.Value}
	case *hir.StrLit:
		return &StrConst{newNode(lw.lookupType(e), e.Origin()), e.Value}
	case *hir.Binary:
		if e.Op == hir.BinaryOpAnd || e.Op == hir.BinaryOpOr {
			return lw.lowerShortCircuit(e)
		}
		return &Binary{newNode(lw.lookupType(e), e.Origin()), BinOp(e.Op), lw.lowerExpr(e.LHS), lw.lowerExpr(e.RHS)}
	case *hir.Closure:
		return lw.lowerClosure(e)
	case *hir.Unary:
		return &Unary{newNode(lw.lookupType(e), e.Origin()), UnOp(e.Op), lw.lowerExpr(e.Operand)}
	default:
		panic(base.Errorf("mir lowering does not support %T yet", e))
	}
}

// lowerMatch lowers a union match into a Switch. The subject lowers once (a
// non-place subject, and the subject of a by-value union match with a guard,
// is materialized into a temporary first) and its value is the union's
// address. Arms regroup into cases by candidate chain (see Switch in
// mir.go): tags whose arm lists are identical share one case, and each case
// lowers its arms as candidates in source order, so an arm shared between
// cases lowers once per case. Bindings become fresh locals.
func (lw *mirLowerer) lowerMatch(m *hir.Match) Expr { //nolint:funlen // one linear rewrite
	cm, ok := lw.info.MatchArms[m]
	if !ok {
		panic(base.Errorf("no checked match recorded (checker/lowering out of sync)"))
	}
	var stores []Expr
	// A guard runs after the dispatch read the tag and before a later arm
	// binds, and it may assign the matched variable. A union is matched
	// through its address, so a by-value match with a guard matches a copy,
	// and every arm binds the value the dispatch saw. An enum is a scalar the
	// dispatch already holds, and a by-reference match binds the storage
	// itself.
	guarded := slices.ContainsFunc(m.Arms, func(a *hir.MatchArm) bool { return a.Guard != nil })
	var place Place
	if guarded && !cm.ByRef && cm.Enum == nil {
		place = lw.materialize(m.Subject, &stores)
	} else {
		place = lw.lowerPlace(m.Subject, &stores)
	}
	subject := &Load{newNode(lw.lookupType(m.Subject), m.Subject.Origin()), place}
	out := &Switch{node: newNode(lw.lookupType(m), m.Origin()), Subject: subject, Cases: nil, Else: nil}
	var tagOrder []int
	chains := map[int][]armStep{}
	for i, arm := range cm.Arms {
		steps := make([]armStep, 0, len(arm.Tags)+len(arm.Variants))
		for _, tag := range arm.Tags {
			steps = append(steps, armStep{
				arm: i, tag: lw.resolveTag(lw.lookupType(m.Subject), tag.Variant),
				discr: lw.buildSwitchDiscr(tag.Variants),
			})
		}
		// An enum match dispatches on discriminants directly, which the
		// checker left as variant identities (open-pool tags are assigned
		// after checking).
		for _, ref := range arm.Variants {
			steps = append(steps, armStep{arm: i, tag: int(buildVariantTag(ref).Int64()), discr: nil})
		}
		for _, step := range steps {
			if _, seen := chains[step.tag]; !seen {
				tagOrder = append(tagOrder, step.tag)
			}
			chains[step.tag] = append(chains[step.tag], step)
		}
	}
	grouped := map[int]bool{}
	for gi, tag := range tagOrder {
		if grouped[tag] {
			continue
		}
		sc := &SwitchCase{Tags: []int{tag}, Candidates: nil}
		if isPlainChain(chains[tag]) {
			for _, other := range tagOrder[gi+1:] {
				if !grouped[other] && isPlainChain(chains[other]) && areArmsEqual(chains[tag], chains[other]) {
					sc.Tags = append(sc.Tags, other)
					grouped[other] = true
				}
			}
		}
		for _, step := range chains[tag] {
			cand := lw.lowerCandidate(m.Arms[step.arm], cm.Arms[step.arm], cm.ByRef)
			cand.Discr = step.discr
			sc.Candidates = append(sc.Candidates, cand)
		}
		out.Cases = append(out.Cases, sc)
	}
	if m.Else != nil {
		out.Else = &SwitchElse{Binding: nil, BindRef: false, BindSubject: false, Body: nil}
		if cm.Else.Binding != nil {
			b := cm.Else.Binding
			local := lw.declareLocal(b.Name, lw.substType(b.Type), m.Else.Body.Origin())
			lw.localOf[b.Decl] = local
			out.Else.Binding = local
			out.Else.BindRef = cm.ByRef
			out.Else.BindSubject = cm.Else.BindsSubject
		}
		out.Else.Body = lw.lowerBlockValue(m.Else.Body)
		if out.Else.Binding != nil {
			// The binding is written in the else's head and lives for its body.
			out.Else.Binding.DeclaredIn = out.Else.Body
		}
	}
	return wrapStores(stores, out)
}

// The most values a `when` lists as Switch tags. Past it the `when` compares
// instead: a range like `0..1_000_000` is two comparisons, not a million
// tags.
const maxSwitchValues = 256

// Lower a `when` with a subject into a Switch, or into comparisons where it
// cannot be one (lowerValueChain).
//
// It is a Switch when the subject is an integer or a Bool, every pattern is a
// run of integers the checker worked out, and there are few enough of them
// to list one tag each. The subject lowers once and is the value the Switch
// dispatches on. Each value keeps the arms that may take it, in source order
// and up to the first one without a guard, and values that keep the same
// arms share a case:
//
//	when n {
//	    case 2 if g: a          -- cases[0]: tag 2, candidates a then b
//	    case 1..=3: b           -- cases[1]: tags 1 and 3, candidate b
//	    case 3: c               -- never runs: `1..=3` took 3 before it
//	    else: d
//	}
//
// An arm that never runs is not lowered, and it is noted as such (unlowered).
func (lw *mirLowerer) lowerValueWhen(w *hir.ValueWhen) Expr { //nolint:funlen // one linear rewrite
	switch lw.lookupType(w.Subject).Kind.(type) {
	case types.IntType, types.BoolType:
	default:
		return lw.lowerValueChain(w)
	}
	listed := int64(0)
	for _, arm := range w.Arms {
		for _, p := range arm.Patterns {
			ints, known := lw.info.PatternInts[p]
			if !known || !ints.Lo.IsInt64() || !ints.Hi.IsInt64() {
				return lw.lowerValueChain(w)
			}
			more := new(big.Int).Sub(ints.Hi, ints.Lo)
			if !more.IsInt64() || more.Int64() >= maxSwitchValues {
				return lw.lowerValueChain(w)
			}
			listed += more.Int64() + 1
			if listed > maxSwitchValues {
				return lw.lowerValueChain(w)
			}
		}
	}
	var stores []Expr
	place := lw.lowerPlace(w.Subject, &stores)
	subject := &Load{newNode(lw.lookupType(w.Subject), w.Subject.Origin()), place}
	out := &Switch{node: newNode(lw.lookupType(w), w.Origin()), Subject: subject, Cases: nil, Else: nil}
	// arms holds, per value, the indexes of the arms that may take it.
	var tagOrder []int
	arms := map[int][]int{}
	for i, arm := range w.Arms {
		for _, p := range arm.Patterns {
			ints := lw.info.PatternInts[p]
			// Counted by distance: a tag counted up to the largest Int would
			// have nothing left to stop at.
			for n := int64(0); n <= ints.Hi.Int64()-ints.Lo.Int64(); n++ {
				tag := int(ints.Lo.Int64() + n)
				taken, seen := arms[tag]
				// An arm without a guard takes its values whatever happens, so
				// no arm written after it runs for them.
				if seen && w.Arms[taken[len(taken)-1]].Guard == nil {
					continue
				}
				if !seen {
					tagOrder = append(tagOrder, tag)
				}
				arms[tag] = append(taken, i)
			}
		}
	}
	for i, arm := range w.Arms {
		runs := slices.ContainsFunc(tagOrder, func(tag int) bool { return slices.Contains(arms[tag], i) })
		if runs {
			continue
		}
		if arm.Guard != nil {
			lw.unlowered[arm.Guard.Span()] = true
		}
		lw.unlowered[arm.Body.Span()] = true
	}
	grouped := map[int]bool{}
	for gi, tag := range tagOrder {
		if grouped[tag] {
			continue
		}
		sc := &SwitchCase{Tags: []int{tag}, Candidates: nil}
		for _, other := range tagOrder[gi+1:] {
			if !grouped[other] && slices.Equal(arms[tag], arms[other]) {
				sc.Tags = append(sc.Tags, other)
				grouped[other] = true
			}
		}
		for _, i := range arms[tag] {
			arm := w.Arms[i]
			var guard Expr
			if arm.Guard != nil {
				guard = lw.lowerExpr(arm.Guard)
			}
			sc.Candidates = append(sc.Candidates, &SwitchCandidate{
				Binding: nil, BindRef: false, BindSubject: false, Discr: nil,
				Guard: guard, Body: lw.lowerBlockValue(arm.Body),
			})
		}
		out.Cases = append(out.Cases, sc)
	}
	if w.Else != nil {
		out.Else = &SwitchElse{Binding: nil, BindRef: false, BindSubject: false, Body: lw.lowerBlockValue(w.Else)}
	}
	return wrapStores(stores, out)
}

// Lower a `when` with a subject into comparisons, one arm after the other.
//
//	when s {                   let t = s
//	case "GET" or "HEAD": a    if t == "GET" or t == "HEAD" { a }
//	case "PUT" if g: b     =>  else if t == "PUT" and g { b }
//	else: c                    else { c }
//	}
//
// The subject is evaluated once, into a temporary every comparison reads. A
// pattern compares as it is written: a plain one with `==`, a range with `>=`
// and then `<` or `<=`. A `when` with no else is exhaustive, so its last arm
// takes whatever the arms before it left and is not tested.
func (lw *mirLowerer) lowerValueChain(w *hir.ValueWhen) Expr {
	var stores []Expr
	place := lw.materialize(w.Subject, &stores)
	subject := func() Expr { return &Load{newNode(place.Type(), w.Subject.Origin()), place} }
	t := newNode(lw.lookupType(w), w.Origin())
	b := newNode(lw.reg.Bool, w.Origin())
	conds := make([]Expr, len(w.Arms))
	bodies := make([]*Block, len(w.Arms))
	for i, arm := range w.Arms {
		for _, p := range arm.Patterns {
			var test Expr
			if p.Hi == nil {
				test = &Binary{b, BinOpEq, subject(), lw.lowerExpr(p.Lo)}
			} else {
				below := BinOpLt
				if p.Inclusive {
					below = BinOpLte
				}
				test = buildBoth(b,
					&Binary{b, BinOpGte, subject(), lw.lowerExpr(p.Lo)},
					&Binary{b, below, subject(), lw.lowerExpr(p.Hi)},
				)
			}
			if conds[i] == nil {
				conds[i] = test
				continue
			}
			conds[i] = buildEither(b, conds[i], test)
		}
		if arm.Guard != nil {
			conds[i] = buildBoth(b, conds[i], lw.lowerExpr(arm.Guard))
		}
		bodies[i] = lw.lowerBlockValue(arm.Body)
	}
	// The chain nests from the last tested arm outward, each arm's else
	// holding everything after it.
	tested := len(w.Arms)
	var rest *Block
	if w.Else != nil {
		rest = lw.lowerBlockValue(w.Else)
	} else {
		tested--
		rest = bodies[tested]
	}
	chain := Expr(rest)
	for i := tested - 1; i >= 0; i-- {
		chain = &If{node: t, Cond: conds[i], Then: bodies[i], Else: rest}
		rest = &Block{node: t, Exprs: []Expr{chain}, Scope: false}
	}
	return wrapStores(stores, chain)
}

// armStep is one arm's claim on one dispatch tag: the arm's index, the tag,
// and the discriminant test the arm adds on top of it (nil for an arm that
// takes the whole variant).
type armStep struct {
	arm   int
	tag   int
	discr *SwitchDiscr
}

// isPlainChain reports whether every arm in a tag's chain takes the whole
// variant. Only such tags may share a case: a chain with a discriminant test
// means the test belongs to one specific tag's payload.
func isPlainChain(chain []armStep) bool {
	for _, step := range chain {
		if step.discr != nil {
			return false
		}
	}
	return true
}

// areArmsEqual reports whether two tag chains run the same arms in the same
// order, which is what lets the tags share one case.
func areArmsEqual(a []armStep, b []armStep) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].arm != b[i].arm {
			return false
		}
	}
	return true
}

// buildSwitchDiscr builds a candidate's discriminant test from the enum variants
// its pattern named, nil when the pattern named none and takes the whole
// union variant.
func (lw *mirLowerer) buildSwitchDiscr(variants []check.EnumVariantRef) *SwitchDiscr {
	if len(variants) == 0 {
		return nil
	}
	out := &SwitchDiscr{Enum: variants[0].Enum, Values: make([]int, 0, len(variants))}
	for _, ref := range variants {
		out.Values = append(out.Values, int(buildVariantTag(ref).Int64()))
	}
	return out
}

// lowerTry lowers a try into a one-case Switch. The success case binds the
// matched variant's value and yields it. The else takes everything the
// success case leaves: the user's else body, or the synthesized failure path,
// which returns the error value (wrapped into the enclosing return type where
// the checker recorded it), duplicating armed defers like any return.
func (lw *mirLowerer) lowerTry(t *hir.Try) Expr {
	ct, ok := lw.info.Tries[t]
	if !ok {
		panic(base.Errorf("no checked try recorded (checker/lowering out of sync)"))
	}
	origin := t.Origin()
	var stores []Expr
	place := lw.lowerPlace(t.Subject, &stores)
	subject := &Load{newNode(lw.lookupType(t.Subject), t.Subject.Origin()), place}
	out := &Switch{node: newNode(lw.lookupType(t), origin), Subject: subject, Cases: nil, Else: nil}
	// The success and error locals anchor at the subject: they hold what it
	// produced, and every trace line about them points there.
	successLocal := lw.declareLocal("__try", lw.substType(ct.SuccessType), t.Subject.Origin())
	successPlace := &LocalPlace{newNode(successLocal.Type, origin), successLocal}
	cand := &SwitchCandidate{
		Binding: successLocal, BindRef: false, BindSubject: false, Discr: nil, Guard: nil,
		Body: &Block{
			node:  newNode(successLocal.Type, origin),
			Exprs: []Expr{&Load{newNode(successLocal.Type, origin), successPlace}},
			Scope: true,
		},
	}
	var tags []int
	if ct.Enum != nil {
		for _, ref := range ct.Variants {
			tags = append(tags, int(buildVariantTag(ref).Int64()))
		}
	} else {
		tags = []int{lw.resolveTag(lw.lookupType(t.Subject), ct.Tag.Variant)}
		cand.Discr = lw.buildSwitchDiscr(ct.Tag.Variants)
	}
	successLocal.DeclaredIn = cand.Body
	out.Cases = []*SwitchCase{{Tags: tags, Candidates: []*SwitchCandidate{cand}}}
	out.Else = &SwitchElse{Binding: nil, BindRef: false, BindSubject: false, Body: nil}
	if t.Else != nil {
		if ct.ElseBinding != nil {
			local := lw.declareLocal(ct.ElseBinding.Name, lw.substType(ct.ElseBinding.Type), t.Else.Body.Origin())
			lw.localOf[ct.ElseBinding.Decl] = local
			out.Else.Binding = local
			out.Else.BindSubject = ct.ErrBindsSubject
		}
		out.Else.Body = lw.lowerBlockValue(t.Else.Body)
		if out.Else.Binding != nil {
			out.Else.Binding.DeclaredIn = out.Else.Body
		}
		return wrapStores(stores, out)
	}
	errLocal := lw.declareLocal("__try_e", lw.substType(ct.ErrType), t.Subject.Origin())
	out.Else.Binding = errLocal
	out.Else.BindSubject = ct.ErrBindsSubject
	errPlace := &LocalPlace{newNode(errLocal.Type, origin), errLocal}
	value := Expr(&Load{newNode(errLocal.Type, origin), errPlace})
	if ct.PropagateWrap != nil {
		value = lw.lowerUnionMake(*ct.PropagateWrap, value, origin)
	}
	out.Else.Body = &Block{
		node: newNode(lw.reg.Never, origin), Exprs: []Expr{lw.lowerReturn(value, true, origin)}, Scope: true,
	}
	errLocal.DeclaredIn = out.Else.Body
	return wrapStores(stores, out)
}

// lowerCandidate lowers one arm for one switch case, creating the binding local
// before guard and body so both resolve it.
func (lw *mirLowerer) lowerCandidate(arm *hir.MatchArm, ca check.CheckedMatchArm, byRef bool) *SwitchCandidate {
	out := &SwitchCandidate{Binding: nil, BindRef: false, BindSubject: false, Discr: nil, Guard: nil, Body: nil}
	if ca.Binding != nil {
		local := lw.declareLocal(ca.Binding.Name, lw.substType(ca.Binding.Type), arm.Body.Origin())
		lw.localOf[ca.Binding.Decl] = local
		out.Binding = local
		out.BindRef = byRef
		out.BindSubject = ca.BindsSubject
	}
	if arm.Guard != nil {
		out.Guard = lw.lowerExpr(arm.Guard)
	}
	out.Body = lw.lowerBlockValue(arm.Body)
	if out.Binding != nil {
		// The binding is written in the arm's head and lives for its body.
		out.Binding.DeclaredIn = out.Body
	}
	return out
}

// lowerReturn builds the return of an already-lowered value. With armed
// defers the return duplicates every scope's pending bodies between
// evaluating the value and returning it: the value is computed before any
// defer body runs, so a defer mutating a variable the value read does not
// change what is returned. A void value still evaluates first for its
// effects; a never value diverges, leaving the duplicated bodies dead.
// propagates marks the return a try's failure path synthesizes: the error
// leaving here is only being forwarded.
func (lw *mirLowerer) lowerReturn(value Expr, propagates bool, at base.Origin) Expr {
	defers := lw.exitDefers(0)
	if len(defers) == 0 {
		return &Return{newNode(lw.reg.Never, at), value, propagates}
	}
	never := newNode(lw.reg.Never, at)
	switch value.Type().Kind.(type) {
	case types.VoidType, types.NeverType:
		exprs := append([]Expr{value}, defers...)
		void := &Block{node: newNode(lw.reg.Void, at), Exprs: nil, Scope: false}
		return &Block{node: never, Exprs: append(exprs, &Return{never, void, propagates}), Scope: false}
	}
	local := lw.declareTemp(value.Type(), value.Origin())
	place := &LocalPlace{newNode(local.Type, value.Origin()), local}
	exprs := make([]Expr, 0, len(defers)+2)
	exprs = append(exprs, &Store{node: newNode(lw.reg.Void, at), Place: place, Value: value})
	exprs = append(exprs, defers...)
	exprs = append(exprs, &Return{never, &Load{newNode(local.Type, value.Origin()), place}, propagates})
	return &Block{node: never, Exprs: exprs, Scope: false}
}

// Lower `and`/`or`.
//
// Short-circuiting is control flow, so MIR has no operator for it. Every
// synthesized node carries the origin of the whole binary expression.
func (lw *mirLowerer) lowerShortCircuit(e *hir.Binary) *If {
	b := newNode(lw.reg.Bool, e.Origin())
	lhs, rhs := lw.lowerExpr(e.LHS), lw.lowerExpr(e.RHS)
	if e.Op == hir.BinaryOpAnd {
		return buildBoth(b, lhs, rhs)
	}
	return buildEither(b, lhs, rhs)
}

// Build `x and y`, which evaluates y only when x holds.
//
//	x and y  =>  if x { y } else { false }
//
// b is the Bool-typed node every part of the result carries.
func buildBoth(b node, x Expr, y Expr) *If {
	return &If{
		node: b,
		Cond: x,
		Then: &Block{node: b, Exprs: []Expr{y}, Scope: false},
		Else: &Block{node: b, Exprs: []Expr{&BoolConst{b, false}}, Scope: false},
	}
}

// Build `x or y`, which evaluates y only when x does not hold.
//
//	x or y  =>  if x { true } else { y }
//
// b is the Bool-typed node every part of the result carries.
func buildEither(b node, x Expr, y Expr) *If {
	return &If{
		node: b,
		Cond: x,
		Then: &Block{node: b, Exprs: []Expr{&BoolConst{b, true}}, Scope: false},
		Else: &Block{node: b, Exprs: []Expr{y}, Scope: false},
	}
}

// lowerCompoundAssign lowers `place op= value`. The place is evaluated once,
// before the value: its address is bound to a local, and the read of the old
// value and the store of the result both go through that local.
//
//	xs[i] += f()  =>  { let a = &mut xs[i]  a.* = a.* + f() }
func (lw *mirLowerer) lowerCompoundAssign(e *hir.Assign, place Place) Expr {
	at := e.Origin()
	elem := place.Type()
	ref := lw.reg.Ref(elem, true, at)
	addr := lw.declareTemp(ref, at)
	through := func() Place {
		return &DerefPlace{newNode(elem, at), &Load{newNode(ref, at), &LocalPlace{newNode(ref, at), addr}}}
	}
	bind := &Store{
		node:  newNode(lw.reg.Void, at),
		Place: &LocalPlace{newNode(ref, at), addr},
		Value: &AddrOf{newNode(ref, at), place, true},
	}
	store := &Store{
		node:  newNode(lw.reg.Void, at),
		Place: through(),
		Value: &Binary{newNode(elem, at), BinOp(e.Op), &Load{newNode(elem, at), through()}, lw.lowerExpr(e.Value)},
	}
	return &Block{node: newNode(lw.reg.Void, at), Exprs: []Expr{bind, store}, Scope: false}
}

// lowerPlace lowers a place expression: an Ident names a local slot, a
// FieldAccess selects a field of its subject's place (through one ref level,
// which the checker allowed), a Deref follows a reference value. Any other
// expression is a temporary (a call result, a literal): it is materialized
// into a fresh local whose initializing Store is appended to *stores, which
// the caller emits before the place is used. Assignment targets pass nil:
// the checker guarantees those are real places.
func (lw *mirLowerer) lowerPlace(e hir.Expr, stores *[]Expr) Place {
	switch e := e.(type) {
	case *hir.Ident:
		if _, isVariant := lw.info.EnumVariantRefs[e]; isVariant {
			// A variant reference is a constant, not storage.
			return lw.materialize(e, stores)
		}
		binding, ok := lw.info.Bindings[e]
		if !ok {
			panic(base.Errorf("unresolved ident %q reached mir lowering", e.Name))
		}
		if place, hasPlace := lw.lowerBindingPlace(binding.Decl, e.Origin()); hasPlace {
			return place
		}
		// A module-level let's value inlines at every use (see ident), but as
		// a place it needs an address that outlives every function.
		if global, isGlobal := binding.Decl.(*hir.GlobalLet); isGlobal {
			return lw.lowerGlobalPlace(global, e.Origin())
		}
		return lw.materialize(e, stores)
	case *hir.FieldAccess:
		access, resolved := lw.info.FieldAccesses[e]
		if !resolved {
			panic(base.Errorf("field access .%s has no verdict (checker/lowering out of sync)", e.Name))
		}
		if access.Kind == check.FieldAccessMember {
			// A member reached through a module or type is a fun value or a
			// module-level constant; only the constant has storage.
			if global, isGlobal := lw.info.FieldMembers[e].Decl.(*hir.GlobalLet); isGlobal {
				return lw.lowerGlobalPlace(global, e.Origin())
			}
		}
		if access.Kind != check.FieldAccessField {
			// A fun value, a variant reference, a length and an enum's
			// associated data are values, not storage.
			return lw.materialize(e, stores)
		}
		bp := lw.lowerSubjectPlace(e.Subject, stores)
		st := base.Cast[types.StructType](bp.Type().Kind)
		return &FieldPlace{newNode(st.Fields[access.Index].Type, e.Origin()), bp, access.Index}
	case *hir.Deref:
		t := lw.lookupType(e)
		return &DerefPlace{newNode(t, e.Origin()), lw.lowerExpr(e.Subject)}
	case *hir.Index:
		bp := lw.lowerSubjectPlace(e.Subject, stores)
		return &IndexPlace{
			node:      newNode(lw.lookupType(e), e.Origin()),
			Base:      bp,
			Index:     lw.lowerExpr(e.Index),
			Unchecked: false,
		}
	default:
		return lw.materialize(e, stores)
	}
}

// materialize evaluates a non-place expression (a call result, a literal, an
// enum member read) into a fresh local so it can be used as a place; the
// initializing Store is appended to *stores. Assignment targets pass nil
// stores: the checker guarantees those are real places.
func (lw *mirLowerer) materialize(e hir.Expr, stores *[]Expr) Place {
	if stores == nil {
		panic(base.Errorf("%T is not a place (checker/lowering out of sync)", e))
	}
	t := lw.lookupType(e)
	local := lw.declareTemp(t, e.Origin())
	place := &LocalPlace{newNode(t, e.Origin()), local}
	*stores = append(*stores, &Store{node: newNode(lw.reg.Void, e.Origin()), Place: place, Value: lw.lowerExpr(e)})
	return place
}

// wrapStores prepends statements (materialization stores, duplicated defer
// bodies) to result in a block, so they evaluate right before it. No
// statements means no wrapping.
func wrapStores(stores []Expr, result Expr) Expr {
	if len(stores) == 0 {
		return result
	}
	return &Block{node: newNode(result.Type(), result.Origin()), Exprs: append(stores, result), Scope: false}
}

// lowerSubjectPlace lowers an access subject to the place it denotes,
// looking through one recorded reference level: field, index and subslice
// access through a `&`/`&mut` subject reads the referenced storage.
func (lw *mirLowerer) lowerSubjectPlace(subject hir.Expr, stores *[]Expr) Place {
	if ref, isRef := lw.lookupType(subject).Kind.(types.RefType); isRef {
		return &DerefPlace{newNode(ref.Elem, subject.Origin()), lw.lowerExpr(subject)}
	}
	return lw.lowerPlace(subject, stores)
}

// lowerSubjectValue lowers an access subject to its plain value, loading
// through one recorded reference level: `len` and enum associated data read
// the value however the subject holds it.
func (lw *mirLowerer) lowerSubjectValue(subject hir.Expr) Expr {
	value := lw.lowerExpr(subject)
	if ref, isRef := lw.lookupType(subject).Kind.(types.RefType); isRef {
		value = &Load{newNode(ref.Elem, subject.Origin()), &DerefPlace{newNode(ref.Elem, subject.Origin()), value}}
	}
	return value
}

// lowerLenAccess lowers `xs.len` on an array or slice.
func (lw *mirLowerer) lowerLenAccess(e *hir.FieldAccess) Expr {
	return &Len{node: newNode(lw.lookupType(e), e.Origin()), Value: lw.lowerSubjectValue(e.Subject)}
}

// lowerSubSlice lowers `xs[lo..hi]` into SliceMake with every default filled in:
// a missing Lo is 0, a missing Hi is the base's length, and an inclusive
// `..=` becomes Hi + 1, an ordinary checked-family Binary add, so an upper
// bound at Int max panics under the overflow policy like any surface `+`.
// The subject lowers to its place, through one reference level, and Base
// loads it. A slice whose Hi is left out is read once into a temporary that
// Base and Hi both read, so an index or a call in the subject runs once and
// Lo cannot change the slice Hi measures. An array literal bypasses the
// place and stays a direct value so a constant-promoted literal is sliced
// where it lives (its shared global) instead of through a stack copy.
func (lw *mirLowerer) lowerSubSlice(e *hir.SubSlice) Expr {
	subjT := lw.lookupType(e.Subject)
	container := subjT
	if ref, isRef := subjT.Kind.(types.RefType); isRef {
		container = ref.Elem
	}
	var stores []Expr
	var base Expr
	if _, isLit := e.Subject.(*hir.ArrayLit); isLit {
		base = lw.lowerExpr(e.Subject)
	} else {
		base = &Load{newNode(container, e.Subject.Origin()), lw.lowerSubjectPlace(e.Subject, &stores)}
	}
	intT, _ := lw.reg.Builtin("Int")
	var lo Expr = &IntConst{newNode(intT, e.Origin()), big.NewInt(0)}
	if e.Range.Lo != nil {
		lo = lw.lowerExpr(e.Range.Lo)
	}
	var hi Expr
	switch e.Range.Hi {
	case nil:
		if arr, isArray := container.Kind.(types.ArrayType); isArray {
			hi = &IntConst{newNode(intT, e.Origin()), big.NewInt(arr.Length())}
		} else {
			at := e.Subject.Origin()
			header := lw.declareTemp(container, at)
			stores = append(stores, &Store{
				node: newNode(lw.reg.Void, at), Place: &LocalPlace{newNode(container, at), header}, Value: base,
			})
			base = &Load{newNode(container, at), &LocalPlace{newNode(container, at), header}}
			hi = &Len{
				node:  newNode(intT, e.Origin()),
				Value: &Load{newNode(container, at), &LocalPlace{newNode(container, at), header}},
			}
		}
	default:
		hi = lw.lowerExpr(e.Range.Hi)
		if e.Range.Inclusive {
			one := &IntConst{newNode(intT, e.Origin()), big.NewInt(1)}
			hi = &Binary{newNode(intT, e.Origin()), BinOpAdd, hi, one}
		}
	}
	return wrapStores(stores, &SliceMake{node: newNode(lw.lookupType(e), e.Origin()), Base: base, Lo: lo, Hi: hi})
}

// lowerRange lowers a range value `a..b` to construction of the prelude's
// Range struct {start, end}. end is exclusive, so an inclusive `..=` bound
// becomes Hi + 1 (`(1..=3).end` is 4), an ordinary
// checked-family Binary add, so an upper bound at Int max panics under the
// overflow policy like any surface `+`. A range value always has both
// bounds; open bounds parse only inside a subslice, which subSlice consumed.
func (lw *mirLowerer) lowerRange(e *hir.RangeLit) Expr {
	lo := lw.lowerExpr(e.Lo)
	hi := lw.lowerExpr(e.Hi)
	if e.Inclusive {
		one := &IntConst{newNode(hi.Type(), e.Origin()), big.NewInt(1)}
		hi = &Binary{newNode(hi.Type(), e.Origin()), BinOpAdd, hi, one}
	}
	return &StructMake{newNode(lw.lookupType(e), e.Origin()), []Expr{lo, hi}}
}

// lowerForIn rewrites `for x, i in xs` over an array or slice into the canonical
// index loop; ForIn does not survive into MIR. The counter starts at -1 and
// increments at the top of the loop body, so `continue` re-enters through
// the increment:
//
//	for {
//	    i = i + 1
//	    if i < xs.len {
//	        x = xs[i]      // & / &mut bindings take the element address
//	        <body>
//	    } else {
//	        break
//	    }
//	}
//
// The element access is Unchecked: the counter is bounded by the very
// length the check would test. An array is iterated in its storage, through
// an address taken once before the loop (a `&mut` binding writes elements in
// place). A slice's header is copied into a private temporary first. Either
// way the iterand is evaluated once, so an index or a call in it runs once,
// and reassigning the iterated variable, or what selected it, inside the
// body does not redirect the loop.
func (lw *mirLowerer) lowerForIn(e *hir.ForIn) Expr { //nolint:funlen // one linear rewrite
	cf, ok := lw.info.ForIns[e]
	if !ok {
		panic(base.Errorf("no checked for-in recorded (checker/lowering out of sync)"))
	}
	iterT := lw.lookupType(e.Iter)
	if cf.Form == check.ForInIterator {
		return lw.lowerForInIter(e, cf, iterT)
	}
	stores := make([]Expr, 0, 3) // the iterand's temporaries and the counter init
	void := lw.reg.Void
	origin := e.Origin()
	var elemT *types.Type
	var iterPlace Place
	if cf.Form == check.ForInArray {
		elemT = base.Cast[types.ArrayType](iterT.Kind).Elem
		place := lw.lowerPlace(e.Iter, &stores)
		mut := e.Ref && e.Mut
		ref := lw.reg.Ref(iterT, mut, origin)
		addr := lw.declareTemp(ref, origin)
		stores = append(stores, &Store{
			node: newNode(void, origin), Place: &LocalPlace{newNode(ref, origin), addr},
			Value: &AddrOf{newNode(ref, origin), place, mut},
		})
		iterPlace = &DerefPlace{
			newNode(iterT, origin),
			&Load{newNode(ref, origin), &LocalPlace{newNode(ref, origin), addr}},
		}
	} else {
		elemT = base.Cast[types.SliceType](iterT.Kind).Elem
		iterPlace = lw.materialize(e.Iter, &stores)
	}
	intT, _ := lw.reg.Builtin("Int")
	var idxLocal *Local
	if cf.Index != nil {
		idxLocal = lw.declareLocal(cf.Index.Name, cf.Index.Type, origin)
		lw.localOf[cf.Index.Decl] = idxLocal
	} else {
		idxLocal = lw.declareTemp(intT, origin)
	}
	elemLocal := lw.declareLocal(cf.Elem.Name, lw.substType(cf.Elem.Type), origin)
	lw.localOf[cf.Elem.Decl] = elemLocal
	idxPlace := func() *LocalPlace { return &LocalPlace{newNode(intT, origin), idxLocal} }
	loadIdx := func() Expr { return &Load{newNode(intT, origin), idxPlace()} }
	stores = append(stores, &Store{
		node: newNode(void, origin), Place: idxPlace(), Value: &IntConst{newNode(intT, origin), big.NewInt(-1)},
	})
	one := &IntConst{newNode(intT, origin), big.NewInt(1)}
	incr := &Store{
		node: newNode(void, origin), Place: idxPlace(),
		Value: &Binary{newNode(intT, origin), BinOpAdd, loadIdx(), one},
	}
	length := &Len{node: newNode(intT, origin), Value: &Load{newNode(iterPlace.Type(), origin), iterPlace}}
	cond := &Binary{newNode(lw.reg.Bool, origin), BinOpLt, loadIdx(), length}
	elemPlace := &IndexPlace{node: newNode(elemT, origin), Base: iterPlace, Index: loadIdx(), Unchecked: true}
	var bindValue Expr
	if e.Ref {
		bindValue = &AddrOf{newNode(elemLocal.Type, origin), elemPlace, e.Mut}
	} else {
		bindValue = &Load{newNode(elemT, origin), elemPlace}
	}
	bind := &Store{
		node: newNode(void, origin), Place: &LocalPlace{newNode(elemLocal.Type, origin), elemLocal}, Value: bindValue,
	}
	lw.loopBases = append(lw.loopBases, len(lw.deferScopes))
	body := lw.lowerBlock(e.Body)
	lw.loopBases = lw.loopBases[:len(lw.loopBases)-1]
	// Both bindings are written in the loop's head and live for its body,
	// however the rewrite places their slots: the counter is stepped in the
	// loop itself so that `continue` still counts the iteration.
	elemLocal.DeclaredIn, idxLocal.DeclaredIn = body, body
	body.Exprs = append([]Expr{bind}, body.Exprs...)
	never := lw.reg.Never
	breakBlock := &Block{node: newNode(never, origin), Exprs: []Expr{&Break{newNode(never, origin)}}, Scope: false}
	ifNode := &If{node: newNode(void, origin), Cond: cond, Then: body, Else: breakBlock}
	loop := &Loop{newNode(void, origin), &Block{node: newNode(void, origin), Exprs: []Expr{incr, ifNode}, Scope: false}}
	return wrapStores(stores, loop)
}

// lowerForInIter rewrites `for x, i in it` over an iterator into the canonical
// next() loop; like the array form, ForIn does not survive into MIR. The
// loop advances the iterator itself, as if next() was called on it by hand.
// Only an iterator without a place, like a call result, gets a slot of its
// own. The optional user index is a counter that increments at the top of the
// loop, so `continue` still counts the iteration. The dispatch is an ordinary
// Switch on next()'s ?T result using the union's real tags:
//
//	i = -1
//	for {
//	    i = i + 1
//	    __opt = next(&mut it)    // a by-value receiver gets a copy
//	    switch __opt {
//	    case T: x = payload, <body>
//	    else: break
//	    }
//	}
//
// An iterator with a next_slice() gets two loops, so that LLVM can vectorize
// the inner one. The body sits in the inner loop, so a `continue` needs no
// care, and a `break` is told apart by the position it leaves behind:
//
//	for {
//	    __opt = next_slice(&mut __it)
//	    switch __opt {
//	    case []T:
//	        pos = -1
//	        for {
//	            pos = pos + 1
//	            if pos < slice.len { i = i + 1, x = slice[pos], <body> } else { break }
//	        }
//	        if pos < slice.len { break }
//	    else: break
//	    }
//	}
func (lw *mirLowerer) lowerForInIter( //nolint:funlen // one linear rewrite
	e *hir.ForIn, cf *check.CheckedForIn, iterT *types.Type,
) Expr {
	bySlice := cf.BySlice
	// A `&mut Up` is an iterator because `Up` is one. In a generic body, `iterT`
	// can be a reference to a type parameter that is a reference itself.
	for {
		ref, isRef := iterT.Kind.(types.RefType)
		if !isRef {
			break
		}
		iterT = ref.Elem
		// The iterator lives on after the loop. next_slice() would take elements
		// out of it that the body does not get after a `break`.
		bySlice = false
	}
	next, typeArgs, name := cf.Next, cf.NextTypeArgs, "next"
	if bySlice {
		next, typeArgs, name = cf.NextSlice, cf.NextSliceTypeArgs, "next_slice"
	}
	if next == nil {
		// The iterand was a type parameter: its next() dispatches through
		// the shape constraint, so the concrete method resolves here, per
		// instance, from the same member table the checker used.
		b, ok := lw.info.FindMember(lw.reg, iterT, name)
		if !ok {
			panic(base.Errorf("no %s() on %s (checker/lowering out of sync)", name, iterT))
		}
		next = base.Cast[*hir.Fun](b.Decl)
		typeArgs = lw.info.BuildMemberTypeArgs(lw.reg, next, iterT)
	}
	var target *Fun
	var sig types.FunType
	if len(typeArgs) > 0 {
		// The type args may still mention the enclosing instance's params
		// (`for x in it` inside a generic body), so they resolve here first.
		concrete := make([]*types.Type, 0, len(typeArgs))
		for _, a := range typeArgs {
			concrete = append(concrete, lw.substType(a))
		}
		target = lw.lowerInstance(next, concrete, e.Origin()).fun
		m := make(map[*types.Type]*types.Type, len(concrete))
		for i, p := range lw.info.FunTypeParams[next] {
			m[p] = concrete[i]
		}
		sig = base.Cast[types.FunType](lw.reg.Substitute(lw.info.Funs[next], m).Kind)
	} else {
		var declared bool
		target, declared = lw.funOf[next]
		if !declared {
			panic(base.Errorf("next() target %s.%s was not declared for emission", next.Owner, next.Name))
		}
		sig = lw.buildSig(next)
	}
	intT, _ := lw.reg.Builtin("Int")
	void := lw.reg.Void
	origin := e.Origin()
	self, takesRef := sig.Params[0].Kind.(types.RefType)
	stores := make([]Expr, 0, 2) // the iterand's temporary and the counter init
	iterPlace := lw.lowerPlace(e.Iter, &stores)
	if _, isLocal := iterPlace.(*LocalPlace); !isLocal {
		// The address is taken once, so an index or a call in the iterand runs once.
		ref := lw.reg.Ref(iterPlace.Type(), self.Mut, origin)
		addr := &LocalPlace{newNode(ref, origin), lw.declareTemp(ref, origin)}
		stores = append(stores, &Store{
			node: newNode(void, origin), Place: addr, Value: &AddrOf{newNode(ref, origin), iterPlace, self.Mut},
		})
		iterPlace = &DerefPlace{newNode(iterPlace.Type(), origin), &Load{newNode(ref, origin), addr}}
	}
	for iterPlace.Type() != iterT {
		ref := base.Cast[types.RefType](iterPlace.Type().Kind)
		iterPlace = &DerefPlace{newNode(ref.Elem, origin), &Load{newNode(iterPlace.Type(), origin), iterPlace}}
	}
	var idxLocal *Local
	if cf.Index != nil {
		idxLocal = lw.declareLocal(cf.Index.Name, cf.Index.Type, origin)
		lw.localOf[cf.Index.Decl] = idxLocal
	}
	// The element is what the concrete next() yields, and the tag is where
	// that sits among its result's variants. Both are read off the resolved
	// method: under a bare shape constraint (`fun count<I Iter>`) nothing
	// binds the shape's own element param, and an instance can leave fewer
	// variants than the declaration wrote, when two of them become one type.
	yieldT := base.Cast[types.UnionType](sig.Return.Kind).TypeArgs[0]
	tag := lw.resolveTag(sig.Return, yieldT)
	elemT := yieldT
	if bySlice {
		elemT = base.Cast[types.SliceType](yieldT.Kind).Elem
	}
	elemLocal := lw.declareLocal(cf.Elem.Name, elemT, origin)
	lw.localOf[cf.Elem.Decl] = elemLocal
	var incr []Expr
	if idxLocal != nil {
		idxPlace := func() *LocalPlace { return &LocalPlace{newNode(intT, origin), idxLocal} }
		stores = append(stores, &Store{
			node: newNode(void, origin), Place: idxPlace(), Value: &IntConst{newNode(intT, origin), big.NewInt(-1)},
		})
		one := &IntConst{newNode(intT, origin), big.NewInt(1)}
		incr = append(incr, &Store{
			node: newNode(void, origin), Place: idxPlace(),
			Value: &Binary{newNode(intT, origin), BinOpAdd, &Load{newNode(intT, origin), idxPlace()}, one},
		})
	}
	var recv Expr
	if takesRef {
		recv = &AddrOf{newNode(sig.Params[0], origin), iterPlace, self.Mut}
	} else {
		recv = &Load{newNode(iterT, origin), iterPlace}
	}
	optLocal := lw.declareTemp(sig.Return, origin)
	optPlace := &LocalPlace{newNode(sig.Return, origin), optLocal}
	advance := &Store{
		node:  newNode(void, origin),
		Place: optPlace,
		Value: &Call{node: newNode(sig.Return, origin), Fun: target, Args: []Expr{recv}},
	}
	lw.loopBases = append(lw.loopBases, len(lw.deferScopes))
	body := lw.lowerBlock(e.Body)
	lw.loopBases = lw.loopBases[:len(lw.loopBases)-1]
	// Like the array form: written in the head, alive for the body.
	elemLocal.DeclaredIn = body
	if idxLocal != nil {
		idxLocal.DeclaredIn = body
	}
	never := lw.reg.Never
	breakBlock := func() *Block {
		return &Block{node: newNode(never, origin), Exprs: []Expr{&Break{newNode(never, origin)}}, Scope: false}
	}
	// What the switch binds and runs: the element and the body, or one slice of
	// elements and the loop over it.
	bound := elemLocal
	loopExprs := slices.Concat(incr, []Expr{advance})
	if bySlice {
		bound = lw.declareTemp(yieldT, origin)
		posLocal := lw.declareTemp(intT, origin)
		posPlace := func() *LocalPlace { return &LocalPlace{newNode(intT, origin), posLocal} }
		loadPos := func() Expr { return &Load{newNode(intT, origin), posPlace()} }
		slicePlace := &LocalPlace{newNode(yieldT, origin), bound}
		inSlice := func() Expr {
			length := &Len{node: newNode(intT, origin), Value: &Load{newNode(yieldT, origin), slicePlace}}
			return &Binary{newNode(lw.reg.Bool, origin), BinOpLt, loadPos(), length}
		}
		bind := &Store{
			node: newNode(void, origin), Place: &LocalPlace{newNode(elemT, origin), elemLocal},
			Value: &Load{newNode(elemT, origin), &IndexPlace{
				node: newNode(elemT, origin), Base: slicePlace, Index: loadPos(), Unchecked: true,
			}},
		}
		body.Exprs = slices.Concat(incr, []Expr{bind}, body.Exprs)
		one := &IntConst{newNode(intT, origin), big.NewInt(1)}
		step := &Store{
			node: newNode(void, origin), Place: posPlace(),
			Value: &Binary{newNode(intT, origin), BinOpAdd, loadPos(), one},
		}
		walk := &If{node: newNode(void, origin), Cond: inSlice(), Then: body, Else: breakBlock()}
		start := &Store{
			node: newNode(void, origin), Place: posPlace(), Value: &IntConst{newNode(intT, origin), big.NewInt(-1)},
		}
		inner := &Loop{
			newNode(void, origin),
			&Block{node: newNode(void, origin), Exprs: []Expr{step, walk}, Scope: false},
		}
		empty := &Block{node: newNode(void, origin), Exprs: nil, Scope: false}
		// A `break` in the body leaves the inner loop before the end of the slice.
		leave := &If{node: newNode(void, origin), Cond: inSlice(), Then: breakBlock(), Else: empty}
		body = &Block{node: newNode(void, origin), Exprs: []Expr{start, inner, leave}, Scope: false}
		loopExprs = []Expr{advance}
	}
	loopExprs = append(loopExprs, &Switch{
		node:    newNode(void, origin),
		Subject: &Load{newNode(sig.Return, origin), optPlace},
		Cases: []*SwitchCase{{
			Tags: []int{tag},
			Candidates: []*SwitchCandidate{
				{Binding: bound, BindRef: false, BindSubject: false, Guard: nil, Body: body},
			},
		}},
		Else: &SwitchElse{Binding: nil, BindRef: false, BindSubject: false, Body: breakBlock()},
	})
	loop := &Loop{newNode(void, origin), &Block{node: newNode(void, origin), Exprs: loopExprs, Scope: false}}
	return wrapStores(stores, loop)
}

// declareTemp creates a local for a materialized temporary (__f0, __f1, ...).
func (lw *mirLowerer) declareTemp(t *types.Type, origin base.Origin) *Local {
	local := lw.declareLocal(fmt.Sprintf("__f%d", lw.temps), t, origin)
	lw.temps++
	return local
}

// lowerIdent lowers a name use: an enum variant reference (a constant
// discriminant), a local slot read, a module-level constant (`I8.min_value`,
// inlined by lowering its initializer), a function used as a value, or
// `void` used as a value (nothing).
func (lw *mirLowerer) lowerIdent(e *hir.Ident) Expr {
	if ref, isVariant := lw.info.EnumVariantRefs[e]; isVariant {
		return &IntConst{newNode(lw.lookupType(e), e.Origin()), buildVariantTag(ref)}
	}
	binding, ok := lw.info.Bindings[e]
	if !ok {
		panic(base.Errorf("unresolved ident %q reached mir lowering", e.Name))
	}
	if place, hasPlace := lw.lowerBindingPlace(binding.Decl, e.Origin()); hasPlace {
		return &Load{newNode(place.Type(), e.Origin()), place}
	}
	if global, isGlobal := binding.Decl.(*hir.GlobalLet); isGlobal {
		return lw.lowerExpr(global.Value)
	}
	if _, isParam := binding.Decl.(*hir.TypeParam); isParam {
		// A value parameter is the constant this instance was made with.
		value := base.Cast[types.ValueType](lw.substType(binding.Type).Kind).Value
		return &IntConst{newNode(lw.lookupType(e), e.Origin()), value}
	}
	if fun, isFun := binding.Decl.(*hir.Fun); isFun {
		if resolved, _ := lw.resolveShapeTarget(e, fun.Name.Name); resolved != nil {
			fun = resolved
		}
		return lw.lowerFunValue(fun, e)
	}
	if binding.Type == lw.reg.Void {
		return &Block{node: newNode(lw.reg.Void, e.Origin()), Exprs: nil, Scope: false}
	}
	panic(base.Errorf("ident %q names a %T, which mir lowering does not support yet", e.Name, binding.Decl))
}

// buildVariantTag reads a variant's assigned discriminant off its enum type.
func buildVariantTag(ref check.EnumVariantRef) *big.Int {
	return base.Cast[types.EnumType](ref.Enum.Kind).Variants[ref.Variant].Tag
}

// lowerEnumData lowers a field access on an enum value (or a reference to one)
// into a read of field in the family's associated-data table.
func (lw *mirLowerer) lowerEnumData(e *hir.FieldAccess, field int) Expr {
	return &EnumData{node: newNode(lw.lookupType(e), e.Origin()), Value: lw.lowerSubjectValue(e.Subject), Field: field}
}

// lowerEnumTables groups the checked enums into per-family associated-data
// tables: a standalone closed enum owns its own, an open root pools every
// subset's variants. Open pools sort by discriminant, closed enums keep
// declaration order; gen maps discriminants to row indexes either way.
func (lw *mirLowerer) lowerEnumTables() {
	tables := map[*types.Type]*EnumTable{}
	for _, t := range lw.info.Enums {
		et := base.Cast[types.EnumType](t.Kind)
		family := t
		if et.Root != nil {
			family = et.Root
		}
		tbl, ok := tables[family]
		if !ok {
			tbl = &EnumTable{Enum: family, Rows: nil}
			tables[family] = tbl
			lw.out.Enums = append(lw.out.Enums, tbl)
		}
		assoc := base.Cast[types.StructType](et.Assoc.Kind)
		args := lw.info.EnumAssocArgs[t]
		for vi, v := range et.Variants {
			fields := make([]Expr, 0, len(assoc.Fields))
			fields = append(fields,
				&StrConst{newNode(assoc.Fields[0].Type, t.Origin), v.DebugName},
				&IntConst{newNode(et.Backing, t.Origin), v.Tag})
			for pi := range et.Params {
				if args[vi][pi] == nil {
					// An omitted optional value is the option's None: a
					// tag-only union constant with a zero payload.
					fieldType := assoc.Fields[2+pi].Type
					option := base.Cast[types.UnionType](fieldType.Kind)
					noneTag := 0
					for i, variant := range option.Variants {
						if variant != option.TypeArgs[0] {
							noneTag = i
							break
						}
					}
					fields = append(fields, &UnionMake{node: newNode(fieldType, t.Origin), Value: nil, Tag: noneTag})
					continue
				}
				fields = append(fields, lw.lowerConstExpr(args[vi][pi]))
			}
			tbl.Rows = append(tbl.Rows, &EnumRow{Tag: v.Tag, Fields: fields})
		}
	}
	for _, tbl := range lw.out.Enums {
		if base.Cast[types.EnumType](tbl.Enum.Kind).IsOpen {
			slices.SortFunc(tbl.Rows, func(a, b *EnumRow) int { return a.Tag.Cmp(b.Tag) })
		}
	}
}

// lowerConstExpr lowers an enum associated-data value. The checker restricted
// these to constant-buildable shapes (literals, arithmetic on numbers, bare
// variant references, number and struct construction) and folded every
// number it found, so lowering needs no temporaries and gen can render the
// result as a constant initializer. Like expr, it applies the union
// auto-wrap the checker recorded (an Int provided for a `?Int` param becomes
// a union constant).
func (lw *mirLowerer) lowerConstExpr(e hir.Expr) Expr {
	out := lw.lowerConstExprInner(e)
	if wrap, ok := lw.info.UnionAutoWraps[e]; ok {
		return lw.lowerUnionMake(wrap, out, e.Origin())
	}
	return out
}

func (lw *mirLowerer) lowerConstExprInner(e hir.Expr) Expr {
	if n, folded := lw.info.ConstFolds[e]; folded {
		if n.Int != nil {
			return &IntConst{newNode(lw.lookupType(e), e.Origin()), n.Int}
		}
		return &FloatConst{newNode(lw.lookupType(e), e.Origin()), n.Float}
	}
	switch e := e.(type) {
	case *hir.IntLit, *hir.FloatLit, *hir.BoolLit, *hir.StrLit, *hir.RuneLit, *hir.Ident, *hir.FieldAccess:
		return lw.lowerExprInner(e)
	case *hir.Construct:
		t := lw.lookupType(e)
		cc, ok := lw.info.Constructs[e]
		if !ok {
			panic(base.Errorf("no construct recorded for %s (checker/lowering out of sync)", t))
		}
		switch cc.Form {
		case check.ConstructArena:
			panic(base.Errorf("non-constant enum associated value survived checking: %s(...)", t))
		case check.ConstructNumber:
			value := lw.lowerConstExpr(cc.Args[0])
			switch v := value.(type) {
			case *IntConst:
				return &IntConst{newNode(t, e.Origin()), v.Value}
			case *FloatConst:
				return &FloatConst{newNode(t, e.Origin()), v.Value}
			default:
				return value
			}
		case check.ConstructStruct:
			fields := make([]Expr, 0, len(cc.Args))
			for _, a := range cc.Args {
				fields = append(fields, lw.lowerConstExpr(a))
			}
			return &StructMake{newNode(t, e.Origin()), fields}
		case check.ConstructUnion:
			// Like construct: the argument was checked with the union as
			// hint, so it carries the wrap; the construction adds nothing.
			return lw.lowerConstExpr(cc.Args[0])
		default:
			panic(base.Errorf("non-constant enum associated value survived checking: %s(...)", t))
		}
	default:
		panic(base.Errorf("non-constant enum associated value survived checking: %T", e))
	}
}

// lowerFunValue lowers a reference to a named function in value position. A
// runtime builtin (DebugIntern.print_int) works like any declared fun: gen
// wraps the runtime symbol in the uniform fat-pointer wrapper.
func (lw *mirLowerer) lowerFunValue(d *hir.Fun, e hir.Expr) Expr {
	// A generic extern has no instance, as with a call: every type argument
	// reaches the one C symbol, which is declared like any extern.
	if demand, isGeneric := lw.info.FunValues[e]; isGeneric && !demand.Fun.Extern {
		// The reference named a generic function with its type arguments
		// spelled out; the value is the code pointer of that instance.
		typeArgs := make([]*types.Type, 0, len(demand.TypeArgs))
		for _, a := range demand.TypeArgs {
			typeArgs = append(typeArgs, lw.substType(a))
		}
		inst := lw.lowerInstance(demand.Fun, typeArgs, e.Origin())
		return &FunValue{newNode(lw.lookupType(e), e.Origin()), inst.fun}
	}
	target, ok := lw.funOf[d]
	if !ok {
		panic(base.Errorf("fun value target %s was not declared for emission", d.Name))
	}
	return &FunValue{newNode(lw.lookupType(e), e.Origin()), target}
}

// Lower a shape method that is used as a value (`T.show`).
//
// `d` is the method of the concrete type. If `T` is a `&Foo`, a `&T` is a `&&Foo`,
// but the methods of `Foo` take a `&Foo`. So the value is a function with the
// signature of the shape, and that function passes the inner `&Foo` on:
//
//	fun Show.show(s &Show) Int     -- the shape
//	fun Foo.show(f &Foo) Int       -- the method
//	let g = T.show                 -- fun(f &&Foo) Int { Foo.show(f.*) }
func (lw *mirLowerer) lowerShapeFunValue(d *hir.Fun, typeArgs []*types.Type, e *hir.FieldAccess) Expr {
	origin := e.Origin()
	contract := base.Cast[types.FunType](lw.lookupType(e).Kind)
	target, sig := lw.funOf[d], lw.buildSig(d)
	if len(typeArgs) > 0 {
		target = lw.lowerInstance(d, typeArgs, origin).fun
		m := make(map[*types.Type]*types.Type, len(typeArgs))
		for i, p := range lw.info.FunTypeParams[d] {
			m[p] = typeArgs[i]
		}
		sig = base.Cast[types.FunType](lw.reg.Substitute(lw.info.Funs[d], m).Kind)
	}
	if slices.Equal(contract.Params, sig.Params) {
		return &FunValue{newNode(lw.lookupType(e), origin), target}
	}
	// Error traces show this name, for example `test.Foo.show as Show.show`.
	promised := base.Cast[*hir.Fun](lw.info.FieldMembers[e].Decl)
	name := fmt.Sprintf("%s as %s.%s", target.Name, promised.Owner.Name, promised.Name.Name)
	f := &Fun{
		Name: lw.buildUniqueName(name), Params: nil, Return: contract.Return, Locals: nil, Body: nil,
		Main: false, Runtime: false, Extern: false, Variadic: nil, Closure: false,
		Noescape: contract.NoescapeParams, Nostore: contract.NostoreParams, NoescapeReturn: contract.NoescapeReturn,
		NostoreReturn: contract.NostoreReturn,
		TailReturn:    TailReturn{Origin: origin, Propagates: true},
		Origin:        origin, MoveUses: nil,
	}
	call := &Call{node: newNode(contract.Return, origin), Fun: target, Args: nil}
	f.Body = &Block{node: newNode(contract.Return, origin), Exprs: []Expr{call}, Scope: true}
	for i, paramT := range contract.Params {
		local := &Local{Index: i, Name: d.Params[i].Name.Name, Type: paramT, Origin: origin, DeclaredIn: nil}
		f.Params = append(f.Params, local)
		f.Locals = append(f.Locals, local)
		var arg Expr = &Load{newNode(paramT, origin), &LocalPlace{newNode(paramT, origin), local}}
		if ref, takesRef := sig.Params[i].Kind.(types.RefType); takesRef {
			arg = lw.loadInnerRef(arg, ref)
		}
		call.Args = append(call.Args, arg)
	}
	lw.emit(f)
	return &FunValue{newNode(lw.lookupType(e), origin), f}
}

// resolveShapeTarget resolves a member named through a type parameter's shape
// constraint to the current instance's concrete declaration: the param
// substitutes to the concrete type, whose member table holds the method the
// satisfaction check verified. ref is the referencing expression (a callee or
// a member used as a value); nil means ref is no shape reference and the
// caller keeps its resolved declaration. The concrete member may itself be
// generic (`fun Slice.fmt<U HasFmt>` implementing `HasFmt.fmt` for
// `[]mut Int`); typeArgs then carries the arguments its instance needs,
// resolved from the shape fun's signature under this instance's substitution.
func (lw *mirLowerer) resolveShapeTarget(ref hir.Expr, name string) (target *hir.Fun, typeArgs []*types.Type) {
	access, isAccess := ref.(*hir.FieldAccess)
	if !isAccess {
		return nil, nil
	}
	shapeMember, isMember := lw.info.FieldMembers[access]
	if !isMember || shapeMember.Shape == nil {
		return nil, nil
	}
	concrete := lw.substType(shapeMember.Shape)
	if r, isRef := concrete.Kind.(types.RefType); isRef {
		concrete = r.Elem
	}
	b, ok := lw.info.FindMember(lw.reg, concrete, name)
	if !ok {
		panic(base.Errorf("no member %s on %s (checker/lowering out of sync)", name, concrete))
	}
	member := base.Cast[*hir.Fun](b.Decl)
	// Satisfaction accepted this member, so every one of its params is pinned.
	args, unpinned := lw.info.BuildShapeMemberTypeArgs(lw.reg, member, concrete, lw.substType(shapeMember.Type))
	if unpinned != nil {
		panic(base.Errorf("shape member %s.%s leaves %s unbound", member.Owner, member.Name, unpinned))
	}
	return member, args
}

func (lw *mirLowerer) lowerCall(e *hir.Call) Expr { //nolint:funlen // linear resolution and argument phases
	cc, ok := lw.info.Calls[e]
	if !ok {
		panic(base.Errorf("no checked call recorded (checker/lowering out of sync)"))
	}
	if cc.Form == check.CallDiverges {
		// No call happens, so only the callee is emitted, for its effect.
		return lw.lowerExpr(e.Callee)
	}
	if cc.Form == check.CallSubArena {
		parent := base.Cast[*hir.FieldAccess](e.Callee).Subject
		return &ArenaSub{node: newNode(lw.lookupType(e), e.Origin()), Arena: lw.lowerExpr(parent)}
	}
	if cc.Form == check.CallIndirect {
		// The callee is a fun-typed value. The checker ordered the (purely
		// positional) arguments already.
		out := &CallIndirect{node: newNode(lw.lookupType(e), e.Origin()), Callee: lw.lowerExpr(e.Callee), Args: nil}
		for _, arg := range cc.Args {
			out.Args = append(out.Args, lw.lowerExpr(arg))
		}
		return out
	}
	target := cc.Target
	var shapeArgs []*types.Type
	if cc.Form == check.CallShape {
		resolved, args := lw.resolveShapeTarget(e.Callee, target.Name.Name)
		if resolved == nil {
			panic(base.Errorf("shape call without a shape ref (checker/lowering out of sync)"))
		}
		target, shapeArgs = resolved, args
	}
	if target.Builtin && target.Owner.Name == "" && target.Name.Name == "panic" {
		// Surface panic is not an ordinary runtime call: the runtime's @panic
		// takes the message plus the caller's location, which gen renders
		// from this node's origin.
		return &Panic{node: newNode(lw.lookupType(e), e.Origin()), Message: lw.lowerExpr(cc.Args[0])}
	}
	if lw.locationIntrinsic[target] {
		// `debug.location()` yields where it was written, which only the
		// caller knows, so it lowers to that text instead of to a call.
		return &StrConst{newNode(lw.lookupType(e), e.Origin()), e.Origin().Span.String()}
	}
	if kind, intercepted := lw.builtins[target]; intercepted {
		return lw.lowerBuiltinCall(e, kind)
	}
	var fun *Fun
	var sig types.FunType
	var callee *funInstance
	switch {
	case len(shapeArgs) > 0:
		// The shape constraint named a generic member; its arguments came from
		// the shape fun's signature, already concrete for this instance.
		callee = lw.lowerInstance(target, shapeArgs, e.Origin())
		fun = callee.fun
		m := make(map[*types.Type]*types.Type, len(shapeArgs))
		for i, p := range lw.info.FunTypeParams[target] {
			m[p] = shapeArgs[i]
		}
		sig = base.Cast[types.FunType](lw.reg.Substitute(lw.info.Funs[target], m).Kind)
	case cc.Form == check.CallGeneric:
		// A generic call: substitute the demanded type args (which may still
		// mention the enclosing instance's params) and intern the instance.
		typeArgs := make([]*types.Type, 0, len(cc.Demand.TypeArgs))
		for _, a := range cc.Demand.TypeArgs {
			typeArgs = append(typeArgs, lw.substType(a))
		}
		callee = lw.lowerInstance(target, typeArgs, e.Origin())
		fun = callee.fun
		sig = base.Cast[types.FunType](lw.substType(cc.Demand.Sig).Kind)
	default:
		fun, ok = lw.funOf[target]
		if !ok {
			panic(base.Errorf("call target %s.%s was not declared for emission", target.Owner, target.Name))
		}
		sig = lw.buildSig(target)
		if cc.Form == check.CallGenericExtern {
			// A generic extern has no instance: one declaration names one C
			// symbol, and every type argument reaches that one declare. Only a
			// raw pointer may carry the type parameter, and a pointer is one
			// word whatever it points at. The arguments are still passed at
			// this call's types.
			sig = base.Cast[types.FunType](lw.substType(cc.Demand.Sig).Kind)
		}
	}
	args := cc.Args
	// Provided arguments evaluate in source order while the call passes them
	// in parameter order; when the two differ (named arguments), each
	// provided argument evaluates into a temporary first, in the checker's
	// recorded order. Mirrors lowerStruct.
	var stores []Expr
	loadOf := map[int]Expr{}
	for _, pi := range cc.Eval {
		arg, param := args[pi], sig.Params[pi]
		local := lw.declareTemp(param, arg.Origin())
		stores = append(stores, &Store{
			node:  newNode(lw.reg.Void, arg.Origin()),
			Place: &LocalPlace{newNode(param, arg.Origin()), local},
			Value: lw.lowerArg(arg, param),
		})
		loadOf[pi] = &Load{newNode(param, arg.Origin()), &LocalPlace{newNode(param, arg.Origin()), local}}
	}
	out := &Call{node: newNode(lw.lookupType(e), e.Origin()), Fun: fun, Args: nil}
	for i, arg := range args {
		if arg == nil {
			// The parameter takes its declared default, evaluated at the
			// call site. A generic callee's default was checked in the
			// callee's own type-param context, so it lowers under the callee
			// instance's substitution, not the caller's.
			def := target.Params[i].Default
			if callee != nil {
				prev := lw.inst
				lw.inst = callee
				out.Args = append(out.Args, lw.lowerArg(def, sig.Params[i]))
				lw.inst = prev
				continue
			}
			arg = def
		}
		if load, temped := loadOf[i]; temped {
			out.Args = append(out.Args, load)
			continue
		}
		out.Args = append(out.Args, lw.lowerArg(arg, sig.Params[i]))
	}
	if len(stores) > 0 {
		return &Block{node: newNode(out.Type(), e.Origin()), Exprs: append(stores, out), Scope: false}
	}
	return out
}

// lowerBuiltinCall lowers a call whose resolved target carries a BuiltinKind (an
// arena method or an ffi intrinsic) into its explicit node. These have no
// function body anywhere; the node IS the operation. The recorded arguments
// are in parameter order with the receiver first, so args[0] is the arena
// for the arena kinds and the pointer for the ptr kinds.
func (lw *mirLowerer) lowerBuiltinCall(e *hir.Call, kind check.BuiltinKind) Expr { //nolint:funlen // one case per kind
	n := newNode(lw.lookupType(e), e.Origin())
	args := lw.info.Calls[e].Args
	switch kind {
	case check.BuiltinArenaNew:
		return &ArenaAlloc{node: n, Arena: lw.lowerExpr(args[0]), Value: lw.lowerExpr(args[1])}
	case check.BuiltinArenaSlice:
		return &ArenaSliceNew{
			node:    n,
			Arena:   lw.lowerExpr(args[0]),
			Len:     lw.lowerExpr(args[1]),
			Default: lw.lowerExpr(args[2]),
		}
	case check.BuiltinArenaSliceUninit:
		return &ArenaSliceNew{node: n, Arena: lw.lowerExpr(args[0]), Len: lw.lowerExpr(args[1]), Default: nil}
	case check.BuiltinArenaGrow:
		return &ArenaGrow{
			node: n, Arena: lw.lowerExpr(args[0]), Slice: lw.lowerExpr(args[1]),
			NewLen: lw.lowerExpr(args[2]), Default: lw.lowerExpr(args[3]),
		}
	case check.BuiltinArenaGrowUninit:
		return &ArenaGrow{
			node: n, Arena: lw.lowerExpr(args[0]), Slice: lw.lowerExpr(args[1]), NewLen: lw.lowerExpr(args[2]), Default: nil,
		}
	case check.BuiltinArenaClosure:
		// The checker guaranteed a closure literal; boxing is the same
		// ClosureMake with the arena to box the context into.
		cm := base.Cast[*ClosureMake](lw.lowerExpr(args[1]))
		cm.Arena = lw.lowerExpr(args[0])
		return cm
	case check.BuiltinRefPtr, check.BuiltinPtrCast:
		// References and raw pointers share one IR representation, so these
		// reinterpretations pass the value through under the new type.
		return &PtrCast{node: n, Value: lw.lowerExpr(args[0])}
	case check.BuiltinSlicePtr:
		return &SlicePtr{node: n, Slice: lw.lowerExpr(args[0])}
	case check.BuiltinSliceAddress:
		// The same as `ffi.slice_ptr(s).as_u64()`. The prelude cannot import std.ffi.
		slice := lw.lowerExpr(args[0])
		elemT := base.Cast[types.SliceType](slice.Type().Kind).Elem
		ptrT := lw.reg.Ptr(elemT, false, e.Origin())
		return &PtrToInt{node: n, Value: &SlicePtr{node: newNode(ptrT, e.Origin()), Slice: slice}}
	case check.BuiltinPtrAsU64:
		return &PtrToInt{node: n, Value: lw.lowerExpr(args[0])}
	case check.BuiltinPtrNull:
		return &PtrNull{node: n}
	case check.BuiltinPtrIsNull:
		// The null address is 0, so the test is the pointer's integer value
		// compared against zero: no node of its own is needed.
		u64, _ := lw.reg.Builtin("U64")
		return &Binary{
			node: n,
			Op:   BinOpEq,
			LHS:  &PtrToInt{node: newNode(u64, e.Origin()), Value: lw.lowerExpr(args[0])},
			RHS:  &IntConst{node: newNode(u64, e.Origin()), Value: big.NewInt(0)},
		}
	case check.BuiltinPtrRead:
		t := lw.lookupType(e)
		return &Load{newNode(t, e.Origin()), &DerefPlace{newNode(t, e.Origin()), lw.lowerExpr(args[0])}}
	case check.BuiltinPtrWrite:
		value := lw.lowerExpr(args[1])
		return &Store{
			node:  newNode(lw.reg.Void, e.Origin()),
			Place: &DerefPlace{newNode(value.Type(), e.Origin()), lw.lowerExpr(args[0])},
			Value: value,
		}
	case check.BuiltinReplace:
		// Both arguments are evaluated before the place is read, as they
		// would be for a call.
		t := lw.lookupType(e)
		o := e.Origin()
		ref := lw.lowerExpr(args[0])
		refLocal := lw.declareTemp(ref.Type(), o)
		newLocal := lw.declareTemp(t, o)
		oldLocal := lw.declareTemp(t, o)
		local := func(l *Local) Place { return &LocalPlace{newNode(l.Type, o), l} }
		load := func(p Place) Expr { return &Load{newNode(p.Type(), o), p} }
		target := func() Place { return &DerefPlace{newNode(t, o), load(local(refLocal))} }
		store := func(p Place, v Expr) Expr { return &Store{node: newNode(lw.reg.Void, o), Place: p, Value: v} }
		return &Block{node: n, Scope: false, Exprs: []Expr{
			store(local(refLocal), ref),
			store(local(newLocal), lw.lowerExpr(args[1])),
			store(local(oldLocal), load(target())),
			store(target(), load(local(newLocal))),
			load(local(oldLocal)),
		}}
	case check.BuiltinPtrOffset:
		return &PtrOffset{node: n, Ptr: lw.lowerExpr(args[0]), Offset: lw.lowerExpr(args[1])}
	case check.BuiltinPtrAsSlice:
		return &PtrAsSlice{node: n, Ptr: lw.lowerExpr(args[0]), Len: lw.lowerExpr(args[1])}
	case check.BuiltinSizeOf, check.BuiltinAlignOf:
		demand := lw.info.Calls[e].Demand
		if demand == nil {
			panic(base.Errorf("sizeof/alignof call without an instantiation (checker/lowering out of sync)"))
		}
		return &TypeLayout{node: n, Of: lw.substType(demand.TypeArgs[0]), Align: kind == check.BuiltinAlignOf}
	case check.BuiltinAsm:
		// LLVM takes the code and the scratch registers at compile time.
		out := &Asm{node: n, Code: "", Values: lw.lowerExpr(args[1]), Scratch: nil}
		code, isConst := lw.lowerExpr(args[0]).(*StrConst)
		if isConst {
			out.Code = code.Value
		}
		switch scratch := lw.lowerExpr(args[2]).(type) {
		case *EmptySliceMake:
		case *SliceMake:
			regs, isArray := scratch.Base.(*ArrayMake)
			if !isArray {
				isConst = false
				break
			}
			for _, elem := range regs.Elems {
				reg, isInt := elem.(*IntConst)
				if !isInt {
					isConst = false
					break
				}
				// The variants of std.asm's Reg are named as LLVM names the registers.
				for _, v := range base.Cast[types.EnumType](reg.Type().Kind).Variants {
					if v.Tag.Cmp(reg.Value) == 0 {
						out.Scratch = append(out.Scratch, v.Name)
					}
				}
			}
		default:
			isConst = false
		}
		problem := ""
		if !isConst {
			problem = "the code and the scratch registers of `asm` must be literals or module-level constants"
		}
		for line := range strings.SplitSeq(out.Code, "\n") {
			// On aarch64, `;` separates instructions on Linux but starts a comment on macOS.
			if instruction, _, _ := strings.Cut(line, "//"); strings.Contains(instruction, ";") {
				problem = "assembly code cannot contain `;` outside of a comment, write one instruction per line"
			}
		}
		if problem != "" && !lw.abstract {
			lw.diags = append(lw.diags, *base.NewDiagnostic(e.Origin().Span, "%s", problem))
		}
		return out
	case check.BuiltinEnumVariants:
		// An enum value is its discriminant, so the variant table is an
		// ordinary constant array of them and the result a slice over it.
		tags := lw.buildEnumTags(e)
		elemT := base.Cast[types.SliceType](lw.lookupType(e).Kind).Elem
		elems := make([]Expr, 0, len(tags))
		for _, tag := range tags {
			elems = append(elems, &IntConst{newNode(elemT, e.Origin()), tag})
		}
		intT, _ := lw.reg.Builtin("Int")
		return &SliceMake{
			node: n,
			Base: &ArrayMake{
				node: newNode(
					lw.reg.Array(elemT, lw.reg.Value(big.NewInt(int64(len(tags))), e.Origin()), e.Origin()),
					e.Origin(),
				),
				Elems: elems,
				Const: true,
			},
			Lo: &IntConst{newNode(intT, e.Origin()), big.NewInt(0)},
			Hi: &IntConst{newNode(intT, e.Origin()), big.NewInt(int64(len(tags)))},
		}
	case check.BuiltinEnumFromTag:
		option := base.Cast[types.UnionType](lw.lookupType(e).Kind)
		someTag, noneTag := 0, 0
		for i, v := range option.Variants {
			if v == lw.resolveEnumTypeArg(e) {
				someTag = i
			} else {
				noneTag = i
			}
		}
		return &EnumFromTag{
			node:    n,
			Value:   lw.lowerExpr(args[0]),
			Tags:    lw.buildEnumTags(e),
			SomeTag: someTag,
			NoneTag: noneTag,
		}
	case check.BuiltinFunPtrCall:
		// A FunPtr and a fun value share the {fn, ctx} layout, so the call is
		// an ordinary indirect call through the reinterpreted value.
		funT := lw.reg.Fun(types.FunType{
			Params: nil, Return: lw.reg.Void, Sync: false, Unsafe: false,
			NoescapeParams: nil, NostoreParams: nil, NoescapeReturn: false, NostoreReturn: false,
		}, e.Origin())
		callee := &PtrCast{node: newNode(funT, e.Origin()), Value: lw.lowerExpr(args[0])}
		return &CallIndirect{node: n, Callee: callee, Args: nil}
	default:
		panic(base.Errorf("builtin kind %d has no MIR lowering (checker/lowering out of sync)", kind))
	}
}

// resolveEnumTypeArg is the enum type an enums-intrinsic call operates on: the
// call's single type argument under the current instance's substitution.
func (lw *mirLowerer) resolveEnumTypeArg(e *hir.Call) *types.Type {
	demand := lw.info.Calls[e].Demand
	if demand == nil {
		panic(base.Errorf("enums intrinsic call without an instantiation (checker/lowering out of sync)"))
	}
	return lw.substType(demand.TypeArgs[0])
}

// buildEnumTags lists the discriminants an enums-intrinsic call ranges over:
// a closed enum and an open-enum subset list their own variants in
// declaration order, an open root pools every subset's, sorted by
// discriminant.
func (lw *mirLowerer) buildEnumTags(e *hir.Call) []*big.Int {
	t := lw.resolveEnumTypeArg(e)
	et := base.Cast[types.EnumType](t.Kind)
	if !et.IsOpen {
		tags := make([]*big.Int, 0, len(et.Variants))
		for _, v := range et.Variants {
			tags = append(tags, v.Tag)
		}
		return tags
	}
	var tags []*big.Int
	for _, sub := range lw.info.Enums {
		se := base.Cast[types.EnumType](sub.Kind)
		if se.Root != t {
			continue
		}
		for _, v := range se.Variants {
			tags = append(tags, v.Tag)
		}
	}
	slices.SortFunc(tags, (*big.Int).Cmp)
	return tags
}

// lowerArg lowers one call argument against its parameter type. A ref
// parameter taking a plain value borrows the argument in place: the auto-ref
// receiver and by-ref passing are one rule. The value need not have the
// pointee's exact type: an enum subset borrows as a ref to its root.
func (lw *mirLowerer) lowerArg(arg hir.Expr, param *types.Type) Expr {
	ref, isRef := param.Kind.(types.RefType)
	if !isRef {
		return lw.lowerExpr(arg)
	}
	if _, argIsRef := lw.lookupType(arg).Kind.(types.RefType); argIsRef {
		return lw.loadInnerRef(lw.lowerExpr(arg), ref)
	}
	var stores []Expr
	place := lw.lowerPlace(arg, &stores)
	return wrapStores(stores, &AddrOf{newNode(param, arg.Origin()), place, ref.Mut})
}

// Load the `&Foo` behind `value` if `value` is a `&&Foo` and `param` is a `&Foo`.
//
// A generic function can pass a `&T` to a shape method. If `T` is a `&Foo`, that
// is a `&&Foo`, but the methods of `Foo` take a `&Foo`. Any other `value` is
// returned as it is.
func (lw *mirLowerer) loadInnerRef(value Expr, param types.RefType) Expr {
	inner := base.Cast[types.RefType](value.Type().Kind).Elem
	_, isNested := inner.Kind.(types.RefType)
	_, takesNested := param.Elem.Kind.(types.RefType)
	if !isNested || takesNested {
		return value
	}
	n := newNode(inner, value.Origin())
	return &Load{n, &DerefPlace{n, value}}
}

// lowerInstance interns the monomorphic instance of one (generic fun, type-arg
// tuple) demand, declaring its MIR fun and queueing its body on first sight.
// The mangled name is the readable `<module>.<name><Args>` form (test.id<Int>)
// so dumps read like the source. gen quotes the symbol, so the angle brackets
// are legal in the emitted IR.
func (lw *mirLowerer) lowerInstance(d *hir.Fun, typeArgs []*types.Type, origin base.Origin) *funInstance {
	key := fmt.Sprintf("%p", d)
	for _, a := range typeArgs {
		key += fmt.Sprintf(",%d", a.ID)
	}
	if inst, exists := lw.instances[key]; exists {
		return inst
	}
	params := lw.info.FunTypeParams[d]
	subst := make(map[*types.Type]*types.Type, len(params))
	for i, p := range params {
		subst[p] = typeArgs[i]
	}
	depth := 1
	if lw.inst != nil {
		depth = lw.inst.depth + 1
	}
	inst := &funInstance{decl: d, fun: nil, subst: subst, parent: lw.inst, origin: origin, depth: depth}
	sig := base.Cast[types.FunType](lw.reg.Substitute(lw.info.Funs[d], subst).Kind)
	prefix, declared := lw.declModule[d]
	if !declared {
		prefix = lw.module
	}
	name := prefix + "."
	if d.Owner.Name != "" {
		name += d.Owner.Name + "."
	}
	displays := make([]string, 0, len(typeArgs))
	for _, a := range typeArgs {
		displays = append(displays, types.Display(a))
	}
	name += d.Name.Name + "<" + strings.Join(displays, ", ") + ">"
	lw.instantiated[d] = true
	inst.fun = &Fun{
		Name: lw.buildUniqueName(name), Params: nil, Return: sig.Return, Locals: nil, Body: nil,
		Main: false, Runtime: false, Extern: false, Variadic: nil, Closure: false,
		Noescape: sig.NoescapeParams, Nostore: sig.NostoreParams, NoescapeReturn: sig.NoescapeReturn,
		NostoreReturn: sig.NostoreReturn, TailReturn: buildTailReturn(d), Origin: d.Origin(), MoveUses: nil,
	}
	lw.instances[key] = inst
	if depth > genericDepthLimit {
		if !lw.abstract {
			lw.diags = append(lw.diags, *base.NewDiagnostic(origin.Span, "%s", lw.buildDepthError(d)))
		}
		// Never queued: the chain stops here, and outside the abstract phase
		// Lower reports it. The abstract phase analyzes code nothing calls,
		// so it reports nothing.
		return inst
	}
	lw.emit(inst.fun)
	lw.queue = append(lw.queue, inst)
	return inst
}

// emit registers a function for the stage that consumes it: the abstract
// phase's output is analysis-only, everything else is emitted code.
func (lw *mirLowerer) emit(f *Fun) {
	if lw.abstract {
		lw.out.Abstract = append(lw.out.Abstract, f)
		return
	}
	lw.out.Funs = append(lw.out.Funs, f)
}

// lowerAbstract lowers one pseudo-instance of every generic function no call
// site demanded, so lifetime analysis still sees its body.
//
// The instance binds every type parameter to one opaque stand-in type: the
// body can move values of it around, which is all an unconstrained parameter
// allows, and that is enough to surface a borrow of a body-local slot.
//
//	fun dangle<T>(x T) &T {   -- never called, the escape is still reported
//	    let y = x
//	    &y
//	}
//
// A constrained parameter is left alone: its body dispatches members through
// the constraint, and picking a member needs a concrete type. The phase runs
// after the real worklist has drained, so nothing it demands can be code the
// program reaches.
func (lw *mirLowerer) lowerAbstract(program *hir.Module, modules []*hir.Module) {
	lw.abstract = true
	defer func() { lw.abstract = false }()
	stand := lw.buildStandIn()
	for _, m := range append([]*hir.Module{program}, modules...) {
		for _, d := range m.Decls {
			fun, isFun := d.(*hir.Fun)
			if !isFun || fun.Body == nil || fun.Builtin || fun.Extern || lw.instantiated[fun] {
				continue
			}
			params := lw.info.FunTypeParams[fun]
			if len(params) == 0 || !areParamsUnconstrained(params) {
				continue
			}
			args := make([]*types.Type, len(params))
			for i, p := range params {
				args[i] = stand
				// A value parameter stands for some constant, and which one
				// never matters to what the body is checked for.
				if base.Cast[types.TypeParamType](p.Kind).Value != nil {
					args[i] = lw.reg.Value(big.NewInt(1), fun.Origin())
				}
			}
			lw.lowerInstance(fun, args, fun.Origin())
		}
	}
	for len(lw.queue) > 0 {
		inst := lw.queue[0]
		lw.queue = lw.queue[1:]
		lw.inst = inst
		lw.lowerBody(inst.fun, inst.decl)
		lw.inst = nil
	}
}

// buildStandIn builds the type every type parameter of an abstract instance binds
// to.
//
// It is a struct holding one integer: a plain value with no members, which
// is all an unconstrained type parameter allows the body to do with it. It
// deliberately carries no borrow. A parameter bound to a reference type at
// some call site is analyzed through that instance, so the only thing a
// borrowing stand-in would add is diagnostics about code nothing calls, and
// it would report copying elements between two caller-owned slices
// (`fun Slice.set(dst []mut T, src []T)`) as an escape.
func (lw *mirLowerer) buildStandIn() *types.Type {
	origin := base.Origin{Node: 0, Span: base.Span{}}
	opaque, _ := lw.reg.Builtin("Int")
	return lw.reg.New(origin, types.StructType{
		Name:     "__abstract",
		Fields:   []types.StructField{{Name: "__opaque", Type: opaque, Pub: false}},
		TypeArgs: nil,
	})
}

// areParamsUnconstrained reports whether no type parameter of the list carries a
// shape constraint.
func areParamsUnconstrained(params []*types.Type) bool {
	for _, p := range params {
		tp, isParam := p.Kind.(types.TypeParamType)
		if !isParam || tp.Shape != nil {
			return false
		}
	}
	return true
}

// buildDepthError renders the depth guard's message with the instantiation
// backtrace, starting at the call the program made.
//
// The frames nearest that call are the ones worth reading. They carry the
// smallest type arguments, and what they show between them is the growth
// that ran away. The deepest frames say the same thing in types too wide to
// read, and hold the type the depth guard cut short.
func (lw *mirLowerer) buildDepthError(d *hir.Fun) string {
	var chain []*funInstance
	for inst := lw.inst; inst != nil; inst = inst.parent {
		chain = append(chain, inst)
	}
	var msg strings.Builder
	fmt.Fprintf(&msg, "generic instantiation of %s nests deeper than %d levels; likely unbounded recursion",
		d.Name, genericDepthLimit)
	const maxFrames = 6
	hidden := 0
	if len(chain) > maxFrames {
		hidden = len(chain) - maxFrames
		chain = chain[len(chain)-maxFrames:]
	}
	for i := len(chain) - 1; i >= 0; i-- {
		msg.WriteString("\n  instantiated in " + chain[i].fun.Name)
	}
	if hidden > 0 {
		fmt.Fprintf(&msg, "\n  ... %d more, each wider than the last", hidden)
	}
	return msg.String()
}

// lowerConstruct lowers `Type(args)`. Number construction is just the value with
// the constructed type.
func (lw *mirLowerer) lowerConstruct(e *hir.Construct) Expr {
	t := lw.lookupType(e)
	cc, ok := lw.info.Constructs[e]
	if !ok {
		panic(base.Errorf("no construct recorded for %s (checker/lowering out of sync)", t))
	}
	switch cc.Form {
	case check.ConstructArena:
		// `Arena()` materializes into a slot so the destroy this construction
		// arms (a synthesized defer in the current scope) can read the header
		// back at every scope exit.
		local := lw.declareTemp(t, e.Origin())
		top := len(lw.deferScopes) - 1
		lw.deferScopes[top] = append(lw.deferScopes[top], deferItem{body: nil, arena: local})
		place := &LocalPlace{newNode(t, e.Origin()), local}
		return &Block{node: newNode(t, e.Origin()), Scope: false, Exprs: []Expr{
			&Store{node: newNode(lw.reg.Void, e.Origin()), Place: place, Value: &ArenaCreate{newNode(t, e.Origin())}},
			&Load{newNode(t, e.Origin()), place},
		}}
	case check.ConstructNumber:
		value := lw.lowerExpr(cc.Args[0])
		switch v := value.(type) {
		case *IntConst:
			return &IntConst{newNode(t, e.Origin()), v.Value}
		case *FloatConst:
			return &FloatConst{newNode(t, e.Origin()), v.Value}
		default:
			return value
		}
	case check.ConstructStruct:
		return lw.lowerStruct(e, t)
	case check.ConstructUnion:
		// The checker checked the argument with the union as hint, so it
		// either carries a wrap (made explicit by expr) or is the union
		// already; the construction itself adds nothing.
		return lw.lowerExpr(cc.Args[0])
	default:
		panic(base.Errorf("construct form %d has no mir lowering (checker/lowering out of sync)", cc.Form))
	}
}

// lowerStruct lowers struct construction. Arguments evaluate in source order
// while the struct stores them in field order; when the two differ (named
// arguments), the arguments are evaluated into temporaries first, in the
// checker's recorded order.
func (lw *mirLowerer) lowerStruct(e *hir.Construct, t *types.Type) Expr {
	cc, ok := lw.info.Constructs[e]
	if !ok {
		panic(base.Errorf("no construct recorded for %s (checker/lowering out of sync)", t))
	}
	fields := make([]Expr, 0, len(cc.Args))
	if cc.Eval == nil {
		for _, a := range cc.Args {
			fields = append(fields, lw.lowerExpr(a))
		}
		return &StructMake{newNode(t, e.Origin()), fields}
	}
	var stores []Expr
	tempOf := map[int]*Local{}
	for _, fi := range cc.Eval {
		a := cc.Args[fi]
		local := lw.declareTemp(lw.lookupType(a), a.Origin())
		stores = append(stores, &Store{
			node:  newNode(lw.reg.Void, a.Origin()),
			Place: &LocalPlace{newNode(local.Type, a.Origin()), local},
			Value: lw.lowerExpr(a),
		})
		tempOf[fi] = local
	}
	for i, a := range cc.Args {
		local := tempOf[i]
		fields = append(
			fields,
			&Load{newNode(local.Type, a.Origin()), &LocalPlace{newNode(local.Type, a.Origin()), local}},
		)
	}
	return &Block{
		node:  newNode(t, e.Origin()),
		Exprs: append(stores, &StructMake{newNode(t, e.Origin()), fields}),
		Scope: false,
	}
}
