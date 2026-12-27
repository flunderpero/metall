# E2E Tests

## Compile

**print str, multi-line, and continuation**

```metall
fun main() void {
    DebugIntern.print_str("hello")
    let m = m"
        line one
            line two
        line three
        "
    DebugIntern.print_str(m)
    let c = "joined \
        text"
    DebugIntern.print_str(c)
}
```

```output
hello
line one
    line two
line three
joined text
```

**int literal**

```metall
fun main() void { DebugIntern.print_int(123) }
```

```output
123
```

**str var**

```metall
fun main() void { let x = "hello" DebugIntern.print_str(x) }
```

```output
hello
```

**int var**

```metall
fun main() void { let x = 123 DebugIntern.print_int(x) }
```

```output
123
```

**float arithmetic, conversions, and printing**

```metall
fun main() void {
    let a = 3.14
    let b = 2.0
    DebugIntern.print_float(a + b)
    DebugIntern.print_float(a - b)
    DebugIntern.print_float(a * b)
    DebugIntern.print_float(b / b)
    DebugIntern.print_float(-2.5)
    let c F32 = 1.5
    DebugIntern.print_f32(c)
    DebugIntern.print_f32(c + c)
    DebugIntern.print_float(c.to_float())
    DebugIntern.print_int(a.to_int_clamped())
    DebugIntern.print_float(7.to_float())
    DebugIntern.print_f32(3.to_f32())
    DebugIntern.print_bool(a == 3.14)
    DebugIntern.print_bool(a < b)
    mut sum = 0.0
    sum += 1.5
    sum += 2.0
    DebugIntern.print_float(sum)
    DebugIntern.print_float(1e15)
    let n = 0.0 / 0.0
    DebugIntern.print_bool(n != n)
    DebugIntern.print_bool(n == n)
    DebugIntern.print_int(1e30.to_int_clamped())
    DebugIntern.print_int(n.to_int_clamped())
    let inf = 1.0 / 0.0
    DebugIntern.print_bool(n.is_nan())
    DebugIntern.print_bool(inf.is_inf())
    DebugIntern.print_bool(inf.is_nan())
    DebugIntern.print_bool(3.14.is_inf())
    DebugIntern.print_bool(inf.to_f32().is_inf())
}
```

```output
5.14
1.14
6.28
1
-2.5
1.5
3
1.5
3
7
3
true
false
3.5
1e+15
true
false
9223372036854775807
0
true
true
false
false
true
```

**bytes literal, multi-line, and continuation**

```metall
fun main() void {
    let x = b"ab\n\xFF"
    DebugIntern.print_int(x.len)
    DebugIntern.print_uint(x[0].to_u64())
    DebugIntern.print_uint(x[1].to_u64())
    DebugIntern.print_uint(x[2].to_u64())
    DebugIntern.print_uint(x[3].to_u64())
    let m = bm"
        AB
        "
    DebugIntern.print_int(m.len)
    DebugIntern.print_uint(m[0].to_u64())
    DebugIntern.print_uint(m[1].to_u64())
    let c = b"x\
        y"
    DebugIntern.print_int(c.len)
    DebugIntern.print_uint(c[0].to_u64())
    DebugIntern.print_uint(c[1].to_u64())
}
```

```output
4
97
98
10
255
2
65
66
2
120
121
```

**bool var**

```metall
fun main() void { let x = true DebugIntern.print_bool(x) }
```

```output
true
```

**mut var reassign**

```metall
fun main() void { mut x = 123 DebugIntern.print_int(x) x = 456 DebugIntern.print_int(x) }
```

```output
123
456
```

**compound assignment**

`x op= e` applies the operator and stores the result back into the same place.
Signed `/=` truncates toward zero, `%=` takes the sign of the left operand, and
`>>=` shifts arithmetically. The place is evaluated once, and before the
right-hand side: `arr[bump(&mut counter)] += 100` runs `bump` a single time
even though the element is both read and written, and `counter` ends at 1. The
same holds when the right-hand side is what moves the target, so
`xs[i] += bump(&mut i)` adds to the element `i` named when the statement
started, leaving the next one alone.

```metall
fun bump(c &mut Int) Int { c.* += 1 c.* }

fun main() void {
    mut x = 10
    x += 5
    x -= 3
    x *= 2
    x /= 4
    x %= 5
    DebugIntern.print_int(x)
    mut b = 0b1100
    b &= 0b1010
    b |= 0b0001
    b ^= 0b1111
    b <<= 1
    b >>= 2
    DebugIntern.print_int(b)
    mut arr = [0, 0, 0]
    mut counter = 0
    arr[bump(&mut counter)] += 100
    DebugIntern.print_int(counter)
    DebugIntern.print_int(arr[1])
    mut xs = [0, 0, 0]
    mut i = 0
    xs[i] += bump(&mut i)
    DebugIntern.print_int(xs[0])
    DebugIntern.print_int(xs[1])
    mut sd = -8
    sd /= 3
    DebugIntern.print_int(sd)
    mut sm = -7
    sm %= 3
    DebugIntern.print_int(sm)
    mut sr = -16
    sr >>= 1
    DebugIntern.print_int(sr)
    mut w U8 = 250
    w +%= 10
    DebugIntern.print_uint(w.to_u64())
    mut wd U8 = 4
    wd -%= 10
    DebugIntern.print_uint(wd.to_u64())
    mut wm I8 = 100
    wm *%= 3
    DebugIntern.print_int(wm.to_int())
}
```

```output
1
3
1
100
1
0
-2
-1
-8
4
250
44
```

**void is a value**

```metall
fun takes_void(v void) Int { 42 }
fun returns_void() void { void }
fun main() void {
    let x = void
    _ = x
    let y = returns_void()
    _ = y
    DebugIntern.print_int(takes_void(void))
    DebugIntern.print_int(takes_void(returns_void()))
    let z = if true { void } else { void }
    _ = z
    DebugIntern.print_str("ok")
}
```

```output
42
42
ok
```

**a closure built two generic calls deep and never called**

`invoke.<T>` captures its parameter `f` in `inner` and never calls `inner`, so
the function literal `main` passes in never runs and nothing is printed. The
captured `f` has the type `wrapper` handed to `invoke` as a type argument, two
generic calls away from where the literal was written.

```metall
fun invoke<T>(f fun() T) void {
    let inner = fun[f]() void { let _ = f() }
}

fun wrapper<T>(f fun() T) void { invoke(f) }

fun main() void { wrapper(fun() void { DebugIntern.print_int(42) }) }
```

```output
```

**fun returns int**

```metall
fun foo() Int { 123 } fun main() void { DebugIntern.print_int(foo()) }
```

```output
123
```

**fun returns str**

```metall
fun foo() Str { "hello" } fun main() void { DebugIntern.print_str(foo()) }
```

```output
hello
```

**fun returns bool**

```metall
fun foo() Bool { true } fun main() void { DebugIntern.print_bool(foo()) }
```

```output
true
```

**fun with int param**

```metall
fun foo(a Int) Int { a } fun main() void { DebugIntern.print_int(foo(123)) }
```

```output
123
```

**fun with str param**

```metall
fun foo(a Str) Str { a } fun main() void { let x = foo("hello") DebugIntern.print_str(x) }
```

```output
hello
```

**fun with bool param**

```metall
fun foo(a Bool) Bool { a } fun main() void { DebugIntern.print_bool(foo(true)) }
```

```output
true
```

**fun with return**

```metall
fun foo() Int { return 123 } fun main() void { DebugIntern.print_int(foo()) }
```

```output
123
```

**fun with return struct**

```metall
struct Foo { one Str }
fun foo() Foo { return Foo("hello") } 
fun main() void { DebugIntern.print_str(foo().one) }
```

```output
hello
```

**fun with multiple return**

```metall
fun foo(a Int) Int { 
    if a != 2 {
        _ = if a == 0 {
            return 100
        } else {
            "just some expr"
        }
        return 101
    }
    return a + 200
} 

fun main() void { 
    DebugIntern.print_int(foo(0)) 
    DebugIntern.print_int(foo(1)) 
    DebugIntern.print_int(foo(2)) 
}
```

```output
100
101
202
```

**overload function parameters**

```metall
fun foo(x Int) Int {
    let x = if x > 10 { x * 2 } else { x + 1}
    x
}

fun main() void {
    DebugIntern.print_int(foo(1))
    DebugIntern.print_int(foo(20))
}
```

```output
2
40
```

**return void in if**

```metall
fun foo(x Int) void {
    if x > 0 {
        return void
    }
    DebugIntern.print_int(x)
}
fun main() void { foo(1) foo(0) }
```

```output
0
```

**free flowing fun**

```metall
fun double(a Int) Int { a + a }

fun math(a Int, f fun(Int) Int) Int { f(a) }

fun main() void {
    DebugIntern.print_int(math(7, double))
    let local_math = math
    let local_double = double
    DebugIntern.print_int(local_math(9, double))
}
```

```output
14
18
```

**free flowing fun reassign**

```metall
fun double(a Int) Int { a + a }
fun triple(a Int) Int { a + a + a }

fun main() void {
    mut f = double
    DebugIntern.print_int(f(5))
    f = triple
    DebugIntern.print_int(f(5))
}
```

```output
10
15
```

**free flowing fun qualified call**

```metall
struct Foo { x Int }
fun Foo.get(self Foo) Int { self.x }

fun main() void {
    let f = Foo(42)
    DebugIntern.print_int(Foo.get(f))
    let g = Foo.get
    DebugIntern.print_int(g(f))
}
```

```output
42
42
```

**free flowing fun return**

```metall
fun double(a Int) Int { a + a }

fun get_double() fun(Int) Int { double }

fun main() void {
    let f = get_double()
    DebugIntern.print_int(f(5))
}
```

```output
10
```

**free flowing fun in struct field**

```metall
fun double(a Int) Int { a + a }

struct Foo { one fun(Int) Int }

fun main() void {
    let x = Foo(double)
    DebugIntern.print_int(x.one(5))
    let y = x.one
    DebugIntern.print_int(y(5))
}
```

```output
10
10
```

**free flowing fun higher order**

```metall
fun double(a Int) Int { a + a }
fun apply_twice(f fun(Int) Int, x Int) Int { f(f(x)) }
fun main() void {
    DebugIntern.print_int(apply_twice(double, 3))
}
```

```output
12
```

**free flowing fun recursive as value**

```metall
fun factorial(n Int) Int {
    if n == 0 { 1 } else { n * factorial(n - 1) }
}
fun apply(f fun(Int) Int, x Int) Int { f(x) }
fun main() void {
    DebugIntern.print_int(apply(factorial, 5))
}
```

```output
120
```

**free flowing fun builtin as value**

```metall
fun apply(f fun(Int, Int, Bool) void, x Int) void { f(x, 1, true) }
fun main() void {
    let f = DebugIntern.print_int
    f(42, 1, true)
    apply(DebugIntern.print_int, 99)
}
```

```output
42
99
```

**free flowing fun if branches**

```metall
fun double(a Int) Int { a + a }
fun triple(a Int) Int { a + a + a }
fun pick(use_double Bool) fun(Int) Int {
    if use_double { double } else { triple }
}
fun main() void {
    let f = pick(true)
    DebugIntern.print_int(f(5))
    let g = pick(false)
    DebugIntern.print_int(g(5))
}
```

```output
10
15
```

**nested fun**

```metall
fun foo() Int { 321 }
fun main() void {
    fun foo() Int { 
        fun foo() Int { 123 }
        foo()
    }
    DebugIntern.print_int(foo())
}
```

```output
123
```

**nested fun mutual recursion**

```metall
fun main() void {
    fun is_even(n Int) Bool {
        if n == 0 { true } else { is_odd(n - 1) }
    }
    fun is_odd(n Int) Bool {
        if n == 0 { false } else { is_even(n - 1) }
    }
    DebugIntern.print_bool(is_even(4))
    DebugIntern.print_bool(is_odd(4))
}
```

```output
true
false
```

**nested fun as value**

```metall
fun apply(f fun(Int) Int, x Int) Int { f(x) }
fun main() void {
    fun double(a Int) Int { a + a }
    DebugIntern.print_int(apply(double, 21))
}
```

```output
42
```

**nested struct**

```metall
struct Foo { x Int }
fun Foo.foo(self Foo) Int { self.x }

fun main() void {
    struct Foo { x Int y Str }
    fun Foo.bar(f Foo) Int { f.x + 1 }
    let f = Foo(42, "hello")
    DebugIntern.print_int(f.bar())
    DebugIntern.print_str(f.y)
}
```

```output
43
hello
```

**nested fun same name different scopes**

```metall
fun main() void {
    fun foo() Int {
        fun helper() Int { 10 }
        helper()
    }
    fun bar() Int {
        fun helper() Int { 20 }
        helper()
    }
    DebugIntern.print_int(foo() + bar())
}
```

```output
30
```

**block expression**

```metall
fun main() void { let x = { "hello" } DebugIntern.print_str(x) }
```

```output
hello
```

**var expr is void**

```metall
fun main() void { DebugIntern.print_str("hello") let x = 123 }
```

```output
hello
```

**assign expr is void**

```metall
fun main() void { DebugIntern.print_str("hello") mut x = 123 x = 321 }
```

```output
hello
```

**if true branch**

```metall
fun main() void { let x = if true { 123 } else { 321 } DebugIntern.print_int(x) }
```

```output
123
```

**if false branch**

```metall
fun main() void { let x = if false { 123 } else { 321 } DebugIntern.print_int(x) }
```

```output
321
```

**if assigns to mut var**

```metall
fun main() void { mut x = 1 if true { x = 123 } else { x = 321 } DebugIntern.print_int(x) }
```

```output
123
```

**nested if**

```metall
fun main() void {
    let x = if true {
        if false { 1 } else { 123 }
    } else {
        2
    }
    DebugIntern.print_int(x)
}
```

```output
123
```

**branches unify mutable and immutable slices**

A branch that yields `[]U8` in one arm and `[]mut U8` in the other has type
`[]U8`, since a mutable slice is usable wherever an immutable one is. `if`,
`when` and `match` join their arms the same way, and the two slices have
different lengths so taking the wrong arm shows up in the printed length.

```metall
fun main() void {
    let @a = Arena()
    let i = b"abc"

    let a = if true { i } else { @a.slice.<U8>(2, 7) }
    DebugIntern.print_int(a.len)
    let b = if false { @a.slice.<U8>(2, 7) } else { i }
    DebugIntern.print_int(b.len)

    let c = when {
        case false: @a.slice.<U8>(2, 7)
        else: i
    }
    DebugIntern.print_int(c.len)

    union Foo = Int | Bool
    let u = Foo(true)
    let d = match u {
        case Int: i
        case Bool: @a.slice.<U8>(2, 7)
    }
    DebugIntern.print_int(d.len)
    DebugIntern.print_int(d[0].to_int())
}
```

```output
3
3
3
2
7
```

**an if with a diverging branch yields the other branch's value**

`return`, `panic`, `break`, `continue` and a call to a function returning
`never` have type `never`, so an `if` with one of them in a branch has the type
and the value of the other branch. Each function binds `x` from such an `if`,
and control reaches the binding only when the diverging branch is not taken.

```metall
fun fail() never {
    panic("unreached")
}
fun via_return(ok Bool) Int {
    let x = if ok { 42 } else { return -1 }
    x
}
fun via_panic(ok Bool) Int {
    let x = if ok { 7 } else { panic("unreached") }
    x
}
fun via_call(ok Bool) Int {
    let x = if ok { 5 } else { fail() }
    x
}
fun via_fun_value(ok Bool, f fun() never) Int {
    let x = if ok { 6 } else { f() }
    x
}
fun via_break() Int {
    mut total = 0
    mut i = 0
    for {
        let x = if i >= 3 { break } else { i }
        total = total + x
        i = i + 1
    }
    total
}
fun via_continue() Int {
    mut total = 0
    mut i = 0
    for {
        i = i + 1
        if i > 4 { break }
        let x = if i == 2 { continue } else { i }
        total = total + x
    }
    total
}
fun main() void {
    DebugIntern.print_int(via_return(true))
    DebugIntern.print_int(via_return(false))
    DebugIntern.print_int(via_panic(true))
    DebugIntern.print_int(via_call(true))
    DebugIntern.print_int(via_fun_value(true, fail))
    DebugIntern.print_int(via_break())
    DebugIntern.print_int(via_continue())
}
```

```output
42
-1
7
5
6
3
8
```

**when branch chain**

```metall
fun main() void {
    let a = false
    let b = true
    let x = when {
        case a: 1
        case b: 2
        else: 3
    }
    DebugIntern.print_int(x)
}
```

```output
2
```

**ref deref**

```metall
fun main() void { mut x = 123 mut y = &mut x DebugIntern.print_int(y.*) y.* = 321 DebugIntern.print_int(x) }
```

```output
123
321
```

**nested ref deref**

```metall
fun main() void { 
    mut x = 123 
    mut y = &mut x
    mut z = &mut y
    DebugIntern.print_int(y.*)
    y.* = 321 
    DebugIntern.print_int(x)
    z.*.* = 111
    DebugIntern.print_int(x)
}
```

```output
123
321
111
```

**deref assign through &mut param**

```metall
fun foo(a &mut Int) void { 
    DebugIntern.print_int(a.*)
    a.* = 321 
}
fun main() void { 
    mut x = 123 
    foo(&mut x)
    DebugIntern.print_int(x)
}
```

```output
123
321
```

**struct field read and write**

```metall
struct Foo {
    one Str
    two Int
}

fun main() void {
    mut x = Foo("hello", 123)
    DebugIntern.print_str(x.one)
    DebugIntern.print_int(x.two)

    x.one = "bye"
    x.two = 456
    DebugIntern.print_str(x.one)
    DebugIntern.print_int(x.two)
}
```

```output
hello
123
bye
456
```

**struct as value param**

```metall
struct Foo {
    one Str
}

fun foo(a Foo) void {
    DebugIntern.print_str(a.one)
}

fun main() void {
    let x = Foo("hello")
    foo(x)
}
```

```output
hello
```

**struct &ref and &mut ref params**

```metall
struct Foo {
    one Str
}

fun foo(a &Foo) void {
    DebugIntern.print_str(a.one)
}

fun bar(a &mut Foo, b Str) void {
    a.one = b
}

fun main() void {
    mut x = Foo("hello")
    foo(&x)

    bar(&mut x, "bye")
    foo(&x)
}
```

```output
hello
bye
```

**&mut of a temporary aggregate copies it**

`&mut { b }` points at a fresh mutable copy of the aggregate, never at `b`
itself. `bump` writes 99 through that reference and returns it, and `b` still
reads 1 afterwards.

```metall
struct Box {
    v Int
}

fun bump(b &mut Box) Int {
    b.v = 99
    b.v
}

fun main() void {
    let b = Box(1)
    DebugIntern.print_int(bump(&mut { b }))
    DebugIntern.print_int(b.v)
}
```

```output
99
1
```

**fun returns struct**

```metall
struct Foo {
    one Str
}

fun foo() Foo {
    Foo("hello")
}

fun main() void {
    let x = foo()
    DebugIntern.print_str(x.one)
}
```

```output
hello
```

**nested struct field access**

```metall
struct Foo {
    one Str
}

struct Bar {
    one Foo
    two Foo
}

fun main() void {
    mut x = Bar(Foo("hello"), Foo("world"))
    DebugIntern.print_str(x.one.one)
    DebugIntern.print_str(x.two.one)
    x.two.one = "bye"
    DebugIntern.print_str(x.two.one)
}
```

```output
hello
world
bye
```

**struct value copy**

```metall
struct Foo {
    one Str
}

fun main() void {
    mut x = Foo("hello")
    mut y = x
    y.one = "world"
    DebugIntern.print_str(x.one)
    DebugIntern.print_str(y.one)
}
```

```output
hello
world
```

**nested struct value copy**

```metall
struct Foo {
    one Str
}

struct Bar {
    one Foo
}

fun main() void {
    mut x = Bar(Foo("hello"))
    mut y = Foo("world")
    x.one = y
    y.one = "bye"
    DebugIntern.print_str(x.one.one)
    DebugIntern.print_str(y.one)
}
```

```output
world
bye
```

**struct with &ref field**

```metall
struct Wrapper {
    one Int
    two &Int
}

fun main() void {
    mut x = 42
    let y = Wrapper(1, &x)
    DebugIntern.print_int(y.one)
    DebugIntern.print_int(y.two.*)
    x = 99
    DebugIntern.print_int(y.two.*)
}
```

```output
1
42
99
```

**struct ref alias sees mutation**

```metall
struct Foo {
    one Str
}

fun main() void {
    mut x = Foo("hello")
    let y = &x
    let z = y
    x.one = "world"
    DebugIntern.print_str(z.one)
}
```

```output
world
```

**struct in if else**

```metall
struct Foo {
    one Str
}

fun main() void {
    let x = if true { Foo("hello") } else { Foo("world") }
    DebugIntern.print_str(x.one)
    mut y = if false { Foo("hello") } else { Foo("world") }
    DebugIntern.print_str(y.one)
    y.one = "bye"
    DebugIntern.print_str(y.one)
}
```

