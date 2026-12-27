# LLVM IR Tests

Every program defines `%Str`, because functions of the prelude use it.

A program has only the functions that its `main` needs. A case without a `main` shows every function of the case.

## Strings

**Two equal strings are one constant**

```metall
fun f(s Str) void {
    f("a")
    f("a")
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr byval(%Str) %l0) {
    call void @test.f(ptr byval(%Str) @.str.0)
    call void @test.f(ptr byval(%Str) @.str.0)
    ret void
}

@.str.0.data = private unnamed_addr constant [1 x i8] c"a"
@.str.0 = private unnamed_addr constant {ptr, i64} { ptr @.str.0.data, i64 1 }
```

**A quote, a backslash and every byte outside of printable ASCII are escaped**

```metall
fun f(s Str) void {
    f("a\"\\\tä")
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr byval(%Str) %l0) {
    call void @test.f(ptr byval(%Str) @.str.0)
    ret void
}

@.str.0.data = private unnamed_addr constant [6 x i8] c"a\22\5C\09\C3\A4"
@.str.0 = private unnamed_addr constant {ptr, i64} { ptr @.str.0.data, i64 6 }
```

## `mut`

**A `mut` copies its value into the storage of the local**

```metall
fun f() void {
    mut a = 1
    mut b = "x"
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f() {
    %l0 = alloca i64
    %l1 = alloca %Str
    store i64 1, ptr %l0
    %l1.value1 = load %Str, ptr @.str.0, align 1
    store %Str %l1.value1, ptr %l1, align 1
    ret void
}

@.str.0.data = private unnamed_addr constant [1 x i8] c"x"
@.str.0 = private unnamed_addr constant {ptr, i64} { ptr @.str.0.data, i64 1 }
```

## Constants

**A constant with a struct is data in the binary**

```metall
struct Pair {
    n Int
    s Str
}

let pair = Pair(1, "a")

fun f() Int {
    pair.n
}
```

```ir
%Str = type { {ptr, i64} }
%test.Pair = type { i64, %Str }

define internal i64 @test.f() {
    %s0.step0 = getelementptr %test.Pair, ptr @test.pair, i32 0, i32 0
    %s0 = load i64, ptr %s0.step0
    ret i64 %s0
}

@test.pair = internal constant %test.Pair { i64 1, %Str { {ptr, i64} { ptr @.str.0.data, i64 1 } } }
@.str.0.data = private unnamed_addr constant [1 x i8] c"a"
@.str.0 = private unnamed_addr constant {ptr, i64} { ptr @.str.0.data, i64 1 }
```

**A constant with a reference is an address in the binary**

```metall
struct Point {
    x Int
}

let point = Point(1)
let x = &point.x
let ref = &x

fun f() &&Int {
    ref
}
```

```ir
%Str = type { {ptr, i64} }
%test.Point = type { i64 }

define internal ptr @test.f() {
    %s0 = load ptr, ptr @test.ref
    ret ptr %s0
}

@test.ref = internal constant ptr @test.x
@test.x = internal constant ptr getelementptr (%test.Point, ptr @test.point, i32 0, i32 0)
@test.point = internal constant %test.Point { i64 1 }
```

**A constant that no function uses is not in the binary**

```metall
let unused = 1
```

```ir
%Str = type { {ptr, i64} }
```

## Assignments

**A `^=` loads the address of its place before every read and every write**

```metall
fun f() void {
    mut x = 1
    x ^= 2
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f() {
    %l0 = alloca i64
    %l1 = alloca ptr
    store i64 1, ptr %l0
    %s1 = getelementptr i8, ptr %l0, i64 0
    store ptr %s1, ptr %l1
    %s2.step0 = load ptr, ptr %l1
    %s2 = load i64, ptr %s2.step0
    %s3.to.step0 = load ptr, ptr %l1
    %s3 = xor i64 %s2, 2
    store i64 %s3, ptr %s3.to.step0
    ret void
}
```

## `void`

**A local and a parameter of the type `void` are stored as `{}`**

```metall
fun f(a void) void {
    let b = a
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f() {
    %l0 = alloca {}
    %l1 = alloca {}
    %s0 = load {}, ptr %l0
    store {} zeroinitializer, ptr %l1
    ret void
}
```

**A parameter of the type `void` is not passed**

```metall
fun f(a Int, x void, b Int) void {
    f(b, x, a)
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(i64 %p0, i64 %p2) {
    %l0 = alloca i64
    %l1 = alloca {}
    %l2 = alloca i64
    store i64 %p0, ptr %l0
    store i64 %p2, ptr %l2
    %s0 = load i64, ptr %l2
    %s1 = load {}, ptr %l1
    %s2 = load i64, ptr %l0
    call void @test.f(i64 %s0, i64 %s2)
    ret void
}
```

## Blocks

**The storage for a value in a nested block is at the start of the function**

```metall
fun f(s Str) void {
    {
        f(s)
    }
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr byval(%Str) %l0) {
    %s1 = alloca %Str
    %s1.value1 = load %Str, ptr %l0, align 1
    store %Str %s1.value1, ptr %s1, align 1
    call void @test.f(ptr byval(%Str) %s1)
    ret void
}
```

## Control flow

**Both branches of an `if` jump to the label behind it**

```metall
fun f(a Bool) Int {
    if a {
        1
    } else {
        2
    }
}
```

