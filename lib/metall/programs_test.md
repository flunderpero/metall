# Program Tests

These programs are built and run. A case belongs here if no dump can show the behaviour, or if the Go
compiler prints something else on purpose.

## Assignments

**A `=` evaluates its place before its value**

```metall
struct Box { value Int }

fun main() void {
    mut first = Box(1)
    mut second = Box(2)
    mut target = &mut first
    target.value = {
        target = &mut second
        5
    }
    DebugIntern.print_int(first.value)
    DebugIntern.print_int(second.value)
}
```

```output
5
2
```

**A `+=` evaluates its place before its value**

```metall
struct Box { value Int }

fun main() void {
    mut first = Box(5)
    mut second = Box(2)
    mut target = &mut first
    target.value += {
        target = &mut second
        10
    }
    DebugIntern.print_int(first.value)
    DebugIntern.print_int(second.value)
}
```

```output
15
2
```

**A function reads the old value of the variable that gets its result**

```metall
fun swapped(a &[2]Int) [2]Int {
    [a[1], a[0]]
}

fun main() void {
    mut a = [1, 2]
    a = swapped(&a)
    DebugIntern.print_int(a[0])
    DebugIntern.print_int(a[1])
}
```

```output
2
1
```

**A variable can get the value of a `match` on a reference to itself**

```metall
fun main() void {
    mut a ?Int = 1
    a = match &a {
        case Int &n: n.* + 1
        case None: 0
    }
    match a {
        case Int n: DebugIntern.print_int(n)
        case None: {}
    }
}
```

```output
2
```

**A struct can swap its own parts**

```metall
struct Point { x Int y Int }

struct Line { from Point to Point }

fun main() void {
    mut line = Line(Point(1, 2), Point(3, 4))
    line = Line(line.to, line.from)
    DebugIntern.print_int(line.from.x)
    DebugIntern.print_int(line.to.x)
}
```

```output
3
1
```

**A union keeps its value if it is copied over itself through two references**

```metall
union Answer = Int | Str

fun copy(to &mut Answer, from &mut Answer) void {
    to.* = from.*
}

fun main() void {
    mut answer Answer = "yes"
    copy(&mut answer, &mut answer)
    match answer {
        case Int n: DebugIntern.print_int(n)
        case Str s: DebugIntern.print_str(s)
    }
}
```

```output
yes
```

## Values that change later

**The value in front of a method keeps its value if an argument changes it**

```metall
struct Box { value Int }

fun Box.show(b Box, n Int) void {
    DebugIntern.print_int(b.value)
}

fun main() void {
    mut box = Box(1)
    box.show({
        box.value = 2
        0
    })
}
```

```output
1
```

**The left side of a `==` keeps its value if the right side changes it**

```metall
fun main() void {
    mut s = "a"
    DebugIntern.print_bool(s == {
        s = "b"
        "a"
    })
}
```

```output
true
```

## Floats

**A `-x` changes the sign of a NaN**

The sign is the highest bit. The first number is `0x7ff8000000000000`, and the second one is
`0xfff8000000000000`.

```metall
fun main() void {
    let nan = 0.0 / 0.0
    DebugIntern.print_uint(nan.to_bits())
    DebugIntern.print_uint((-nan).to_bits())
}
```

```output
9221120237041090560
18444492273895866368
```

## Arrays

**A struct with an array in it is copied by a call and by a return**

```metall
struct Row {
    cells [3]Int
    tag U8
}

fun bump(r Row, i Int) Row {
    mut copy = r
    copy.cells[i] += 100
    copy
}

fun main() void {
    let first = Row([1, 2, 3], 7)
    let second = bump(first, 1)
    DebugIntern.print_int(first.cells[1])
    DebugIntern.print_int(second.cells[1])
    DebugIntern.print_int(second.cells[2])
    DebugIntern.print_int(second.tag.to_int())
}
```

```output
2
102
3
7
```

**An array of unions in a constant holds its variants**

```metall
union Shape = U8 | &Int | [3]I128

let five = 5
let shapes = [Shape(&five), U8(3), [7, 8, 9]]

fun number(s Shape) Int {
    match s {
        case U8 b: b.to_int()
        case &Int n: n.*
        case [3]I128 w: if w[2] == 9 { w.len } else { 0 }
    }
}

fun main() void {
    mut i = 0
    for i < shapes.len {
        DebugIntern.print_int(number(shapes[i]))
        i += 1
    }
}
```

```output
5
3
3
```

**An index below 0 that is only known at run time panics**

```metall
fun last(a [3]Int, i Int) Int {
    a[i - 1]
}

fun main() void {
    DebugIntern.print_int(last([10, 20, 30], 0))
}
```

```panic
test.met:2:5: index out of bounds
```

**An assignment panics for its index before it evaluates its value**

```metall
fun next() Int {
    DebugIntern.print_str("next")
    9
}

fun main() void {
    mut a = [10, 20, 30]
    mut i = 3
    a[i] = next()
}
```

```panic
test.met:9:5: index out of bounds
```

**An index can come out of a new array that the program can write to**

```metall
struct Buf {
    data []mut Int
}

fun main() void {
    let a = [10, 20, 30]
    DebugIntern.print_int(a[(&Buf([1, 2][..])).data[1]])
}
```

```output
30
```

**An index can be the length of a new array with a type parameter in its type**

```metall
fun second<T>(a [3]T) T {
    a[[Option<T>(None())][..].len]
}

fun main() void {
    DebugIntern.print_int(second([10, 20, 30]))
}
```

```output
20
```

**An element of a new array can be read with an index that comes through a `&` of a new value**

```metall
struct Point {
    x Int
}

let primes = [2, 3, 5]

fun main() void {
    let a = [primes[(&Point(1)).x]][..]
    DebugIntern.print_int(a[0])
}
```

```output
3
```

**A `mut` array of constants has its first values again in every call**

```metall
fun count() Int {
    mut a = [1, 2, 3]
    a[0] = a[0] + 10
    a[0]
}

fun main() void {
    DebugIntern.print_int(count())
    DebugIntern.print_int(count())
}
```

```output
11
11
```

## Slices

**A function can return a slice of an array of constants**

```metall
fun table() []Int {
    [10, 20, 30][..]
}

fun other() Int {
    let a = [77, 78, 79]
    let i = 1
    a[i]
}

fun main() void {
    let t = table()
    DebugIntern.print_int(other())
    DebugIntern.print_int(t[2])
}
```

```output
78
30
```

**A function can return a slice of a known array with a name**

```metall
fun table() []Int {
    let numbers = [10, 20, 30]
    numbers[..]
}

fun noise(n Int) Int {
    let a = [n, n, n, n, n, n, n, n]
    a[0] + a[7]
}

fun main() void {
    let t = table()
    DebugIntern.print_int(noise(9))
    DebugIntern.print_int(t[2])
}
```

```output
18
30
```

**A function can return a slice of an array that is calculated from constants**

```metall
let k = 20

fun table() []Int {
    [10, k + 1, 5 * -6][..]
}

fun other() Int {
    let a = [77, 78, 79]
    let i = 1
    a[i]
}

fun main() void {
    let t = table()
    DebugIntern.print_int(other())
    DebugIntern.print_int(t[1])
    DebugIntern.print_int(t[2])
}
```

```output
78
21
-30
```

**A function can return a slice of a new array with a constant `let` of the function in it**

```metall
fun table() []Int {
    let x = 1
    [x, 2][..]
}

fun other() Int {
    let a = [77, 78, 79]
    let i = 1
    a[i]
}

fun main() void {
    let t = table()
    DebugIntern.print_int(other())
    DebugIntern.print_int(t[0])
}
```

```output
78
1
```

**A function can return a slice of a new array with an element of a constant at an index that is a `let`**

```metall
let primes = [2, 3, 5]

fun table() []Int {
    let last = 2
    [primes[last], 7][..]
}

fun other() Int {
    let a = [77, 78, 79]
    let i = 1
    a[i]
}

fun main() void {
    let t = table()
    DebugIntern.print_int(other())
    DebugIntern.print_int(t[0])
}
```

```output
78
5
```

**A function can return a slice of a new array of equal constants**

```metall
fun table() []Int {
    [3 of 4][..]
}

fun other() Int {
    let a = [77, 78, 79]
    let i = 1
    a[i]
}

fun main() void {
    let t = table()
    DebugIntern.print_int(other())
    DebugIntern.print_int(t[2])
}
```

```output
78
4
```

**A function can return a reference to a new constant value**

```metall
fun five() &Int {
    &5
}

fun other() Int {
    let a = [77, 78, 79]
    let i = 1
    a[i]
}

fun main() void {
    let r = five()
    DebugIntern.print_int(other())
    DebugIntern.print_int(r.*)
}
```

```output
78
5
```

**A method can return a reference into the new constant value in front of it, as it can behind a `&`**

```metall
struct P {
    x Int
    y Int
}

fun P.x_ref(p &P) &Int {
    &p.x
}

fun one() &Int {
    P(1, 2).x_ref()
}

fun two() &Int {
    P.x_ref(&P(1, 2))
}

fun noise(n Int) Int {
    let a = [n, n, n, n, n, n, n, n]
    a[0] + a[7]
}

fun main() void {
    let a = one()
    let b = two()
    DebugIntern.print_int(noise(9))
    DebugIntern.print_int(a.*)
    DebugIntern.print_int(b.*)
}
```

```output
18
1
1
```

**A new array that a call writes to is fresh in every round of a loop**

Every round of the loop makes a new array, so the 9 of the last round is gone.

```metall
fun fill(s []mut Int) Int {
    let old = s[0]
    s[0] = 9
    old + s[0] + s[1]
}

fun main() void {
    for i in 0..2 {
        DebugIntern.print_int(fill([1, 2][..]))
    }
}
```

```output
12
12
```

**A call writes into an array through a sub-slice of a sub-slice**

