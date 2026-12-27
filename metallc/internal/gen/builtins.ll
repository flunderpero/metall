; Platform-agnostic runtime. All printing goes through @__print_{str,int,uint},
; each taking an fd and an i1 new_line; each target provides them in
; builtins_{posix,wasm}.ll along with declarations for @write, @fflush, and
; @llvm.trap.

; @__os_args_init is posix-only; on wasm the slice stays zero-init and
; os.args() returns empty.
@__os_args = internal global {ptr, i64} zeroinitializer

; The []Str `std.os.args()` yields, read out of the global main's prologue
; filled. []Str is an aggregate, so it comes back through an sret slot.
define internal void @__os_args_get(ptr sret({ptr, i64}) %out) {
    %v = load {ptr, i64}, ptr @__os_args
    store {ptr, i64} %v, ptr %out
    ret void
}

; Thread-local, zero-initialized storage that std/errors.met overlays its ETrace
; on (16 KiB, must hold the ETrace). thread_local keeps concurrent error chains
; from colliding.
@__errtrace_storage = internal thread_local global [16384 x i8] zeroinitializer, align 16

define ptr @__errtrace_buf() {
    ret ptr @__errtrace_storage
}

@__main_newline = private constant [1 x i8] c"\0A"
@__panic_sep = private constant [2 x i8] c": "
@__main_failed_prefix = private constant [8 x i8] c"failed: "
@__str_true.data = private constant [4 x i8] c"true"
@__str_false.data = private constant [5 x i8] c"false"

; main resolves a returned error's debug_name and passes it here to print
; "failed: <debug_name>\n" to stderr.
define internal void @__main_print_failed(ptr %name) {
    call i64 @write(i32 2, ptr @__main_failed_prefix, i64 8)
    %data_ptr = getelementptr %Str, ptr %name, i32 0, i32 0, i32 0
    %data = load ptr, ptr %data_ptr
    %len_ptr = getelementptr %Str, ptr %name, i32 0, i32 0, i32 1
    %len = load i64, ptr %len_ptr
    call i64 @write(i32 2, ptr %data, i64 %len)
    call i64 @write(i32 2, ptr @__main_newline, i64 1)
    ret void
}

define internal void @panic(ptr byval(%Str) %s, ptr byval(%Str) %loc) noreturn noinline cold {
    %loc_data_field = getelementptr %Str, ptr %loc, i32 0, i32 0, i32 0
    %loc_data = load ptr, ptr %loc_data_field
    %loc_len_field = getelementptr %Str, ptr %loc, i32 0, i32 0, i32 1
    %loc_len = load i64, ptr %loc_len_field
    call void @__print_str(i32 1, i1 false, ptr %loc_data, i64 %loc_len)
    call void @__print_str(i32 1, i1 false, ptr @__panic_sep, i64 2)
    %s_data_field = getelementptr %Str, ptr %s, i32 0, i32 0, i32 0
    %s_data = load ptr, ptr %s_data_field
    %s_len_field = getelementptr %Str, ptr %s, i32 0, i32 0, i32 1
    %s_len = load i64, ptr %s_len_field
    call void @__print_str(i32 1, i1 true, ptr %s_data, i64 %s_len)
    call i32 @fflush(ptr null)
    call void @llvm.trap()
    unreachable
}

define internal void @DebugIntern.print_str(ptr byval(%Str) %s, i64 %fd, i1 %nl) {
    %data_field = getelementptr %Str, ptr %s, i32 0, i32 0, i32 0
    %data = load ptr, ptr %data_field
    %len_field = getelementptr %Str, ptr %s, i32 0, i32 0, i32 1
    %len = load i64, ptr %len_field
    %fd32 = trunc i64 %fd to i32
    call void @__print_str(i32 %fd32, i1 %nl, ptr %data, i64 %len)
    ret void
}

define internal void @DebugIntern.print_int(i64 %n, i64 %fd, i1 %nl) {
    %fd32 = trunc i64 %fd to i32
    call void @__print_int(i32 %fd32, i1 %nl, i64 %n)
    ret void
}

define internal void @DebugIntern.print_uint(i64 %n, i64 %fd, i1 %nl) {
    %fd32 = trunc i64 %fd to i32
    call void @__print_uint(i32 %fd32, i1 %nl, i64 %n)
    ret void
}

define internal void @DebugIntern.print_bool(i1 %b, i64 %fd, i1 %nl) {
    %fd32 = trunc i64 %fd to i32
    %str = select i1 %b, ptr @__str_true.data, ptr @__str_false.data
    %len = select i1 %b, i64 4, i64 5
    call void @__print_str(i32 %fd32, i1 %nl, ptr %str, i64 %len)
    ret void
}

define internal void @DebugIntern.print_float(double %n, i64 %fd, i1 %nl) {
    %fd32 = trunc i64 %fd to i32
    call void @__print_float(i32 %fd32, i1 %nl, double %n)
    ret void
}

define internal void @DebugIntern.print_f32(float %n, i64 %fd, i1 %nl) {
    %fd32 = trunc i64 %fd to i32
    %d = fpext float %n to double
    call void @__print_float(i32 %fd32, i1 %nl, double %d)
    ret void
}

; __print_float writes %x with a plain "%g" (adequate debug output; the stdlib's
; shortest formatting lives in the prelude) and emits it via @__print_str.
define internal void @__print_float(i32 %fd, i1 %nl, double %x) {
    %buf = alloca [48 x i8], align 1
    %len = call i64 @__snprintf_float(double %x, i64 6, i8 103, ptr %buf, i64 48)
    call void @__print_str(i32 %fd, i1 %nl, ptr %buf, i64 %len)
    ret void
}

@__arena_dbg_open  = private constant [9 x i8] c"arena [0x"
@__arena_dbg_close = private constant [2 x i8] c"] "

; __print_hex_u64 writes %n as 16 zero-padded lowercase hex digits.
define internal void @__print_hex_u64(i64 %n) {
entry:
    %buf = alloca [16 x i8], align 1
    br label %loop
loop:
    %i = phi i64 [ 0, %entry ], [ %i_next, %loop ]
    %shift_idx = sub i64 15, %i
    %shift_bits = shl i64 %shift_idx, 2
    %shifted = lshr i64 %n, %shift_bits
    %nibble = and i64 %shifted, 15
    %is_letter = icmp uge i64 %nibble, 10
    ; '0' = 48, 'a' - 10 = 87.
    %offset = select i1 %is_letter, i64 87, i64 48
    %code = add i64 %nibble, %offset
    %ch = trunc i64 %code to i8
    %p = getelementptr inbounds i8, ptr %buf, i64 %i
    store i8 %ch, ptr %p, align 1
    %i_next = add i64 %i, 1
    %done = icmp eq i64 %i_next, 16
    br i1 %done, label %exit, label %loop
exit:
    call void @__print_str(i32 1, i1 false, ptr %buf, i64 16)
    ret void
}