```output
hello
world
bye
```

**struct reassign from if else**

```metall
struct Foo {
    one Str
}

fun main() void {
    mut x = Foo("hello")
    DebugIntern.print_str(x.one)
    x = if true { Foo("world") } else { Foo("bye") }
    DebugIntern.print_str(x.one)
}
```

```output
hello
world
```

**struct from block as arg**

```metall
struct Foo {
    one Str
}

fun foo(a Foo) void {
    DebugIntern.print_str(a.one)
}

fun main() void {
    foo({ Foo("hello") })
}
```

```output
hello
```

**generic struct**

```metall
struct Pair<T> {
    first T
    second T
}

fun main() void {
    let p = Pair<Int>(10, 20)
    DebugIntern.print_int(p.first)
    DebugIntern.print_int(p.second)
}
```

```output
10
20
```

**generic fun**

```metall
struct Box<T> { value T }
fun id<T>(x T) T { x }

fun main() void {
    DebugIntern.print_int(id.<Int>(42))
    DebugIntern.print_str(id.<Str>("hello"))
    let b = id.<Box<Int>>(Box<Int>(99))
    DebugIntern.print_int(b.value)
}
```

```output
42
hello
99
```

**generic fun as value**

```metall
fun id<T>(x T) T { x }

fun main() void {
    let f = id.<Int>
    DebugIntern.print_int(f(42))
    let g = id.<Str>
    DebugIntern.print_str(g("hello"))
}
```

```output
42
hello
```

**method on generic struct**

```metall
struct Foo<T> { one T }
fun Foo.bar(f Foo, a T, b Bool) T { if b { return f.one } a }

fun main() void {
    let x = Foo<Int>(42)
    DebugIntern.print_int(x.bar(99, true))
    DebugIntern.print_int(x.bar(99, false))
}
```

```output
42
99
```

**generic method**

```metall
struct Foo { value Int }
fun Foo.get<T>(f Foo, x T) T { x }

fun main() void {
    let f = Foo(42)
    DebugIntern.print_int(f.get.<Int>(1))
    DebugIntern.print_str(f.get.<Str>("hello"))
}
```

```output
1
hello
```

**generic method with extra type param on generic struct**

```metall
struct Foo<T> { one T }
fun Foo.bar<U>(f Foo, a U) U { a }

fun main() void {
    let x = Foo<Int>(42)
    DebugIntern.print_str(x.bar.<Str>("hello"))
    DebugIntern.print_int(x.bar.<Int>(99))
}
```

```output
hello
99
```

**method on generic struct accesses field**

```metall
struct Pair<A, B> { first A second B }
fun Pair.get_first(p Pair) A { p.first }
fun Pair.get_second(p Pair) B { p.second }

fun main() void {
    let p = Pair<Int, Str>(42, "hello")
    DebugIntern.print_int(p.get_first())
    DebugIntern.print_str(p.get_second())
}
```

```output
42
hello
```

**method on multi-param generic struct with extra type param**

```metall
struct Pair<A, B> { first A second B }
fun Pair.swap(p Pair) Pair<B, A> { Pair<B, A>(p.second, p.first) }
fun Pair.map_first<C>(p Pair, f fun(A) C) Pair<C, B> { Pair<C, B>(f(p.first), p.second) }

fun to_str(x Int) Str { "mapped" }

fun main() void {
    let p = Pair<Int, Str>(42, "hello")
    let s = p.swap()
    DebugIntern.print_str(s.first)
    DebugIntern.print_int(s.second)
    let m = p.map_first.<Str>(to_str)
    DebugIntern.print_str(m.first)
    DebugIntern.print_str(m.second)
}
```

```output
hello
42
mapped
hello
```

**generic method chain**

```metall
struct Wrap<T> { inner T }
fun Wrap.unwrap(w Wrap) T { w.inner }

fun main() void {
    let w = Wrap<Wrap<Int>>(Wrap<Int>(99))
    let inner = w.unwrap()
    DebugIntern.print_int(inner.unwrap())
}
```

```output
99
```

**generic struct method calls generic fun**

```metall
struct Box<T> { value T }
fun id<T>(x T) T { x }
fun Box.get_id(b Box) T { id.<T>(b.value) }

fun main() void {
    let b = Box<Int>(7)
    DebugIntern.print_int(b.get_id())
}
```

```output
7
```

**generic shadowing**

```metall
struct Box<T> { value T }
fun id<T>(x T) T { x }

fun main() void {
    DebugIntern.print_int(id.<Int>(1))
    DebugIntern.print_int(Box<Int>(2).value)
    {
        struct Box<T> { value T value2 T }
        fun id<T>(x T) T { x }
        DebugIntern.print_int(id.<Int>(3))
        DebugIntern.print_int(Box<Int>(4, 5).value2)
    }
}
```

```output
1
2
3
5
```

**generic struct method called from generic fun**

```metall
struct Box<V> {
    items []V
}

fun Box.len(b &Box) Int {
    b.items.len
}

fun wrap<V>(@a Arena, v V) Int {
    let items = @a.slice.<V>(2, v)
    let b = @a.new.<Box<V>>(Box<V>(items))
    b.len()
}

fun main() void {
    let @a = Arena()
    DebugIntern.print_int(wrap.<Str>(@a, "x"))
}
```

```output
2
```

**forward declared fun**

```metall
fun main() void {
    DebugIntern.print_int(foo())
}

fun foo() Int {
    123
}
```

```output
123
```

**heap alloc with arena**

```metall
struct Foo {
    one Str
}

fun foo(@a Arena) &Foo {
    @a.new.<Foo>(Foo("hello"))
}

fun main() void {
    let @a = Arena()
    let x = @a.new.<Foo>(Foo("x"))
    let y = @a.new.<Foo>(Foo("y"))
    {
        let @b = Arena()
        let z = @b.new.<Foo>(Foo("z"))
        DebugIntern.print_str(z.one)
    }
    DebugIntern.print_str(y.one)
    DebugIntern.print_str(x.one)
    let w = foo(@a)
    DebugIntern.print_str(w.one)
}
```

```output
z
y
x
hello
```

**allocator aliasing**

```metall
struct Holder {
    @a Arena
}

fun alloc_from_field(h &Holder, v Int) &mut Int {
    let @b = h.@a
    @b.new.<Int>(v)
}

fun alloc_from_param(@a Arena, v Int) &mut Int {
    let @b = @a
    @b.new.<Int>(v)
}

fun main() void {
    let @owned = Arena()
    let h = Holder(@owned)
    let x = alloc_from_field(&h, 11)
    let y = alloc_from_param(@owned, 22)
    DebugIntern.print_int(x.*)
    DebugIntern.print_int(y.*)
}
```

```output
11
22
```

**allocator unwrapped from option and result**

`try` on a `?Arena` or an `!Arena` binds the arena it holds, so `@x.new.<Int>(v)`
allocates from that arena and not from a copy of it. `a` and `b` are read after
both functions have returned, which works only because the storage belongs to
`@owned`.

```metall
fun via_option(@maybe ?Arena, v Int) &mut Int {
    let @x = try @maybe else { panic("none") }
    @x.new.<Int>(v)
}

fun via_result(@maybe !Arena, v Int) &mut Int {
    let @x = try @maybe else { panic("err") }
    @x.new.<Int>(v)
}

fun main() void {
    let @owned = Arena()
    let a = via_option(@owned, 33)
    let b = via_result(@owned, 44)
    DebugIntern.print_int(a.*)
    DebugIntern.print_int(b.*)
}
```

```output
33
44
```

```error:self-host
test.met:1:24: an arena cannot be a type argument
    fun via_option(@maybe ?Arena, v Int) &mut Int {
                           ^^^^^
        let @x = try @maybe else { panic("none") }
```

**int array**

```metall
fun main() void {
    let x = [1, 2, 3]
    DebugIntern.print_int(x[2])
    DebugIntern.print_int(x[1])
    DebugIntern.print_int(x[0])
}
```

```output
3
2
1
```

**array index with variable**

```metall
fun main() void {
    mut x = [10, 20, 30]
    let i = 1
    DebugIntern.print_int(x[i])
    x[i] = 99
    DebugIntern.print_int(x[i])
}
```

```output
20
99
```

**struct array**

```metall
struct Foo {
    one Str
}

fun main() void {
    let x = [
        Foo("x"),
        Foo("y"),
        Foo("z"),
    ]
    DebugIntern.print_str(x[2].one)
    DebugIntern.print_str(x[1].one)
    DebugIntern.print_str(x[0].one)
}
```

```output
z
y
x
```

**nested array**

```metall
fun main() void {
    let x = [
        [1, 2],
        [3, 4],
        [5, 6],
    ]
    let y = x[0]
    DebugIntern.print_int(y[1])
    let z = x[1]
    DebugIntern.print_int(z[0])
    let w = x[2]
    DebugIntern.print_int(w[1])
}
```

```output
2
3
6
```

**array in struct**

```metall
struct Foo {
    one [3]Int
}

fun main() void {
    let x = Foo([1, 2, 3])
    DebugIntern.print_int(x.one[1])
}
```

```output
2
```

**array with refs**

```metall
struct Foo {
     one Str
}

fun main() void {
    let x = Foo("x")
    let y = Foo("y")
    let z = [x, y]
    DebugIntern.print_str(z[1].one)
    DebugIntern.print_str(z[0].one)

    let w = 1
    let v = 2
    let u = [&w, &v]
    DebugIntern.print_int(u[1].*)
    DebugIntern.print_int(u[0].*)
}
```

```output
y
x
2
1
```

**array index write**

```metall
fun main() void {
    mut x = [1, 2, 3]
    DebugIntern.print_int(x[1])
    x[1] = 4
    DebugIntern.print_int(x[1])
}
```

```output
2
4
```

**array struct index write**

```metall
struct Foo { one Str }

fun main() void {
    mut x = [Foo("x"), Foo("y")]
    DebugIntern.print_str(x[0].one)
    x[0] = Foo("z")
    DebugIntern.print_str(x[0].one)
}
```

```output
x
z
```

**array of refs index write**

```metall
struct Foo { one Str }

fun main() void {
    let x = Foo("x")
    let y = Foo("y")
    let z = Foo("z")
    mut w = [&x, &y]
    DebugIntern.print_str(w[0].one)
    w[0] = &z
    DebugIntern.print_str(w[0].one)
}
```

```output
x
z
```

**heap alloc slice**

```metall
fun main() void {
    let @a = Arena()
    let x = @a.slice.<Int>(5, 0)
    x[1] = 1
    x[2] = 2

    DebugIntern.print_int(x[0])
    DebugIntern.print_int(x[1])
    DebugIntern.print_int(x[2])
}
```

```output
0
1
2
```

**heap alloc struct is ref aliased**

```metall
struct Foo {
    one Str
}

fun main() void {
    let @a = Arena()
    mut x = @a.new.<Foo>(Foo("hello"))
    mut y = x
    y.one = "world"
    DebugIntern.print_str(x.one)
    DebugIntern.print_str(y.one)
}
```

```output
world
world
```

**heap alloc slice is aliased**

```metall
fun main() void {
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(3)
    x[0] = 42
    let y = x
    y[0] = 99
    DebugIntern.print_int(x[0])
    DebugIntern.print_int(y[0])
}
```

```output
99
99
```

**heap alloc immutable struct read**

```metall
struct Foo {
    one Str
}

fun main() void {
    let @a = Arena()
    let x = @a.new.<Foo>(Foo("hello"))
    DebugIntern.print_str(x.one)
}
```

```output
hello
```

**heap alloc mut struct as param**

```metall
struct Foo {
    one Str
}

fun set(a &mut Foo, b Str) void {
    a.one = b
}

fun main() void {
    let @a = Arena()
    let x = @a.new.<Foo>(Foo("hello"))
    set(x, "world")
    DebugIntern.print_str(x.one)
}
```

```output
world
```

**heap alloc slice read**

```metall
fun main() void {
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(3)
    x[0] = 42
    DebugIntern.print_int(x[0])
}
```

```output
42
```

**slice copy aliases underlying data**

```metall
fun main() void {
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(3)
    x[0] = 42
    let y = x
    y[0] = 99
    DebugIntern.print_int(x[0])
    DebugIntern.print_int(y[0])
}
```

```output
99
99
```

**make slice**

```metall
fun main() void {
    let @a = Arena()
    let size = 3
    let x = unsafe @a.slice_uninit.<Int>(size)
    x[0] = 10
    x[1] = 20
    x[2] = 30

    DebugIntern.print_int(x[0])
    DebugIntern.print_int(x[1])
    DebugIntern.print_int(x[2])
    DebugIntern.print_int(x.len)
}
```

```output
10
20
30
3
```

**slice index with variable**

```metall
fun main() void {
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(3)
    x[0] = 10
    x[1] = 20
    x[2] = 30
    let i = 2
    DebugIntern.print_int(x[i])
    x[i] = 99
    DebugIntern.print_int(x[i])
}
```

```output
30
99
```

**make slice with default value**

```metall
fun main() void {
    let @a = Arena()
    let x = @a.slice.<Int>(100, 77)
    DebugIntern.print_int(x[0])
    DebugIntern.print_int(x[50])
    DebugIntern.print_int(x[99])
}
```

```output
77
77
77
```

**make slice with default value 2**

```metall
fun main() void {
    let @a = Arena()
    let x = @a.slice.<Int>(100, 77)
    DebugIntern.print_int(x[0])
    DebugIntern.print_int(x[50])
    DebugIntern.print_int(x[99])
}
```

```output
77
77
77
```

**make float slice with default value**

```metall
fun main() void {
    let @a = Arena()
    let xs = @a.slice.<Float>(3, 1.5)
    let ys = @a.slice.<F32>(2, 2.5)
    DebugIntern.print_float(xs[2])
    DebugIntern.print_f32(ys[1])
}
```

```output
1.5
2.5
```

**an array literal of constants outlives the function it appears in**

`lut` returns a slice into `[10, 20, 30]` and the caller still reads it, because
an array literal whose elements are all constants is not a local. A `nocopy`
element type changes nothing: `[Handle(7), Handle(9)]` is the same kind of
literal, read by field and by reference without copying. `[x, x]` depends on a
runtime value and is an ordinary local.

```metall
fun lut() []Int { [10, 20, 30][..] }
nocopy struct Handle { fd Int }
fun main() void {
    let s = lut()
    DebugIntern.print_int(s[0])
    DebugIntern.print_int(s[2])
    let arr = [Handle(7), Handle(9)]
    DebugIntern.print_int(arr[0].fd)
    let r = &arr[1]
    DebugIntern.print_int(r.fd)
    let x = 4
    let local = [x, x]
    DebugIntern.print_int(local[1])
}
```

```output
10
30
7
9
4
```

**make uninit then write**

```metall
fun main() void {
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(100)
    x[99] = 42
    DebugIntern.print_int(x[99])
}
```

```output
42
```

**make uninit slice then write**

```metall
fun main() void {
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(100)
    x[99] = 42
    DebugIntern.print_int(x[99])
}
```

```output
42
```

**make struct slice with default value 1**

```metall
struct Foo {
    one Int
    two Str
}

fun main() void {
    let @a = Arena()
    let x = @a.slice.<Foo>(100, Foo(42, "hello"))
    DebugIntern.print_int(x[0].one)
    DebugIntern.print_str(x[0].two)
    DebugIntern.print_int(x[50].one)
    DebugIntern.print_str(x[50].two)
    DebugIntern.print_int(x[99].one)
    DebugIntern.print_str(x[99].two)
}
```

```output
42
hello
42
hello
42
hello
```

**make struct slice with default value 2**

```metall
struct Foo {
    one Int
    two Str
}

fun main() void {
    let @a = Arena()
    let x = @a.slice.<Foo>(100, Foo(42, "hello"))
    DebugIntern.print_int(x[0].one)
    DebugIntern.print_str(x[0].two)
    DebugIntern.print_int(x[50].one)
    DebugIntern.print_str(x[50].two)
    DebugIntern.print_int(x[99].one)
    DebugIntern.print_str(x[99].two)
}
```

```output
42
hello
42
hello
42
hello
```

**make ref slice with default value 1**

```metall
struct Foo {
    one Int
    two Str
}

fun main() void {
    let @a = Arena()
    let def = @a.new.<Foo>(Foo(42, "hello"))
    let x = @a.slice.<&mut Foo>(3, def)
    DebugIntern.print_int(x[0].one)
    DebugIntern.print_int(x[2].one)
    x[0].one = 99
    DebugIntern.print_int(x[1].one)
    DebugIntern.print_int(x[2].one)
}
```

```output
42
42
99
99
```

**make ref slice with default value 2**

```metall
struct Foo {
    one Int
    two Str
}

fun main() void {
    let @a = Arena()
    let def = @a.new.<Foo>(Foo(42, "hello"))
    let x = @a.slice.<&mut Foo>(3, def)
    DebugIntern.print_int(x[0].one)
    DebugIntern.print_int(x[2].one)
    x[0].one = 99
    DebugIntern.print_int(x[1].one)
    DebugIntern.print_int(x[2].one)
}
```

```output
42
42
99
99
```

**allocate multidimensional slice**

```metall
fun main() void {
    let @a = Arena()
    let m = @a.slice.<[]Int>(2, [])
    m[0] = @a.slice.<Int>(3, 10)
    m[1] = @a.slice.<Int>(3, 40)
    DebugIntern.print_int(m[0][1])
    DebugIntern.print_int(m[1][2])
}
```

```output
10
40
```

**make multidimensional slice**

```metall
fun main() void {
    let @a = Arena()
    let m = @a.slice.<[]Int>(2, [])
    m[0] = @a.slice.<Int>(3, 20)
    m[1] = @a.slice.<Int>(3, 60)
    DebugIntern.print_int(m[0][1])
    DebugIntern.print_int(m[1][2])
}
```

```output
20
60
```

**assigning `[]` empties a slice**

```metall
fun main() void {
    let @a = Arena()
    mut x = @a.slice.<Int>(3, 42)
    DebugIntern.print_int(x[1])
    x = []
    DebugIntern.print_int(x.len)
}
```

```output
42
0
```

**update array element in place**

```metall
fun main() void {
    struct Foo { one Int }
    mut a = [Foo(1)]
    a[0].one = 42
    DebugIntern.print_int(a[0].one)
}
```

```output
42
```

**update slice element in place**

```metall
fun main() void {
    let @a = Arena()
    struct Foo { one Int }
    let a = unsafe @a.slice_uninit.<Foo>(1)
    a[0] = Foo(1)
    a[0].one = 42
    DebugIntern.print_int(a[0].one)
}
```

```output
42
```

**ref to array element**

```metall
fun main() void {
    struct Foo { one Int }
    mut a = [Foo(1)]
    mut b = &mut a[0]
    b.one = 42
    DebugIntern.print_int(a[0].one)
}
```

```output
42
```

**ref to slice element**

```metall
fun main() void {
    let @a = Arena()
    struct Foo { one Int }
    let a = unsafe @a.slice_uninit.<Foo>(1)
    a[0] = Foo(1)
    let b = &mut a[0]
    b.one = 42
    DebugIntern.print_int(a[0].one)
}
```

```output
42
```

**arena alloc struct with alignment padding**

```metall
struct Padded { flag Bool value Int }

fun main() void {
    let @a = Arena()
    let p = @a.new.<Padded>(Padded(true, 42))
    DebugIntern.print_bool(p.flag)
    DebugIntern.print_int(p.value)
    let s = @a.slice.<Padded>(3, Padded(false, 99))
    DebugIntern.print_bool(s[0].flag)
    DebugIntern.print_int(s[0].value)
    DebugIntern.print_bool(s[2].flag)
    DebugIntern.print_int(s[2].value)
}
```

```output
true
42
false
99
false
99
```


**arena grow with padded struct**

```metall
struct Padded { flag Bool value Int }

fun main() void {
    let @a = Arena()
    let s = @a.slice.<Padded>(2, Padded(true, 10))
    DebugIntern.print_bool(s[0].flag)
    DebugIntern.print_int(s[0].value)
    DebugIntern.print_bool(s[1].flag)
    DebugIntern.print_int(s[1].value)
    let s2 = @a.grow.<Padded>(s, 4, Padded(false, 99))
    DebugIntern.print_bool(s2[0].flag)
    DebugIntern.print_int(s2[0].value)
    DebugIntern.print_bool(s2[1].flag)
    DebugIntern.print_int(s2[1].value)
    DebugIntern.print_bool(s2[2].flag)
    DebugIntern.print_int(s2[2].value)
    DebugIntern.print_bool(s2[3].flag)
    DebugIntern.print_int(s2[3].value)
    DebugIntern.print_int(s2.len)
}
```

```output
true
10
true
10
true
10
true
10
false
99
false
99
4
```

**arena grow and grow_uninit with an empty struct**

`Empty` has no size, so the slice has 0 bytes before and after it grows. Only its
length changes.