```metall
fun clear_first(s []mut Int) void {
    s[0] = 0
}

fun main() void {
    mut a = [1, 2, 3, 4]
    let part = a[1..]
    clear_first(part[1..=2])
    DebugIntern.print_int(a[1])
    DebugIntern.print_int(a[2])
    DebugIntern.print_int(a[3])
}
```

```output
2
0
4
```

**A sub-slice panics if a bound that is only known at run time is above the length**

```metall
fun first(a [3]Int, n Int) Int {
    a[..n].len
}

fun main() void {
    DebugIntern.print_int(first([10, 20, 30], 4))
}
```

```panic
test.met:2:5: slice out of bounds
```

**An index below 0 into a slice panics**

```metall
fun at(xs []Int, i Int) Int {
    xs[i]
}

fun main() void {
    let a = [10, 20, 30]
    DebugIntern.print_int(at(a[..], -1))
}
```

```panic
test.met:2:5: index out of bounds
```

**A sub-slice of an array panics if its start is above its end**

```metall
fun part(a [3]Int, lo Int, hi Int) Int {
    a[lo..hi].len
}

fun main() void {
    DebugIntern.print_int(part([10, 20, 30], 2, 1))
}
```

```panic
test.met:2:5: slice out of bounds
```

**A sub-slice of a slice panics if its start is above its end**

```metall
fun part(xs []Int, lo Int, hi Int) Int {
    xs[lo..hi].len
}

fun main() void {
    let a = [10, 20, 30]
    DebugIntern.print_int(part(a[..], 2, 1))
}
```

```panic
test.met:2:5: slice out of bounds
```

**A sub-slice of an array panics if its start is below 0**

```metall
fun rest(a [3]Int, lo Int) Int {
    a[lo..].len
}

fun main() void {
    DebugIntern.print_int(rest([10, 20, 30], -1))
}
```

```panic
test.met:2:5: slice out of bounds
```

**A sub-slice of a slice panics if its start is below 0**

```metall
fun rest(xs []Int, lo Int) Int {
    xs[lo..].len
}

fun main() void {
    let a = [10, 20, 30]
    DebugIntern.print_int(rest(a[..], -1))
}
```

```panic
test.met:2:5: slice out of bounds
```

**A sub-slice panics if both of its bounds are below 0, also if they are in order**

```metall
fun part(xs []Int, lo Int, hi Int) Int {
    xs[lo..hi].len
}

fun main() void {
    let a = [10, 20, 30]
    DebugIntern.print_int(part(a[..], -2, -1))
}
```

```panic
test.met:2:5: slice out of bounds
```

**The bounds of a sub-slice are evaluated before its slice is read**

The bound stores a slice of `b` in `s`, so `t` is a part of `b`.

```metall
fun main() void {
    let a = [1, 2]
    let b = [3, 4, 5]
    mut s = a[..]
    let t = s[{
        s = b[..]
        1
    }..]
    DebugIntern.print_int(t[0])
    DebugIntern.print_int(t.len)
}
```

```output
4
2
```

**The bounds of a sub-slice cannot change which array is sliced**

The bound stores a reference to `b` in `r`, but `s` is a part of `a`.

```metall
fun main() void {
    mut a = [1, 2, 3]
    mut b = [4, 5, 6]
    mut r = &mut a
    let s = r[{
        r = &mut b
        1
    }..]
    DebugIntern.print_int(s[0])
}
```

```output
2
```

## Raw pointers

**A `write` evaluates the pointer before the value**

```metall
use std.ffi

fun at(p ffi.PtrMut<Int>, n Int) ffi.PtrMut<Int> {
    DebugIntern.print_int(n)
    p.offset(n)
}

fun value(n Int) Int {
    DebugIntern.print_int(n)
    n
}

fun main() void {
    mut xs = [0, 0]
    let p = ffi.slice_ptr_mut(xs[..])
    unsafe at(p, 1).write(value(2))
}
```

```output
1
2
```

**A `write` through a pointer that is not aligned panics before it evaluates its value**

```metall
use std.ffi

fun value() U16 {
    DebugIntern.print_int(5)
    7
}

fun main() void {
    mut xs = [1, 2]
    let bytes = unsafe ffi.slice_ptr_mut(xs[..]).cast_ptr.<U8>()
    let p = unsafe bytes.offset(1).cast_ptr.<U16>()
    unsafe p.write(value())
}
```

```panic
test.met:12:12: misaligned pointer
```

**An `as_slice` with a negative length panics**

`unsafe` promises only that the elements are there. Every index check trusts the length of the slice.

```metall
use std.ffi

fun main() void {
    let xs = [1, 2]
    let p = ffi.slice_ptr(xs[..])
    let ys = unsafe p.as_slice(-1)
    DebugIntern.print_int(ys.len)
}
```

```panic
test.met:6:21: slice length out of range
```

**A copy between two pointers that overlap moves every element**

```metall
use std.ffi

fun main() void {
    mut a = [1, 2, 3, 4, 5]
    let p = ffi.ref_ptr_mut(&mut a[0])
    let from = unsafe p.cast_ptr.<[4]Int>()
    let to = unsafe p.offset(1).cast_ptr.<[4]Int>()
    unsafe to.write(unsafe from.read())
    for x in a { DebugIntern.print_int(x) }
}
```

```output
1
1
2
3
4
```

**A struct is copied whole between two pointers that overlap**

```metall
use std.ffi

struct Triple {
    a Int
    b Int
    c Int
}

fun main() void {
    mut numbers = [1, 2, 3, 4]
    let p = ffi.slice_ptr_mut(numbers[..])
    let from = unsafe p.cast_ptr.<Triple>()
    let to = unsafe p.offset(1).cast_ptr.<Triple>()
    unsafe to.write(unsafe from.read())
    for n in numbers {
        DebugIntern.print_int(n)
    }
}
```

```output
1
1
2
3
```

**A `PtrMut` that is read through a `&` can still write**

```metall
use std.ffi

struct S {
    p ffi.PtrMut<Int>
}

fun set(s &S) void {
    unsafe s.p.write(5)
}

fun main() void {
    mut a = 1
    set(&S(ffi.ref_ptr_mut(&mut a)))
    DebugIntern.print_int(a)
}
```

```output
5
```

**A `PtrMut` that a `match` finds behind a `&` can still write**

```metall
use std.ffi

union Target = ffi.PtrMut<Int> | Int

fun set(t &Target) void {
    match t.* {
        case ffi.PtrMut<Int> p: unsafe p.write(8)
        case Int: {}
    }
}

fun main() void {
    mut a = 1
    set(&Target(ffi.ref_ptr_mut(&mut a)))
    DebugIntern.print_int(a)
}
```

```output
8
```

**A number that `write_at` puts at byte 2 is still there after a `memcopy`**

`memcopy` copies one `U64`, which is all 8 bytes.

```metall
use std.ffi

fun main() void {
    mut from = [U64(0)]
    mut to = [U64(0)]
    let source = ffi.slice_ptr_mut(from[..])
    let target = ffi.slice_ptr_mut(to[..])
    unsafe source.write_at.<U16>(2, 258)
    unsafe ffi.memcopy(target, source.as_ptr(), 1)
    let number = unsafe target.read_at.<U16>(2)
    DebugIntern.print_int(number.to_int())
}
```

```output
258
```

**`are_overlapping` is true only for slices that share an element**

```metall
use std.ffi

fun main() void {
    let numbers = [1, 2, 3, 4]
    DebugIntern.print_bool(ffi.are_overlapping(numbers[0..2], numbers[1..3]))
    DebugIntern.print_bool(ffi.are_overlapping(numbers[0..2], numbers[2..4]))
}
```

```output
true
false
```

**A text that becomes a C string and comes back has its old length**

```metall
use std.ffi

fun main() void {
    let @a = Arena()
    let text = unsafe ffi.from_cstr(ffi.cstr(b"abc", @a))
    DebugIntern.print_int(text.len)
}
```

```output
3
```

## Memory errors

These programs run with `-sanitize address`. The block `asan` names the error that the address sanitizer has to report.

**A read of memory that `free` has given back is reported**

```metall
use std.ffi.PtrMut

extern fun malloc(size Int) PtrMut<Int>
extern fun free(p PtrMut<Int>) void

fun main() void {
    let number = unsafe malloc(8)
    unsafe number.write(42)
    unsafe free(number)
    DebugIntern.print_int(unsafe number.read())
}
```

```asan
heap-use-after-free
```

**A read of memory from an arena that is gone is reported**

The C function `memmove` returns its first argument. The compiler cannot see that, so it accepts the program. The arena
is gone behind the `if`, and `number` still points into it.

```metall
use std.ffi
use std.ffi.PtrMut

extern fun memmove(to PtrMut<Int>, from PtrMut<Int>, size Int) PtrMut<Int>

fun main() void {
    mut number = PtrMut<Int>.null()
    if true {
        let @a = Arena()
        let numbers = ffi.slice_ptr_mut(@a.slice(1000, 42))
        number = unsafe memmove(numbers, numbers, 8)
    }
    DebugIntern.print_int(unsafe number.read())
}
```

```asan
heap-use-after-free
```

## Extern

**A program whose only `main` is an `extern` function is an error**

A wasm module needs no `main`, so the case is `!wasm`.

```metall !wasm
extern fun main() void
```

```error
test.met:1:1: a program needs a `fun main`: pass -c to emit an object file
    extern fun main() void
    ^
```

**An `extern` function with the symbol `main` is an error in a program with a `fun main`**

The call would start the program again, and that one would call it again.

```metall
extern("main") fun again() void

fun main() void {
    unsafe again()
}
```

```error
test.met:1:16: an `extern` function cannot have the symbol `main` in a program with a `fun main`
    extern("main") fun again() void
                   ^^^^^^^^^^^^^^^^
```

**A C function gets the values of an enum with a sign**