; Prints "arena [0x<hex>] " then %fmt with "$1"/"$2" replaced by %arg1/%arg2.
define internal i32 @arena_debug_print(ptr %fmt, i64 %fmt_len, i64 %arena_ptr, i64 %arg1, i64 %arg2) {
entry:
    call void @__print_str(i32 1, i1 false, ptr @__arena_dbg_open, i64 9)
    call void @__print_hex_u64(i64 %arena_ptr)
    call void @__print_str(i32 1, i1 false, ptr @__arena_dbg_close, i64 2)
    br label %scan
scan:
    %i = phi i64 [ 0, %entry ], [ %i_adv, %advance ], [ %i_after_ph, %emit_arg ]
    %start = phi i64 [ 0, %entry ], [ %start, %advance ], [ %i_after_ph, %emit_arg ]
    %at_end = icmp uge i64 %i, %fmt_len
    br i1 %at_end, label %tail, label %check_dollar
check_dollar:
    %p = getelementptr inbounds i8, ptr %fmt, i64 %i
    %b = load i8, ptr %p, align 1
    %is_dollar = icmp eq i8 %b, 36 ; '$'
    br i1 %is_dollar, label %check_digit, label %advance
check_digit:
    %i_plus1 = add i64 %i, 1
    %past = icmp uge i64 %i_plus1, %fmt_len
    br i1 %past, label %advance, label %load_digit
load_digit:
    %pn = getelementptr inbounds i8, ptr %fmt, i64 %i_plus1
    %bn = load i8, ptr %pn, align 1
    %is_1 = icmp eq i8 %bn, 49 ; '1'
    %is_2 = icmp eq i8 %bn, 50 ; '2'
    %is_12 = or i1 %is_1, %is_2
    br i1 %is_12, label %emit_ph, label %advance
emit_ph:
    ; Flush the literal chunk [start, i) before emitting the placeholder.
    %chunk_len = sub i64 %i, %start
    %chunk_nonempty = icmp ne i64 %chunk_len, 0
    br i1 %chunk_nonempty, label %flush_lit, label %emit_arg
flush_lit:
    %chunk_ptr = getelementptr inbounds i8, ptr %fmt, i64 %start
    call void @__print_str(i32 1, i1 false, ptr %chunk_ptr, i64 %chunk_len)
    br label %emit_arg
emit_arg:
    %arg_val = select i1 %is_1, i64 %arg1, i64 %arg2
    call void @__print_uint(i32 1, i1 false, i64 %arg_val)
    %i_after_ph = add i64 %i_plus1, 1
    br label %scan
advance:
    %i_adv = add i64 %i, 1
    br label %scan
tail:
    %tail_len = sub i64 %fmt_len, %start
    %tail_nonempty = icmp ne i64 %tail_len, 0
    br i1 %tail_nonempty, label %flush_tail, label %done
flush_tail:
    %tail_ptr = getelementptr inbounds i8, ptr %fmt, i64 %start
    call void @__print_str(i32 1, i1 false, ptr %tail_ptr, i64 %tail_len)
    br label %done
done:
    ret i32 0
}

define internal void @__fill_cpy(ptr %dst, ptr %val, i64 %elem_size, i64 %count) {
entry:
    br label %loop
loop:
    %i = phi i64 [ 0, %entry ], [ %next_i, %body ]
    %curr_ptr = phi ptr [ %dst, %entry ], [ %next_ptr, %body ]
    %done = icmp sge i64 %i, %count
    br i1 %done, label %exit, label %body
body:
    call void @llvm.memcpy.p0.p0.i64(ptr %curr_ptr, ptr %val, i64 %elem_size, i1 false)
    %next_i = add i64 %i, 1
    %next_ptr = getelementptr i8, ptr %curr_ptr, i64 %elem_size
    br label %loop
exit:
    ret void
}

; Report whether two slices hold the same bytes: the same length, and then the
; same content.
;
; %a and %b point at the two {ptr, i64} headers, which is also what a pointer
; to a Str is, and %elem_size is the size of one element in bytes. The bytes
; themselves are compared by @__bytes_eq.
;
; This is only right for elements that are equal exactly when their bytes
; are. A float is not: NaN differs from itself, and 0.0 equals -0.0.
define internal i1 @__slice_eq_bytes(ptr %a, ptr %b, i64 %elem_size) {
entry:
    %a_len_field = getelementptr {ptr, i64}, ptr %a, i32 0, i32 1
    %a_len = load i64, ptr %a_len_field
    %b_len_field = getelementptr {ptr, i64}, ptr %b, i32 0, i32 1
    %b_len = load i64, ptr %b_len_field
    %same_len = icmp eq i64 %a_len, %b_len
    br i1 %same_len, label %compare, label %differ
compare:
    %a_data_field = getelementptr {ptr, i64}, ptr %a, i32 0, i32 0
    %a_data = load ptr, ptr %a_data_field
    %b_data_field = getelementptr {ptr, i64}, ptr %b, i32 0, i32 0
    %b_data = load ptr, ptr %b_data_field
    %n = mul i64 %a_len, %elem_size
    %eq = call i1 @__bytes_eq(ptr %a_data, ptr %b_data, i64 %n)
    ret i1 %eq
differ:
    ret i1 false
}