```metall
struct Empty {}

fun main() void {
    let @a = Arena()
    let s = @a.slice.<Empty>(1, Empty())
    let grown = @a.grow.<Empty>(s, 3, Empty())
    DebugIntern.print_int(grown.len)
    let uninit = unsafe @a.grow_uninit.<Empty>(grown, 5)
    DebugIntern.print_int(uninit.len)
}
```

```output
3
5
```

**arena slice panics when the size in bytes overflows**

2^61 elements of 8 bytes are 2^64 bytes, which wraps to 0. Without the panic the
slice has a length of 2^61 and no memory, and a write to it lands in other
allocations.

```metall
fun main() void {
    let @a = Arena()
    _ = @a.slice.<Int>(0x2000000000000000, 0)
}
```

```panic
test.met:3:9: slice length out of range
```

**arena slice panics when the length is negative**

The size of -2^61 elements wraps to 0 as well.

```metall
fun main() void {
    let @a = Arena()
    _ = @a.slice.<Int>(-0x2000000000000000, 0)
}
```

```panic
test.met:3:9: slice length out of range
```

**arena grow panics when the size in bytes overflows**

The size of 2^61 + 5 elements wraps to 40 bytes. That is more than the 32 bytes of
`s`, so it looks like a slice that grows by one element.

```metall
fun main() void {
    let @a = Arena()
    let s = @a.slice.<Int>(4, 5)
    _ = @a.grow.<Int>(s, 0x2000000000000005, 7)
}
```

```panic
test.met:4:9: slice length out of range
```

**arena grow_uninit with padded struct**

```metall
struct Padded { flag Bool value Int }

fun main() void {
    let @a = Arena()
    let s = @a.slice.<Padded>(2, Padded(true, 42))
    let s2 = unsafe @a.grow_uninit.<Padded>(s, 4)
    s2[2] = Padded(false, 77)
    s2[3] = Padded(false, 88)
    DebugIntern.print_bool(s2[0].flag)
    DebugIntern.print_int(s2[0].value)
    DebugIntern.print_bool(s2[1].flag)
    DebugIntern.print_int(s2[1].value)
    DebugIntern.print_bool(s2[2].flag)
    DebugIntern.print_int(s2[2].value)
    DebugIntern.print_bool(s2[3].flag)
    DebugIntern.print_int(s2[3].value)
    DebugIntern.print_int(s2.len)
}
```

```output
true
42
true
42
false
77
false
88
4
```

**memory of a sub-arena stays readable after the block that named it**

`@sub` outgrows its first page in the loop. `first` and `last` are read after
the block that named `@sub` has ended. `deep` lies in a sub-arena of a
sub-arena.

```metall
fun main() void {
    let @a = Arena()
    mut last = @a.new(0)
    let first = {
        let @sub = @a.arena()
        let first = @sub.new(7)
        for i in 0..1000 {
            last = @sub.new(i)
        }
        first
    }
    DebugIntern.print_int(first.*)
    DebugIntern.print_int(last.*)

    let @one = @a.arena()
    let @two = @one.arena()
    let deep = @two.new(42)
    DebugIntern.print_int(deep.*)
}
```

```output
7
999
42
```

**a range yields nothing once its start reaches its end**

`start` is inclusive and `end` exclusive, so a range whose start is at or past
its end yields nothing. `10..0` runs zero times rather than counting away from
its end, and `3..3` runs zero times as well.

```metall
fun main() void {
    DebugIntern.print_str("reversed")
    for i in 10..0 {
        DebugIntern.print_int(i)
    }

    DebugIntern.print_str("empty")
    for i in 3..3 {
        DebugIntern.print_int(i)
    }

    DebugIntern.print_str("normal")
    for i in 1..4 {
        DebugIntern.print_int(i)
    }
}
```

```output
reversed
empty
normal
1
2
3
```

**subslice exclusive range**

```metall
fun main() void {
    let arr = [10, 20, 30, 40, 50]
    let s = arr[1..3]
    DebugIntern.print_int(s.len)
    DebugIntern.print_int(s[0])
    DebugIntern.print_int(s[1])
}
```

```output
2
20
30
```

**subslice inclusive range**

```metall
fun main() void {
    let arr = [10, 20, 30, 40, 50]
    let s = arr[1..=3]
    DebugIntern.print_int(s.len)
    DebugIntern.print_int(s[0])
    DebugIntern.print_int(s[2])
}
```

```output
3
20
40
```

**subslice open lo**

```metall
fun main() void {
    let arr = [10, 20, 30, 40, 50]
    let s = arr[..2]
    DebugIntern.print_int(s.len)
    DebugIntern.print_int(s[0])
    DebugIntern.print_int(s[1])
}
```

```output
2
10
20
```

**subslice open hi**

```metall
fun main() void {
    let arr = [10, 20, 30, 40, 50]
    let s = arr[3..]
    DebugIntern.print_int(s.len)
    DebugIntern.print_int(s[0])
    DebugIntern.print_int(s[1])
}
```

```output
2
40
50
```

**subslice of slice**

```metall
fun main() void {
    let @a = Arena()
    let sl = unsafe @a.slice_uninit.<Int>(5)
    sl[0] = 100
    sl[1] = 200
    sl[2] = 300
    sl[3] = 400
    sl[4] = 500
    let s = sl[2..4]
    DebugIntern.print_int(s.len)
    DebugIntern.print_int(s[0])
    DebugIntern.print_int(s[1])
}
```

```output
2
300
400
```

**mutate array through subslice**

```metall
fun main() void {
    mut arr = [10, 20, 30, 40, 50]
    mut s = arr[1..4]
    s[0] = 99
    s[2] = 88
    DebugIntern.print_int(arr[1])
    DebugIntern.print_int(arr[3])
}
```

```output
99
88
```

**mutate slice through subslice**

```metall
fun main() void {
    let @a = Arena()
    let sl = unsafe @a.slice_uninit.<Int>(4)
    sl[0] = 1
    sl[1] = 2
    sl[2] = 3
    sl[3] = 4
    let sub = sl[1..3]
    sub[0] = 77
    sub[1] = 88
    DebugIntern.print_int(sl[1])
    DebugIntern.print_int(sl[2])
}
```

```output
77
88
```

**array len**

```metall
fun main() void {
    let arr = [10, 20, 30, 40, 50]
    DebugIntern.print_int(arr.len)
}
```

```output
5
```

**int arithmetic**

```metall
fun main() void {
    DebugIntern.print_int(120 + 3)
    DebugIntern.print_int(44 - 2)
    DebugIntern.print_int(3 * 3)
    DebugIntern.print_int(9 / 3)
    DebugIntern.print_int(10 % 3)
    DebugIntern.print_int((U8(10) % 3).to_int())
}
```

```output
123
42
9
3
1
1
```

**unary minus and glued subtraction**

`-x` negates. A `-` written against a digit after a value, as in `a-1`, is
subtraction and not a negative literal, and unary minus binds tighter than any
binary operator, so `a - -b` is 7 and `a-1*b` is 3.

```metall
fun main() void {
    let a = 5
    let b = 2
    DebugIntern.print_int(-a)
    DebugIntern.print_int(a-1)
    DebugIntern.print_int(-a + b)
    DebugIntern.print_int(a - -b)
    DebugIntern.print_int(a-1*b)
}
```

```output
-5
4
-3
7
3
```

**bitwise and unary precedence**

`~` binds tight and `& ^ |` bind tighter than comparison (Rust/Zig order), so
`flags & ~3 | 4` is `(flags & ~3) | 4` and `6 & 1 == 0` is `(6 & 1) == 0`.

```metall
fun main() void {
    let flags = 15
    DebugIntern.print_int(flags & ~3 | 4)
    DebugIntern.print_bool(6 & 1 == 0)
    DebugIntern.print_bool(~0 == -1)
    DebugIntern.print_bool(not true == false)
}
```

```output
12
true
true
true
```

**wrapping arithmetic**

```metall
fun main() void {
    -- Int (i64, signed)
    let max = 9223372036854775807
    DebugIntern.print_int(max +% 1)
    DebugIntern.print_int(0 -% 1)
    DebugIntern.print_int(max *% 2)
    -- I8 (signed)
    DebugIntern.print_int((I8(127) +% I8(1)).to_int())
    DebugIntern.print_int((I8(-128) -% I8(1)).to_int())
    DebugIntern.print_int((I8(127) *% I8(2)).to_int())
    -- I16 (signed)
    DebugIntern.print_int((I16(32767) +% I16(1)).to_int())
    DebugIntern.print_int((I16(-32768) -% I16(1)).to_int())
    DebugIntern.print_int((I16(32767) *% I16(2)).to_int())
    -- I32 (signed)
    DebugIntern.print_int((I32(2147483647) +% I32(1)).to_int())
    DebugIntern.print_int((I32(-2147483648) -% I32(1)).to_int())
    DebugIntern.print_int((I32(2147483647) *% I32(2)).to_int())
    -- U8 (unsigned)
    DebugIntern.print_int((U8(255) +% U8(1)).to_int())
    DebugIntern.print_int((U8(0) -% U8(1)).to_int())
    DebugIntern.print_int((U8(255) *% U8(2)).to_int())
    -- U16 (unsigned)
    DebugIntern.print_int((U16(65535) +% U16(1)).to_int())
    DebugIntern.print_int((U16(0) -% U16(1)).to_int())
    DebugIntern.print_int((U16(65535) *% U16(2)).to_int())
    -- U32 (unsigned)
    DebugIntern.print_int((U32(4294967295) +% U32(1)).to_int())
    DebugIntern.print_int((U32(0) -% U32(1)).to_int())
    DebugIntern.print_int((U32(4294967295) *% U32(2)).to_int())
    -- U64 (unsigned)
    DebugIntern.print_uint(U64(18446744073709551615) +% U64(1))
    DebugIntern.print_uint(U64(0) -% U64(1))
    DebugIntern.print_uint(U64(18446744073709551615) *% U64(2))
}
```

```output
-9223372036854775808
-1
-2
-128
127
-2
-32768
32767
-2
-2147483648
2147483647
-2
0
255
254
0
65535
65534
0
4294967295
4294967294
0
18446744073709551615
18446744073709551614
```

**add overflow panics**

```metall !fast
fun main() void {
    let max = 9223372036854775807
    _ = max + 1
}
```

```panic
test.met:3:9: integer overflow
```

**sub overflow panics**

```metall !fast
fun main() void {
    let min = -9223372036854775808
    _ = min - 1
}
```

```panic
test.met:3:9: integer overflow
```

**mul overflow panics**

```metall !fast
fun main() void {
    let max = 9223372036854775807
    _ = max * 2
}
```

```panic
test.met:3:9: integer overflow
```

**compound assign overflow panics**

`x += 10` checks for overflow exactly as `x + 10` does. `x` is a `U8` holding
250, so the add overflows and the panic is reported at the assignment.

```metall !fast
fun main() void {
    mut x U8 = 250
    x += 10
}
```

```panic
test.met:3:5: integer overflow
```

**I8 overflow panics**

```metall !fast
fun main() void {
    _ = I8(127) + I8(1)
}
```

```panic
test.met:2:9: integer overflow
```

**I16 overflow panics**

```metall !fast
fun main() void {
    _ = I16(32767) + I16(1)
}
```

```panic
test.met:2:9: integer overflow
```

**I32 overflow panics**

```metall !fast
fun main() void {
    _ = I32(2147483647) + I32(1)
}
```

```panic
test.met:2:9: integer overflow
```

**U8 overflow panics**

```metall !fast
fun main() void {
    _ = U8(255) + U8(1)
}
```

```panic
test.met:2:9: integer overflow
```

**U8 underflow panics**

```metall !fast
fun main() void {
    _ = U8(0) - U8(1)
}
```

```panic
test.met:2:9: integer overflow
```

**U16 overflow panics**

```metall !fast
fun main() void {
    _ = U16(65535) + U16(1)
}
```

```panic
test.met:2:9: integer overflow
```

**U32 overflow panics**

```metall !fast
fun main() void {
    _ = U32(4294967295) + U32(1)
}
```

```panic
test.met:2:9: integer overflow
```

**U64 overflow panics**

```metall !fast
fun main() void {
    _ = U64(18446744073709551615) + U64(1)
}
```

```panic
test.met:2:9: integer overflow
```

**left shift out of range panics**

A shift count must be below the width of the type being shifted. `Int` is 64
bits wide and `amount` is 70, so the shift panics instead of masking the count
or yielding zero.

```metall !fast
fun main() void {
    let amount = 70
    _ = 1 << amount
}
```

```panic
test.met:3:9: shift count out of range
```

**right shift out of range panics**

```metall !fast
fun main() void {
    let amount = 64
    _ = 256 >> amount
}
```

```panic
test.met:3:9: shift count out of range
```

**shift in range is fine**

```metall
fun main() void {
    let amount = 3
    DebugIntern.print_int(1 << amount)
    DebugIntern.print_int(256 >> amount)
}
```

```output
8
32
```

**dividing Int min by -1 panics**

Int min has no positive counterpart, so `min / -1` is the one signed division
whose result does not fit. It overflows and panics like any other arithmetic
that leaves the range of its type.

```metall !fast
fun main() void {
    let min = -9223372036854775808
    _ = min / -1
}
```

```panic
test.met:3:9: integer overflow
```

**taking Int min modulo -1 panics**

```metall !fast
fun main() void {
    let min = -9223372036854775808
    _ = min % -1
}
```

```panic
test.met:3:9: integer overflow
```

**division by -1 in range is fine**

```metall
fun main() void {
    let x = -10
    DebugIntern.print_int(x / -1)
}
```

```output
10
```

**inclusive range to Int max panics**

An inclusive range `lo ..= hi` ends one past `hi`, and that add is checked, so a
range ending at Int max panics at the range itself rather than wrapping its end
round to Int min and running forever.

```metall !fast
fun main() void {
    let hi = 9223372036854775807
    mut count = 0
    for i in hi - 2 ..= hi {
        count += 1
    }
    DebugIntern.print_int(count)
}
```

```panic
test.met:4:14: integer overflow
```

**inclusive subslice to Int max panics**

```metall !fast
fun main() void {
    let hi = 9223372036854775807
    let xs = [10, 20, 30, 40]
    let sub = xs[..][1..=hi]
    DebugIntern.print_int(sub.len)
}
```

```panic
test.met:4:15: integer overflow
```

```error:self-host
test.met:4:15: integer overflow: 9223372036854775808 does not fit Int
        let xs = [10, 20, 30, 40]
        let sub = xs[..][1..=hi]
                  ^^^^^^^^^^^^^^
        DebugIntern.print_int(sub.len)
```

**bool operators**

```metall
fun main() void {
    DebugIntern.print_bool(1 == 2)
    DebugIntern.print_bool(1 != 2)
    DebugIntern.print_bool(true == false)
    DebugIntern.print_bool(true != false)

    DebugIntern.print_bool(1 == 2 and 3 == 3)
    DebugIntern.print_bool(1 == 2 or 3 == 3)

    DebugIntern.print_bool(not true)
}
```

```output
false
true
false
true
false
true
false
```

**int comparison operators**

```metall
fun main() void {
    DebugIntern.print_bool(1 < 2)
    DebugIntern.print_bool(2 < 1)
    DebugIntern.print_bool(1 <= 1)
    DebugIntern.print_bool(1 <= 0)
    DebugIntern.print_bool(2 > 1)
    DebugIntern.print_bool(1 > 2)
    DebugIntern.print_bool(1 >= 1)
    DebugIntern.print_bool(0 >= 1)
    DebugIntern.print_bool(U8(1) < 2)
}
```

```output
true
false
true
false
true
false
true
false
true
```

**bitwise I8**

```metall
fun main() void {
    let a = I8(90)
    let b = I8(60)
    DebugIntern.print_int((a & b).to_int())
    DebugIntern.print_int((a | b).to_int())
    DebugIntern.print_int((a ^ b).to_int())
    DebugIntern.print_int((a << I8(1)).to_int())
    DebugIntern.print_int((a >> I8(2)).to_int())
    DebugIntern.print_int((~a).to_int())
    let c = I8(0) - I8(100)
    DebugIntern.print_int((c >> I8(2)).to_int())
    DebugIntern.print_int((~c).to_int())
}
```

```output
24
126
102
-76
22
-91
-25
99
```

**bitwise I16**

```metall
fun main() void {
    let a = I16(90)
    let b = I16(60)
    DebugIntern.print_int((a & b).to_int())
    DebugIntern.print_int((a | b).to_int())
    DebugIntern.print_int((a ^ b).to_int())
    DebugIntern.print_int((a << I16(4)).to_int())
    DebugIntern.print_int((a >> I16(2)).to_int())
    DebugIntern.print_int((~a).to_int())
    let c = I16(0) - I16(1000)
    DebugIntern.print_int((c >> I16(3)).to_int())
    DebugIntern.print_int((~c).to_int())
}
```

```output
24
126
102
1440
22
-91
-125
999
```

**bitwise I32**

```metall
fun main() void {
    let a = I32(65280)
    let b = I32(4080)
    DebugIntern.print_int((a & b).to_int())
    DebugIntern.print_int((a | b).to_int())
    DebugIntern.print_int((a ^ b).to_int())
    DebugIntern.print_int((a << I32(4)).to_int())
    DebugIntern.print_int((a >> I32(8)).to_int())
    DebugIntern.print_int((~a).to_int())
    let c = I32(0) - I32(1)
    DebugIntern.print_int((c >> I32(16)).to_int())
    DebugIntern.print_int((~c).to_int())
}
```

```output
3840
65520
61680
1044480
255
-65281
-1
0
```

**bitwise Int**

```metall
fun main() void {
    let a = 3735928559
    let b = 4294901760
    DebugIntern.print_int(a & b)
    DebugIntern.print_int(a | b)
    DebugIntern.print_int(a ^ b)
    DebugIntern.print_int(1 << 32)
    DebugIntern.print_int(a >> 16)
    DebugIntern.print_int(~a)
    let c = -1
    DebugIntern.print_int(c >> 32)
    DebugIntern.print_int(~c)
}
```

```output
3735879680
4294950639
559070959
4294967296
57005
-3735928560
-1
0
```

**bitwise U8**

```metall
fun main() void {
    let a = U8(172)
    let b = U8(58)
    DebugIntern.print_uint((a & b).to_u64())
    DebugIntern.print_uint((a | b).to_u64())
    DebugIntern.print_uint((a ^ b).to_u64())
    DebugIntern.print_uint((a << U8(1)).to_u64())
    DebugIntern.print_uint((a >> U8(3)).to_u64())
    DebugIntern.print_uint((~a).to_u64())
}
```

```output
40
190
150
88
21
83
```

**bitwise U16**

```metall
fun main() void {
    let a = U16(43981)
    let b = U16(255)
    DebugIntern.print_uint((a & b).to_u64())
    DebugIntern.print_uint((a | b).to_u64())
    DebugIntern.print_uint((a ^ b).to_u64())
    DebugIntern.print_uint((a << U16(4)).to_u64())
    DebugIntern.print_uint((a >> U16(8)).to_u64())
    DebugIntern.print_uint((~a).to_u64())
}
```

```output
205
44031
43826
48336
171
21554
```

**bitwise U32**

```metall
fun main() void {
    let a = U32(3735928559)
    let b = U32(4294901760)
    DebugIntern.print_uint((a & b).to_u64())
    DebugIntern.print_uint((a | b).to_u64())
    DebugIntern.print_uint((a ^ b).to_u64())
    DebugIntern.print_uint((U32(1) << U32(16)).to_u64())
    DebugIntern.print_uint((a >> U32(16)).to_u64())
    DebugIntern.print_uint((~a).to_u64())
}
```

```output
3735879680
4294950639
559070959
65536
57005
559038736
```

**bitwise U64**

```metall
fun main() void {
    let a = U64(16045690984503098046)
    let b = U64(18446744069414584320)
    DebugIntern.print_uint(a & b)
    DebugIntern.print_uint(a | b)
    DebugIntern.print_uint(a ^ b)
    DebugIntern.print_uint(U64(1) << U64(48))
    DebugIntern.print_uint(a >> U64(32))
    DebugIntern.print_uint(~a)
}
```

```output
16045690981097406464
18446744072820275902
2401053091722869438
281474976710656
3735928559
2401053089206453569
```

**conditional for loop**

```metall
fun main() void {
    mut x = 0
    for x != 3 {
        DebugIntern.print_int(x)
        x = x + 1
    }
}
```

```output
0
1
2
```

**unconditional for loop**

```metall
fun main() void {
    mut x = 0
    for {
        x = x + 1
        if x == 4 {
            break
        }
        if x == 2 {
            continue
        }
        DebugIntern.print_int(x)
    }
}
```

```output
1
3
```

**for-in range**

```metall
fun main() void {
    for i in 0..5 {
        DebugIntern.print_int(i)
    }
}
```

```output
0
1
2
3
4
```

**for-in range inclusive**

```metall
fun main() void {
    for i in 0..=3 {
        DebugIntern.print_int(i)
    }
}
```

```output
0
1
2
3
```

**for-in range with expressions**