```ir
%Str = type { {ptr, i64} }

define internal i64 @test.f(i1 %p0) {
    %l0 = alloca i1
    %l1 = alloca i64
    store i1 %p0, ptr %l0
    %s0 = load i1, ptr %l0
    br i1 %s0, label %b1, label %b2
b1:
    store i64 1, ptr %l1
    br label %b2.end
b2:
    store i64 2, ptr %l1
    br label %b2.end
b2.end:
    %s4 = load i64, ptr %l1
    ret i64 %s4
}
```

**A loop jumps back to its label, and a `break` jumps behind it**

```metall
fun f(a Bool) void {
    for {
        if a {
            break
        }
    }
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(i1 %p0) {
    %l0 = alloca i1
    store i1 %p0, ptr %l0
    br label %b1
b1:
    %s1 = load i1, ptr %l0
    br i1 %s1, label %b2, label %b3
b2:
    br label %b1.end
b3:
    br label %b3.end
b3.end:
    br label %b1
b1.end:
    ret void
}
```

## Enums

**An enum is its integer, and a `match` without an `else` is a `switch` that never takes its default**

```metall
enum Color I16 = red = -1 | green = 5 | blue = 6

fun f(c Color) Int {
    match c {
        case Color.red or Color.green: 1
        case Color.blue: 2
    }
}
```

```ir
%Str = type { {ptr, i64} }

define internal i64 @test.f(i16 %p0) {
    %l0 = alloca i16
    %l1 = alloca i64
    store i16 %p0, ptr %l0
    %s0 = load i16, ptr %l0
    switch i16 %s0, label %b2.none [
        i16 -1, label %b1
        i16 5, label %b1
        i16 6, label %b2
    ]
b2.none:
    unreachable
b1:
    store i64 1, ptr %l1
    br label %b2.end
b2:
    store i64 2, ptr %l1
    br label %b2.end
b2.end:
    %s4 = load i64, ptr %l1
    ret i64 %s4
}
```

**An `else` is the default of the `switch`**

```metall
enum Color U8 = red | blue

fun f(c Color) void {
    match c {
        case Color.red: {}
        else: {}
    }
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(i8 %p0) {
    %l0 = alloca i8
    store i8 %p0, ptr %l0
    %s0 = load i8, ptr %l0
    switch i8 %s0, label %b3 [
        i8 0, label %b1
    ]
b1:
    br label %b3.end
b3:
    br label %b3.end
b3.end:
    ret void
}
```

## Operators

**A checked addition jumps to its panic if the result does not fit**

```metall
fun f(a U8) U8 {
    a + 1
}
```

```ir
%Str = type { {ptr, i64} }

define internal i8 @test.f(i8 %p0) {
    %l0 = alloca i8
    store i8 %p0, ptr %l0
    %s0 = load i8, ptr %l0
    %s1.pair = call {i8, i1} @llvm.uadd.with.overflow.i8(i8 %s0, i8 1)
    %s1 = extractvalue {i8, i1} %s1.pair, 0
    %s1.overflow = extractvalue {i8, i1} %s1.pair, 1
    br i1 %s1.overflow, label %b1, label %b1.end
b1:
    call void @panic(ptr byval(%Str) @.str.0, ptr byval(%Str) @.str.1)
    unreachable
b1.end:
    ret i8 %s1
}

@.str.0.data = private unnamed_addr constant [16 x i8] c"integer overflow"
@.str.0 = private unnamed_addr constant {ptr, i64} { ptr @.str.0.data, i64 16 }
@.str.1.data = private unnamed_addr constant [12 x i8] c"test.met:2:5"
@.str.1 = private unnamed_addr constant {ptr, i64} { ptr @.str.1.data, i64 12 }
```

**A comparison of signed and one of unsigned numbers are two instructions**

```metall
fun f(a I8) Bool {
    a < 2
}

fun g(a U8) Bool {
    a < 2
}
```

```ir
%Str = type { {ptr, i64} }

define internal i1 @test.f(i8 %p0) {
    %l0 = alloca i8
    store i8 %p0, ptr %l0
    %s0 = load i8, ptr %l0
    %s1 = icmp slt i8 %s0, 2
    ret i1 %s1
}

define internal i1 @test.g(i8 %p0) {
    %l0 = alloca i8
    store i8 %p0, ptr %l0
    %s0 = load i8, ptr %l0
    %s1 = icmp ult i8 %s0, 2
    ret i1 %s1
}
```

**A float is written as the bits of a `double`**

LLVM reads an `F32` in this form too. Decimal digits would be an error if they are not exactly a `float`.

```metall
fun f() Float { 0.1 }

fun g() F32 { 0.1 }
```

```ir
%Str = type { {ptr, i64} }

define internal double @test.f() {
    ret double 0x3fb999999999999a
}

define internal float @test.g() {
    ret float 0x3fb99999a0000000
}
```

**A `!=` of floats is true if one of them is a NaN**

The `une` of LLVM is true in this case, and all other comparisons are false.

```metall
fun f(a Float, b Float) Bool {
    a != b
}
```

```ir
%Str = type { {ptr, i64} }

define internal i1 @test.f(double %p0, double %p1) {
    %l0 = alloca double
    %l1 = alloca double
    store double %p0, ptr %l0
    store double %p1, ptr %l1
    %s0 = load double, ptr %l0
    %s1 = load double, ptr %l1
    %s2 = fcmp une double %s0, %s1
    ret i1 %s2
}
```

**A `-x` of a float is an `fneg`**

The `fneg` of LLVM flips the sign of every float, also of a NaN. An `fsub` does not promise that.

```metall
fun f(a Float) Float {
    -a
}
```