; Report whether the %n bytes at %a and at %b are the same.
;
; Up to 16 bytes are compared with two loads that overlap if there are fewer
; bytes than both can hold:
;
;     11 bytes   abcdefghijk
;     first 8    abcdefgh
;     last 8        defghijk
;
; Longer ones are compared 16 bytes at a time. The last 16 overlap with the
; ones before if %n is not a multiple of 16.
;
; There is no call to memcmp for them either, although it is faster from about
; 50 bytes on. A call in a loop makes LLVM move the values of that loop to the
; stack, even if it is almost never reached. This made the lookup of short
; strings in a map take twice as long.
define internal i1 @__bytes_eq(ptr %a, ptr %b, i64 %n) alwaysinline {
entry:
    %is_long = icmp ugt i64 %n, 16
    br i1 %is_long, label %long, label %short
long:
    %last_16 = sub i64 %n, 16
    br label %loop
loop:
    %i = phi i64 [ 0, %long ], [ %next, %step ]
    %more = icmp ult i64 %i, %last_16
    %at = select i1 %more, i64 %i, i64 %last_16
    %a_16_ptr = getelementptr i8, ptr %a, i64 %at
    %a_16 = load i128, ptr %a_16_ptr, align 1
    %b_16_ptr = getelementptr i8, ptr %b, i64 %at
    %b_16 = load i128, ptr %b_16_ptr, align 1
    %eq_16 = icmp eq i128 %a_16, %b_16
    br i1 %eq_16, label %step, label %differ
step:
    %next = add i64 %i, 16
    br i1 %more, label %loop, label %same
same:
    ret i1 true
differ:
    ret i1 false
short:
    %has_8 = icmp uge i64 %n, 8
    br i1 %has_8, label %from_8_to_16, label %below_8
from_8_to_16:
    %last_8 = sub i64 %n, 8
    %a0 = load i64, ptr %a, align 1
    %b0 = load i64, ptr %b, align 1
    %diff0 = xor i64 %a0, %b0
    %a1_ptr = getelementptr i8, ptr %a, i64 %last_8
    %a1 = load i64, ptr %a1_ptr, align 1
    %b1_ptr = getelementptr i8, ptr %b, i64 %last_8
    %b1 = load i64, ptr %b1_ptr, align 1
    %diff1 = xor i64 %a1, %b1
    %diff_8 = or i64 %diff0, %diff1
    %eq_8 = icmp eq i64 %diff_8, 0
    ret i1 %eq_8
below_8:
    %has_4 = icmp uge i64 %n, 4
    br i1 %has_4, label %from_4_to_7, label %below_4
from_4_to_7:
    %last_4 = sub i64 %n, 4
    %a2 = load i32, ptr %a, align 1
    %b2 = load i32, ptr %b, align 1
    %diff2 = xor i32 %a2, %b2
    %a3_ptr = getelementptr i8, ptr %a, i64 %last_4
    %a3 = load i32, ptr %a3_ptr, align 1
    %b3_ptr = getelementptr i8, ptr %b, i64 %last_4
    %b3 = load i32, ptr %b3_ptr, align 1
    %diff3 = xor i32 %a3, %b3
    %diff_4 = or i32 %diff2, %diff3
    %eq_4 = icmp eq i32 %diff_4, 0
    ret i1 %eq_4
below_4:
    %is_empty = icmp eq i64 %n, 0
    br i1 %is_empty, label %empty, label %from_1_to_3
empty:
    ret i1 true
from_1_to_3:
    ; The first, the middle and the last byte are all there are.
    %middle = lshr i64 %n, 1
    %last = sub i64 %n, 1
    %a4 = load i8, ptr %a, align 1
    %b4 = load i8, ptr %b, align 1
    %diff4 = xor i8 %a4, %b4
    %a5_ptr = getelementptr i8, ptr %a, i64 %middle
    %a5 = load i8, ptr %a5_ptr, align 1
    %b5_ptr = getelementptr i8, ptr %b, i64 %middle
    %b5 = load i8, ptr %b5_ptr, align 1
    %diff5 = xor i8 %a5, %b5
    %a6_ptr = getelementptr i8, ptr %a, i64 %last
    %a6 = load i8, ptr %a6_ptr, align 1
    %b6_ptr = getelementptr i8, ptr %b, i64 %last
    %b6 = load i8, ptr %b6_ptr, align 1
    %diff6 = xor i8 %a6, %b6
    %diff_first = or i8 %diff4, %diff5
    %diff_1 = or i8 %diff_first, %diff6
    %eq_1 = icmp eq i8 %diff_1, 0
    ret i1 %eq_1
}

; >>> Signed widening conversions.

define internal i16 @"I8.to_i16"(i8 %v) alwaysinline {
    %r = sext i8 %v to i16
    ret i16 %r
}
define internal i32 @"I8.to_i32"(i8 %v) alwaysinline {
    %r = sext i8 %v to i32
    ret i32 %r
}
define internal i64 @"I8.to_int"(i8 %v) alwaysinline {
    %r = sext i8 %v to i64
    ret i64 %r
}
define internal i32 @"I16.to_i32"(i16 %v) alwaysinline {
    %r = sext i16 %v to i32
    ret i32 %r
}
define internal i64 @"I16.to_int"(i16 %v) alwaysinline {
    %r = sext i16 %v to i64
    ret i64 %r
}
define internal i64 @"I32.to_int"(i32 %v) alwaysinline {
    %r = sext i32 %v to i64
    ret i64 %r
}

; >>> Unsigned widening conversions.

define internal i16 @"U8.to_u16"(i8 %v) alwaysinline {
    %r = zext i8 %v to i16
    ret i16 %r
}
define internal i32 @"U8.to_u32"(i8 %v) alwaysinline {
    %r = zext i8 %v to i32
    ret i32 %r
}
define internal i64 @"U8.to_u64"(i8 %v) alwaysinline {
    %r = zext i8 %v to i64
    ret i64 %r
}
define internal i32 @"U16.to_u32"(i16 %v) alwaysinline {
    %r = zext i16 %v to i32
    ret i32 %r
}
define internal i64 @"U16.to_u64"(i16 %v) alwaysinline {
    %r = zext i16 %v to i64
    ret i64 %r
}
define internal i64 @"U32.to_u64"(i32 %v) alwaysinline {
    %r = zext i32 %v to i64
    ret i64 %r
}

; >>> Unsigned to signed widening conversions.

define internal i16 @"U8.to_i16"(i8 %v) alwaysinline {
    %r = zext i8 %v to i16
    ret i16 %r
}
define internal i32 @"U8.to_i32"(i8 %v) alwaysinline {
    %r = zext i8 %v to i32
    ret i32 %r
}
define internal i64 @"U8.to_int"(i8 %v) alwaysinline {
    %r = zext i8 %v to i64
    ret i64 %r
}
define internal i32 @"U16.to_i32"(i16 %v) alwaysinline {
    %r = zext i16 %v to i32
    ret i32 %r
}
define internal i64 @"U16.to_int"(i16 %v) alwaysinline {
    %r = zext i16 %v to i64
    ret i64 %r
}
define internal i64 @"U32.to_int"(i32 %v) alwaysinline {
    %r = zext i32 %v to i64
    ret i64 %r
}