```metall
fun main() void {
    let start = 2
    let end = 5
    for i in start..end {
        DebugIntern.print_int(i)
    }
}
```

```output
2
3
4
```

**for-in range with break**

```metall
fun main() void {
    for i in 0..10 {
        if i == 3 {
            break
        }
        DebugIntern.print_int(i)
    }
}
```

```output
0
1
2
```

**for-in range with continue**

```metall
fun main() void {
    for i in 0..5 {
        if i == 2 {
            continue
        }
        DebugIntern.print_int(i)
    }
}
```

```output
0
1
3
4
```

**for-in range zero iterations**

```metall
fun main() void {
    for i in 5..5 {
        DebugIntern.print_int(i)
    }
    DebugIntern.print_int(99)
}
```

```output
99
```

**for-in over slices, arrays, and references**

```metall
struct P {
    x Int
    y Int
}

fun double_all(s []mut Int) void {
    for &mut v in s {
        v.* = v.* * 2
    }
}

fun main() void {
    for v in [1, 2, 3] {
        DebugIntern.print_int(v)
    }
    mut arr = [10, 20, 30]
    for v, i in arr[..] {
        DebugIntern.print_int(v + i)
    }
    double_all(arr[..])
    for &v in arr {
        DebugIntern.print_int(v.*)
    }
    mut ps = [P(1, 2), P(3, 4)]
    for &mut p, i in ps {
        p.x += i
    }
    for p in ps {
        DebugIntern.print_int(p.x + p.y)
    }
}
```

```output
1
2
3
10
21
32
20
40
60
3
8
```

**for-in over a slice with break, continue, and empty**

```metall
fun main() void {
    for v, i in [5, 6, 7, 8] {
        if i == 0 {
            continue
        }
        if v == 8 {
            break
        }
        DebugIntern.print_int(v)
    }
    for v in [1, 2, 3][0..0] {
        DebugIntern.print_int(v)
    }
    DebugIntern.print_int(99)
}
```

```output
6
7
99
```

**A for-in over an array and a subslice that leaves out its end evaluate their subject once**

`pick` and `grid` print each time they run, and each runs once however many
elements are read. Reassigning `i` inside the body does not move the loop to
the other row.

```metall
fun pick(n Int) Int {
    DebugIntern.print_str("pick")
    n
}

fun grid(rows &[2][3]Int) &[3]Int {
    DebugIntern.print_str("grid")
    &rows[1]
}

fun main() void {
    let rows = [[1, 2, 3], [4, 5, 6]]
    let views = [rows[0][..], rows[1][..]]
    let tail = views[pick(1)][1..]
    DebugIntern.print_int(tail.len)
    for x in rows[pick(0)] {
        DebugIntern.print_int(x)
    }
    for x in grid(&rows).* {
        DebugIntern.print_int(x)
    }
    mut i = 0
    for x in rows[i] {
        DebugIntern.print_int(x)
        i = 1
    }
}
```

```output
pick
2
pick
1
2
3
grid
4
5
6
1
2
3
```

**for-in over an iterator with next_slice(): index, empty slice, break/continue, type parameter**

`Pieces` hands out `[1, 2, 3]`, an empty slice and `[4, 5]`. The loops must treat
this like the five elements in a row, although each slice gets an inner loop of
its own. `next()` panics, so this also proves that no loop calls it.

```metall
struct Pieces { step Int }

pub fun Pieces.next(p &mut Pieces) ?Int { panic("next() must not run") }

pub fun Pieces.next_slice(p &mut Pieces) ?[]Int {
    p.step += 1
    when p.step {
    case 1: [1, 2, 3][..]
    case 2: [1][0..0]
    case 3: [4, 5][..]
    else: None()
    }
}

fun sum<I ChunkedIter<Int>>(it I) Int {
    mut result = 0
    for x in { it } {
        result += x
    }
    result
}

fun main() void {
    for x, i in Pieces(0) {
        if x == 2 {
            continue
        }
        if x == 5 {
            break
        }
        DebugIntern.print_int(i * 10 + x)
    }
    for x in Pieces(0) {
        if x == 2 {
            break
        }
        DebugIntern.print_int(x)
    }
    DebugIntern.print_int(sum(Pieces(0)))
}
```

```output
1
23
34
1
15
```

**for-in over iterators: concrete, index, type parameter, break/continue**

```metall
struct Span {
    cur Int
    end Int
}

pub fun Span.next(r &mut Span) ?Int {
    if r.cur >= r.end {
        return None()
    }
    let v = r.cur
    r.cur += 1
    v
}

fun count<A, I Iter<A>>(it I) Int {
    mut i = it
    mut n = 0
    for x in i {
        n += 1
    }
    n
}

fun main() void {
    mut sum = 0
    for x in Span(0, 4) {
        sum += x
    }
    DebugIntern.print_int(sum)

    mut total = 0
    for x, i in Span(10, 13) {
        total += x + i
    }
    DebugIntern.print_int(total)

    DebugIntern.print_int(count(Span(0, 5)))

    mut seen = 0
    for x in Span(0, 10) {
        if x == 0 {
            continue
        }
        if x == 4 {
            break
        }
        seen += x
    }
    DebugIntern.print_int(seen)
}
```

```output
6
36
5
6
```

**range as a value: stored, passed, inclusive, in an array**

```metall
fun sum(range Range) Int {
    mut r = range
    mut total = 0
    for x in r {
        total += x
    }
    total
}

fun main() void {
    let r = 0..4
    DebugIntern.print_int(sum(r))
    DebugIntern.print_int(sum(1..=4))
    let rs = [0..2, 5..7]
    mut n = 0
    for r in rs {
        n += sum(r)
    }
    DebugIntern.print_int(n)
}
```

```output
6
10
12
```

**integer types**

```metall
fun main() void {
    DebugIntern.print_int(I8(127).to_int())
    DebugIntern.print_int((I8(0) - I8(1)).to_int())
    DebugIntern.print_int(I16(32767).to_int())
    DebugIntern.print_int(I32(2147483647).to_int())
    DebugIntern.print_int(U8(255).to_int())
    DebugIntern.print_int(U16(65535).to_int())
    DebugIntern.print_int(U32(4294967295).to_int())
    DebugIntern.print_uint(U64(18446744073709551615))
}
```

```output
127
-1
32767
2147483647
255
65535
4294967295
18446744073709551615
```

**widening conversions**

```metall
fun main() void {
    let x = I8(42)
    DebugIntern.print_int(x.to_i16().to_int())
    DebugIntern.print_int(x.to_i32().to_int())
    DebugIntern.print_int(x.to_int())
    DebugIntern.print_uint(U8(200).to_u16().to_u32().to_u64())
    DebugIntern.print_int(U8(200).to_i32().to_int())
    DebugIntern.print_int((I8(0) - I8(1)).to_i32().to_int())
}
```

```output
42
42
42
200
200
-1
```

**wrapping conversions**

```metall
fun main() void {
    DebugIntern.print_int(I32(200).to_i8_wrapping().to_int())
    DebugIntern.print_int(2147483648.to_i32_wrapping().to_int())
    DebugIntern.print_int(U16(300).to_u8_wrapping().to_int())
    DebugIntern.print_int(U64(4294967296).to_u32_wrapping().to_int())
    DebugIntern.print_int((I8(0) - I8(1)).to_u8_wrapping().to_int())
    DebugIntern.print_uint((-1).to_u64_wrapping())
}
```

```output
-56
-2147483648
44
0
255
18446744073709551615
```

**typed int arithmetic**

```metall
fun main() void {
    DebugIntern.print_int((I32(10) + I32(20)).to_int())
    DebugIntern.print_int((I32(50) - I32(8)).to_int())
    DebugIntern.print_int((I32(6) * I32(7)).to_int())
    DebugIntern.print_int((I32(100) / I32(3)).to_int())
    DebugIntern.print_int((U8(255) / U8(2)).to_int())
}
```

```output
30
42
42
33
127
```

**rune literal and to_u32**

```metall
fun main() void {
    DebugIntern.print_uint('a'.to_u32().to_u64())
    DebugIntern.print_uint('z'.to_u32().to_u64())
    DebugIntern.print_uint('é'.to_u32().to_u64())
}
```

```output
97
122
233
```

**rune comparison**

```metall
fun main() void {
    DebugIntern.print_bool('a' == 'a')
    DebugIntern.print_bool('a' != 'b')
    DebugIntern.print_bool('a' == 'b')
}
```

```output
true
true
false
```

**rune arithmetic**

```metall
fun main() void {
    let next = 'a' + 1
    DebugIntern.print_uint(next.to_u32().to_u64())
    let diff = 'z' - 'a'
    DebugIntern.print_uint(diff.to_u32().to_u64())
}
```

```output
98
25
```

**rune let binding**

```metall
fun main() void {
    let r = 'x'
    DebugIntern.print_uint(r.to_u32().to_u64())
}
```

```output
120
```

**method call on struct**

```metall
struct Foo { x Int }
fun Foo.get_x(self Foo) Int { self.x }
fun main() void {
    let f = Foo(42)
    DebugIntern.print_int(f.get_x())
}
```

```output
42
```

**method call with args**

```metall
struct Foo { x Int }
fun Foo.add(self Foo, y Int) Int { self.x + y }
fun main() void {
    let f = Foo(10)
    DebugIntern.print_int(f.add(32))
}
```

```output
42
```

**method call on &ref**

```metall
struct Foo { x Int }
fun Foo.get_x(self &Foo) Int { self.x }
fun main() void {
    let f = Foo(42)
    let r = &f
    DebugIntern.print_int(r.get_x())
}
```

```output
42
```

**direct qualified call**

```metall
struct Foo { x Int }
fun Foo.add(self Foo, y Int) Int { self.x + y }
fun main() void {
    let f = Foo(10)
    DebugIntern.print_int(Foo.add(f, 32))
}
```

```output
42
```

**method receiver auto-ref**

```metall
struct Counter { n Int }
fun Counter.inc(self &mut Counter) void { self.n += 1 }
fun Counter.add(self &mut Counter, d Int) void { self.n += d }
fun Counter.get(self &Counter) Int { self.n }
struct Box { c Counter }
fun fresh() Counter { Counter(100) }
fun main() void {
    mut c = Counter(0)
    c.inc()
    c.add(40)
    DebugIntern.print_int(c.get())
    mut b = Box(Counter(10))
    b.c.inc()
    DebugIntern.print_int(b.c.get())
    DebugIntern.print_int(fresh().get())
}
```

```output
41
11
100
```

**shape method access**

```metall
shape HasPair { fun HasPair.first(p HasPair) Str }
struct Pair { one Str two Int }
fun Pair.first(p Pair) Str { p.one }
fun first<T HasPair>(t T) Str { t.first() }
fun main() void {
    let p = Pair("hello", 42)
    DebugIntern.print_str(first.<Pair>(p))
}
```

```output
hello
```

**shape method call**

```metall
shape Showable {
    fun Showable.show(self Showable) Str
}
struct Guitar {
    name Str
}
fun Guitar.show(g Guitar) Str { g.name }
fun display<T Showable>(t T) Str { t.show() }
fun main() void {
    DebugIntern.print_str(display.<Guitar>(Guitar("Telecaster")))
}
```

```output
Telecaster
```

**an error from a shape method used as a value shows where the value was made**

`T` is a `&Foo` in the call, so `T.check` is a function that turns a `&&Foo` into
the `&Foo` for `Foo.check`. The trace has a line for it, which points at
`T.check`.

```metall
shape Check {
    fun Check.check(c &Check) !Int
}
struct Foo { n Int }
enum FooErr Err = bad
fun Foo.check(f &Foo) !Int { FooErr.bad }
fun call<T Check>(t &T) !Int {
    let check = T.check
    check(t)
}
fun main() !void {
    let foo = Foo(5)
    let r = &foo
    _ = try call(&r)
}
```

```panic
failed: test.FooErr.bad
error trace:
  test.met:6:30 in test.Foo.check
  test.met:8:17 in test.Foo.check as Check.check
  test.met:9:5 in test.call<&Foo>
  test.met:14:9 in test.main
```

```panic:self-host
failed: test.FooErr.bad
error trace:
  test.met:6:30 in test.Foo.check
  test.met:9:5 in test.call<&Foo>
  test.met:14:9 in test.main
```

**receiver-less shape method through a type parameter**

The shape `HasZero` requires a `zero()` that takes no receiver, so `T.zero()`
inside `mk` names the function of whatever type `T` stands for: `mk(P(1))` runs
`P.zero` and `mk(Q(1))` runs `Q.zero`.

```metall
shape HasZero {
    fun HasZero.zero() HasZero
}

struct P { x Int }
fun P.zero() P { P(7) }

struct Q { y Int }
fun Q.zero() Q { Q(99) }

fun mk<T HasZero>(witness T) T {
    T.zero()
}

fun main() void {
    DebugIntern.print_int(mk(P(1)).x)
    DebugIntern.print_int(mk(Q(1)).y)
}
```

```output
7
99
```

**import local module**

```metall
use local.e2e

fun main() void {
    e2e.say_hello()

    let f = e2e.Foo(123)
    f.print()
}
```

```output
hello
123
```

**union match int variants**

```metall
union IntOrBool = Int | Bool

fun main() void {
    let x = IntOrBool(42)
    let y = IntOrBool(true)
    match x {
        case Int v: DebugIntern.print_int(v)
        case Bool v: DebugIntern.print_bool(v)
    }
    match y {
        case Int v: DebugIntern.print_int(v)
        case Bool v: DebugIntern.print_bool(v)
    }
}
```

```output
42
true
```

**union match dispatches on an enum component**

```metall
enum IOErr Err = not_found | broken_pipe
enum Color U8 = red | green | blue
union U = Int | Color

fun parse(code Int) !Int {
    when {
    case code == 0: 7
    case code == 1: IOErr.not_found
    else: IOErr.broken_pipe
    }
}

fun classify(code Int) Str {
    match parse(code) {
        case Int n: "ok"
        case IOErr.not_found: "not_found"
        case Err e: "other"
    }
}

fun tag(u U) Int {
    match u {
        case Int n: n
        case Color.red: 100
        case Color c: 200
    }
}

fun main() void {
    DebugIntern.print_str(classify(0))
    DebugIntern.print_str(classify(1))
    DebugIntern.print_str(classify(2))
    DebugIntern.print_int(tag(U(5)))
    DebugIntern.print_int(tag(U(Color.red)))
    DebugIntern.print_int(tag(U(Color.green)))
}
```

```output
ok
not_found
other
5
100
200
```

**union match with struct variant**

```metall
struct Foo { one Str }
union FooOrInt = Foo | Int

fun main() void {
    let x = FooOrInt(Foo("hello"))
    let y = FooOrInt(99)
    match x {
        case Foo f: DebugIntern.print_str(f.one)
        case Int v: DebugIntern.print_int(v)
    }
    match y {
        case Foo f: DebugIntern.print_str(f.one)
        case Int v: DebugIntern.print_int(v)
    }
}
```

```output
hello
99
```

**union match with else**

```metall
union ABC = Int | Bool | Str

fun main() void {
    let x = ABC(true)
    match x {
        case Int v: DebugIntern.print_int(v)
        else: DebugIntern.print_str("other")
    }
}
```

```output
other
```

**union match as expression**

```metall
union IntOrStr = Int | Str

fun main() void {
    let x = IntOrStr(42)
    let result = match x {
        case Int v: v + 1
        case Str: 0
    }
    DebugIntern.print_int(result)
}
```

```output
43
```

**union match without binding**

```metall
union AB = Int | Bool

fun main() void {
    let x = AB(42)
    match x {
        case Int: DebugIntern.print_str("int")
        case Bool: DebugIntern.print_str("bool")
    }
}
```

```output
int
```

**generic union match**

```metall
union Maybe<T> = T | Bool

fun main() void {
    let x = Maybe<Int>(42)
    let y = Maybe<Int>(false)
    match x {
        case Int v: DebugIntern.print_int(v)
        case Bool: DebugIntern.print_str("none")
    }
    match y {
        case Int v: DebugIntern.print_int(v)
        case Bool: DebugIntern.print_str("none")
    }
}
```

```output
42
none
```

**union match all arms return**

```metall
union IntOrBool = Int | Bool

fun describe(x IntOrBool) Str {
    match x {
        case Int: return "int"
        case Bool: return "bool"
    }
}

fun main() void {
    DebugIntern.print_str(describe(IntOrBool(1)))
    DebugIntern.print_str(describe(IntOrBool(true)))
}
```

```output
int
bool
```

**union match struct result**

```metall
struct Pair { a Int b Int }
union IntOrPair = Int | Pair

fun main() void {
    let x = IntOrPair(Pair(10, 20))
    let p = match x {
        case Int v: Pair(v, v)
        case Pair p: p
    }
    DebugIntern.print_int(p.a)
    DebugIntern.print_int(p.b)
}
```

```output
10
20
```

**union match with guard**

```metall
union IntOrStr = Int | Str

fun classify(x IntOrStr) Str {
    match x {
        case Int n if n > 100: return "big"
        case Int n if n > 0: return "positive"
        case Int: return "non-positive"
        case Str: return "string"
    }
}

fun main() void {
    DebugIntern.print_str(classify(IntOrStr(200)))
    DebugIntern.print_str(classify(IntOrStr(42)))
    DebugIntern.print_str(classify(IntOrStr(0)))
    DebugIntern.print_str(classify(IntOrStr("hello")))
}
```

```output
big
positive
non-positive
string
```

**union match guard with else**

```metall
union Tri = Int | Bool | Str

fun main() void {
    let x = Tri(42)
    let result = match x {
        case Int n if n > 10: "big int"
        case Int: "small int"
        else: "other"
    }
    DebugIntern.print_str(result)
}
```

```output
big int
```

**union match guard falls through to else**

```metall
union Tri = Int | Bool | Str

fun main() void {
    let x = Tri(5)
    let result = match x {
        case Int n if n > 10: "big int"
        else: "other"
    }
    DebugIntern.print_str(result)
}
```

```output
other
```

**An arm's `if` that assigns the matched variable does not change what later arms bind**

The `if` on the first arm gives `x` a `Str` and is false, so the next `Int`
arm runs and binds the 7 the match started with. The second match shows that
the assignment happened.

```metall
union IntOrStr = Int | Str

fun main() void {
    mut x IntOrStr = 7
    match x {
        case Int n if {
            x = "seven"
            false
        }: DebugIntern.print_int(n)
        case Int m: DebugIntern.print_int(m)
        case Str s: DebugIntern.print_str(s)
    }
    match x {
        case Int n: DebugIntern.print_int(n)
        case Str s: DebugIntern.print_str(s)
    }
}
```

```output
7
seven
```

**union match else with binding**

```metall
struct Pair { a Int b Int }
union Three = Int | Bool | Pair

fun describe(x Three) Str {
    match x {
        case Int: return "int"
        else v:
            match v {
                case Int: "unreachable"
                case Bool: "bool"
                case Pair: "pair"
            }
    }
}

fun main() void {
    DebugIntern.print_str(describe(Three(42)))
    DebugIntern.print_str(describe(Three(true)))
    DebugIntern.print_str(describe(Three(Pair(1, 2))))
}
```

```output
int
bool
pair
```

**union match else binding with single remaining variant**

```metall
union Foo = Str | Int
fun main() void {
    let x = Foo("hello")
    match x {
        case Str s: DebugIntern.print_str(s)
        else i: DebugIntern.print_int(i)
    }
    let y = Foo(42)
    match y {
        case Str s: DebugIntern.print_str(s)
        else i: DebugIntern.print_int(i)
    }
}
```

```output
hello
42
```

**union match else single variant struct**

```metall
fun main() void {
    struct Pair { a Int b Int }
    union Foo = Str | Int | Pair
    let x = Foo(Pair(10, 20))
    match x {
        case Str: DebugIntern.print_str("str")
        case Int: DebugIntern.print_str("int")
        else p: DebugIntern.print_int(p.a + p.b)
    }
}
```

```output
30
```

## 128-bit Integers

**arithmetic, shifts and comparison**

Each operation is its own function, so it runs when the program does instead of
being computed while compiling.