```ir
%Str = type { {ptr, i64} }

define internal double @test.f(double %p0) {
    %l0 = alloca double
    store double %p0, ptr %l0
    %s0 = load double, ptr %l0
    %s1 = fneg double %s0
    ret double %s1
}
```

## Functions and calls

**A number and a `Bool` are passed in registers, and a number is returned in one**

```metall
fun f(n I8, b Bool) I8 {
    f(n, false)
}
```

```ir
%Str = type { {ptr, i64} }

define internal i8 @test.f(i8 %p0, i1 %p1) {
    %l0 = alloca i8
    %l1 = alloca i1
    store i8 %p0, ptr %l0
    store i1 %p1, ptr %l1
    %s0 = load i8, ptr %l0
    %s1 = call i8 @test.f(i8 %s0, i1 false)
    ret i8 %s1
}
```

**A second function or struct with the same name gets a number, and the name is in quotes**

```metall
fun f() void {
    {
        struct Point { x Int }
        fun g(p Point) void {}
    }
    {
        struct Point { x U8 }
        fun g(p Point) void {}
    }
}
```

```ir
%Str = type { {ptr, i64} }
%test.f.Point = type { i64 }
%"test.f.Point@2" = type { i8 }

define internal void @test.f() {
    ret void
}

define internal void @test.f.g(ptr byval(%test.f.Point) %l0) {
    ret void
}

define internal void @"test.f.g@2"(ptr byval(%"test.f.Point@2") %l0) {
    ret void
}
```

**A call through a value passes the address for a large result, then the captures, then the arguments**

```metall
struct Big { a Int  b Int  c Int }

fun f(g fun(Int, Big) Big, b Big) Big {
    g(1, b)
}
```

```ir
%Str = type { {ptr, i64} }
%test.Big = type { i64, i64, i64 }

define internal void @test.f(ptr sret(%test.Big) %result, ptr byval({ptr, ptr}) %l0, ptr byval(%test.Big) %l1) {
    %s0 = alloca {ptr, ptr}
    %s1 = alloca %test.Big
    %s2 = alloca %test.Big
    call void @llvm.memmove.p0.p0.i64(ptr %s0, ptr %l0, i64 16, i1 false)
    %s1.value1 = load %test.Big, ptr %l1, align 1
    store %test.Big %s1.value1, ptr %s1, align 1
    %s2.fun = load ptr, ptr %s0
    %s2.field = getelementptr {ptr, ptr}, ptr %s0, i32 0, i32 1
    %s2.captures = load ptr, ptr %s2.field
    call void %s2.fun(ptr sret(%test.Big) %s2, ptr %s2.captures, i64 1, ptr byval(%test.Big) %s1)
    %result.value3 = load %test.Big, ptr %s2, align 1
    store %test.Big %result.value3, ptr %result, align 1
    ret void
}
```

## Extern

**A narrow integer of an `extern` function says how it fills the register**

```metall
extern fun f(a I8, b U16, c I32) U8

fun g() U8 {
    unsafe f(-1, 2, 3)
}
```

```ir
%Str = type { {ptr, i64} }

declare zeroext i8 @"f"(i8 signext, i16 zeroext, i32)

define internal i8 @test.g() {
    %s0 = call zeroext i8 @"f"(i8 signext -1, i16 zeroext 2, i32 3)
    ret i8 %s0
}
```

**A call of an `extern` function with `...` has the type of the function in front of its name**

```metall
extern fun open(flags I32, ... mode U32) I32

fun f() I32 {
    unsafe open(1, 2)
}
```

```ir
%Str = type { {ptr, i64} }

declare i32 @"open"(i32, ...)

define internal i32 @test.f() {
    %s0 = call i32 (i32, ...) @"open"(i32 1, i32 2)
    ret i32 %s0
}
```

**Two `extern` functions with the same symbol are declared once**

```metall
extern("abs") fun first(n I32) I32
extern("abs") fun second(n I32) I32
```

```ir
%Str = type { {ptr, i64} }

declare i32 @"abs"(i32)
```

**A quote in the symbol of an `extern` function is escaped**

```metall
extern("a\"b") fun f() void
```

```ir
%Str = type { {ptr, i64} }

declare void @"a\22b"()
```

**A constant argument of an LLVM intrinsic is in the call itself**

```metall
extern("llvm.ctlz.i64") fun ctlz(x U64, zero_is_poison Bool) U64

fun f() U64 {
    unsafe ctlz(1, false)
}
```

```ir
%Str = type { {ptr, i64} }

declare i64 @"llvm.ctlz.i64"(i64, i1 zeroext)

define internal i64 @test.f() {
    %s0 = call i64 @"llvm.ctlz.i64"(i64 1, i1 zeroext false)
    ret i64 %s0
}
```

**The size of a pointer is 8 on Linux**

```metall
use std.ffi

fun f() Int {
    ffi.sizeof.<&Int>()
}
```

```ir
%Str = type { {ptr, i64} }

define internal i64 @test.f() {
    ret i64 8
}
```

**The size of a pointer is 4 on wasm32**

```metall wasm32
use std.ffi

fun f() Int {
    ffi.sizeof.<&Int>()
}
```

```ir
%Str = type { {ptr, i64} }

define internal i64 @test.f() {
    ret i64 4
}
```

**The allocator of a wasm program is a function of the program, so there is no declaration of it**

The module `runtime.arena` calls it in the same way.

```metall wasm32
use std.ffi.PtrMut

extern("runtime$wasmalloc.malloc") fun malloc(size Int) PtrMut<U8>

fun f() PtrMut<U8> {
    unsafe malloc(8)
}
```