; >>> Signed narrowing wrapping conversions (trunc).

define internal i8 @"I16.to_i8_wrapping"(i16 %v) alwaysinline {
    %r = trunc i16 %v to i8
    ret i8 %r
}
define internal i8 @"I32.to_i8_wrapping"(i32 %v) alwaysinline {
    %r = trunc i32 %v to i8
    ret i8 %r
}
define internal i8 @"Int.to_i8_wrapping"(i64 %v) alwaysinline {
    %r = trunc i64 %v to i8
    ret i8 %r
}
define internal i16 @"I32.to_i16_wrapping"(i32 %v) alwaysinline {
    %r = trunc i32 %v to i16
    ret i16 %r
}
define internal i16 @"Int.to_i16_wrapping"(i64 %v) alwaysinline {
    %r = trunc i64 %v to i16
    ret i16 %r
}
define internal i32 @"Int.to_i32_wrapping"(i64 %v) alwaysinline {
    %r = trunc i64 %v to i32
    ret i32 %r
}

; >>> Unsigned narrowing wrapping conversions (trunc).

define internal i8 @"U16.to_u8_wrapping"(i16 %v) alwaysinline {
    %r = trunc i16 %v to i8
    ret i8 %r
}
define internal i8 @"U32.to_u8_wrapping"(i32 %v) alwaysinline {
    %r = trunc i32 %v to i8
    ret i8 %r
}
define internal i8 @"U64.to_u8_wrapping"(i64 %v) alwaysinline {
    %r = trunc i64 %v to i8
    ret i8 %r
}
define internal i16 @"U32.to_u16_wrapping"(i32 %v) alwaysinline {
    %r = trunc i32 %v to i16
    ret i16 %r
}
define internal i16 @"U64.to_u16_wrapping"(i64 %v) alwaysinline {
    %r = trunc i64 %v to i16
    ret i16 %r
}
define internal i32 @"U64.to_u32_wrapping"(i64 %v) alwaysinline {
    %r = trunc i64 %v to i32
    ret i32 %r
}

; >>> Unsigned to signed narrowing/same-width wrapping conversions.

define internal i8 @"U8.to_i8_wrapping"(i8 %v) alwaysinline {
    ret i8 %v
}
define internal i16 @"U16.to_i16_wrapping"(i16 %v) alwaysinline {
    ret i16 %v
}
define internal i8 @"U16.to_i8_wrapping"(i16 %v) alwaysinline {
    %r = trunc i16 %v to i8
    ret i8 %r
}
define internal i32 @"U32.to_i32_wrapping"(i32 %v) alwaysinline {
    ret i32 %v
}
define internal i16 @"U32.to_i16_wrapping"(i32 %v) alwaysinline {
    %r = trunc i32 %v to i16
    ret i16 %r
}
define internal i8 @"U32.to_i8_wrapping"(i32 %v) alwaysinline {
    %r = trunc i32 %v to i8
    ret i8 %r
}
define internal i64 @"U64.to_int_wrapping"(i64 %v) alwaysinline {
    ret i64 %v
}
define internal i32 @"U64.to_i32_wrapping"(i64 %v) alwaysinline {
    %r = trunc i64 %v to i32
    ret i32 %r
}

; >>> Signed to unsigned wrapping conversions.

define internal i8 @"I8.to_u8_wrapping"(i8 %v) alwaysinline {
    ret i8 %v
}
define internal i16 @"I8.to_u16_wrapping"(i8 %v) alwaysinline {
    %r = sext i8 %v to i16
    ret i16 %r
}
define internal i32 @"I8.to_u32_wrapping"(i8 %v) alwaysinline {
    %r = sext i8 %v to i32
    ret i32 %r
}
define internal i64 @"I8.to_u64_wrapping"(i8 %v) alwaysinline {
    %r = sext i8 %v to i64
    ret i64 %r
}
define internal i8 @"I16.to_u8_wrapping"(i16 %v) alwaysinline {
    %r = trunc i16 %v to i8
    ret i8 %r
}
define internal i16 @"I16.to_u16_wrapping"(i16 %v) alwaysinline {
    ret i16 %v
}
define internal i32 @"I16.to_u32_wrapping"(i16 %v) alwaysinline {
    %r = sext i16 %v to i32
    ret i32 %r
}
define internal i64 @"I16.to_u64_wrapping"(i16 %v) alwaysinline {
    %r = sext i16 %v to i64
    ret i64 %r
}
define internal i8 @"I32.to_u8_wrapping"(i32 %v) alwaysinline {
    %r = trunc i32 %v to i8
    ret i8 %r
}
define internal i16 @"I32.to_u16_wrapping"(i32 %v) alwaysinline {
    %r = trunc i32 %v to i16
    ret i16 %r
}
define internal i32 @"I32.to_u32_wrapping"(i32 %v) alwaysinline {
    ret i32 %v
}
define internal i64 @"I32.to_u64_wrapping"(i32 %v) alwaysinline {
    %r = sext i32 %v to i64
    ret i64 %r
}
define internal i8 @"Int.to_u8_wrapping"(i64 %v) alwaysinline {
    %r = trunc i64 %v to i8
    ret i8 %r
}
define internal i16 @"Int.to_u16_wrapping"(i64 %v) alwaysinline {
    %r = trunc i64 %v to i16
    ret i16 %r
}
define internal i32 @"Int.to_u32_wrapping"(i64 %v) alwaysinline {
    %r = trunc i64 %v to i32
    ret i32 %r
}
define internal i64 @"Int.to_u64_wrapping"(i64 %v) alwaysinline {
    ret i64 %v
}

; >>> Float conversions. Float is f64 (double), F32 is f32 (float). Float-to-int
; truncates toward zero and saturates (NaN -> 0, overflow -> Int min/max) so the
; result is identical on every target; raw fptosi would be target-divergent poison.