```metall
fun udiv(a U128, b U128) U128 { a / b }
fun urem(a U128, b U128) U128 { a % b }
fun umul(a U128, b U128) U128 { a * b }
fun sdiv(a I128, b I128) I128 { a / b }
fun srem(a I128, b I128) I128 { a % b }
fun smul(a I128, b I128) I128 { a * b }
fun ushl(a U128, n U128) U128 { a << n }
fun ushr(a U128, n U128) U128 { a >> n }
fun sshr(a I128, n I128) I128 { a >> n }

fun main() void {
    let a = U128(1) << U128(64)
    DebugIntern.print_uint(udiv(a, U128(3)).to_u64_wrapping())
    DebugIntern.print_uint(urem(a, U128(3)).to_u64_wrapping())
    DebugIntern.print_uint((umul(a, U128(3)) >> U128(64)).to_u64_wrapping())
    DebugIntern.print_uint((a - U128(1)).to_u64_wrapping())

    let wide = (U128(1) << U128(70)) | U128(1)
    DebugIntern.print_uint(udiv(U128.max_value, wide).to_u64_wrapping())
    DebugIntern.print_uint(urem(U128.max_value, wide).to_u64_wrapping())
    DebugIntern.print_uint((urem(U128.max_value, wide) >> U128(64)).to_u64_wrapping())

    -- Signed division truncates toward zero and keeps the sign on both results.
    let neg = I128(0) -% I128(1000)
    DebugIntern.print_int(sdiv(neg, I128(3)).to_int_wrapping())
    DebugIntern.print_int(srem(neg, I128(3)).to_int_wrapping())
    DebugIntern.print_int(smul(neg, I128(3)).to_int_wrapping())

    -- Only min_value / -1 overflows, so 0 / -1 must stay ordinary division.
    DebugIntern.print_int(sdiv(I128(0), I128(0) -% I128(1)).to_int_wrapping())

    DebugIntern.print_uint(ushr(ushl(U128(1), U128(64)), U128(64)).to_u64_wrapping())
    -- Shifting right must replicate the sign bit, not fill with zeros.
    let neg256 = I128(0) -% I128(256)
    DebugIntern.print_int(sshr(neg256, I128(64)).to_int_wrapping())
    DebugIntern.print_int(sshr(neg256, I128(4)).to_int_wrapping())

    DebugIntern.print_bool(neg < I128(0))
    DebugIntern.print_bool(U128.max_value > U128(0))
}
```

```output
6148914691236517205
1
3
18446744073709551615
288230376151711743
18158513697557839872
63
-333
-1
-3000
0
1
-1
-16
true
true
```

**128-bit values in aggregates**

A 128-bit value needs 16-byte alignment, so every container holding one has to
size and align its slot accordingly: a union payload, a struct field, and the
element stride of a slice. The guard allocation catches a stride that is too
small by being overwritten.

```metall
struct Pair {
    lo U128
    hi I128
}

union Inner = U128 | Bool
union Outer = Inner | Str

enum Limit(value U128) U8 = low(U128(5)) | high(U128(1) << U128(127))
enum Tagged(value Outer) U8 = wide(Inner(U128(1) << U128(70))) | text("text")

fun roundtrip(p Pair) Pair { Pair(p.lo + U128(1), p.hi -% I128(1)) }

fun wrap(v U128) ?U128 { v }

fun adder(@a Arena, v I128) fun() I128 {
    @a.closure(fun[v]() I128 { v +% I128(1) })
}

fun main() void {
    match wrap(U128(1) << U128(100)) {
    case None: DebugIntern.print_str("none")
    else v: DebugIntern.print_uint((v >> U128(64)).to_u64_wrapping())
    }

    let p = roundtrip(Pair(U128.max_value -% U128(1), I128.min_value +% I128(1)))
    DebugIntern.print_uint(p.lo.to_u64_wrapping())
    DebugIntern.print_bool(p.hi == I128.min_value)

    let @local = Arena()
    mut s = @local.slice.<?U128>(4, None())
    mut guard = @local.slice.<U8>(16, 7)
    for i in 0..4 {
        s[i] = U128(1) << U128(100)
    }
    mut ok = true
    for i in 0..16 {
        if guard[i] != 7 { ok = false }
    }
    DebugIntern.print_bool(ok)

    let add = adder(@local, I128(1) << I128(100))
    DebugIntern.print_int((add() >> I128(64)).to_int_wrapping())
    DebugIntern.print_int(add().to_int_wrapping())

    DebugIntern.print_uint(Limit.low.value.to_u64_wrapping())
    DebugIntern.print_uint((Limit.high.value >> U128(64)).to_u64_wrapping())
    match Tagged.wide.value {
    case Inner i:
        match i {
        case U128 x: DebugIntern.print_uint((x >> U128(64)).to_u64_wrapping())
        case Bool: DebugIntern.print_str("bool")
        }
    case Str t: DebugIntern.print_str(t)
    }
    match Tagged.text.value {
    case Inner: DebugIntern.print_str("inner")
    case Str t: DebugIntern.print_str(t)
    }
}
```

```output
68719476736
18446744073709551615
true
true
68719476736
1
5
9223372036854775808
64
text
```

**a union that holds a 128-bit value is aligned to 16 bytes**

On x86-64 an optimized program crashes if it is not, because it reads and
writes 128-bit values with instructions that need the alignment. `n` moves
`wide` away from the start of `Row`, so with an alignment of 8 bytes one of the
two rows is always wrong.

```metall
use std.ffi

struct Row {
    n Int
    wide ?U128
}

fun is_aligned(value &?U128) Bool {
    ffi.ref_ptr.<?U128>(value).as_u64() % U64(16) == U64(0)
}

fun main() void {
    let rows = [Row(1, U128(2)), Row(3, U128(4))]
    DebugIntern.print_bool(is_aligned(&rows[0].wide))
    DebugIntern.print_bool(is_aligned(&rows[1].wide))
}
```

```output
true
true
```

**add overflow panics**

```metall !fast
fun main() void {
    _ = U128.max_value + U128(1)
}
```

```panic
test.met:2:9: integer overflow
```

**signed multiply overflow panics**

```metall !fast
fun mul(a I128, b I128) I128 {
    a * b
}

fun main() void {
    let big = I128(1) << I128(100)
    _ = mul(big, big)
}
```

```panic
test.met:2:5: integer overflow
```

**negating min_value panics**

```metall !fast
fun negate(a I128) I128 {
    -a
}

fun main() void {
    _ = negate(I128.min_value)
}
```

```panic
test.met:2:5: integer overflow
```

**shifting by 128 panics**

```metall !fast
fun shl(a U128, n U128) U128 {
    a << n
}

fun main() void {
    _ = shl(U128(1), U128(128))
}
```

```panic
test.met:2:5: shift count out of range
```

**min_value divided by -1 panics**

```metall !fast
fun main() void {
    mut neg_one = I128(0) -% I128(1)
    _ = I128.min_value / neg_one
}
```

```panic
test.met:3:9: integer overflow
```

**divide by zero panics**

```metall
fun main() void {
    let z = U128(0)
    _ = U128(1) / z
}
```

```panic
test.met:3:9: division by zero
```

## Array Construction

**fill, zero, uninit, struct fill, and multidim**

`[N of v]` fills every element with a copy of `v` and takes its element type
from `v`, so `[4 of U8(7)]` is an array of `U8`. `unsafe [3 uninit Int]` leaves
the elements unwritten until they are assigned, which is why it needs `unsafe`.
A fill value can itself be an array, which is how `[2 of [3 of Int(5)]]` builds
a grid.

```metall
struct Pt { pub x Int pub y Int }
fun main() void {
    let a = [4 of U8(7)]
    DebugIntern.print_uint(a[0].to_u64())
    DebugIntern.print_uint(a[3].to_u64())

    let z = [3 of Int(0)]
    DebugIntern.print_int(z[0] + z[1] + z[2])

    mut b = unsafe [3 uninit Int]
    b[0] = 10
    b[1] = 20
    b[2] = 30
    DebugIntern.print_int(b[0] + b[1] + b[2])

    let pts = [2 of Pt(1, 2)]
    DebugIntern.print_int(pts[0].x)
    DebugIntern.print_int(pts[1].y)

    let grid = [2 of [3 of Int(5)]]
    DebugIntern.print_int(grid[0][0])
    DebugIntern.print_int(grid[1][2])
}
```

```output
7
7
0
60
1
2
5
5
```

**large aggregates copy by value**

`Big.make` returns a `Big` by value and `let b = a` copies one, all 1024 `Cell`s
and their arrays included. Writing `a.data[500].tag = 999` afterwards leaves `b`
reading 7, so the two are independent values however large the struct is.

```metall
struct Cell {
    tag     Int
    payload [8]Int
}

struct Big {
    data [1024]Cell
    len  Int
}

fun Big.make(seed Int) Big {
    mut b = Big([1024 of Cell(0, [8 of Int(0)])], seed)
    b.data[500].tag = seed
    b.data[500].payload[3] = seed * 2
    b
}

fun main() void {
    mut a = Big.make(7)
    let b = a
    a.data[500].tag = 999
    DebugIntern.print_int(b.data[500].tag)
    DebugIntern.print_int(b.data[500].payload[3])
    DebugIntern.print_int(b.len)
    DebugIntern.print_int(a.data[500].tag)
}
```

```output
7
14
7
999
```

## Match Or-Patterns

**or-patterns group enum and union variants, with and without a binding**

```metall
enum Color U8 = red | green | blue

union Val = Int | Bool | Str

fun classify(c Color) Str {
    match c {
        case Color.red or Color.green: "warm"
        case Color.blue: "cool"
    }
}

fun name_of(c Color) Str {
    match c {
        case Color.red or Color.green x: x.debug_name
        else: "other"
    }
}

fun kind(v Val) Str {
    match v {
        case Int or Bool: "scalar"
        case Str s: s
    }
}

fun main() void {
    DebugIntern.print_str(classify(Color.red))
    DebugIntern.print_str(classify(Color.blue))
    DebugIntern.print_str(name_of(Color.green))
    DebugIntern.print_str(kind(Val(42)))
    DebugIntern.print_str(kind(Val(true)))
    DebugIntern.print_str(kind(Val("hi")))
}
```

```output
warm
cool
green
scalar
scalar
hi
```

## Match On References

**a match on a reference binds references into the variant**

Matching a `&mut` or `&` value binds a reference into the variant rather than a
copy, so `x.v = x.v + 100` through a `&mut` binding is seen by the caller and a
`&` binding reads fields, nested fields and enum associated data in place. When
the variant type is itself a reference, as in `?&mut Int`, the binding is that
stored reference. A binding written without `&` is an independent copy:
assigning a `B` to `w` while `p` is bound leaves `p` reading 7.

```metall
struct Inner { n Int }
struct A { v Int  inner Inner }
struct B { v Int  inner Inner }
union U = A | B

enum Coin(cents Int) U8 = penny(1) | dime(10)

fun bump(u &mut U) void {
    match u {
    case A &mut x: x.v = x.v + 100
    case B &mut y: y.v = y.v + 200
    }
}

fun total(u &U) Int {
    match u {
    case A &x: x.v + x.inner.n
    case B &y: y.v + y.inner.n
    }
}

fun main() void {
    mut u = U(A(1, Inner(2)))
    bump(&mut u)
    DebugIntern.print_int(total(&u))

    match &u {
    case B &b: DebugIntern.print_int(b.v)
    else &a: DebugIntern.print_int(a.v)
    }

    let c = Coin.dime
    match &c {
    case Coin.penny &p: DebugIntern.print_int(p.cents)
    case Coin.dime &d: DebugIntern.print_int(d.cents)
    }

    mut n = 41
    let o ?&mut Int = &mut n
    match o {
    case None: DebugIntern.print_int(0)
    else x: DebugIntern.print_int(x.*)
    }

    mut w = U(A(7, Inner(8)))
    match w {
    case A p: {
        w = U(B(99, Inner(0)))       -- evil: re-tag w while p is bound to the old A
        DebugIntern.print_int(p.v)   -- p is a copy, still 7 (would read 99 if it aliased w)
    }
    case B q: DebugIntern.print_int(q.v)
    }
}
```

```output
103
101
10
41
7
```

## Union Auto-Wrap

**union auto-wrap in let binding**

```metall
fun main() void {
    union Foo = Str | Int
    let x Foo = 42
    match x {
        case Int n: DebugIntern.print_int(n)
        case Str: DebugIntern.print_str("str")
    }
}
```

```output
42
```

**union auto-wrap in function call**

```metall
fun main() void {
    union Foo = Str | Int
    fun check(f Foo) void {
        match f {
            case Int n: DebugIntern.print_int(n)
            case Str s: DebugIntern.print_str(s)
        }
    }
    check(42)
    check("hello")
}
```

```output
42
hello
```

**union auto-wrap in return**

```metall
fun main() void {
    union Foo = Str | Int
    fun make_foo() Foo {
        return 42
    }
    match make_foo() {
        case Int n: DebugIntern.print_int(n)
        case Str: DebugIntern.print_str("str")
    }
}
```

```output
42
```

**union auto-wrap implicit return**

```metall
fun main() void {
    union Foo = Str | Int
    fun make_foo() Foo {
        42
    }
    match make_foo() {
        case Int n: DebugIntern.print_int(n)
        case Str: DebugIntern.print_str("str")
    }
}
```

```output
42
```

**union auto-wrap in if-else branches**

```metall
fun main() void {
    union Foo = Str | Int
    fun pick(b Bool) Foo {
        if b { 42 } else { "hello" }
    }
    match pick(true) {
        case Int n: DebugIntern.print_int(n)
        case Str s: DebugIntern.print_str(s)
    }
    match pick(false) {
        case Int n: DebugIntern.print_int(n)
        case Str s: DebugIntern.print_str(s)
    }
}
```

```output
42
hello
```

**union auto-wrap in assignment**

```metall
fun main() void {
    union Foo = Str | Int
    mut x Foo = 42
    match x {
        case Int n: DebugIntern.print_int(n)
        case Str: DebugIntern.print_str("str")
    }
    x = "reassigned"
    match x {
        case Int: DebugIntern.print_str("int")
        case Str s: DebugIntern.print_str(s)
    }
}
```

```output
42
reassigned
```

**union auto-wrap with generic union**

```metall
fun main() void {
    union Maybe<T> = T | Bool
    let x Maybe<Int> = 99
    match x {
        case Int n: DebugIntern.print_int(n)
        case Bool: DebugIntern.print_str("bool")
    }
}
```

```output
99
```

**union auto-wrap no double wrap**

```metall
fun main() void {
    union Foo = Str | Int
    let x Foo = Foo(42)
    match x {
        case Int n: DebugIntern.print_int(n)
        case Str: DebugIntern.print_str("str")
    }
}
```

```output
42
```

**union auto-wrap through nested blocks**

```metall
fun main() void {
    union Foo = Str | Int
    let x Foo = { { 42 } }
    match x {
        case Int n: DebugIntern.print_int(n)
        case Str: DebugIntern.print_str("str")
    }
}
```

```output
42
```

**union auto-wrap struct variant**

```metall
fun main() void {
    struct Bar { value Int }
    union Foo = Bar | Int
    let x Foo = Bar(99)
    match x {
        case Bar b: DebugIntern.print_int(b.value)
        case Int: DebugIntern.print_str("int")
    }
    let y Foo = 42
    match y {
        case Bar: DebugIntern.print_str("bar")
        case Int n: DebugIntern.print_int(n)
    }
}
```

```output
99
42
```

**union auto-wrap in match arm result**

```metall
fun main() void {
    union Inner = Str | Int
    union Outer = Inner | Bool
    let x Outer = true
    match x {
        case Inner: DebugIntern.print_str("inner")
        case Bool b: {
            let result Inner = 42
            match result {
                case Int n: DebugIntern.print_int(n)
                case Str: DebugIntern.print_str("str")
            }
        }
    }
}
```

```output
42
```

**void as union type argument**

```metall
enum UnicodeErr Err = surrogate

fun main() void {
    fun validate(valid Bool) Result<void> {
        if valid { void } else { UnicodeErr.surrogate }
    }

    match validate(true) {
        case void: DebugIntern.print_str("ok")
        case Err e: DebugIntern.print_str(e.debug_name)
    }
    match validate(false) {
        case void: DebugIntern.print_str("ok")
        case Err e: DebugIntern.print_str(e.debug_name)
    }
}
```

```output
ok
test.UnicodeErr.surrogate
```

**a variant value wraps into the union however deeply it is nested**

A value whose type is one variant of the union needs no construction: it wraps
wherever the union type is expected, through nested blocks, `if` branches,
`match` arms, explicit and implicit returns, arguments, `let` bindings and
assignment. `Outcome<T>` shows the same for a generic union, where the variant
is the type argument.

```metall
fun main() void {
    union Outcome<T> = T | Str

    fun transform(x Int) Outcome<Int> {
        if x > 100 {
            return "overflow"
        }
        {
            {
                x + 1
            }
        }
    }

    fun describe(r Outcome<Int>) Str {
        match r {
            case Int n: {
                if n > 50 { return "big" }
                "small"
            }
            case Str s: s
        }
    }

    fun pass_through(x Int) Str {
        describe(x)
    }

    DebugIntern.print_str(describe(transform(10)))
    DebugIntern.print_str(describe(transform(200)))
    DebugIntern.print_str(describe(42))
    DebugIntern.print_str(pass_through(99))

    mut acc Outcome<Int> = 0
    acc = "replaced"
    match acc {
        case Int: DebugIntern.print_str("int")
        case Str s: DebugIntern.print_str(s)
    }

    let choice Outcome<Int> = if true { 7 } else { "nope" }
    match choice {
        case Int n: DebugIntern.print_int(n)
        case Str s: DebugIntern.print_str(s)
    }
}
```

```output
small
overflow
small
big
replaced
7
```

**union auto-wrap with early return in match arm**

```metall
struct MyErr { msg Str }
union MyResult = void | MyErr

fun close() MyResult { MyResult(MyErr("fail")) }

fun try_it() MyResult {
    match close() {
        case MyErr e: return e
        case void: DebugIntern.print_str("ok")
    }
}

fun main() void {
    match try_it() {
        case void: DebugIntern.print_str("void")
        case MyErr e: DebugIntern.print_str(e.msg)
    }
}
```

```output
fail
```

**union auto-wrap in generic function call with struct construction**

```metall
struct Wrapper { value Str }
union Foo = Wrapper | Int

fun replace<T>(old T, new T) T { new }

fun main() void {
    let old Foo = 42
    let x = replace(old, Wrapper("hello"))
    match x {
        case Wrapper w: DebugIntern.print_str(w.value)
        else: DebugIntern.print_str("other")
    }
}
```

```output
hello
```

**a union payload keeps the whole struct the branch stored**

`Cursor.next` returns `?Pos`, and `Pos` has two fields, more than fits in a
single scalar. Every `when` arm computes a different `Pos` and wraps it in the
option, and the caller must read back exactly the one its arm stored: `'h'` is
104, which takes the first arm.

```metall
struct Pos { a U32 b Int }

struct Cursor {
    data []U8
    pos Int
}

fun Cursor.next(it &mut Cursor) ?Pos {
    if it.pos == it.data.len {
        return None()
    }
    let start = it.pos
    let b0 = it.data[it.pos].to_u32()
    it.pos = it.pos + 1
    when {
    case b0 < 128:
        Pos(b0, start)
    case b0 < 224:
        let b1 = it.data[it.pos].to_u32()
        it.pos = it.pos + 1
        Pos((b0 & 31) << 6 | (b1 & 63), start)
    case b0 < 240:
        let b1 = it.data[it.pos].to_u32()
        it.pos = it.pos + 1
        let b2 = it.data[it.pos].to_u32()
        it.pos = it.pos + 1
        Pos((b0 & 15) << 12 | (b1 & 63) << 6 | (b2 & 63), start)
    case b0 < 248:
        let b1 = it.data[it.pos].to_u32()
        it.pos = it.pos + 1
        let b2 = it.data[it.pos].to_u32()
        it.pos = it.pos + 1
        let b3 = it.data[it.pos].to_u32()
        it.pos = it.pos + 1
        Pos((b0 & 7) << 18 | (b1 & 63) << 12 | (b2 & 63) << 6 | (b3 & 63), start)
    else:
        panic("bad")
    }
}

fun main() void {
    mut it = Cursor([U8('h'), 'i'][..], 0)
    match (&mut it).next() {
        case Pos p: DebugIntern.print_int(p.a.to_int())
        else: DebugIntern.print_str("none")
    }
}
```

```output
104
```

**every variant of a union is stored at its own full width**

`IntOrStr` holds either a 64-bit `Int` or a `Str`, which is a pointer and a
length. The variants share one payload, so storing an `Int` writes all 64 bits
of it whatever shape the other variant has. Int max and its negation come back
out of the `match` unchanged, not cut down to the width of the pointer that
shares the space.

```metall
union IntOrStr = Int | Str

fun wrap(n Int) IntOrStr { n }

fun main() void {
    match wrap(9223372036854775807) {
        case Int i: DebugIntern.print_int(i)
        case Str s: DebugIntern.print_str(s)
    }
    match wrap(-9223372036854775807) {
        case Int i: DebugIntern.print_int(i)
        case Str s: DebugIntern.print_str(s)
    }
}
```

```output
9223372036854775807
-9223372036854775807
```

## Function Literals

**function literal basic**

```metall
fun apply(f fun(Int) Int, x Int) Int { f(x) }

fun main() void {
    let double = fun(x Int) Int { x + x }
    DebugIntern.print_int(apply(double, 21))
    DebugIntern.print_int(apply(fun(x Int) Int { x + 1 }, 99))
}
```

```output
42
100
```

**closures**