```metall
enum Sign I8 = minus = -1 | plus = 1

extern fun abs(n Sign) I32

fun f(s Sign) void {
    let n = unsafe abs(s)
    DebugIntern.print_int(n.to_int())
}

fun main() void {
    f(Sign.minus)
}
```

```output
1
```

**An `extern` function can have the name of an LLVM intrinsic that the runtime declares too**

```metall
use std.ffi

extern("llvm.ctlz.i64") fun ctlz(x U64, zero_is_poison Bool) U64
extern("llvm.memcpy.p0.p0.i64") fun memcpy(to ffi.PtrMut<U8>, from ffi.Ptr<U8>, len Int, volatile Bool) void

fun main() void {
    let from = [1, 2]
    mut to = [0, 0]
    let source = unsafe ffi.slice_ptr(from[..]).cast_ptr.<U8>()
    let target = unsafe ffi.slice_ptr_mut(to[..]).cast_ptr.<U8>()
    unsafe memcpy(target, source, 16, false)
    DebugIntern.print_int(to[1])
    DebugIntern.print_uint(unsafe ctlz(1, false))
}
```

```output
2
63
```

## Inline assembly

**A loop in assembly gives back the values of its registers**

```metall !wasm
use std.asm

fun main() void {
    #if arch.aarch64
    let out = unsafe asm.asm(m"
        mov x9, 1
        2:
        add {1}, {1}, {0}
        subs {0}, {0}, x9
        b.ne 2b
        ", [U64(100), 0], [asm.Reg.x9][..])
    #end
    #if arch.x86_64
    let out = unsafe asm.asm(m"
        mov rcx, 1
        2:
        add {1}, {0}
        sub {0}, rcx
        jnz 2b
        ", [U64(100), 0], [asm.Reg.rcx][..])
    #end
    DebugIntern.print_uint(out[0])
    DebugIntern.print_uint(out[1])
}
```

```output
0
5050
```

**Assembly in a generic function works on arrays of every length**

```metall !wasm
use std.asm

fun first_twice<n Int>(a [n]U64) [n]U64 {
    #if arch.aarch64
    unsafe asm.asm("add {0}, {0}, {0}", a, [])
    #end
    #if arch.x86_64
    unsafe asm.asm("add {0}, {0}", a, [])
    #end
}

fun main() void {
    DebugIntern.print_uint(first_twice([U64(7)])[0])
    let out = first_twice([U64(1), 2])
    DebugIntern.print_uint(out[0])
    DebugIntern.print_uint(out[1])
}
```

```output
14
2
2
```

## `for` with `in`

**A loop over an array does not see what its body writes to the array**

```metall
fun main() void {
    mut a = [1, 2, 3]
    for x in a {
        a[2] = 99
        DebugIntern.print_int(x)
    }
}
```

```output
1
2
3
```

**A loop over an array of 300000 numbers has enough stack**

The whole stack of a wasm program is smaller than this array, so the case is `!wasm`.

```metall !wasm
fun sum(a &[300000]Int) Int {
    mut n = 0
    for x in a.* { n += x }
    n
}

fun main() void {
    let a = [300000 of 7]
    DebugIntern.print_int(sum(&a))
}
```

```output
2100000
```

**A `for &mut` changes the structs in an array**

```metall
struct Point { x Int y Int }

fun main() void {
    mut points = [Point(1, 2), Point(3, 4)]
    for &mut p, i in points {
        p.x += 10 * i
    }
    mut sum = 0
    for &p in points {
        sum += p.x * p.y
    }
    DebugIntern.print_int(sum)
}
```

```output
54
```

**A `for &mut` can change the elements of a new array**

```metall
fun main() void {
    mut sum = 0
    for &mut e in [1, 2, 3] {
        e.* += 1
        sum += e.*
    }
    DebugIntern.print_int(sum)
}
```

```output
9
```

**A function can return the reference that a `for &` over a new array of constants gives**

```metall
fun f() &Int {
    for &e in [4, 5, 6] {
        return e
    }
    &0
}

fun noise(n Int) Int {
    let a = [n, n, n, n, n, n, n, n]
    a[0] + a[7]
}

fun main() void {
    let r = f()
    DebugIntern.print_int(noise(9))
    DebugIntern.print_int(r.*)
}
```

```output
18
4
```

**A `break` and a `continue` belong to the innermost loop**

```metall
fun main() void {
    for i in 1..=3 {
        for j in [10, 20, 30, 40] {
            if j == 20 { continue }
            if j == 40 { break }
            DebugIntern.print_int(i + j)
        }
        if i == 2 { break }
    }
}
```

```output
11
31
12
32
```

**A second loop goes on where a `break` left the iterator**

The index starts at 0 again, because it counts the iterations of one loop.

```metall
fun main() void {
    mut numbers = Range(0, 5)
    for n in numbers {
        if n == 1 { break }
    }
    for n, i in numbers {
        DebugIntern.print_int(n * 10 + i)
    }
}
```

```output
20
31
42
```

**A loop over a new iterator takes slices, and an empty slice does not end it**

```metall
struct Pieces { turn Int }

pub fun Pieces.next(p &mut Pieces) ?Int {
    panic("the loop takes slices")
}

pub fun Pieces.next_slice(p &mut Pieces) ?[]Int {
    p.turn += 1
    when p.turn {
        case 1: [7, 8][..]
        case 2: []
        case 3: [9][..]
        else: None()
    }
}

fun main() void {
    for n, i in Pieces(0) {
        DebugIntern.print_int(n * 10 + i)
    }
}
```

```output
70
81
92
```

**A `break` leaves a loop that takes slices, and a `continue` goes on with the next element**

```metall
struct Pieces { turn Int }

pub fun Pieces.next(p &mut Pieces) ?Int {
    panic("the loop takes slices")
}

pub fun Pieces.next_slice(p &mut Pieces) ?[]Int {
    p.turn += 1
    if p.turn == 1 { [1, 2, 3][..] } else { [4, 5, 6][..] }
}

fun main() void {
    for n in Pieces(0) {
        defer { DebugIntern.print_str("end") }
        if n == 2 { continue }
        if n == 5 { break }
        DebugIntern.print_int(n)
    }
}
```

```output
1
end
end
3
end
4
end
end
```

**A loop over a new iterator calls `next` if its elements cannot be copied**

`Desk` can also give its tokens in slices. A slice keeps its elements, so a `Token` cannot get out of one.

```metall
nocopy struct Token {
    id Int
}

struct Desk {
    left Int
}

pub fun Desk.next(d &mut Desk) ?Token {
    if d.left == 0 { return None() }
    d.left -= 1
    Token(d.left)
}

pub fun Desk.next_slice(d &mut Desk) ?[]Token {
    panic("the loop calls `next`")
}

fun main() void {
    for token in Desk(2) {
        DebugIntern.print_int(token.id)
    }
}
```

```output
1
0
```

**A loop can take values out of an iterator that cannot be copied**

```metall
nocopy struct Token { id Int }

struct Desk { left Int }

pub fun Desk.next(d &mut Desk) ?Token {
    if d.left == 0 { return None() }
    d.left -= 1
    Token(d.left)
}

fun take(t Token) Int { t.id }

fun main() void {
    for t in Desk(2) {
        DebugIntern.print_int(take(t))
    }
}
```

```output
1
0
```

## `defer`

**A `return` runs only the `defer`s in front of it, the last one first**

```metall
fun f(is_early Bool) void {
    defer { DebugIntern.print_int(1) }
    defer { DebugIntern.print_int(2) }
    if is_early {
        return void
    }
    defer { DebugIntern.print_int(3) }
}

fun main() void {
    f(true)
    f(false)
}
```

```output
2
1
3
2
1
```

**A `defer` in a `defer` runs at the end of the deferred body**

```metall
fun main() void {
    defer {
        defer { DebugIntern.print_int(1) }
        DebugIntern.print_int(2)
    }
    DebugIntern.print_int(3)
}
```

```output
3
2
1
```

**A `break` in a loop of a `defer` ends only that loop**

```metall
fun main() void {
    defer {
        for i in 0..3 {
            if i == 1 {
                break
            }
            DebugIntern.print_int(i)
        }
        DebugIntern.print_int(5)
    }
}
```

```output
0
5
```

**A `defer` that panics in a block with a value panics when the program runs**

```metall
fun main() void {
    let x = {
        defer { panic("stop") }
        5
    }
    DebugIntern.print_int(x)
}
```

```panic
test.met:3:17: stop
```

**An error keeps its trace if a `return` of a call leaves a `defer`**

```metall
enum IOErr Err = broken

fun read() !Int {
    return IOErr.broken
}

fun load() !Int {
    defer {}
    return read()
}

fun main() !void {
    _ = try load()
}
```

```panic
failed: test.IOErr.broken
error trace:
  test.met:4:5 in test.read
  test.met:9:5 in test.load
  test.met:13:9 in test.main
```

## Arenas

**A `defer` in front of an arena can read a value of the arena**

```metall
fun main() void {
    mut last = &0
    defer { DebugIntern.print_int(last.*) }
    let @a = Arena()
    last = @a.new(5)
}
```

```output
5
```

**The values of an arena stay where they are while it grows by many pages**

```metall
struct Node {
    value Int
    next ?&Node
}

fun main() void {
    let @a = Arena()
    mut list ?&Node = None()
    for i in 0..10000 {
        list = @a.new(Node(i, list))
    }
    mut sum = 0
    for {
        let node = try list else { break }
        sum += node.value
        list = node.next
    }
    DebugIntern.print_int(sum)
}
```

```output
49995000
```

**An arena in a loop is new in every iteration, also after a `continue`**

```metall
fun main() void {
    for i in 0..4 {
        let @a = Arena()
        let x = @a.new(i)
        if i == 1 {
            continue
        }
        if i == 3 {
            break
        }
        DebugIntern.print_int(x.*)
    }
}
```

```output
0
2
```

**A new value that panics panics when the program runs**

```metall
fun main() void {
    let @a = Arena()
    let x = @a.new(panic("stop"))
}
```