define internal float @"Float.to_f32"(double %v) alwaysinline {
    %r = fptrunc double %v to float
    ret float %r
}
define internal i64 @"Float.to_int_clamped"(double %v) alwaysinline {
    %r = call i64 @llvm.fptosi.sat.i64.f64(double %v)
    ret i64 %r
}
define internal double @"F32.to_float"(float %v) alwaysinline {
    %r = fpext float %v to double
    ret double %r
}
define internal i64 @"F32.to_int_clamped"(float %v) alwaysinline {
    %r = call i64 @llvm.fptosi.sat.i64.f32(float %v)
    ret i64 %r
}
define internal double @"Int.to_float"(i64 %v) alwaysinline {
    %r = sitofp i64 %v to double
    ret double %r
}
define internal float @"Int.to_f32"(i64 %v) alwaysinline {
    %r = sitofp i64 %v to float
    ret float %r
}

; >>> Float predicates. is_nan via the unordered self-compare; is_inf compares
; against the +/-Inf bit patterns (float constants use the 16-digit double form).

define internal i1 @"Float.is_nan"(double %v) alwaysinline {
    %r = fcmp uno double %v, %v
    ret i1 %r
}
define internal i1 @"Float.is_inf"(double %v) alwaysinline {
    %pos = fcmp oeq double %v, 0x7FF0000000000000
    %neg = fcmp oeq double %v, 0xFFF0000000000000
    %r = or i1 %pos, %neg
    ret i1 %r
}
define internal i1 @"F32.is_nan"(float %v) alwaysinline {
    %r = fcmp uno float %v, %v
    ret i1 %r
}
define internal i1 @"F32.is_inf"(float %v) alwaysinline {
    %pos = fcmp oeq float %v, 0x7FF0000000000000
    %neg = fcmp oeq float %v, 0xFFF0000000000000
    %r = or i1 %pos, %neg
    ret i1 %r
}
define internal i64 @"Float.to_bits"(double %v) alwaysinline {
    %r = bitcast double %v to i64
    ret i64 %r
}
define internal i32 @"F32.to_bits"(float %v) alwaysinline {
    %r = bitcast float %v to i32
    ret i32 %r
}
define internal double @"Float.from_bits"(i64 %bits) alwaysinline {
    %r = bitcast i64 %bits to double
    ret double %r
}
define internal float @"F32.from_bits"(i32 %bits) alwaysinline {
    %r = bitcast i32 %bits to float
    ret float %r
}

; >>> Rune builtins.

define internal i32 @"Rune.to_u32"(i32 %v) alwaysinline {
    ret i32 %v
}

@str_division_by_zero.data = private constant [16 x i8] c"division by zero"
@str_division_by_zero = private constant %Str { { ptr, i64 } { ptr @str_division_by_zero.data, i64 16 } }
@str_illegal_rune.data = private constant [12 x i8] c"illegal rune"
@str_illegal_rune = private constant %Str { { ptr, i64 } { ptr @str_illegal_rune.data, i64 12 } }
@str_integer_overflow.data = private constant [16 x i8] c"integer overflow"
@str_integer_overflow = private constant %Str { { ptr, i64 } { ptr @str_integer_overflow.data, i64 16 } }
@str_index_out_of_bounds.data = private constant [19 x i8] c"index out of bounds"
@str_index_out_of_bounds = private constant %Str { { ptr, i64 } { ptr @str_index_out_of_bounds.data, i64 19 } }
@str_slice_out_of_bounds.data = private constant [19 x i8] c"slice out of bounds"
@str_slice_out_of_bounds = private constant %Str { { ptr, i64 } { ptr @str_slice_out_of_bounds.data, i64 19 } }
@str_slice_length_out_of_range.data = private constant [25 x i8] c"slice length out of range"
@str_slice_length_out_of_range = private constant %Str { { ptr, i64 } { ptr @str_slice_length_out_of_range.data, i64 25 } }
@str_shift_out_of_range.data = private constant [24 x i8] c"shift count out of range"
@str_shift_out_of_range = private constant %Str { { ptr, i64 } { ptr @str_shift_out_of_range.data, i64 24 } }
@str_misaligned_pointer.data = private constant [18 x i8] c"misaligned pointer"
@str_misaligned_pointer = private constant %Str { { ptr, i64 } { ptr @str_misaligned_pointer.data, i64 18 } }

; __fun_ptr_ctx_copy copies a closure's capture context to the arena.
; The context is prefixed by an i64 size (see genClosureMake).
; Returns null if data_ptr is null (non-capturing function).
; The prefix sits right before the context, and every arena block is 16-byte
; aligned, so 8 bytes of padding lead the copy: that puts the context itself
; on a 16-byte boundary, which a 128-bit capture needs.
define internal ptr @__fun_ptr_ctx_copy(ptr %arena, ptr %data_ptr) alwaysinline {
    %is_null = icmp eq ptr %data_ptr, null
    br i1 %is_null, label %ret_null, label %do_copy
ret_null:
    ret ptr null
do_copy:
    %base = getelementptr i8, ptr %data_ptr, i64 -8
    %size = load i64, ptr %base
    %total = add i64 %size, 8
    %block = call ptr @runtime$arena.arena_alloc(ptr %arena, i64 %total)
    %new_base = getelementptr i8, ptr %block, i64 8
    call void @llvm.memcpy.p0.p0.i64(ptr %new_base, ptr %base, i64 %size, i1 false)
    %new_ctx = getelementptr i8, ptr %new_base, i64 8
    ret ptr %new_ctx
}

; >>> 128-bit widening conversions (lossless).

define internal i128 @"U8.to_u128"(i8 %v) alwaysinline {
    %r = zext i8 %v to i128
    ret i128 %r
}
define internal i128 @"U8.to_i128"(i8 %v) alwaysinline {
    %r = zext i8 %v to i128
    ret i128 %r
}
define internal i128 @"U16.to_u128"(i16 %v) alwaysinline {
    %r = zext i16 %v to i128
    ret i128 %r
}
define internal i128 @"U16.to_i128"(i16 %v) alwaysinline {
    %r = zext i16 %v to i128
    ret i128 %r
}
define internal i128 @"U32.to_u128"(i32 %v) alwaysinline {
    %r = zext i32 %v to i128
    ret i128 %r
}
define internal i128 @"U32.to_i128"(i32 %v) alwaysinline {
    %r = zext i32 %v to i128
    ret i128 %r
}
define internal i128 @"U64.to_u128"(i64 %v) alwaysinline {
    %r = zext i64 %v to i128
    ret i128 %r
}
define internal i128 @"U64.to_i128"(i64 %v) alwaysinline {
    %r = zext i64 %v to i128
    ret i128 %r
}
define internal i128 @"I8.to_i128"(i8 %v) alwaysinline {
    %r = sext i8 %v to i128
    ret i128 %r
}
define internal i128 @"I16.to_i128"(i16 %v) alwaysinline {
    %r = sext i16 %v to i128
    ret i128 %r
}
define internal i128 @"I32.to_i128"(i32 %v) alwaysinline {
    %r = sext i32 %v to i128
    ret i128 %r
}
define internal i128 @"Int.to_i128"(i64 %v) alwaysinline {
    %r = sext i64 %v to i128
    ret i128 %r
}