```metall
fun apply(f fun(Int) Int, x Int) Int { f(x) }

fun make_counter(@a Arena) fun() Int {
    let cell = @a.new(0)
    @a.closure(fun[cell]() Int {
        cell.* += 1
        cell.*
    })
}

fun main() void {
    -- capture by value
    let x = 10
    DebugIntern.print_int(fun[x](a Int) Int { x + a }(5))
    -- multiple captures
    let a = 10
    let b = 20
    DebugIntern.print_int(fun[a, b]() Int { a + b }())
    -- capture by value is a snapshot
    mut y = 1
    let snap = fun[y]() Int { y }
    y = 99
    DebugIntern.print_int(snap())
    -- capture by ref
    let z = 42
    DebugIntern.print_int(fun[&z]() Int { z.* }())
    -- capture by mut ref
    mut w = 0
    let inc = fun[&mut w]() void { w.* = w.* + 1 }
    inc()
    inc()
    DebugIntern.print_int(w)
    -- capture existing ref by value
    let r = &z
    DebugIntern.print_int(fun[r]() Int { r.* }())
    -- capture existing mut ref by value
    mut m = 10
    let mr = &mut m
    fun[mr]() void { mr.* = mr.* + 1 }()
    DebugIntern.print_int(m)
    -- passed to higher-order function
    let offset = 100
    DebugIntern.print_int(apply(fun[offset](n Int) Int { offset + n }, 23))
    -- @a.closure boxes the context into the arena so the closure outlives its builder
    let @ar = Arena()
    let c = make_counter(@ar)
    DebugIntern.print_int(c())
    DebugIntern.print_int(c())
    DebugIntern.print_int(c())
}
```

```output
15
30
1
42
2
42
11
123
1
2
3
```

**closure captures allocator**

```metall
fun main() void {
    let @a = Arena()
    let make_slice = fun[@a]() []Int { @a.slice.<Int>(3, 42) }
    let items = make_slice()
    DebugIntern.print_int(items[0])
    DebugIntern.print_int(items[1])
    DebugIntern.print_int(items[2])
}
```

```output
42
42
42
```

**closure inside generic function calls captured function**

```metall
fun wrap<T>(f fun() T) void {
    let g = fun[f]() void {
        let res = f()
        _ = res
    }
    g()
}

fun main() void {
    wrap.<Str>(fun() Str { DebugIntern.print_str("hello") "ok" })
    wrap.<Int>(fun() Int { DebugIntern.print_str("world") 42 })
}
```

```output
hello
world
```

**nested function inside generic uses type parameter**

```metall
fun apply<T>(x T, f fun(T) T) T {
    fun inner(v T) T { v }
    f(inner(x))
}

fun main() void {
    DebugIntern.print_int(apply.<Int>(10, fun(x Int) Int { x * 2 }))
    DebugIntern.print_str(apply.<Str>("hi", fun(s Str) Str { s }))
}
```

```output
20
hi
```

**multiple materializations of generic with inner struct**

```metall
use std.ffi

fun wrap<T>(val T) Int {
    struct W { inner T }
    let w = W(val)
    _ = w
    ffi.sizeof.<W>()
}

fun main() void {
    DebugIntern.print_int(wrap.<Int>(42))
    DebugIntern.print_int(wrap.<Str>("hi"))
}
```

```output
8
16
```

**multiple materializations of generic with closure**

```metall
fun call_and_print<T>(f fun() T, print fun(T) void) void {
    let g = fun[f, print]() void {
        print(f())
    }
    g()
}

fun main() void {
    call_and_print.<Int>(fun() Int { 42 }, fun(x Int) void { DebugIntern.print_int(x) })
    call_and_print.<Str>(fun() Str { "hello" }, fun(s Str) void { DebugIntern.print_str(s) })
}
```

```output
42
hello
```

**inferred function literal param and return types**

```metall
fun apply(f fun(Int) Int) Int { f(1) }

fun main() void {
    DebugIntern.print_int(apply(fun(a) { a + 41 }))
    let f fun(Int, Int) Int = fun(a, b) { a + b }
    DebugIntern.print_int(f(20, 22))
}
```

```output
42
42
```

**inferred function literal types with closure**

```metall
fun apply(f fun(Int) Int) Int { f(1) }

fun main() void {
    let n = 10
    DebugIntern.print_int(apply(fun[n](a) { n + a }))
}
```

```output
11
```

**inferred types in generic function call (map pattern)**

```metall
fun transform<A, B>(x A, f fun(A) B) B { f(x) }

fun main() void {
    DebugIntern.print_int(transform(42, fun(a) { a + 1 }))
    DebugIntern.print_int(transform(10, fun(a) { a * 3 }))
}
```

```output
43
30
```

**inferred types in generic fold pattern**

```metall
fun fold<T, R>(items []T, init R, f fun(R, T) R) R {
    mut acc = init
    for i in 0..items.len {
        acc = f(acc, items[i])
    }
    acc
}

fun main() void {
    let items = [1, 2, 3, 4][..]
    DebugIntern.print_int(fold(items, 0, fun(acc, x) { acc + x }))
}
```

```output
10
```

## Default Parameters

**a default argument is built at every call that omits it**

`use_default()` appears twice, once in each branch of the same `if`, and
neither call passes `p`. The default `Point(1234, 5678)` is built afresh for
whichever call runs, so the branch taken prints 1234 rather than reading
whatever the other branch would have left.

```metall
struct Point { x Int y Int }

fun use_default(p Point = Point(1234, 5678)) Int { p.x }

fun main() void {
    mut which = 1
    if which == 0 {
        DebugIntern.print_int(use_default())
    } else {
        DebugIntern.print_int(use_default())
    }
}
```

```output
1234
```

**named arguments**

An argument written `name = value` binds to that parameter whatever position it
is written in, and parameters left unnamed keep their defaults. The same form
works for struct construction, methods, generic functions and enum associated
data.

```metall
struct Point { x Int y Int }

fun sub(a Int, b Int) Int { a - b }

fun greet(a Int, b Int = 100, c Int = 7) Int { a * 1000 + b * 10 + c }

fun Point.combine(self Point, k Int) Int { self.x * 100 + self.y * 10 + k }

fun pick<T>(first T, second T) T { second }

enum Color(r Int, g Int, b Int) U8 = red(r = 255, g = 0, b = 0) | green(g = 255, r = 0, b = 0)

fun main() void {
    DebugIntern.print_int(sub(b = 3, a = 10))
    DebugIntern.print_int(sub(10, b = 4))
    DebugIntern.print_int(greet(a = 1, c = 9))
    DebugIntern.print_int(greet(2))
    let p = Point(y = 5, x = 9)
    DebugIntern.print_int(p.combine(k = 3))
    DebugIntern.print_int(pick(second = 42, first = 1))
    DebugIntern.print_int(Color.green.r)
    DebugIntern.print_int(Color.green.g)
    -- named construction nested inside arena.new
    let @a = Arena()
    let bp = @a.new(Point(y = 8, x = 6))
    DebugIntern.print_int(bp.x)
    DebugIntern.print_int(bp.y)
}
```

```output
7
6
2009
3007
953
42
0
255
6
8
```

**named arguments evaluate in source order**

Arguments must be evaluated in the order written so that side effects are also
ordered, while the binding follows parameter order.

```metall
fun tick(label Int) Int {
    DebugIntern.print_int(label)
    label
}

fun add(a Int, b Int) Int { a * 10 + b }

fun main() void {
    DebugIntern.print_int(add(b = tick(1), a = tick(2)))
}
```

```output
1
2
21
```

**named arguments in struct construction evaluate in source order**

Arguments must be evaluated in the order written so that side effects are also
ordered, while the binding follows field order.

```metall
fun tick(label Int) Int {
    DebugIntern.print_int(label)
    label
}

struct Pair { a Int b Int }

fun main() void {
    let p = Pair(b = tick(1), a = tick(2))
    DebugIntern.print_int(p.a * 10 + p.b)
}
```

```output
1
2
21
```

## Defer

**defer basic**

```metall
fun main() void {
    DebugIntern.print_int(1)
    defer { DebugIntern.print_int(3) }
    DebugIntern.print_int(2)
}
```

```output
1
2
3
```

**defer reverse order**

```metall
fun main() void {
    defer { DebugIntern.print_int(3) }
    defer { DebugIntern.print_int(2) }
    defer { DebugIntern.print_int(1) }
}
```

```output
1
2
3
```

**defer runs before return**

```metall
fun foo() Int {
    defer { DebugIntern.print_int(1) }
    return 42
}

fun main() void {
    DebugIntern.print_int(foo())
}
```

```output
1
42
```

**defer in inner block with return**

```metall
fun foo() Int {
    defer { DebugIntern.print_int(1) }
    if true {
        defer { DebugIntern.print_int(2) }
        return 42
    }
    0
}

fun main() void {
    DebugIntern.print_int(foo())
}
```

```output
2
1
42
```

**defer in loop with break**

```metall
fun main() void {
    for i in 0..3 {
        defer { DebugIntern.print_int(i * 10) }
        if i == 1 {
            break
        }
        DebugIntern.print_int(i)
    }
}
```

```output
0
0
10
```

**defer in loop with continue**

```metall
fun main() void {
    for i in 0..3 {
        defer { DebugIntern.print_int(i * 10) }
        if i == 1 {
            continue
        }
        DebugIntern.print_int(i)
    }
}
```

```output
0
0
10
2
20
```

**defer reads arena-allocated data before arena is destroyed**

```metall
fun foo() void {
    let @a = Arena()
    let x = @a.new.<Int>(42)
    defer { DebugIntern.print_int(x.*) }
    DebugIntern.print_int(1)
}

fun main() void {
    foo()
}
```

```output
1
42
```

**defer allocates with surrounding arena**

```metall
fun foo() void {
    let @a = Arena()
    defer {
        let x = @a.new.<Int>(99)
        DebugIntern.print_int(x.*)
    }
    let y = @a.new.<Int>(1)
    DebugIntern.print_int(y.*)
}

fun main() void {
    foo()
}
```

```output
1
99
```

**defer written before an arena runs before that arena is destroyed**

Each `defer` must print what `p` points at in `@a`: 5 at the end of a block, 6
at a `return` and 7 at a `break`. Each `defer` first fills a second arena with
999. If `@a` were destroyed before the `defer` ran, that would overwrite the
memory `p` points at, and the `defer` would print 999.

```metall
fun at_block_end() void {
    let zero = 0
    mut p = &zero
    defer {
        let @other = Arena()
        let junk = @other.slice(100000, 999)
        DebugIntern.print_int(p.*)
    }
    let @a = Arena()
    let big = @a.slice(100000, 5)
    p = &big[500]
}

fun at_return(early Bool) Int {
    let zero = 0
    mut p = &zero
    defer {
        let @other = Arena()
        let junk = @other.slice(100000, 999)
        DebugIntern.print_int(p.*)
    }
    let @a = Arena()
    let big = @a.slice(100000, 6)
    p = &big[500]
    if early {
        return 1
    }
    2
}

fun at_break() void {
    for {
        let zero = 0
        mut p = &zero
        defer {
            let @other = Arena()
            let junk = @other.slice(100000, 999)
            DebugIntern.print_int(p.*)
        }
        let @a = Arena()
        let big = @a.slice(100000, 7)
        p = &big[500]
        break
    }
}

fun main() void {
    at_block_end()
    DebugIntern.print_int(at_return(true))
    at_break()
}
```

```output
5
6
1
7
```

**defer with branching body at multiple returns**

```metall
fun pick(n Int) Int {
    defer {
        if n < 0 {
            DebugIntern.print_int(7)
        }
    }
    if n == 0 {
        return 100
    }
    return n
}

fun main() void {
    DebugIntern.print_int(pick(0))
    DebugIntern.print_int(pick(-5))
    DebugIntern.print_int(pick(3))
}
```

```output
100
7
-5
3
```

## Type Sugar

**Option and Result sugar**

```metall
enum UnicodeErr Err = malformed_utf8

fun lookup(found Bool) ?Int {
    if found { Option(42) }
    else { Option(None()) }
}

fun decode(valid Bool) !Int {
    if valid { Result(1) }
    else { Result(UnicodeErr.malformed_utf8) }
}

fun main() void {
    match lookup(true) {
        case Int i: DebugIntern.print_int(i)
        case None: DebugIntern.print_str("none")
    }
    match lookup(false) {
        case Int: DebugIntern.print_str("int")
        case None: DebugIntern.print_str("none")
    }
    match decode(true) {
        case Int i: DebugIntern.print_int(i)
        case Err e: DebugIntern.print_str(e.debug_name)
    }
    match decode(false) {
        case Int: DebugIntern.print_str("int")
        case Err e: DebugIntern.print_str(e.debug_name)
    }
}
```

```output
42
none
1
test.UnicodeErr.malformed_utf8
```

**An empty branch or arm yields the void variant of a union return**

```metall
union Blank = void | Int

fun with_else(c Bool) !void {
    if c {
    } else {
        DebugIntern.print_str("else ran")
    }
}

fun no_else(c Bool) !void {
    if c {
    }
}

fun empty_arm(v Blank) !void {
    match v {
        case void:
        case Int: DebugIntern.print_str("int arm ran")
    }
}

fun main() void {
    match with_else(false) {
        case void: DebugIntern.print_str("with_else void")
        case Err: DebugIntern.print_str("with_else err")
    }
    match no_else(true) {
        case void: DebugIntern.print_str("no_else void")
        case Err: DebugIntern.print_str("no_else err")
    }
    match empty_arm(void) {
        case void: DebugIntern.print_str("empty_arm void")
        case Err: DebugIntern.print_str("empty_arm err")
    }
    match empty_arm(5) {
        case void: DebugIntern.print_str("int_arm void")
        case Err: DebugIntern.print_str("int_arm err")
    }
}
```

```output
else ran
with_else void
no_else void
empty_arm void
int arm ran
int_arm void
```

**try expression**

```metall
enum UnicodeErr Err = malformed_utf8 | truncated | surrogate | overlong

fun main() void {
    fun decode(valid Bool) Result<Int> {
        if valid { 42 } else { UnicodeErr.malformed_utf8 }
    }

    fun short_form() Result<Int> {
        let x = try decode(true)
        DebugIntern.print_int(x)
        try decode(false)
    }
    match short_form() {
        case Int: DebugIntern.print_str("int")
        case Err e: DebugIntern.print_str(e.debug_name)
    }

    fun with_else() Str {
        let x = try decode(false) else e { return e.debug_name }
        DebugIntern.print_int(x)
        "ok"
    }
    DebugIntern.print_str(with_else())

    fun with_is() Err {
        let n = try decode(true) is Int else e { return e }
        DebugIntern.print_int(n)
        UnicodeErr.truncated
    }
    DebugIntern.print_str(with_is().debug_name)

    fun with_void() Err {
        fun check(valid Bool) Result<void> {
            if valid { void } else { UnicodeErr.surrogate }
        }
        try check(true)
        try check(false)
        UnicodeErr.overlong
    }
    DebugIntern.print_str(with_void().debug_name)

    fun no_binding() Str {
        let n = try decode(false) else { return "no binding" }
        DebugIntern.print_int(n)
        "ok"
    }
    DebugIntern.print_str(no_binding())
}
```

```output
42
test.UnicodeErr.malformed_utf8
test.UnicodeErr.malformed_utf8
42
test.UnicodeErr.truncated
test.UnicodeErr.surrogate
no binding
```

## Value Parameters

**a struct over a size: constructed, inferred, read in bodies, and empty**

`size` is a constant per instance: `Digest<4>` and `Digest<0>` are two types
with two layouts, and every method reads the value the instance was made with.

```metall
struct Digest<size Int> { data [size]U8 }

fun Digest.zero() Digest { Digest([size of U8(0)]) }

fun Digest.bytes(d &Digest) Int { size * 2 }

fun Digest.eq(d &Digest, other &Digest) Bool {
    mut diff = U8(0)
    for i in 0..size {
        diff = diff | (d.data[i] ^ other.data[i])
    }
    diff == 0
}

fun count<size Int>(a [size]U8) Int { size + a.len }

fun main() void {
    let a = Digest<4>([4 of U8(7)])
    let b = Digest([U8(7), 7, 7, 7])
    let z = Digest<4>.zero()
    DebugIntern.print_int(a.data.len)
    DebugIntern.print_int(a.bytes())
    DebugIntern.print_bool(a.eq(&b))
    DebugIntern.print_bool(a.eq(&z))
    DebugIntern.print_int(count(z.data))
    DebugIntern.print_int(count.<2>([U8(1), 2]))
    let empty = Digest<0>.zero()
    DebugIntern.print_int(empty.data.len)
    DebugIntern.print_bool(empty.eq(&empty))
}
```

```output
4
8
true
false
8
4
0
true
```

## Generic Unions

**a type argument that repeats a variant leaves a single variant**

`Pair<Int>` is `Int | Int`, which is the single variant `Int`, so one arm
covers `a` with no `else`. `Pair<Str>` has two variants and needs an arm for
each, and both unions still match to the value that was put in.

`wrap` and `tell` are written for any `T`, where `Pair<T>` always has two
variants. Which variant a value is built as, and which one an arm takes, is
therefore whatever the instance turns out to have: at `T = Int` they are the
one variant it has left, at `T = Str` two different ones. `tell`'s `else` is
needed for the general `T` and unreachable at `T = Int`.

```metall
union Pair<T> = Int | T

fun wrap<T>(v T) Pair<T> {
    v
}

fun tell<T>(p Pair<T>) Int {
    match p {
        case Int i: i
        else v: 0
    }
}

fun main() void {
    let a Pair<Int> = 42
    match a {
        case Int i: DebugIntern.print_int(i)
    }

    let b Pair<Str> = "hi"
    match b {
        case Int i: DebugIntern.print_int(i)
        case Str s: DebugIntern.print_str(s)
    }

    DebugIntern.print_int(tell.<Int>(wrap.<Int>(7)))
    DebugIntern.print_int(tell.<Str>(wrap.<Str>("x")))
}
```

```output
42
hi
7
0
```

```error:self-host
test.met:15:11: duplicate union variant: Int in Pair<Int>
    fun main() void {
        let a Pair<Int> = 42
              ^^^^^^^^^
        match a {
```

## Never

**never as a struct field, a union variant and a type argument**

No value has type `never`, so `Impossible` can never be built and a `MaybeInt`
can only ever hold its `Int`, which is why the `else` arm does not print.
`?never` is an `Option` whose `Some` cannot exist, leaving `None`.

```metall
struct Impossible {
    x never
}

union MaybeInt = Int | never

fun main() void {
    let u MaybeInt = 42
    match u {
        case Int i: DebugIntern.print_int(i)
        else: DebugIntern.print_str("unreachable")
    }

    let n ?never = None()
    match n {
        case None: DebugIntern.print_str("none")
        else v: DebugIntern.print_str("some")
    }
}
```

```output
42
none
```

## Panic

**panic**

```metall
fun main() void {
    panic("hello")
}
```

```panic
test.met:2:5: hello
```

**int divide by zero**

```metall
fun main() void {
    _ = 1 / 0
}
```

```panic
test.met:2:9: division by zero
```

**int modulo by zero**

```metall
fun main() void {
    _ = 1 % 0
}
```

```panic
test.met:2:9: division by zero
```

**rune arithmetic overflow**

```metall
fun main() void {
    _ = '😀' * 9
}
```

```panic
test.met:2:9: illegal rune
```

**rune arithmetic underflow**

```metall !fast
fun main() void {
    _ = 'a' - 'b'
}
```

```panic
test.met:2:9: integer overflow
```

**rune arithmetic into surrogate**

```metall
fun main() void {
    _ = '퟿' + 1
}
```

```panic
test.met:2:9: illegal rune
```

**array index out of bounds**

```metall
fun main() void {
    let arr = [10, 20, 30]
    DebugIntern.print_int(arr[3])
}
```

```panic
test.met:3:27: index out of bounds
```

```error:self-host
test.met:3:27: index out of bounds: 3 is not below the length 3
        let arr = [10, 20, 30]
        DebugIntern.print_int(arr[3])
                              ^^^^^^
    }
```

**array index negative**

```metall
fun main() void {
    let arr = [10, 20, 30]
    let i = -1
    DebugIntern.print_int(arr[i])
}
```

```panic
test.met:4:27: index out of bounds
```

```error:self-host
test.met:4:27: index out of bounds: -1 is below 0
        let i = -1
        DebugIntern.print_int(arr[i])
                              ^^^^^^
    }
```

**slice index out of bounds**

```metall
fun main() void {
    let @a = Arena()
    let s = @a.slice.<Int>(3, 0)
    DebugIntern.print_int(s[3])
}
```

```panic
test.met:4:27: index out of bounds
```

**array write index out of bounds**

```metall
fun main() void {
    mut arr = [10, 20, 30]
    arr[3] = 99
}
```

```panic
test.met:3:5: index out of bounds
```

```error:self-host
test.met:3:5: index out of bounds: 3 is not below the length 3
        mut arr = [10, 20, 30]
        arr[3] = 99
        ^^^^^^
    }
```

**subslice hi out of bounds**

```metall
fun main() void {
    let arr = [10, 20, 30]
    let s = arr[0..4]
}
```

```panic
test.met:3:13: slice out of bounds
```