```panic
test.met:3:20: stop
```

**A slice that grows in a loop keeps all of its elements**

```metall
fun main() void {
    let @a = Arena()
    mut xs = @a.slice(1, 1)
    for len in 2..1001 {
        xs = @a.grow(xs, len, len)
    }
    mut sum = 0
    for x in xs {
        sum += x
    }
    DebugIntern.print_int(sum)
}
```

```output
500500
```

**A slice of a sub-arena stays where it is while its parent grows**

```metall
fun main() void {
    let @a = Arena()
    let @b = @a.arena()
    let xs = @b.slice(100, 3)
    let ys = @a.slice(10000, 4)
    DebugIntern.print_int(xs[99])
}
```

```output
3
```

**An arena that a function returns lives as long as before**

`@b` is another name for the arena of `@a`. So nothing ends with the block of `@b`.

```metall
fun same(@x Arena) Arena {
    @x
}

fun main() void {
    let @a = Arena()
    let x = {
        let @b = same(@a)
        @b.new(5)
    }
    let y = @a.new(6)
    DebugIntern.print_int(x.*)
    DebugIntern.print_int(y.*)
}
```

```output
5
6
```

**A function can return the arena in a field of its parameter**

```metall
struct Memory {
    @a Arena
}

fun of(m Memory) Arena {
    m.@a
}

fun main() void {
    let @a = Arena()
    let @b = of(Memory(@a))
    let x = @b.new(5)
    DebugIntern.print_int(x.*)
}
```

```output
5
```

**A function can return a sub-arena of its parameter**

A sub-arena ends together with the arena that it was made from, and not with its name.

```metall
fun sub(@a Arena) Arena {
    let @b = @a.arena()
    @b
}

fun main() void {
    let @a = Arena()
    let @b = sub(@a)
    let x = @b.new(5)
    DebugIntern.print_int(x.*)
}
```

```output
5
```

**The value for the elements is worked out before the length of the slice is checked**

```metall
fun next() Int {
    panic("stop")
}

fun main() void {
    let @a = Arena()
    let xs = @a.slice(-1, next())
}
```

```panic
test.met:2:5: stop
```

**Growing a slice to the length that it has gives the same elements**

```metall
fun main() void {
    let @a = Arena()
    let xs = @a.slice(3, 1)
    xs[2] = 5
    let ys = @a.grow(xs, 3, 0)
    for y in ys {
        DebugIntern.print_int(y)
    }
}
```

```output
1
1
5
```

**Growing a slice to a smaller length panics**

```metall
fun main() void {
    let @a = Arena()
    let xs = @a.slice(3, 0)
    let ys = @a.grow(xs, 2, 0)
}
```

```panic
test.met:4:14: a slice cannot shrink
```

## `==` on arrays and slices

**A comparison of arrays gives the same result in a constant and in a function**

```metall
let table = [1, 2, 3]
let is_equal = [table[1..], table[..1]] == [[2, 3][..], [1][..]]

fun compare(a [2][]Int) Bool {
    a == [[2, 3][..], [1][..]]
}

fun main() void {
    DebugIntern.print_bool(is_equal)
    DebugIntern.print_bool(compare([table[1..], table[..1]]))
    DebugIntern.print_bool(compare([table[1..], table[..2]]))
}
```

```output
true
true
false
```

## `when`

**A line break ends a statement in a `case`, also inside of parentheses**

```metall
fun main() void {
    let a = 1
    DebugIntern.print_int(when {
        case a == 1:
            mut b = a
            -b
        else: 0
    })
}
```

```output
-1
```

## Constants

**A constant that is an `if`, a `when` or a value behind a reference has its value when the program runs**

```metall
let size = 5
let ref = &size
let copy = ref.*
let half = if size > 4 { [size / 2, 1] } else { [0, 0] }

fun main() void {
    let kind = when {
        case size < 3: "small"
        else: "large"
    }
    let days = when size {
        case 1..3: 28
        case 5: 31
        else: 30
    }
    DebugIntern.print_int(copy)
    DebugIntern.print_int(half[0])
    DebugIntern.print_str(kind)
    DebugIntern.print_int(days)
}
```

```output
5
2
large
31
```

**Code behind a known condition that is false can hold an index and a division that would fail**

```metall
let a = [1, 2, 3]
let n = 0

let ok = n > 0 and a[n - 1] > 1

fun main() void {
    if n > 0 {
        DebugIntern.print_int(a[n - 1])
    }
    if n > 0 {
        let k = 10 / n
        DebugIntern.print_int(k)
    }
    DebugIntern.print_bool(ok)
}
```

```output
false
```

## Enums

**A value prints the data, the name and the number of its variant**

```metall
enum Color(rgb Int) I16 = red(10) = -1 | green(20) = 300

fun show(c Color) void {
    DebugIntern.print_int(c.rgb)
    DebugIntern.print_str(c.debug_name)
    DebugIntern.print_int(c.tag.to_int())
}

fun main() void {
    show(Color.red)
    show(Color.green)
}
```

```output
10
red
-1
20
green
300
```

**`Color.variants()` returns all colors, and `Color.from_tag` finds the color with a number**

No color has the number 4, so the second call of `find` prints "none".

```metall
enum Color U8 = red = 3 | green = 7

fun find(tag U8) void {
    match Color.from_tag(tag) {
        case Color c: DebugIntern.print_str(c.debug_name)
        case None: DebugIntern.print_str("none")
    }
}

fun main() void {
    for c in Color.variants() {
        DebugIntern.print_str(c.debug_name)
    }
    find(7)
    find(4)
}
```

```output
red
green
green
none
```

## `match`

**The next case for the variant runs if an `if` is false**

```metall
enum Color U8 = red | blue

fun f(c Color, b Bool) Int {
    match c {
        case Color.red if b: 1
        case Color.blue: 2
        case Color.red: 3
    }
}

fun main() void {
    DebugIntern.print_int(f(Color.red, true))
    DebugIntern.print_int(f(Color.red, false))
    DebugIntern.print_int(f(Color.blue, true))
}
```

```output
1
3
2
```

**An `if` that changes the subject does not change which case runs**

```metall
enum Color U8 = red | blue

fun Color.paint(c &mut Color) Bool {
    c.* = Color.blue
    false
}

fun main() void {
    mut c = Color.red
    match &mut c {
        case Color.red if c.paint(): DebugIntern.print_int(1)
        case Color.red: DebugIntern.print_int(2)
        case Color.blue: DebugIntern.print_int(3)
    }
}
```

```output
2
```

## Unions

**A function matches on the union that another function returns**

```metall
struct Point {
    x Int
    y U8
}

union Shape = Int | Str | Point

fun make(n Int) Shape {
    when n {
        case 0: 5
        case 1: "a"
        else: Point(n, 7)
    }
}

fun show(s Shape) void {
    match s {
        case Int i: DebugIntern.print_int(i)
        case Str t: DebugIntern.print_str(t)
        case Point p:
            DebugIntern.print_int(p.x)
            DebugIntern.print_int(p.y.to_int())
    }
}

fun main() void {
    show(make(0))
    show(make(1))
    show(make(2))
}
```

```output
5
a
2
7
```

**A number beside a union that holds numbers becomes that union in an array, a call and an `if`**

```metall
union Answer<T> = T | Str

fun second<T>(x T, y T) T {
    y
}

fun show(a Answer<Int>) void {
    match a {
        case Int n: DebugIntern.print_int(n)
        case Str s: DebugIntern.print_str(s)
    }
}

fun main() void {
    let n = 6
    let w Answer<Int> = "text"
    let a = [n, w]
    show(a[0])
    show(a[1])
    show(second(w, n))
    show(if n == 6 { n } else { w })
}
```

```output
6
text
6
6
```

**A `match` can give the variant `void` a name**

```metall
union Answer = Int | void

fun main() void {
    match Answer(void) {
        case Int n: DebugIntern.print_int(n)
        case void v: DebugIntern.print_str("nothing")
    }
}
```

```output
nothing
```

**A function with the result `!?Int` returns a number, a `None()` and an error**

```metall
enum KeyErr Err = negative

fun find(key Int) !?Int {
    if key < 0 {
        return KeyErr.negative
    }
    if key == 0 {
        return None()
    }
    key * 10
}

fun show(key Int) void {
    match find(key) {
        case ?Int found:
            match found {
                case Int n: DebugIntern.print_int(n)
                case None: DebugIntern.print_str("none")
            }
        case Err e: DebugIntern.print_str(e.debug_name)
    }
}

fun main() void {
    show(4)
    show(0)
    show(-1)
}
```

```output
40
none
test.KeyErr.negative
```

**A `match` tells apart the variants that two modules add to an enum**

```metall
use local.lib

enum NetErr lib.AppErr = timeout | closed

fun show(e lib.AppErr) void {
    match e {
        case lib.IOErr io: DebugIntern.print_str(io.debug_name)
        case NetErr.timeout: DebugIntern.print_str("timeout")
        else other: DebugIntern.print_str(other.debug_name)
    }
}

fun main() void {
    show(lib.IOErr.broken)
    show(NetErr.timeout)
    show(NetErr.closed)
}
```

```module.lib
pub enum AppErr U32
pub enum IOErr AppErr = broken
```

```output
lib.IOErr.broken
timeout
test.NetErr.closed
```

**The unions of constants hold their values**

```metall
union Shape = U8 | &Int | I128

struct Box {
    form Shape
    last U8
}

let number = 5
let boxed = Box(&number, 6)
let wide Shape = I128(170141183460469231731687303715884105727)

fun show(s Shape) void {
    match s {
        case U8 b: DebugIntern.print_int(b.to_int())
        case &Int n: DebugIntern.print_int(n.*)
        case I128 i: DebugIntern.print_str(if i == I128.max_value { "max" } else { "other" })
    }
}

fun main() void {
    show(U8(1))
    show(boxed.form)
    DebugIntern.print_int(boxed.last.to_int())
    show(wide)
}
```