; >>> 128-bit narrowing wrapping conversions (trunc).

define internal i8 @"U128.to_u8_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i8
    ret i8 %r
}
define internal i8 @"I128.to_u8_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i8
    ret i8 %r
}
define internal i16 @"U128.to_u16_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i16
    ret i16 %r
}
define internal i16 @"I128.to_u16_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i16
    ret i16 %r
}
define internal i32 @"U128.to_u32_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i32
    ret i32 %r
}
define internal i32 @"I128.to_u32_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i32
    ret i32 %r
}
define internal i64 @"U128.to_u64_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i64
    ret i64 %r
}
define internal i64 @"I128.to_u64_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i64
    ret i64 %r
}
define internal i64 @"U128.to_int_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i64
    ret i64 %r
}
define internal i64 @"I128.to_int_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i64
    ret i64 %r
}
define internal i8 @"U128.to_i8_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i8
    ret i8 %r
}
define internal i8 @"I128.to_i8_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i8
    ret i8 %r
}
define internal i16 @"U128.to_i16_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i16
    ret i16 %r
}
define internal i16 @"I128.to_i16_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i16
    ret i16 %r
}
define internal i32 @"U128.to_i32_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i32
    ret i32 %r
}
define internal i32 @"I128.to_i32_wrapping"(i128 %v) alwaysinline {
    %r = trunc i128 %v to i32
    ret i32 %r
}

; >>> 128-bit same-width reinterpretation.

define internal i128 @"U128.to_i128_wrapping"(i128 %v) alwaysinline {
    ret i128 %v
}
define internal i128 @"I128.to_u128_wrapping"(i128 %v) alwaysinline {
    ret i128 %v
}

; >>> Signed 64-bit into unsigned 128-bit (wrapping, sign-extends the pattern).

define internal i128 @"Int.to_u128_wrapping"(i64 %v) alwaysinline {
    %r = sext i64 %v to i128
    ret i128 %r
}
define internal i128 @"I8.to_u128_wrapping"(i8 %v) alwaysinline {
    %r = sext i8 %v to i128
    ret i128 %r
}
define internal i128 @"I16.to_u128_wrapping"(i16 %v) alwaysinline {
    %r = sext i16 %v to i128
    ret i128 %r
}
define internal i128 @"I32.to_u128_wrapping"(i32 %v) alwaysinline {
    %r = sext i32 %v to i128
    ret i128 %r
}

; >>> 128-bit division and remainder.