```module.runtime.wasmalloc
use std.ffi.PtrMut

fun malloc(size Int) PtrMut<U8> {
    PtrMut<U8>.null()
}

fun free(p PtrMut<U8>) void {}
```

```ir
%Str = type { {ptr, i64} }

define internal ptr @test.f() {
    %s0 = call ptr @"runtime$wasmalloc.malloc"(i64 8)
    ret ptr %s0
}

define internal ptr @runtime$wasmalloc.malloc(i64 %p0) {
    %l0 = alloca i64
    store i64 %p0, ptr %l0
    ret ptr null
}

define internal void @runtime$wasmalloc.free(ptr %p0) {
    %l0 = alloca ptr
    store ptr %p0, ptr %l0
    ret void
}
```

## Exports

**An exported function says how a C program fills the register of a narrow value**

Only `metall_pick` says it, because no C program can call `test.pick`.

```metall
fun pick(a I8, b U8, is_first Bool) I8 {
    a
}

export metall_pick = pick
```

```ir
%Str = type { {ptr, i64} }

define internal i8 @test.pick(i8 %p0, i8 %p1, i1 %p2) {
    %l0 = alloca i8
    %l1 = alloca i8
    %l2 = alloca i1
    store i8 %p0, ptr %l0
    store i8 %p1, ptr %l1
    store i1 %p2, ptr %l2
    %s0 = load i8, ptr %l0
    ret i8 %s0
}

define signext i8 @metall_pick(i8 signext %p0, i8 zeroext %p1, i1 zeroext %p2) {
    %l0 = alloca i8
    %l1 = alloca i8
    %l2 = alloca i1
    store i8 %p0, ptr %l0
    store i8 %p1, ptr %l1
    store i1 %p2, ptr %l2
    %s0 = load i8, ptr %l0
    %s1 = load i8, ptr %l1
    %s2 = load i1, ptr %l2
    %s3 = call i8 @test.pick(i8 %s0, i8 %s1, i1 %s2)
    ret i8 %s3
}
```

**An exported function starts the allocator on wasm**

A host can call `metall_answer` before anything else of the program has run.

```metall wasm32
fun answer() Int {
    42
}

export metall_answer = answer
```

```ir
%Str = type { {ptr, i64} }

define internal i64 @test.answer() {
    ret i64 42
}

define i64 @metall_answer() {
    call void @__wasmalloc_start()
    %s0 = call i64 @test.answer()
    ret i64 %s0
}
```

## Inline assembly

The flags that every assembly overwrites have other names on every CPU. On x86_64 the code is in the syntax of
Intel.

**Two values are two inputs and two results on x86_64**

```metall
use std.asm

fun f(xs [2]U64) [2]U64 {
    unsafe asm.asm("add {0}, {1}", xs, [asm.Reg.rcx][..])
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr sret([2 x i64]) %result, ptr byval([2 x i64]) %l0) {
    %s0 = alloca [2 x i64]
    %s1 = alloca [2 x i64]
    call void @llvm.memmove.p0.p0.i64(ptr %s0, ptr %l0, i64 16, i1 false)
    %s1.from0 = getelementptr [2 x i64], ptr %s0, i32 0, i64 0
    %s1.arg0 = load i64, ptr %s1.from0
    %s1.from1 = getelementptr [2 x i64], ptr %s0, i32 0, i64 1
    %s1.arg1 = load i64, ptr %s1.from1
    %s1.results = call {i64, i64} asm sideeffect alignstack inteldialect "add ${0}, ${1}// in test.f", "=&r,=&r,0,1,~{rcx},~{memory},~{dirflag},~{fpsr},~{flags}"(i64 %s1.arg0, i64 %s1.arg1)
    %s1.result0 = extractvalue {i64, i64} %s1.results, 0
    %s1.to0 = getelementptr [2 x i64], ptr %s1, i32 0, i64 0
    store i64 %s1.result0, ptr %s1.to0
    %s1.result1 = extractvalue {i64, i64} %s1.results, 1
    %s1.to1 = getelementptr [2 x i64], ptr %s1, i32 0, i64 1
    store i64 %s1.result1, ptr %s1.to1
    call void @llvm.memmove.p0.p0.i64(ptr %result, ptr %s1, i64 16, i1 false)
    ret void
}
```

**Two values are two inputs and two results on aarch64**

```metall aarch64
use std.asm

fun f(xs [2]U64) [2]U64 {
    unsafe asm.asm("add {0}, {0}, {1}", xs, [asm.Reg.x9][..])
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr sret([2 x i64]) %result, ptr byval([2 x i64]) %l0) {
    %s0 = alloca [2 x i64]
    %s1 = alloca [2 x i64]
    call void @llvm.memmove.p0.p0.i64(ptr %s0, ptr %l0, i64 16, i1 false)
    %s1.from0 = getelementptr [2 x i64], ptr %s0, i32 0, i64 0
    %s1.arg0 = load i64, ptr %s1.from0
    %s1.from1 = getelementptr [2 x i64], ptr %s0, i32 0, i64 1
    %s1.arg1 = load i64, ptr %s1.from1
    %s1.results = call {i64, i64} asm sideeffect alignstack "add ${0}, ${0}, ${1}// in test.f", "=&r,=&r,0,1,~{x9},~{memory},~{cc}"(i64 %s1.arg0, i64 %s1.arg1)
    %s1.result0 = extractvalue {i64, i64} %s1.results, 0
    %s1.to0 = getelementptr [2 x i64], ptr %s1, i32 0, i64 0
    store i64 %s1.result0, ptr %s1.to0
    %s1.result1 = extractvalue {i64, i64} %s1.results, 1
    %s1.to1 = getelementptr [2 x i64], ptr %s1, i32 0, i64 1
    store i64 %s1.result1, ptr %s1.to1
    call void @llvm.memmove.p0.p0.i64(ptr %result, ptr %s1, i64 16, i1 false)
    ret void
}
```