```error:self-host
test.met:3:13: slice out of bounds: 0..4 of the length 3
        let arr = [10, 20, 30]
        let s = arr[0..4]
                ^^^^^^^^^
    }
```

**subslice lo greater than hi**

```metall
fun main() void {
    let arr = [10, 20, 30]
    let s = arr[2..1]
}
```

```panic
test.met:3:13: slice out of bounds
```

```error:self-host
test.met:3:13: slice out of bounds: 2..1 of the length 3
        let arr = [10, 20, 30]
        let s = arr[2..1]
                ^^^^^^^^^
    }
```

**subslice of slice out of bounds**

```metall
fun main() void {
    let @a = Arena()
    let s = @a.slice.<Int>(3, 0)
    let sub = s[0..4]
}
```

```panic
test.met:4:15: slice out of bounds
```

### Panic in every kind of branch, in a loop body, and as a function's result

**panic in if then branch**

```metall
fun main() void {
    if false { panic("boom") } else { DebugIntern.print_str("ok") }
}
```

```output
ok
```

**panic in if else branch**

```metall
fun main() void {
    if true { DebugIntern.print_str("ok") } else { panic("boom") }
}
```

```output
ok
```

**panic in both if branches**

```metall
fun foo() Int {
    if true { panic("boom") } else { panic("boom2") }
}
fun main() void {
    _ = foo()
}
```

```panic
test.met:2:15: boom
```

**panic in match arm**

```metall
fun main() void {
    union AB = Int | Bool
    match AB(true) {
        case Int: panic("boom")
        case Bool: DebugIntern.print_str("ok")
    }
}
```

```output
ok
```

**panic in all match arms**

```metall
fun main() void {
    union AB = Int | Bool
    match AB(1) {
        case Int: panic("boom")
        case Bool: panic("boom2")
    }
}
```

```panic
test.met:4:19: boom
```

**panic in match else**

```metall
fun main() void {
    union ABC = Int | Bool | Str
    match ABC(1) {
        case Int: DebugIntern.print_str("ok")
        else: panic("boom")
    }
}
```

```output
ok
```

**panic in when arm**

```metall
fun main() void {
    when {
        case false: panic("boom")
        else: DebugIntern.print_str("ok")
    }
}
```

```output
ok
```

**panic in when else**

```metall
fun main() void {
    when {
        case true: DebugIntern.print_str("ok")
        else: panic("boom")
    }
}
```

```output
ok
```

**panic in all when branches**

```metall
fun foo() Int {
    when {
        case false: panic("a")
        case false: panic("b")
        else: panic("c")
    }
}
fun main() void {
    _ = foo()
}
```

```panic
test.met:5:15: c
```

**panic in try else**

```metall
enum UnicodeErr Err = malformed_utf8

fun main() void {
    fun decode() Result<Int> { UnicodeErr.malformed_utf8 }
    let x = try decode() else { panic("boom") }
    DebugIntern.print_int(x)
}
```

```panic
test.met:5:33: boom
```

**panic in loop body**

```metall
fun main() void {
    mut i = 0
    for {
        if i == 3 { panic("done") }
        i = i + 1
    }
}
```

```panic
test.met:4:21: done
```

**panic as function return**

```metall
fun never_returns() Int {
    panic("nope")
}

fun main() void {
    _ = never_returns()
}
```

```panic
test.met:2:5: nope
```

## Macros

**simple macro**

```metall !self-host
use local.hello_macro

hello_macro.apply()

fun main() void {
    greet()
}
```

```output
hello from macro
```

**macro with argument**

```metall !self-host
use local.repeat_macro

repeat_macro.apply(3)

fun main() void {
    repeat()
}
```

```output
hello
hello
hello
```

**and short-circuits on false**

```metall
fun side_effect() Bool {
    DebugIntern.print_str("rhs")
    true
}

fun main() void {
    if false and side_effect() {
        DebugIntern.print_str("branch")
    }
    DebugIntern.print_str("done")
}
```

```output
done
```

**and evaluates rhs on true**

```metall
fun side_effect() Bool {
    DebugIntern.print_str("rhs")
    true
}

fun main() void {
    if true and side_effect() {
        DebugIntern.print_str("branch")
    }
    DebugIntern.print_str("done")
}
```

```output
rhs
branch
done
```

**or short-circuits on true**

```metall
fun side_effect() Bool {
    DebugIntern.print_str("rhs")
    true
}

fun main() void {
    if true or side_effect() {
        DebugIntern.print_str("branch")
    }
    DebugIntern.print_str("done")
}
```

```output
branch
done
```

**or evaluates rhs on false**

```metall
fun side_effect() Bool {
    DebugIntern.print_str("rhs")
    true
}

fun main() void {
    if false or side_effect() {
        DebugIntern.print_str("branch")
    }
    DebugIntern.print_str("done")
}
```

```output
rhs
branch
done
```

**and short-circuits in variable binding**

```metall
fun side_effect() Bool {
    DebugIntern.print_str("rhs")
    true
}

fun main() void {
    let x = false and side_effect()
    DebugIntern.print_bool(x)
}
```

```output
false
```

**or short-circuits in variable binding**

```metall
fun side_effect() Bool {
    DebugIntern.print_str("rhs")
    false
}

fun main() void {
    let x = true or side_effect()
    DebugIntern.print_bool(x)
}
```

```output
true
```

## Modules

**cross-module generic functions and types instantiate**

A generic function imported from another module instantiates at the caller
(inferred and explicit type args), and an imported generic struct works in
type position, construction, and as another imported function's return.

```metall
use local.gmod

fun main() void {
    DebugIntern.print_int(gmod.identity(5))
    DebugIntern.print_int(gmod.identity.<Int>(7))
    let b gmod.Box<Int> = gmod.mk_box(41)
    DebugIntern.print_int(b.v)
    let p = gmod.Pair<Int, Str>(1, "hi")
    DebugIntern.print_int(p.first)
    DebugIntern.print_str(p.second)
}
```

```module.gmod
pub fun identity<T>(x T) T { x }

pub struct Box<T> { pub v T }

pub fun mk_box<T>(v T) Box<T> { Box<T>(v) }

pub struct Pair<A, B> { pub first A pub second B }
```

```output
5
7
41
1
hi
```

## Module Constants

**module-level let with all allowed types**

```metall
struct Point { x Int y Int }

let a = 42
let b = "hello"
let c = true
let d = 'A'
let e = Point(1, 2)
let f = [10, 20, 30]
let g = &a
let h = a + 1
let i = U8(32)
let j = -a
let k = f[1]

fun get_point_x() Int { e.x }

fun main() void {
    DebugIntern.print_int(a)
    DebugIntern.print_str(b)
    DebugIntern.print_bool(c)
    DebugIntern.print_uint(d.to_u32().to_u64())
    DebugIntern.print_int(e.x)
    DebugIntern.print_int(e.y)
    DebugIntern.print_int(f[0])
    DebugIntern.print_int(f[1])
    DebugIntern.print_int(f[2])
    DebugIntern.print_int(g.*)
    DebugIntern.print_int(h)
    DebugIntern.print_int(get_point_x())
    DebugIntern.print_uint(i.to_u64())
    DebugIntern.print_int(j)
    DebugIntern.print_int(k)
}
```

```output
42
hello
true
65
1
2
10
20
30
42
43
1
32
-42
20
```

**module-level let imported from another module**

```metall
use local.e2e

let local_answer = e2e.the_answer + 1

fun main() void {
    DebugIntern.print_int(e2e.the_answer)
    DebugIntern.print_int(local_answer)
}
```

```output
42
43
```

**type-namespaced method as function value**

```metall
use local.e2e

fun apply(f fun(e2e.Foo) void, x e2e.Foo) void {
    f(x)
}

fun main() void {
    let f = e2e.Foo(42)
    apply(e2e.Foo.print, f)
}
```

```output
42
```

**namespaced constant**

```metall
struct Foo { x Int }

let Foo.max = 123
let Foo.min = 7
let near_max = Foo.max - 1

fun Foo.make() Foo { Foo(Foo.max + Foo.min) }

fun span() Int { Foo.max - Foo.min }

fun local_k() Int {
    struct Bar { y Int }
    let Bar.k = 42
    Bar.k
}

fun main() void {
    DebugIntern.print_int(Foo.max)
    DebugIntern.print_int(Foo.min)
    DebugIntern.print_int(near_max)
    DebugIntern.print_int(Foo.make().x)
    DebugIntern.print_int(span())
    DebugIntern.print_int(local_k())
}
```

```output
123
7
122
130
116
42
```

## Unsafe

**unsafe uninit slice of ref type**

```metall
fun main() void {
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<&Int>(3)
    mut v = 42
    x[0] = &v
    DebugIntern.print_int(x[0].*)
}
```

```output
42
```

## Slices

**module-level let with subslice**

```metall
struct Wrapper { data []U8 }
let delim = [U8(47)][..]
let w = Wrapper([U8(1), 2, 3][1..])

fun main() void {
    DebugIntern.print_int(delim.len)
    DebugIntern.print_int(delim[0].to_int())
    DebugIntern.print_int(w.data.len)
    DebugIntern.print_int(w.data[0].to_int())
    DebugIntern.print_int(w.data[1].to_int())
}
```

```output
1
47
2
2
3
```

## Equality

**Str, slices and arrays compare by what they hold**

Two of them are equal when they have the same length and every element equals
the one at its index. An element compares the way it does on its own, so a
`NaN` in an array still differs from itself and `0.0` still equals `-0.0`.

```metall
enum Color U8 = red | green | blue

fun name() Str { "Foo" }

fun main() void {
    let s = "Foo"
    DebugIntern.print_bool(s == "Foo")
    DebugIntern.print_bool(s == "Bar")
    DebugIntern.print_bool(s == "Fo")
    DebugIntern.print_bool(s != "Bar")
    DebugIntern.print_bool(name() == s)
    DebugIntern.print_bool("" == "")

    let bytes = [U8(1), 2, 3][..]
    DebugIntern.print_bool(bytes == [U8(1), 2, 3][..])
    DebugIntern.print_bool(bytes == [U8(1), 2, 4][..])
    DebugIntern.print_bool(bytes == [U8(1), 2][..])
    let empty []U8 = []
    DebugIntern.print_bool(empty == [])
    DebugIntern.print_bool(bytes != empty)

    let ints = [1, 2, 3]
    DebugIntern.print_bool(ints == [1, 2, 3])
    DebugIntern.print_bool(ints == [1, 2, 4])
    DebugIntern.print_bool(ints != [1, 2, 4])

    let nan = 0.0 / 0.0
    DebugIntern.print_bool([1.5, 2.5] == [1.5, 2.5])
    DebugIntern.print_bool([1.5, nan] == [1.5, nan])
    DebugIntern.print_bool([0.0][..] == [-0.0][..])

    DebugIntern.print_bool([true, false][..] == [true, false][..])
    DebugIntern.print_bool([true, false][..] == [true, true][..])

    DebugIntern.print_bool([Color.red, Color.blue] == [Color.red, Color.blue])
    DebugIntern.print_bool([Color.red, Color.blue] == [Color.red, Color.green])

    let names = ["a", "bc"][..]
    DebugIntern.print_bool(names == ["a", "bc"][..])
    DebugIntern.print_bool(names == ["a", "bd"][..])
    DebugIntern.print_bool(names == ["a"][..])

    let grid = [[1, 2], [3, 4]]
    DebugIntern.print_bool(grid == [[1, 2], [3, 4]])
    DebugIntern.print_bool(grid == [[1, 2], [3, 5]])

    let rows = [bytes, empty][..]
    DebugIntern.print_bool(rows == [bytes, empty][..])
    DebugIntern.print_bool(rows == [empty, bytes][..])

    mut buf = [U8(1), 2, 0]
    DebugIntern.print_bool(buf[..] == bytes)
    buf[2] = 3
    DebugIntern.print_bool(buf[..] == bytes)
    DebugIntern.print_bool(bytes == buf[..])

    let wide = [U128(1), 2][..]
    DebugIntern.print_bool(wide == [U128(1), 2][..])
    DebugIntern.print_bool(wide == [U128(1), 3][..])
}
```

```output
true
false
false
true
true
true
true
false
false
true
true
true
false
true
true
false
true
true
false
true
false
true
false
false
true
false
true
false
false
true
true
true
false
```

**when with a subject**

A `when` with a subject takes anything `==` compares. Each arm lists
constants, and an integer also takes ranges. The first arm that takes the
value wins, so `5` reaches its own arm although `0..1000` holds it too, and
`case 3 if n > 100` hands `3` on to the arm after it. The subject is evaluated
once however many arms there are, so `words[next(&mut calls)]` calls `next` a
single time.

A pattern is any constant: a literal, a module-level `let`, an array written
out, a slice of one.

```metall
let limit = 10

fun pair(p [2]Int) Int {
    when p {
    case [2, 3]: 1
    case [1, 2]: 2
    else: 0
    }
}

fun run(s []Int) Int {
    when s {
    case [1][..]: 1
    case [1, 2][..]: 2
    else: 0
    }
}

fun named(n Int) Int {
    when n {
    case limit: 1
    case limit - 1: 2
    else: 0
    }
}

fun classify(c U8) Int {
    when c {
    case 'a'..='z' or 'A'..='Z' or '_': 1
    case '0'..='9': 2
    case ' ': 3
    else: 0
    }
}

fun small(n Int) Str {
    when n {
    case 0: "zero"
    case 1 or 2: "few"
    case -1: "minus one"
    case 3 if n > 100: "never"
    case 3: "three"
    else: "many"
    }
}

fun large(n Int) Str {
    when n {
    case 5: "five"
    case 0..1000: "below a thousand"
    case 1000..=1_000_000 if n % 2 == 0: "even and large"
    case 1000..=1_000_000: "odd and large"
    else: "out of range"
    }
}

fun verb(s Str) Int {
    when s {
    case "GET" or "HEAD": 1
    case "PUT": 2
    else: 0
    }
}

fun bytes(b []U8) Int {
    when b {
    case b"ab": 1
    case b"": 2
    else: 0
    }
}

fun flag(b Bool) Str {
    when b {
    case true: "yes"
    case false: "no"
    }
}

fun ratio(f Float) Str {
    when f {
    case 0.5: "half"
    case 1.0: "one"
    else: "other"
    }
}

fun rune(r Rune) Int {
    when r {
    case 'a'..'d': 1
    case 'é': 2
    else: 0
    }
}

fun top(n Int) Int {
    when n {
    case 9223372036854775807: 1
    else: 0
    }
}

fun pick(b Bool) Int {
    when b {
    case 1 == 1: 3
    case true: 1
    case false: 2
    }
}

fun next(calls &mut Int) Int {
    calls.* = calls.* + 1
    calls.* - 1
}

fun main() void {
    DebugIntern.print_int(classify('q'))
    DebugIntern.print_int(classify('Q'))
    DebugIntern.print_int(classify('_'))
    DebugIntern.print_int(classify('7'))
    DebugIntern.print_int(classify(' '))
    DebugIntern.print_int(classify('-'))
    DebugIntern.print_str(small(0))
    DebugIntern.print_str(small(2))
    DebugIntern.print_str(small(-1))
    DebugIntern.print_str(small(3))
    DebugIntern.print_str(small(9))
    DebugIntern.print_str(large(5))
    DebugIntern.print_str(large(6))
    DebugIntern.print_str(large(1000))
    DebugIntern.print_str(large(1001))
    DebugIntern.print_str(large(-1))
    DebugIntern.print_int(verb("GET"))
    DebugIntern.print_int(verb("HEAD"))
    DebugIntern.print_int(verb("PUT"))
    DebugIntern.print_int(verb("POST"))
    DebugIntern.print_int(bytes(b"ab"))
    DebugIntern.print_int(bytes(b""))
    DebugIntern.print_int(bytes(b"abc"))
    DebugIntern.print_str(flag(true))
    DebugIntern.print_str(flag(false))
    DebugIntern.print_str(ratio(0.5))
    DebugIntern.print_str(ratio(1.0))
    DebugIntern.print_str(ratio(2.0))
    DebugIntern.print_int(rune('c'))
    DebugIntern.print_int(rune('d'))
    DebugIntern.print_int(rune('é'))
    DebugIntern.print_int(top(9223372036854775807))
    DebugIntern.print_int(top(1))
    DebugIntern.print_int(pick(true))
    DebugIntern.print_int(pick(false))
    DebugIntern.print_int(pair([1, 2]))
    DebugIntern.print_int(pair([2, 3]))
    DebugIntern.print_int(pair([9, 9]))
    DebugIntern.print_int(run([1][..]))
    DebugIntern.print_int(run([1, 2][..]))
    DebugIntern.print_int(run([7, 7, 7][..]))
    DebugIntern.print_int(named(10))
    DebugIntern.print_int(named(9))
    DebugIntern.print_int(named(8))

    let words = ["a", "b", "c"][..]
    mut calls = 0
    DebugIntern.print_int(when words[next(&mut calls)] {
    case "x": 1
    case "y": 2
    case "a": 3
    else: 0
    })
    DebugIntern.print_int(calls)
}
```

```output
1
1
1
2
3
0
zero
few
minus one
three
many
five
below a thousand
even and large
odd and large
out of range
1
1
2
0
1
2
0
yes
no
half
one
other
1
0
2
1
0
3
2
2
1
0
1
2
0
1
2
0
3
1
```

```error:self-host
test.met:106:10: duplicate when arm for true
        case 1 == 1: 3
        case true: 1
             ^^^^
        case false: 2
```

## References To Temporaries

**mut ref to temp struct, method call**

```metall
struct Counter { n Int }

fun Counter.inc(c &mut Counter) void {
    c.n = c.n + 1
}

fun main() void {
    let r = &mut Counter(7)
    r.inc()
    DebugIntern.print_int(r.n)
}
```

```output
8
```

**mut ref to call result, method call**

```metall
struct Counter { n Int }

fun Counter.new() Counter { Counter(0) }

fun Counter.tick(c &mut Counter) Int {
    c.n = c.n + 1
    c.n
}

fun main() void {
    let r = &mut Counter.new()
    DebugIntern.print_int(r.tick())
}
```

```output
1
```

**ref to a length**

A length is a value, not storage inside the array or slice, so `&xs.len`
borrows a copy of it. Reading through the reference afterwards still sees the
length that was taken.

```metall
fun main() void {
    let xs = [1, 2, 3, 4]
    let n = &xs.len
    DebugIntern.print_int(n.*)
    mut sl = xs[1..]
    let m = &mut sl.len
    m.* = m.* + 10
    DebugIntern.print_int(m.*)
    DebugIntern.print_int(sl.len)
}
```

```output
4
13
3
```

**ref to int literal, passed by ref**

```metall
fun show(x &Int) void {
    DebugIntern.print_int(x.*)
}

fun main() void {
    show(&42)
}
```

```output
42
```

## Main returning !void

**main returns !void success**

```metall
fun main() !void {}
```

```output
```

**main returns !void error**

```metall
enum UnicodeErr Err = malformed_utf8

fun main() !void {
    UnicodeErr.malformed_utf8
}
```

```panic
failed: test.UnicodeErr.malformed_utf8
error trace:
  test.met:4:5 in test.main
```

**main returns !void error but panics**

```metall
fun main() !void {
    panic("something went wrong")
}
```

```panic
test.met:2:5: something went wrong
```

## FFI

**fun_ptr and FunPtr.call**

```metall
use std.ffi

fun hello() void {
    DebugIntern.print_str("hello")
}

fun main() void {
    let fp = ffi.fun_ptr(hello)
    unsafe fp.call()
    let fp2 = ffi.fun_ptr(fun() void { DebugIntern.print_str("lambda") })
    unsafe fp2.call()
    let msg = "captured"
    let fp3 = ffi.fun_ptr(fun[msg]() void { DebugIntern.print_str(msg) })
    unsafe fp3.call()
}
```

```output
hello
lambda
captured
```

**a fun pointer survives outside its creating scope when the closure is boxed**

```metall
use std.ffi

fun hello() void {
    DebugIntern.print_str("hello")
}

fun make_fun_ptr(@a Arena) ffi.FunPtr {
    let msg = "from arena"
    ffi.fun_ptr(@a.closure(fun[msg]() void { DebugIntern.print_str(msg) }))
}

fun main() void {
    let @a = Arena()
    let fp1 = ffi.fun_ptr(hello)
    unsafe fp1.call()
    let fp2 = make_fun_ptr(@a)
    unsafe fp2.call()
}
```

```output
hello
from arena
```

**calling a FunPtr assembled from two closures is an error without `unsafe`**

`forged.call()` is an error, because `FunPtr.call` is `unsafe`. `forged` pairs
the code of `store` with the captures of `quiet`. The call would run the body
of `store` on those captures, which is `cell.* = r`, and `cell` in `main`
would point at `short` after `leak` has returned.

Neither closure stores `r` into `cell` where it is written, so both are fine
on their own. The case shields the `unsafe` on `FunPtr.call` in `std.ffi`.

