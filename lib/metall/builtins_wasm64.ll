declare i64 @llvm.wasm.memory.size.i64(i32 immarg)
declare i64 @llvm.wasm.memory.grow.i64(i32 immarg, i64)

define internal i64 @__wasm_memory_size_pages() alwaysinline {
    %r = call i64 @llvm.wasm.memory.size.i64(i32 0)
    ret i64 %r
}

define internal i64 @__wasm_memory_grow_pages(i64 %delta) alwaysinline {
    %r = call i64 @llvm.wasm.memory.grow.i64(i32 0, i64 %delta)
    ret i64 %r
}

define internal i64 @__wasm_heap_end() alwaysinline {
    %r = ptrtoint ptr @__heap_end to i64
    ret i64 %r
}

; See builtins_wasm32.ll.
define i64 @strlen(ptr %s) {
entry:
    br label %loop
loop:
    %n = phi i64 [ 0, %entry ], [ %next, %loop ]
    %p = getelementptr i8, ptr %s, i64 %n
    %c = load i8, ptr %p
    %is_end = icmp eq i8 %c, 0
    %next = add i64 %n, 1
    br i1 %is_end, label %end, label %loop
end:
    ret i64 %n
}

; See builtins_wasm32.ll.
define i64 @wcslen(ptr %s) {
entry:
    br label %loop
loop:
    %n = phi i64 [ 0, %entry ], [ %next, %loop ]
    %p = getelementptr i32, ptr %s, i64 %n
    %c = load i32, ptr %p
    %is_end = icmp eq i32 %c, 0
    %next = add i64 %n, 1
    br i1 %is_end, label %end, label %loop
end:
    ret i64 %n
}

; See builtins_wasm32.ll.
@__metall_ret128 = internal global [16 x i8] zeroinitializer, align 16

define i64 @__metall_ret128_addr() {
    ret i64 ptrtoint (ptr @__metall_ret128 to i64)
}