**One value is one result without a struct**

```metall aarch64
use std.asm

fun f(xs [1]U64) [1]U64 {
    unsafe asm.asm("add {0}, {0}, 1", xs, [])
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr sret([1 x i64]) %result, ptr byval([1 x i64]) %l0) {
    %s0 = alloca [1 x i64]
    %s1 = alloca [1 x i64]
    call void @llvm.memmove.p0.p0.i64(ptr %s0, ptr %l0, i64 8, i1 false)
    %s1.from0 = getelementptr [1 x i64], ptr %s0, i32 0, i64 0
    %s1.arg0 = load i64, ptr %s1.from0
    %s1.result0 = call i64 asm sideeffect alignstack "add ${0}, ${0}, 1// in test.f", "=&r,0,~{memory},~{cc}"(i64 %s1.arg0)
    %s1.to0 = getelementptr [1 x i64], ptr %s1, i32 0, i64 0
    store i64 %s1.result0, ptr %s1.to0
    call void @llvm.memmove.p0.p0.i64(ptr %result, ptr %s1, i64 8, i1 false)
    ret void
}
```

**Every line names its function, and a `$` and other braces stay in the code**

```metall aarch64
use std.asm

fun f() void {
    _ = unsafe asm.asm(m"
        nop // One; $5
        ld1 {v0.16b}, [{0}]
        ", [U64(1)], [])
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f() {
    %s0 = alloca [1 x i64]
    %s1 = alloca [1 x i64]
    call void @llvm.memmove.p0.p0.i64(ptr %s0, ptr @.array.test.f.0, i64 8, i1 false)
    %s1.from0 = getelementptr [1 x i64], ptr %s0, i32 0, i64 0
    %s1.arg0 = load i64, ptr %s1.from0
    %s1.result0 = call i64 asm sideeffect alignstack "nop // One; $$5// in test.f\0Ald1 {v0.16b}, [${0}]// in test.f", "=&r,0,~{memory},~{cc}"(i64 %s1.arg0)
    %s1.to0 = getelementptr [1 x i64], ptr %s1, i32 0, i64 0
    store i64 %s1.result0, ptr %s1.to0
    ret void
}

@.array.test.f.0 = private unnamed_addr constant [1 x i64] [i64 1]
```

**Assembly without values has no result**

```metall
use std.asm

fun f(xs [0]U64) void {
    _ = unsafe asm.asm("nop", xs, [])
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr byval([0 x i64]) %l0) {
    %s0 = alloca [0 x i64]
    %s1 = alloca [0 x i64]
    call void @llvm.memmove.p0.p0.i64(ptr %s0, ptr %l0, i64 0, i1 false)
    call void asm sideeffect alignstack inteldialect "nop// in test.f", "~{memory},~{dirflag},~{fpsr},~{flags}"()
    ret void
}
```

## Arenas

**A new value in an arena is an allocation of the runtime and a store**

```metall
fun f(@a Arena) &mut Int {
    @a.new(5)
}
```

```ir
%Str = type { {ptr, i64} }

define internal ptr @test.f(ptr %p0) {
    %l0 = alloca ptr
    %l1 = alloca ptr
    store ptr %p0, ptr %l0
    %s0 = load ptr, ptr %l0
    %s1 = getelementptr i8, ptr %s0, i64 0
    %s2 = call ptr @runtime$arena.arena_alloc(ptr %s1, i64 8)
    %s3 = getelementptr i8, ptr %s2, i64 0
    store ptr %s3, ptr %l1
    %s4.to.step0 = load ptr, ptr %l1
    store i64 5, ptr %s4.to.step0
    %s5 = load ptr, ptr %l1
    ret ptr %s5
}
```

**The elements of a new slice are filled in a loop up to the length**

```metall
fun f(@a Arena, n Int) void {
    let xs = @a.slice(n, 7)
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr %p0, i64 %p1) {
    %l0 = alloca ptr
    %l1 = alloca i64
    %l2 = alloca {ptr, i64}
    store ptr %p0, ptr %l0
    store i64 %p1, ptr %l1
    %s0 = load ptr, ptr %l0
    %s1 = load i64, ptr %l1
    %s2 = icmp slt i64 %s1, 0
    br i1 %s2, label %b1, label %b2
b1:
    call void @panic(ptr byval(%Str) @.str.0, ptr byval(%Str) @.str.1)
    unreachable
b2:
    br label %b2.end
b2.end:
    %s6.pair = call {i64, i1} @llvm.smul.with.overflow.i64(i64 %s1, i64 8)
    %s6 = extractvalue {i64, i1} %s6.pair, 0
    %s6.overflow = extractvalue {i64, i1} %s6.pair, 1
    br i1 %s6.overflow, label %b3, label %b3.end
b3:
    call void @panic(ptr byval(%Str) @.str.0, ptr byval(%Str) @.str.1)
    unreachable
b3.end:
    %s9 = getelementptr i8, ptr %s0, i64 0
    %s10 = mul i64 %s1, 8
    %s11 = call ptr @runtime$arena.arena_alloc(ptr %s9, i64 %s10)
    %s12 = getelementptr i8, ptr %s11, i64 0
    br label %s13.start
s13.start:
    br label %s13.next
s13.next:
    %s13.index = phi i64 [ 0, %s13.start ], [ %s13.after, %s13.fill ]
    %s13.is_inside = icmp ult i64 %s13.index, %s1
    br i1 %s13.is_inside, label %s13.fill, label %s13.end
s13.fill:
    %s13.elem = getelementptr i64, ptr %s12, i64 %s13.index
    store i64 7, ptr %s13.elem
    %s13.after = add i64 %s13.index, 1
    br label %s13.next
s13.end:
    store ptr %s12, ptr %l2
    %s14.len = getelementptr {ptr, i64}, ptr %l2, i32 0, i32 1
    store i64 %s1, ptr %s14.len
    ret void
}

@.str.0.data = private unnamed_addr constant [25 x i8] c"slice length out of range"
@.str.0 = private unnamed_addr constant {ptr, i64} { ptr @.str.0.data, i64 25 }
@.str.1.data = private unnamed_addr constant [13 x i8] c"test.met:2:14"
@.str.1 = private unnamed_addr constant {ptr, i64} { ptr @.str.1.data, i64 13 }
```

