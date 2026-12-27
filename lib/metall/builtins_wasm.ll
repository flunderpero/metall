; wasm64 runtime. Print primitives are built on @write (resolved to an
; env import by the JS harness); int formatting runs inline so the
; harness stays printf-free. No @__os_args_init: leaving @__os_args
; zero-init makes os.args() return an empty slice, which is what wasm
; programs see (no host argv).

declare i64 @write(i32, ptr, i64)

; Float conversion: resolved to env imports by the JS harness (same names).
declare double @__strtod(ptr, i64, ptr)
declare float @__strtof(ptr, i64, ptr)
declare i64 @__snprintf_float(double, i64, i8, ptr, i64)

; Stub so the shared @panic in builtins.ll can call @fflush unconditionally.
define internal i32 @fflush(ptr %_unused) {
    ret i32 0
}

@__wasm_newline = private constant [1 x i8] c"\0A"
@__wasm_minus   = private constant [1 x i8] c"-"

; The allocator in runtime/wasmalloc.met starts with the memory between
; `__heap_base` and `__heap_end`.
;
; wasm-ld puts `__heap_base` behind the static data and the stack, and
; `__heap_end` at the end of the memory that the module declares. Memory
; behind `__heap_end` belongs to the code that has grown it, for example to a
; constructor of a linked C library or to the host.
@__heap_base = external hidden global i8
@__heap_end = external hidden global i8

; The head of the free list of runtime/wasmalloc.met. It has the layout of
; `Block` there, and its size is always 0.
@__wasmalloc_free_list_head = internal global { i64, ptr } zeroinitializer, align 16

define internal ptr @__wasmalloc_free_list() alwaysinline {
    ret ptr @__wasmalloc_free_list_head
}

; Give the allocator its memory, if it has none yet.
;
; The entry of the program calls it, and so does every export, because a host
; can call an export without the entry ever running.
@__wasmalloc_is_started = internal global i1 false

define internal void @__wasmalloc_start() {
    %is_started = load i1, ptr @__wasmalloc_is_started
    br i1 %is_started, label %end, label %start
start:
    store i1 true, ptr @__wasmalloc_is_started
    %heap_end = call i64 @__wasm_heap_end()
    call void @runtime$wasmalloc.init(ptr @__heap_base, i64 %heap_end)
    br label %end
end:
    ret void
}

; Make a pointer from an address.
;
; Do not compute it as an offset from null. LLVM assumes that such a pointer
; never points to memory.
define internal ptr @__wasm_pointer(i64 %address) alwaysinline {
    %r = inttoptr i64 %address to ptr
    ret ptr %r
}

define internal void @__print_str(i32 %fd, i1 %nl, ptr %data, i64 %len) alwaysinline {
    call i64 @write(i32 %fd, ptr %data, i64 %len)
    br i1 %nl, label %nl_yes, label %fin
nl_yes:
    call i64 @write(i32 %fd, ptr @__wasm_newline, i64 1)
    br label %fin
fin:
    ret void
}

; Writes %n in decimal, digits built back-to-front in a 24-byte stack buffer
; (big enough for u64.max), then an optional newline.
define internal void @__print_uint(i32 %fd, i1 %nl, i64 %n) {
entry:
    %buf = alloca [24 x i8], align 1
    %end = getelementptr inbounds [24 x i8], ptr %buf, i64 0, i64 24
    br label %loop
loop:
    %p    = phi ptr [ %end, %entry ], [ %p_next, %loop ]
    %v    = phi i64 [ %n,   %entry ], [ %v_next, %loop ]
    %p_next = getelementptr inbounds i8, ptr %p, i64 -1
    %digit = urem i64 %v, 10
    %digit8 = trunc i64 %digit to i8
    %ascii = add i8 %digit8, 48
    store i8 %ascii, ptr %p_next, align 1
    %v_next = udiv i64 %v, 10
    %done = icmp eq i64 %v_next, 0
    br i1 %done, label %write_out, label %loop
write_out:
    %start_int = ptrtoint ptr %p_next to i64
    %end_int = ptrtoint ptr %end to i64
    %len = sub i64 %end_int, %start_int
    call i64 @write(i32 %fd, ptr %p_next, i64 %len)
    br i1 %nl, label %nl_yes, label %fin
nl_yes:
    call i64 @write(i32 %fd, ptr @__wasm_newline, i64 1)
    br label %fin
fin:
    ret void
}

define internal void @__print_int(i32 %fd, i1 %nl, i64 %n) {
entry:
    %is_neg = icmp slt i64 %n, 0
    br i1 %is_neg, label %neg, label %pos
neg:
    call i64 @write(i32 %fd, ptr @__wasm_minus, i64 1)
    %n_abs = sub i64 0, %n
    call void @__print_uint(i32 %fd, i1 %nl, i64 %n_abs)
    ret void
pos:
    call void @__print_uint(i32 %fd, i1 %nl, i64 %n)
    ret void
}

; compiler-rt i128 multiply (https://maskray.me/blog/2021-04-03-compiler-rt-multiplication-helpers),
; emitted by llvm.{s,u}mul.with.overflow.i64 on wasm. Schoolbook 32-bit
; decomposition of aLo*bLo plus aHi*bLo + aLo*bHi for the high half.
;
; LLVM writes the calls after it has dropped the unused internal functions, so
; this one is not internal.
;
; todo: drop this once V8 ships wasm's wide-arithmetic proposal; then
; `-mattr=+wide-arithmetic` lets LLVM emit i64.mul_wide_{s,u} directly.
define void @__multi3(ptr %sret, i64 %aLo, i64 %aHi, i64 %bLo, i64 %bHi) {
    %a0 = and i64 %aLo, 4294967295
    %a1 = lshr i64 %aLo, 32
    %b0 = and i64 %bLo, 4294967295
    %b1 = lshr i64 %bLo, 32

    %p00 = mul i64 %a0, %b0
    %p01 = mul i64 %a0, %b1
    %p10 = mul i64 %a1, %b0
    %p11 = mul i64 %a1, %b1

    %p00_lo = and i64 %p00, 4294967295
    %p00_hi = lshr i64 %p00, 32
    %p01_lo = and i64 %p01, 4294967295
    %p01_hi = lshr i64 %p01, 32
    %p10_lo = and i64 %p10, 4294967295
    %p10_hi = lshr i64 %p10, 32

    %col32_a = add i64 %p00_hi, %p01_lo
    %col32   = add i64 %col32_a, %p10_lo
    %col32_lo = and i64 %col32, 4294967295
    %col32_carry = lshr i64 %col32, 32

    %col32_shl = shl i64 %col32_lo, 32
    %lolo = or i64 %p00_lo, %col32_shl

    %h_a = add i64 %p01_hi, %p10_hi
    %h_b = add i64 %h_a, %p11
    %lohi = add i64 %h_b, %col32_carry

    %cross_a = mul i64 %aHi, %bLo
    %cross_b = mul i64 %aLo, %bHi
    %cross = add i64 %cross_a, %cross_b
    %hi = add i64 %lohi, %cross

    store i64 %lolo, ptr %sret, align 8
    %sret_hi = getelementptr inbounds i8, ptr %sret, i64 8
    store i64 %hi, ptr %sret_hi, align 8
    ret void
}