```output
1
5
6
max
```

**A struct with gaps keeps its last field inside a union**

The assignment to `box.last` writes right behind the union.

```metall
struct Mixed {
    a U8
    b Int
    c U8
}

union Shape = Mixed | Bool

struct Box {
    form Shape
    last Int
}

fun make() Box {
    Box(Mixed(1, 2, 3), 4)
}

fun main() void {
    mut box = make()
    box.last = 5
    match box.form {
        case Mixed m: DebugIntern.print_int(m.c.to_int())
        case Bool: {}
    }
}
```

```output
3
```

**An enum with an `I128` behind it keeps its value inside a union**

The assignment to `box.last` writes right behind the union.

```metall
enum Size I128 = small = 5 | large = 6

union Shape = Size | Bool

struct Box {
    form Shape
    last Int
}

fun main() void {
    mut box = Box(Size.large, 4)
    box.last = 5
    match box.form {
        case Size s: DebugIntern.print_bool(s == Size.large)
        case Bool: {}
    }
}
```

```output
true
```

**A struct with a union that holds an `I128` keeps its last field inside another union**

The assignment to `outer.last` writes right behind the outer union.

```metall
union Wide = I128 | U8

struct Box {
    form Wide
    last Int
}

union Shape = Box | Bool

struct Outer {
    form Shape
    last Int
}

fun make() Shape {
    Box(I128(7), 4)
}

fun main() void {
    mut outer = Outer(make(), 1)
    outer.last = 2
    match outer.form {
        case Box b: DebugIntern.print_int(b.last)
        case Bool: {}
    }
}
```

```output
4
```

**An array keeps its last element inside a union**

The assignment to `box.last` writes right behind the union.

```metall
union Shape = [3]Int | Bool

struct Box {
    form Shape
    last Int
}

fun make() Box {
    Box([1, 2, 3], 4)
}

fun main() void {
    mut box = make()
    box.last = 5
    match box.form {
        case [3]Int row: DebugIntern.print_int(row[2])
        case Bool: {}
    }
}
```

```output
3
```

## The type `never`

**Storage of the type `never` can stand in every type, and nothing reads it**

```metall
union Outcome<T, E> = T | E

fun name(o Outcome<never, Str>) Str {
    match o {
        case never n: n
        case Str s: s
    }
}

fun main() void {
    DebugIntern.print_str(name("a"))
    let none ?never = None()
    match none {
        case never: DebugIntern.print_int(1)
        case None: DebugIntern.print_int(2)
    }
    let xs []never = []
    for x in xs {
        x
    }
    DebugIntern.print_int(xs.len)
}
```

```output
a
2
0
```

## `void`

**A struct behind a parameter of the type `void` arrives as it was passed**

```metall
struct S {
    n Int
}

fun f(a Int, x void, s S) Int {
    a + s.n
}

fun main() void {
    DebugIntern.print_int(f(1, void, S(2)))
}
```

```output
3
```

## Errors

**A `main` that fails prints the error and every function that it left**

```metall
enum IOErr Err = broken

fun read() !Int {
    return IOErr.broken
}

fun load() !Int {
    let n = try read()
    n + 1
}

fun main() !void {
    DebugIntern.print_int(try load())
}
```

```panic
failed: test.IOErr.broken
error trace:
  test.met:4:5 in test.read
  test.met:8:13 in test.load
  test.met:13:27 in test.main
```

**The trace of an older error is not the one of the last call**

`read` and `write` both fail. `run` returns the error of `read`, but the last frames are the ones of
`write`. So the trace starts again at the `try`.

```metall
enum IOErr Err = not_read | not_written

fun read() !Int {
    return IOErr.not_read
}

fun write() !Int {
    return IOErr.not_written
}

fun run() !Int {
    let r = read()
    _ = write()
    let n = try r
    n
}

fun main() !void {
    _ = try run()
}
```

```panic
failed: test.IOErr.not_read
error trace:
  test.met:14:13 in test.run
  test.met:19:9 in test.main
```

**A `try` on a `try` keeps the trace of the call**

The first `try` in `main` takes a `!Int` out of what `load` returned, and the second one leaves with its error.
Nothing ran since the call of `load`, so the frames still belong to that error.

```metall
enum IOErr Err = broken

fun read() !Int {
    return IOErr.broken
}

fun load() !!Int {
    Result<!Int>(read())
}

fun main() !void {
    _ = try (try load())
}
```

```panic
failed: test.IOErr.broken
error trace:
  test.met:4:5 in test.read
  test.met:8:5 in test.load
  test.met:12:9 in test.main
```

**A function that returns the value of a `try` keeps the trace of the call**

`load` returns no error itself. It returns a `!Int` that `read` gave it, and `return try load()` hands that `!Int` on.

```metall
enum IOErr Err = broken

fun read() !Int {
    return IOErr.broken
}

fun load() !!Int {
    Result<!Int>(read())
}

fun run() !Int {
    return try load()
}

fun main() !void {
    _ = try run()
}
```

```panic
failed: test.IOErr.broken
error trace:
  test.met:4:5 in test.read
  test.met:8:5 in test.load
  test.met:12:5 in test.run
  test.met:16:9 in test.main
```

**An error in the place of another one starts the trace again**

```metall
enum IOErr Err = broken
enum AppErr Err = no_config

fun read() !Int {
    return IOErr.broken
}

fun load() !Int {
    try read() else {
        return AppErr.no_config
    }
}

fun main() !void {
    _ = try load()
}
```

```panic
failed: test.AppErr.no_config
error trace:
  test.met:10:9 in test.load
  test.met:15:9 in test.main
```

**A call in a side of an `if` keeps its frames**

```metall
enum IOErr Err = broken

fun read() !Int {
    return IOErr.broken
}

fun load(is_cached Bool) !Int {
    if is_cached { 5 } else { read() }
}

fun main() !void {
    _ = try load(false)
}
```

```panic
failed: test.IOErr.broken
error trace:
  test.met:4:5 in test.read
  test.met:8:5 in test.load
  test.met:12:9 in test.main
```

**The trace starts again if the value of a block with a `defer` leaves the function**

The deferred body runs behind `read`, and the call of `write` in it fails too. So the last frames are not the ones
of the error that `load` returns.

```metall
enum IOErr Err = not_read | not_written

fun read() !Int {
    return IOErr.not_read
}

fun write() !Int {
    return IOErr.not_written
}

fun load() !Int {
    return {
        defer { _ = write() }
        read()
    }
}

fun main() !void {
    _ = try load()
}
```

```panic
failed: test.IOErr.not_read
error trace:
  test.met:12:5 in test.load
  test.met:19:9 in test.main
```

## Functions as values

**A call through a value takes and returns a large struct**

```metall
struct Big { a Int  b Int  c Int }

fun make(n Int, b Big) Big { Big(n, b.b, b.c) }

fun main() void {
    let f = make
    let b = f(7, Big(1, 2, 3))
    DebugIntern.print_int(b.a)
    DebugIntern.print_int(b.c)
}
```

```output
7
3
```

**A variable gets the result of a call through a value that reads the variable**

```metall
struct Big { a Int  b Int  c Int }

fun next(b &Big) Big { Big(b.b, b.c, b.a) }

fun main() void {
    let f = next
    mut b = Big(1, 2, 3)
    b = f(&b)
    DebugIntern.print_int(b.a)
    DebugIntern.print_int(b.b)
    DebugIntern.print_int(b.c)
}
```

```output
2
3
1
```

**A call through a value works with a parameter of the type `void`**

```metall
fun call<T>(x T, f fun(T, Int) Int) Int { f(x, 7) }

fun second(v void, n Int) Int { n }

fun main() void {
    DebugIntern.print_int(call(void, second))
}
```

```output
7
```

**A call through a value works with small numbers, a `Bool` and a `Rune`**

```metall
fun small(a U8, b I8, c Bool, d Rune) I8 { b }

fun main() void {
    let f = small
    DebugIntern.print_int(f(200, -3, true, 'x').to_int())
}
```

```output
-3
```

**A constant with functions calls the right ones although the program has generic functions**

The ids of the functions change when each generic function becomes its instances.

```metall
fun id<T>(x T) T { x }

fun one() Int { 1 }

fun two() Int { 2 }

let table = [one, two]

fun main() void {
    DebugIntern.print_str(id("a"))
    DebugIntern.print_int(table[id(0)]())
    DebugIntern.print_int(table[id(1)]())
}
```

```output
a
1
2
```

**Two instances of a function each have their own function that depends on the value parameter**

```metall
fun size<n Int>() Int { n }

fun call<n Int>() Int {
    let sizes = &[size.<n>, size.<3>]
    sizes[0]() * 10 + sizes[1]()
}

fun main() void {
    DebugIntern.print_int(call.<4>())
    DebugIntern.print_int(call.<5>())
}
```

```output
43
53
```

**A call through a value calls the function that a variable held before the arguments change it**

```metall
fun one(n Int) Int { 1 }

fun two(n Int) Int { 2 }

fun main() void {
    mut f = one
    DebugIntern.print_int(f({
        f = two
        5
    }))
}
```

```output
1
```

**`Slice.sort_in_place` sorts with the function that it gets**

```metall fullprelude
fun down(a Int, b Int) Ordering { b.cmp(a) }

fun main() void {
    mut xs = [3, 1, 2]
    xs[..].sort_in_place(down)
    for x in xs {
        DebugIntern.print_int(x)
    }
}
```

```output
3
2
1
```

## Function literals

**A function literal without its result type can be called through a `let`**

Nothing around the literal says what it returns. Its body says it.

```metall
fun main() void {
    let answer = fun(n Int) { n + 37 }
    DebugIntern.print_int(answer(5))
}
```

```output
42
```

**A function literal without its result type writes the error that it returns into the trace**

