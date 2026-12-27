declare i32 @llvm.wasm.memory.size.i32(i32 immarg)
declare i32 @llvm.wasm.memory.grow.i32(i32 immarg, i32)

define internal i64 @__wasm_memory_size_pages() alwaysinline {
    %r = call i32 @llvm.wasm.memory.size.i32(i32 0)
    %z = zext i32 %r to i64
    ret i64 %z
}

define internal i64 @__wasm_memory_grow_pages(i64 %delta) alwaysinline {
    %d32 = trunc i64 %delta to i32
    %r = call i32 @llvm.wasm.memory.grow.i32(i32 0, i32 %d32)
    %z = zext i32 %r to i64
    ret i64 %z
}

; Return the end address of the memory that the module declares.
;
; IMPORTANT: Do not simplify this. NO TEST FAILS if you break it.
;
; It looks as if `ptrtoint ptr @__heap_end to i64` would be enough. But a module
; can start with 4 GiB of memory (`--link --initial-memory=4294967296`). An
; address has only 32 bits, so `__heap_end` is 0 then. The allocator would get no
; memory, and the first allocation would panic with "out of memory".
;
; The distance from `__heap_base` is right in 32 bits, also if the end is 0.
;
; Do not compare `__heap_end` with 0 instead. That works with `--opt none`, but
; the optimizer removes the comparison. LLVM assumes that no global is at
; address 0.
;
; If you change this, run a program that allocates with the flag above and with
; every `--opt` level.
define internal i64 @__wasm_heap_end() alwaysinline {
    %base = ptrtoint ptr @__heap_base to i32
    %end = ptrtoint ptr @__heap_end to i32
    %size = sub i32 %end, %base
    %base64 = zext i32 %base to i64
    %size64 = zext i32 %size to i64
    %r = add i64 %base64, %size64
    ret i64 %r
}

; LLVM turns a loop that counts up to a zero into a call of `strlen` or `wcslen`.
; It does that after it has dropped the unused internal functions, so these two
; are not internal. The linker drops them if nothing calls them. LLVM leaves the
; loops in here alone because of the names of the functions.
define i32 @strlen(ptr %s) {
entry:
    br label %loop
loop:
    %n = phi i32 [ 0, %entry ], [ %next, %loop ]
    %p = getelementptr i8, ptr %s, i32 %n
    %c = load i8, ptr %p
    %is_end = icmp eq i8 %c, 0
    %next = add i32 %n, 1
    br i1 %is_end, label %end, label %loop
end:
    ret i32 %n
}

define i32 @wcslen(ptr %s) {
entry:
    br label %loop
loop:
    %n = phi i32 [ 0, %entry ], [ %next, %loop ]
    %p = getelementptr i32, ptr %s, i32 %n
    %c = load i32, ptr %p
    %is_end = icmp eq i32 %c, 0
    %next = add i32 %n, 1
    br i1 %is_end, label %end, label %loop
end:
    ret i32 %n
}

; A 128-bit export returns its value through a caller-provided pointer, and a
; JavaScript caller has nowhere to put one: the allocator owns everything
; above __heap_base, and the shadow stack below the stack pointer is
; overwritten by the callee's own frame. This static buffer is outside both,
; and the generated TypeScript bindings ask for its address. Each wasm instance
; runs on a single thread (its memory is not shared), so one buffer is enough.
; The wasm module exports the function, so it is not internal.
@__metall_ret128 = internal global [16 x i8] zeroinitializer, align 16

define i32 @__metall_ret128_addr() {
    ret i32 ptrtoint (ptr @__metall_ret128 to i32)
}