; A 64-bit divisor uses hardware 64-bit divides, via Knuth D over 32-bit limbs
; when the dividend needs both words. A 128-bit divisor falls back to
; shift-subtract over the significant bits, ~3x slower than Rust's.
define internal i128 @__metall_udivmod(i128 %0, i128 %1, ptr writeonly %2) {
  %4 = lshr i128 %0, 64
  %5 = trunc nuw i128 %4 to i64
  %6 = trunc i128 %0 to i64
  %7 = lshr i128 %1, 64
  %8 = trunc nuw i128 %7 to i64
  %9 = trunc i128 %1 to i64
  %10 = icmp eq i64 %8, 0
  br i1 %10, label %11, label %94

11:                                               ; preds = %3
  %12 = icmp eq i64 %9, 0
  br i1 %12, label %13, label %16

13:                                               ; preds = %11
  %14 = icmp eq ptr %2, null
  br i1 %14, label %122, label %15

15:                                               ; preds = %13
  store i128 0, ptr %2, align 16
  br label %122

16:                                               ; preds = %11
  %17 = icmp eq i64 %5, 0
  br i1 %17, label %18, label %27

18:                                               ; preds = %16
  %19 = icmp eq ptr %2, null
  %20 = udiv i64 %6, %9
  br i1 %19, label %25, label %21

21:                                               ; preds = %18
  %22 = mul i64 %20, %9
  %23 = sub i64 %6, %22
  %24 = zext i64 %23 to i128
  store i128 %24, ptr %2, align 16
  br label %25

25:                                               ; preds = %21, %18
  %26 = zext i64 %20 to i128
  br label %122

27:                                               ; preds = %16
  %28 = udiv i64 %5, %9
  %29 = mul i64 %28, %9
  %30 = sub i64 %5, %29
  %31 = tail call range(i64 0, 64) i64 @llvm.ctlz.i64(i64 %9, i1 true)
  %32 = shl i64 %9, %31
  %33 = icmp eq i64 %31, 0
  %34 = tail call i64 @llvm.fshl.i64(i64 %30, i64 %6, i64 %31)
  %35 = select i1 %33, i64 %30, i64 %34
  %36 = shl i64 %6, %31
  %37 = lshr i64 %32, 32
  %38 = and i64 %32, 4294967295
  %39 = freeze i64 %35
  %40 = freeze i64 %37
  %41 = udiv i64 %39, %40
  %42 = mul i64 %41, %40
  %43 = sub i64 %39, %42
  br label %44

44:                                               ; preds = %52, %27
  %45 = phi i64 [ %43, %27 ], [ %54, %52 ]
  %46 = phi i64 [ %41, %27 ], [ %53, %52 ]
  %47 = icmp ugt i64 %46, 4294967295
  br i1 %47, label %52, label %48

48:                                               ; preds = %44
  %49 = mul nuw i64 %46, %38
  %50 = tail call i64 @llvm.fshl.i64(i64 %45, i64 %36, i64 32)
  %51 = icmp ugt i64 %49, %50
  br i1 %51, label %52, label %56

52:                                               ; preds = %48, %44
  %53 = add i64 %46, -1
  %54 = add nuw nsw i64 %45, %37
  %55 = icmp ugt i64 %54, 4294967295
  br i1 %55, label %56, label %44

56:                                               ; preds = %52, %48
  %57 = phi i64 [ %53, %52 ], [ %46, %48 ]
  %58 = tail call i64 @llvm.fshl.i64(i64 %35, i64 %36, i64 32)
  %59 = mul i64 %57, %32
  %60 = sub i64 %58, %59
  %61 = freeze i64 %60
  %62 = freeze i64 %37
  %63 = udiv i64 %61, %62
  %64 = mul i64 %63, %62
  %65 = sub i64 %61, %64
  %66 = and i64 %36, 4294967295
  br label %67

67:                                               ; preds = %76, %56
  %68 = phi i64 [ %65, %56 ], [ %78, %76 ]
  %69 = phi i64 [ %63, %56 ], [ %77, %76 ]
  %70 = icmp ugt i64 %69, 4294967295
  br i1 %70, label %76, label %71

71:                                               ; preds = %67
  %72 = mul nuw i64 %69, %38
  %73 = shl nuw i64 %68, 32
  %74 = or disjoint i64 %73, %66
  %75 = icmp ugt i64 %72, %74
  br i1 %75, label %76, label %80

76:                                               ; preds = %71, %67
  %77 = add i64 %69, -1
  %78 = add nuw nsw i64 %68, %37
  %79 = icmp ugt i64 %78, 4294967295
  br i1 %79, label %80, label %67

80:                                               ; preds = %71, %76
  %81 = phi i64 [ %77, %76 ], [ %69, %71 ]
  %82 = shl i64 %57, 32
  %83 = add i64 %81, %82
  %84 = icmp eq ptr %2, null
  br i1 %84, label %89, label %85

85:                                               ; preds = %80
  %86 = mul i64 %83, %9
  %87 = sub i64 %6, %86
  %88 = zext i64 %87 to i128
  store i128 %88, ptr %2, align 16
  br label %89

89:                                               ; preds = %85, %80
  %90 = zext i64 %28 to i128
  %91 = shl nuw i128 %90, 64
  %92 = zext i64 %83 to i128
  %93 = or disjoint i128 %91, %92
  br label %122

94:                                               ; preds = %3
  %95 = icmp ugt i64 %8, %5
  br i1 %95, label %96, label %99

96:                                               ; preds = %94
  %97 = icmp eq ptr %2, null
  br i1 %97, label %122, label %98

98:                                               ; preds = %96
  store i128 %0, ptr %2, align 16
  br label %122

99:                                               ; preds = %94
  %100 = tail call range(i64 0, 64) i64 @llvm.ctlz.i64(i64 %8, i1 true)
  %101 = tail call range(i64 0, 64) i64 @llvm.ctlz.i64(i64 %5, i1 false)
  %102 = sub nsw i64 %100, %101
  %103 = zext nneg i64 %102 to i128
  %104 = shl i128 %1, %103
  br label %107

105:                                              ; preds = %107
  %106 = icmp eq ptr %2, null
  br i1 %106, label %122, label %121

107:                                              ; preds = %99, %107
  %108 = phi i64 [ 0, %99 ], [ %119, %107 ]
  %109 = phi i128 [ %0, %99 ], [ %117, %107 ]
  %110 = phi i128 [ 0, %99 ], [ %115, %107 ]
  %111 = phi i128 [ %104, %99 ], [ %118, %107 ]
  %112 = shl i128 %110, 1
  %113 = icmp uge i128 %109, %111
  %114 = zext i1 %113 to i128
  %115 = or disjoint i128 %112, %114
  %116 = select i1 %113, i128 %111, i128 0
  %117 = sub i128 %109, %116
  %118 = lshr i128 %111, 1
  %119 = add nuw i64 %108, 1
  %120 = icmp ult i64 %108, %102
  br i1 %120, label %107, label %105

121:                                              ; preds = %105
  store i128 %117, ptr %2, align 16
  br label %122

122:                                              ; preds = %105, %121, %96, %98, %13, %15, %89, %25
  %123 = phi i128 [ %26, %25 ], [ %93, %89 ], [ 0, %15 ], [ 0, %13 ], [ 0, %98 ], [ 0, %96 ], [ %115, %121 ], [ %115, %105 ]
  ret i128 %123
}

; Make sure LLVM does not see these functions as unused and strips them.
@llvm.compiler.used = appending global [8 x ptr] [
    ptr @__udivti3, ptr @__umodti3, ptr @__divti3, ptr @__modti3, ptr @__muloti4,
    ptr @__ashlti3, ptr @__lshrti3, ptr @__ashrti3
], section "llvm.metadata"

; LLVM has no 128-bit divide instruction. It rewrites `/` and `%` on i128 into
; calls to these four names and expects the runtime to define them. compiler-rt
; and libgcc do; we depend on neither, so they are defined here.
;
; They are internal so a program that links C code cannot collide with them,
; and listed in `compiler.used` above so the optimizer keeps them anyway: LLVM
; adds the calls at the very end, so until then these four look unused. Drop
; that list and optimized wasm builds fail with an unresolved __udivti3.
define internal i128 @__udivti3(i128 %0, i128 %1) {
  %3 = tail call i128 @__metall_udivmod(i128 %0, i128 %1, ptr null)
  ret i128 %3
}
define internal i128 @__umodti3(i128 %0, i128 %1) {
  %3 = alloca i128, align 16
  %4 = call i128 @__metall_udivmod(i128 %0, i128 %1, ptr %3)
  %5 = load i128, ptr %3, align 16
  ret i128 %5
}
define internal i128 @__divti3(i128 %0, i128 %1) {
  %3 = xor i128 %1, %0
  %4 = tail call i128 @llvm.abs.i128(i128 %0, i1 false)
  %5 = tail call i128 @llvm.abs.i128(i128 %1, i1 false)
  %6 = tail call i128 @__metall_udivmod(i128 %4, i128 %5, ptr null)
  %7 = sub nsw i128 0, %6
  %8 = icmp slt i128 %3, 0
  %9 = select i1 %8, i128 %7, i128 %6
  ret i128 %9
}
define internal i128 @__modti3(i128 %0, i128 %1) {
  %3 = alloca i128, align 16
  %4 = icmp slt i128 %0, 0
  %5 = tail call i128 @llvm.abs.i128(i128 %0, i1 false)
  %6 = tail call i128 @llvm.abs.i128(i128 %1, i1 false)
  %7 = call i128 @__metall_udivmod(i128 %5, i128 %6, ptr %3)
  %8 = load i128, ptr %3, align 16
  %9 = sub nsw i128 0, %8
  %10 = select i1 %4, i128 %9, i128 %8
  ret i128 %10
}