```metall
enum IOErr Err = broken

fun read() !Int {
    return IOErr.broken
}

fun run<T>(f fun() T) T {
    f()
}

fun main() !void {
    _ = try run(fun() {
        _ = try read()
        read()
    })
}
```

```panic
failed: test.IOErr.broken
error trace:
  test.met:4:5 in test.read
  test.met:13:13 in test.main.__fun_lit_0
  test.met:12:9 in test.main
```

**Two instances of a generic function each have their own function literal**

```metall
fun apply<T, R>(x T, f fun(T) R) R {
    f(x)
}

fun size<n Int>() Int {
    apply(1, fun(x) { x + n })
}

fun main() void {
    DebugIntern.print_int(size.<4>())
    DebugIntern.print_int(size.<5>())
}
```

```output
5
6
```

**A constant with function literals calls the right ones**

```metall
struct Op {
    name Str
    run fun(Int) Int
}

let ops = [Op("next", fun(n) { n + step }), Op("twice", fun(n) { n * 2 })]

let step = 1

fun main() void {
    for op in ops {
        DebugIntern.print_str(op.name)
        DebugIntern.print_int(op.run(5))
    }
}
```

```output
next
6
twice
10
```

**A function literal takes the type of its parameter from the call and can look into the value**

```metall
struct Pair<A, B> {
    a A
    b B
}

fun run<T>(x T, f fun(?Pair<T, ?T>) Int) Int {
    f(Pair<T, ?T>(x, x))
}

fun main() void {
    DebugIntern.print_int(run(4, fun(p) {
        let pair = try p else { return 1 }
        let b = try pair.b else { return 2 }
        pair.a + b
    }))
}
```

```output
8
```

## Captures

**A closure can read a large struct that it captured**

The closure has its own copy. So it does not see the later assignment to `scores`.

```metall
struct Scores {
    bonus Int
    points [20]Int
}

fun main() void {
    mut scores = Scores(1, [20 of 5])
    let get = fun[scores](i Int) Int { scores.bonus + scores.points[i] }
    scores.points[3] = 7
    DebugIntern.print_int(get(3))
}
```

```output
6
```

**A `void` can be captured beside a number**

```metall
fun show(nothing void, count Int) void {
    let get = fun[nothing, count]() Int { count }
    DebugIntern.print_int(get())
}

fun main() void {
    show(void, 3)
}
```

```output
3
```

**Each turn of a loop makes a closure with its own captures**

The guard of the first case has a closure too.

```metall
fun main() void {
    mut sum = 0
    for i in 0..4 {
        let found ?Int = i
        match found {
            case Int n if fun[n]() Bool { n > 1 }():
                let add = fun[n, &mut sum]() void { sum.* = sum.* + n }
                add()
                add()
            case Int or None: {}
        }
    }
    DebugIntern.print_int(sum)
}
```

```output
10
```

**A closure can allocate in an arena that it captured**

```metall
fun main() void {
    let @a = Arena()
    let make = fun[@a](n Int) &mut Int { @a.new(n) }
    let first = make(1)
    let second = make(2)
    first.* = 5
    DebugIntern.print_int(first.*)
    DebugIntern.print_int(second.*)
}
```

```output
5
2
```

**A closure that took a nocopy value over reads the same value in every call**

```metall
nocopy struct Conn {
    fd Int
}

fun main() void {
    let conn = Conn(3)
    let read = fun[conn]() Int { conn.fd }
    DebugIntern.print_int(read())
    DebugIntern.print_int(read())
}
```

```output
3
3
```

## Boxes

**Two copies of a closure from `@a.closure` share what it captured**

`counter` returns a closure that counts in `count`. `copy` is a second value, but both point at the same captures in the
arena.

```metall
fun counter(@a Arena) fun() Int {
    let count = @a.new(0)
    @a.closure(fun[count]() Int {
        count.* += 1
        count.*
    })
}

fun main() void {
    let @a = Arena()
    let next = counter(@a)
    let copy = next
    DebugIntern.print_int(next())
    DebugIntern.print_int(copy())
    DebugIntern.print_int(next())
}
```

```output
1
2
3
```

**Each turn of a loop makes a box of its own**

The three closures are called after the loop. Each one still has the `i` of its turn, because its captures are in the
arena.

```metall
fun main() void {
    let @a = Arena()
    mut all = [3 of fun() Int { 0 }]
    for i in 0..3 {
        all[i] = @a.closure(fun[i]() Int { i })
    }
    DebugIntern.print_int(all[0]())
    DebugIntern.print_int(all[1]())
    DebugIntern.print_int(all[2]())
}
```

```output
0
1
2
```

**A closure that a loop hands to a thread is an error if it is not in a box**

A thread can run longer than the turn of the loop that started it. The `i` of that turn is gone then. A wasm program has
no threads, so the case is `!wasm`.

```metall fullprelude !wasm
use std.thread

fun main() void {
    let @a = Arena()
    let group = thread.ThreadGroup<Int>.new(@a)
    for i in 0..3 {
        _ = group.spawn(fun[i]() Int { i })
    }
}
```

```error
test.met:7:13: the captures of a closure cannot outlive the iteration they live in (via mutation of outer variable): box the closure with Arena.closure()
        for i in 0..3 {
            _ = group.spawn(fun[i]() Int { i })
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:7:25: captured by a closure here
                _ = group.spawn(fun[i]() Int { i })
                                ^^^^^^^^^^^^^^^^^^
      test.met:7:25: passed to `std.thread.ThreadGroup.spawn<Int>` here
                _ = group.spawn(fun[i]() Int { i })
                                ^^^^^^^^^^^^^^^^^^
      lib/std/thread.met:88:35: passed to `std.thread.spawn<Int>` here
            let thread = try spawn(tg.@a, f)
                                          ^
      lib/std/thread.met:46:32: captured by a closure here
            let spawn_fun = @a.closure(fun[f, res_ptr, error_trace]() void {
                                       ^
                let res = f()
                let ptr = ffi.ref_ptr.<T>(&res)
                unsafe res_ptr.write(unsafe ptr.read())
                #if flags.errtrace
                -- Carry this thread's error trace out before its thread-local buffer dies.
                snapshot_errtrace(error_trace)
                #end
            })
            ^
      lib/std/thread.met:46:32: stored into an arena allocation here
            let spawn_fun = @a.closure(fun[f, res_ptr, error_trace]() void {
                                       ^
                let res = f()
                let ptr = ffi.ref_ptr.<T>(&res)
                unsafe res_ptr.write(unsafe ptr.read())
                #if flags.errtrace
                -- Carry this thread's error trace out before its thread-local buffer dies.
                snapshot_errtrace(error_trace)
                #end
            })
            ^
      test.met:7:13: escapes here
                _ = group.spawn(fun[i]() Int { i })
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**An `ffi.FunPtr` made from a box can leave the function that made it**

`show_age` is over when `call` runs. The `FunPtr` points at the captures, and they are in the arena.

```metall
use std.ffi

fun show_age(@a Arena, age Int) ffi.FunPtr {
    ffi.fun_ptr(@a.closure(fun[age]() void { DebugIntern.print_int(age) }))
}

fun main() void {
    let @a = Arena()
    let show = show_age(@a, 7)
    unsafe show.call()
}
```

```output
7
```

## Format strings

**An f-string keeps the values that it had where it is written**

`age` changes before the text is written.

```metall fullprelude
fun main() void {
    let @a = Arena()
    let name = "Tom"
    mut age = 3
    let line = f"{name} is {age:width = 2}"
    age = 4
    DebugIntern.print_str(line.build(@a))
}
```

```output
Tom is  3
```

**The values and the settings of an f-string are evaluated once and in the order of the program**

The second value has its settings in another order than the parameters of `fmt_ext`.

```metall fullprelude
fun step(n Int) Int {
    DebugIntern.print_int(n)
    n
}

fun main() void {
    let @a = Arena()
    let line = f"{step(1)} {step(2):width = step(3), base = step(8)} {step(5)}"
    DebugIntern.print_str("written")
    DebugIntern.print_str(line.build(@a))
    DebugIntern.print_str(line.build(@a))
}
```

```output
1
2
3
8
5
written
1   2 5
1   2 5
```

**An f-string can leave its function if all its values are known**

```metall fullprelude
fun title() FStr {
    let page = 3
    f"page {page}"
}

fun main() void {
    let @a = Arena()
    DebugIntern.print_str(title().build(@a))
}
```

```output
page 3
```

**A number in a setting of an f-string has the type of the parameter**

```metall fullprelude
struct Bar { size Int }

pub fun Bar.fmt_ext(b Bar, sw &mut StrWriter, width U8) void {
    sw.write(b.size)
    sw.write("/")
    sw.write(width)
}

fun main() void {
    let @a = Arena()
    DebugIntern.print_str(f"{Bar(1):width = 2 + 3}".build(@a))
}
```

```output
1/5
```

**An f-string in a generic function writes a value of each type**

```metall fullprelude
fun label<T HasFmt>(value T, @a Arena) Str {
    f"<{value}>".build(@a)
}

fun main() void {
    let @a = Arena()
    DebugIntern.print_str(label(3, @a))
    DebugIntern.print_str(label("x", @a))
}
```

```output
<3>
<x>
```

**An f-string in a function literal writes what the literal captures**

```metall fullprelude
fun main() void {
    let @a = Arena()
    let name = "Tom"
    let greet = fun[name, @a](n Int) Str {
        f"{name} {n}".build(@a)
    }
    DebugIntern.print_str(greet(3))
}
```

```output
Tom 3
```

## Generic functions

**Two instances of one function work with values of different sizes**

```metall
struct Point { x Int y Int }

fun swap<T>(a &mut T, b &mut T) void {
    let old = a.*
    a.* = b.*
    b.* = old
}