## Structs and slices

**A struct type is defined with the types of its fields, but only if a function uses it**

```metall
struct Inner {
    n U8
}

struct Outer {
    inner Inner
}

struct Unused {}

fun f(o Outer) void {}
```

```ir
%Str = type { {ptr, i64} }
%test.Outer = type { %test.Inner }
%test.Inner = type { i8 }

define internal void @test.f(ptr byval(%test.Outer) %l0) {
    ret void
}
```

**A slice is passed as a copy**

```metall
fun f(s []U8) void {
    f(s)
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr byval({ptr, i64}) %l0) {
    %s0 = alloca {ptr, i64}
    call void @llvm.memmove.p0.p0.i64(ptr %s0, ptr %l0, i64 16, i1 false)
    call void @test.f(ptr byval({ptr, i64}) %s0)
    ret void
}
```

**A struct is returned through a pointer**

```metall
struct Point {
    x Int
}

fun f() Point {
    f()
}
```

```ir
%Str = type { {ptr, i64} }
%test.Point = type { i64 }

define internal void @test.f(ptr sret(%test.Point) %result) {
    %s0 = alloca %test.Point
    call void @test.f(ptr sret(%test.Point) %s0)
    %result.value1 = load %test.Point, ptr %s0, align 1
    store %test.Point %result.value1, ptr %result, align 1
    ret void
}
```

**A struct of 128 bytes is loaded and stored, and one of 136 bytes is copied as a block**

```metall
struct Small {
    words [16]Int
}

struct Large {
    words [17]Int
}

fun f(small Small, large Large) void {
    f(small, large)
}
```

```ir
%Str = type { {ptr, i64} }
%test.Small = type { [16 x i64] }
%test.Large = type { [17 x i64] }

define internal void @test.f(ptr byval(%test.Small) %l0, ptr byval(%test.Large) %l1) {
    %s0 = alloca %test.Small
    %s1 = alloca %test.Large
    %s0.value0 = load %test.Small, ptr %l0, align 1
    store %test.Small %s0.value0, ptr %s0, align 1
    call void @llvm.memmove.p0.p0.i64(ptr %s1, ptr %l1, i64 136, i1 false)
    call void @test.f(ptr byval(%test.Small) %s0, ptr byval(%test.Large) %s1)
    ret void
}
```

**A field is stored and read through its address**

```metall
struct Point {
    x Int
    y U8
}

fun f(a U8) U8 {
    let p = Point(1, a)
    p.y
}
```

```ir
%Str = type { {ptr, i64} }
%test.Point = type { i64, i8 }

define internal i8 @test.f(i8 %p0) {
    %l0 = alloca i8
    %l1 = alloca %test.Point
    store i8 %p0, ptr %l0
    %s0 = load i8, ptr %l0
    %s1.field0 = getelementptr %test.Point, ptr %l1, i32 0, i32 0
    store i64 1, ptr %s1.field0
    %s1.field1 = getelementptr %test.Point, ptr %l1, i32 0, i32 1
    store i8 %s0, ptr %s1.field1
    %s2.step0 = getelementptr %test.Point, ptr %l1, i32 0, i32 1
    %s2 = load i8, ptr %s2.step0
    ret i8 %s2
}
```

## Arrays

**A new array of constants is a constant of the binary, which is copied into the storage of the local**

```metall
fun f() void {
    mut a = [1, 2]
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f() {
    %l0 = alloca [2 x i64]
    call void @llvm.memmove.p0.p0.i64(ptr %l0, ptr @.array.test.f.0, i64 16, i1 false)
    ret void
}

@.array.test.f.0 = private unnamed_addr constant [2 x i64] [i64 1, i64 2]
```

**A new array with an element that is not a constant is stored element by element in the storage of the local**

```metall
fun f(n Int) void {
    let a = [n, 2]
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(i64 %p0) {
    %l0 = alloca i64
    %l1 = alloca [2 x i64]
    store i64 %p0, ptr %l0
    %s0 = load i64, ptr %l0
    %s1.elem0 = getelementptr [2 x i64], ptr %l1, i32 0, i64 0
    store i64 %s0, ptr %s1.elem0
    %s1.elem1 = getelementptr [2 x i64], ptr %l1, i32 0, i64 1
    store i64 2, ptr %s1.elem1
    ret void
}
```