; A signed 128-bit multiply that reports overflow. Targets without a native
; expansion of llvm.smul.with.overflow.i128 (wasm) call it by this name, the
; same way they call the divide helpers above, and it is kept alive the same
; way. It multiplies the magnitudes through the unsigned intrinsic, which
; every target expands inline, and then checks the result against the signed
; range for the product's sign: down to -2^127, up to 2^127 - 1. The returned
; value is the wrapped product either way.
define internal i128 @__muloti4(i128 %a, i128 %b, ptr %overflow) {
    %a_neg = icmp slt i128 %a, 0
    %a_flip = sub i128 0, %a
    %ua = select i1 %a_neg, i128 %a_flip, i128 %a
    %b_neg = icmp slt i128 %b, 0
    %b_flip = sub i128 0, %b
    %ub = select i1 %b_neg, i128 %b_flip, i128 %b
    %pair = call {i128, i1} @llvm.umul.with.overflow.i128(i128 %ua, i128 %ub)
    %p = extractvalue {i128, i1} %pair, 0
    %wide = extractvalue {i128, i1} %pair, 1
    %neg = xor i1 %a_neg, %b_neg
    %limit = select i1 %neg, i128 -170141183460469231731687303715884105728, i128 170141183460469231731687303715884105727
    %too_big = icmp ugt i128 %p, %limit
    %ovf = or i1 %wide, %too_big
    %flag = zext i1 %ovf to i32
    store i32 %flag, ptr %overflow
    %p_flip = sub i128 0, %p
    %r = select i1 %neg, i128 %p_flip, i128 %p
    ret i128 %r
}

; >>> 128-bit variable shifts, for targets that cannot do them natively (wasm).
; They are internal and kept alive for the same reasons as the divide helpers.

define internal i128 @__ashlti3(i128 %0, i32 %1) {
  %3 = trunc i128 %0 to i64
  %4 = lshr i128 %0, 64
  %5 = trunc nuw i128 %4 to i64
  %6 = and i32 %1, 127
  %7 = icmp eq i32 %6, 0
  br i1 %7, label %29, label %8

8:                                                ; preds = %2
  %9 = icmp ugt i32 %6, 63
  br i1 %9, label %10, label %14

10:                                               ; preds = %8
  %11 = add nsw i32 %6, -64
  %12 = zext nneg i32 %11 to i64
  %13 = shl i64 %3, %12
  br label %22

14:                                               ; preds = %8
  %15 = zext nneg i32 %6 to i64
  %16 = shl i64 %5, %15
  %17 = sub nuw nsw i32 64, %6
  %18 = zext nneg i32 %17 to i64
  %19 = lshr i64 %3, %18
  %20 = or i64 %19, %16
  %21 = shl i64 %3, %15
  br label %22

22:                                               ; preds = %14, %10
  %23 = phi i64 [ 0, %10 ], [ %21, %14 ]
  %24 = phi i64 [ %13, %10 ], [ %20, %14 ]
  %25 = zext i64 %24 to i128
  %26 = shl nuw i128 %25, 64
  %27 = zext i64 %23 to i128
  %28 = or disjoint i128 %26, %27
  br label %29

29:                                               ; preds = %2, %22
  %30 = phi i128 [ %28, %22 ], [ %0, %2 ]
  ret i128 %30
}
define internal i128 @__lshrti3(i128 %0, i32 %1) {
  %3 = trunc i128 %0 to i64
  %4 = lshr i128 %0, 64
  %5 = trunc nuw i128 %4 to i64
  %6 = and i32 %1, 127
  %7 = icmp eq i32 %6, 0
  br i1 %7, label %29, label %8

8:                                                ; preds = %2
  %9 = icmp ugt i32 %6, 63
  br i1 %9, label %10, label %14

10:                                               ; preds = %8
  %11 = add nsw i32 %6, -64
  %12 = zext nneg i32 %11 to i64
  %13 = lshr i64 %5, %12
  br label %22

14:                                               ; preds = %8
  %15 = zext nneg i32 %6 to i64
  %16 = lshr i64 %3, %15
  %17 = sub nuw nsw i32 64, %6
  %18 = zext nneg i32 %17 to i64
  %19 = shl i64 %5, %18
  %20 = or i64 %19, %16
  %21 = lshr i64 %5, %15
  br label %22

22:                                               ; preds = %14, %10
  %23 = phi i64 [ %13, %10 ], [ %20, %14 ]
  %24 = phi i64 [ 0, %10 ], [ %21, %14 ]
  %25 = zext nneg i64 %24 to i128
  %26 = shl nuw nsw i128 %25, 64
  %27 = zext i64 %23 to i128
  %28 = or disjoint i128 %26, %27
  br label %29

29:                                               ; preds = %2, %22
  %30 = phi i128 [ %28, %22 ], [ %0, %2 ]
  ret i128 %30
}
define internal i128 @__ashrti3(i128 %0, i32 %1) {
  %3 = trunc i128 %0 to i64
  %4 = lshr i128 %0, 64
  %5 = trunc nuw i128 %4 to i64
  %6 = and i32 %1, 127
  %7 = icmp eq i32 %6, 0
  br i1 %7, label %29, label %8

8:                                                ; preds = %2
  %9 = icmp ugt i32 %6, 63
  br i1 %9, label %10, label %14

10:                                               ; preds = %8
  %11 = add nsw i32 %6, -64
  %12 = zext nneg i32 %11 to i64
  %13 = ashr i64 %5, %12
  br label %21

14:                                               ; preds = %8
  %15 = zext nneg i32 %6 to i64
  %16 = lshr i64 %3, %15
  %17 = sub nuw nsw i32 64, %6
  %18 = zext nneg i32 %17 to i64
  %19 = shl i64 %5, %18
  %20 = or i64 %19, %16
  br label %21

21:                                               ; preds = %14, %10
  %22 = phi i64 [ %15, %14 ], [ 63, %10 ]
  %23 = phi i64 [ %20, %14 ], [ %13, %10 ]
  %24 = ashr i64 %5, %22
  %25 = zext i64 %24 to i128
  %26 = shl nuw i128 %25, 64
  %27 = zext i64 %23 to i128
  %28 = or disjoint i128 %26, %27
  br label %29

29:                                               ; preds = %2, %21
  %30 = phi i128 [ %28, %21 ], [ %0, %2 ]
  ret i128 %30
}