fun main() void {
    mut p = Point(1, 2)
    mut q = Point(3, 4)
    swap(&mut p, &mut q)
    DebugIntern.print_int(p.x)
    DebugIntern.print_int(q.y)
    mut a = "a"
    mut b = "b"
    swap(&mut a, &mut b)
    DebugIntern.print_str(a)
    DebugIntern.print_str(b)
}
```

```output
3
2
b
a
```

**A `&Int` that comes from a `&mut Int` and a `&Int` shows a later write to the variable**

```metall
fun pick<T>(a T, b T) T {
    a
}

fun main() void {
    mut a = 1
    let b = 2
    let r = pick(&mut a, &b)
    a = 3
    DebugIntern.print_int(r.*)
}
```

```output
3
```

**A call without arguments gets its type argument from the place that the result goes to**

```metall
fun none<T>() ?T {
    None()
}

fun main() void {
    let x ?Int = none()
    match x {
        case Int n: DebugIntern.print_int(n)
        case None: DebugIntern.print_int(-1)
    }
}
```

```output
-1
```

**A number gives its own type as the type argument if the place is a union in a union**

`find(5)` returns an `Answer<Int>`. So `x` holds that one, and not the text itself.

```metall
union Answer<T> = T | Str

fun find<T>(like T) Answer<T> {
    "none"
}

fun main() void {
    let x Answer<Answer<Int>> = find(5)
    match x {
        case Answer<Int>: DebugIntern.print_int(1)
        case Str: DebugIntern.print_int(2)
    }
}
```

```output
1
```

**A call returns the inner `None()` if a number gives the type argument and the place is an `Option<Option<Int>>`**

```metall
fun find<T>(like T) ?T {
    None()
}

fun main() void {
    let x Option<Option<Int>> = find(5)
    match x {
        case ?Int: DebugIntern.print_int(1)
        case None: DebugIntern.print_int(2)
    }
}
```

```output
1
```

**A number in an array gives the type argument like a number alone**

```metall
fun last<T>(xs []T) ?T {
    None()
}

fun main() void {
    let x ??Int = last([1, 2][..])
    match x {
        case ?Int: DebugIntern.print_int(1)
        case None: DebugIntern.print_int(2)
    }
}
```

```output
1
```

**A type parameter can stand for `void`**

```metall
fun later<T>(x T) T {
    let y = x
    DebugIntern.print_str("later")
    y
}

fun main() void {
    later(void)
    DebugIntern.print_int(later(5))
}
```

```output
later
later
5
```

**A generic function can call itself with its type parameters in every order**

This makes 120 instances of `f`, one for each order of the five types. No type in them grows.

```metall
fun f<A, B, C, D, E>(a A, b B, c C, d D, e E, n Int) Int {
    if n == 0 {
        return 1
    }
    f(b, c, d, e, a, n - 1) + f(b, a, c, d, e, n - 1)
}

fun main() void {
    DebugIntern.print_int(f(1, "a", true, 'c', 2.5, 3))
}
```

```output
8
```

**A slice of a new array of `None()` works in every instance of a generic function**

```metall
fun value_or<T>(other T) T {
    let xs []?T = [None()][..]
    match xs[0] {
        case T x: x
        case None: other
    }
}

fun main() void {
    DebugIntern.print_int(value_or(5))
    DebugIntern.print_str(value_or("a"))
}
```

```output
5
a
```

**A generic function can return a slice of a new array with a function of the instance**

Each instance has an array of its own. `noise` writes over the stack of the calls before it.

```metall
fun number<n Int>() Int { n }

fun table<n Int>() []fun() Int {
    [number.<n>][..]
}

fun noise(n Int) Int {
    let a = [n, n, n, n, n, n, n, n]
    a[0] + a[7]
}

fun main() void {
    let one = table.<1>()
    let two = table.<2>()
    DebugIntern.print_int(noise(9))
    DebugIntern.print_int(one[0]())
    DebugIntern.print_int(two[0]())
}
```

```output
18
1
2
```

**A generic function can return a reference to a `None` of the instance**

```metall
fun none_of<T>() &?T {
    let none ?T = None()
    &none
}

fun main() void {
    match none_of.<Int>().* {
        case Int n: DebugIntern.print_int(n)
        case None: DebugIntern.print_int(7)
    }
}
```

```output
7
```

**A struct in a generic function holds values of different sizes in two instances, and a method works on both**

```metall
fun twice<T>(x T) T {
    struct Box {
        inner T
    }

    fun Box.get(b Box) T {
        b.inner
    }

    Box(x).get()
}

fun main() void {
    DebugIntern.print_int(twice(8))
    DebugIntern.print_str(twice("hi"))
}
```

```output
8
hi
```

**A function in a generic function can call the outer one with another type**

```metall
fun outer<T>(x T, n Int) Int {
    fun again(n Int) Int {
        if n == 0 { 0 } else { outer("a", n - 1) + 1 }
    }

    again(n)
}

fun main() void {
    DebugIntern.print_int(outer(1, 3))
}
```

```output
3
```

**A default with a type parameter works in every instance, also in a function in a generic function**

```metall
fun or_none<T>(x T, other ?T = None()) Int {
    match other {
        case T: 2
        case None: 1
    }
}

fun outer<T>(x T) T {
    fun pick(v T, other ?T = None()) T {
        match other {
            case T o: o
            case None: v
        }
    }

    pick(x)
}

fun main() void {
    DebugIntern.print_int(or_none(8))
    DebugIntern.print_int(or_none("a", "b"))
    DebugIntern.print_int(outer(8))
    DebugIntern.print_str(outer("a"))
}
```

```output
1
2
8
a
```

## Generic structs and unions

**Two instances of a generic struct hold values of different sizes, and a method works on both**

```metall
struct Pair<T> {
    a T
    b T
}

fun Pair.swap(p &mut Pair) void {
    let a = p.a
    p.a = p.b
    p.b = a
}

fun main() void {
    mut ints = Pair(1, 2)
    ints.swap()
    DebugIntern.print_int(ints.a)
    DebugIntern.print_int(ints.b)
    mut strs = Pair("a", "b")
    strs.swap()
    DebugIntern.print_str(strs.a)
    DebugIntern.print_str(strs.b)
}
```

```output
2
1
b
a
```

**A value goes into the variant that takes it if the place decides the type of the new union**

```metall
union Either<A, B> = A | B

fun main() void {
    let e Either<Str, Int> = Either(5)
    match e {
        case Str s: DebugIntern.print_str(s)
        case Int n: DebugIntern.print_int(n)
    }
}
```

```output
5
```

**`Box.new()` in a method of `Box` makes a box with the type parameter of the method**

```metall
struct Box<T> {
    v ?T
}

fun Box.new() Box {
    Box(None())
}

fun Box.make(b Box) Box {
    mut other = Box.new()
    other.v = b.v
    other
}

fun main() void {
    match Box<Int>(5).make().v {
        case Int n: DebugIntern.print_int(n)
        case None: DebugIntern.print_str("none")
    }
}
```

```output
5
```

**A method whose header does not name its struct can use the type parameter if the call writes the type argument**

```metall
struct Box<T> {
    x T
}

fun Box.show() void {
    let x ?T = None()
    DebugIntern.print_int(1)
}

fun main() void {
    Box<Int>.show()
}
```

```output
1
```

**A `?T` of a generic function holds a value in one instance and nothing in the other**

```metall
fun first<T>(xs []T) ?T {
    if xs.len == 0 {
        return None()
    }
    xs[0]
}

fun main() void {
    match first([5, 6][..]) {
        case Int i: DebugIntern.print_int(i)
        case None: DebugIntern.print_str("none")
    }
    let empty []Str = []
    match first(empty) {
        case Str s: DebugIntern.print_str(s)
        case None: DebugIntern.print_str("none")
    }
}
```

```output
5
none
```

**A `match` on a `&?T` works if the `T` is a `&mut`**

The body knows the value only as a `T`. So it can read the `&mut` through the `&`.

```metall
fun or_other<T>(x &?T, other T) T {
    match x {
        case T &t: t.*
        case None: other
    }
}

fun main() void {
    mut a = 1
    mut b = 2
    let x ?&mut Int = &mut a
    or_other(&x, &mut b).* = 5
    DebugIntern.print_int(a)
    DebugIntern.print_int(b)
}
```

```output
5
2
```

## Value parameters

**A method can return a struct with the numbers of its receiver the other way round**

```metall
struct Matrix<rows Int, cols Int> { cells [rows][cols]Int }

fun Matrix.at(m &Matrix, r Int, c Int) Int { m.cells[r][c] }

fun Matrix.flip(m &Matrix) Matrix<cols, rows> {
    mut out = [cols of [rows of 0]]
    for r in 0..rows {
        for c in 0..cols {
            out[c][r] = m.cells[r][c]
        }
    }
    Matrix(out)
}

fun main() void {
    let m = Matrix([[1, 2, 3], [4, 5, 6]])
    DebugIntern.print_int(m.flip().at(2, 1))
}
```

```output
6
```

**A constant index panics if the array of the instance is too short**

```metall
fun at<n Int>(a [n]Int) Int {
    a[5]
}

fun main() void {
    DebugIntern.print_int(at([2 of 3]))
}
```

```panic
test.met:2:5: index out of bounds
```

## Shapes

**A function with a `HasEq` compares numbers and strings**

```metall fullprelude
fun count<T HasEq>(all []T, wanted T) Int {
    mut n = 0
    for x in all {
        if x.eq(wanted) {
            n += 1
        }
    }
    n
}

fun main() void {
    DebugIntern.print_int(count([1, 2, 1][..], 1))
    DebugIntern.print_int(count(["a", "b", "c"][..], "b"))
}
```

```output
2
1
```

**A function that changes a `&mut T` changes the same variable if `T` is a `Foo` and if it is a `&mut Foo`**

```metall
shape Count {
    fun Count.up(c &mut Count) void
}

struct Foo {
    n Int
}

fun Foo.up(f &mut Foo) void {
    f.n += 1
}

fun twice<T Count>(t &mut T) void {
    t.up()
    t.up()
}