**A fill is a loop, which does not run for an array without elements**

```metall
fun f(n U8) void {
    let a = [4 of n]
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(i8 %p0) {
    %l0 = alloca i8
    %l1 = alloca [4 x i8]
    store i8 %p0, ptr %l0
    %s0 = load i8, ptr %l0
    br label %s1.start
s1.start:
    br label %s1.next
s1.next:
    %s1.index = phi i64 [ 0, %s1.start ], [ %s1.after, %s1.fill ]
    %s1.is_inside = icmp ult i64 %s1.index, 4
    br i1 %s1.is_inside, label %s1.fill, label %s1.end
s1.fill:
    %s1.elem = getelementptr i8, ptr %l1, i64 %s1.index
    store i8 %s0, ptr %s1.elem
    %s1.after = add i64 %s1.index, 1
    br label %s1.next
s1.end:
    ret void
}
```

**An array has the size of all its elements and the alignment of one**

```metall
union Wide = U8 | [3]I128

fun f(w Wide) void {}
```

```ir
%Str = type { {ptr, i64} }
%test.Wide = type { i64, [0 x i128], [6 x i64] }

define internal void @test.f(ptr byval(%test.Wide) %l0) {
    ret void
}
```

**An index is a step of the address**

```metall
fun f(a &[2][3]Int) Int {
    a[1][2]
}
```

```ir
%Str = type { {ptr, i64} }

define internal i64 @test.f(ptr %p0) {
    %l0 = alloca ptr
    store ptr %p0, ptr %l0
    %s0.step0 = load ptr, ptr %l0
    %s0.step1 = getelementptr [2 x [3 x i64]], ptr %s0.step0, i32 0, i64 1
    %s0.step2 = getelementptr [3 x i64], ptr %s0.step1, i32 0, i64 2
    %s0 = load i64, ptr %s0.step2
    ret i64 %s0
}
```

**A slice of a local array is the address of an element and a length**

```metall
fun f(a [3]U8) void {
    let s = a[1..]
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr byval([3 x i8]) %l0) {
    %l1 = alloca {ptr, i64}
    %s0.step0 = getelementptr [3 x i8], ptr %l0, i32 0, i64 1
    store ptr %s0.step0, ptr %l1
    %s0.len = getelementptr {ptr, i64}, ptr %l1, i32 0, i32 1
    store i64 2, ptr %s0.len
    ret void
}
```

**An index into a slice loads the address of the elements and a length that is not negative**

```metall
fun f(s []Int, i Int) Int {
    s[i]
}
```

```ir
%Str = type { {ptr, i64} }

define internal i64 @test.f(ptr byval({ptr, i64}) %l0, i64 %p1) {
    %l1 = alloca i64
    store i64 %p1, ptr %l1
    %s0 = load i64, ptr %l1
    %s1.step0 = getelementptr {ptr, i64}, ptr %l0, i32 0, i32 1
    %s1 = load i64, ptr %s1.step0, !range !{i64 0, i64 -9223372036854775808}
    %s2 = icmp uge i64 %s0, %s1
    br i1 %s2, label %b1, label %b2
b1:
    call void @panic(ptr byval(%Str) @.str.0, ptr byval(%Str) @.str.1)
    unreachable
b2:
    br label %b2.end
b2.end:
    %s6.step0.data = load ptr, ptr %l0
    %s6.step0 = getelementptr i64, ptr %s6.step0.data, i64 %s0
    %s6 = load i64, ptr %s6.step0
    ret i64 %s6
}

@.str.0.data = private unnamed_addr constant [19 x i8] c"index out of bounds"
@.str.0 = private unnamed_addr constant {ptr, i64} { ptr @.str.0.data, i64 19 }
@.str.1.data = private unnamed_addr constant [12 x i8] c"test.met:2:5"
@.str.1 = private unnamed_addr constant {ptr, i64} { ptr @.str.1.data, i64 12 }
```

**A slice of a constant array is a constant**

```metall
let a = [1, 2, 3]
let b = [a[1..], []]

fun f() [2][]Int {
    b
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr sret([2 x {ptr, i64}]) %result) {
    %s0 = alloca [2 x {ptr, i64}]
    call void @llvm.memmove.p0.p0.i64(ptr %s0, ptr @test.b, i64 32, i1 false)
    call void @llvm.memmove.p0.p0.i64(ptr %result, ptr %s0, i64 32, i1 false)
    ret void
}

@test.b = internal constant [2 x {ptr, i64}] [{ptr, i64} { ptr getelementptr ([3 x i64], ptr @test.a, i32 0, i64 1), i64 2 }, {ptr, i64} zeroinitializer]
@test.a = internal constant [3 x i64] [i64 1, i64 2, i64 3]
```

**A constant array of zeros is a `zeroinitializer`, however long it is**

```metall
let a = [1000000 of 0]

fun f() Int {
    a[1]
}
```

```ir
%Str = type { {ptr, i64} }

define internal i64 @test.f() {
    %s0.step0 = getelementptr [1000000 x i64], ptr @test.a, i32 0, i64 1
    %s0 = load i64, ptr %s0.step0
    ret i64 %s0
}

@test.a = internal constant [1000000 x i64] zeroinitializer
```

**An empty slice is the address of a constant, and a string of bytes too**

```metall
fun f(a []U8, b []U8) void {
    f([], b"abc")
}
```