```metall
use std.ffi

fun leak(cell &mut &Int) void {
    let short = 7
    let r = &short
    let quiet = fun[cell, r]() void {}
    let zero = 0
    mut own = &zero
    let own_cell = &mut own
    let own_r = &zero
    let store = fun[own_cell, own_r]() void { own_cell.* = own_r }
    let code = ffi.fun_ptr(store)
    let data = ffi.fun_ptr(quiet)
    let forged = ffi.FunPtr(code.fun_ptr, data.data_ptr)
    forged.call()
}

fun main() void {
    let long = 1
    mut cell = &long
    leak(&mut cell)
    DebugIntern.print_int(cell.*)
}
```

```error
test.met:15:5: calling unsafe function requires the unsafe keyword
        let forged = ffi.FunPtr(code.fun_ptr, data.data_ptr)
        forged.call()
        ^^^^^^^^^^^^^
    }
```

**ffi sizeof, alignof and pointers**

```metall
use std.ffi

fun main() void {
    DebugIntern.print_int(ffi.sizeof.<U8>())
    DebugIntern.print_int(ffi.sizeof.<I32>())
    DebugIntern.print_int(ffi.sizeof.<Int>())
    DebugIntern.print_int(ffi.sizeof.<Bool>())
    DebugIntern.print_int(ffi.sizeof.<[]U8>())
    DebugIntern.print_int(ffi.sizeof.<Str>())
    struct Pair { a Int b Int }
    DebugIntern.print_int(ffi.sizeof.<Pair>())

    struct Bytes { a U8 b U8 c U8 }
    DebugIntern.print_int(ffi.alignof.<U8>())
    DebugIntern.print_int(ffi.alignof.<I32>())
    DebugIntern.print_int(ffi.alignof.<Int>())
    DebugIntern.print_int(ffi.alignof.<[]U8>())
    DebugIntern.print_int(ffi.alignof.<Pair>())
    DebugIntern.print_int(ffi.alignof.<Bytes>())

    let x = 42
    let p = ffi.ref_ptr.<Int>(&x)
    DebugIntern.print_bool(ffi.sizeof.<Int>() > 0)

    let text = [U8(65), 65, 65, 0][..]
    let ptr = ffi.slice_ptr.<U8>(text)
    DebugIntern.print_bool(ffi.sizeof.<ffi.Ptr<U8>>() > 0)
}
```

```output
1
4
8
1
16
16
16
1
4
8
8
8
1
true
true
```

**ffi sizeof void is zero**

```metall
use std.ffi

fun main() void {
    DebugIntern.print_int(ffi.sizeof.<void>())
}
```

```output
0
```

**ffi PtrMut write and read void**

```metall
use std.ffi

fun main() void {
    mut x = void
    let p = ffi.ref_ptr_mut.<void>(&mut x)
    unsafe p.write(void)
    let v = unsafe p.read()
    _ = v
    DebugIntern.print_str("ok")
}
```

```output
ok
```

**ffi PtrMut.write**

```metall
use std.ffi

struct Pair { a Int b Int }

fun main() void {
    mut x = 0
    let p = ffi.ref_ptr_mut.<Int>(&mut x)
    unsafe p.write(42)
    DebugIntern.print_int(x)

    -- PtrMut.write copies the value; mutating the source doesn't affect the target.
    mut target = Pair(0, 0)
    let tp = ffi.ref_ptr_mut.<Pair>(&mut target)
    mut source = Pair(1, 2)
    unsafe tp.write(source)
    source.a = 99
    source.b = 99
    DebugIntern.print_int(target.a)
    DebugIntern.print_int(target.b)
}
```

```output
42
1
2
```

**ffi Ptr.read and PtrMut.read**

```metall
use std.ffi

struct Pair { a Int b Int }

fun main() void {
    -- Ptr.read on immutable reference
    let x = 42
    let p = ffi.ref_ptr.<Int>(&x)
    DebugIntern.print_int(unsafe p.read())

    -- PtrMut.read on mutable reference
    mut y = 99
    let pm = ffi.ref_ptr_mut.<Int>(&mut y)
    DebugIntern.print_int(unsafe pm.read())

    -- read a struct through a pointer
    let pair = Pair(1, 2)
    let pp = ffi.ref_ptr.<Pair>(&pair)
    let copy = unsafe pp.read()
    DebugIntern.print_int(copy.a)
    DebugIntern.print_int(copy.b)
}
```

```output
42
99
1
2
```

**ffi pointer arithmetic on struct slice**

```metall
use std.ffi

struct Vec2 { x Int y Int }

fun main() void {
    let @a = Arena()
    let data = @a.slice.<Vec2>(3, Vec2(0, 0))
    let base = ffi.slice_ptr_mut.<Vec2>(data)

    -- write all elements via pointer arithmetic
    unsafe base.offset(0).write(Vec2(10, 20))
    unsafe base.offset(1).write(Vec2(30, 40))
    unsafe base.offset(2).write(Vec2(50, 60))

    -- read all elements back via pointer arithmetic on immutable ptr
    let rp = ffi.slice_ptr.<Vec2>(data)
    let v0 = unsafe rp.offset(0).read()
    let v1 = unsafe rp.offset(1).read()
    let v2 = unsafe rp.offset(2).read()
    DebugIntern.print_int(v0.x)
    DebugIntern.print_int(v0.y)
    DebugIntern.print_int(v1.x)
    DebugIntern.print_int(v1.y)
    DebugIntern.print_int(v2.x)
    DebugIntern.print_int(v2.y)

    -- also works on primitive types
    let ints = @a.slice.<Int>(2, 0)
    let ip = ffi.slice_ptr_mut.<Int>(ints)
    unsafe ip.offset(0).write(100)
    unsafe ip.offset(1).write(200)
    let irp = ffi.slice_ptr.<Int>(ints)
    DebugIntern.print_int(unsafe irp.offset(0).read())
    DebugIntern.print_int(unsafe irp.offset(1).read())
}
```

```output
10
20
30
40
50
60
100
200
```

**ffi Ptr.as_slice and PtrMut.as_slice**

```metall
use std.ffi

fun main() void {
    let @a = Arena()
    let data = @a.slice.<Int>(3, 0)

    -- write via PtrMut, read back via as_slice
    let wp = ffi.slice_ptr_mut.<Int>(data)
    unsafe wp.offset(0).write(10)
    unsafe wp.offset(1).write(20)
    unsafe wp.offset(2).write(30)
    let rp = ffi.slice_ptr.<Int>(data)
    let s = unsafe rp.as_slice(3)
    DebugIntern.print_int(s[0])
    DebugIntern.print_int(s[1])
    DebugIntern.print_int(s[2])
    DebugIntern.print_int(s.len)

    -- PtrMut.as_slice returns a mutable slice
    let ms = unsafe wp.as_slice(3)
    ms[0] = 99
    DebugIntern.print_int(data[0])
}
```

```output
10
20
30
3
99
```

**the pointer intrinsics read, write, reinterpret, and test for null**

`Ptr` and `PtrMut` are addresses with no lifetime of their own. A pointer
built from a reference is never null and a null one always is, casting back
to a reference reaches the same storage the address names, and a cast to
another element type reinterprets without moving anything.

```metall
use std.ffi

fun main() void {
    mut n = 7
    let p = ffi.ref_ptr(&n)
    DebugIntern.print_bool(p.is_null())
    DebugIntern.print_bool(ffi.Ptr<Int>.null().is_null())
    DebugIntern.print_bool(ffi.PtrMut<Int>.null().is_null())
    DebugIntern.print_int((unsafe p.cast()).*)
    let bytes = unsafe p.cast_ptr.<U8>()
    DebugIntern.print_int((unsafe bytes.read()).to_int())
    mut m = 3
    let q = ffi.ref_ptr_mut(&mut m)
    (unsafe q.cast()).* = 9
    DebugIntern.print_int(m)
}
```

```output
false
true
true
7
7
9
```

## Sanitizers

**reading a U64 through a misaligned pointer panics**

```metall
use std.ffi

fun main() void {
    mut buf = (unsafe [16 uninit U8])[..]
    let p = unsafe ffi.slice_ptr_mut(buf).offset(1).cast_ptr.<U64>()
    _ = unsafe p.read()
}
```

```panic
test.met:6:16: misaligned pointer
```

## Conditional Compilation

**compile-if active on matching tag**

```metall tag:my_feature
#if tag.my_feature
fun main() void { DebugIntern.print_str("active") }
#end
```

```output
active
```

**compile-if inactive skips body**

```metall
fun main() void {
    DebugIntern.print_str("before")
    #if tag.nope
    DebugIntern.print_str("hidden")
    #end
    DebugIntern.print_str("after")
}
```

```output
before
after
```

**compile-if with endian condition**

```metall
fun main() void {
    -- All platforms are little endian.
    #if endian.little
    DebugIntern.print_str("unix")
    #end
}
```

```output
unix
```

**compile-if inactive body can have type errors**

```metall
fun main() void {
    #if tag.nope
    let x Int = "type error is fine here because this is inactive"
    #end
    DebugIntern.print_str("ok")
}
```

```output
ok
```

**compile-if error on unknown key**

```metall
fun main() void {
    #if os.darwim
    let x = 1
    #end
}
```

```error
test.met:2:12: unknown key "darwim" in category "os" (available: darwin, linux, wasm, windows)
    fun main() void {
        #if os.darwim
               ^^^^^^
        let x = 1
```

**compile-if with not**

```metall tag:my_tag
fun main() void {
    #if not tag.other
    DebugIntern.print_str("not other")
    #end
}
```

```output
not other
```

**compile-if active with compile error reports error**

```metall tag:active
#if tag.active
fun main() void {
    let x Int = "this is a type error"
}
#end
```

```error
test.met:3:17: type mismatch: expected Int, got Str
    fun main() void {
        let x Int = "this is a type error"
                    ^^^^^^^^^^^^^^^^^^^^^^
    }
```

## Enums

**closed, open, subsets, match, methods, debug_name**

```metall
enum Ordering U8 = less | equal | greater
enum HTTPStatus U16 = ok = 200 | not_found = 404 | teapot = 418
enum AppErr U32
enum IOErr AppErr = file_not_found | permission_denied | broken_pipe
enum ParseErr AppErr = unexpected_token | unexpected_eof

pub fun Ordering.flip(o Ordering) Ordering {
    match o {
        case Ordering.less: Ordering.greater
        case Ordering.equal: Ordering.equal
        case Ordering.greater: Ordering.less
    }
}

fun classify(e AppErr) Str {
    match e {
        case IOErr.file_not_found: "missing file"
        case IOErr io_err: io_err.debug_name
        else other: other.debug_name
    }
}

fun main() void {
    DebugIntern.print_str(Ordering.less.flip().debug_name)
    DebugIntern.print_str(HTTPStatus.teapot.debug_name)
    let broken AppErr = IOErr.broken_pipe
    DebugIntern.print_str(broken.debug_name)
    DebugIntern.print_str(classify(IOErr.file_not_found))
    DebugIntern.print_str(classify(IOErr.permission_denied))
    DebugIntern.print_str(classify(ParseErr.unexpected_eof))
}
```

```output
greater
teapot
test.IOErr.broken_pipe
missing file
test.IOErr.permission_denied
test.ParseErr.unexpected_eof
```

**enums across modules**

```metall
use local.enum_shapes

fun describe(o enum_shapes.Ordering) Str {
    match o {
        case enum_shapes.Ordering.less: "lt"
        case enum_shapes.Ordering.equal: "eq"
        case enum_shapes.Ordering.greater: "gt"
    }
}

fun main() void {
    DebugIntern.print_str(enum_shapes.Ordering.greater.debug_name)
    DebugIntern.print_str(describe(enum_shapes.Ordering.less))
    let e enum_shapes.AppErr = enum_shapes.IOErr.broken_pipe
    DebugIntern.print_str(e.debug_name)
    match e {
        case enum_shapes.IOErr io_err: DebugIntern.print_str(io_err.debug_name)
        else: DebugIntern.print_str("other")
    }
}
```

```output
greater
lt
enum_shapes.IOErr.broken_pipe
enum_shapes.IOErr.broken_pipe
```

**subset discriminants do not depend on `use` order**

Two modules and the program each subset the open root `palette.Base`, and all
three call the subset `Shade`, so the name alone does not say which is which.
The whole-program pool numbers them by the module that declares them: `cool`
gets 0 and 1, the program 2 and 3, `warm` 4 and 5. The case after this one is
the same program with its two `use` lines swapped, and prints the same numbers.

```metall
use local.palette
use local.warm
use local.cool

enum Shade palette.Base = noon | dawn

fun show(e palette.Base) void {
    DebugIntern.print_str(e.debug_name)
    DebugIntern.print_int(e.tag.to_int())
}

fun main() void {
    show(warm.Shade.ember)
    show(warm.Shade.rust)
    show(cool.Shade.frost)
    show(cool.Shade.slate)
    show(Shade.noon)
    show(Shade.dawn)
}
```

```module.palette
pub enum Base U8
```

```module.warm
use local.palette

pub enum Shade palette.Base = ember | rust
```

```module.cool
use local.palette

pub enum Shade palette.Base = frost | slate
```

```output
warm.Shade.ember
4
warm.Shade.rust
5
cool.Shade.frost
0
cool.Shade.slate
1
test.Shade.noon
2
test.Shade.dawn
3
```

**the same subsets, imported the other way round**

```metall
use local.palette
use local.cool
use local.warm

enum Shade palette.Base = noon | dawn

fun show(e palette.Base) void {
    DebugIntern.print_str(e.debug_name)
    DebugIntern.print_int(e.tag.to_int())
}

fun main() void {
    show(warm.Shade.ember)
    show(warm.Shade.rust)
    show(cool.Shade.frost)
    show(cool.Shade.slate)
    show(Shade.noon)
    show(Shade.dawn)
}
```

```output
warm.Shade.ember
4
warm.Shade.rust
5
cool.Shade.frost
0
cool.Shade.slate
1
test.Shade.noon
2
test.Shade.dawn
3
```

**associated data and the Enum constraint**

```metall
enum Color(name Str, rgb U32) U8 = red("Red", 0xff0000) = 1 | green("Green", 0x00ff00) = 2
enum AppErr(code ?Int) U32
enum IOErr AppErr = file_not_found(2) | broken_pipe

struct RawEnum<T Enum> {
    value T.Item
}

fun code_of(e AppErr) Int {
    match e.code {
        case None: -1
        else c: c
    }
}

fun main() void {
    DebugIntern.print_str(Color.red.name)
    DebugIntern.print_str(Color.green.debug_name)
    let r = RawEnum<Color>(2)
    if r.value == U8(2) { DebugIntern.print_str("Item is U8") }
    DebugIntern.print_int(code_of(IOErr.file_not_found))
    DebugIntern.print_int(code_of(IOErr.broken_pipe))
}
```

```output
Red
green
Item is U8
2
-1
```

**a struct object as associated data (evaluated like a module-level constant)**

```metall
struct Info {
    label Str
    code U16
}

enum Status(info Info) U8 = ok(Info("OK", 200)) | missing(Info("Missing", 404))

fun show(s Status) Str {
    s.info.label
}

fun main() void {
    DebugIntern.print_str(Status.ok.info.label)
    DebugIntern.print_int(Status.missing.info.code.to_int())
    DebugIntern.print_str(show(Status.missing))
}
```

```output
OK
404
Missing
```

**a variant constant is the same value however it is spelled**

One variant, three spellings, one value: read directly through the module
qualifier and through the imported symbol, written as an associated value in
either spelling, and filled in as a parameter default, every road ends at the
same variant.

```metall
use local.kinds
use local.kinds.Kind

enum Color(k Kind) U8 = red(kinds.Kind.a) | blue(Kind.b)

fun pick(k Kind = kinds.Kind.a) Kind {
    k
}

fun main() void {
    DebugIntern.print_str(kinds.Kind.a.debug_name)
    DebugIntern.print_str(Kind.a.debug_name)
    DebugIntern.print_str(Color.red.k.debug_name)
    DebugIntern.print_str(Color.blue.k.debug_name)
    DebugIntern.print_str(pick().debug_name)
    DebugIntern.print_str(pick(Kind.b).debug_name)
}
```

```module.kinds
pub enum Kind U8 = a | b
```

```output
a
a
a
b
a
b
```

**match guards (a guarded arm proves nothing, just like a union)**

```metall
enum Ordering U8 = less | equal | greater
enum AppErr U32
enum IOErr AppErr = file_not_found | permission_denied | broken_pipe

fun pick(o Ordering, prefer_eq Bool) Str {
    match o {
        case Ordering.less: "lt"
        case Ordering.equal if prefer_eq: "EQ!"
        case Ordering.equal: "eq"
        case Ordering.greater: "gt"
    }
}

fun describe(e AppErr, verbose Bool) Str {
    match e {
        case IOErr io if verbose: io.debug_name
        case IOErr.broken_pipe: "pipe"
        else: "other"
    }
}

fun main() void {
    DebugIntern.print_str(pick(Ordering.equal, true))
    DebugIntern.print_str(pick(Ordering.equal, false))
    DebugIntern.print_str(pick(Ordering.greater, true))
    DebugIntern.print_str(describe(IOErr.file_not_found, true))
    DebugIntern.print_str(describe(IOErr.file_not_found, false))
    DebugIntern.print_str(describe(IOErr.broken_pipe, false))
    DebugIntern.print_str(describe(IOErr.broken_pipe, true))
}
```

```output
EQ!
eq
gt
test.IOErr.file_not_found
other
pipe
test.IOErr.broken_pipe
```

**try narrows an open enum to a subset, else returns the value unchanged**

```metall
enum AppErr U32
enum IOErr AppErr = file_not_found | broken_pipe
enum NetErr AppErr = timeout

fun only_io(e AppErr) AppErr {
    let io = try e is IOErr
    match io {
        case IOErr.file_not_found: IOErr.broken_pipe
        case IOErr.broken_pipe: IOErr.file_not_found
    }
}

fun main() void {
    DebugIntern.print_str(only_io(IOErr.file_not_found).debug_name)
    DebugIntern.print_str(only_io(NetErr.timeout).debug_name)
}
```

```output
test.IOErr.broken_pipe
test.NetErr.timeout
```

**a local enum declared inside a function**

```metall
fun main() void {
    enum Coin(cents U8) U8 = penny(1) | dime(10) | quarter(25)
    DebugIntern.print_int(Coin.quarter.cents.to_int())
    DebugIntern.print_str(Coin.penny.debug_name)
}
```

```output
25
penny
```

**a module constant can read enum associated data**

```metall
enum Level(weight Int) U8 = low(1) | high(9)
let combined Int = Level.low.weight + Level.high.weight

fun main() void {
    DebugIntern.print_int(combined)
}
```

```output
10
```

**Bytes of every length compare equal, and differ if a single byte does**

The bytes are compared in a different way for each range of lengths. The ones in
front of and behind the slices always differ, so a comparison that reads too much
fails too.

```metall
fun main() void {
    mut x = [40 of U8(1)]
    mut y = [40 of U8(1)]
    x[0] = 2
    mut wrong = 0
    for n in 0..35 {
        x[n + 1] = 3
        let a = x[1..n + 1]
        let b = y[1..n + 1]
        if a != b {
            wrong += 1
        }
        for i in 0..n {
            b[i] = 9
            if a == b {
                wrong += 1
            }
            b[i] = 1
        }
        x[n + 1] = 1
    }
    DebugIntern.print_int(wrong)
}
```

```output
0
```

**== and != compare enum values within one family**

```metall
enum Suit U8 = clubs | hearts
enum AppErr U32
enum IOErr AppErr = file_not_found | broken_pipe
enum NetErr AppErr = timeout

fun main() void {
    if Suit.clubs == Suit.clubs { DebugIntern.print_str("eq") }
    if Suit.clubs != Suit.hearts { DebugIntern.print_str("neq") }
    -- a subset value and a root value share a discriminant pool
    let e AppErr = IOErr.broken_pipe
    if e == IOErr.broken_pipe { DebugIntern.print_str("family-eq") }
    if e == NetErr.timeout { DebugIntern.print_str("BAD") } else { DebugIntern.print_str("family-neq") }
}
```

```output
eq
neq
family-eq
family-neq
```

**signed backing: negative discriminants, .tag, and from_tag round-trip**

```metall
use std.enums

enum Cmp I8 = less = -1 | equal = 0 | greater = 1

fun label(c Cmp) Str {
    match c {
        case Cmp.less: "less"
        case Cmp.equal: "equal"
        case Cmp.greater: "greater"
    }
}

fun main() void {
    DebugIntern.print_int(Cmp.less.tag.to_int())
    DebugIntern.print_int(Cmp.greater.tag.to_int())
    DebugIntern.print_str(label(Cmp.less))
    match enums.from_tag.<Cmp>(-1) {
        case None: DebugIntern.print_str("none")
        else c: DebugIntern.print_str(c.debug_name)
    }
    match enums.from_tag.<Cmp>(2) {
        case None: DebugIntern.print_str("out of range")
        else c: DebugIntern.print_str("BAD")
    }
}
```

```output
-1
1
less
less
out of range
```