fun main() void {
    mut foo = Foo(0)
    twice(&mut foo)
    DebugIntern.print_int(foo.n)
    mut r = &mut foo
    twice(&mut r)
    DebugIntern.print_int(foo.n)
}
```

```output
2
4
```

**A method that uses one type parameter of its struct and one that uses both call the same function**

`Two.of_value` has only the type parameter `V`, and `Two.of_two` has `K` too.

```metall
shape HasA {
    fun HasA.a(h HasA) Int
}

shape HasB {
    fun HasB.b(h HasB) Int
}

struct Two<K HasA, V HasB> {
    k K
    v V
}

struct P {}

fun P.a(p P) Int {
    1
}

fun P.b(p P) Int {
    2
}

fun b_of<T HasB>(t T) Int {
    t.b()
}

fun Two.of_value(v V) Int {
    b_of(v)
}

fun Two.of_two(t Two) Int {
    b_of(t.v)
}

fun main() void {
    DebugIntern.print_int(Two<P, P>.of_value(P()))
    DebugIntern.print_int(Two(P(), P()).of_two())
}
```

```output
2
2
```

**A type that is declared in a function has its method called through a shape with a `pub` function**

```metall
shape Show {
    pub fun Show.show(s Show) Int
}

fun print<T Show>(t T) void {
    DebugIntern.print_int(t.show())
}

fun main() void {
    struct Cat {
        age Int
    }

    fun Cat.show(c Cat) Int {
        c.age
    }

    print(Cat(3))
}
```

```output
3
```

**A built-in function that only a shape asks for is called with the values of the instance**

```metall
use std.ffi

shape Shift {
    pub fun Shift.offset(s Shift, n Int) Shift
    pub fun Shift.is_null(s Shift) Bool
}

fun moves<T Shift>(p T) Bool {
    p.offset(1).is_null()
}

fun main() void {
    let n = 1
    let b U8 = 2
    DebugIntern.print_bool(moves(ffi.ref_ptr(&n)))
    DebugIntern.print_bool(moves(ffi.ref_ptr(&b)))
}
```

```output
false
false
```

## Associated types

**`enums.variants` and `enums.from_tag` find the variants of the enum that is passed on**

```metall
use std.enums

enum Color U8 = red = 3 | green = 7

fun count<E Enum>() Int {
    enums.variants.<E>().len
}

fun main() void {
    DebugIntern.print_int(count.<Color>())
    for tag in [U8(7), U8(4)] {
        match enums.from_tag.<Color>(tag) {
            case Color c: DebugIntern.print_str(c.debug_name)
            case None: DebugIntern.print_str("none")
        }
    }
}
```

```output
2
green
none
```

**An enum has the `eq` of the shape `Enum`, so it satisfies a shape that asks for an `eq`**

```metall
enum Color U8 = red | green

shape HasEq {
    pub fun HasEq.eq(e HasEq, other HasEq) Bool
}

fun same<T HasEq>(a T, b T) Bool {
    a.eq(b)
}

fun both<E Enum>(a E, b E) Bool {
    same(a, b)
}

fun main() void {
    DebugIntern.print_bool(Color.red.eq(Color.red))
    DebugIntern.print_bool(both(Color.red, Color.green))
}
```

```output
true
false
```

**`Slice.contains` works for a slice of numbers and for a slice of strings**

```metall fullprelude
fun main() void {
    DebugIntern.print_bool([1, 2, 3][..].contains([2, 3][..]))
    DebugIntern.print_bool(["a", "b"][..].contains(["c"][..]))
}
```

```output
true
false
```

## Values that cannot be copied

**Fields, payloads and the values of blocks arrive where they are moved**

```metall
nocopy struct Conn {
    fd Int
}

struct Pair {
    left Conn
    right Conn
}

union Outcome<T, E> = T | E

fun close(c Conn) void {
    DebugIntern.print_int(c.fd)
}

fun is_large(c &Conn) Bool {
    c.fd > 10
}

fun close_all(outcome Outcome<Pair, Int>) void {
    match outcome {
        case Pair p if is_large(&p.left):
            close(p.left)
            close(p.right)
        case Pair p: close(p.right)
        case Int code: DebugIntern.print_int(code)
    }
}

fun main() void {
    close_all(Pair(Conn(11), Conn(12)))
    close_all(Pair(Conn(1), Conn(2)))
    close_all(3)

    let a = Conn(4)
    let b = Conn(5)
    close(if is_large(&a) { a } else { b })

    let o = Option<Conn>(Conn(6))
    let c = try o else { return void }
    close({
        DebugIntern.print_int(0)
        c
    })
}
```

```output
11
12
2
3
5
0
6
```

**A pattern for a variant of an enum leaves the union behind a reference as it is**

```metall
nocopy struct Conn {
    fd Int
}

enum Color U8 = red | blue

union Slot = Conn | Color

fun f(s &Slot) Int {
    match s.* {
        case Conn or Color.red: 1
        case Color.blue: 2
    }
}

fun main() void {
    DebugIntern.print_int(f(&Slot(Color.red)))
    DebugIntern.print_int(f(&Slot(Conn(5))))
}
```

```output
1
1
```

**A name can still be used after a `match` on it that has a pattern for a variant of an enum**

```metall
nocopy struct Conn {
    fd Int
}

enum Color U8 = red | blue

union Slot = Conn | Color

fun close(s Slot) void {
    match s {
        case Conn c: DebugIntern.print_int(c.fd)
        case Color: DebugIntern.print_int(0)
    }
}

fun main() void {
    let s = Slot(Conn(5))
    let n = match s {
        case Conn or Color.red: 1
        case Color.blue: 2
    }
    DebugIntern.print_int(n)
    close(s)
}
```

```output
1
5
```

## The standard library

**`mem.replace` takes a value that cannot be copied out of a field and puts another one in**

A field cannot give its `Conn` away, because the field would have no value then. `mem.replace` leaves
a new one behind, so each `Conn` has one owner.

```metall fullprelude
use std.mem

nocopy struct Conn {
    fd Int
}

struct Client {
    conn Conn
}

fun main() void {
    mut client = Client(Conn(1))
    let old = mem.replace(&mut client.conn, Conn(2))
    DebugIntern.print_int(old.fd)
    DebugIntern.print_int(client.conn.fd)
}
```

```output
1
2
```

**`mem.replace` can be used as a value**

```metall fullprelude
use std.mem

fun main() void {
    let swap_in = mem.replace.<Int>
    mut n = 1
    DebugIntern.print_int(swap_in(&mut n, 2))
    DebugIntern.print_int(n)
}
```

```output
1
2
```

**`cpu.has` knows the features of the CPU when `main` starts**

Every machine that runs these tests has the instructions for AES. A wasm module cannot ask the CPU, so the
case is `!wasm`.

```metall !wasm
use std.cpu

fun main() void {
    DebugIntern.print_bool(cpu.has(cpu.Feature.aes))
}
```

```output
true
```

**`debug.location` returns the place where the program names it**

The first text is the place of the call. `f()` returns the place where `f` got its value, because the function
has no other place to know.

```metall
use std.debug

fun main() void {
    DebugIntern.print_str(debug.location())
    let f = debug.location
    DebugIntern.print_str(f())
}
```

```output
test.met:4:27
test.met:5:13
```

## The prelude

**`Rune.decode_utf8` reads a rune of two bytes**

```metall fullprelude
fun main() void {
    let decoded = Rune.decode_utf8("äb".as_bytes())
    match decoded.rune {
        case Rune r: DebugIntern.print_uint(r.to_u32().to_u64())
        case None: DebugIntern.print_str("none")
    }
    DebugIntern.print_int(decoded.len)
}
```

```output
228
2
```

**`Str.lpad` fills the left side with a rune of two bytes**

```metall fullprelude
fun main() void {
    let @a = Arena()
    DebugIntern.print_str("ab".lpad(4, @a, 'ä'))
}
```

```output
ääab
```

**`Str.lsplit` returns one part after the other and then `None`**

```metall fullprelude
fun main() void {
    mut parts = "a,b".lsplit(",")
    for true {
        match parts.next() {
            case Str part: DebugIntern.print_str(part)
            case None: break
        }
    }
}
```

```output
a
b
```

**`to_u8_clamped` stops at 255, `rotl` brings the highest bit back in at the bottom, and `abs` drops the sign**

```metall fullprelude
fun main() void {
    DebugIntern.print_int(300.to_u8_clamped().to_int())
    DebugIntern.print_int(U8(0b1000_0001).rotl(1).to_int())
    DebugIntern.print_int((-7).abs())
}
```

```output
255
3
7
```

**A `StrWriter` grows when a text does not fit**

The writer starts with 4 bytes, and the text needs 8.

```metall fullprelude
fun main() void {
    let @a = Arena()
    let sw = StrWriter.new(4, @a)
    sw.write("Tom is ")
    sw.write(3)
    DebugIntern.print_str(sw.as_str())
}
```

```output
Tom is 3
```

**A `?Point` is written with the `fmt` of `Point`**

```metall fullprelude
struct Point {
    x Int
    y Int
}

pub fun Point.fmt(p Point, sw &mut StrWriter) void {
    sw.write(p.x)
    sw.write("/")
    sw.write(p.y)
}

fun main() void {
    let @a = Arena()
    let sw = StrWriter.new(16, @a)
    let point ?Point = Point(1, 2)
    sw.write(point)
    DebugIntern.print_str(sw.as_str())
}
```

```output
1/2
```

**`fmt_ext` writes a number with a base, a width or a precision**

```metall fullprelude
fun main() void {
    let @a = Arena()
    let sw = StrWriter.new(16, @a)
    255.fmt_ext(sw, base = 16, width = 4, fill = '0')
    sw.write(" ")
    1.5.fmt_ext(sw, precision = 3)
    DebugIntern.print_str(sw.as_str())
}
```

```output
00ff 1.500
```