```ir
%Str = type { {ptr, i64} }

define internal void @test.f(ptr byval({ptr, i64}) %l0, ptr byval({ptr, i64}) %l1) {
    call void @test.f(ptr byval({ptr, i64}) @__empty_slice, ptr byval({ptr, i64}) @.str.0)
    ret void
}

@.str.0.data = private unnamed_addr constant [3 x i8] c"abc"
@.str.0 = private unnamed_addr constant {ptr, i64} { ptr @.str.0.data, i64 3 }
```

**A constant with an array of unions has a type of its own, because each variant has one**

```metall
union Shape = U8 | &Int

let five = 5
let shapes = [Shape(U8(1)), &five]

fun f() &Shape {
    &shapes[1]
}
```

```ir
%Str = type { {ptr, i64} }
%test.Shape = type { i64, [0 x i8], [1 x i64] }

define internal ptr @test.f() {
    %s0.step0 = getelementptr [2 x %test.Shape], ptr @test.shapes, i32 0, i64 1
    %s0 = getelementptr i8, ptr %s0.step0, i64 0
    ret ptr %s0
}

@test.shapes = internal constant { { i64, [0 x i8], i8, [7 x i8] }, { i64, [0 x i8], ptr, [0 x i8] } } { { i64, [0 x i8], i8, [7 x i8] } { i64 0, [0 x i8] zeroinitializer, i8 1, [7 x i8] zeroinitializer }, { i64, [0 x i8], ptr, [0 x i8] } { i64 1, [0 x i8] zeroinitializer, ptr @test.five, [0 x i8] zeroinitializer } }
@test.five = internal constant i64 5
```

## Unions

**A union is its tag and space for its largest variant**

```metall
union Shape = U8 | Str

fun f() Shape {
    U8(5)
}
```

```ir
%Str = type { {ptr, i64} }
%test.Shape = type { i64, [0 x i8], [2 x i64] }

define internal void @test.f(ptr sret(%test.Shape) %result) {
    %s0 = alloca %test.Shape
    %s0.tag = getelementptr %test.Shape, ptr %s0, i32 0, i32 0
    store i64 0, ptr %s0.tag
    %s0.payload = getelementptr %test.Shape, ptr %s0, i32 0, i32 2
    store i8 5, ptr %s0.payload
    %result.value1 = load %test.Shape, ptr %s0, align 1
    store %test.Shape %result.value1, ptr %result, align 1
    ret void
}
```

**An optional has the type argument in its name, and the name is in quotes**

```metall
fun f() ?Int {
    1
}
```

```ir
%Str = type { {ptr, i64} }
%"Option<Int>" = type { i64, [0 x i8], [1 x i64] }

define internal void @test.f(ptr sret(%"Option<Int>") %result) {
    %s0 = alloca %"Option<Int>"
    %s0.tag = getelementptr %"Option<Int>", ptr %s0, i32 0, i32 0
    store i64 0, ptr %s0.tag
    %s0.payload = getelementptr %"Option<Int>", ptr %s0, i32 0, i32 2
    store i64 1, ptr %s0.payload
    %result.value1 = load %"Option<Int>", ptr %s0, align 1
    store %"Option<Int>" %result.value1, ptr %result, align 1
    ret void
}
```

**A variant with an alignment of 16 bytes starts 16 bytes behind the tag**

The `[0 x i128]` takes no space, but it moves the variant.

```metall
union Wide = U8 | I128

fun f(w Wide) void {}
```

```ir
%Str = type { {ptr, i64} }
%test.Wide = type { i64, [0 x i128], [2 x i64] }

define internal void @test.f(ptr byval(%test.Wide) %l0) {
    ret void
}
```

**A constant with a union in it has a type of its own, which names the variant**

LLVM wants a constant to fit its type, and a pointer is no `i64`.

```metall
union Shape = Str | &Int

struct Box {
    form Shape
}

let five = 5

let box = Box(&five)

fun f() &Box {
    &box
}
```

```ir
%Str = type { {ptr, i64} }

define internal ptr @test.f() {
    %s0 = getelementptr i8, ptr @test.box, i64 0
    ret ptr %s0
}

@test.box = internal constant { { i64, [0 x i8], ptr, [8 x i8] } } { { i64, [0 x i8], ptr, [8 x i8] } { i64 1, [0 x i8] zeroinitializer, ptr @test.five, [8 x i8] zeroinitializer } }
@test.five = internal constant i64 5
```

## `main`

**The entry is the exported C function `main`, and other functions are internal**

```metall
fun main() void {}
```

```ir
%Str = type { {ptr, i64} }

define i32 @main(i32 %p0, ptr %p1) {
    %l0 = alloca i32
    %l1 = alloca ptr
    store i32 %p0, ptr %l0
    store ptr %p1, ptr %l1
    %s0 = load i32, ptr %l0
    %s1 = load ptr, ptr %l1
    call void @runtime$entry.start(i32 %s0, ptr %s1)
    call void @test.main()
    ret i32 0
}

define internal void @test.main() {
    ret void
}
```

**A function that nobody calls is not in the program**

Nothing calls `double`. It is checked like every function, but the program does not have it.

```metall
fun double(n Int) Int {
    n * 2
}

fun main() void {}
```

```ir
%Str = type { {ptr, i64} }

define i32 @main(i32 %p0, ptr %p1) {
    %l0 = alloca i32
    %l1 = alloca ptr
    store i32 %p0, ptr %l0
    store ptr %p1, ptr %l1
    %s0 = load i32, ptr %l0
    %s1 = load ptr, ptr %l1
    call void @runtime$entry.start(i32 %s0, ptr %s1)
    call void @test.main()
    ret i32 0
}

define internal void @test.main() {
    ret void
}
```
