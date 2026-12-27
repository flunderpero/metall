# Type Checker Tests

Each case is checked against the minimal prelude. The `types` dump is the
checked statement's HIR node and its type, `error` holds diagnostics, and an
empty `error` fence asserts the case checks clean. A `module` tag parses a
whole module instead of one statement, a `fullprelude` tag checks against the
standard prelude, and the `module.<name>` fences of "## Modules" are further
modules any case may import.

## Literals

**Int literal**

```metall
123
```

```types
IntLit: Int
```

```types:self-host
static test.__stmt.__value Int = 123

fun test.__stmt() void {
}
```

**Str literal**

```metall
"hello"
```

```types
StrLit: Str
```

```types:self-host
static test.__stmt.__value Str = "hello"

fun test.__stmt() void {
}
```

**Bytes literal**

```metall
b"abc"
```

```types
StrLit: []U8
```

```types:self-host
static test.__stmt.__value []U8 = b"abc"

fun test.__stmt() void {
}
```

**Bool literal**

```metall
true
```

```types
BoolLit: Bool
```

```types:self-host
static test.__stmt.__value Bool = true

fun test.__stmt() void {
}
```

**A literal takes the type its binding declares**

```metall
let x U8 = 200
```

```error
```

**A literal that does not fit its declared type is an error**

```metall
let x I8 = 200
```

```error
test.met:1:12: literal 200 out of range for I8
    let x I8 = 200
               ^^^
```

**a literal takes its type from the other operand, whichever side it is on**

A bare number literal falls back to `Int` or `Float` only when nothing else
says otherwise, so an operand carrying a real type fixes the type for both.

```metall module
fun scale(t F32, n U8) void {
    let a = 1.0 - t
    let b = t * 2.0
    let c = 1 + n
    let d = n - 1
    DebugIntern.print_int((a + b).to_int_clamped() + (c + d).to_int())
}

fun main() void {
    scale(F32(0.5), U8(3))
}
```

```error
```

**Arithmetic on literals takes its type from the other operand too**

`1 + 2` on its own is an `Int`. Next to `n` both literals are `U8`, and next
to `t` both float literals are `F32`.

```metall module
fun scale(t F32, n U8) void {
    let a = 1.0 + 0.5 - t
    let b = 1 + 2 + n
    DebugIntern.print_bool(1 + 2 == n)
    DebugIntern.print_bool(1 + 2 < n)
    DebugIntern.print_int(a.to_int_clamped() + b.to_int())
}

fun main() void {
    scale(F32(0.5), U8(3))
}
```

```error
```

**A negated sum of literals takes its type from the other operand**

```metall
{
    let i = I8(-3)
    -(1 + 2) == i
}
```

```error
```

**A literal inside the arithmetic must fit the other operand's type**

```metall
{
    let n = U8(3)
    1 + 300 == n
}
```

```error
test.met:3:9: literal 300 out of range for U8
        let n = U8(3)
        1 + 300 == n
            ^^^
    }
```

**Arithmetic with an operand that names a type keeps that type**

```metall
{
    let n = U8(3)
    1 + U16(2) == n
}
```

```error
test.met:3:5: type mismatch: expected U16, got U8
        let n = U8(3)
        1 + U16(2) == n
        ^^^^^^^^^^^^^^^
    }
```

**Rune literal**

```metall
'a'
```

```error
```

**Rune literal unicode**

```metall
'é'
```

```error
```

## Void

`void` is the type of a statement that produces no value. It is an
ordinary type: it binds, it passes as an argument, and it converges.

**Empty block is void**

```metall
{ }
```

```error
```

**Assign is void**

```metall
{
    mut x = 321
    x = 123
}
```

```error
```

**Discard void**

```metall
_ = void
```

```error
```

**A binding may hold void**

```metall
let x = void
```

```error
```

**Pass void as function argument**

```metall
{
    fun foo(a void) Int { 42 }
    foo(void)
}
```

```error
```

**Return void from function**

```metall
{
    fun foo() void { void }
    foo()
}
```

```error
```

**Void in if-else expression**

```metall
{ let x = if true { void } else { void } }
```

```error
```

**Cannot call method on void**

```metall
{
    fun foo() void {}
    foo().bar()
}
```

```error
test.met:3:5: unknown field or member: bar on void
        fun foo() void {}
        foo().bar()
        ^^^^^^^^^
    }
```

## Constant folding

An enum's associated data becomes a constant table, so its values may not
compute at run time. Arithmetic on numbers is therefore folded here, with the
checked-arithmetic semantics the same expression would have in a function
body: a result that leaves its type is an error rather than a wrap.

**arithmetic on numbers is a constant**

```metall module
enum Tower(speed F32, damage Int, mask U8) U8 =
    | wall(speed = 0.0, damage = 0, mask = 0)
    | cannon(speed = 1.5 / 240.0, damage = -(3 * 10), mask = 1 << 3 | 1)

fun main() void {
    DebugIntern.print_int(Tower.cannon.damage)
}
```

```error
```

**a wrapping operator folds by wrapping**

```metall module
enum Tower(damage I8) U8 = wall(damage = 100 +% 100)

fun main() void {
    DebugIntern.print_int(1)
}
```

```error
```

**A fold that leaves the type's range is an overflow, not a wrap**

```metall module
enum Tower(damage I8) U8 = wall(damage = 100 + 100)

fun main() void {
    DebugIntern.print_int(1)
}
```

```error
test.met:1:42: integer overflow: 200 does not fit I8
    enum Tower(damage I8) U8 = wall(damage = 100 + 100)
                                             ^^^^^^^^^
    
```

**A fold that divides by zero is an error**

```metall module
enum Tower(damage Int) U8 = wall(damage = 1 / 0)

fun main() void {
    DebugIntern.print_int(1)
}
```

```error
test.met:1:43: division by zero
    enum Tower(damage Int) U8 = wall(damage = 1 / 0)
                                              ^^^^^
    
```

**A fold that shifts past the type's width is an error**

```metall module
enum Tower(mask U8) U8 = wall(mask = 1 << 8)

fun main() void {
    DebugIntern.print_int(1)
}
```

```error
test.met:1:38: shift out of range: 8 is not below the 8 bits of U8
    enum Tower(mask U8) U8 = wall(mask = 1 << 8)
                                         ^^^^^^
    
```

**an operator that yields no number is not folded**

The Go compiler folds only arithmetic on numbers. `1 < 2` is as constant as any
sum, but it produces a `Bool`, and folding produces numbers there. So `armed`
is left with a value the table would have to compute at run time, and the Go
compiler refuses it. The compiler in `lib/metall` works `1 < 2` out.

```metall module
enum Tower(armed Bool) U8 = wall(armed = 1 < 2)

fun main() void {
    DebugIntern.print_int(1)
}
```

```error
test.met:1:42: enum associated value must be a constant expression
    enum Tower(armed Bool) U8 = wall(armed = 1 < 2)
                                             ^^^^^
    
```

```error:self-host
```

## Bindings

**A let binds and the value's type flows**

```metall
{
    let x = 1
    x + 2
}
```

```types
Block: Int
```

```types:self-host
static test.__stmt.x Int = 1

fun test.__stmt() void {
    let __value Int = {
        test.__stmt.x + 2
    }
}
```

**A type name is not a value**

`Str` names a type, so reading it as a value is rejected, like `never` is.

```metall
{
    let x = Str
}
```

```error
test.met:2:13: Str is a type, not a value
    {
        let x = Str
                ^^^
    }
```

**A let binding cannot be assigned to**

```metall
{
    let x = 1
    x = 2
}
```

```error
test.met:3:5: cannot assign to immutable x
        let x = 1
        x = 2
        ^
    }
```

**A mut binding can be assigned**

```metall
{
    mut x = 1
    x = 2
}
```

```types
Block: void
```

```types:self-host
fun test.__stmt() void {
    let __value void = {
        mut x Int = 1
        x = 2
    }
}
```

**A let binding cannot be assigned to when its declared type does not exist**

Whether a name may be written to is settled by the `let` or `mut` it was bound
with, not by what it holds. `Nope` does not exist, which is one thing to fix,
and `v` is a `let` whichever type that turns out to be.

```metall
{
    let v Nope = 1
    v = 2
}
```

```error
test.met:2:11: unknown type: Nope
    {
        let v Nope = 1
              ^^^^
        v = 2

test.met:3:5: cannot assign to immutable v
        let v Nope = 1
        v = 2
        ^
    }
```

**A mut binding can be assigned when its declared type does not exist**

`Nope` is the only thing to fix. `v` was bound with `mut`, so writing to it is
allowed and nothing is reported about the assignment.

```metall
{
    mut v Nope = 1
    v = 2
}
```

```error
test.met:2:11: unknown type: Nope
    {
        mut v Nope = 1
              ^^^^
        v = 2
```

**A name nothing binds does not compile**

```metall
missing
```

```error
test.met:1:1: unknown identifier: missing
    missing
    ^^^^^^^
```

**An annotation types the binding even when the value names nothing**

`missing_name` does not exist, but `n` is written as a `Str`, and a binding
takes its type from the annotation rather than from the value. So `n` is a
`Str` on the next line, and passing it where an `Int` belongs is reported as
well. There are two separate things to fix here and both are shown.

```metall
{
    let n Str = missing_name
    DebugIntern.print_int(n)
}
```

```error
test.met:2:17: unknown identifier: missing_name
    {
        let n Str = missing_name
                    ^^^^^^^^^^^^
        DebugIntern.print_int(n)

test.met:3:27: type mismatch: expected Int, got Str
        let n Str = missing_name
        DebugIntern.print_int(n)
                              ^
    }
```

**A name may not be declared twice in one scope**

Shadowing stays legal: an inner block, a function body, or a match arm may
reuse a name the surrounding scope already binds. Two declarations of one name
in ONE scope are a redefinition, and nothing would tell the two bindings apart.

```metall
{
    let x = 123
    let x = 321
}
```

```error
test.met:3:9: symbol already defined: x
        let x = 123
        let x = 321
            ^
    }
```

**A local may shadow the parameter it is computed from**

```metall module
fun scale(n Int) Int {
    let n = n * 2
    n + 1
}

fun main() void {
    DebugIntern.print_int(scale(4))
}
```

```error
```

**A fun literal's body may shadow one of its parameters**

```metall module
fun apply(f fun(Int) Int, v Int) Int {
    f(v)
}

fun main() void {
    let scale = fun (n Int) Int {
        let n = n * 2
        n + 1
    }
    DebugIntern.print_int(apply(scale, 4))
}
```

```error
```

**A fun literal's body may shadow one of its captures**

`let x` reads the captured `Int` and binds a `Bool`, so the return type is what
says which `x` the tail is.

```metall module
fun main() void {
    let x = 10
    let positive = fun [x] () Bool {
        let x = x > 0
        x
    }
    _ = positive()
}
```

```error
```

**Let binding**

```metall
let x = 123
```

```error
```

**Mut binding**

```metall
mut x = 123
```

```error
```

**A `&mut` may be bound where a `&` is declared**

```metall
{
    mut x = 1
    let y &Int = &mut x
}
```

```error
```

**A local is not in scope above its let**

```metall
{
    x
    let x = 123
}
```

```error
test.met:2:5: unknown identifier: x
    {
        x
        ^
        let x = 123
```

**An assignment must give the binding the type it holds**

```metall
{
    mut x = 123
    x = "hello"
}
```

```error
test.met:3:9: type mismatch: expected Int, got Str
        mut x = 123
        x = "hello"
            ^^^^^^^
    }
```

**A let's value must have the type the let declares**

```metall
let x Str = 123
```

```error
test.met:1:13: type mismatch: expected Str, got Int
    let x Str = 123
                ^^^
```

**Assignment needs a name, a field or an element on the left**

```metall
{
    1 = 2
}
```

```error
test.met:2:5: cannot assign to this expression
    {
        1 = 2
        ^
    }
```

## Namespaced members

**A prelude constant resolves through its owner**

```metall
I8.min_value
```

```types
FieldAccess: I8
```

```types:self-host
static test.__stmt.__value I8 = -128

fun test.__stmt() void {
}
```

**A prelude function call with defaulted parameters**

```metall
DebugIntern.print_int(42)
```

```types
Call: void
```

```types:self-host
fun test.__stmt() void {
    let __value void = DebugIntern.print_int(42, 1, true)
}
```

**A named argument fills a later parameter**

```metall
DebugIntern.print_int(42, new_line = false)
```

```types
Call: void
```

```types:self-host
fun test.__stmt() void {
    let __value void = DebugIntern.print_int(42, 1, false)
}
```

**An argument must have its parameter's type**

```metall
DebugIntern.print_str(123)
```

```error
test.met:1:23: type mismatch: expected Str, got Int
    DebugIntern.print_str(123)
                          ^^^
```

**A method call passes the receiver as the first argument**

```metall
{
    struct Foo { one Int }
    fun Foo.get(f Foo) Int { f.one }

    let x = Foo(42)
    x.get()
}
```

```error
```

**A method call's own arguments follow the receiver**

```metall
{
    struct Foo { one Int }
    fun Foo.add(f Foo, n Int) Int { f.one + n }

    let x = Foo(10)
    x.add(5)
}
```

```error
```

**A method declared on `&Foo` is reached through a `&Foo`**

```metall
{
    struct Foo { one Int }
    fun Foo.get(f &Foo) Int { f.one }

    let x = Foo(42)
    let y = &x
    y.get()
}
```

```error
```

**A method may be declared beside the struct it belongs to**

```metall
{
    struct Foo { one Int }
    fun Foo.get(f Foo) Int { f.one }
}
```

```error
```

**A method may be called by naming its owner and passing the receiver**

```metall
{
    struct Foo { one Int }
    fun Foo.get(f Foo) Int { f.one }

    let x = Foo(42)
    Foo.get(x)
}
```

```error
```

**A qualified call takes the receiver first and the arguments after**

```metall
{
    struct Foo { one Int }
    fun Foo.add(f Foo, n Int) Int { f.one + n }

    let x = Foo(10)
    Foo.add(x, 5)
}
```

```error
```

**A struct and its method declared in a function body are reachable there**

```metall
fun ns() Int {
    struct Foo { one Int }
    fun Foo.get(f Foo) Int { f.one }

    let x = Foo(42)
    x.get()
}
```

```error
```

**A method declared in a function body may be called by naming its owner**

```metall
fun ns() Int {
    struct Foo { one Int }
    fun Foo.get(f Foo) Int { f.one }

    let x = Foo(42)
    Foo.get(x)
}
```

```error
```

**A method call may not pass more arguments than the method declares**

```metall
{
    struct Foo { one Int }
    fun Foo.get(f Foo) Int { f.one }

    let x = Foo(42)
    x.get(1, 2)
}
```

```error
test.met:6:5: expected at most 0 arguments, got 2
        let x = Foo(42)
        x.get(1, 2)
        ^^^^^^^^^^^
    }
```

**A method call's argument must have its parameter's type**

```metall
{
    struct Foo { one Int }
    fun Foo.add(f Foo, n Int) Int { f.one + n }

    let x = Foo(42)
    x.add("hello")
}
```

```error
test.met:6:11: type mismatch: expected Int, got Str
        let x = Foo(42)
        x.add("hello")
              ^^^^^^^
    }
```

**A method call must name a member the receiver's type has**

```metall
{
    struct Foo { one Int }
    let x = Foo(42)
    x.nope()
}
```

```error
test.met:4:5: unknown field or member: nope on Foo
        let x = Foo(42)
        x.nope()
        ^^^^^^
    }
```

**A qualified call must name a member the type has**

```metall
{
    struct Foo { one Int }
    Foo.nope(Foo(1))
}
```

```error
test.met:3:5: unknown member: Foo.nope
        struct Foo { one Int }
        Foo.nope(Foo(1))
        ^^^^^^^^
    }
```

**A method taking its receiver by value cannot be called through a reference**

```metall
{
    struct Foo { one Int }
    fun Foo.get(f Foo) Int { f.one }

    let x = Foo(42)
    let y = &x
    y.get()
}
```

```error
test.met:7:5: type mismatch: expected Foo, got &Foo
        let y = &x
        y.get()
        ^
    }
```

**A method taking a reference may be called on the value itself**

```metall
{
    struct Foo { one Int }
    fun Foo.bump(f &mut Foo) void { f.one += 1 }
    fun Foo.read(f &Foo) Int { f.one }

    mut x = Foo(1)
    x.bump()
    x.read()
}
```

```error
```

**A method taking `&mut` cannot be called on a `let` binding**

```metall
{
    struct Foo { one Int }
    fun Foo.bump(f &mut Foo) void { f.one += 1 }

    let x = Foo(1)
    x.bump()
}
```

```error
test.met:6:5: cannot call a method requiring a mutable receiver on an immutable value
        let x = Foo(1)
        x.bump()
        ^
    }
```

**A `&mut` receiver is taken for you, but what it points at must match exactly**

`reset` writes any `AppErr` through `e`, so `e` has to point at storage
holding an `AppErr`. `err` holds an `IOErr`. That is usable wherever an
`AppErr` is read, but it is not what a `&mut AppErr` writes into, so the
reference cannot be taken.

```metall
{
    enum AppErr U32
    enum IOErr AppErr = oops
    enum NetErr AppErr = timeout
    fun AppErr.reset(e &mut AppErr) void { e.* = NetErr.timeout }

    mut err = IOErr.oops
    err.reset()
}
```

```error
test.met:8:5: type mismatch: expected &mut AppErr, got IOErr
        mut err = IOErr.oops
        err.reset()
        ^^^
    }
```

## Control flow

**An if with agreeing branches is an expression**

```metall
{
    let c = true
    let x = if c {
        1
    } else {
        2
    }
    x
}
```

```types
Block: Int
```

```types:self-host
static test.__stmt.c Bool = true
static test.__stmt.x Int = 1

fun test.__stmt() void {
    let __value Int = {
        test.__stmt.x
    }
}
```

**Both branches of an if expression have one type**

```metall
{
    let c = true
    if c {
        1
    } else {
        "one"
    }
}
```

```error
test.met:3:5: branch type mismatch: expected Int, got Str
        let c = true
        if c {
        ^
            1
        } else {
            "one"
        }
        ^
    }
```

**An if without else is held to void**

There is nowhere for a then-branch's value to go when the branch may not run,
so an else-less `if` is a statement. A program that means to throw the value
away says so with `_ =`, the same way any other unread result does.

```metall
{
    let c = true
    if c {
        1
    }
}
```

```error
test.met:3:5: if branch type mismatch: expected void, got Int
        let c = true
        if c {
        ^
            1
        }
        ^
    }
```

**An if without else may discard its branch's value**

```metall
{
    let c = true
    if c {
        _ = 1
    }
}
```

```error
```

**An if with no else is void**

```metall
{
    if true {
    }
}
```

```types
Block: void
```

```types:self-host
fun test.__stmt() void {
    let __value void = {
        if true {
        } else void
    }
}
```

**A void if satisfies a union return**

```metall module
fun res(c Bool) !void {
    if c {
    }
}
```

```error
```

**An else-less if's branch must be void**

```metall module
fun step(c Bool) !void {
    if c {
        5
    }
}

fun main() void {
    match step(true) {
        case void: DebugIntern.print_str("stepped")
        case Err: DebugIntern.print_str("failed")
    }
}
```

```error
test.met:2:5: if branch type mismatch: expected void, got Int
    fun step(c Bool) !void {
        if c {
        ^
            5
        }
        ^
    }
```

**A when behaves like a chain of ifs**

```metall
{
    let a = 1
    when {
        case a > 0: DebugIntern.print_str("pos")
        case a < 0: DebugIntern.print_str("neg")
        else: DebugIntern.print_str("zero")
    }
}
```

```types
Block: void
```

```types:self-host
static test.__stmt.a Int = 1

fun test.__stmt() void {
    let __value void = {
        if test.__stmt.a > 0 {
            DebugIntern.print_str("pos", 1, true)
        } else if test.__stmt.a < 0 {
            DebugIntern.print_str("neg", 1, true)
        } else {
            DebugIntern.print_str("zero", 1, true)
        }
    }
}
```

**break outside a loop does not compile**

```metall
{
    break
}
```

```error
test.met:2:5: break statement outside of loop
    {
        break
        ^^^^^
    }
```

**Code after a return is unreachable**

```metall module
fun foo() Int {
    return 123
    456
}

fun main() void {
    DebugIntern.print_int(foo())
}
```

```error
test.met:3:5: unreachable code
        return 123
        456
        ^^^
    }
```

**Block**

```metall
{
    _ = 123
    "hello"
}
```

```error
```

**Defer block is void**

```metall
{ defer { } }
```

```error
```

**Bool true**

```metall
{ true }
```

```error
```

**Bool false**

```metall
{ false }
```

```error
```

**If then else**

```metall
{
    let x = true
    if x { 42 } else { 123 }
}
```

```error
```

**An if with a []U8 branch and a []mut U8 branch has type []U8**

```metall
{
    let @a = Arena()
    if true { b"ab" } else { @a.slice.<U8>(2, 0) }
}
```

```error
```

**The result is []U8 whichever branch is the mutable one**

```metall
{
    let @a = Arena()
    if true { @a.slice.<U8>(2, 0) } else { b"ab" }
}
```

```error
```

**A branch that returns does not have to agree with the other**

```metall
fun foo() Int { _ = if true { return 123 } else { "hello" } 321 }
```

```error
```

**A branch that breaks does not have to agree with the other**

```metall
fun foo() void { for { _ = if true { break } else { "hello" } } }
```

```error
```

**A branch that continues does not have to agree with the other**

```metall
fun foo() void { for { _ = if true { continue } else { "hello" } } }
```

```error
```

**An if that returns from both branches returns**

```metall
fun foo() Int { if true { return 1 } else { return 2 } }
```

```error
```

**Nested ifs that return from every branch return from all of them**

```metall
fun foo() Int { if true { if false { return 1 } else { return 2 } } else { return 3 } }
```

```error
```

**A nested if that returns from both its branches leaves, like a bare return**

```metall
fun foo(a Int) Int { _ = if true { if a == 0 { return 1 } else { return 2 } } else { "hello" } 321 }
```

```error
```

**An if bound to a name takes the type of the branch that stays**

```metall
fun pick(ok Bool) Int {
    let x = if ok { 42 } else { return 0 }
    x
}
```

```error
```

**A when with an else may be bound to a name**

```metall
{
    let x = false
    let y = true
    let z = when {
        case x: 1
        case y: 2
        else: 3
    }
    z
}
```

```error
```

**A when without an else is void, and a void case satisfies it**

```metall
{
    let x = true
    when {
        case x: void
    }
}
```

```error
```

**A when's cases give []U8 the same way**

```metall
{
    let @a = Arena()
    when {
        case true: @a.slice.<U8>(2, 0)
        else: b"ab"
    }
}
```

```error
```

**A for may take a Bool condition**

```metall
for true { }
```

```error
```

**A for may take no condition**

```metall
for { }
```

```error
```

**A for body is a scope of its own and may shadow**

```metall
{
    let a = 1
    for { let a = "hello" }
}
```

```error
```

**A loop body is held to void**

Nothing reads what a loop body's last expression produces, so a value there
has nowhere to go. That holds for every form of `for`, and each of the three
loops is reported.

```metall
{
    mut n = 0
    for {
        n += 1
        if n > 2 {
            break
        }
        n
    }
    for n < 5 {
        n += 1
        n
    }
    for i in 0..3 {
        i
    }
}
```

```error
test.met:3:5: loop body type mismatch: expected void, got Int
        mut n = 0
        for {
        ^
            n += 1
            if n > 2 {
                break
            }
            n
        }
        ^
        for n < 5 {

test.met:10:5: loop body type mismatch: expected void, got Int
        }
        for n < 5 {
        ^
            n += 1
            n
        }
        ^
        for i in 0..3 {

test.met:14:5: loop body type mismatch: expected void, got Int
        }
        for i in 0..3 {
        ^
            i
        }
        ^
    }
```

**A loop body may discard its last value**

```metall
{
    for i in 0..3 {
        _ = i * 2
    }
}
```

```error
```

**For in range**

```metall
{ for x in 0..10 { } }
```

```error
```

**A range may be bound to a name**

```metall
{
    let r = 0..4
    r
}
```

```error
```

**For in range inclusive**

```metall
{ for x in 0..=9 { } }
```

```error
```

**For in range with break**

```metall
{ for x in 0..10 { if x == 5 { break } } }
```

```error
```

**For in range binding is Int**

```metall
{ for x in 0..10 { let y = x + 1 } }
```

```error
```

**A for-in binding may shadow a name from outside the loop**

```metall
{
    let i = 0
    for i in 0..1 { }
}
```

```error
```

**A for-in body may shadow the loop's own binding**

```metall
{
    for x in 0..3 {
        let x = x * 2
        let y = x
    }
}
```

```error
```

**For in slice binding is the element type**

```metall
{ for x in ["a", "b"] { let y = x } }
```

```error
```

**For in slice with index binds element and Int**

```metall
{ for x, i in [10, 20] { let y = x + i } }
```

```error
```

**For in over a slice value**

```metall
{
    let s = [1, 2, 3][..]
    for x in s { let y = x + 1 }
}
```

```error
```

**A range walk may bind an index beside the element**

```metall
{ for x, i in 0..10 { } }
```

```error
```

**For in by reference binds an immutable ref**

```metall
{ for &x in [1, 2, 3] { let y = x } }
```

```error
```

**For in by mutable reference over a mutable slice**

```metall
{
    mut arr = [1, 2, 3]
    for &mut x in arr[..] { let y = x }
}
```

```error
```

**For in mutable reference over a mutable array binds an &mut element**

```metall
{
    mut arr = [1, 2, 3]
    for &mut x in arr { let y = x }
}
```

```error
```

**A try may be a function's last expression**

```metall module
fun foo() Result<void> {
    try Result<void>(void)
}
fun main() void {}
```

```error
```

**`try` may only be written inside a function**

```metall module
let x = try 1
```

```error
test.met:1:9: try outside of a function
    let x = try 1
            ^^^^^
```

**panic has type never**

```metall
panic("boom")
```

```error
```

**An expression that is not the block's result must be discarded**

```metall
{
    let x = false
    when {
        case x: 1
        else: 2
    }
    42
}
```

```error
test.met:3:5: expression result of type Int is unused, assign to _ to discard
        let x = false
        when {
        ^
            case x: 1
            else: 2
        }
        ^
        42
```

**A defer block may not yield a value**

```metall
{ defer { 1 } }
```

```error
test.met:1:3: defer block must not yield a value, got Int
    { defer { 1 } }
      ^^^^^^^^^^^
```

**A defer block may not return**

```metall module
fun main() void {
    defer { return void }
}
```

```error
test.met:2:5: defer block cannot transfer control: no return, break, continue, or try
    fun main() void {
        defer { return void }
        ^^^^^^^^^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:2:13: cannot return from a defer
    fun main() void {
        defer { return void }
                ^^^^^^^^^^^
    }
```

**A defer block may not use try**

The body of a defer is written like any other block and is read like any
other, so both mistakes in this one are reported: `try` leaves the block, and
what it would leave with is an `Err` that `main` does not return.

```metall module
fun fallible() !Int {
    5
}

fun main() void {
    defer { _ = try fallible() }
}
```

```error
test.met:6:5: defer block cannot transfer control: no return, break, continue, or try
    fun main() void {
        defer { _ = try fallible() }
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }

test.met:6:17: type mismatch: expected void, got Err
    fun main() void {
        defer { _ = try fallible() }
                    ^^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:6:17: cannot return from a defer: a `try` without an `else` returns the failure
    fun main() void {
        defer { _ = try fallible() }
                    ^^^^^^^^^^^^^^
    }
```

**A defer block may not break the loop around it**

```metall module
fun main() void {
    for {
        defer { break }
    }
}
```

```error
test.met:3:9: defer block cannot transfer control: no return, break, continue, or try
        for {
            defer { break }
            ^^^^^^^^^^^^^^^
        }
```

```error:self-host
test.met:3:17: cannot break from a defer
        for {
            defer { break }
                    ^^^^^
        }
```

**A break inside a loop written in a defer block stays inside that loop**

```metall module
fun main() void {
    defer { for { break } }
}
```

```error
```

**A break in what a for-in iterates leaves the loop around the defer**

`try xs() else { break }` is evaluated before the loop starts, so the break
leaves the `for` around the defer block, not the loop it stands in front of.

```metall module
fun xs() ?[]Int {
    None()
}

fun main() void {
    for {
        defer { for x in try xs() else { break } { } }
    }
}
```

```error
test.met:7:9: defer block cannot transfer control: no return, break, continue, or try
        for {
            defer { for x in try xs() else { break } { } }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
```

```error:self-host
test.met:7:42: cannot break from a defer
        for {
            defer { for x in try xs() else { break } { } }
                                             ^^^^^
        }
```

**A return nested in an if still leaves the defer block**

```metall module
fun pick(ok Bool) void {
    defer {
        if ok { return void }
        DebugIntern.print_int(1)
    }
}
```

```error
test.met:2:5: defer block cannot transfer control: no return, break, continue, or try
    fun pick(ok Bool) void {
        defer {
        ^
            if ok { return void }
            DebugIntern.print_int(1)
        }
        ^
    }
```

```error:self-host
test.met:3:17: cannot return from a defer
        defer {
            if ok { return void }
                    ^^^^^^^^^^^
            DebugIntern.print_int(1)
```

**A return inside a closure written in a defer block returns from the closure**

```metall module
fun main() void {
    defer {
        let g = fun() void { return void }
        g()
    }
}
```

```error
```

**A when without else is held to void, like an if**

```metall
{
    let x = true
    when {
        case x: 42
    }
}
```

```error
test.met:3:5: if branch type mismatch: expected void, got Int
        let x = true
        when {
        ^
            case x: 42
        }
        ^
    }
```

**A when with no else is void**

```metall module
union Blank = void | Int

fun res(c Bool) !void {
    when {
        case c:
            DebugIntern.print_str("stepped")
    }
}

fun blank(c Bool) Blank {
    when {
        case c:
    }
}

fun main() void {
    match res(true) {
        case void: DebugIntern.print_str("res void")
        case Err: DebugIntern.print_str("res err")
    }
    match blank(false) {
        case void: DebugIntern.print_str("blank void")
        case Int: DebugIntern.print_str("blank int")
    }
}
```

```error
```

**Every case of a when yields one type**

The first case fixes the type the rest are held to. `case y` yields a `Str`
where `case x` yielded an `Int`, and once two cases disagree the `when` has no
type left for `else: 3` to be measured against, so only that one is reported.

```metall
{
    let x = false
    let y = true
    when {
        case x: 1
        case y: "hello"
        else: 3
    }
}
```

```error
test.met:4:5: branch type mismatch: expected Str, got Int
        let y = true
        when {
        ^
            case x: 1
            case y: "hello"
            else: 3
        }
        ^
    }
```

```error:self-host
test.met:4:5: branch type mismatch: expected Int, got Str
        let y = true
        when {
        ^
            case x: 1
            case y: "hello"
            else: 3
        }
        ^
    }
```

**for-in needs a next on whatever it walks**

```metall
{ for x in 0 { } }
```

```error
test.met:1:12: unknown field: Int.next
    { for x in 0 { } }
               ^
```

```error:self-host
test.met:1:12: type Int does not satisfy shape Iter: missing method next
    { for x in 0 { } }
               ^
```

**An unknown iterand does not hide the errors inside the loop body**

`zzz_missing` does not exist, so there is nothing for the loop to walk.
`zzz_other` does not exist either, and that is a separate mistake written
inside the body, so both are reported, exactly as they are in the two branches
of an `if`.

```metall
{
    for x in zzz_missing {
        let q = zzz_other
    }
}
```

```error
test.met:2:14: unknown identifier: zzz_missing
    {
        for x in zzz_missing {
                 ^^^^^^^^^^^
            let q = zzz_other

test.met:3:17: unknown identifier: zzz_other
        for x in zzz_missing {
            let q = zzz_other
                    ^^^^^^^^^
        }
```

**for-in over an expression that transfers control has nothing to walk**

Whatever is written after `in` has to hand the loop something to walk.
`panic("boom")` has type `never` and control leaves before the loop starts, so
there is no element for `x` to name.

```metall
{ for x in panic("boom") { } }
```

```error
test.met:1:12: cannot iterate over never: control leaves before there is anything to iterate
    { for x in panic("boom") { } }
               ^^^^^^^^^^^^^
```

**A namespaced constant named next does not make a type iterable**

A loop needs a `next` fun. `C.next` is a constant that happens to have the
name, so `C` is no more iterable than a type with no `next` at all.

```metall
{
    struct C { n Int }
    let C.next = 1
    for x in C(0) { }
}
```

```error
test.met:4:14: unknown field: C.next
        let C.next = 1
        for x in C(0) { }
                 ^^^^
    }
```

```error:self-host
test.met:4:14: type C does not satisfy shape Iter: missing method next
        let C.next = 1
        for x in C(0) { }
                 ^^^^
    }
```

**A loop over a `&mut` to an iterator is allowed**

```metall
{
    mut r = 0..3
    let p = &mut r
    for x in p { }
}
```

```error
```

**A loop over a `&` to an iterator is refused if `next` takes a `&mut`**

```metall
{
    let r = 0..3
    let p = &r
    for x in p { }
}
```

```error
test.met:4:14: cannot iterate over immutable Range: its next() takes a &mut Range
        let p = &r
        for x in p { }
                 ^
    }
```

**A loop over an immutable iterator is refused if `next` takes a `&mut`**

The loop calls `next()` on `r` itself, so the same rule applies as for `r.next()`.

```metall
{
    let r = 0..3
    for x in r { }
}
```

```error
test.met:3:14: cannot iterate over immutable Range: its next() takes a &mut Range
        let r = 0..3
        for x in r { }
                 ^
    }
```

**A loop over an immutable iterator is allowed if `next` takes a `&`**

```metall
{
    struct Shared { n &mut Int }
    fun Shared.next(s &Shared) ?Int { None() }
    mut n = 0
    let s = Shared(&mut n)
    for x in s { }
}
```

```error
```

**A loop over a reference to an iterator is refused if `next` takes the iterator by value**

```metall
{
    struct Always { n Int }
    fun Always.next(a Always) ?Int { a.n }
    let a = Always(1)
    let p = &a
    for x in p { }
}
```

```error
test.met:6:14: type mismatch: expected Always, got &Always
        let p = &a
        for x in p { }
                 ^
    }
```

```error:self-host
test.met:6:14: type Always does not satisfy shape Iter: method next has signature fun(Always) Option<Int>, expected fun(&mut Always) Option<Int>
        let p = &a
        for x in p { }
                 ^
    }
```

**For in over an iterator binds the element type**

```metall
{
    struct Counter { n Int }
    fun Counter.next(c &mut Counter) ?Int { None() }
    for x in Counter(0) { let y Str = x }
}
```

```error
test.met:4:39: type mismatch: expected Str, got Int
        fun Counter.next(c &mut Counter) ?Int { None() }
        for x in Counter(0) { let y Str = x }
                                          ^
    }
```

**For in over a generic iterator binds the element type of that instance**

`Bin.next` is written once, and what it yields follows from the `Bin` being
iterated. A `Bin<Int>` yields `Int`, so binding `n` to a `Str` is a
mismatch.

```metall
{
    struct Bin<T> { item T }
    fun Bin.next(b &mut Bin) ?T { b.item }
    for n in Bin<Int>(1) { let y Str = n }
}
```

```error
test.met:4:40: type mismatch: expected Str, got Int
        fun Bin.next(b &mut Bin) ?T { b.item }
        for n in Bin<Int>(1) { let y Str = n }
                                           ^
    }
```

**Two instances of one generic iterator iterate in one program**

Both loops run the same `next`, one over `Int` and one over `Str`, and each
binds the type its own `Bin` holds.

```metall
{
    struct Bin<T> { item T }
    fun Bin.next(b &mut Bin) ?T { b.item }

    for n in Bin<Int>(1) { let x Int = n }
    for s in Bin<Str>("a") { let y Str = s }
}
```

```error
```

**An iterator's next() returns an optional, never a plain value**

```metall
{
    struct C { n Int }
    fun C.next(c &mut C) Int { 1 }
    for x in C(0) { }
}
```

```error
test.met:4:14: cannot iterate over C: its next() must return an optional ?T
        fun C.next(c &mut C) Int { 1 }
        for x in C(0) { }
                 ^^^^
    }
```

```error:self-host
test.met:4:14: type C does not satisfy shape Iter: method next has signature fun(&mut C) Int, expected fun(&mut C) Option<T>
        fun C.next(c &mut C) Int { 1 }
        for x in C(0) { }
                 ^^^^
    }
```

**An unknown parameter type does not change how many parameters next() has**

`Nope` does not exist, which is one thing to fix. How many parameters `C.next`
takes is written in its parameter list all the same, and a loop calls `next`
with the iterator and nothing else, so `step` is a second thing to fix. Both
are reported.

```metall
{
    struct C { n Int }
    fun C.next(c &mut C, step Nope) ?Int { None() }
    for x in C(0) { }
}
```

```error
test.met:3:31: unknown type: Nope
        struct C { n Int }
        fun C.next(c &mut C, step Nope) ?Int { None() }
                                  ^^^^
        for x in C(0) { }

test.met:4:14: cannot iterate over C: its next() must take exactly one parameter, the iterator
        fun C.next(c &mut C, step Nope) ?Int { None() }
        for x in C(0) { }
                 ^^^^
    }
```

**A union shaped like an optional is not an optional**

Only `?T` says which variant carries the element. `My` has an `Int` variant
and a `None` variant just as an optional does, but nothing marks the `Int`
as the payload, so the loop has no element to bind.

```metall
{
    union My = Int | None
    struct C { n Int }
    fun C.next(c &mut C) My { None() }

    for x in C(0) { }
}
```

```error
test.met:6:14: cannot iterate over C: its next() must return an optional ?T
    
        for x in C(0) { }
                 ^^^^
    }
```

```error:self-host
test.met:6:14: type C does not satisfy shape Iter: method next has signature fun(&mut C) My, expected fun(&mut C) Option<T>
    
        for x in C(0) { }
                 ^^^^
    }
```

**For in accepts a next() that takes its iterator by value**

`next` may take the iterator by value rather than by reference. Each call then
gets its own copy, so such a loop never advances and runs forever. That is the
program's business, not a type error.

```metall
{
    struct Always {
        n Int
    }

    fun Always.next(a Always) ?Int { a.n }

    for x in Always(1) { }
}
```

```error
```

```error:self-host
test.met:8:14: type Always does not satisfy shape Iter: method next has signature fun(Always) Option<Int>, expected fun(&mut Always) Option<Int>
    
        for x in Always(1) { }
                 ^^^^^^^^^
    }
```

**next() takes the iterator and nothing else, default or not**

The loop calls `next()` with the iterator alone, so a second parameter puts
`C` out of reach even when that parameter has a default an ordinary call would
have filled in.

```metall
{
    struct C { n Int }
    fun C.next(c &mut C, step Int = 1) ?Int { None() }
    for x in C(0) { }
}
```

```error
test.met:4:14: cannot iterate over C: its next() must take exactly one parameter, the iterator
        fun C.next(c &mut C, step Int = 1) ?Int { None() }
        for x in C(0) { }
                 ^^^^
    }
```

```error:self-host
test.met:4:14: type C does not satisfy shape Iter: method next has signature fun(&mut C, Int) Option<Int>, expected fun(&mut C) Option<Int>
        fun C.next(c &mut C, step Int = 1) ?Int { None() }
        for x in C(0) { }
                 ^^^^
    }
```

**For in over an iterator cannot bind a reference**

```metall
{
    struct Counter { n Int }
    fun Counter.next(c &mut Counter) ?Int { None() }
    for &x in Counter(0) { }
}
```

```error
test.met:4:5: for-in over an iterator cannot bind a reference; have next() yield one
        fun Counter.next(c &mut Counter) ?Int { None() }
        for &x in Counter(0) { }
        ^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A loop over a nocopy iterator does not move the iterator**

```metall
{
    nocopy struct Counter { n Int }
    fun Counter.next(c &mut Counter) ?Int { None() }
    mut c = Counter(0)
    for x in c { }
    for x in c { }
}
```

```error
```

**A loop over a nocopy iterator that was moved is refused**

```metall
{
    nocopy struct Counter { n Int }
    fun Counter.next(c &mut Counter) ?Int { None() }
    mut c = Counter(0)
    let moved = c
    for x in c { }
}
```

```error
test.met:6:14: `c` cannot be used: its value was moved
        let moved = c
        for x in c { }
                 ^
    }
    test.met:5:17: moved here
            let moved = c
                        ^
```

**A loop over a nocopy iterator is refused if `next` takes the iterator by value**

Every call of `next()` would get a copy of the iterator.

```metall
{
    nocopy struct Counter { n Int }
    fun Counter.next(c Counter) ?Int { None() }
    for x in Counter(0) { }
}
```

```error
test.met:4:14: cannot iterate over nocopy iterator Counter: its next() takes it by value
        fun Counter.next(c Counter) ?Int { None() }
        for x in Counter(0) { }
                 ^^^^^^^^^^
    }
```

```error:self-host
test.met:4:14: type Counter does not satisfy shape Iter: method next has signature fun(Counter) Option<Int>, expected fun(&mut Counter) Option<Int>
        fun Counter.next(c Counter) ?Int { None() }
        for x in Counter(0) { }
                 ^^^^^^^^^^
    }
```

**`for &mut` needs a mutable slice**

```metall
{ for &mut x in [1, 2, 3][..] { } }
```

```error
test.met:1:3: `for &mut` requires a mutable slice ([]mut T) or a mutable array, got []Int
    { for &mut x in [1, 2, 3][..] { } }
      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**`for &mut` over a let-bound array is an error**

```metall
{
    let arr = [1, 2, 3]
    for &mut x in arr { }
}
```

```error
test.met:3:5: `for &mut` requires a mutable slice ([]mut T) or a mutable array, got [3]Int
        let arr = [1, 2, 3]
        for &mut x in arr { }
        ^^^^^^^^^^^^^^^^^^^^^
    }
```

**A range's binding cannot be taken by reference**

```metall
{ for &x in 0..3 { } }
```

```error
test.met:1:3: for-in over an iterator cannot bind a reference; have next() yield one
    { for &x in 0..3 { } }
      ^^^^^^^^^^^^^^^^^^
```

**code after panic is unreachable**

```metall
{
    mut x = 12
    panic("boom")
    x = x + 1
}
```

```error
test.met:4:5: unreachable code
        panic("boom")
        x = x + 1
        ^^^^^^^^^
    }
```

**An if condition must be a Bool**

```metall
{ if 123 { } }
```

```error
test.met:1:6: type mismatch: expected Bool, got Int
    { if 123 { } }
         ^^^
```

**A for loop's condition must be a Bool**

```metall
for 123 {}
```

```error
test.met:1:5: type mismatch: expected Bool, got Int
    for 123 {}
        ^^^
```

**A loop over a range needs both bounds**

An open range leaves its end to whoever consumes it, which only a subslice
does. A loop has no end to stop at.

```metall
{
    for i in 0.. { }
}
```

```error
test.met:2:14: for-in range requires both lower and upper bound
    {
        for i in 0.. { }
                 ^^^
    }
```

**A range bound must be an Int**

```metall
{ for x in "a".."z" {} }
```

```error
test.met:1:12: range bound must be Int, got Str
    { for x in "a".."z" {} }
               ^^^
test.met:1:17: range bound must be Int, got Str
    { for x in "a".."z" {} }
                    ^^^
```

**A for-in binding cannot be assigned to**

```metall
{ for x in 0..10 { x = 5 } }
```

```error
test.met:1:20: cannot assign to immutable x
    { for x in 0..10 { x = 5 } }
                       ^
```

**continue outside a loop does not compile**

```metall
{ continue }
```

```error
test.met:1:3: continue statement outside of loop
    { continue }
      ^^^^^^^^
```

## Operators

An operator has a domain, and an operand outside it is an error. The left
operand comes first and the right one is checked against it, so a left operand
the operator has no meaning for explains the whole expression.

**`==` does not take a struct**

```metall
{
    struct Point { x Int y Int }
    Point(1, 2) == Point(1, 2)
}
```

```error
test.met:3:5: type mismatch: binary operation '==' expects an integer, float, Bool, enum, Str, or a slice or array of those, got Point
        struct Point { x Int y Int }
        Point(1, 2) == Point(1, 2)
        ^^^^^^^^^^^
    }
```

**Equality also accepts an enum, ordering does not**

```metall module
enum Color U8 = red | green

fun main() void {
    DebugIntern.print_bool(Color.red == Color.green)
}
```

```error
```

**== on Str**

```metall
"hello" == "world"
```

```error
```

**!= on Str**

```metall
"hello" != "world"
```

```error
```

**== on a slice**

```metall
[1, 2][..] == [1, 2][..]
```

```error
```

**== on an array**

```metall
[1, 2] == [1, 2]
```

```error
```

**A slice of Str compares, because a Str does**

```metall
["a", "b"][..] == ["a", "b"][..]
```

```error
```

**An array of slices compares, because a slice of Int does**

```metall
[[1, 2][..], [3][..]] == [[1, 2][..], [3][..]]
```

```error
```

**An array literal on the left takes its element type from the right operand**

`[1, 2]` on its own is a `[2]Int`. Next to `bytes` its elements are `U8`.

```metall
{
    let bytes = [U8(1), 2]
    [1, 2] == bytes
}
```

```error
```

**An array literal of array literals on the left takes its element type too**

```metall
{
    let grid = [[U8(1), 2], [3, 4]]
    [[1, 2], [3, 4]] == grid
}
```

```error
```

**A filled array on the left takes its element type from the right operand**

```metall
{
    let bytes = [U8(1), 1]
    [2 of 1] == bytes
}
```

```error
```

**The empty slice on the left takes its type from the right operand**

```metall
{
    let bytes = [U8(1), 2][..]
    [] == bytes
}
```

```error
```

**A sliced array literal takes its element type from the other operand, whichever side it is on**

```metall module
fun same(bytes []U8) void {
    DebugIntern.print_bool([1, 2][..] == bytes)
    DebugIntern.print_bool(bytes == [1, 2][..])
}

fun main() void {
    same([U8(1), 2][..])
}
```

```error
```

**An array literal whose first element names a type keeps that type**

```metall
{
    let bytes = [U8(1), 2]
    [U16(1), 2] == bytes
}
```

```error
test.met:3:5: type mismatch: expected [2]U16, got [2]U8
        let bytes = [U8(1), 2]
        [U16(1), 2] == bytes
        ^^^^^^^^^^^^^^^^^^^^
    }
```

**A slice of structs does not compare, because a struct does not**

```metall
{
    struct Point { x Int y Int }
    [Point(1, 2)][..] == [Point(1, 2)][..]
}
```

```error
test.met:3:5: type mismatch: binary operation '==' expects an integer, float, Bool, enum, Str, or a slice or array of those, got []Point
        struct Point { x Int y Int }
        [Point(1, 2)][..] == [Point(1, 2)][..]
        ^^^^^^^^^^^^^^^^^
    }
```

**An array of references does not compare, because a reference does not**

```metall
{
    let x = 1
    [&x] == [&x]
}
```

```error
test.met:3:5: type mismatch: binary operation '==' expects an integer, float, Bool, enum, Str, or a slice or array of those, got [1]&Int
        let x = 1
        [&x] == [&x]
        ^^^^
    }
```

**A type parameter has no `==`, so a slice of it has none either**

```metall
fun same<T>(a []T, b []T) Bool { a == b }
```

```error
test.met:1:34: type mismatch: binary operation '==' expects an integer, float, Bool, enum, Str, or a slice or array of those, got []T
    fun same<T>(a []T, b []T) Bool { a == b }
                                     ^
```

**A type parameter whose constraint does not exist is reported once**

`Nope` might have been a constraint that gives `T` a `==`, so `a == b` has
nothing more to say.

```metall
fun same<T Nope>(a T, b T) Bool { a == b }
```

```error
test.met:1:12: unknown type: Nope
    fun same<T Nope>(a T, b T) Bool { a == b }
               ^^^^
```

**A slice whose element type does not exist is reported once**

`Nope` does not exist, and that is the whole story. It might have been a type
`==` takes, so `a == a` has nothing more to say.

```metall
fun same(a []Nope) Bool { a == a }
```

```error
test.met:1:14: unknown type: Nope
    fun same(a []Nope) Bool { a == a }
                 ^^^^
```

**Arrays of different lengths are different types and do not compare**

```metall
[1, 2] == [1, 2, 3]
```

```error
test.met:1:1: type mismatch: expected [2]Int, got [3]Int
    [1, 2] == [1, 2, 3]
    ^^^^^^^^^^^^^^^^^^^
```

**An array does not compare with a slice**

```metall
[1, 2] == [1, 2][..]
```

```error
test.met:1:1: type mismatch: expected [2]Int, got []Int
    [1, 2] == [1, 2][..]
    ^^^^^^^^^^^^^^^^^^^^
```

**Ordering does not take a Str**

```metall
"hello" < "world"
```

```error
test.met:1:1: type mismatch: binary operation '<' expects an integer or float, got Str
    "hello" < "world"
    ^^^^^^^
```

**Modulo and the bitwise operators need integers**

```metall
1.5 % 2.0
```

```error
test.met:1:1: type mismatch: binary operation '%' expects an integer, got Float
    1.5 % 2.0
    ^^^
```

**Unary minus needs a signed integer or a float**

```metall
-U8(5)
```

```error
test.met:1:2: type mismatch: unary minus expects a signed integer or float, got U8
    -U8(5)
     ^^^^^
```

**Bitwise not needs an integer**

```metall
~true
```

```error
test.met:1:2: type mismatch: bitwise NOT expects an integer, got Bool
    ~true
     ^^^^
```

**Int +**

```metall
1 + 2
```

```error
```

**Int -**

```metall
1 - 2
```

```error
```

**Int star**

```metall
1 * 2
```

```error
```

**Int /**

```metall
1 / 2
```

```error
```

**Int %**

```metall
1 % 2
```

```error
```

**< on int**

```metall
1 < 2
```

```error
```

**<= on int**

```metall
1 <= 2
```

```error
```

**> on int**

```metall
1 > 2
```

```error
```

**>= on int**

```metall
1 >= 2
```

```error
```

**== on int**

```metall
1 == 2
```

```error
```

**!= on int**

```metall
1 != 2
```

```error
```

**== on bool**

```metall
true == true
```

```error
```

**!= on bool**

```metall
true != true
```

```error
```

**And, not, or**

```metall
true and false or not true
```

```error
```

**Float literal defaults to Float**

```metall
3.14
```

```error
```

**Float +**

```metall
1.5 + 2.5
```

```error
```

**Float /**

```metall
3.0 / 2.0
```

```error
```

**Float < yields Bool**

```metall
1.5 < 2.5
```

```error
```

**A minus in front of a float literal is part of the literal**

```metall
-1.5
```

```error
```

**Float == yields Bool**

```metall
1.5 == 1.5
```

```error
```

**F32 via constructor narrows the literal**

```metall
F32(1.5)
```

```error
```

**A float literal takes F32 from the other operand**

```metall
F32(1.5) + 2.5
```

```error
```

**Arithmetic on float literals takes the F32 the binding declares**

```metall
{
    let x F32 = 1.0 + 2.0
}
```

```error
```

**A negative float literal takes the F32 the binding declares**

```metall
{
    let x F32 = -1.5
}
```

```error
```

**Negating an F32 gives an F32**

```metall
{
    let x F32 = 1.5
    let y F32 = -x
}
```

```error
```

**Nested arithmetic on float literals takes the F32 the binding declares**

```metall
{
    let x F32 = 1.0 + (2.0 + 3.0)
}
```

```error
```

**Arithmetic on integer literals takes the U8 the binding declares**

```metall
{
    let x U8 = 1 + 2
}
```

```error
```

**a rune literal takes the other operand's integer type**

```metall
{
    let byte = U8(32)
    ' ' == byte
}
```

```error
```

**A number literal takes the type of the value in an optional**

```metall module
fun foo() void {
    let x ?U8 = 7
    let y ?F32 = 1.5
    let z ?U8 = 'a'
}
```

```error
```

**Arithmetic on number literals takes the type of the value in an optional**

```metall module
fun foo() void {
    let x ?I8 = -(7 + 1)
}
```

```error
```

**An array literal takes the type of the value in an optional**

```metall module
fun foo() void {
    let x ?[2]U8 = [1, 2]
    let y ?[]U8 = [1, 2][..]
    let z ?[]U8 = []
}
```

```error
```

**A number literal that does not fit the type in the optional does not compile**

```metall module
fun foo() void {
    let x ?U8 = 300
}
```

```error
test.met:2:17: literal 300 out of range for U8
    fun foo() void {
        let x ?U8 = 300
                    ^^^
    }
```

**A number literal is an Int if Int is a variant of the union**

```metall module
union Foo = U8 | Int
fun foo() void {
    let x Foo = 300
}
```

```error
```

**A number literal for a union with two other integer types does not compile**

```metall module
union Foo = U8 | U16
fun foo() void {
    let x Foo = 7
}
```

```error
test.met:3:17: type mismatch: expected Foo, got Int
    fun foo() void {
        let x Foo = 7
                    ^
    }
```

**Integer literals stay integers whatever float the binding declares**

```metall
{
    let x F32 = 5 + 3
}
```

```error
test.met:2:17: type mismatch: expected F32, got Int
    {
        let x F32 = 5 + 3
                    ^^^^^
    }
```

**`+=` needs an integer or a float**

```metall
{
    mut s = "hi"
    s += "x"
}
```

```error
test.met:3:5: type mismatch: binary operation '+' expects an integer or float, got Str
        mut s = "hi"
        s += "x"
        ^
    }
```

**`+=` holds the right operand to the binding's type**

```metall
{
    mut x = 1
    x += "no"
}
```

```error
test.met:3:10: type mismatch: expected Int, got Str
        mut x = 1
        x += "no"
             ^^^^
    }
```

**`+=` cannot be used on a let binding**

```metall
{
    let x = 1
    x += 2
}
```

```error
test.met:3:5: cannot assign to immutable x
        let x = 1
        x += 2
        ^
    }
```

**The right operand of `+` is held to the left one's type**

```metall
1 + "hello"
```

```error
test.met:1:1: type mismatch: expected Int, got Str
    1 + "hello"
    ^^^^^^^^^^^
```

**`and` takes Bool operands**

```metall
true and 123
```

```error
test.met:1:10: type mismatch: expected Bool, got Int
    true and 123
             ^^^
```

**`not` takes a Bool**

```metall
not 123
```

```error
test.met:1:5: type mismatch: expected Bool, got Int
    not 123
        ^^^
```

**A U8 and an Int do not mix, even when the Int came from a literal**

```metall
{
    let x = 123
    U8(1) + x
}
```

```error
test.met:3:5: type mismatch: expected U8, got Int
        let x = 123
        U8(1) + x
        ^^^^^^^^^
    }
```

**A Float has no bitwise and**

```metall
1.5 & 2.0
```

```error
test.met:1:1: type mismatch: binary operation '&' expects an integer, got Float
    1.5 & 2.0
    ^^^
```

**Float and F32 do not mix**

```metall
{
    let x F32 = 1.5
    let y = 2.5
    x + y
}
```

```error
test.met:4:5: type mismatch: expected F32, got Float
        let y = 2.5
        x + y
        ^^^^^
    }
```

## Functions

**A module with main checks end to end**

```metall module
fun main() void {
    let greeting = "hello"
    DebugIntern.print_str(greeting)
}
```

```error
```

**A body's result is held to the declared return type**

```metall module
fun answer() Int {
    "forty-two"
}
```

```error
test.met:2:5: type mismatch: expected Int, got Str
    fun answer() Int {
        "forty-two"
        ^^^^^^^^^^^
    }
```

**Methods resolve and chain on the receiver**

```metall
1.to_u8_wrapping().to_u16()
```

```types
Call: U16
```

```types:self-host
fun test.__stmt() void {
    let __value U16 = U8.to_u16(Int.to_u8_wrapping(1))
}
```

**A program may call its own functions and the prelude's**

```metall module
fun twice(x Int) Int {
    x + x
}

fun main() void {
    DebugIntern.print_int(twice(21))
}
```

```error
```

**`main` cannot be generic**

```metall module
fun main<T>() void {
}
```

```error
test.met:1:10: main function cannot be generic
    fun main<T>() void {
             ^
    }
```

**The entry point takes no arguments and returns void or !void**

The startup code passes nothing and turns the result into an exit status.

```metall module
fun main(a Int, b Str) Int { 0 }
```

```error
test.met:1:10: main function cannot take arguments
    fun main(a Int, b Str) Int { 0 }
             ^^^^^^^^^^^^
test.met:1:24: main function must return void or !void
    fun main(a Int, b Str) Int { 0 }
                           ^^^
```

**main takes no arguments and returns void or !void even when its return type
does not exist**

`Nope` does not exist. The parameters are written beside the return type rather
than inside it, so `a` and `b` are reported all the same. `void` and `!void`
are the only return types `main` may have, and neither of the two is written as
a name, so `Nope` is not one of them whatever it was meant to be.

```metall module
fun main(a Int, b Str) Nope {
    0
}
```

```error
test.met:1:24: unknown type: Nope
    fun main(a Int, b Str) Nope {
                           ^^^^
        0

test.met:1:10: main function cannot take arguments
    fun main(a Int, b Str) Nope {
             ^^^^^^^^^^^^
        0

test.met:1:24: main function must return void or !void
    fun main(a Int, b Str) Nope {
                           ^^^^
        0
```

**main may not return a reference, whatever it refers to**

`&Nope` is a reference whatever `Nope` turns out to be, and a reference is
neither `void` nor `!void`. `Nope` not existing therefore changes nothing about
the return types `main` is held to. `1` is not a reference either, so all three
messages are reported, and each names the type the way it was written.

```metall module
fun main() &Nope {
    1
}
```

```error
test.met:1:13: unknown type: Nope
    fun main() &Nope {
                ^^^^
        1

test.met:1:12: main function must return void or !void
    fun main() &Nope {
               ^^^^^
        1

test.met:2:5: type mismatch: expected &Nope, got Int
    fun main() &Nope {
        1
        ^
    }
```

**A method may not be named like a field of its owner**

A member and a field are both reached as `f.value`, so one name cannot mean
both. Every enum has a `debug_name`, which makes that name a field too.

```metall module
struct Foo { value Int }

fun Foo.value(f Foo) Int { f.value }

fun main() void {}
```

```error
test.met:3:5: method name conflicts with field: test.Foo.value
    
    fun Foo.value(f Foo) Int { f.value }
        ^^^^^^^^^
```

**A method needs a receiver type that exists**

```metall
{
    fun Foo.bar() void {}
}
```

```error
test.met:2:9: method receiver type not found: Foo
    {
        fun Foo.bar() void {}
            ^^^^^^^
    }
```

**A parameter whose type does not exist does not silence the body**

`Nope` does not exist, so `items` has no type. The statements in the body are
written independently of the header, so the unknown name and the `Str` binding
holding an `Int` are each reported. `items[0]` is the only line not reported:
with no type behind the name there is nothing to say about indexing it.

```metall module
fun tally(items Nope) void {
    let n = missing_total
    let label Str = 1
    let first = items[0]
}
```

```error
test.met:1:17: unknown type: Nope
    fun tally(items Nope) void {
                    ^^^^
        let n = missing_total

test.met:2:13: unknown identifier: missing_total
    fun tally(items Nope) void {
        let n = missing_total
                ^^^^^^^^^^^^^
        let label Str = 1

test.met:3:21: type mismatch: expected Str, got Int
        let n = missing_total
        let label Str = 1
                        ^
        let first = items[0]
```

**An unknown parameter type does not excuse the parameters beside it**

`Nope` does not exist, so `tag` has no type and no mismatch is reported for
the argument that fills it. The rest of `store` is written independently of
that typo: `h` is a `Handle` taken by value and `Handle` is `nocopy`, so
passing `h` moves it and `h.id` on the next line is reported. `missing_tag` is
an expression of its own and is reported for the name it does not have.

```metall module
nocopy struct Handle { id Int }

fun store(h Handle, tag Nope) void {}

fun main() void {
    let h = Handle(1)
    store(h, missing_tag)
    DebugIntern.print_int(h.id)
}
```

```error
test.met:3:25: unknown type: Nope
    
    fun store(h Handle, tag Nope) void {}
                            ^^^^
    

test.met:7:14: unknown identifier: missing_tag
        let h = Handle(1)
        store(h, missing_tag)
                 ^^^^^^^^^^^
        DebugIntern.print_int(h.id)

test.met:8:27: `h` cannot be used: its value was moved
        store(h, missing_tag)
        DebugIntern.print_int(h.id)
                              ^
    }
    test.met:7:11: moved here
            store(h, missing_tag)
                  ^
```

**An unknown parameter type does not change how many parameters a function takes**

How many parameters `tag` takes is written in its parameter list, and a typo
in one of their types leaves the names and the count where they were. Three
arguments for two parameters is reported now, not once the typo is fixed.

```metall module
fun tag(a Nope, b Int) Int { 1 }

fun main() void {
    _ = tag(1, 2, 3)
}
```

```error
test.met:1:11: unknown type: Nope
    fun tag(a Nope, b Int) Int { 1 }
              ^^^^
    

test.met:4:9: expected at most 2 arguments, got 3
    fun main() void {
        _ = tag(1, 2, 3)
            ^^^^^^^^^^^^
    }
```

**Every way of reaching a function reads the same signature**

A declaration means one thing however it is reached. Calling `poke` by name
and calling it through the binding `f` both read the signature it was written
with, so both report that an unsafe function needs the `unsafe` keyword.
`Nope` does not exist, and that is the one part of the signature neither call
can read.

```metall module
unsafe fun poke(n Nope) Int { 1 }

fun main() void {
    _ = poke(1)
    let f = poke
    _ = f(1)
}
```

```error
test.met:1:19: unknown type: Nope
    unsafe fun poke(n Nope) Int { 1 }
                      ^^^^
    

test.met:4:9: calling unsafe function requires the unsafe keyword
    fun main() void {
        _ = poke(1)
            ^^^^^^^
        let f = poke

test.met:6:9: calling unsafe function requires the unsafe keyword
        let f = poke
        _ = f(1)
            ^^^^
    }
```

**A parameter default must be a constant expression**

The default is filled in at every call site that omits the argument, so it
has to mean the same thing at all of them.

```metall
{
    fun mk() Int { 3 }
    fun foo(a Int = mk()) Int { 0 }
}
```

```error
test.met:3:21: default value must be a constant expression
        fun mk() Int { 3 }
        fun foo(a Int = mk()) Int { 0 }
                        ^^^^
    }
```

**A parameter default must be constant whatever the parameter's type**

`Nope` does not exist, and fixing that spelling would not make `mk()` any more
constant. A default is an expression written beside the parameter rather than
part of its type, so it is checked on its own and both are reported.

```metall
{
    fun mk() Int { 3 }
    fun foo(a Nope = mk()) Int { 0 }
}
```

```error
test.met:3:15: unknown type: Nope
        fun mk() Int { 3 }
        fun foo(a Nope = mk()) Int { 0 }
                  ^^^^
    }

test.met:3:22: default value must be a constant expression
        fun mk() Int { 3 }
        fun foo(a Nope = mk()) Int { 0 }
                         ^^^^
    }
```

**A generic function's type parameter need not appear in its parameters**

```metall
{
    fun bar(x Int) void {}
    fun foo<T>(x Int) void {}
    foo.<Str>(1)
}
```

```error
```

**Fun declaration**

```metall
fun foo(a Int, b Str) Int { 123 }
```

```error
```

**A parameter is in scope in the body**

```metall
fun foo(a Int) Int { a }
```

```error
```

**Fun params are scoped to the fun**

```metall
{
    fun foo(a Int) void {}
    fun bar(a Int) void {}
}
```

```error
```

**Fun call**

```metall
{
    fun foo(a Int) Int { 123 }
    foo(321)
}
```

```error
```

**Call void fun**

```metall
{
    fun foo() void { }
    foo()
}
```

```error
```

**DebugIntern.print_str takes a Str**

```metall
DebugIntern.print_str("hello")
```

```error
```

**DebugIntern.print_int takes an Int**

```metall
DebugIntern.print_int(123)
```

```error
```

**DebugIntern.print_bool takes a Bool**

```metall
DebugIntern.print_bool(true)
```

```error
```

**An inner block may bind a name the outer block already binds**

```metall
{
    let x = {
        let x = "hello"
        123
    }
}
```

```error
```

**A return hands back a value of the declared type**

```metall
fun foo() Int { return 1 }
```

```error
```

**A void function returns with `return void`**

```metall
fun foo() void { return void }
```

```error
```

**A return is a statement, so a body may be nothing but one**

```metall
fun foo() Int { return 123 }
```

```error
```

**A parameter may have a fun type**

```metall
fun foo(bar fun(Int) Str) void {}
```

```error
```

**Two funs with the same parameters and result have one type**

```metall
{
    fun foo(a Int) Str { "x" }
    fun bar(a Int) Str { "y" }
    fun apply(f fun(Int) Str, g fun(Int) Str, h fun(fun(Int) Str) Bool) void {}
}
```

```error
```

**A declared function may be passed where a fun type is expected**

```metall
{
    fun foo(a Int) Int { a }
    fun bar(f fun(Int) Int) Int { f(0) }
    bar(foo)
}
```

```error
```

**Both branches of an if may yield different functions of one fun type**

```metall
{
    fun double(a Int) Int { a + a }
    fun triple(a Int) Int { a + a + a }
    if true { double } else { triple }
}
```

```error
```

**Nested function can reference outer function and struct**

```metall
{
    fun double(x Int) Int { x + x }
    struct Foo { x Int }
    _ = fun(a Int) Int { double(a) }
    fun bar(a Int) Int { Foo(double(a)).x }
}
```

```error
```

**A function may be called above its declaration**

```metall
{
    foo()
    fun foo() void { }
}
```

```error
```

**A function may call itself**

```metall
{
    fun foo(a Int) Int { foo(a) }
    foo(1)
}
```

```error
```

**Two functions may call each other**

```metall
{
    fun foo(a Int) Int { bar(a) }
    fun bar(a Int) Int { foo(a) }
    foo(10)
}
```

```error
```

**A block may yield a local fun that calls itself**

The block's value is the declared function, read by its name like any other
binding, and inside the body that name still means the function, so the
recursive call resolves.

```metall
{
    let g = {
        fun f(n Int) Int {
            if n <= 1 { 1 } else { n * f(n - 1) }
        }
        f
    }
    _ = g(4)
}
```

```error
```

**A parameter with a default may be left out**

```metall
{
    fun foo(a Int, b Int = 3) Int { a + b }
    foo(1)
}
```

```error
```

**A parameter with a default may be given anyway**

```metall
{
    fun foo(a Int, b Int = 3) Int { a + b }
    foo(1, 5)
}
```

```error
```

**A call fills defaults in from the first parameter it leaves out**

```metall
{
    fun foo(a Int, b Int = 2, c Int = 3) Int { a + b + c }
    foo(1, 10)
}
```

```error
```

**A call may leave out every parameter that has a default**

```metall
{
    fun foo(a Int = 1, b Int = 2) Int { a + b }
    foo()
}
```

```error
```

**A method's parameter may have a default**

```metall
{
    struct Foo { x Int }
    fun Foo.add(f Foo, n Int = 1) Int { f.x + n }
    Foo(10).add()
}
```

```error
```

**A call that spells its type argument may still leave a default out**

```metall
{
    shape Fmt {
        fun Fmt.fmt(f Fmt) Str
    }
    struct Foo { x Int }
    fun Foo.fmt(f Foo) Str { "foo" }
    fun show<T Fmt>(t T, prefix Str = "") Str { t.fmt() }

    show.<Foo>(Foo(1))
}
```

```error
```

**An extern function is called with the unsafe keyword**

```metall module
extern fun foo() Int
fun main() void { _ = unsafe foo() }
```

```error
```

**a void function's body may not produce a value**

```metall module
fun get() Int { 42 }

fun main() void {
    get()
}
```

```error
test.met:4:5: type mismatch: expected void, got Int
    fun main() void {
        get()
        ^^^^^
    }
```

**a void function literal's body may not produce a value either**

```metall module
fun get() Int { 42 }

fun main() void {
    let f = fun() void {
        get()
    }
    f()
}
```

```error
test.met:5:9: type mismatch: expected void, got Int
        let f = fun() void {
            get()
            ^^^^^
        }
```

**a default parameter may not be a reference**

```metall
{ fun foo(a &mut Int = 3) void {} }
```

```error
test.met:1:24: default parameters cannot be references
    { fun foo(a &mut Int = 3) void {} }
                           ^
```

**Nested function cannot reference outer variable**

In the self-hosted compiler the literal and the nested `fun` can read `x`,
because the value of `x` is known.

```metall
{
    let x = 1
    _ = fun(a Int) Int { x + a }
    fun bar(a Int) Int { x + a }
}
```

```error
test.met:4:26: unknown identifier: x
        _ = fun(a Int) Int { x + a }
        fun bar(a Int) Int { x + a }
                             ^
    }

test.met:3:26: cannot reference "x" from outer scope
        let x = 1
        _ = fun(a Int) Int { x + a }
                             ^
        fun bar(a Int) Int { x + a }
```

```error:self-host
```

**Nested function cannot reference outer function parameter**

```metall
fun foo(a Int) fun(Int) Int {
    _ = fun(b Int) Int { a + b }
    fun bar(b Int) Int { a + b }
}
```

```error
test.met:3:26: cannot reference "a" from outer scope
        _ = fun(b Int) Int { a + b }
        fun bar(b Int) Int { a + b }
                             ^
    }

test.met:2:26: cannot reference "a" from outer scope
    fun foo(a Int) fun(Int) Int {
        _ = fun(b Int) Int { a + b }
                             ^
        fun bar(b Int) Int { a + b }

test.met:3:5: type mismatch: expected fun(Int) Int, got void
        _ = fun(b Int) Int { a + b }
        fun bar(b Int) Int { a + b }
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

The self-hosted compiler checks the body of a nested `fun` where it stands, so the literal above it is
reported first.

```error:self-host
test.met:2:26: cannot reference "a" from outer scope
    fun foo(a Int) fun(Int) Int {
        _ = fun(b Int) Int { a + b }
                             ^
        fun bar(b Int) Int { a + b }
```

**Nested function cannot reference outer allocator**

```metall
{
    let @a = Arena()
    _ = fun() void { @a }
    fun bar() void { @a }
}
```

```error
test.met:4:22: unknown identifier: @a
        _ = fun() void { @a }
        fun bar() void { @a }
                         ^^
    }

test.met:3:22: cannot reference "@a" from outer scope
        let @a = Arena()
        _ = fun() void { @a }
                         ^^
        fun bar() void { @a }
```

The self-hosted compiler checks the body of a nested `fun` where it stands, so the literal above it is
reported first.

```error:self-host
test.met:3:22: cannot reference "@a" from outer scope
        let @a = Arena()
        _ = fun() void { @a }
                         ^^
        fun bar() void { @a }
```

**A function literal takes its parameter type from the parameter it fills**

```metall
{
    fun apply(f fun(Int) Int) Int { f(1) }
    _ = apply(fun(a) { a })
}
```

```error
```

**A function literal takes its return type from the parameter it fills**

```metall
{
    fun apply(f fun(Int) Int) Int { f(1) }
    _ = apply(fun(a Int) { a })
}
```

```error
```

**A function literal takes its types from the let's annotation**

```metall
{
    let f fun(Int) Int = fun(a) { a }
    _ = f
}
```

```error
```

**A function literal may leave every parameter type unwritten**

```metall
{
    fun apply(f fun(Int, Str) Bool) Bool { f(1, "hi") }
    _ = apply(fun(a, b) { true })
}
```

```error
```

**A function literal may write some parameter types and leave others**

```metall
{
    fun apply(f fun(Int, Str) Bool) Bool { f(1, "hi") }
    _ = apply(fun(a, b Str) { true })
}
```

```error
```

**A function literal with nothing to take its parameter type from does not compile**

Nothing here says what `a` is and nothing says what the literal gives back.
Both have to be written, so both are reported, and the case below shows that
the second message stands on its own.

```metall
{
    _ = fun(a) { a }
}
```

```error
test.met:2:13: cannot infer type of parameter 'a'
    {
        _ = fun(a) { a }
                ^
    }

test.met:2:9: cannot infer return type of function literal
    {
        _ = fun(a) { a }
            ^^^^^^^^^^^^
    }
```

```error:self-host
test.met:2:13: cannot infer type of parameter 'a'
    {
        _ = fun(a) { a }
                ^
    }
```

**A function literal with nothing to take its return type from does not compile**

In the self-hosted compiler the literal returns the type of its body.

```metall
{
    _ = fun(a Int) { a }
}
```

```error
test.met:2:9: cannot infer return type of function literal
    {
        _ = fun(a Int) { a }
            ^^^^^^^^^^^^^^^^
    }
```

```error:self-host
```

**A function literal needs no parameter type where the expected one does not exist**

A function literal takes the types it leaves out from the fun type it is
passed to. `fun(Nope) Int` never became a type, so neither literal is reported
for leaving `a` unwritten: there is no parameter type to write. Each body is
written independently of the typo, so `missing_one` and `missing_two` are both
reported.

```metall
{
    fun apply(f fun(Nope) Int) Int { f(1) }
    _ = apply(fun(a) { missing_one })
    _ = apply(fun(a Int) Int { missing_two })
}
```

```error
test.met:2:21: unknown type: Nope
    {
        fun apply(f fun(Nope) Int) Int { f(1) }
                        ^^^^
        _ = apply(fun(a) { missing_one })

test.met:3:24: unknown identifier: missing_one
        fun apply(f fun(Nope) Int) Int { f(1) }
        _ = apply(fun(a) { missing_one })
                           ^^^^^^^^^^^
        _ = apply(fun(a Int) Int { missing_two })

test.met:4:32: unknown identifier: missing_two
        _ = apply(fun(a) { missing_one })
        _ = apply(fun(a Int) Int { missing_two })
                                   ^^^^^^^^^^^
    }
```

**A function literal reports its own body when the argument beside it names nothing**

`apply` takes `T` from its arguments, and `missing_one` does not exist, so
nothing fills in the literal's parameter type and `x` is not reported for
being unwritten. The literal is an argument of its own, and its body still
reports the name it cannot find.

```metall
{
    fun apply<T>(v T, f fun(T) T) T { f(v) }
    _ = apply(missing_one, fun(x) {
        let a = missing_two
        x
    })
}
```

```error
test.met:3:15: unknown identifier: missing_one
        fun apply<T>(v T, f fun(T) T) T { f(v) }
        _ = apply(missing_one, fun(x) {
                  ^^^^^^^^^^^
            let a = missing_two

test.met:4:17: unknown identifier: missing_two
        _ = apply(missing_one, fun(x) {
            let a = missing_two
                    ^^^^^^^^^^^
            x
```

**A let annotation naming an unknown type fills a literal in with nothing**

A `let` annotation supplies a literal's unwritten types exactly as a parameter
does. `fun(Nope) Int` never became a type, so `b` stays unwritten and only the
typo is reported.

```metall
{
    let g fun(Nope) Int = fun(b) { b }
    _ = g
}
```

```error
test.met:2:15: unknown type: Nope
    {
        let g fun(Nope) Int = fun(b) { b }
                  ^^^^
        _ = g
```

**A closure literal takes its parameter types the same way**

```metall
{
    fun apply(f fun(Int) Int) Int { f(1) }
    let n = 10
    _ = apply(fun[n](a) { n + a })
}
```

```error
```

**A type argument fixed by one argument fills in a function literal beside it**

```metall
{
    fun filter<T>(items []T, predicate fun(T) Bool) Bool { predicate(items[0]) }
    _ = filter(['a', 'b'][..], fun(a) { a == 'a' })
}
```

```error
```

**A function literal's own result fixes the type argument it returns**

```metall
{
    fun transform<A, B>(x A, f fun(A) B) B { f(x) }
    _ = transform(42, fun(a) { a + 1 })
}
```

```error
```

**A `return` in a function literal belongs to the literal and not to the function around it**

The literal returns an `Int`, although `foo` returns an `?Int`.

```metall module
fun run<T>(f fun() T) T { f() }
fun foo() ?Int {
    let x Int = run(fun() {
        if true { return 7 }
        5
    })
    None()
}
```

```error
```

**A local function in a function literal does not take part in the literal's result**

```metall module
fun run<T>(f fun() T) T { f() }
fun foo() void {
    let x Int = run(fun() {
        fun name() Str { return "a" }
        5
    })
}
```

```error
```

**A function literal without a written return type cannot use `try` if its result has no place for the error**

The error would leave the literal and not `foo`, so it does not help that `foo`
returns a `!void`.

```metall module
fun fails() !Bool { true }
fun run<T>(f fun() T) T { f() }
fun foo() !void {
    _ = run(fun() { try fails() })
}
```

```error
test.met:4:21: a function literal that returns Bool cannot return Err: write out its return type
    fun foo() !void {
        _ = run(fun() { try fails() })
                        ^^^^^^^^^^^
    }
```

**A function literal without a written return type can use `try` if its last expression has a place for the error**

```metall module
fun works() !Int { 3 }
fun run<T>(f fun() T) T { f() }
fun foo() void {
    let x !Int = run(fun() {
        let n = try works()
        works()
    })
}
```

```error
```

**A `return` in a function literal can give back an error if the last expression has a place for it**

```metall module
enum E Err = bad
fun works() !Int { 3 }
fun run<T>(f fun() T) T { f() }
fun foo() void {
    let x !Int = run(fun() {
        if true { return E.bad }
        works()
    })
}
```

```error
```

**The last expression of a function literal can be a plain value if a `return` gives back a result**

```metall module
enum E Err = bad
fun works() !Int { 3 }
fun run<T>(f fun() T) T { f() }
fun foo() void {
    let x !Int = run(fun() {
        if true { return works() }
        5
    })
}
```

```error
```

**Two type arguments may be fixed by two different arguments**

```metall
{
    fun fold<T, R>(items []T, init R, f fun(R, T) R) R { f(init, items[0]) }
    _ = fold(['a', 'b'][..], U32(0), fun(acc, elem) { acc + elem.to_u32() })
}
```

```error
```

**A function literal takes its types from the field it is written for**

```metall module
struct Wrapper {
    f fun(Int) Int
}
fun foo() void {
    let w = Wrapper(fun(a) { a })
    _ = w
}
```

```error
```

**A default must have its parameter's type**

```metall
{ fun foo(a Int = "hello") Int { 0 } }
```

```error
test.met:1:19: type mismatch: expected Int, got Str
    { fun foo(a Int = "hello") Int { 0 } }
                      ^^^^^^^
```

**Later defaults do not excuse the parameters before them**

```metall
{
    fun foo(a Int, b Int, c Int = 3) Int { 0 }
    foo()
}
```

```error
test.met:3:5: missing argument: a
        fun foo(a Int, b Int, c Int = 3) Int { 0 }
        foo()
        ^^^^^
    }
```

**Two funs of one name in one scope do not compile**

```metall
{
    fun foo() void {}
    fun foo() void {}
}
```

```error
test.met:3:9: symbol already defined: foo
        fun foo() void {}
        fun foo() void {}
            ^^^
    }
```

**Two methods of one name on one generic struct do not compile**

```metall module
struct Foo<T> { one T }
fun Foo.bar(f &Foo) T { f.one }
fun Foo.bar(f &Foo) T { f.one }
fun main() void { let f = Foo<Int>(42) let r = &f _ = r.bar() }
```

```error
test.met:3:5: symbol already defined: test.Foo.bar
    fun Foo.bar(f &Foo) T { f.one }
    fun Foo.bar(f &Foo) T { f.one }
        ^^^^^^^
    fun main() void { let f = Foo<Int>(42) let r = &f _ = r.bar() }
```

**A return's value must have the declared return type**

```metall
fun foo() Str { return 123 }
```

```error
test.met:1:24: type mismatch: expected Str, got Int
    fun foo() Str { return 123 }
                           ^^^
```

**A call may not pass more arguments than the function declares**

```metall
{
    fun foo(a Int) Int { 123 }
    foo(1, 2, "hello")
}
```

```error
test.met:3:5: expected at most 1 arguments, got 3
        fun foo(a Int) Int { 123 }
        foo(1, 2, "hello")
        ^^^^^^^^^^^^^^^^^^
    }
```

**Only a function may be called**

```metall
{ 123() }
```

```error
test.met:1:3: cannot call Int
    { 123() }
      ^^^
```

**Main cannot return !Int**

```metall module
fun main() !Int { 123 }
```

```error
test.met:1:12: main function must return void or !void
    fun main() !Int { 123 }
               ^^^^
```

**An error inside a body leaves the function's signature intact**

`s.nope` is a mistake inside `foo`. The signature is written beside the body
rather than derived from it, so `foo("hello")` is checked against
`fun(Str) Int` and reports nothing.

```metall
{
    fun foo(s Str) Int { s.nope }
    foo("hello")
}
```

```error
test.met:2:26: unknown field or member: nope on Str
    {
        fun foo(s Str) Int { s.nope }
                             ^^^^^^
        foo("hello")
```

## Closures

A closure literal names what it captures. Nothing else from the enclosing
function is in scope in its body, so the capture list is the whole interface
between the two.

**Closure captures variable by value**

```metall
{
    let x = 1
    _ = fun[x]() Int { x }
}
```

```error
```

**Closure captures variable by reference**

```metall
{
    let x = 1
    _ = fun[&x]() &Int { x }
}
```

```error
```

**Closure captures variable by mutable reference**

```metall
{
    mut x = 1
    _ = fun[&mut x]() &mut Int { x }
}
```

```error
```

**Closure without captures is still allowed**

```metall
{ _ = fun[](x Int) Int { x } }
```

```error
```

**A captured name is usable in the body like any other**

```metall
{
    let n = 1
    _ = fun[n](x Int) Int { n + x }
}
```

```error
```

**Closure cannot capture mutable ref to immutable binding**

```metall
{
    let x = 1
    _ = fun[&mut x]() void { }
}
```

```error
test.met:3:13: cannot take mutable reference to immutable value
        let x = 1
        _ = fun[&mut x]() void { }
                ^^^^^^
    }
```

```error:self-host
test.met:3:18: cannot borrow x mutably: it is immutable
        let x = 1
        _ = fun[&mut x]() void { }
                     ^
    }
```

**A capture must name something in scope**

The capture list is where a name has to exist, so that is where each missing
name is reported, under the name alone, also after a comma. Inside the body
`y` and `z` mean the captures, and reading them adds nothing the capture list
did not already report.

```metall
{ _ = fun[y, z]() Int { y + z } }
```

```error
test.met:1:11: capture: symbol not defined: y
    { _ = fun[y, z]() Int { y + z } }
              ^
test.met:1:14: capture: symbol not defined: z
    { _ = fun[y, z]() Int { y + z } }
                 ^
```

**Closure captures allocator by value**

```metall
fun foo() void {
    let @a = Arena()
    _ = fun[@a]() []Int { @a.slice.<Int>(1, 0) }
}
```

```error
```

**Closure cannot capture allocator by reference**

```metall
fun foo() void {
    let @a = Arena()
    _ = fun[&@a]() void { }
}
```

```error
test.met:3:13: allocator captures must be by value, not by reference
        let @a = Arena()
        _ = fun[&@a]() void { }
                ^^^
    }
```

```error:self-host
test.met:3:14: an arena cannot be the target of a reference
        let @a = Arena()
        _ = fun[&@a]() void { }
                 ^^
    }
```

**@a.closure takes a closure literal, not a function value**

```metall
fun make(@a Arena) fun() Int {
    let n = 42
    let f = fun[n]() Int { n }
    @a.closure(f)
}
```

```error
test.met:4:5: Arena.closure() requires a closure literal, e.g. fun[c]() Int { c.* }
        let f = fun[n]() Int { n }
        @a.closure(f)
        ^^^^^^^^^^^^^
    }
```

**A function literal naming an unknown parameter type still takes one parameter**

The literal writes its own signature, so how many parameters it takes is
settled whatever `Nope` turned out to be. `f(1, 2)` is counted against that
one parameter exactly as it would be against a declaration's.

```metall
{
    let f = fun(x Nope) Int { 1 }
    _ = f(1, 2)
}
```

```error
test.met:2:19: unknown type: Nope
    {
        let f = fun(x Nope) Int { 1 }
                      ^^^^
        _ = f(1, 2)

test.met:3:9: expected 1 arguments, got 2
        let f = fun(x Nope) Int { 1 }
        _ = f(1, 2)
            ^^^^^^^
    }
```

**A default on a function literal's parameter does not compile**

```metall
{
    let f = fun(a Int, b Int = 2) Int { a + b }
}
```

```error
test.met:2:24: function literal parameters cannot have defaults: a fun value is called with every argument
    {
        let f = fun(a Int, b Int = 2) Int { a + b }
                           ^^^^^^^^^
    }
```

**A fun type naming an unknown type still takes the parameters it lists**

`Nope` does not exist, so nothing says what `g` returns. `g` is still written
as a function of one parameter, so `g(n, n)` passes one argument too many and
that is reported. A function literal that writes its own signature is read the
same way.

```metall
{
    fun apply(g fun(Int) Nope, n Int) Int { g(n, n) }
}
```

```error
test.met:2:26: unknown type: Nope
    {
        fun apply(g fun(Int) Nope, n Int) Int { g(n, n) }
                             ^^^^
    }

test.met:2:45: expected 1 arguments, got 2
    {
        fun apply(g fun(Int) Nope, n Int) Int { g(n, n) }
                                                ^^^^^^^
    }
```

## Generic declarations

**Two type parameters of one declaration may not share a name**

```metall
{
    fun foo<T, T>(x T) T { x }
}
```

```error
test.met:2:16: duplicate type parameter: T
    {
        fun foo<T, T>(x T) T { x }
                   ^
    }
```

**A method type parameter may not shadow one of its owner's**

The owner's parameter is what ties the receiver to the instance, so a method
that shadows it can never see the receiver's own argument.

```metall module
shape ToStr { fun ToStr.to_str(x ToStr) Str }

struct Value<T ToStr> { value T }

fun Value.to_str<T>(v Value<T>) Str { "x" }

fun main() void {}
```

```error
test.met:5:18: type parameter T shadows owner type parameter
    
    fun Value.to_str<T>(v Value<T>) Str { "x" }
                     ^
    

test.met:5:23: type parameter T without a constraint does not satisfy shape test.ToStr
    
    fun Value.to_str<T>(v Value<T>) Str { "x" }
                          ^^^^^^^^
```

**A generic struct is constructed with a type argument**

```metall
{
    struct Foo<T> { value T }
    let x = Foo<Int>(42)
    x.value
}
```

```error
```

**A type argument may itself be a generic type**

```metall
{
    struct Pair<A, B> { first A second B }
    struct Box<T> { value T }

    let x = Pair<Box<Int>, Str>(Box<Int>(42), "hello")
    x.first.value
}
```

```error
```

**Foo<Int> and Foo<Str> are different types**

```metall
{
    struct Foo<T> { value T }

    let a = Foo<Int>(1)
    let b = Foo<Int>(2)
    let c = Foo<Str>("x")
}
```

```error
```

**A generic struct may hold a reference to itself**

```metall
{
    struct Node<T> { value T next &Node<T> }
    fun foo(n &Node<Int>) Int { n.next.value }
}
```

```error
```

**An inner block may declare a generic struct of the same name**

```metall
{
    struct Foo<T> { one T }

    let a = Foo<Int>(1)
    _ = {
        struct Foo<T> { one T two T }
        let b = Foo<Int>(2, 3)
        b.two
    }
    a.one
}
```

```error
```

**A generic struct's field may be another generic struct at the same argument**

```metall
{
    struct Foo<T> { value T }
    struct Bar<T> { inner Foo<T> }

    let x = Bar<Int>(Foo<Int>(42))
    x.inner.value
}
```

```error
```

**A generic function is called with a type argument**

```metall
{
    struct Box<T> { value T }
    fun id<T>(x T) T { x }

    _ = id.<Int>(42)
    _ = id.<Str>("hello")
    let b = id.<Box<Int>>(Box<Int>(99))
    b.value
}
```

```error
```

**A generic function may declare two type parameters**

```metall
{
    fun first<A, B>(a A, b B) A { a }
    first.<Int, Str>(1, "x")
}
```

```error
```

**One generic function may be called twice at the same type**

```metall
{
    fun id<T>(x T) T { x }
    _ = id.<Int>(1)
    id.<Int>(2)
}
```

```error
```

**A method on a generic struct may use the struct's type parameter**

```metall
{
    struct Foo<T> { one T }
    fun Foo.bar(f Foo, a T, b Bool) T { if b { return f.one } a }

    let x = Foo<Int>(42)
    x.bar(123, true)
}
```

```error
```

**A method may declare a type parameter its struct does not**

```metall
{
    struct Foo { value Int }
    fun Foo.get<T>(f Foo, x T) T { x }

    let f = Foo(42)
    f.get.<Str>("hello")
}
```

```error
```

**A method on a generic struct may declare a type parameter of its own**

```metall
{
    struct Foo<T> { one T }
    fun Foo.bar<U>(f Foo, a U) U { a }

    let x = Foo<Int>(42)
    x.bar.<Str>("hello")
}
```

```error
```

**A generic function may pass its type parameter on**

```metall
{
    fun id<T>(x T) T { x }
    fun wrap<T>(x T) T { id.<T>(x) }
    wrap.<Int>(42)
}
```

```error
```

**An inner block may declare a generic function of the same name**

```metall
{
    fun foo<T>(x T) T { x }

    let a = foo.<Int>(1)
    {
        fun foo<T>(x T) Int { 99 }
        let b = foo.<Str>("hi")
        b
    }
}
```

```error
```

**A generic function may construct a struct at its type parameter**

```metall
{
    struct Box<T> { value T }
    fun box<T>(x T) Box<T> { Box<T>(x) }

    let b = box.<Int>(42)
    b.value
}
```

```error
```

**A type parameter may be taken by reference**

```metall
{
    fun deref<T>(x &T) T { x.* }
    let x = 42
    deref.<Int>(&x)
}
```

```error
```

**A generic function at a type argument may be bound to a name**

```metall
{
    fun id<T>(x T) T { x }
    let f = id.<Int>
    f(42)
}
```

```error
```

**A generic method at a type argument may be bound to a name**

```metall
{
    struct Foo { value Int }
    fun Foo.get<T>(f Foo, x T) T { x }

    let g = Foo.get.<Str>
    _ = g(Foo(1), "hello")
    let h = Foo.get.<Int>
    h(Foo(1), 42)
}
```

```error
```

**A type parameter may be taken by `&mut` and written through**

```metall
{
    fun set<T>(x &mut T, v T) void { x.* = v }
    mut x = 1
    set.<Int>(&mut x, 42)
}
```

```error
```

**A method on a generic struct may be called through a reference**

```metall
{
    struct Box<V> { value V }
    fun Box.get(b &Box) V { b.value }
    fun wrap<V>(b &Box<V>) V { b.get() }

    let b = Box<Int>(42)
    wrap.<Int>(&b)
}
```

```error
```

**A generic struct may hold a slice of its type parameter**

```metall
{
    struct Bag<V> { items []V }
    fun Bag.len(b &Bag) Int { b.items.len }
    fun count<V>(b &Bag<V>) Int { b.len() }

    let @a = Arena()
    let items = @a.slice.<Str>(2, "")
    let b = Bag<Str>(items)
    count.<Str>(&b)
}
```

```error
```

**A type parameter may appear inside a fun-typed parameter**

```metall
{
    fun apply<T>(x T, f fun(T) Int) Int { f(x) }
    fun twice(n Int) Int { n * 2 }
    apply.<Int>(21, twice)
}
```

```error
```

**A type parameter with a default may be left out at a construction**

```metall
{
    struct Box<T = Int> { value T }

    let x = Box(42)
    let y = Box<Str>("hello")
    x.value
}
```

```error
```

```error:self-host
test.met:2:18: expected `,` or `>`, got `=`
    {
        struct Box<T = Int> { value T }
                     ^
    
```

**A construction takes its type arguments from the field values**

```metall
{
    struct Pair<A, B> { a A b B }
    let x = Pair("hello", 42)
    x.a
}
```

```error
```

**A call takes its type argument from the argument**

```metall
{
    fun id<T>(x T) T { x }
    id(42)
}
```

```error
```

**A literal takes its parameter's type even when another argument fixes T**

```metall
{
    fun foo<T>(x T, n U8) T { x }
    foo("hi", 42)
}
```

```error
```

**A type argument may be read out of an argument's own type arguments**

```metall
{
    struct Box<T> { value T }
    fun unbox<T>(b Box<T>) T { b.value }
    unbox(Box(42))
}
```

```error
```

**A method call takes its type argument from the argument**

```metall
{
    struct Foo { name Str }
    fun Foo.greet<T>(f Foo, x T) T { x }

    let f = Foo("hi")
    f.greet(42)
}
```

```error
```

**A `&mut` method of a generic struct called through a `&` is a type mismatch**

`r` is a `&Box<Int>`, which fixes `V` to `Int`. Only the `mut` is missing,
and that is what is reported, the same as for a struct that is not generic.

```metall
{
    struct Box<V> { value V }
    fun Box.bump(b &mut Box) void {}

    let b = Box<Int>(1)
    let r = &b
    r.bump()
}
```

```error
test.met:7:5: type mismatch: expected &mut Box<Int>, got &Box<Int>
        let r = &b
        r.bump()
        ^
    }
```

**An argument that does not fit still lets the arguments after it fix their type parameters**

`&b` fixes `V` to `Int` but is not a `&mut`, and `true` fixes `U` to `Bool`.
With both known, `&b` is the one argument reported.

```metall
{
    struct Box<V> { value V }
    fun put<V, U>(b &mut Box<V>, u U) void {}

    let b = Box<Int>(1)
    put(&b, true)
}
```

```error
test.met:6:9: type mismatch: expected &mut Box<Int>, got &Box<Int>
        let b = Box<Int>(1)
        put(&b, true)
            ^^
    }
```

**A union construction takes its type argument from the variant the value fits**

`&x` is a `&Int`, which is not a `&mut T` for any `T`, so it is the `T`
variant and `T` is `&Int`. What `&mut T` would have made of `T` is not kept.

```metall
{
    union Either<T> = &mut T | T
    let x = 5
    Either(&x)
}
```

```types
Block: Either<&Int>
```

```types:self-host
static test.__stmt.x Int = 5

fun test.__stmt() void {
    let __value test.__stmt.Either<&Int> = {
        test.__stmt.Either<&Int>(&test.__stmt.x)
    }
}
```

**A `mut` argument fixes the type parameter of a parameter without `mut`**

A `[]mut Int` argument fixes the `T` of a `[]T` parameter, and a `&mut Int`
argument the `T` of a `&T` parameter, the way a `[]Int` and a `&Int` do.

```metall
{
    fun first<T>(xs []T) T {
        xs[0]
    }
    fun peek<T>(x &T) T {
        x.*
    }
    let @a = Arena()
    let xs = @a.slice(2, 7)
    mut n = 5
    let a = first(xs)
    let b = peek(&mut n)
    a + b
}
```

```types
Block: Int
```

```types:self-host
fun test.__stmt() void {
    let __value Int = {
        let @a Arena = Arena()
        let xs []mut Int = @a.slice(2, 7)
        mut n Int = 5
        let a Int = test.__stmt.first.<Int>(xs)
        let b Int = test.__stmt.peek.<Int>(&mut n)
        a + b
    }
}

fun test.__stmt.first<T>(xs []T) T {
    xs[0]
}

fun test.__stmt.peek<T>(x &T) T {
    x.*
}
```

**An assignment's target fixes the construction's type argument**

```metall
{
    union Foo<T> = Str | T
    mut x = Foo(true)
    x = Foo("test")
}
```

```error
```

**The declared return type fixes the construction's type argument**

```metall
{
    union MyResult<T> = T | Str
    fun foo() MyResult<Int> { MyResult(42) }
    foo()
}
```

```error
```

**The return type reaches constructions in both branches of an if**

```metall
{
    union MyResult<T> = T | Str
    fun foo(x Bool) MyResult<Int> {
        if x { MyResult(42) }
        else { MyResult("err") }
    }

    foo(true)
}
```

```error
```

**The return type reaches constructions in every match arm**

```metall
{
    union MyResult<T> = T | Str
    fun foo(x MyResult<Int>) MyResult<Int> {
        match x {
            case Int i: MyResult(i)
            case Str s: MyResult(s)
        }
    }

    foo(MyResult<Int>(1))
}
```

```error
```

**A generic that nests itself at a bigger type argument has no end**

```metall module
struct Box<T> { v T }

struct Nest<T> {
    depth Int
    child ?&Nest<Box<T>>
}

fun main() void {
    let n = Nest<Int>(0, None())
}
```

```error
test.met:3:1: generic type test.Nest nests deeper than 64 levels; likely unbounded recursion
    
    struct Nest<T> {
    ^
        depth Int
        child ?&Nest<Box<T>>
    }
    ^
    
```

**A bare `Box` in a method means whichever `Box` the receiver is**

```metall
{
    struct Box<T> { value T }
    fun Box.get(b Box) T { b.value }
    fun Box.keep(b Box) Box { b }

    let x Int = Box<Int>(42).get()
    let y Str = Box<Str>("hi").get()
    let z Int = Box<Int>(7).keep().value
}
```

```error
```

**A bare owner param stands beside a written-out one of the same type**

In `pick_int` the bare `Box` is whichever `Box` the receiver is, while
`Box<Int>` is a `Box` of `Int` regardless. The call has a `Box<Str>`
receiver, so the two stay apart.

```metall
{
    struct Box<T> { value T }
    fun Box.pick_int(b Box, other Box<Int>) Int { other.value }
    let x Int = Box<Str>("ignored").pick_int(Box<Int>(7))
}
```

```error
```

**A method may not use a type parameter nothing declares**

```metall
{
    struct Box<T> { value T }
    fun Box.replace(b Box, value U) Box { Box(value) }
}
```

```error
test.met:3:34: unknown type: U
        struct Box<T> { value T }
        fun Box.replace(b Box, value U) Box { Box(value) }
                                     ^
    }
```

**A method may return its owner at a different type argument**

```metall
{
    struct Box<T> { value T }
    fun Box.replace<U>(b Box, value U) Box<U> { Box(value) }
    let x Str = Box<Int>(42).replace("hi").value
}
```

```error
```

**A method's own type parameter comes after the owner's**

```metall
{
    struct Pair<A, B> { first A second B }
    fun Pair.with_first<C>(p Pair, value C) Pair<C, B> { Pair(value, p.second) }
    let x Str = Pair<Int, Str>(1, "tail").with_first("head").first
}
```

```error
```

**A method with no receiver may still use the owner's type parameter**

```metall
{
    struct Box<T> { value T }
    fun Box.echo(value T) T { value }
    let x Int = Box.echo(42)
}
```

```error
```

**A method can pass its owner's type parameter on to another receiver-less method**

Inside of `Box.make`, `Box<T>` is the type that is being declared. It still
fills the type parameter of `new`.

```metall
{
    struct Box<T> { value ?T }
    fun Box.new() Box<T> { Box<T>(None()) }
    fun Box.make() Box<T> { Box<T>.new() }
    let x ?Int = Box<Int>.make().value
}
```

```error
```

**A type argument on the owner fills its type parameter for a receiver-less method**

`echo` declares no type parameter of its own, so the argument goes on `Box`,
whose parameter it binds. Written bare, `Box.echo(42)` would take `T` from
the value instead.

```metall
{
    struct Box<T> { value T }
    fun Box.echo(value T) T { value }

    let x Int = Box<Int>.echo(42)
    let y Str = Box<Str>.echo("echo")
}
```

```error
```

**A local may shadow a parameter whose type is a type parameter**

```metall
{ 
    fun foo<T>(it T) T {
        mut it = it
        it 
    }

    foo(42)
}
```

```error
```

**A type parameter no field mentions cannot be inferred from a construction**

```metall module
struct Box<T> {
    value Int
}

fun main() void {
    let _ = Box(42)
}
```

```error
test.met:6:13: cannot infer type argument T for Box
    fun main() void {
        let _ = Box(42)
                ^^^
    }
```

**An unknown field type leaves no type argument to infer**

An argument reaches `T` through the field that names it. `value` has no type
here, so `Box(42)` is not reported for leaving `T` unspelled. `Nope` is the
one thing to fix.

```metall module
struct Box<T> {
    value Nope
}

fun main() void {
    let _ = Box(42)
}
```

```error
test.met:2:11: unknown type: Nope
    struct Box<T> {
        value Nope
              ^^^^
    }
```

**A call and a construction are still read when a type argument does not exist**

`Nope` does not exist, so neither `id` nor `Box` gets the type argument written
for it. Each argument is still an expression of its own, so `missing_name` and
`other_missing` are reported for the names they do not have. How many fields a
struct has, and what they are called, is settled where the struct is declared
and not by what stands between its brackets, so `Box<Nope>(1, 2)` is one
argument too many and `Pair<Nope>(1)` is still short of `w`.

```metall module
fun id<T>(x T) T {
    x
}

struct Box<T> {
    v T
}

struct Pair<T> {
    v T
    w Int
}

fun main() void {
    let a = id.<Nope>(missing_name)
    let b = Box<Nope>(other_missing)
    let c = Box<Nope>(1, 2)
    let d = Pair<Nope>(1)
}
```

```error
test.met:15:17: unknown type: Nope
    fun main() void {
        let a = id.<Nope>(missing_name)
                    ^^^^
        let b = Box<Nope>(other_missing)

test.met:15:23: unknown identifier: missing_name
    fun main() void {
        let a = id.<Nope>(missing_name)
                          ^^^^^^^^^^^^
        let b = Box<Nope>(other_missing)

test.met:16:17: unknown type: Nope
        let a = id.<Nope>(missing_name)
        let b = Box<Nope>(other_missing)
                    ^^^^
        let c = Box<Nope>(1, 2)

test.met:16:23: unknown identifier: other_missing
        let a = id.<Nope>(missing_name)
        let b = Box<Nope>(other_missing)
                          ^^^^^^^^^^^^^
        let c = Box<Nope>(1, 2)

test.met:17:17: unknown type: Nope
        let b = Box<Nope>(other_missing)
        let c = Box<Nope>(1, 2)
                    ^^^^
        let d = Pair<Nope>(1)

test.met:17:13: expected 1 arguments, got 2
        let b = Box<Nope>(other_missing)
        let c = Box<Nope>(1, 2)
                ^^^^^^^^^^^^^^^
        let d = Pair<Nope>(1)

test.met:18:18: unknown type: Nope
        let c = Box<Nope>(1, 2)
        let d = Pair<Nope>(1)
                     ^^^^
    }

test.met:18:13: missing argument for field: w
        let c = Box<Nope>(1, 2)
        let d = Pair<Nope>(1)
                ^^^^^^^^^^^^^
    }
```

**A call is still short an argument when a parameter's type does not exist**

`broken` takes two parameters whatever `Nope` turned out to be, so a call
passing one argument is short of `y` and is reported by that name. `Nope` in
the brackets and `missing_name` after them are both written at the call, and
both are reported too.

```metall module
fun broken<T>(x T, y Nope) T {
    x
}

fun main() void {
    let c = broken.<Nope>(missing_name)
}
```

```error
test.met:1:22: unknown type: Nope
    fun broken<T>(x T, y Nope) T {
                         ^^^^
        x

test.met:6:13: missing argument: y
    fun main() void {
        let c = broken.<Nope>(missing_name)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }

test.met:6:21: unknown type: Nope
    fun main() void {
        let c = broken.<Nope>(missing_name)
                        ^^^^
    }

test.met:6:27: unknown identifier: missing_name
    fun main() void {
        let c = broken.<Nope>(missing_name)
                              ^^^^^^^^^^^^
    }
```

**A default does not let a type take more arguments than it declares**

```metall
{
    struct Box<T = Int> { value T }
    fun bar(f Box<Int, Str>) void {}
}
```

```error
test.met:3:15: type argument count mismatch: expected 1, got 2
        struct Box<T = Int> { value T }
        fun bar(f Box<Int, Str>) void {}
                  ^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:2:18: expected `,` or `>`, got `=`
    {
        struct Box<T = Int> { value T }
                     ^
        fun bar(f Box<Int, Str>) void {}
```

**A construction is still short a field when a default does not exist**

A default stands where a written type argument would, so leaving `B` out is
the same as writing it. `Nope` does not exist, and `S` still has the two
fields it was declared with, so a construction passing one value is short of
`y`.

```metall
{
    struct S<A, B = Nope> {
        x A
        y Int
    }
    let v = S<Int>(1)
}
```

```error
test.met:2:21: unknown type: Nope
    {
        struct S<A, B = Nope> {
                        ^^^^
            x A

test.met:6:13: missing argument for field: y
        }
        let v = S<Int>(1)
                ^^^^^^^^^
    }
```

```error:self-host
test.met:2:19: expected `,` or `>`, got `=`
    {
        struct S<A, B = Nope> {
                      ^
            x A
```

**A field's value is still checked when a default does not exist**

No field mentions `P`, so nothing at the construction could ever say what it
is and the default is all there is. `Nope` does not exist, which says nothing
about `a` and `b`: both are `Int`, and `"x"` is not one.

```metall
{
    struct S<P = Nope> {
        a Int
        b Int
    }
    let v = S(1, "x")
}
```

```error
test.met:2:18: unknown type: Nope
    {
        struct S<P = Nope> {
                     ^^^^
            a Int

test.met:6:18: type mismatch: expected Int, got Str
        }
        let v = S(1, "x")
                     ^^^
    }
```

```error:self-host
test.met:2:16: expected `,` or `>`, got `=`
    {
        struct S<P = Nope> {
                   ^
            a Int
```

**A type parameter without a default must still be given an argument**

```metall
{
    struct Pair<A, B = Int> {
        a A
        b B
    }
    fun bar(f Pair) void {}
}
```

```error
test.met:6:15: type argument count mismatch: expected 2, got 0
        }
        fun bar(f Pair) void {}
                  ^^^^
    }
```

```error:self-host
test.met:2:22: expected `,` or `>`, got `=`
    {
        struct Pair<A, B = Int> {
                         ^
            a A
```

**A construction needs an argument for every type parameter**

```metall
{
    struct Foo<T, U> {
        one T
        two U
    }

    let x = Foo<Int>(42, 42)
}
```

```error
test.met:7:13: type argument count mismatch: expected 2, got 1
    
        let x = Foo<Int>(42, 42)
                ^^^^^^^^
    }
```

**A type that declares no type parameters takes no type arguments**

```metall
{ fun foo(x Int<Str>) void {} }
```

```error
test.met:1:13: Int does not take type arguments
    { fun foo(x Int<Str>) void {} }
                ^^^^^^^^
```

**A type that takes no type arguments is reported even when the argument names nothing**

Whether `Int` takes type arguments is settled by `Int` alone, so a typo
between the brackets does not hold it up. Both are reported: there is a
spelling to fix and brackets to delete.

```metall
{ fun foo(x Int<Nope>) void {} }
```

```error
test.met:1:17: unknown type: Nope
    { fun foo(x Int<Nope>) void {} }
                    ^^^^
test.met:1:13: Int does not take type arguments
    { fun foo(x Int<Nope>) void {} }
                ^^^^^^^^^
```

**A reference to a type written with the wrong number of arguments still names what was written**

`Pair` takes one argument and `x` gives two, so `Pair<Int, Int>` names no type
at all. `x` is still a reference to something, and `1` is not a reference, so
both messages are reported. The second one spells the element out as
`Pair<Int, Int>`, which is what stands in the signature, rather than leaving
the author to work out which type it means.

```metall module
struct Pair<A> {
    a A
    b A
}

fun f(x &Pair<Int, Int>) void {
}

fun main() void {
    f(1)
}
```

```error
test.met:6:10: type argument count mismatch: expected 1, got 2
    
    fun f(x &Pair<Int, Int>) void {
             ^^^^^^^^^^^^^^
    }

test.met:10:7: type mismatch: expected &Pair<Int, Int>, got Int
    fun main() void {
        f(1)
          ^
    }
```

**A generic struct named in a signature must be given its type arguments**

```metall
{
    struct Foo<T> { value T }
    fun bar(f Foo) void {}
}
```

```error
test.met:3:15: type argument count mismatch: expected 1, got 0
        struct Foo<T> { value T }
        fun bar(f Foo) void {}
                  ^^^
    }
```

**A call needs an argument for every type parameter the function declares**

```metall
{
    fun foo<A, B>(a A, b B) A { a }
    foo.<Int>(1, 2)
}
```

```error
test.met:3:5: type argument count mismatch: expected 2, got 1
        fun foo<A, B>(a A, b B) A { a }
        foo.<Int>(1, 2)
        ^^^^^^^^^
    }
```

**A method that declares no type parameters takes no type arguments**

```metall
{
    struct Foo<T> { one T }
    fun Foo.bar(f Foo) T { f.one }

    let x = Foo<Int>(1)
    x.bar.<Int, Str>()
}
```

```error
test.met:6:5: type argument count mismatch: expected 0, got 2
        let x = Foo<Int>(1)
        x.bar.<Int, Str>()
        ^^^^^^^^^^^^^^^^
    }
```

## Value parameters

A lowercase parameter of a generic declaration is a value parameter: a
constant of the type written after it, fixed per instance. It stands wherever
a type argument does, as an array length included, and a body reads it as a
value.

**A struct with a value parameter is constructed at a value, or infers it from an array**

```metall
{
    struct Digest<size Int> { data [size]U8 }
    let a = Digest<4>([4 of U8(0)])
    let b Digest<8> = Digest([8 of U8(0)])
    a.data.len + b.data.len
}
```

```types
Block: Int
```

```types:self-host
static test.__stmt.a test.__stmt.Digest<4> = test.__stmt.Digest<4>(data = [4 of 0])
static test.__stmt.b test.__stmt.Digest<8> = test.__stmt.Digest<8>(data = [8 of 0])

fun test.__stmt() void {
    let __value Int = {
        test.__stmt.a.data.len + test.__stmt.b.data.len
    }
}
```

**Two values are two types**

```metall
{
    struct Digest<size Int> { data [size]U8 }
    let d Digest<4> = Digest([8 of U8(0)])
}
```

```error
test.met:3:23: type mismatch: expected Digest<4>, got Digest<8>
        struct Digest<size Int> { data [size]U8 }
        let d Digest<4> = Digest([8 of U8(0)])
                          ^^^^^^^^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:3:30: type mismatch: expected [4]U8, got [8]U8
        struct Digest<size Int> { data [size]U8 }
        let d Digest<4> = Digest([8 of U8(0)])
                                 ^^^^^^^^^^^^
    }
```

**The receiver fixes the value for every other parameter of the method**

```metall
{
    struct Digest<size Int> { data [size]U8 }
    fun Digest.eq(d &Digest, other &Digest) Bool { true }
    let a = Digest([8 of U8(0)])
    let b = Digest([12 of U8(0)])
    a.eq(&b)
}
```

```error
test.met:6:10: type mismatch: expected &Digest<8>, got &Digest<12>
        let b = Digest([12 of U8(0)])
        a.eq(&b)
             ^^
    }
```

**A value parameter takes a value and a type parameter takes a type**

```metall
{
    struct Digest<size Int> { data [size]U8 }
    struct Box<T> { value T }
    let a Digest<Str> = Digest([4 of U8(0)])
    let b Box<32> = Box(1)
}
```

```error
test.met:4:11: type argument size must be a value, got Str
        struct Box<T> { value T }
        let a Digest<Str> = Digest([4 of U8(0)])
              ^^^^^^^^^^^
        let b Box<32> = Box(1)

test.met:5:11: type argument T must be a type, got 32
        let a Digest<Str> = Digest([4 of U8(0)])
        let b Box<32> = Box(1)
              ^^^^^^^
    }
```

**A value argument must fit the parameter's type**

```metall
{
    struct Small<n U8> { data [n]U8 }
    fun f(s Small<300>) void {}
}
```

```error
test.met:3:13: literal 300 out of range for U8
        struct Small<n U8> { data [n]U8 }
        fun f(s Small<300>) void {}
                ^^^^^^^^^^
    }
```

**A value parameter has an integer type**

```metall
{
    struct Bad<n Str> { x Int }
}
```

```error
test.met:2:18: value parameter n must have an integer type, got Str
    {
        struct Bad<n Str> { x Int }
                     ^^^
    }
```

**A body reads a value parameter as a constant of its type**

```metall
{
    struct Digest<size Int> { data [size]U8 }
    fun Digest.bytes(d &Digest) Int { size * 2 }
    fun zero<size Int>() [size]U8 { [size of U8(0)] }
    Digest(zero.<4>()).bytes()
}
```

```types
Block: Int
```

```types:self-host
fun test.__stmt() void {
    let __value Int = {
        test.__stmt.Digest.bytes.<4>(&test.__stmt.Digest<4>(data = test.__stmt.zero.<4>()))
    }
}

fun test.__stmt.Digest.bytes<size Int>(d &test.__stmt.Digest<size>) Int {
    size * 2
}

fun test.__stmt.zero<size Int>() [size]U8 {
    [size of 0]
}
```

**A value parameter is not a type**

A lowercase name never parses where a type must stand, so the one slot that
reads a written argument as a type is a raw pointer's.

```metall module
use std.ffi

struct Digest<size Int> { p ffi.Ptr<size> }

fun main() void {}
```

```error
test.met:3:37: size is a value, not a type
    
    struct Digest<size Int> { p ffi.Ptr<size> }
                                        ^^^^
```

```error:self-host
test.met:3:29: type argument T must be a type, got size
    
    struct Digest<size Int> { p ffi.Ptr<size> }
                                ^^^^^^^^^^^^^
```

**An array length is a value**

```metall
{
    struct S<T> { a [T]U8 }
}
```

```error
test.met:2:22: array length must be an integer literal or a value parameter, got T
    {
        struct S<T> { a [T]U8 }
                         ^
    }
```

**A value parameter reaches a method through a parameter of the owner's type**

`bytes` takes no `Digest`, so no instance ever reaches it and there is no
value for `size` to be. `fun Digest.bytes(d &Digest)` would read it.

```metall
{
    struct Digest<size Int> { data [size]U8 }
    fun Digest.bytes() Int { size }
}
```

```error
test.met:3:30: size belongs to Digest, but this method has no Digest parameter to read it from: add `d &Digest`
        struct Digest<size Int> { data [size]U8 }
        fun Digest.bytes() Int { size }
                                 ^^^^
    }
```

```error:self-host
```

**A forwarded value parameter keeps its type**

```metall
{
    struct Wide<n Int> { data [n]U8 }
    struct Narrow<n U8> { inner Wide<n> }
}
```

```error
test.met:3:33: type mismatch: expected Int, got U8
        struct Wide<n Int> { data [n]U8 }
        struct Narrow<n U8> { inner Wide<n> }
                                    ^^^^^^^
    }
```

**A value parameter may default**

```metall
{
    struct Ring<T, size Int = 16> { items [size]T }
    let r Ring<Int> = Ring([16 of Int(0)])
    r.items.len
}
```

```types
Block: Int
```

```error:self-host
test.met:2:29: expected `,` or `>`, got `=`
    {
        struct Ring<T, size Int = 16> { items [size]T }
                                ^
        let r Ring<Int> = Ring([16 of Int(0)])
```

**A default must fit the parameter's type**

```metall
{
    struct Small<n U8 = 300> { data [n]U8 }
}
```

```error
test.met:2:25: literal 300 out of range for U8
    {
        struct Small<n U8 = 300> { data [n]U8 }
                            ^^^
    }
```

```error:self-host
test.met:2:23: expected `,` or `>`, got `=`
    {
        struct Small<n U8 = 300> { data [n]U8 }
                          ^
    }
```

**A static member through an instance takes the owner's value**

```metall
{
    struct Digest<size Int> { data [size]U8 }
    fun Digest.zero() Digest { Digest([size of U8(0)]) }
    let d = Digest<4>.zero()
    d.data.len
}
```

```types
Block: Int
```

```types:self-host
fun test.__stmt() void {
    let __value Int = {
        let d test.__stmt.Digest<4> = test.__stmt.Digest.zero.<4>()
        d.data.len
    }
}

fun test.__stmt.Digest.zero<size Int>() test.__stmt.Digest<size> {
    test.__stmt.Digest<size>(data = [size of 0])
}
```

**Explicit arguments fill the function's own parameters, the owner's go on the owner**

```metall
{
    struct Box<T> { value T }
    fun Box.make(v T) Box { Box(v) }
    let a = Box<Int>.make(1)
    let b = Box.make.<Int>(1)
}
```

```error
test.met:5:13: type argument count mismatch: expected 0, got 1
        let a = Box<Int>.make(1)
        let b = Box.make.<Int>(1)
                ^^^^^^^^^^^^^^
    }
```

**An array length must fit Int**

```metall
{
    let a = [99999999999999999999 of U8(0)]
}
```

```error
test.met:2:14: literal 99999999999999999999 out of range for Int
    {
        let a = [99999999999999999999 of U8(0)]
                 ^^^^^^^^^^^^^^^^^^^^
    }
```

**A shape can name a struct of its own module by a value parameter**

`HasBox` hands its own `size` on to `Box<size>`, and `Maker.box` returns a
`Box<4>`.

```metall module
struct Box<size Int> { data [size]U8 }

shape HasBox<size Int> {
    fun HasBox.box(h &HasBox) Box<size>
}

struct Maker { seed U8 }

fun Maker.box(m &Maker) Box<4> { Box<4>([4 of m.seed]) }

fun first<size Int, T HasBox<size>>(t &T) U8 {
    let b = t.box()
    b.data[0]
}

fun main() void {
    let m = Maker(7)
    _ = first(&m)
}
```

## Module constants

A module-level constant is initialized before anything runs, so its value must
be one the program does not have to run to produce.

**A constant may be built from literals, other constants, and addresses of them**

```metall module
struct Foo { x Int }

let base = 10

let doubled = base * 2

let at_base = &base

let point = Foo(1)

let x = point.x

fun main() void {
    DebugIntern.print_int(doubled + at_base.* + x)
}
```

```error
```

**A module-level constant may not call a function**

```metall module
let x = 'a'.to_u32()

fun main() void {}
```

```error
test.met:1:9: module-level constant must be a constant expression
    let x = 'a'.to_u32()
            ^^^^^^^^^^^^
```

**A namespaced constant must be declared where its owner is**

Declaring one anywhere else would give the type a member that exists for only
part of the program.

```metall module
struct Foo { x Int }

fun f() Int {
    let Foo.max = 5
    0
}

fun main() void {}
```

```error
test.met:4:9: a namespaced constant must be declared in the same scope as `Foo`
    fun f() Int {
        let Foo.max = 5
            ^^^^^^^
        0
```

```error:self-host
test.met:4:9: cannot declare a constant on `Foo`: `Foo` is not declared in this block
    fun f() Int {
        let Foo.max = 5
            ^^^^^^^
        0
```

**A namespaced constant may not have the name of a field**

```metall module
struct Foo { max Int }

let Foo.max = 5

fun main() void {}
```

```error
test.met:3:5: constant name conflicts with field: test.Foo.max
    
    let Foo.max = 5
        ^^^^^^^
```

**A module-level constant may hold any primitive value**

```metall module
let a = 42
let b = "hello"
let c = true
let d = 'x'
fun main() void {}
```

```error
```

**A module-level constant may hold a struct or an array, and bodies may read it**

```metall module
struct Point { x Int y Int }
let origin = Point(0, 0)
let primes = [2, 3, 5]
fun get_x() Int { origin.x }
fun first() Int { primes[0] }
fun main() void {}
```

```error
```

**A constant may read one written above it**

```metall module
let x = 42
let y = x
fun main() void {}
```

```error
```

**A constant may hold the address of one written above it**

```metall module
let x = 42
let y = &x
fun main() void {}
```

```error
```

**A module-level constant may narrow a literal to a sized integer**

```metall module
let x = U8(32)
fun main() void {}
```

```error
```

**A module-level constant's value must have the type written for it**

```metall module
let s Str = 123
fun main() void {}
```

```error
test.met:1:13: type mismatch: expected Str, got Int
    let s Str = 123
                ^^^
    fun main() void {}
```

**A module-level constant takes its type from the annotation even when the value names nothing**

`missing_name` does not exist, but `n` is written as a `Str`, and a constant
takes its type from the annotation rather than from the value. So `n` is a
`Str` in `main`, and passing it where an `Int` belongs is reported as well.

```metall module
let n Str = missing_name

fun main() void {
    DebugIntern.print_int(n)
}
```

```error
test.met:1:13: unknown identifier: missing_name
    let n Str = missing_name
                ^^^^^^^^^^^^
    

test.met:4:27: type mismatch: expected Int, got Str
    fun main() void {
        DebugIntern.print_int(n)
                              ^
    }
```

**A namespaced constant is readable from another constant and from a body**

```metall module
struct Foo { x Int }
let Foo.max = 123
let near_max = Foo.max - 1
fun read_max() Int { Foo.max }
```

```error
```

**A namespaced constant may not have the name of a method**

```metall module
struct Foo { x Int }
fun Foo.max() Int { 1 }
let Foo.max = 5
```

```error
test.met:3:5: symbol already defined: test.Foo.max
    fun Foo.max() Int { 1 }
    let Foo.max = 5
        ^^^^^^^
```

**One type cannot have two namespaced constants of one name**

```metall module
struct Foo { x Int }
let Foo.max = 5
let Foo.max = 6
```

```error
test.met:3:5: symbol already defined: test.Foo.max
    let Foo.max = 5
    let Foo.max = 6
        ^^^^^^^
```

**A struct declared in a function may have a namespaced constant there**

```metall module
fun f() Int {
    struct Foo { x Int }
    let Foo.max = 5
    Foo.max
}
```

```error
```

**A union may have namespaced constants, and one may read another**

```metall module
union Num = Int | Bool
let Num.zero = 0
let Num.one = Num.zero + 1
fun read() Int { Num.zero }
```

```error
```

**A constant cannot read one written below it**

Constants are set up in the order they are written, so `y` can only read a
name bound above it, and `x` is not there yet. Whether a value is constant
follows from the names it uses, and `x` is bound to nothing here, so `y` is
not reported as non-constant on top of that.

```metall module
let y = x
let x = 42
fun main() void {}
```

```error
test.met:1:9: unknown identifier: x
    let y = x
            ^
    let x = 42
```

**An unknown name in a module-level constant is the only thing reported**

`1` is a constant, but a sum is constant only if both sides are, and
`zzz_missing` does not exist. The name is the one thing to fix.

```metall module
let g = 1 + zzz_missing
fun main() void {}
```

```error
test.met:1:13: unknown identifier: zzz_missing
    let g = 1 + zzz_missing
                ^^^^^^^^^^^
    fun main() void {}
```

**A call in a module-level constant is reported beside an unknown name**

`mk()` has to run to produce its value, so `g` is not a constant however
`zzz_missing` turns out. Both are reported.

```metall module
fun mk() Int { 3 }
let g = mk() + zzz_missing
fun main() void {}
```

```error
test.met:2:16: unknown identifier: zzz_missing
    fun mk() Int { 3 }
    let g = mk() + zzz_missing
                   ^^^^^^^^^^^
    fun main() void {}

test.met:2:9: module-level constant must be a constant expression
    fun mk() Int { 3 }
    let g = mk() + zzz_missing
            ^^^^^^^^^^^^^^^^^^
    fun main() void {}
```

**A module-level constant whose declared type is unknown still reads its value**

`Nope` does not exist, so nothing types `top`. The value is written on its own
and is still checked: the `Str` among the `Int`s and the name that does not
exist are both reported. Whether the whole thing is constant follows from the
names it uses, and `zzz_missing` is bound to nothing, so `top` is not reported
as non-constant on top of that.

```metall module
let top Nope = [1, "two", zzz_missing]
fun main() void {}
```

```error
test.met:1:9: unknown type: Nope
    let top Nope = [1, "two", zzz_missing]
            ^^^^
    fun main() void {}

test.met:1:20: array literal element type mismatch: expected Int, got Str
    let top Nope = [1, "two", zzz_missing]
                       ^^^^^
    fun main() void {}

test.met:1:27: unknown identifier: zzz_missing
    let top Nope = [1, "two", zzz_missing]
                              ^^^^^^^^^^^
    fun main() void {}
```

**An allocator is still an allocator when the declared type is unknown**

An arena has to be created inside the function that uses it, or nothing shows
where an allocation came from. That follows from the value `Arena()`, whatever
the name beside `g` turned out to be.

```metall module
let g Nope = Arena()
fun main() void {}
```

```error
test.met:1:7: unknown type: Nope
    let g Nope = Arena()
          ^^^^
    fun main() void {}

test.met:1:1: an allocator cannot be a module-level constant: create it inside a function
    let g Nope = Arena()
    ^^^^^^^^^^^^^^^^^^^^
    fun main() void {}
```

**A module-level constant whose value builds a type that does not exist keeps its name**

`Nope` does not exist, so nothing types `y`. `y` is the name of a module-level
constant all the same, so reading it in `main` reports nothing further. A value
built out of a name that does not exist is neither constant nor non-constant,
so `y` is not reported for that either: the name is the whole mistake.

```metall module
let y = Nope(1)
fun main() void {
    let z = y.one
}
```

```error
test.met:1:9: unknown type: Nope
    let y = Nope(1)
            ^^^^
    fun main() void {
```

**Every value in a module-level array is checked on its own**

`Nope` and `Other` name nothing and stand in two different elements, so each is
reported where it is written. Neither says anything about whether `ys` can be
worked out before the program runs, so nothing about const-ness is reported on
top of them.

```metall module
let ys = [Nope(1), Other(2)]
fun main() void {}
```

```error
test.met:1:11: unknown type: Nope
    let ys = [Nope(1), Other(2)]
              ^^^^
    fun main() void {}

test.met:1:20: unknown type: Other
    let ys = [Nope(1), Other(2)]
                       ^^^^^
    fun main() void {}
```

**A struct that stores itself may be written into an array**

`Node` stores a `Node`, so it has no size, and that is reported where the field
is written. What `next` should have been is not known, so the `0` written for
it is not held against it. The array below is still checked, and `true` is not
an `Int`.

```metall module
struct Node {
    next Node
    id Int
}

let xs = [Node(0, true)]

fun main() void {}
```

```error
test.met:2:5: recursive type Node has infinite size; break the cycle with a reference (`&` or `?&`)
    struct Node {
        next Node
        ^^^^^^^^^
        id Int

test.met:6:19: type mismatch: expected Int, got Bool
    
    let xs = [Node(0, true)]
                      ^^^^
```

**Two module-level constants of one name do not compile**

```metall module
let x = 1
let x = 2
fun main() void {}
```

```error
test.met:2:5: symbol already defined: x
    let x = 1
    let x = 2
        ^
    fun main() void {}
```

**A constant may be built from arithmetic, indexing, subslicing, and enum data**

```metall module
enum Level(weight Int) U8 = low(1) | high(10)
struct Point { x Int y Int }
let base = 42
let neg = -base
let sum = base + 8
let pt = Point(1, 2)
let arr = [10, 20, 30]
let idx = arr[1]
let sl = [1, 2, 3][1..]
let lvl = Level.high
let w = Level.low.weight + Level.high.weight
fun main() void {}
```

```error
```

## Nocopy

A nocopy value has exactly one owner, so every use that would duplicate it is
an error. Movement is not duplication: a value nothing else still owns may be
handed on freely. A FRESH value (a construction, a call result) has no other
owner yet. A PLACE (a field read, an element, what a reference points at) is
owned by whatever it was read out of, and reading it out again would leave
two owners of one resource. A local name or a parameter owns its value. Using
it by value moves the value out of it, like a fresh value is handed on. The
name holds nothing afterwards, so using it again is an error.

**A fresh nocopy value may be bound, passed, and stored**

```metall module
nocopy struct Handle { id Int }

struct Wrapper { h Handle }

fun make() Handle { Handle(1) }

fun use_ref(h &Handle) Int { h.id }

fun main() void {
    let a = Handle(1)
    let b = make()
    let w = Wrapper(Handle(2))
    let arr = [Handle(3), Handle(4)]
    DebugIntern.print_int(use_ref(&a) + use_ref(&b) + w.h.id + arr[0].id)
}
```

```error
```

**A `try` of a new nocopy value hands on a new value**

```metall module
nocopy struct Handle { id Int }

struct Pair {
    h Handle
    n Int
}

fun open(id Int) !Handle {
    Handle(id)
}

fun bind(id Int) !Int {
    let h = try open(id)
    h.id
}

fun give(id Int) !Handle {
    return try open(id)
}

fun give_tail(id Int) !Handle {
    try open(id)
}

fun build(id Int) !Pair {
    Pair(try open(id), 1)
}
```

```error
```

**A `match` hands on a new nocopy value when every arm does**

`pick` builds a new `Handle` in each arm. In `unwrap` the arm hands back its
binding `h`, which leaves the function like any returned local.

```metall module
nocopy struct Handle { id Int }

fun open(id Int) !Handle {
    Handle(id)
}

fun pick(k ?Int) Handle {
    let h = match k {
        case Int i: Handle(i)
        case None: Handle(0)
    }
    h
}

fun unwrap(id Int) Handle {
    match open(id) {
        case Handle h: h
        case Err: Handle(0)
    }
}
```

```error
```

**A `when` hands on a new nocopy value when every arm does**

`pick` builds a new `Handle` in each arm. `reuse` reads one out of `r` in its
else, which is a copy there like anywhere else.

```metall module
nocopy struct Handle { id Int }

fun pick(n Int) Handle {
    let h = when n {
        case 1: Handle(1)
        else: Handle(0)
    }
    h
}

fun reuse(n Int, r &Handle) Handle {
    let h = when n {
        case 1: Handle(1)
        else: r.*
    }
    h
}
```

```error
test.met:14:15: cannot copy value of nocopy type test.Handle
            case 1: Handle(1)
            else: r.*
                  ^^^
        }
```

**Reading a nocopy name after binding it to a second name is an error**

`h.id` on the last line is an error. `let h2 = h` moves the `Handle` out of
`h`, and the report shows that line as the place where the value went. `h2`
owns the value now, so reading `h2.id` is fine.

```metall module
nocopy struct Handle { id Int }

fun main() void {
    let h = Handle(1)
    let h2 = h
    DebugIntern.print_int(h.id + h2.id)
}
```

```error
test.met:6:27: `h` cannot be used: its value was moved
        let h2 = h
        DebugIntern.print_int(h.id + h2.id)
                              ^
    }
    test.met:5:14: moved here
            let h2 = h
                     ^
```

**Every use of a nocopy name after its move is an error, whatever the use is**

`take(h)` moves the `Handle` out of `h`. Each line after it uses `h` again and
is reported on its own, `[h, h]` twice: a constructor argument, an array
element, a receiver taken by value (`get`), a receiver that is only borrowed
(`peek`), an argument of a generic function. Every report shows `take(h)` as
the place where the value went, also after another by-value use in between.

A by-value capture is no move. It copies `h` into the closure, so it is
reported as a copy.

```metall module
nocopy struct Handle { id Int }

struct Wrapper { h Handle }

fun take(h Handle) Int { h.id }

fun Handle.get(h Handle) Int { h.id }

fun Handle.peek(h &Handle) Int { h.id }

fun id_of<T>(x T) Int { 1 }

fun main() void {
    let h = Handle(1)
    DebugIntern.print_int(take(h))
    let w = Wrapper(h)
    let arr = [h, h]
    let f = fun[h]() Int { h.id }
    DebugIntern.print_int(h.get())
    DebugIntern.print_int(h.peek())
    DebugIntern.print_int(id_of(h))
}
```

```error
test.met:16:21: `h` cannot be used: its value was moved
        DebugIntern.print_int(take(h))
        let w = Wrapper(h)
                        ^
        let arr = [h, h]
    test.met:15:32: moved here
            DebugIntern.print_int(take(h))
                                       ^

test.met:17:16: `h` cannot be used: its value was moved
        let w = Wrapper(h)
        let arr = [h, h]
                   ^
        let f = fun[h]() Int { h.id }
    test.met:15:32: moved here
            DebugIntern.print_int(take(h))
                                       ^

test.met:17:19: `h` cannot be used: its value was moved
        let w = Wrapper(h)
        let arr = [h, h]
                      ^
        let f = fun[h]() Int { h.id }
    test.met:15:32: moved here
            DebugIntern.print_int(take(h))
                                       ^

test.met:18:17: cannot copy value of nocopy type test.Handle
        let arr = [h, h]
        let f = fun[h]() Int { h.id }
                    ^
        DebugIntern.print_int(h.get())

test.met:19:27: `h` cannot be used: its value was moved
        let f = fun[h]() Int { h.id }
        DebugIntern.print_int(h.get())
                              ^
        DebugIntern.print_int(h.peek())
    test.met:15:32: moved here
            DebugIntern.print_int(take(h))
                                       ^

test.met:20:27: `h` cannot be used: its value was moved
        DebugIntern.print_int(h.get())
        DebugIntern.print_int(h.peek())
                              ^
        DebugIntern.print_int(id_of(h))
    test.met:15:32: moved here
            DebugIntern.print_int(take(h))
                                       ^

test.met:21:33: `h` cannot be used: its value was moved
        DebugIntern.print_int(h.peek())
        DebugIntern.print_int(id_of(h))
                                    ^
    }
    test.met:15:32: moved here
            DebugIntern.print_int(take(h))
                                       ^
```

**Using a nocopy name by value moves its value, whatever the use is**

Nothing is reported. Each name below owns a `Handle` and is used by value
once, and no name is used after that: bound to a second name, passed, stored
in a struct, an array and a union, taken as a by-value receiver, assigned to
a place, matched by value, unwrapped with `try`, and passed on by a parameter.

```metall module
nocopy struct Handle { id Int }

struct Wrapper { h Handle }

union Resource = Handle | Int

fun take(h Handle) Int { h.id }

fun forward(h Handle) Int { take(h) }

fun Handle.get(h Handle) Int { h.id }

fun main() void {
    let a = Handle(1)
    let a2 = a
    let b = Handle(2)
    DebugIntern.print_int(take(b))
    let c = Handle(3)
    let w = Wrapper(c)
    let d = Handle(4)
    let arr = [d]
    let e = Handle(5)
    let r = Resource(e)
    let f = Handle(6)
    DebugIntern.print_int(f.get())
    let g = Handle(7)
    mut h = Handle(8)
    h = g
    let maybe ?Handle = Handle(9)
    match maybe {
        case Handle m: DebugIntern.print_int(take(m))
        case None: DebugIntern.print_int(0)
    }
    let found ?Handle = Handle(11)
    let t = try found else { return void }
    DebugIntern.print_int(forward(Handle(10)))
    DebugIntern.print_int(a2.id + w.h.id + arr[0].id + h.id + t.id)
}
```

```error
```

**A nocopy name can be borrowed, changed and read before it is moved**

Nothing is reported. `h` is changed through `bump`, assigned a field, read
and borrowed, and only then `take(h)` moves it. Nothing uses `h` after that.

```metall module
nocopy struct Handle { id Int }

fun Handle.bump(h &mut Handle) void {
    h.id += 1
}

fun peek(h &Handle) Int { h.id }

fun take(h Handle) Int { h.id }

fun main() void {
    mut h = Handle(1)
    h.bump()
    h.id = h.id + peek(&h)
    DebugIntern.print_int(take(h))
}
```

```error
```

**Using a nocopy name is an error wherever its move may already have run**

All three reports are about code that runs after a move. `peek(&a)` runs
after `take(a)`. The `defer` runs when `main` ends, which is after `take(b)`,
although it is written before it. `take(c)` runs once per iteration and `c` is
declared before the loop, so the second iteration finds `c` moved by the
first. `d` is declared inside the loop and gets a new `Handle` in every
iteration, so `take(d)` is fine.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun main() void {
    let a = Handle(1)
    DebugIntern.print_int(take(a))
    DebugIntern.print_int(peek(&a))
    let b = Handle(2)
    defer { DebugIntern.print_int(peek(&b)) }
    DebugIntern.print_int(take(b))
    let c = Handle(3)
    for i in 0..2 {
        DebugIntern.print_int(take(c))
        let d = Handle(4)
        DebugIntern.print_int(take(d))
    }
}
```

```error
test.met:10:33: `a` cannot be used: its value was moved
        DebugIntern.print_int(take(a))
        DebugIntern.print_int(peek(&a))
                                    ^
        let b = Handle(2)
    test.met:9:32: moved here
            DebugIntern.print_int(take(a))
                                       ^

test.met:12:41: `b` cannot be used: its value was moved
        let b = Handle(2)
        defer { DebugIntern.print_int(peek(&b)) }
                                            ^
        DebugIntern.print_int(take(b))
    test.met:13:32: moved here
            DebugIntern.print_int(take(b))
                                       ^

test.met:16:36: `c` cannot be moved here: an earlier iteration of the loop moved its value
        for i in 0..2 {
            DebugIntern.print_int(take(c))
                                       ^
            let d = Handle(4)
```

**A generic body that moves a by-value parameter can take a nocopy type**

Only `twice(Res(2))` is reported. `wrap` moves `v` into the `Box`, and
`forward` moves its `v` into `wrap`. `or_else` moves `o` where `try` takes its
payload, and `fallback` where it returns it. None of them uses a parameter
after its move, so none copies a `T` and all take a `Res`. `twice` uses `v` a
second time. For a `T` that can be copied that is a copy, so `twice` itself is
fine, and it is reported where `Res` is put in for its `T`.

```metall module
nocopy struct Res { id Int }

struct Box<T> { v T }

fun wrap<T>(v T) Box<T> { Box(v) }

fun forward<T>(v T) Box<T> { wrap(v) }

fun or_else<T>(o ?T, fallback T) T {
    try o else { return fallback }
}

fun twice<T>(v T) [2]T { [v, v] }

fun main() void {
    let b = forward(Res(1))
    let e = or_else(Option(Res(3)), Res(4))
    let t = twice(Res(2))
    DebugIntern.print_int(b.v.id + e.id)
}
```

```error
test.met:18:13: cannot copy value of nocopy type test.Res: twice copies its T at test.met:13:27
        let e = or_else(Option(Res(3)), Res(4))
        let t = twice(Res(2))
                ^^^^^^^^^^^^^
        DebugIntern.print_int(b.v.id + e.id)
```

**A generic body that uses a by-value parameter after moving it cannot take a nocopy type**

Only `late(Res(2))` is reported, with the place where `late` copies its `T`.
`early` borrows `v` and then moves it into the `Box`, which every type allows.
`late` moves `v` into the `Box` first and borrows it afterwards. For a `T`
that can be copied the `Box` gets a copy and `v` still holds its value, so
`late(3)` is fine. A `Res` cannot be copied.

```metall module
nocopy struct Res { id Int }

struct Box<T> { v T }

fun size_of<T>(v &T) Int { 1 }

fun early<T>(v T) Box<T> {
    DebugIntern.print_int(size_of(&v))
    Box(v)
}

fun late<T>(v T) Box<T> {
    let b = Box(v)
    DebugIntern.print_int(size_of(&v))
    b
}

fun main() void {
    let a = early(Res(1))
    let b = late(Res(2))
    let c = late(3)
    DebugIntern.print_int(a.v.id + b.v.id + c.v)
}
```

```error
test.met:20:13: cannot copy value of nocopy type test.Res: late copies its T at test.met:13:17
        let a = early(Res(1))
        let b = late(Res(2))
                ^^^^^^^^^^^^
        let c = late(3)
```

**A generic body that uses a `match` subject after an arm took its `T` cannot take a nocopy type**

`twice(b)` is reported. The arm `case T v` takes the `T` out of `o`, and
`count(&o)` uses `o` after that. With `Either<Bool>` that copies a `Bool`,
which is fine. With `Either<Handle>` the `Handle` would have two owners. The
arm before it takes an `Int` out of `o`, which can always be copied and does
not change what the second arm does.

```metall module
nocopy struct Handle { id Int }

union Either<T> = Int | T

fun sink<T>(v T) Int { 2 }

fun count<T>(o &Either<T>) Int { 3 }

fun twice<T>(o Either<T>) Int {
    match o {
        case Int i: i
        case T v: sink(v) + count(&o)
    }
}

fun main() void {
    let a Either<Bool> = true
    let b Either<Handle> = Handle(1)
    DebugIntern.print_int(twice(a) + twice(b))
}
```

```error
test.met:19:38: cannot copy value of nocopy type test.Handle: twice copies its T at test.met:12:16
        let b Either<Handle> = Handle(1)
        DebugIntern.print_int(twice(a) + twice(b))
                                         ^^^^^^^^
    }
```

**A nocopy name moved in one branch of an `if` cannot be used after the `if`**

Only `peek(&h)` in `after` is reported. The branch that moves `h` may have
run by then. In `either` the two branches never run together, so one may
move `h` while the other borrows it. In `both` each branch moves `h`, and
nothing uses it after the `if`.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun either(c Bool) Int {
    let h = Handle(1)
    if c {
        take(h)
    } else {
        peek(&h)
    }
}

fun both(c Bool) Int {
    let h = Handle(2)
    if c { take(h) } else { take(h) + 1 }
}

fun after(c Bool) Int {
    let h = Handle(3)
    if c {
        DebugIntern.print_int(take(h))
    }
    peek(&h)
}
```

```error
test.met:26:11: `h` cannot be used: its value was moved
        }
        peek(&h)
              ^
    }
    test.met:24:36: moved here
                DebugIntern.print_int(take(h))
                                           ^
```

**A branch that leaves does not move a nocopy name for the code after it**

Nothing is reported. The branch in `returns` moves `h` and returns, so
`peek(&h)` after the `if` only runs when the branch did not. In `jumps` the
two branches that move `h` end in `continue` and `break`, and `h` is declared
inside the loop, so the next iteration has a new one.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun returns(c Bool) Int {
    let h = Handle(1)
    if c {
        return take(h)
    }
    peek(&h)
}

fun jumps() Int {
    mut sum = 0
    for i in 0..4 {
        let h = Handle(i)
        if i == 1 {
            sum = sum + take(h)
            continue
        }
        if i == 3 {
            sum = sum + take(h)
            break
        }
        sum = sum + peek(&h)
    }
    sum
}
```

```error
```

**A `continue` after a move carries the move into the next iteration**

Both uses of `h` are reported. `h` is declared before the loop. The branch
moves it and jumps to the next iteration, which then either moves `h` a second
time or borrows it.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun main() void {
    let h = Handle(1)
    mut sum = 0
    for i in 0..2 {
        if i == 0 {
            sum = sum + take(h)
            continue
        }
        sum = sum + peek(&h)
    }
    DebugIntern.print_int(sum)
}
```

```error
test.met:12:30: `h` cannot be moved here: an earlier iteration of the loop moved its value
            if i == 0 {
                sum = sum + take(h)
                                 ^
                continue

test.met:15:27: `h` cannot be used: its value was moved
            }
            sum = sum + peek(&h)
                              ^
        }
    test.met:12:30: moved here
                    sum = sum + take(h)
                                     ^
```

**A loop cannot move a nocopy name twice without assigning it in between**

`take(h)` in `drain` and in `inner` is reported. The condition of the loop in
`drain` runs before every iteration and moves `h` each time. In `inner` the
outer loop declares `h` once per iteration, and the inner loop moves it
twice. `refill` moves `h` in the loop body and assigns it again before the
condition reads it, so `h` has a value in every iteration and after the loop.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun refill() Int {
    mut h = Handle(1)
    mut sum = 0
    for peek(&h) < 4 {
        let next = peek(&h) + 1
        sum = sum + take(h)
        h = Handle(next)
    }
    sum + take(h)
}

fun drain() Int {
    let h = Handle(2)
    mut n = 0
    for take(h) > n {
        n = n + 1
    }
    n
}

fun inner() Int {
    mut sum = 0
    for i in 0..2 {
        let h = Handle(i)
        for j in 0..2 {
            sum = sum + take(h)
        }
    }
    sum
}
```

```error
test.met:21:14: `h` cannot be moved here: an earlier iteration of the loop moved its value
        mut n = 0
        for take(h) > n {
                 ^
            n = n + 1

test.met:32:30: `h` cannot be moved here: an earlier iteration of the loop moved its value
            for j in 0..2 {
                sum = sum + take(h)
                                 ^
            }
```

**Assigning a moved nocopy name gives it a value again**

Only `h.id = 3` in `field` is reported. In `whole` each `h = Handle(...)`
puts a new value into `h` after a move, so the uses after it are fine, also
in the loop, where every iteration moves `h` and then assigns it again.
Assigning a field of `h` puts no value into `h`.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun whole() Int {
    mut h = Handle(1)
    mut sum = take(h)
    h = Handle(2)
    sum = sum + peek(&h)
    for i in 0..2 {
        sum = sum + take(h)
        h = Handle(3)
    }
    sum + take(h)
}

fun field() Int {
    mut h = Handle(4)
    let n = take(h)
    h.id = 3
    n
}
```

```error
test.met:22:5: `h` cannot be used: its value was moved
        let n = take(h)
        h.id = 3
        ^
        n
    test.met:21:18: moved here
            let n = take(h)
                         ^
```

**A move on the right side of `and` may have run**

Only `peek(&h)` in `after` is reported. `take(h)` runs when `c` is true, so
`h` may be moved once the `if` is over. In `last` nothing uses `h` after the
`and`.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun last(c Bool) Bool {
    let h = Handle(1)
    c and take(h) == 1
}

fun after(c Bool) Int {
    let h = Handle(2)
    if c and take(h) == 2 {
        return 1
    }
    peek(&h)
}
```

```error
test.met:17:11: `h` cannot be used: its value was moved
        }
        peek(&h)
              ^
    }
    test.met:14:19: moved here
            if c and take(h) == 2 {
                          ^
```

**A nocopy name cannot be used twice in one expression once the first use moved it**

Both lines are reported. The operands of `+` run from left to right, so
`take(h)` has moved `h` when `peek(&h)` or the second `take(h)` runs.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun main() void {
    let h = Handle(1)
    DebugIntern.print_int(take(h) + peek(&h))
    let g = Handle(2)
    DebugIntern.print_int(take(g) + take(g))
}
```

```error
test.met:9:43: `h` cannot be used: its value was moved
        let h = Handle(1)
        DebugIntern.print_int(take(h) + peek(&h))
                                              ^
        let g = Handle(2)
    test.met:9:32: moved here
            DebugIntern.print_int(take(h) + peek(&h))
                                       ^

test.met:11:42: `g` cannot be used: its value was moved
        let g = Handle(2)
        DebugIntern.print_int(take(g) + take(g))
                                             ^
    }
    test.met:11:32: moved here
            DebugIntern.print_int(take(g) + take(g))
                                       ^
```

**A call cannot move a nocopy name after an earlier argument took a reference to it**

`h` in `both(&h, h)` is reported. A call reads its arguments from left to
right and hands all of them on together. `both` would get a reference to `h`
next to the value that just moved out of `h`.

```metall module
nocopy struct Handle { id Int }

fun both(r &Handle, h Handle) void {}

fun main() void {
    let h = Handle(1)
    both(&h, h)
}
```

```error
test.met:7:14: `h` cannot be moved: an earlier part of the same expression may point at it
        let h = Handle(1)
        both(&h, h)
                 ^
    }
    test.met:7:10: held here
            both(&h, h)
                 ^^
```

**A nocopy name cannot be moved inside a later argument of a call that took a reference to it**

`h` in `wrap(h)` is reported. `both` has read `&h` by the time `wrap(h)` moves
`h`.

```metall module
nocopy struct Handle { id Int }

fun both(r &Handle, h Handle) void {}

fun wrap(h Handle) Handle { h }

fun main() void {
    let h = Handle(1)
    both(&h, wrap(h))
}
```

```error
test.met:9:19: `h` cannot be moved: an earlier part of the same expression may point at it
        let h = Handle(1)
        both(&h, wrap(h))
                      ^
    }
    test.met:9:10: held here
            both(&h, wrap(h))
                 ^^
```

**A nocopy name cannot be moved inside a block that is a later argument of a call that took a reference to it**

`h` in `let moved = h` is reported. `both` has read `&h` by the time the block
moves `h`.

```metall module
nocopy struct Handle { id Int }

fun both(r &Handle, h Handle) void {}

fun main() void {
    let h = Handle(1)
    both(&h, {
        let moved = h
        moved
    })
}
```

```error
test.met:8:21: `h` cannot be moved: an earlier part of the same expression may point at it
        both(&h, {
            let moved = h
                        ^
            moved
    test.met:7:10: held here
            both(&h, {
                 ^^
```

**A struct construction cannot move a nocopy name after an earlier field took a reference to it**

`h` in `Pair(&h, h)` is reported. The `Pair` would hold a reference to `h`
next to the value that moved out of `h`.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    r &Handle
    h Handle
}

fun main() void {
    let h = Handle(1)
    let pair = Pair(&h, h)
}
```

```error
test.met:10:25: `h` cannot be moved: an earlier part of the same expression may point at it
        let h = Handle(1)
        let pair = Pair(&h, h)
                            ^
    }
    test.met:10:21: held here
            let pair = Pair(&h, h)
                            ^^
```

**A method call cannot move the nocopy name it is called on**

`h` in `h.send_to(h)` is reported. `h.send_to` hands a reference to `h` to the
method, and the argument moves `h`.

```metall module
nocopy struct Handle { id Int }

fun Handle.send_to(h &Handle, other Handle) void {}

fun main() void {
    let h = Handle(1)
    h.send_to(h)
}
```

```error
test.met:7:15: `h` cannot be moved: an earlier part of the same expression may point at it
        let h = Handle(1)
        h.send_to(h)
                  ^
    }
    test.met:7:5: held here
            h.send_to(h)
            ^^^^^^^^^
```

```error:self-host
test.met:7:15: `h` cannot be moved: an earlier part of the same expression may point at it
        let h = Handle(1)
        h.send_to(h)
                  ^
    }
    test.met:7:5: held here
            h.send_to(h)
            ^
```

**An expression can move a nocopy name after an earlier part read a plain value out of it**

Nothing is reported. `a.id` and `peek(&b)` are `Int`s. An `Int` cannot point
at anything, so `a` and `b` can move later in the same call.

```metall module
nocopy struct Handle { id Int }

fun peek(h &Handle) Int { h.id }

fun both(id Int, h Handle) void {}

fun main() void {
    let a = Handle(1)
    both(a.id, a)
    let b = Handle(2)
    both(peek(&b), b)
}
```

```error
```

**An expression can move a nocopy name after an earlier part read a struct of plain values out of it**

Nothing is reported. `h.spot()` is a `Spot` of two `Int`s, and such a struct
cannot point at `h`.

```metall module
nocopy struct Handle { id Int }

struct Spot {
    x Int
    y Int
}

fun Handle.spot(h &Handle) Spot { Spot(h.id, h.id) }

fun place(spot Spot, h Handle) void {}

fun main() void {
    let h = Handle(1)
    place(h.spot(), h)
}
```

```error
```

**A method that takes a plain value can take the nocopy name that the value was read out of**

Nothing is reported. `Tag.plus` takes its `Tag` by value, so `h.tag.plus(h)`
holds a copy of two `Int`s while it moves `h`.

```metall module
struct Tag {
    x Int
    y Int
}

nocopy struct Handle { tag Tag }

fun Tag.plus(t Tag, h Handle) void {}

fun main() void {
    let h = Handle(Tag(1, 2))
    h.tag.plus(h)
}
```

```error
```

**A method that borrows a field of a nocopy name cannot take that name**

`h` in `h.tag.merge(h)` is reported. `Tag.merge` takes a `&Tag`, so the call
holds a reference into `h` while it moves `h`.

```metall module
struct Tag {
    x Int
    y Int
}

nocopy struct Handle { tag Tag }

fun Tag.merge(t &Tag, h Handle) void {}

fun main() void {
    let h = Handle(Tag(1, 2))
    h.tag.merge(h)
}
```

```error
test.met:12:17: `h` cannot be moved: an earlier part of the same expression may point at it
        let h = Handle(Tag(1, 2))
        h.tag.merge(h)
                    ^
    }
    test.met:12:5: held here
            h.tag.merge(h)
            ^^^^^^^^^^^
```

```error:self-host
test.met:12:17: `h` cannot be moved: an earlier part of the same expression may point at it
        let h = Handle(Tag(1, 2))
        h.tag.merge(h)
                    ^
    }
    test.met:12:5: held here
            h.tag.merge(h)
            ^^^^^
```

**A generic body that moves its `T` while an earlier part of the expression may point at it cannot take a nocopy type**

`twice(Handle(1))` is reported. `both(&x, x)` holds `&x` while it takes `x`.
For an `Int` it takes a copy, so `twice(5)` is fine. A `Handle` cannot be
copied.

```metall module
nocopy struct Handle { id Int }

fun both<T>(r &T, x T) Int { 1 }

fun twice<T>(x T) Int {
    both(&x, x)
}

fun main() void {
    DebugIntern.print_int(twice(5))
    DebugIntern.print_int(twice(Handle(1)))
}
```

```error
test.met:11:27: cannot copy value of nocopy type test.Handle: twice copies its T at test.met:6:14
        DebugIntern.print_int(twice(5))
        DebugIntern.print_int(twice(Handle(1)))
                              ^^^^^^^^^^^^^^^^
    }
```

**A `defer` cannot use a nocopy name that is moved before the `defer` runs**

Both `defer` lines are reported. A `defer` runs when its block is left. In
`passed` that is after `take(h)`. In `returned` it is after `h` was moved out
as the result. The `defer` in `unrelated` does not use `h`, so returning `h`
is fine.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun passed() Int {
    let h = Handle(1)
    defer { DebugIntern.print_int(peek(&h)) }
    take(h)
}

fun returned() Handle {
    let h = Handle(2)
    defer { DebugIntern.print_int(peek(&h)) }
    h
}

fun unrelated() Handle {
    mut h = Handle(3)
    defer { DebugIntern.print_int(0) }
    h.id = 4
    h
}
```

```error
test.met:9:41: `h` cannot be used: its value was moved
        let h = Handle(1)
        defer { DebugIntern.print_int(peek(&h)) }
                                            ^
        take(h)
    test.met:10:10: moved here
            take(h)
                 ^

test.met:15:41: `h` cannot be used: its value was moved
        let h = Handle(2)
        defer { DebugIntern.print_int(peek(&h)) }
                                            ^
        h
    test.met:16:5: moved here
            h
            ^
```

**A `defer` that moves a nocopy name moves it when its block is left**

Only `peek(&h)` in `outer` is reported. In `own` the `defer` moves the `h`
of its own block after `peek(&h)` ran, and nothing can use `h` once the block
is left. In `outer` the inner block ends before `peek(&h)`, and its `defer`
has moved `h` by then.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun own() Int {
    mut sum = 0
    {
        let h = Handle(1)
        defer { sum = sum + take(h) }
        sum = sum + peek(&h)
    }
    sum
}

fun outer() Int {
    let h = Handle(2)
    {
        defer { DebugIntern.print_int(take(h)) }
    }
    peek(&h)
}
```

```error
test.met:22:11: `h` cannot be used: its value was moved
        }
        peek(&h)
              ^
    }
    test.met:20:44: moved here
                defer { DebugIntern.print_int(take(h)) }
                                                   ^
```

**A `try` that fails runs the `defer`s with whatever was moved before it**

Only the `defer` in `leaves` is reported. `try o` returns from the function
when `o` is `None`. The `defer` runs then, after `take(h)` and before `h` gets
a new value on the next line. In `refilled` the new value is assigned before
the `try`, so `h` has a value on every way out of the function.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun leaves(o ?Int) ?Int {
    mut h = Handle(1)
    defer { DebugIntern.print_int(peek(&h)) }
    let n = take(h)
    let m = try o
    h = Handle(2)
    n + m
}

fun refilled(o ?Int) ?Int {
    mut h = Handle(3)
    defer { DebugIntern.print_int(peek(&h)) }
    let n = take(h)
    h = Handle(4)
    let m = try o
    n + m
}
```

```error
test.met:9:41: `h` cannot be used: its value was moved
        mut h = Handle(1)
        defer { DebugIntern.print_int(peek(&h)) }
                                            ^
        let n = take(h)
    test.met:10:18: moved here
            let n = take(h)
                         ^
```

**The `else` of a `try` cannot use a nocopy name that the subject moved**

Only `peek(&h)` in `failed` is reported. `open(h)` has moved `h` whether it
fails or not, and the `else` runs after it. In `bound` the name `h` is what
`try` takes out of `found`. It is borrowed and then moved, which is fine.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun open(h Handle) !Int { h.id }

fun failed() Int {
    let h = Handle(1)
    let n = try open(h) else {
        return peek(&h)
    }
    n
}

fun bound(found ?Handle) Int {
    let h = try found else { return 0 }
    peek(&h) + take(h)
}
```

```error
test.met:12:22: `h` cannot be used: its value was moved
        let n = try open(h) else {
            return peek(&h)
                         ^
        }
    test.met:11:22: moved here
            let n = try open(h) else {
                             ^
```

**A `match` or `try` that takes a nocopy payload by value moves its subject**

Both borrows of `found` after the payload was taken are reported. In `known`
the subject is borrowed before the `match`, which is fine. A `match` on
`&found` binds a reference and takes nothing, so `borrowed` may go on using
`found`.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun has(o &?Handle) Bool {
    match o {
        case Handle &h: true
        case None: false
    }
}

fun known(found ?Handle) Int {
    let there = has(&found)
    match found {
        case Handle h: if there { take(h) } else { 0 }
        case None: 0
    }
}

fun matched(found ?Handle) Bool {
    let n = match found {
        case Handle h: take(h)
        case None: 0
    }
    DebugIntern.print_int(n)
    has(&found)
}

fun tried(found ?Handle) Bool {
    let h = try found else { return false }
    DebugIntern.print_int(take(h))
    has(&found)
}

fun borrowed(found ?Handle) Bool {
    let n = match &found {
        case Handle &h: h.id
        case None: 0
    }
    DebugIntern.print_int(n)
    has(&found)
}
```

```error
test.met:26:10: `found` cannot be used: its value was moved
        DebugIntern.print_int(n)
        has(&found)
             ^^^^^
    }
    test.met:21:19: moved here
            let n = match found {
                          ^^^^^

test.met:32:10: `found` cannot be used: its value was moved
        DebugIntern.print_int(take(h))
        has(&found)
             ^^^^^
    }
    test.met:30:17: moved here
            let h = try found else { return false }
                        ^^^^^
```

**A nocopy name moved in one arm of a `when` or a `match` cannot be used after it**

`peek(&h)` after the `when` in `chosen` and after the `match` in `matched` is
reported, because the arm that moves `h` may have run. In `every` each arm
moves `h` and nothing uses it afterwards, which is fine. The name that an arm
binds follows the same rule inside its arm: `twice` moves `h` and then borrows
it.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun chosen(n Int) Int {
    let h = Handle(1)
    let m = when n {
        case 1: take(h)
        else: 0
    }
    m + peek(&h)
}

fun matched(o ?Int) Int {
    let h = Handle(2)
    let m = match o {
        case Int i: i + take(h)
        case None: 0
    }
    m + peek(&h)
}

fun every(o ?Int) Int {
    let h = Handle(3)
    match o {
        case Int i: i + take(h)
        case None: take(h)
    }
}

fun twice(o ?Handle) Int {
    match o {
        case Handle h: take(h) + peek(&h)
        case None: 0
    }
}
```

```error
test.met:13:15: `h` cannot be used: its value was moved
        }
        m + peek(&h)
                  ^
    }
    test.met:10:22: moved here
                case 1: take(h)
                             ^

test.met:22:15: `h` cannot be used: its value was moved
        }
        m + peek(&h)
                  ^
    }
    test.met:19:30: moved here
                case Int i: i + take(h)
                                     ^

test.met:35:40: `h` cannot be used: its value was moved
        match o {
            case Handle h: take(h) + peek(&h)
                                           ^
            case None: 0
    test.met:35:29: moved here
                case Handle h: take(h) + peek(&h)
                                    ^
```

**A `match` arm that binds a nocopy payload cannot use the name it took the payload from**

`count(&o)` is reported. `case Handle h` moves the `Handle` out of `o` into
`h`, so `o` has no value in that arm.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun count(o &?Handle) Int { 1 }

fun taken(o ?Handle) Int {
    match o {
        case Handle h: take(h) + count(&o)
        case None: 0
    }
}
```

```error
test.met:9:41: `o` cannot be used: its value was moved
        match o {
            case Handle h: take(h) + count(&o)
                                            ^
            case None: 0
    test.met:8:11: moved here
            match o {
                  ^
```

**An `else` arm that binds a nocopy payload cannot use the name it took the payload from**

`count(&o)` is reported. `else h` moves the `Handle` out of `o` into `h`, the
same as `case Handle h` would.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun count(o &?Handle) Int { 1 }

fun rest(o ?Handle) Int {
    match o {
        case None: 0
        else h: take(h) + count(&o)
    }
}
```

```error
test.met:10:34: `o` cannot be used: its value was moved
            case None: 0
            else h: take(h) + count(&o)
                                     ^
        }
    test.met:8:11: moved here
            match o {
                  ^
```

**A `match` arm that binds nothing can still use the nocopy name**

Nothing is reported. `case None` takes nothing out of `o`, so `o` still has
its value in that arm.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun count(o &?Handle) Int { 1 }

fun untaken(o ?Handle) Int {
    match o {
        case Handle h: take(h)
        case None: count(&o)
    }
}
```

```error
```

**A nocopy name can be used after a `match` whose arms bind nothing**

Nothing is reported. `case Handle` has no name for the payload, so the
`Handle` stays in `o`.

```metall module
nocopy struct Handle { id Int }

fun count(o &?Handle) Int { 1 }

fun unbound(o ?Handle) Int {
    let n = match o {
        case Handle: 1
        case None: 0
    }
    n + count(&o)
}
```

```error
```

**A guard can read the nocopy name before its arm takes the payload**

Nothing is reported. The guard `count(&o) > 5` runs before `case Handle h`
moves the `Handle` out of `o`.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun count(o &?Handle) Int { 1 }

fun guarded(o ?Handle) Int {
    match o {
        case Handle h if count(&o) > 5: take(h)
        case Handle h: take(h) + 1
        case None: 0
    }
}
```

```error
```

**A `match` arm cannot take the payload after a guard moved the nocopy name**

The subject `o` is reported. The guard `eat(o) > 5` moves `o` as a whole, and
`case Handle h` after it would take the `Handle` out of `o` once more.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun eat(o ?Handle) Int { 2 }

fun eaten(o ?Handle) Int {
    match o {
        case None if eat(o) > 5: 1
        case Handle h: take(h)
        case None: 0
    }
}
```

```error
test.met:8:11: `o` cannot be used: its value was moved
    fun eaten(o ?Handle) Int {
        match o {
              ^
            case None if eat(o) > 5: 1
    test.met:9:26: moved here
                case None if eat(o) > 5: 1
                                 ^
```

**A match guard cannot move the nocopy value its arm binds**

`take(h)` in the guard is reported. When the guard is false the next arm
binds the same `Handle`, so the guard and that arm would both own it. The
guard of the arm in `borrows` only borrows `h`, which is fine.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun moves(found ?Handle) Int {
    match found {
        case Handle h if take(h) > 5: 1
        case Handle h: take(h)
        case None: 0
    }
}

fun borrows(found ?Handle) Int {
    match found {
        case Handle h if peek(&h) > 5: 1
        case Handle h: take(h)
        case None: 0
    }
}
```

```error
test.met:9:31: `h` cannot be moved in a match guard: an arm after it takes the same value when the guard fails
        match found {
            case Handle h if take(h) > 5: 1
                                  ^
            case Handle h: take(h)
```

**The `else` of a `try` that binds nothing can still use the nocopy name**

Nothing is reported. `try o` takes the `Handle` out of `o` only where it
yields it. The `else` has no name and takes nothing, so `o` still has its
value there and `park(o)` can move it.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) void {}

fun park(o ?Handle) void {}

fun tried(o ?Handle) void {
    let h = try o else {
        park(o)
        return void
    }
    take(h)
}
```

```error
```

**The `else` of a `try` that binds a nocopy payload cannot use the name it took the payload from**

`count(&r)` is reported. `else h` moves the `Handle` out of `r` into `h`, so
`r` has no value in the `else`.

```metall module
nocopy struct Handle { id Int }

union Reply = Int | Handle

fun take(h Handle) void {}

fun count(r &Reply) void {}

fun tried(r Reply) Int {
    let n = try r else h {
        take(h)
        count(&r)
        return 0
    }
    n
}
```

```error
test.met:12:16: `r` cannot be used: its value was moved
            take(h)
            count(&r)
                   ^
            return 0
    test.met:10:17: moved here
            let n = try r else h {
                        ^
```

**A nocopy name can be used after a `try` that took a plain value out of it**

Nothing is reported. `try r` yields the `Int`, which is a copy. Only `else h`
takes the `Handle` out of `r`, and the `else` returns. So `r` still has its
value at `count(&r)`.

```metall module
nocopy struct Handle { id Int }

union Reply = Int | Handle

fun take(h Handle) void {}

fun count(r &Reply) void {}

fun tried(r Reply) Int {
    let n = try r else h {
        take(h)
        return 0
    }
    count(&r)
    n
}
```

```error
```

**A nocopy name can be used after a `try` without `else` that took a plain value out of it**

Nothing is reported. `try r` yields the `Int`, which is a copy. Where `r`
holds a `Handle`, the `try` hands it to the caller and `tried` ends there. So
`r` still has its value at `count(&r)`.

```metall module
nocopy struct Handle { id Int }

union Reply = Int | Handle

fun count(r &Reply) void {}

fun tried(r Reply) Reply {
    let n = try r
    count(&r)
    n
}
```

```error
```

**A `defer` cannot use a nocopy name after a failed `try` handed its payload to the caller**

`count(&r)` in the `defer` is reported. Where `r` holds a `Handle`, `try r`
moves it out of `r` to the caller. The `defer` runs after that.

```metall module
nocopy struct Handle { id Int }

union Reply = Int | Handle

fun count(r &Reply) void {}

fun tried(r Reply) Reply {
    defer { count(&r) }
    let n = try r
    n
}
```

```error
test.met:8:20: `r` cannot be used: its value was moved
    fun tried(r Reply) Reply {
        defer { count(&r) }
                       ^
        let n = try r
    test.met:9:17: moved here
            let n = try r
                        ^
```

**A closure cannot capture a reference to a nocopy name that was moved**

The capture `&h` in `main` is reported, because `take(h)` has moved `h` when
the closure is made. A closure body follows the rule like a function body:
`twice` moves its parameter `g` and then borrows it, which is reported inside
the closure. The closure passed to `apply` does the same. It leaves out its
types, which `apply` fills in.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun apply(f fun(Handle) Int, h Handle) Int { f(h) }

fun main() void {
    let h = Handle(1)
    let n = take(h)
    let read = fun[&h]() Int { h.id }
    let twice = fun(g Handle) Int {
        let m = take(g)
        m + peek(&g)
    }
    let inferred = apply(fun(g) {
        let m = take(g)
        m + peek(&g)
    }, Handle(3))
    DebugIntern.print_int(n + read() + twice(Handle(2)) + inferred)
}
```

```error
test.met:12:20: `h` cannot be used: its value was moved
        let n = take(h)
        let read = fun[&h]() Int { h.id }
                       ^^
        let twice = fun(g Handle) Int {
    test.met:11:18: moved here
            let n = take(h)
                         ^

test.met:15:19: `g` cannot be used: its value was moved
            let m = take(g)
            m + peek(&g)
                      ^
        }
    test.met:14:22: moved here
                let m = take(g)
                             ^

test.met:19:19: `g` cannot be used: its value was moved
            let m = take(g)
            m + peek(&g)
                      ^
        }, Handle(3))
    test.met:18:22: moved here
                let m = take(g)
                             ^
```

```error:self-host
test.met:12:21: `h` cannot be used: its value was moved
        let n = take(h)
        let read = fun[&h]() Int { h.id }
                        ^
        let twice = fun(g Handle) Int {
    test.met:11:18: moved here
            let n = take(h)
                         ^
```

**Using a nocopy name after its move is an error in a statement outside a function**

`h.id` is reported. `let g = h` has moved `h`.

```metall
{
    nocopy struct Handle { id Int }
    let h = Handle(1)
    let g = h
    h.id + g.id
}
```

```error
test.met:5:5: `h` cannot be used: its value was moved
        let g = h
        h.id + g.id
        ^
    }
    test.met:4:13: moved here
            let g = h
                    ^
```

**A block can end in a nocopy local that it used before**

Nothing is reported. The block changes `t` and then moves it out as its
value, which `h` takes over.

```metall module
nocopy struct Handle { id Int }

fun Handle.bump(h &mut Handle) void {
    h.id += 1
}

fun take(h Handle) Int { h.id }

fun main() void {
    let h = {
        mut t = Handle(1)
        t.bump()
        t
    }
    DebugIntern.print_int(take(h))
}
```

```error
```

**A nocopy module constant is copied, not moved**

`take(shared)` is reported as a copy. `shared` outlives every function that
reads it, so no function can take its value away.

```metall module
nocopy struct Handle { id Int }

let shared = Handle(1)

fun take(h Handle) Int { h.id }

fun main() void {
    DebugIntern.print_int(take(shared))
}
```

```error
test.met:8:32: cannot copy value of nocopy type test.Handle
    fun main() void {
        DebugIntern.print_int(take(shared))
                                   ^^^^^^
    }
```

**An unknown field or parameter type does not excuse using a nocopy value after its move**

`Handle` is `nocopy`. The first `h` in `Pair(h, h)` moves it, so the second
`h` and both in `take(h, h)` are reported. `Nope` does not exist, which is an
error about `Pair` and `take` and is reported at each mention, but it says
nothing about `h`. What a value lands in cannot make handing it over stop
being a move.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    a Nope
    b Nope
}

fun take(a Nope, b Nope) void {}

fun main() void {
    let h = Handle(1)
    let p = Pair(h, h)
    take(h, h)
}
```

```error
test.met:4:7: unknown type: Nope
    struct Pair {
        a Nope
          ^^^^
        b Nope

test.met:5:7: unknown type: Nope
        a Nope
        b Nope
          ^^^^
    }

test.met:8:12: unknown type: Nope
    
    fun take(a Nope, b Nope) void {}
               ^^^^
    

test.met:8:20: unknown type: Nope
    
    fun take(a Nope, b Nope) void {}
                       ^^^^
    

test.met:12:21: `h` cannot be used: its value was moved
        let h = Handle(1)
        let p = Pair(h, h)
                        ^
        take(h, h)
    test.met:12:18: moved here
            let p = Pair(h, h)
                         ^

test.met:13:10: `h` cannot be used: its value was moved
        let p = Pair(h, h)
        take(h, h)
             ^
    }
    test.met:12:18: moved here
            let p = Pair(h, h)
                         ^

test.met:13:13: `h` cannot be used: its value was moved
        let p = Pair(h, h)
        take(h, h)
                ^
    }
    test.met:12:18: moved here
            let p = Pair(h, h)
                         ^
```

**A struct or union that holds a nocopy value is nocopy too**

`Wrapper` has a `Handle` field and `Resource` has a `Handle` variant, so both
are nocopy without saying so. `let w2 = w` and `let r2 = r` move them, so
reading `w` and borrowing `r` on the last line are both reported. `w2` and
`r2` own the values now, so using them is fine.

```metall module
nocopy struct Handle { id Int }

struct Wrapper { h Handle }

union Resource = Handle | Int

fun peek(r &Resource) Int { 0 }

fun main() void {
    let w = Wrapper(Handle(1))
    let w2 = w
    let r = Resource(1)
    let r2 = r
    DebugIntern.print_int(w.h.id + w2.h.id + peek(&r) + peek(&r2))
}
```

```error
test.met:14:27: `w` cannot be used: its value was moved
        let r2 = r
        DebugIntern.print_int(w.h.id + w2.h.id + peek(&r) + peek(&r2))
                              ^
    }
    test.met:11:14: moved here
            let w2 = w
                     ^

test.met:14:52: `r` cannot be used: its value was moved
        let r2 = r
        DebugIntern.print_int(w.h.id + w2.h.id + peek(&r) + peek(&r2))
                                                       ^
    }
    test.met:13:14: moved here
            let r2 = r
                     ^
```

**Returning a nocopy read through a reference is a copy, returning a local is not**

Only `r.*` in `dup` is reported. Returning the local `h` moves it out of
`give`, like any by-value use of a name. Reading a value out through a
reference does not move it, because whatever the reference points at goes on
owning the value.

```metall module
nocopy struct Handle { id Int }

fun give() Handle { let h = Handle(1) h }

fun dup(r &Handle) Handle { r.* }

fun main() void {
    DebugIntern.print_int(give().id)
}
```

```error
test.met:5:29: cannot copy value of nocopy type test.Handle
    
    fun dup(r &Handle) Handle { r.* }
                                ^^^
```

**A parameter default read out of a module-level constant copies it**

A default is filled in at every call that leaves the argument out, so each
call to `take` would get its own copy of `shared`, which goes on owning its
`Handle`. A default that builds a new `Handle` hands each call a value of its
own, so `fresh` is fine.

```metall module
nocopy struct Handle { id Int }

let shared = Handle(1)

fun take(h Handle = shared) Int { h.id }

fun fresh(h Handle = Handle(2)) Int { h.id }

fun main() void {
    DebugIntern.print_int(take())
    DebugIntern.print_int(fresh())
}
```

```error
test.met:5:21: cannot copy value of nocopy type test.Handle
    
    fun take(h Handle = shared) Int { h.id }
                        ^^^^^^
```

**A copyable value wrapped into a nocopy union copies nothing**

`!Handle` and `Slot` are nocopy because they can hold a `Handle`. What
`open`, `open_tail` and `count` hand over is an `OpenErr` or an `Int`, which
only becomes the union where it is returned or bound, so none of it is a copy.
`peek` does copy: the `Handle` it reads through `r` is reported as a `Handle`,
at the branch that reads it.

```metall module
nocopy struct Handle { id Int }

enum OpenErr Err = denied

union Slot = Handle | Int

fun open(id Int) !Handle {
    if id < 0 {
        return OpenErr.denied
    }
    Handle(id)
}

fun open_tail(id Int) !Handle {
    if id < 0 {
        OpenErr.denied
    } else {
        Handle(id)
    }
}

fun count(n Int) Slot {
    let doubled Slot = n * 2
    if n > 9 {
        return n + 1
    }
    doubled
}

fun peek(r &Handle, ok Bool) ?Handle {
    if ok {
        r.*
    } else {
        None()
    }
}
```

```error
test.met:32:9: cannot copy value of nocopy type test.Handle
        if ok {
            r.*
            ^^^
        } else {
```

**An array fill would copy its value into every element**

A `None()` fill copies only the `None`, whatever element type it is wrapped
into.

```metall module
nocopy struct Handle { id Int }

fun main() void {
    let a = [3 of Handle(1)]
    let b [3]?Handle = [3 of None()]
}
```

```error
test.met:4:13: cannot fill an array with nocopy type test.Handle; use unsafe [N uninit T] and set each element
    fun main() void {
        let a = [3 of Handle(1)]
                ^^^^^^^^^^^^^^^^
        let b [3]?Handle = [3 of None()]
```

**An arena slice fill would copy its value into every element**

A `None()` fill copies only the `None`, whatever element type it is wrapped
into. A grow also copies every element it carries over, so there the element
type itself has to be copyable.

```metall module
nocopy struct Handle { id Int }

fun main() void {
    let @a = Arena()
    let hs = unsafe @a.slice_uninit.<Handle>(2)
    let filled = @a.slice(3, Handle(1))
    let grown = @a.grow.<Handle>(hs, 4, Handle(2))
    let empty = @a.slice.<?Handle>(3, None())
    let more = @a.grow.<?Handle>(empty, 4, None())
}
```

```error
test.met:6:18: cannot fill a slice with nocopy type test.Handle: use unsafe `Arena.slice_uninit` and set each element
        let hs = unsafe @a.slice_uninit.<Handle>(2)
        let filled = @a.slice(3, Handle(1))
                     ^^^^^^^^^^^^^^^^^^^^^^
        let grown = @a.grow.<Handle>(hs, 4, Handle(2))

test.met:7:17: cannot fill a slice with nocopy type test.Handle: use unsafe `Arena.grow_uninit` and set each element
        let filled = @a.slice(3, Handle(1))
        let grown = @a.grow.<Handle>(hs, 4, Handle(2))
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        let empty = @a.slice.<?Handle>(3, None())

test.met:9:16: cannot fill a slice with nocopy type Option<test.Handle>: use unsafe `Arena.grow_uninit` and set each element
        let empty = @a.slice.<?Handle>(3, None())
        let more = @a.grow.<?Handle>(empty, 4, None())
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**Iterating nocopy elements by value copies them, by reference does not**

```metall module
nocopy struct Handle { id Int }

fun sum(xs []Handle) Int {
    mut total = 0
    for v in xs {
        total = total + v.id
    }
    total
}

fun main() void {}
```

```error
test.met:5:9: cannot copy value of nocopy type test.Handle; iterate by reference with `for &`
        mut total = 0
        for v in xs {
            ^
            total = total + v.id
```

```error:self-host
test.met:5:9: cannot copy value of nocopy type test.Handle
        mut total = 0
        for v in xs {
            ^
            total = total + v.id
```

**A nocopy binding may be assigned a fresh value**

```metall module
nocopy struct Handle { id Int }
fun foo() void {
    mut h = Handle(1)
    h = Handle(2)
    _ = h
}
```

```error
```

**An uninitialized array of a nocopy type is a new value**

```metall module
nocopy struct Handle { id Int }

fun main() void {
    mut hs = unsafe [2 uninit Handle]
    hs[0] = Handle(1)
    hs[1] = Handle(2)
}
```

```error
```

**Reading a nocopy name after assigning it to another name is an error**

`h = a` moves the `Handle` out of `a`, so `a.id` is reported.

```metall module
nocopy struct Handle { id Int }
fun foo() void {
    let a = Handle(1)
    mut h = Handle(2)
    h = a
    DebugIntern.print_int(a.id + h.id)
}
```

```error
test.met:6:27: `a` cannot be used: its value was moved
        h = a
        DebugIntern.print_int(a.id + h.id)
                              ^
    }
    test.met:5:9: moved here
            h = a
                ^
```

**Reading a nocopy name after wrapping it into a union is an error**

`Resource(h)` moves the `Handle` out of `h`, so `h.id` is reported.

```metall module
nocopy struct Handle { id Int }
union Resource = Handle | Int
fun foo() void {
    let h = Handle(1)
    let r = Resource(h)
    DebugIntern.print_int(h.id)
}
```

```error
test.met:6:27: `h` cannot be used: its value was moved
        let r = Resource(h)
        DebugIntern.print_int(h.id)
                              ^
    }
    test.met:5:22: moved here
            let r = Resource(h)
                             ^
```

**Binding a nocopy payload by value is a copy out of a place and a move out of a name**

Each `h` takes a `Handle` out of the value it is bound from. What `r` points
at and the field `b.maybe` go on holding that `Handle`, so those two bindings
are copies. In `from_try` the `else` binds the `Handle` that `try` leaves
behind in what `r` points at, which is a copy too. The local `maybe` in
`from_local` owns its value, so the first `match` moves it, and the second
`match` is reported for using `maybe` after that. `borrow` binds a reference
instead, which takes nothing.

```metall module
nocopy struct Handle { id Int }

struct Box {
    maybe ?Handle
}

union Reply = Int | Handle

fun through_ref(r &?Handle) Int {
    match r.* {
        case Handle h: h.id
        case None: 0
    }
}

fun from_field(b &Box) Int {
    match b.maybe {
        case None: 0
        else h: h.id
    }
}

fun from_local() Int {
    let maybe ?Handle = Handle(1)
    let first = match maybe {
        case Handle h: h.id
        case None: 0
    }
    match &maybe {
        case Handle &h: first + h.id
        case None: first
    }
}

fun from_try(r &Reply) Int {
    let n = try r.* else h {
        return h.id
    }
    n
}

fun borrow(r &?Handle) Int {
    match r {
        case Handle &h: h.id
        case None: 0
    }
}
```

```error
test.met:11:21: cannot copy value of nocopy type test.Handle
        match r.* {
            case Handle h: h.id
                        ^
            case None: 0

test.met:19:14: cannot copy value of nocopy type test.Handle
            case None: 0
            else h: h.id
                 ^
        }

test.met:29:12: `maybe` cannot be used: its value was moved
        }
        match &maybe {
               ^^^^^
            case Handle &h: first + h.id
    test.met:25:23: moved here
            let first = match maybe {
                              ^^^^^

test.met:36:26: cannot copy value of nocopy type test.Handle
    fun from_try(r &Reply) Int {
        let n = try r.* else h {
                             ^
            return h.id
```

**A nocopy value may be captured by reference**

```metall module
nocopy struct Handle { id Int }
fun foo() void {
    let h = Handle(1)
    let f = fun[&h]() Int { h.id }
}
```

```error
```

**A nocopy value cannot be captured by value**

`h` in `fun[h]` is reported. A closure does not take a `nocopy` value over. It
can run more than once, so its body could not own the `Handle`.

In the self-hosted compiler `h` moves into the captures of `f`, like into every
other struct.

```metall module
nocopy struct Handle { id Int }
fun foo() void {
    let h = Handle(1)
    let f = fun[h]() Int { h.id }
}
```

```error
test.met:4:17: cannot copy value of nocopy type test.Handle
        let h = Handle(1)
        let f = fun[h]() Int { h.id }
                    ^
    }
```

```error:self-host
```

**A function literal cannot hand back a nocopy value it reads through a capture**

`get` and the literal handed to `apply` both return what `&h` points at, which
`h` goes on owning.

```metall module
nocopy struct Handle { id Int }

fun apply<T>(f fun() T) T {
    f()
}

fun main() void {
    let h = Handle(1)
    let get = fun[&h]() Handle { h.* }
    let got = apply(fun[&h]() { h.* })
}
```

```error
test.met:9:34: cannot copy value of nocopy type test.Handle
        let h = Handle(1)
        let get = fun[&h]() Handle { h.* }
                                     ^^^
        let got = apply(fun[&h]() { h.* })

test.met:10:33: cannot copy value of nocopy type test.Handle
        let get = fun[&h]() Handle { h.* }
        let got = apply(fun[&h]() { h.* })
                                    ^^^
    }
```

**A nocopy element may be bound by reference in a for-in**

```metall module
nocopy struct Handle { id Int }
fun foo(xs []Handle) void {
    for &v in xs {
    }
}
```

```error
```

**An if may hand back a nocopy from either a local or a construction**

```metall module
nocopy struct Handle { id Int }
fun pick(b Bool) Handle {
    let h = Handle(1)
    if b { h } else { Handle(2) }
}
```

```error
```

**A branch that leaves hands no nocopy value on**

```metall module
nocopy struct Handle { id Int }

fun pick(ok Bool) Handle {
    let h = if ok {
        Handle(1)
    } else {
        return Handle(2)
    }
    h
}
```

```error
```

**A nocopy field read through a reference cannot be returned**

```metall module
nocopy struct Handle { id Int }
struct Box { h Handle }
fun take(b &Box) Handle { b.h }
```

```error
test.met:3:27: cannot copy value of nocopy type test.Handle
    struct Box { h Handle }
    fun take(b &Box) Handle { b.h }
                              ^^^
```

**A `try` cannot take a nocopy value out of what a reference points at**

`try r.*` takes the `Handle` out of what `r` points at, which goes on holding
it, whatever the result is used for: a receiver, a field read, a discard. In
`hand_back` the `try` yields an `Int`, and where `r` holds a `Handle` it hands
that `Handle` to the caller instead, which copies it all the same.

```metall module
nocopy struct Handle { id Int }

union Reply = Int | Handle

fun Handle.bump(h &mut Handle) void {
    h.id += 1
}

fun bump_through(r &mut !Handle) !void {
    (try r.*).bump()
}

fun peek(r &!Handle) !Int {
    let id = (try r.*).id
    id
}

fun drop_through(r &!Handle) !void {
    _ = try r.*
}

fun hand_back(r &Reply) Reply {
    let n = try r.*
    Reply(n + 1)
}
```

```error
test.met:10:6: cannot copy value of nocopy type test.Handle
    fun bump_through(r &mut !Handle) !void {
        (try r.*).bump()
         ^^^^^^^
    }

test.met:14:15: cannot copy value of nocopy type test.Handle
    fun peek(r &!Handle) !Int {
        let id = (try r.*).id
                  ^^^^^^^
        id

test.met:19:9: cannot copy value of nocopy type test.Handle
    fun drop_through(r &!Handle) !void {
        _ = try r.*
            ^^^^^^^
    }

test.met:23:13: cannot copy value of nocopy type test.Handle
    fun hand_back(r &Reply) Reply {
        let n = try r.*
                ^^^^^^^
        Reply(n + 1)
```

**A returned nocopy may be handed straight to `@a.new`**

```metall module
nocopy struct Handle { id Int }
fun make() Handle { Handle(1) }
fun store(@a Arena) &Handle { @a.new(make()) }
```

```error
```

**A block or `if` that reads a nocopy value is copied where a place is needed**

A receiver that is borrowed, a field read and `&` all need the value to live
somewhere. A block or an `if` is not a place, so its value is stored in a
temporary first, and that temporary is a copy of what `r`, `a` or `b` point
at: `bump` would change the copy. Each branch of the `if` copies on its own.

```metall module
nocopy struct Handle { id Int }

fun Handle.bump(h &mut Handle) void {
    h.id += 1
}

fun bump_block(r &mut Handle) void {
    {
        r.*
    }.bump()
}

fun bump_either(a &mut Handle, b &mut Handle, first Bool) void {
    (if first { a.* } else { b.* }).bump()
}

fun read_field(r &Handle) Int {
    {
        r.*
    }.id
}

fun borrow(r &mut Handle) void {
    let t = &mut {
        r.*
    }
    t.bump()
}
```

```error
test.met:9:9: cannot copy value of nocopy type test.Handle
        {
            r.*
            ^^^
        }.bump()

test.met:14:17: cannot copy value of nocopy type test.Handle
    fun bump_either(a &mut Handle, b &mut Handle, first Bool) void {
        (if first { a.* } else { b.* }).bump()
                    ^^^
    }

test.met:14:30: cannot copy value of nocopy type test.Handle
    fun bump_either(a &mut Handle, b &mut Handle, first Bool) void {
        (if first { a.* } else { b.* }).bump()
                                 ^^^
    }

test.met:19:9: cannot copy value of nocopy type test.Handle
        {
            r.*
            ^^^
        }.id

test.met:25:9: cannot copy value of nocopy type test.Handle
        let t = &mut {
            r.*
            ^^^
        }
```

**A nocopy array read out of a place is copied where it is indexed, sliced or iterated**

```metall module
nocopy struct Handle { id Int }

fun first(r &[2]Handle) Int {
    {
        r.*
    }[0].id
}

fun head(r &[2]Handle) Int {
    let s = {
        r.*
    }[..]
    s[0].id
}

fun total(r &[2]Handle) Int {
    mut sum = 0
    for &h in {
        r.*
    } {
        sum += h.id
    }
    sum
}
```

```error
test.met:5:9: cannot copy value of nocopy type [2]test.Handle
        {
            r.*
            ^^^
        }[0].id

test.met:11:9: cannot copy value of nocopy type [2]test.Handle
        let s = {
            r.*
            ^^^
        }[..]

test.met:19:9: cannot copy value of nocopy type [2]test.Handle
        for &h in {
            r.*
            ^^^
        } {
```

**A nocopy union read out of a place is copied where it is matched or tried**

```metall module
nocopy struct Handle { id Int }

union Reply = Int | Handle

fun kind(r &Reply) Int {
    match {
        r.*
    } {
        case Int: 1
        case Handle: 2
    }
}

fun peek(r &Reply) Int {
    match &{
        r.*
    } {
        case Int &n: n.*
        case Handle &h: h.id
    }
}

fun number(r &Reply) Int {
    let n = try {
        r.*
    } else {
        return 0
    }
    n
}
```

```error
test.met:7:9: cannot copy value of nocopy type test.Reply
        match {
            r.*
            ^^^
        } {

test.met:16:9: cannot copy value of nocopy type test.Reply
        match &{
            r.*
            ^^^
        } {

test.met:25:9: cannot copy value of nocopy type test.Reply
        let n = try {
            r.*
            ^^^
        } else {
```

**A new nocopy value may be used where a place is needed**

```metall module
nocopy struct Handle { id Int }

union Reply = Int | Handle

fun Handle.bump(h &mut Handle) void {
    h.id += 1
}

fun make() Handle {
    Handle(1)
}

fun pair() [2]Handle {
    [Handle(1), Handle(2)]
}

fun reply() Reply {
    Reply(Handle(1))
}

fun main() void {
    {
        Handle(1)
    }.bump()
    (if true { make() } else { Handle(2) }).bump()
    let id = make().id
    let t = &mut make()
    let first = pair()[0].id
    for &h in pair() {
    }
    match reply() {
        case Int: {}
        case Handle: {}
    }
}
```

```error
```

**A generic function that copies a value of its type parameter cannot take a nocopy type**

A generic body is checked once, for whichever type it is given. `dup` reads
`x` twice, so `dup(Res(1))` would leave two owners of one `Res`. `get` hands
back an element the list still holds, so it copies a `T` too. `push` names
`v` only where it stores it, so it moves the `Res` into the list and copies
nothing. Taking `dup` as a value with `Res` puts `Res` in just the same. Each
is reported where `Res` is put in for `T`, with the line in the generic that
copies. Creating the list copies no `T`, so `List<Res>.new` is fine.

```metall module
nocopy struct Res {
    id Int
}

struct List<T> {
    len Int
    data []mut T
}

fun List.new(capacity Int, @a Arena) List {
    let data = unsafe @a.slice_uninit.<T>(capacity)
    List(0, data)
}

fun List.push(l &mut List, v T) void {
    l.data[l.len] = v
    l.len += 1
}

fun List.get(l &List, i Int) T {
    l.data[i]
}

fun dup<T>(x T) T {
    let a = x
    let b = x
    b
}

fun main() void {
    let r = dup(Res(1))
    let @local = Arena()
    mut l = List<Res>.new(32, @local)
    l.push(Res(2))
    let first = l.get(0)
    let copier = dup.<Res>
}
```

```error
test.met:31:13: cannot copy value of nocopy type test.Res: dup copies its T at test.met:25:13
    fun main() void {
        let r = dup(Res(1))
                ^^^^^^^^^^^
        let @local = Arena()

test.met:35:17: cannot copy value of nocopy type test.Res: List.get copies its T at test.met:21:5
        l.push(Res(2))
        let first = l.get(0)
                    ^^^^^^^^
        let copier = dup.<Res>

test.met:36:18: cannot copy value of nocopy type test.Res: dup copies its T at test.met:25:13
        let first = l.get(0)
        let copier = dup.<Res>
                     ^^^^^^^^^
    }
```

**A generic function that only borrows or returns its type parameter may take a nocopy type**

`read_id` only borrows its `T`, and `keep` returns the `x` it was given, which
moves it out like any returned parameter. Naming a generic type with a nocopy
argument copies nothing either: `size` takes a `List<Res>`, and that
`List.push` copies its `T` matters only where it is called. `slots` fills
its slice with `None()`, which copies no `T`.

```metall module
nocopy struct Res {
    id Int
}

shape HasId {
    fun HasId.id_of(h &HasId) Int
}

fun Res.id_of(r &Res) Int {
    r.id
}

struct List<T> {
    len Int
    data []mut T
}

fun List.push(l &mut List, v T) void {
    l.data[l.len] = v
    l.len += 1
}

fun size(l &List<Res>) Int {
    l.len
}

fun read_id<T HasId>(r &T) Int {
    r.id_of()
}

fun keep<T>(x T) T {
    x
}

fun slots<T>(@a Arena) []mut ?T {
    @a.slice.<?T>(4, None())
}

fun main() void {
    let r = Res(1)
    let n = read_id(&r)
    let kept = keep(Res(2))
    let @local = Arena()
    let empty = slots.<Res>(@local)
}
```

```error
```

**A generic function that hands its type parameter to a copying one copies it too**

`read` copies what `r` points at. `pass` copies nothing itself, but it calls
`read` with its own `T`, so it copies a `T` wherever `read` does. `unbox`
calls `read` with a `Box<T>`, which holds a `T`, so it copies one as well.
Both are reported at the call the program makes, with the call inside the
generic that copies.

```metall module
nocopy struct Res {
    id Int
}

struct Box<T> {
    inner T
}

fun read<U>(r &U) U {
    r.*
}

fun pass<T>(r &T) T {
    read(r)
}

fun unbox<T>(b &Box<T>) Box<T> {
    read(b)
}

fun main() void {
    let r = Res(1)
    let passed = pass(&r)
    let b = Box(Res(2))
    let unboxed = unbox(&b)
}
```

```error
test.met:23:18: cannot copy value of nocopy type test.Res: pass copies its T at test.met:14:5
        let r = Res(1)
        let passed = pass(&r)
                     ^^^^^^^^
        let b = Box(Res(2))

test.met:25:19: cannot copy value of nocopy type test.Res: unbox copies its T at test.met:18:5
        let b = Box(Res(2))
        let unboxed = unbox(&b)
                      ^^^^^^^^^
    }
```

**A generic that calls a shape fun on its type parameter copies what the bound type's fun copies**

`Box.clone` copies the `T` its box holds. `twice` reaches it only through the
`Clone` its `S` is bound by, so `twice(&b)` with a `Box<Res>` copies a `Res`
wherever `Box.clone` does. `make` names the fun on `S` itself, and `outer`
hands its `T` on to `twice`, so both copy one too. Each is reported where the
program puts in the `Box<Res>`, with the line in `Box.clone` that copies.
`both` names `clone` on two params, and with both bound to `Box<Res>` that is
one fun that copies, so `both(&b, &b)` gets one message. A `Box<Int>` copies
only an `Int`, so `twice(&n)` is fine.

```metall module
nocopy struct Res {
    id Int
}

shape Clone {
    fun Clone.clone(c &Clone) Clone
}

struct Box<T> {
    inner T
}

fun Box.clone(b &Box) Box {
    Box(b.inner)
}

fun twice<S Clone>(s &S) S {
    s.clone()
}

fun make<S Clone>(s &S) S {
    S.clone(s)
}

fun outer<T Clone>(t &T) T {
    twice(t)
}

fun both<A Clone, B Clone>(a &A, b &B) Int {
    let x = a.clone()
    let y = b.clone()
    1
}

fun main() void {
    let b = Box(Res(1))
    let c = twice(&b)
    let d = make(&b)
    let e = outer(&b)
    let f = both(&b, &b)
    let n = Box(2)
    let m = twice(&n)
}
```

```error
test.met:37:13: cannot copy value of nocopy type test.Res: Box.clone copies its T at test.met:14:9
        let b = Box(Res(1))
        let c = twice(&b)
                ^^^^^^^^^
        let d = make(&b)

test.met:38:13: cannot copy value of nocopy type test.Res: Box.clone copies its T at test.met:14:9
        let c = twice(&b)
        let d = make(&b)
                ^^^^^^^^
        let e = outer(&b)

test.met:39:13: cannot copy value of nocopy type test.Res: Box.clone copies its T at test.met:14:9
        let d = make(&b)
        let e = outer(&b)
                ^^^^^^^^^
        let f = both(&b, &b)

test.met:40:13: cannot copy value of nocopy type test.Res: Box.clone copies its T at test.met:14:9
        let e = outer(&b)
        let f = both(&b, &b)
                ^^^^^^^^^^^^
        let n = Box(2)
```

**A generic that copies a value of an associated type cannot be given a nocopy one**

`first` reads the `S.Item` that `peek` points at out by value. For a `Cell`
that is a `Res` the cell goes on owning, so `first(&c)` would leave two owners
of one `Res`.

```metall module
nocopy struct Res {
    id Int
}

shape Source<Item> {
    fun Source.peek(s &Source) &Item
}

struct Cell {
    r Res
}

fun Cell.peek(c &Cell) &Res {
    &c.r
}

fun first<S Source>(s &S) S.Item {
    let item = s.peek()
    item.*
}

fun main() void {
    let c = Cell(Res(1))
    let r = first(&c)
}
```

```error
test.met:24:13: cannot copy value of nocopy type test.Res: first copies its S.Item at test.met:19:5
        let c = Cell(Res(1))
        let r = first(&c)
                ^^^^^^^^^
    }
```

**A loop over a generic iterator copies what its `next` copies**

`Ids.next` reads each element out of the slice by value, so walking an
`Ids<Res>` copies every `Res` it passes. That holds for a loop written over
one directly and for `sum`, which loops over whatever iterator it is given.
The loop is reported at what it walks, and `sum(ids)` where it is called, each
with the line in `Ids.next` that copies.

```metall module
nocopy struct Res {
    id Int
}

struct Ids<T> {
    data []T
    pos Int
}

pub fun Ids.next(it &mut Ids) ?Int {
    if it.pos == it.data.len {
        return None()
    }
    let e = it.data[it.pos]
    it.pos += 1
    it.pos
}

fun sum<I Iter<Int>>(it I) Int {
    mut ids = it
    mut total = 0
    for n in ids {
        total += n
    }
    total
}

fun main() void {
    let rs = [Res(1), Res(2)]
    mut ids = Ids<Res>(rs[..], 0)
    for n in ids {
        DebugIntern.print_int(n)
    }
    let total = sum(ids)
}
```

```error
test.met:31:14: cannot copy value of nocopy type test.Res: Ids.next copies its T at test.met:14:13
        mut ids = Ids<Res>(rs[..], 0)
        for n in ids {
                 ^^^
            DebugIntern.print_int(n)

test.met:34:17: cannot copy value of nocopy type test.Res: Ids.next copies its T at test.met:14:13
        }
        let total = sum(ids)
                    ^^^^^^^^
    }
```

**Every way a generic body copies a value of its type parameter counts**

An array fill, a loop binding by value, a loop whose `next` takes the iterator
by value and a capture by value each copy, exactly as they would for a nocopy
type written out, and so does passing `v` on to an arena fill. A local fun belongs to the
generic it is written in, so `local` copies what its `read` copies. In a
function that is not generic, a local fun is a generic of its own where it
declares a `U` like `twin` does, or where it belongs to a generic struct like
`Pair.first` does, so each is reported where `twins` puts in a `Res`. Each
generic is reported where a nocopy type is put in.

```metall module
nocopy struct Res {
    id Int
}

nocopy struct Countdown {
    n Int
}

shape Ticks {
    pub fun Ticks.next(t Ticks) ?Int
}

pub fun Countdown.next(c Countdown) ?Int {
    None()
}

fun fill<T>(v T) [2]T {
    [2 of v]
}

fun count<T>(xs []T) Int {
    mut n = 0
    for x in xs {
        n += 1
    }
    n
}

fun walk<I Ticks>(it I) Int {
    mut sum = 0
    for x in it {
        sum += x
    }
    sum
}

fun capture<T>(v T) Int {
    let f = fun[v]() Int { 1 }
    f()
}

fun spread<T>(v T, @a Arena) []mut T {
    @a.slice(2, v)
}

fun main() void {
    let @a = Arena()
    let rs = [Res(1), Res(2)]
    let xs = rs[..]
    let filled = fill(Res(3))
    let n = count(xs)
    let walked = walk(Countdown(3))
    let captured = capture(Res(4))
    let spread_out = spread(Res(5), @a)
    let localized = local(&rs[0])
}

fun local<T>(r &T) T {
    fun read(x &T) T {
        x.*
    }
    read(r)
}

fun twins() Int {
    fun twin<U>(x &U) U {
        x.*
    }
    struct Pair<V> {
        v V
    }
    fun Pair.first(p &Pair) V {
        p.v
    }
    let r = Res(6)
    let t = twin(&r)
    let p = Pair(Res(7))
    let f = p.first()
    t.id
}
```

```error
test.met:50:18: cannot copy value of nocopy type test.Res: fill copies its T at test.met:18:5
        let xs = rs[..]
        let filled = fill(Res(3))
                     ^^^^^^^^^^^^
        let n = count(xs)

test.met:51:13: cannot copy value of nocopy type test.Res: count copies its T at test.met:23:9
        let filled = fill(Res(3))
        let n = count(xs)
                ^^^^^^^^^
        let walked = walk(Countdown(3))

test.met:52:18: cannot copy value of nocopy type test.Countdown: walk copies its I at test.met:31:14
        let n = count(xs)
        let walked = walk(Countdown(3))
                     ^^^^^^^^^^^^^^^^^^
        let captured = capture(Res(4))

test.met:53:20: cannot copy value of nocopy type test.Res: capture copies its T at test.met:38:17
        let walked = walk(Countdown(3))
        let captured = capture(Res(4))
                       ^^^^^^^^^^^^^^^
        let spread_out = spread(Res(5), @a)

test.met:54:22: cannot copy value of nocopy type test.Res: spread copies its T at test.met:43:5
        let captured = capture(Res(4))
        let spread_out = spread(Res(5), @a)
                         ^^^^^^^^^^^^^^^^^^
        let localized = local(&rs[0])

test.met:55:21: cannot copy value of nocopy type test.Res: local copies its T at test.met:60:9
        let spread_out = spread(Res(5), @a)
        let localized = local(&rs[0])
                        ^^^^^^^^^^^^^
    }

test.met:76:13: cannot copy value of nocopy type test.Res: twin copies its U at test.met:67:9
        let r = Res(6)
        let t = twin(&r)
                ^^^^^^^^
        let p = Pair(Res(7))

test.met:78:13: cannot copy value of nocopy type test.Res: Pair.first copies its V at test.met:73:9
        let p = Pair(Res(7))
        let f = p.first()
                ^^^^^^^^^
        t.id
```

```error:self-host
test.met:31:14: type I does not satisfy shape Iter: method next has signature fun(I) Option<Int>, expected fun(&mut I) Option<Int>
        mut sum = 0
        for x in it {
                 ^^
            sum += x
```

**A name that both arms of a `when` on a Bool assign again can be used after it**

Nothing is reported. `flag` is `true` or `false`, so one of the two arms runs
and gives `h` a value before `peek(&h)`.

```metall module
nocopy struct Handle { id Int }

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun refill(flag Bool) Int {
    mut h = Handle(1)
    let n = take(h)
    when flag {
        case true: { h = Handle(2) }
        case false: { h = Handle(3) }
    }
    n + peek(&h)
}
```

```error
```

**A `defer` can move a name that a call held when a `try` inside the call failed**

Nothing is reported. A failing `try encode(1)` leaves `handle`, so
`conn.write` never runs, and nothing holds `conn` when the `defer` closes it.

```metall module
nocopy struct Conn { fd Int }

fun Conn.close(c Conn) void {}

fun Conn.write(c &Conn, n Int) Int { n }

fun encode(n Int) !Int { n }

fun handle(conn Conn) !Int {
    defer { conn.close() }
    conn.write(try encode(1))
}
```

```error
```

**A `defer` can move a name that a call held when a `return` inside the call left the function**

Nothing is reported. `return 0` gives up on the call to `both`, so nothing
holds `&conn` when the `defer` closes `conn`.

```metall module
nocopy struct Conn { fd Int }

fun close(c Conn) void {}

fun both(c &Conn, n Int) Int { n }

fun handle(conn Conn, stop Bool) Int {
    defer { close(conn) }
    both(&conn, if stop { return 0 } else { 1 })
}
```

```error
```

**A `defer` can move a name that a call held when a `break` inside the call left the loop**

Nothing is reported. `break` gives up on the call to `both`, so nothing holds
`&conn` when the `defer` of the loop body closes `conn`.

```metall module
nocopy struct Conn { fd Int }

fun close(c Conn) void {}

fun both(c &Conn, n Int) Int { n }

fun handle(stop Bool) Int {
    mut total = 0
    for i in 0..3 {
        let conn = Conn(i)
        defer { close(conn) }
        total = total + both(&conn, if stop { break } else { 1 })
    }
    total
}
```

```error
```

**A `defer` cannot move a name that the call around its block still holds**

`conn` in the `defer` is reported. The `defer` runs when the inner block
ends, and `both` goes on with `&conn` after that.

```metall module
nocopy struct Conn { fd Int }

fun close(c Conn) void {}

fun both(c &Conn, n Int) Int { n }

fun handle(conn Conn) Int {
    both(&conn, {
        defer { close(conn) }
        1
    })
}
```

```error
test.met:9:23: `conn` cannot be moved: an earlier part of the same expression may point at it
        both(&conn, {
            defer { close(conn) }
                          ^^^^
            1
    test.met:8:10: held here
            both(&conn, {
                 ^^^^^
```

**An f-string cannot move a name that one of its earlier interpolations points at**

`conn` in `take(conn)` is reported. The f-string keeps `&conn` to print it
later, and by then `take` owns the `Conn`.

```metall module fullprelude
nocopy struct Conn { fd Int }
pub fun Conn.fmt(c &Conn, sw &mut StrWriter) void {}

fun take(c Conn) Int { c.fd }

fun main() void {
    let conn = Conn(2)
    let message = f"{&conn} {take(conn)}"
}
```

```error
test.met:8:35: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(2)
        let message = f"{&conn} {take(conn)}"
                                      ^^^^
    }
    test.met:8:22: held here
            let message = f"{&conn} {take(conn)}"
                             ^^^^^
```

**A value cannot be moved in the target of an assignment**

`h` in `slots(h, xs[..])` is reported. The call on the left runs before
`peek(&h)` on the right, although it is written after it in the order the
move check reads. Moving a value there is not supported yet.

```metall module
nocopy struct Handle { id Int }

fun slots(h Handle, xs []mut Int) []mut Int { xs }

fun peek(h &Handle) Int { h.id }

fun main() void {
    mut xs = [1, 2, 3]
    let h = Handle(7)
    slots(h, xs[..])[0] = peek(&h)
}
```

```error
test.met:10:11: `h` cannot be moved in the target of an assignment: this is not supported yet
        let h = Handle(7)
        slots(h, xs[..])[0] = peek(&h)
              ^
    }
```

```error:self-host
test.met:10:33: `h` cannot be used: its value was moved
        let h = Handle(7)
        slots(h, xs[..])[0] = peek(&h)
                                    ^
    }
    test.met:10:11: moved here
            slots(h, xs[..])[0] = peek(&h)
                  ^
```

**A match guard can take a value of a type param's type that the instance copies**

Nothing is reported. `pick` is used with `Bool`, so `big(v)` gets a copy and
the arm after the guard still has `v`.

```metall module
union Either<T> = Int | T

fun big<T>(v T) Bool { true }

fun pick<T>(o Either<T>) Int {
    match o {
        case T v if big(v): 1
        case T v: 2
        case Int i: i
    }
}

fun main() void {
    let a Either<Bool> = true
    DebugIntern.print_int(pick(a))
}
```

```error
```

**A match guard that takes a value of a type param's type keeps a nocopy type out**

`pick(a)` is reported. `big(v)` in the guard would take the `Conn`, and the
arm after the guard needs it again when the guard fails.

```metall module
nocopy struct Conn { fd Int }

union Either<T> = Int | T

fun big<T>(v T) Bool { true }

fun pick<T>(o Either<T>) Int {
    match o {
        case T v if big(v): 1
        case T v: 2
        case Int i: i
    }
}

fun main() void {
    let a Either<Conn> = Conn(1)
    DebugIntern.print_int(pick(a))
}
```

```error
test.met:17:27: cannot copy value of nocopy type test.Conn: pick copies its T at test.met:9:25
        let a Either<Conn> = Conn(1)
        DebugIntern.print_int(pick(a))
                              ^^^^^^^
    }
```

## Nocopy fields

A local name or a parameter that holds a struct by value can give one of its
nocopy fields away. That moves the field. The other fields keep their values,
and the struct as a whole cannot be used until the field has a value again.

**Passing a nocopy field of a local by value moves the field**

Nothing is reported. `o` owns its `Outer`, so `take(o.h)` takes the `Handle`
out of it.

```metall module
nocopy struct Handle { id Int }

struct Outer { h Handle }

fun take(h Handle) void {}

fun main() void {
    let o = Outer(Handle(1))
    take(o.h)
}
```

```error
```

**Using a nocopy field after it was moved is an error**

The second `take(o.h)` is reported. The first one moved the `Handle` out of
`o.h`.

```metall module
nocopy struct Handle { id Int }

struct Outer { h Handle }

fun take(h Handle) void {}

fun main() void {
    let o = Outer(Handle(1))
    take(o.h)
    take(o.h)
}
```

```error
test.met:10:10: `o.h` cannot be used: its value was moved
        take(o.h)
        take(o.h)
             ^^^
    }
    test.met:9:10: moved here
            take(o.h)
                 ^^^
```

**Moving one field leaves the other fields their values**

Nothing is reported. `take(p.left)` moves only `p.left`, so `p.right` can
still be borrowed and then moved.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun peek(h &Handle) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    take(p.left)
    peek(&p.right)
    take(p.right)
}
```

```error
```

**Passing a struct on while one of its fields is moved is an error**

`keep(p)` is reported. It would hand on a `Pair` whose `left` holds nothing.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun keep(p Pair) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    take(p.left)
    keep(p)
}
```

```error
test.met:15:10: `p` cannot be used: the value of `p.left` was moved
        take(p.left)
        keep(p)
             ^
    }
    test.met:14:10: moved here
            take(p.left)
                 ^^^^^^
```

**Borrowing a struct while one of its fields is moved is an error**

`&p` is reported. The reference would reach `p.left`, which holds nothing.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun peek(p &Pair) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    take(p.left)
    peek(&p)
}
```

```error
test.met:15:11: `p` cannot be used: the value of `p.left` was moved
        take(p.left)
        peek(&p)
              ^
    }
    test.met:14:10: moved here
            take(p.left)
                 ^^^^^^
```

**Calling a method on a struct while one of its fields is moved is an error**

`p.check()` is reported. The method gets a reference to the whole `Pair`.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun Pair.check(p &Pair) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    take(p.left)
    p.check()
}
```

```error
test.met:15:5: `p` cannot be used: the value of `p.left` was moved
        take(p.left)
        p.check()
        ^
    }
    test.met:14:10: moved here
            take(p.left)
                 ^^^^^^
```

**Reading a field of a moved field is an error**

`p.left.id` is reported at `p.left`, which is what was moved.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    take(p.left)
    DebugIntern.print_int(p.left.id)
}
```

```error
test.met:13:27: `p.left` cannot be used: its value was moved
        take(p.left)
        DebugIntern.print_int(p.left.id)
                              ^^^^^^
    }
    test.met:12:10: moved here
            take(p.left)
                 ^^^^^^
```

**Moving a field of a struct that was moved as a whole is an error**

`take(p.right)` is reported at `p`. `keep(p)` moved the whole `Pair`, with
both fields.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun keep(p Pair) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    keep(p)
    take(p.right)
}
```

```error
test.met:15:10: `p` cannot be used: its value was moved
        keep(p)
        take(p.right)
             ^
    }
    test.met:14:10: moved here
            keep(p)
                 ^
```

**Assigning a moved field makes the struct usable again**

Nothing is reported. `p.left = Handle(3)` gives the field a value again, so
`keep(p)` hands on a complete `Pair`.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun keep(p Pair) void {}

fun main() void {
    mut p = Pair(Handle(1), Handle(2))
    take(p.left)
    p.left = Handle(3)
    keep(p)
}
```

```error
```

**Assigning another field does not give a moved field its value back**

`keep(p)` is reported. `p.right = Handle(3)` assigns the field that was not
moved, so `p.left` still holds nothing.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun keep(p Pair) void {}

fun main() void {
    mut p = Pair(Handle(1), Handle(2))
    take(p.left)
    p.right = Handle(3)
    keep(p)
}
```

```error
test.met:16:10: `p` cannot be used: the value of `p.left` was moved
        p.right = Handle(3)
        keep(p)
             ^
    }
    test.met:14:10: moved here
            take(p.left)
                 ^^^^^^
```

**A field of a field is moved on its own**

Nothing is reported. `w.pair` is a struct that `w` holds by value, so each of
its fields can be moved by itself.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

struct Wrap { pair Pair }

fun take(h Handle) void {}

fun main() void {
    let w = Wrap(Pair(Handle(1), Handle(2)))
    take(w.pair.left)
    take(w.pair.right)
}
```

```error
```

**Using a field while a field inside it is moved is an error**

`keep(w.pair)` is reported. It would hand on a `Pair` whose `left` holds
nothing.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

struct Wrap { pair Pair }

fun take(h Handle) void {}

fun keep(p Pair) void {}

fun main() void {
    let w = Wrap(Pair(Handle(1), Handle(2)))
    take(w.pair.left)
    keep(w.pair)
}
```

```error
test.met:17:10: `w.pair` cannot be used: the value of `w.pair.left` was moved
        take(w.pair.left)
        keep(w.pair)
             ^^^^^^
    }
    test.met:16:10: moved here
            take(w.pair.left)
                 ^^^^^^^^^^^
```

**Moving a field inside a moved field is an error**

`take(w.pair.left)` is reported at `w.pair`. `keep(w.pair)` moved the whole
`Pair`.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

struct Wrap { pair Pair }

fun take(h Handle) void {}

fun keep(p Pair) void {}

fun main() void {
    let w = Wrap(Pair(Handle(1), Handle(2)))
    keep(w.pair)
    take(w.pair.left)
}
```

```error
test.met:17:10: `w.pair` cannot be used: its value was moved
        keep(w.pair)
        take(w.pair.left)
             ^^^^^^
    }
    test.met:16:10: moved here
            keep(w.pair)
                 ^^^^^^
```

**A nocopy field behind a reference is copied, not moved**

`take(o.h)` is reported as a copy. `o` is a reference, so the `Outer` belongs
to somebody else, who goes on owning the field.

```metall module
nocopy struct Handle { id Int }

struct Outer { h Handle }

fun take(h Handle) void {}

fun give(o &mut Outer) void {
    take(o.h)
}
```

```error
test.met:8:10: cannot copy value of nocopy type test.Handle
    fun give(o &mut Outer) void {
        take(o.h)
             ^^^
    }
```

**A nocopy field of an element is copied, not moved**

`take(os[0].h)` is reported as a copy. The `Outer` lives in the slice, which
goes on owning it.

```metall module
nocopy struct Handle { id Int }

struct Outer { h Handle }

fun take(h Handle) void {}

fun give(os []mut Outer) void {
    take(os[0].h)
}
```

```error
test.met:8:10: cannot copy value of nocopy type test.Handle
    fun give(os []mut Outer) void {
        take(os[0].h)
             ^^^^^^^
    }
```

**A nocopy field of a module constant is copied, not moved**

`take(shared.h)` is reported as a copy. `shared` outlives every function that
reads it, so no function can take a field out of it.

```metall module
nocopy struct Handle { id Int }

struct Outer { h Handle }

let shared = Outer(Handle(1))

fun take(h Handle) void {}

fun main() void {
    take(shared.h)
}
```

```error
test.met:10:10: cannot copy value of nocopy type test.Handle
    fun main() void {
        take(shared.h)
             ^^^^^^^^
    }
```

**Moving a field in a loop is an error when the loop runs again**

`take(o.h)` is reported. The second iteration would take a `Handle` that the
first one moved already.

```metall module
nocopy struct Handle { id Int }

struct Outer { h Handle }

fun take(h Handle) void {}

fun main() void {
    let o = Outer(Handle(1))
    for i in 0..2 {
        take(o.h)
    }
}
```

```error
test.met:10:14: `o.h` cannot be moved here: an earlier iteration of the loop moved its value
        for i in 0..2 {
            take(o.h)
                 ^^^
        }
```

**A field that one branch moved counts as moved after the `if`**

`keep(p)` is reported. The branch may have run, and then `p.left` holds
nothing.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun keep(p Pair) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    if p.right.id == 2 {
        take(p.left)
    }
    keep(p)
}
```

```error
test.met:17:10: `p` cannot be used: the value of `p.left` was moved
        }
        keep(p)
             ^
    }
    test.met:15:14: moved here
                take(p.left)
                     ^^^^^^
```

**A reference to one field can be passed along with another field that is moved**

Nothing is reported. `&p.right` points at `p.right` only, and that field
stays where it is while `p.left` moves.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun both(a &Handle, b Handle) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    both(&p.right, p.left)
}
```

```error
```

**A reference to a field cannot be passed along with the same field moved**

`p.left` as the second argument is reported. `both` would get a reference to
a `Handle` that it also owns.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun both(a &Handle, b Handle) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    both(&p.left, p.left)
}
```

```error
test.met:12:19: `p.left` cannot be moved: an earlier part of the same expression may point at it
        let p = Pair(Handle(1), Handle(2))
        both(&p.left, p.left)
                      ^^^^^^
    }
    test.met:12:10: held here
            both(&p.left, p.left)
                 ^^^^^^^
```

**A reference to a struct cannot be passed along with one of its fields moved**

`p.left` is reported. Through `&p` the function `both` could read `p.left`,
which it also owns.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun both(a &Pair, b Handle) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    both(&p, p.left)
}
```

```error
test.met:12:14: `p.left` cannot be moved: an earlier part of the same expression may point at it
        let p = Pair(Handle(1), Handle(2))
        both(&p, p.left)
                 ^^^^^^
    }
    test.met:12:10: held here
            both(&p, p.left)
                 ^^
```

**A method called on one field can take another field**

Nothing is reported. `join` gets a reference to `p.right`, which stays where
it is while `p.left` moves.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun Handle.join(h &Handle, other Handle) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    p.right.join(p.left)
}
```

```error
```

**A method that takes its value by value moves the field it is called on**

The second `p.left.close()` is reported. `close` takes the `Handle` itself, so
the first call moved it out of `p.left`.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun Handle.close(h Handle) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    p.left.close()
    p.left.close()
}
```

```error
test.met:13:5: `p.left` cannot be used: its value was moved
        p.left.close()
        p.left.close()
        ^^^^^^
    }
    test.met:12:5: moved here
            p.left.close()
            ^^^^^^
```

**A match arm that takes the payload of a field moves the field**

`&s.h` after the `match` is reported. The first arm took the `Handle` out of
`s.h`.

```metall module
nocopy struct Handle { id Int }

struct Slot { h ?Handle }

fun take(h Handle) void {}

fun peek(h &?Handle) void {}

fun main() void {
    let s = Slot(Handle(1))
    match s.h {
        case Handle h: take(h)
        case None: {}
    }
    peek(&s.h)
}
```

```error
test.met:15:11: `s.h` cannot be used: its value was moved
        }
        peek(&s.h)
              ^^^
    }
    test.met:11:11: moved here
            match s.h {
                  ^^^
```

**A match arm that takes nothing out of a field can still use the field**

Nothing is reported. The `None` arm binds nothing, so `s.h` still has its
value there.

```metall module
nocopy struct Handle { id Int }

struct Slot { h ?Handle }

fun take(h Handle) void {}

fun peek(h &?Handle) void {}

fun main() void {
    let s = Slot(Handle(1))
    match s.h {
        case Handle h: take(h)
        case None: peek(&s.h)
    }
}
```

```error
```

**A `try` that takes the value of a field moves the field**

`&p.r` is reported. The `try` took the `Handle` out of `p.r`.

```metall module
nocopy struct Handle { id Int }

enum OpenErr Err = denied

struct Pending { r !Handle }

fun take(h Handle) void {}

fun peek(r &!Handle) void {}

fun open(p Pending) !Int {
    take(try p.r)
    peek(&p.r)
    1
}
```

```error
test.met:13:11: `p.r` cannot be used: its value was moved
        take(try p.r)
        peek(&p.r)
              ^^^
        1
    test.met:12:14: moved here
            take(try p.r)
                     ^^^
```

**The `else` of a `try` that binds nothing can still use the field**

Nothing is reported. The `else` takes nothing out of `p.r`, so the field
still has its value there.

```metall module
nocopy struct Handle { id Int }

enum OpenErr Err = denied

struct Pending { r !Handle }

fun take(h Handle) void {}

fun peek(r &!Handle) void {}

fun open(p Pending) Int {
    let h = try p.r else {
        peek(&p.r)
        return 0
    }
    take(h)
    1
}
```

```error
```

**A match guard cannot move a field of the value its arm binds**

`take(o.h)` in the guard is reported. When the guard is false the next arm
binds the same `Outer`, and its `h` would be gone.

```metall module
nocopy struct Handle { id Int }

struct Outer { h Handle }

fun take(h Handle) Int { h.id }

fun moves(found ?Outer) Int {
    match found {
        case Outer o if take(o.h) > 5: 1
        case Outer o: take(o.h)
        case None: 0
    }
}
```

```error
test.met:9:30: `o.h` cannot be moved in a match guard: an arm after it takes the same value when the guard fails
        match found {
            case Outer o if take(o.h) > 5: 1
                                 ^^^
            case Outer o: take(o.h)
```

**A closure cannot capture a struct while one of its fields is moved**

`&p` in the capture list is reported. The closure would reach `p.left`, which
holds nothing.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun main() void {
    let p = Pair(Handle(1), Handle(2))
    take(p.left)
    let f = fun[&p]() Int { p.right.id }
    DebugIntern.print_int(f())
}
```

```error
test.met:13:17: `p` cannot be used: the value of `p.left` was moved
        take(p.left)
        let f = fun[&p]() Int { p.right.id }
                    ^^
        DebugIntern.print_int(f())
    test.met:12:10: moved here
            take(p.left)
                 ^^^^^^
```

```error:self-host
test.met:13:18: `p` cannot be used: the value of `p.left` was moved
        take(p.left)
        let f = fun[&p]() Int { p.right.id }
                     ^
        DebugIntern.print_int(f())
    test.met:12:10: moved here
            take(p.left)
                 ^^^^^^
```

**A function can move one field of a parameter and return another**

Nothing is reported. `split` owns `p`, gives `p.left` away and hands
`p.right` to its caller.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun split(p Pair) Handle {
    take(p.left)
    p.right
}
```

```error
```

**Returning a parameter after one of its fields was moved is an error**

`p` as the result is reported. The caller would get a `Pair` whose `left`
holds nothing.

```metall module
nocopy struct Handle { id Int }

struct Pair {
    left Handle
    right Handle
}

fun take(h Handle) void {}

fun split(p Pair) Pair {
    take(p.left)
    p
}
```

```error
test.met:12:5: `p` cannot be used: the value of `p.left` was moved
        take(p.left)
        p
        ^
    }
    test.met:11:10: moved here
            take(p.left)
                 ^^^^^^
```

**A generic struct can give a field of its type param away**

Nothing is reported. `unwrap` takes `b.value` once, which is a move for
`Handle`.

```metall module
nocopy struct Handle { id Int }

struct Box<T> { value T }

fun Box.unwrap(b Box) T { b.value }

fun main() void {
    let h = Box(Handle(1)).unwrap()
}
```

```error
```

**A generic body that takes the same field twice is reported where a nocopy type is put in**

`Box(Handle(1)).twice()` is reported. The second `b.value` in `twice` needs a
copy of the `T`, and `Handle` cannot be copied.

```metall module
nocopy struct Handle { id Int }

struct Box<T> { value T }

fun sink<T>(x T) void {}

fun Box.twice(b Box) void {
    sink(b.value)
    sink(b.value)
}

fun main() void {
    Box(Handle(1)).twice()
}
```

```error
test.met:13:5: cannot copy value of nocopy type test.Handle: Box.twice copies its T at test.met:8:10
    fun main() void {
        Box(Handle(1)).twice()
        ^^^^^^^^^^^^^^^^^^^^^^
    }
```

## Construction

**Str cannot be constructed directly**

A `Str`'s bytes have to be valid UTF-8, which handing it a `[]U8` field cannot
promise, so the prelude builds one through `Str.from_utf8_lossy` instead.

```metall
{
    let @a = Arena()
    let d = @a.slice.<U8>(1, 0)
    Str(d)
}
```

```error
test.met:4:5: Str cannot be constructed directly; use Str.from_utf8_lossy() instead
        let d = @a.slice.<U8>(1, 0)
        Str(d)
        ^^^^^^
    }
```

**Named arguments do not apply to union construction**

A union picks its variant from the value's type, not from a name, so there
is no name to give.

```metall
{
    union U = Int | Str
    U(v = 1)
}
```

```error
test.met:3:5: named arguments are only supported when constructing a struct
        union U = Int | Str
        U(v = 1)
        ^^^^^^^^
    }
```

**A sized integer value is written `U8(42)`**

```metall
U8(42)
```

```error
```

**An integer literal beside a U8 is a U8**

```metall
U8(1) + 2
```

```error
```

**A rune literal beside a U8 is a U8**

```metall
U8(32) == ' '
```

```error
```

**An integer literal on the left takes the right operand's type**

```metall
{
    let byte = U8(32)
    10 == byte
}
```

```error
```

**A rune literal takes the parameter's type**

```metall
{
    fun foo(a U8) U8 { a }
    foo('a')
}
```

```error
```

**An integer literal takes the parameter's type**

```metall
{
    fun foo(a U8) U8 { a }
    foo(42)
}
```

```error
```

**An integer literal takes the array's element type**

```metall
[U8(1), 2, 3]
```

```error
```

**An integer literal takes the field's type**

```metall
{
    struct Foo {
        one U8
        two U8
    }

    let x = Foo(1, 2)
}
```

```error
```

**Named arguments may be given in any order**

```metall
{
    fun foo(a Int, b Int) Int { a - b }
    foo(b = 3, a = 10)
}
```

```error
```

**Named arguments leave the parameters they skip to their defaults**

```metall
{
    fun foo(a Int, b Int = 2, c Int = 3) Int { a + b + c }
    foo(a = 1, c = 9)
}
```

```error
```

**A struct's fields may be named in any order**

```metall
{
    struct Foo {
        x Int
        y Int
    }

    Foo(y = 2, x = 1)
}
```

```error
```

**a type that is neither a struct nor a union may not be constructed**

```metall
Bool(true)
```

```error
test.met:1:1: not a struct or union: Bool
    Bool(true)
    ^^^^
```

**Only `module.Type(..)` builds a type through a dot**

`Value` is a type, but only a module name may stand before it, so
`inner.Value(1)` reads `Value` as a member of `inner`.

```metall module
struct Value {
    n Int
}

struct Inner {
    v Int
}

struct Holder {
    inner Inner
}

fun f(holder Holder) Int {
    holder.inner.Value(1)
}
```

```error
test.met:14:5: unknown field or member: Value on Inner
    fun f(holder Holder) Int {
        holder.inner.Value(1)
        ^^^^^^^^^^^^^^^^^^
    }
```

**Defaults do not apply to struct construction**

```metall
{
    struct Foo {
        x Int
        y Int
    }

    Foo(1)
}
```

```error
test.met:7:5: missing argument for field: y
    
        Foo(1)
        ^^^^^^
    }
```

**Every argument is checked whatever else is wrong with the construction**

`Foo` has two fields and three arguments are written, so the count is reported.
Each argument is an expression of its own, and `Nope` does not exist, so that
is reported too. Neither mistake is a reason to stop looking at the other.

```metall
{
    struct Foo {
        x Int
        y Int
    }

    Foo(1, 2, Nope(3))
}
```

```error
test.met:7:5: expected 2 arguments, got 3
    
        Foo(1, 2, Nope(3))
        ^^^^^^^^^^^^^^^^^^
    }

test.met:7:15: unknown type: Nope
    
        Foo(1, 2, Nope(3))
                  ^^^^
    }
```

**An argument is checked when another field is left out**

`Foo` fills both fields or none, so leaving `y` out is reported. `Nope` stands
in the argument that was written, and that is reported where it is written.

```metall
{
    struct Foo {
        x Int
        y Int
    }

    Foo(Nope(1))
}
```

```error
test.met:7:5: missing argument for field: y
    
        Foo(Nope(1))
        ^^^^^^^^^^^^
    }

test.met:7:9: unknown type: Nope
    
        Foo(Nope(1))
            ^^^^
    }
```

**Generic struct construction infers its type argument from a field**

```metall
{
    struct Box<T> {
        value T
    }

    let b = Box(42)
    b.value
}
```

```types
Block: Int
```

```types:self-host
static test.__stmt.b test.__stmt.Box<Int> = test.__stmt.Box<Int>(value = 42)

fun test.__stmt() void {
    let __value Int = {
        test.__stmt.b.value
    }
}
```

**A Rune cannot be constructed directly**

```metall
{
    let n = U32(65)
    Rune(n)
}
```

```error
test.met:3:5: Rune cannot be constructed directly; use Rune.from_u32_lossy() instead
        let n = U32(65)
        Rune(n)
        ^^^^^^^
    }
```

**Naming an integer type does not convert to it**

```metall
I8("hello")
```

```error
test.met:1:4: cannot use Str as I8; use conversion methods instead
    I8("hello")
       ^^^^^^^
```

**A bad argument to a generic construction is reported once**

The argument both fixes `A` and is checked against the field, and those are
one check, so the name `nope` does not have is reported once.

```metall
{
    struct Pair<A> {
        a A
        b Int
    }

    Pair(nope, 1)
}
```

```error
test.met:7:10: unknown identifier: nope
    
        Pair(nope, 1)
             ^^^^
    }
```

**A bad argument to a generic union construction is reported once**

```metall
{
    union Holder<T> = T | Bool

    Holder(nope)
}
```

```error
test.met:4:12: unknown identifier: nope
    
        Holder(nope)
               ^^^^
    }
```

**A construction short of arguments names the field, not the type parameter**

The missing `b` is also what would have fixed `T`, so the argument is reported
rather than the parameter.

```metall
{
    struct Foo<T> {
        a Int
        b T
    }

    fun bar<T>() !&Foo<T> { Foo(42) }
}
```

```error
test.met:7:29: missing argument for field: b
    
        fun bar<T>() !&Foo<T> { Foo(42) }
                                ^^^^^^^
    }
```

**Defaults do not apply to union construction**

```metall
{
    union U = Int | Str
    U()
}
```

```error
test.met:3:5: union constructor takes exactly 1 argument, got 0
        union U = Int | Str
        U()
        ^^^
    }
```

**Named arguments still match a signature with an unknown parameter type**

Which names a call may use, and which parameter each one fills, is read off the
parameter list. `Nope` does not exist, which takes away what `a` holds, not
what it is called or where it sits, so `z` is reported as no parameter of
`foo` all the same.

```metall
{
    fun foo(a Nope, b Int) Int { b }
    foo(1, z = 2)
}
```

```error
test.met:2:15: unknown type: Nope
    {
        fun foo(a Nope, b Int) Int { b }
                  ^^^^
        foo(1, z = 2)

test.met:3:16: unknown parameter: z
        fun foo(a Nope, b Int) Int { b }
        foo(1, z = 2)
                   ^
    }
```

**A named argument must name a parameter of the function**

```metall
{
    fun foo(a Int, b Int) Int { a }
    foo(z = 1, a = 2)
}
```

```error
test.met:3:13: unknown parameter: z
        fun foo(a Int, b Int) Int { a }
        foo(z = 1, a = 2)
                ^
    }
```

**A parameter may be filled once**

```metall
{
    fun foo(a Int, b Int) Int { a }
    foo(a = 1, a = 2)
}
```

```error
test.met:3:20: parameter a given twice
        fun foo(a Int, b Int) Int { a }
        foo(a = 1, a = 2)
                       ^
    }
```

**A parameter cannot be filled positionally and by name**

```metall
{
    fun foo(a Int, b Int) Int { a }
    foo(1, a = 2)
}
```

```error
test.met:3:16: parameter a given twice
        fun foo(a Int, b Int) Int { a }
        foo(1, a = 2)
                   ^
    }
```

**A parameter with no default must be given an argument**

```metall
{
    fun foo(a Int, b Int) Int { a }
    foo(b = 2)
}
```

```error
test.met:3:5: missing argument: a
        fun foo(a Int, b Int) Int { a }
        foo(b = 2)
        ^^^^^^^^^^
    }
```

**A named construction must fill every field**

```metall
{
    struct Foo {
        x Int
        y Int
    }

    Foo(x = 1)
}
```

```error
test.met:7:5: missing argument for field: y
    
        Foo(x = 1)
        ^^^^^^^^^^
    }
```

**A call through a value takes positional arguments only**

```metall
{
    let f = fun(a Int) Int { a }
    f(a = 1)
}
```

```error
test.met:3:11: named arguments require a direct function call
        let f = fun(a Int) Int { a }
        f(a = 1)
              ^
    }
```

## Structs

A struct declares named fields and the members that reach them.

**A struct declares its fields with a name and a type**

```metall
struct Foo { one Str two Int }
```

```error
```

**Two structs of one name do not compile**

The second declaration is an error and `Point` goes on meaning the first, so
`Point(1, 2)` is checked against its one field.

```metall module
struct Point {
    x Int
}

struct Point {
    x Int
    y Int
}

fun main() void {
    let p = Point(1, 2)
}
```

```error
test.met:5:8: symbol already defined: Point
    
    struct Point {
           ^^^^^
        x Int

test.met:11:13: expected 1 arguments, got 2
    fun main() void {
        let p = Point(1, 2)
                ^^^^^^^^^^^
    }
```

**A struct may not declare one field name twice**

```metall
{
    struct P {
        x Int
        x Str
    }
}
```

```error
test.met:4:9: duplicate field: x
            x Int
            x Str
            ^^^^^
        }
```

**A struct may be named above its declaration**

```metall
{
    fun foo(a Foo) void {}
    struct Foo { one Str }
}
```

```error
```

**A struct is constructed by giving every field in order**

```metall
{
    struct Foo {
        one Str
        two Int
    }

    let x = Foo("hello", 123)
    x
}
```

```error
```

**A struct value may be taken by reference**

```metall
{
    struct Foo { one Str }
    let x = Foo("hello")
    &x
}
```

```error
```

**A field is read with a dot**

```metall
{
    struct Foo { one Str }
    let x = Foo("hello")
    x.one
}
```

```error
```

**A field of a mut binding may be written**

```metall
{
    struct Foo { one Str }
    mut x = Foo("hello")
    x.one = "bye"
}
```

```error
```

**A field may be written through a `&mut` parameter**

```metall
{
    struct Foo { one Str }
    fun foo(a &mut Foo) void { a.one = "X" }

    mut x = Foo("hello")
    foo(&mut x)
}
```

```error
```

**A field of a field may be written**

```metall
{
    struct Foo { one Int }
    struct Bar { one Foo }

    mut x = Bar(Foo(1))
    x.one.one = 2
}
```

```error
```

**A `let` holding a `&mut` still writes through it**

```metall
{
    struct Foo { one Str }

    mut x = Foo("hello")
    let y = &mut x
    y.one = "X"
}
```

```error
```

**a struct that stores itself by value has no finite size**

```metall module
struct List {
    head Int
    tail ?List
}

fun main() void {}
```

```error
test.met:3:5: recursive type List has infinite size; break the cycle with a reference (`&` or `?&`)
        head Int
        tail ?List
        ^^^^^^^^^^
    }
```

**A struct that stores itself has no finite size at an unknown type argument either**

`Nope` does not exist, so nothing can be stored in `Node`'s `T`. Which
declaration `Node<Nope>` names is written out all the same, and that is what
makes `next` a `Node` inside a `Node`, so the size is as infinite as it would
be at any other argument.

```metall module
struct Node<T> {
    next Node<Nope>
}

fun main() void {}
```

```error
test.met:2:15: unknown type: Nope
    struct Node<T> {
        next Node<Nope>
                  ^^^^
    }

test.met:2:5: recursive type Node has infinite size; break the cycle with a reference (`&` or `?&`)
    struct Node<T> {
        next Node<Nope>
        ^^^^^^^^^^^^^^^
    }
```

**Two structs that store each other are one cycle, reported once**

An `A` stores a `B` and a `B` stores an `A`, so neither has a size. Making
either field a reference fixes both, so the cycle is reported once, at the
field that closes it.

```metall module
struct A {
    b B
}

struct B {
    a A
}
```

```error
test.met:6:5: recursive type B has infinite size; break the cycle with a reference (`&` or `?&`)
    struct B {
        a A
        ^^^
    }
```

**Every instance of a generic struct that stores itself is as broken as the struct**

`Node` stores a `Node`, which is reported once. `Holder` names `Node<Int>`
before `Node` is declared, and `Node<Int>` is still that same `Node`: passing
one, copying one and promising `noescape` on one report nothing more.

```metall module
struct Holder {
    n &Node<Int>
}

struct Node<T> {
    next Node<T>
    value T
}

fun walk(n noescape Node<Int>) void {}

fun copy(n Node<Int>) Node<Int> {
    let m = n
    m
}
```

```error
test.met:6:5: recursive type Node has infinite size; break the cycle with a reference (`&` or `?&`)
    struct Node<T> {
        next Node<T>
        ^^^^^^^^^^^^
        value T
```

**A struct that stores itself through a generic declared below it has no finite size**

An `A<T>` stores a `W<A<T>>`, and a `W` stores its `T`, which is that `A<T>`.
`W` is declared below `A`, and the cycle is reported all the same, at the field
of `A` that closes it. `Holder` names `A<Int>` above all of them, and `A<Int>`
is that same broken `A`: promising `noescape` on one reports nothing more.

```metall module
struct Holder {
    a &A<Int>
}

struct A<T> {
    w W<A<T>>
}

struct W<T> {
    t T
}

fun walk(a noescape A<Int>) void {}
```

```error
test.met:6:5: recursive type A has infinite size; break the cycle with a reference (`&` or `?&`)
    struct A<T> {
        w W<A<T>>
        ^^^^^^^^^
    }
```

**A struct declared after one that stores itself may name it anywhere**

`Chain` stores a `Chain`, which is reported once. `Holder` names `Chain` in a
function type that promises `noescape`, and as a type argument that has to be
sync. What `next` should have been is not known, so neither says anything
more.

```metall module
struct Chain {
    next Chain
}

struct SyncBox<sync T> {
    t T
}

struct Holder {
    f fun(noescape Chain) void
    b SyncBox<Chain>
}
```

```error
test.met:2:5: recursive type Chain has infinite size; break the cycle with a reference (`&` or `?&`)
    struct Chain {
        next Chain
        ^^^^^^^^^^
    }
```

**Recursive struct through a reference has finite size**

```metall
{
    struct List {
        head Int
        tail ?&List
    }
}
```

```error
```

**Structs declared in a generic function may hold one another**

`L` holds the function's `T`, `K` holds an `L`, and `M` holds a `K`. None of
them holds itself, so each has a size whatever `T` is, and nothing is reported.

```metall module
fun f<T>(x T) void {
    struct L {
        t T
    }
    struct K {
        l L
    }
    struct M {
        k K
    }
}
```

```error
```

**A field of a struct whose own field is unknown is reported once**

`DoesNotExist` is the one thing to fix. `A.b` is still a `B`, so nothing is
reported about `A`.

```metall
{
    struct A {
        b B
    }
    struct B {
        g DoesNotExist
    }
}
```

```error
test.met:6:11: unknown type: DoesNotExist
        struct B {
            g DoesNotExist
              ^^^^^^^^^^^^
        }
```

**An Int has no fields**

```metall
123.one
```

```error
test.met:1:1: unknown field or member: one on Int
    123.one
    ^^^^^^^
```

**A fun value has no fields**

```metall
{
    struct Foo { f fun() void }
    let x = Foo(fun() void {})
    x.f.something
}
```

```error
test.met:4:5: unknown field or member: something on fun() void
        let x = Foo(fun() void {})
        x.f.something
        ^^^^^^^^^^^^^
    }
```

**A field read must name a field the struct has**

```metall
{
    struct Foo { one Str }
    let x = Foo("hello")
    x.three
}
```

```error
test.met:4:5: unknown field or member: three on Foo
        let x = Foo("hello")
        x.three
        ^^^^^^^
    }
```

**A field of a `let` binding cannot be written**

```metall
{
    struct Foo { one Str }
    let x = Foo("hello")
    x.one = "bye"
}
```

```error
test.met:4:5: cannot assign to field of immutable value
        let x = Foo("hello")
        x.one = "bye"
        ^^^^^
    }
```

**A field cannot be written through a `&`**

```metall
{
    struct Foo { one Str }

    let x = Foo("hello")
    let y = &x
    y.one = "X"
}
```

```error
test.met:6:5: cannot assign to field of immutable value
        let y = &x
        y.one = "X"
        ^^^^^
    }
```

**A field of a `let` binding cannot be written whatever its type is**

`let` is what makes `c` unwritable, and it is written beside the name rather
than inside the field's type. `Nope` does not exist, which is a mistake in
`Cell`, but `c.v = 2` and `&mut c.v` both write through `c` and both are
reported.

```metall
{
    struct Cell { v Nope }
    let c = Cell(1)
    c.v = 2
    let r = &mut c.v
}
```

```error
test.met:2:21: unknown type: Nope
    {
        struct Cell { v Nope }
                        ^^^^
        let c = Cell(1)

test.met:4:5: cannot assign to field of immutable value
        let c = Cell(1)
        c.v = 2
        ^^^
        let r = &mut c.v

test.met:5:18: cannot take mutable reference to immutable value
        c.v = 2
        let r = &mut c.v
                     ^^^
    }
```

## Unions

A union is a tagged choice between its variants. A value of a variant type
wraps into the union wherever the union is expected.

**A union lists its variants by type**

```metall
union Foo = Str | Int
```

```error
```

**A union may list more than two variants**

```metall
union Foo = Str | Int | Bool
```

```error
```

**A union may be named above its declaration**

```metall
{
    fun foo(a Foo) void {}
    union Foo = Str | Int
}
```

```error
```

**A variant may be a struct**

```metall
{
    struct Bar { one Int }
    union Foo = Str | Bar
    fun foo(a Foo) void {}
}
```

```error
```

**A variant may be a reference**

```metall
{
    union Foo = &Int | Str
    fun foo(a Foo) void {}
}
```

```error
```

**A union may declare a type parameter**

```metall
{
    union Maybe<T> = T | Bool
    fun foo(a Maybe<Int>) void {}
}
```

```error
```

**Maybe<Int> and Maybe<Str> are different types**

```metall
{
    union Maybe<T> = T | Bool
    fun foo(a Maybe<Int>) void {}
    fun bar(a Maybe<Int>) void {}
    fun baz(a Maybe<Str>) void {}
}
```

```error
```

**A method may be declared on a union**

```metall
{
    union Foo = Str | Int
    fun Foo.is_str(f &Foo) Bool { true }
    fun test(f &Foo) Bool { f.is_str() }
}
```

```error
```

**A union may name a struct declared below it**

```metall
{
    union Foo = Str | Bar
    struct Bar { one Int }
    fun test(f Foo, b Bar) Int { b.one }
}
```

```error
```

**A variant may be a generic struct at the union's own argument**

```metall
{
    struct Box<T> { value T }
    union Maybe<T> = T | Box<T>
    fun test(m Maybe<Int>) void {}
}
```

```error
```

**A union is constructed from a value of one of its variants**

```metall
{
    union Either = Str | Int
    Either("hello")
}
```

```error
```

**Any variant the union lists may be the one constructed**

```metall
{
    union Foo = Str | Int
    Foo(42)
}
```

```error
```

**A struct value constructs the union that lists it**

```metall
{
    struct Bar { one Int }
    union Foo = Str | Bar
    Foo(Bar(42))
}
```

```error
```

**A generic union is constructed with its type argument spelled out**

```metall
{
    union Maybe<T> = T | Bool
    Maybe<Int>(42)
}
```

```error
```

**A variant's value wraps into the union a binding declares**

```metall
{
    union Foo = Str | Int
    let x Foo = 42
    let y Foo = "hello"
}
```

```error
```

**A variant's value wraps into the union a parameter declares**

```metall
{
    union Foo = Str | Int
    fun check(f Foo) void {}

    check(42)
    check("hello")
}
```

```error
```

**A variant's value wraps into the union a function returns**

```metall
{
    union Foo = Str | Int
    fun explicit() Foo { return 42 }
    fun implicit() Foo { "hello" }
}
```

```error
```

**Both branches of an if wrap into the union the function returns**

```metall
{
    union Foo = Str | Int
    fun pick(b Bool) Foo {
        if b { 42 } else { "hello" }
    }
}
```

```error
```

**The result of a unary operator wraps into the union the function returns**

The operand keeps its own type. It is the result that becomes a `Foo`.

```metall
{
    union Foo = Bool | Int
    fun flip(b Bool) Foo { not b }
    fun negate(x Int) Foo { -x }
    fun invert(x Int) Foo { ~x }
}
```

```error
```

**A variant's value wraps on assignment to a union binding**

```metall
{
    union Foo = Str | Int
    fun test() void {
        mut x Foo = 42
        x = "hello"
    }
}
```

```error
```

**A value wraps into a generic union at the declared argument**

```metall
{
    union Maybe<T> = T | Bool
    let x Maybe<Int> = 42
    let y Maybe<Str> = "hello"
}
```

```error
```

**A value that is already the union is not wrapped again**

```metall
{
    union Foo = Str | Int
    let x Foo = Foo(42)
}
```

```error
```

**A value of a non-union type is left alone**

```metall
{
    let x Int = 42
}
```

```error
```

**void wraps into a union that lists it**

```metall
{
    struct MyErr { msg Str }
    union MyResult<T> = T | MyErr
    fun might_fail(ok Bool) MyResult<void> {
        if ok { void } else { MyErr("fail") }
    }
}
```

```error
```

**a public union may not have a non-public variant**

```metall module
struct Secret { msg Str }
pub union Bad = Int | Secret

fun main() void {}
```

```error
test.met:2:23: public union Bad contains non-public variant type test.Secret
    struct Secret { msg Str }
    pub union Bad = Int | Secret
                          ^^^^^^
```

**A pub union may list pub variants**

```metall module
pub struct MyErr { pub msg Str }
pub union MyResult = Int | MyErr
fun main() void {}
```

```error
```

**A union variant must name a type that exists**

```metall
{
    union Foo = Str | DoesNotExist
    fun test(f Foo) Str {
        match f {
            case Str s: s
        }
    }
}
```

```error
test.met:2:23: unknown type: DoesNotExist
    {
        union Foo = Str | DoesNotExist
                          ^^^^^^^^^^^^
        fun test(f Foo) Str {
```

**A variant whose type does not exist keeps its place in the union**

`Celcius` does not exist. `Reading` still has the two variants it was written
with, so `Int` is one of them and `Reading(1)` builds one. The other stands for
whatever `Celcius` was going to be, and nothing is known about what that is, so
`Reading(true)` builds one too. No pattern can name it either, so `total` is
not reported as short of a variant and the `else` in `label` is not reported as
covering nothing.

```metall module
union Reading = Int | Celcius

fun total(r Reading) Int {
    match r {
        case Int n: n
    }
}

fun label(r Reading) Int {
    match r {
        case Int n: n
        else: 0
    }
}

fun main() void {
    let x = total(Reading(1))
    let y = total(Reading(true))
}
```

```error
test.met:1:23: unknown type: Celcius
    union Reading = Int | Celcius
                          ^^^^^^^
```

**A variant written as a reference stays a reference when its element type
does not exist**

`Nope` does not exist, so nothing can be written that is a `&Nope`. How the
variant is written is kept all the same: `Shape` lists a `Dot` and a reference,
and `true` is neither of them. The auto-wrap in `draw(true)` and the named
build `Shape(true)` are both reported.

```metall module
struct Dot { x Int }

union Shape = Dot | &Nope

fun draw(s Shape) void {
}

fun main() void {
    draw(true)
    let s = Shape(true)
}
```

```error
test.met:3:22: unknown type: Nope
    
    union Shape = Dot | &Nope
                         ^^^^
    

test.met:9:10: type mismatch: expected Shape, got Bool
    fun main() void {
        draw(true)
             ^^^^
        let s = Shape(true)

test.met:10:19: type Bool is not a variant of Shape
        draw(true)
        let s = Shape(true)
                      ^^^^
    }
```

**A variant holding the union by value has no finite size whatever its type
arguments are**

`Wrap<Nope>` names a type argument that does not exist. `Wrap` is still the
declaration the variant names, and a `Wrap` stores a `Node` by value, so a
`Node` would have to contain a `Node`. Neither declaration has a size, but it
is one cycle, and it is reported once, where `Node` lists `Wrap<Nope>`.

```metall module
struct Wrap<T> {
    node Node
    extra T
}

union Node = Int | Wrap<Nope>

fun main() void {
}
```

```error
test.met:6:25: unknown type: Nope
    
    union Node = Int | Wrap<Nope>
                            ^^^^
    

test.met:6:20: recursive type Node has infinite size; break the cycle with a reference (`&` or `?&`)
    
    union Node = Int | Wrap<Nope>
                       ^^^^^^^^^^
```

**A value auto-wraps only into a variant the union lists**

```metall
{
    union Foo = Str | Int
    let x Foo = true
}
```

```error
test.met:3:17: type mismatch: expected Foo, got Bool
        union Foo = Str | Int
        let x Foo = true
                    ^^^^
    }
```

**Two unions of one name do not compile**

```metall
{
    union Foo = Str | Int
    union Foo = Bool | Str
}
```

```error
test.met:3:11: symbol already defined: Foo
        union Foo = Str | Int
        union Foo = Bool | Str
              ^^^
    }
```

**A type argument that repeats a variant leaves one of them**

`Pair<Int>` would list `Int` twice, and a value built from an `Int` could only
ever be the first, so the second is dropped and the match below covers the
whole union. `Pair<Str>` keeps both, since nothing coincided there.

```metall
{
    union Pair<T> = Int | T

    fun a(p Pair<Int>) Int {
        match p {
            case Int i: i
        }
    }

    fun b(p Pair<Str>) Int {
        match p {
            case Int i: i
            case Str s: 0
        }
    }
}
```

```error
```

```error:self-host
test.met:4:13: duplicate union variant: Int in Pair<Int>
    
        fun a(p Pair<Int>) Int {
                ^^^^^^^^^
            match p {
```

**A union may not list one type twice**

A union dispatches on the variant's type, so listing one type twice would
leave two variants a value could equally be.

```metall
{
    union Foo = Str | Int | Str
}
```

```error
test.met:2:29: duplicate union variant: Str
    {
        union Foo = Str | Int | Str
                                ^^^
    }
```

**Two variants given type arguments their types do not take are two variants**

Neither `Int` nor `Str` takes type arguments, so neither `Int<Int>` nor
`Str<Str>` names a type. They are two different things to write, so `Shade`
lists two variants and only the brackets are reported.

```metall
{
    union Shade = Int<Int> | Str<Str>
}
```

```error
test.met:2:19: Int does not take type arguments
    {
        union Shade = Int<Int> | Str<Str>
                      ^^^^^^^^
    }

test.met:2:30: Str does not take type arguments
    {
        union Shade = Int<Int> | Str<Str>
                                 ^^^^^^^^
    }
```

**A name and that name with type arguments are two variants**

`Nope` does not exist either way it is written, and `Nope` and `Nope<Int>` are
not the same thing to write, so `Shade` lists two variants. The name is
reported at each mention, and nothing about a repeat is reported on top.

```metall
{
    union Shade = Nope | Nope<Int>
}
```

```error
test.met:2:19: unknown type: Nope
    {
        union Shade = Nope | Nope<Int>
                      ^^^^
    }

test.met:2:26: unknown type: Nope
    {
        union Shade = Nope | Nope<Int>
                             ^^^^^^^^^
    }
```

**Two variants naming types that do not exist are two variants**

`Nope` and `Other` are different names, so `Shade` lists two variants and the
third repeats the first. Every name that does not exist is reported where it is
written, and the repeat is reported on top of those.

```metall
{
    union Shade = &Nope | &Other | &Nope
}
```

```error
test.met:2:20: unknown type: Nope
    {
        union Shade = &Nope | &Other | &Nope
                       ^^^^
    }

test.met:2:28: unknown type: Other
    {
        union Shade = &Nope | &Other | &Nope
                               ^^^^^
    }

test.met:2:37: unknown type: Nope
    {
        union Shade = &Nope | &Other | &Nope
                                        ^^^^
    }

test.met:2:36: duplicate union variant: &Nope
    {
        union Shade = &Nope | &Other | &Nope
                                       ^^^^^
    }
```

**A union variant holding the union by value**

A variant stored by value makes the union contain itself, which has no size.
A reference is one word whatever it points at, so `&Foo` is fine.

```metall
{
    union Foo = Str | Foo
}
```

```error
test.met:2:23: recursive type Foo has infinite size; break the cycle with a reference (`&` or `?&`)
    {
        union Foo = Str | Foo
                          ^^^
    }
```

**A union that holds itself through an optional has no finite size**

A `?Shape` that holds a `Shape` stores it by value, so listing `?Shape` puts a
`Shape` inside a `Shape` as much as listing `Shape` does. What that variant
should have been is not known, so returning a `?Shape` as a `Shape` is not held
against it. Copying a `Shape` and returning one report nothing more.

```metall module
union Shape = Int | ?Shape

fun first(s Shape) Shape {
    let t = s
    t
}

fun wrap(o ?Shape) Shape {
    o
}
```

```error
test.met:1:21: recursive type Shape has infinite size; break the cycle with a reference (`&` or `?&`)
    union Shape = Int | ?Shape
                        ^^^^^^
```

**A union that holds itself through a generic declared below it has no finite size**

A `Box<Shape>` stores its `T`, which is the `Shape`. `Box` is declared below
`Shape`, and the cycle is reported all the same. What that variant should have
been is not known, so storing a `Box<Shape>` as a `Shape` and matching it out
again is not held against it. Copying a `Shape` and returning one report
nothing more.

```metall module
union Shape = Int | Box<Shape>

struct Box<T> {
    inner T
}

fun first(s Shape) Shape {
    let t = s
    t
}

fun size(b Box<Shape>) Int {
    let s Shape = b
    match s {
        case Int i: i
        case Box<Shape> c: 0
    }
}
```

```error
test.met:1:1: recursive type Shape has infinite size; break the cycle with a reference (`&` or `?&`)
    union Shape = Int | Box<Shape>
    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

```error:self-host
test.met:1:21: recursive type Shape has infinite size; break the cycle with a reference (`&` or `?&`)
    union Shape = Int | Box<Shape>
                        ^^^^^^^^^^
```

**A variant may only use the type parameters its union declares**

```metall
{
    struct Box<T> { value T }
    union Foo<T> = Str | Box<V>
}
```

```error
test.met:3:30: unknown type: V
        struct Box<T> { value T }
        union Foo<T> = Str | Box<V>
                                 ^
    }
```

**A union construction takes exactly one value**

```metall
{
    union Foo = Str | Int
    Foo(1, 2)
}
```

```error
test.met:3:5: union constructor takes exactly 1 argument, got 2
        union Foo = Str | Int
        Foo(1, 2)
        ^^^^^^^^^
    }
```

**A union construction's value must be one of its variants**

```metall
{
    union Foo = Str | Int
    Foo(true)
}
```

```error
test.met:3:9: type Bool is not a variant of Foo
        union Foo = Str | Int
        Foo(true)
            ^^^^
    }
```

## Enums

An enum is a set of named constants over an integer backing type, with an
optional table of associated data.

**An enum value: methods, associated values, debug_name, widening, and `T.Item`**

```metall module
enum Ordering U8 = less | equal | greater

pub fun Ordering.flip(o Ordering) Ordering {
    match o {
        case Ordering.less: Ordering.greater
        case Ordering.equal: Ordering.equal
        case Ordering.greater: Ordering.less
    }
}

enum Color(name Str, rgb U32) U8 = red("Red", 0xff0000)
enum AppErr U32
enum IOErr AppErr = oops

struct RawEnum<T Enum> {
    value T.Item
}

fun main() void {
    let flipped = Ordering.less.flip()
    let name = Color.red.name
    let code = Color.red.rgb
    let dn = Color.red.debug_name
    let coerced AppErr = IOErr.oops
    let raw = RawEnum<Color>(2).value
}
```

```error
```

**`==` and `!=` compare values of one enum family**

```metall
{
    enum AppErr U32
    enum IOErr AppErr = a | b

    let cross AppErr = IOErr.a
    let same = IOErr.a == IOErr.a
    let diff = IOErr.a != IOErr.b
    let family = cross == IOErr.b
}
```

```error
```

**A signed backing type allows negative tags**

```metall
{ enum Cmp I8 = less = -1 | equal = 0 | greater = 1 }
```

```error
```

**An enum gives every variant a tag or none**

```metall
{ enum Mix U8 = a = 1 | b }
```

```error
test.met:1:3: enum Mix: tags must be all-or-none
    { enum Mix U8 = a = 1 | b }
      ^^^^^^^^^^^^^^^^^^^^^^^
```

**An enum may not list one variant name twice**

```metall
{ enum Dup U8 = a | a }
```

```error
test.met:1:21: duplicate enum variant: a
    { enum Dup U8 = a | a }
                        ^
```

**An enum's backing must be an integer or another enum**

```metall
{
    struct S {}
    enum Bad S = a | b
}
```

```error
test.met:3:14: enum Bad must be backed by an integer type or an open enum, got S
        struct S {}
        enum Bad S = a | b
                 ^
    }
```

**An enum may not be backed by a reference whatever the reference points at**

An enum is backed by an integer or by an open enum. `&Nope` is a reference
however `Nope` turns out, so both messages are reported.

```metall module
enum E &Nope = a | b

fun main() void {
}
```

```error
test.met:1:9: unknown type: Nope
    enum E &Nope = a | b
            ^^^^
    

test.met:1:8: enum E must be backed by an integer type or an open enum, got &Nope
    enum E &Nope = a | b
           ^^^^^
```

**An enum whose backing does not exist is still a type a field may name**

`DoesNotExist` is the one thing to fix. `Bad` is still the enum the line
declares, so `Holder`'s field is not reported on top of it.

```metall
{
    enum Bad DoesNotExist = a | b
    struct Holder {
        f Bad
    }
}
```

```error
test.met:2:14: unknown type: DoesNotExist
    {
        enum Bad DoesNotExist = a | b
                 ^^^^^^^^^^^^
        struct Holder {
```

**An enum whose backing does not exist still names its variants once each**

Which variants an enum has is the list after the `=`, and it is read the same
whatever integers they end up numbered in. `Nope` does not exist, and `tick`
is written twice.

```metall
{
    enum Ev(x Int) Nope = tick(1) | tick(2)
}
```

```error
test.met:2:20: unknown type: Nope
    {
        enum Ev(x Int) Nope = tick(1) | tick(2)
                       ^^^^
    }

test.met:2:37: duplicate enum variant: tick
    {
        enum Ev(x Int) Nope = tick(1) | tick(2)
                                        ^^^^^^^
    }
```

**An enum whose backing does not exist still names its associated data once each**

The associated-data params are written in the brackets after the enum's name,
so they are read off the declaration like the variants are. `payload` is
written twice, and `Nope` does not exist.

```metall
{
    enum Ev(payload Int, payload Int) Nope = tick(1, 2) | tock(3, 4)
}
```

```error
test.met:2:39: unknown type: Nope
    {
        enum Ev(payload Int, payload Int) Nope = tick(1, 2) | tock(3, 4)
                                          ^^^^
    }

test.met:2:26: duplicate associated-data field: payload
    {
        enum Ev(payload Int, payload Int) Nope = tick(1, 2) | tock(3, 4)
                             ^^^^^^^^^^^
    }
```

**A variant still owes its associated value when the backing does not exist**

The params an enum declares are written in its brackets, so `tick` and `tock`
each owe a `payload` whatever the backing turned out to be. `Nope` does not
exist, and the first variant short of a value is reported.

```metall
{
    enum Ev(payload Int) Nope = tick | tock
}
```

```error
test.met:2:26: unknown type: Nope
    {
        enum Ev(payload Int) Nope = tick | tock
                             ^^^^
    }

test.met:2:33: enum variant tick: missing associated value for payload
    {
        enum Ev(payload Int) Nope = tick | tock
                                    ^^^^
    }
```

**A subset of a root whose backing does not exist may still not tag its variants**

A subset takes its numbering from the root, so writing a tag on one of its
variants is a mistake however the root turned out. `Nope` does not exist,
which is the other one.

```metall module
enum Root Nope

enum Sub Root = a = 5 | b = 6
```

```error
test.met:1:11: unknown type: Nope
    enum Root Nope
              ^^^^
    

test.met:3:21: subset enum variant a cannot have an explicit tag
    
    enum Sub Root = a = 5 | b = 6
                        ^
```

**A subset of an enum whose backing does not exist**

A subset is a slice of its root: its variants are numbered in the root's
integers, and `Level` has none because `Nope` does not exist. `T.Item` through
the `Enum` constraint reads that same integer type, so nothing is reported for
`Raw<Warning>(0)` either.

```metall module
enum Level Nope

enum Warning Level = low | high

struct Raw<T Enum> {
    value T.Item
}

fun main() void {
    let r = Raw<Warning>(0)
}
```

```error
test.met:1:12: unknown type: Nope
    enum Level Nope
               ^^^^
```

**Subset variant cannot have an explicit tag**

```metall module
enum Root U32
enum Sub Root = a = 5 | b = 6
```

```error
test.met:2:21: subset enum variant a cannot have an explicit tag
    enum Root U32
    enum Sub Root = a = 5 | b = 6
                        ^
```

**Two variants may not share a tag**

```metall
{ enum E U8 = a = 5 | b = 5 }
```

```error
test.met:1:27: duplicate enum tag: 5
    { enum E U8 = a = 5 | b = 5 }
                              ^
```

**A variant can have the name of a field, because only a value has fields**

`Op.debug_name` is the variant, and `op.debug_name` is the name of whichever
variant `op` holds.

```metall
{
    enum Op(label Str) U8 = debug_name("a") | tag("b") | label("c")
    let op Op = Op.debug_name
    let name Str = op.debug_name
    let tag U8 = Op.tag.tag
    let label Str = Op.label.label
}
```

```error
```

**An associated value may name a variant of an enum written below it**

```metall module
enum Color(k Kind) U8 = red(Kind.a) | blue(Kind.b)
enum Kind U8 = a | b
```

```error
```

**A variant written through its module is accepted wherever one written bare is**

An associated value and a parameter default must be constants, and a variant
reference is one however it is spelled. This asserts acceptance only: the
qualified `kinds.Kind.b` passes exactly where the bare `Kind.a` beside it
does.

```metall module
use kinds
use kinds.Kind

enum Color(k Kind) U8 = red(Kind.a) | blue(kinds.Kind.b)

fun pick(k Kind = kinds.Kind.a) void {
}
```

```module.kinds
pub enum Kind U8 = a | b
```

```error
```

**Where a function is written does not change what an associated value may name**

`f` is a name here whichever of the two comes first in the file, so the one
thing wrong with `a(f())` is the call: the variant table is built without
running anything.

```metall module
enum C(x U32) U8 = a(f())
fun f() U32 { 1 }
```

```error
test.met:1:22: enum associated value must be a constant expression
    enum C(x U32) U8 = a(f())
                         ^^^
    fun f() U32 { 1 }
```

**Associated value cannot be a function call**

```metall
{ enum C(x U32) U8 = a(U8(1).to_u32()) }
```

```error
test.met:1:24: enum associated value must be a constant expression
    { enum C(x U32) U8 = a(U8(1).to_u32()) }
                           ^^^^^^^^^^^^^^
```

**Creating an arena as an associated value is an error**

`x(Arena())` is an error, and it is reported once. An arena is created with
`let @name = Arena()` and nowhere else, and an enum has no place for a `let`.
The value is not reported a second time for not being a constant.

```metall module
enum C(a Arena) U8 = x(Arena())
```

```error
test.met:1:24: an arena cannot be created without a name: write `let @name = Arena()`
    enum C(a Arena) U8 = x(Arena())
                           ^^^^^^^
```

**A division by zero in an associated value is the only thing reported**

`U8(1) / U8(0)` is built entirely from constants, so the one thing wrong with
it is the division. Adding that it is not a constant expression would point at
the wrong fix.

```metall module
enum C(x U8) U8 = a(U8(1) / U8(0))
```

```error
test.met:1:21: division by zero
    enum C(x U8) U8 = a(U8(1) / U8(0))
                        ^^^^^^^^^^^^^
```

**An optional associated value takes the value itself**

`code` is a `?Int`, and `1` is an `Int`. It is wrapped for you, the same way
an `?Int` binding wraps the value assigned to it.

```metall
{
    enum E(code ?Int) U8 = a(1)
}
```

```error
```

**An optional associated value may be left out**

```metall
{
    enum E(code ?Int) U8 = a
}
```

```error
```

**A named associated value may skip an earlier optional one**

```metall
{
    enum E(code ?Int, note ?Str) U8 = a(note = "x")
}
```

```error
```

**An optional associated value may be given as a built option**

```metall
{
    enum E(code ?Int) U8 = a(Option<Int>(3))
}
```

```error
```

**Reading an optional associated value gives back the option**

`E.a.code` is the `?Int` the variant was declared with, not the `1` inside
it. Match it to get at the number.

```metall
{
    enum E(code ?Int) U8 = a(1)
    E.a.code
}
```

```types
Block: Option<Int>
```

```types:self-host
static test.__stmt.E.a.enum_data test.__stmt.E.EnumData = test.__stmt.E.EnumData(debug_name = "a", tag = 0, code = Option<Int>(1))

fun test.__stmt() void {
    let __value Option<Int> = {
        test.__stmt.E.a.enum_data.code
    }
}
```

**A variant must give every associated value that is not optional**

```metall
{ enum C(x U32) U8 = a }
```

```error
test.met:1:22: enum variant a: missing associated value for x
    { enum C(x U32) U8 = a }
                         ^
```

**A variant may not give more associated values than the enum declares**

```metall
{ enum C(x U32) U8 = a(1, 2) }
```

```error
test.met:1:27: enum variant a: expected at most 1 associated values
    { enum C(x U32) U8 = a(1, 2) }
                              ^
```

**Each variant is read on its own, so both mistakes are reported**

`C` declares one associated-data field, so `b(1, 2)` gives one value too many,
and `300` does not fit the `U8` that field is declared with. How `b` is written
says nothing about the value `a` gives.

```metall
{ enum C(x U8) U8 = a(300) | b(1, 2) }
```

```error
test.met:1:35: enum variant b: expected at most 1 associated values
    { enum C(x U8) U8 = a(300) | b(1, 2) }
                                      ^
test.met:1:23: literal 300 out of range for U8
    { enum C(x U8) U8 = a(300) | b(1, 2) }
                          ^^^
```

**Only an open enum can be subsetted**

```metall module
enum Root U32
enum Sub Root = a | b
enum Deep Sub = x | y
```

```error
test.met:3:11: enum Deep: Sub is not an open enum and cannot be subsetted
    enum Sub Root = a | b
    enum Deep Sub = x | y
              ^^^
```

**An associated-data field may not have a default**

```metall
{ enum C(x U32 = 5) U8 = a | b }
```

```error
test.met:1:18: associated-data field defaults are not supported; use ?T for an optional field
    { enum C(x U32 = 5) U8 = a | b }
                     ^
```

**An associated-data field cannot be `noescape`**

```metall module
enum Code(n noescape Int) U8 = ok(1) | bad(2)
```

```error
test.met:1:11: noescape applies to function parameters, not to an enum's associated data
    enum Code(n noescape Int) U8 = ok(1) | bad(2)
              ^^^^^^^^^^^^^^
```

**An associated-data field cannot be `nostore`**

```metall module
enum Code(n nostore Int) U8 = ok(1) | bad(2)
```

```error
test.met:1:11: nostore applies to function parameters, not to an enum's associated data
    enum Code(n nostore Int) U8 = ok(1) | bad(2)
              ^^^^^^^^^^^^^
```

**An associated-data field of an unknown type keeps the rest of the enum**

`Nope` does not exist, and that is the only thing wrong here. `Color.red` is
still a variant of `Color`, `shade` is still the name of its first associated
value, and reading `Color.red.shade` is not reported on top of the field.

```metall module
enum Color(shade Nope) U8 = red(1) | green(2)

fun main() void {
    let c = Color.red
    let s = Color.red.shade
}
```

```error
test.met:1:18: unknown type: Nope
    enum Color(shade Nope) U8 = red(1) | green(2)
                     ^^^^
    
```

**A variant still owes its associated value when the field's type is unknown**

Whether a value may be left out follows from how the field is written: only a
`?T` field may. `Nope` is not that, so `tick` still owes a `payload`. An enum
whose variants are incomplete has no members, which is why `Ev.tick` below is
reported as well.

```metall module
enum Ev(payload Nope) U8 = tick | tock

fun main() void {
    let e = Ev.tick
}
```

```error
test.met:1:17: unknown type: Nope
    enum Ev(payload Nope) U8 = tick | tock
                    ^^^^
    

test.met:1:28: enum variant tick: missing associated value for payload
    enum Ev(payload Nope) U8 = tick | tock
                               ^^^^
    

test.met:4:13: unknown member: Ev.tick
    fun main() void {
        let e = Ev.tick
                ^^^^^^^
    }
```

**An enum whose associated data is in error has no fields to read**

`Tower` never completes its associated data, so `damage` is not a field of it.
The declaration and the read are separate things to fix and both are reported.

```metall module
enum Tower(damage F32 = 0.0) U8 = wall
struct Unit { kind Tower }
fun read(u Unit) F32 { u.kind.damage }
```

```error
test.met:1:25: associated-data field defaults are not supported; use ?T for an optional field
    enum Tower(damage F32 = 0.0) U8 = wall
                            ^^^
    struct Unit { kind Tower }

test.met:3:24: unknown field or member: damage on Tower
    struct Unit { kind Tower }
    fun read(u Unit) F32 { u.kind.damage }
                           ^^^^^^^^^^^^^
```

**A tag must fit the backing type**

```metall
{ enum C U8 = a = 300 }
```

```error
test.met:1:19: tag 300 does not fit backing type U8
    { enum C U8 = a = 300 }
                      ^^^
```

**A negative tag must fit the signed backing type**

```metall
{ enum C I8 = a = -200 }
```

```error
test.met:1:19: tag -200 does not fit backing type I8
    { enum C I8 = a = -200 }
                      ^^^^
```

**Subset cannot declare its own associated-data params**

```metall module
enum Root U32
enum Sub(x U8) Root = a | b
```

```error
test.met:2:1: subset enum Sub cannot declare its own associated-data params
    enum Root U32
    enum Sub(x U8) Root = a | b
    ^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**Subset of an open enum must have variants**

```metall module
enum Root U32
enum Sub Root
```

```error
test.met:2:1: enum Sub: a subset of an open enum must have variants
    enum Root U32
    enum Sub Root
    ^^^^^^^^^^^^^
```

**An enum that subsets itself must still have variants**

Writing the enum's own name as its backing makes it a subset of itself. That
changes nothing about what a subset owes: it has to list the variants it picks
out, and `A` lists none.

```metall module
enum A A
```

```error
test.met:1:1: enum A: a subset of an open enum must have variants
    enum A A
    ^^^^^^^^
```

**Two enums backing each other must each have variants**

`A` is written as a subset of `B` and `B` as a subset of `A`, so there is no
integer type at the bottom for either to number its variants in. Neither waits
on the other: a subset has to list the variants it picks out, which is settled
by the line it is written on, and each of these lists none. Both are reported.

```metall module
enum A B
enum B A
```

```error
test.met:2:1: enum B: a subset of an open enum must have variants
    enum A B
    enum B A
    ^^^^^^^^
test.met:1:1: enum A: a subset of an open enum must have variants
    enum A B
    ^^^^^^^^
    enum B A
```

```error:self-host
test.met:1:1: enum A: a subset of an open enum must have variants
    enum A B
    ^^^^^^^^
    enum B A
```

**An associated value must have its field's type**

```metall
{ enum C(x U32) U8 = a("hi") }
```

```error
test.met:1:24: associated value type mismatch for x: expected U32, got Str
    { enum C(x U32) U8 = a("hi") }
                           ^^^^
```

**Every associated value is held to its own field, and the variant still exists**

Both values are written as `Str` where `U32` is declared, and both are
reported. `a` is a variant of `C` whatever its values are, so reading
`C.a.debug_name` adds nothing.

```metall module
enum C(x U32, y U32) U8 = a("hi", "there")

fun main() void {
    DebugIntern.print_str(C.a.debug_name)
}
```

```error
test.met:1:29: associated value type mismatch for x: expected U32, got Str
    enum C(x U32, y U32) U8 = a("hi", "there")
                                ^^^^
    

test.met:1:35: associated value type mismatch for y: expected U32, got Str
    enum C(x U32, y U32) U8 = a("hi", "there")
                                      ^^^^^^^
    
```

**A variant may not carry associated data when the enum declares none**

```metall
{ enum C U8 = a(1) }
```

```error
test.met:1:15: enum variant a has associated data but the enum declares no params
    { enum C U8 = a(1) }
                  ^^^^
```

**An enum may not declare one associated-data field twice**

```metall
{ enum C(n Int, n Str) U8 = red(1, "a") }
```

```error
test.met:1:17: duplicate associated-data field: n
    { enum C(n Int, n Str) U8 = red(1, "a") }
                    ^^^^^
```

**An associated-data field may not be called debug_name**

```metall
{ enum C(debug_name Str) U8 = a | b }
```

```error
test.met:1:10: debug_name is a reserved associated-data field name
    { enum C(debug_name Str) U8 = a | b }
             ^^^^^^^^^^^^^^
```

**Associated value cannot read another enum's data**

```metall
{
    enum Zebra(x U8) U8 = z(7)
    enum Alpha(y U8) U8 = a(Zebra.z.x)
}
```

```error
test.met:3:29: enum associated value must be a constant expression
        enum Zebra(x U8) U8 = z(7)
        enum Alpha(y U8) U8 = a(Zebra.z.x)
                                ^^^^^^^^^
    }
```

```error:self-host
```

**A method may not be named like an associated-data field**

```metall
{
    enum Color(rgb U32) U8 = red(1)
    fun Color.rgb(c Color) U32 { 0 }
}
```

```error
test.met:3:9: method name conflicts with field: Color.rgb
        enum Color(rgb U32) U8 = red(1)
        fun Color.rgb(c Color) U32 { 0 }
            ^^^^^^^^^
    }
```

**Method on an enum cannot be named debug_name**

```metall
{
    enum Color U8 = red
    fun Color.debug_name(c Color) Str { "x" }
}
```

```error
test.met:3:9: method name conflicts with field: Color.debug_name
        enum Color U8 = red
        fun Color.debug_name(c Color) Str { "x" }
            ^^^^^^^^^^^^^^^^
    }
```

**A non-enum does not satisfy the Enum constraint**

```metall module
struct RawEnum<T Enum> {
    value T.Item
}
fun main() void {
    let r = RawEnum<Int>(5)
}
```

```error
test.met:5:13: type Int does not satisfy Enum: not an enum type
    fun main() void {
        let r = RawEnum<Int>(5)
                ^^^^^^^^^^^^
    }
```

**An enum with another backing type does not satisfy `Enum<I32>`**

```metall module
enum Small U8 = a | b

fun accept<T Enum<I32>>(v T) void { }

fun foo() void {
    accept(Small.a)
}

fun main() void { }
```

```error
test.met:6:5: type mismatch: expected Enum<I32>, got Enum<U8>
    fun foo() void {
        accept(Small.a)
        ^^^^^^^^^^^^^^^
    }
```

**An enum that is backed by an I32 satisfies `Enum<I32>`**

```metall module
enum Color I32 = red | green

fun accept<T Enum<I32>>(v T) void { }

fun foo() void {
    accept(Color.red)
}

fun main() void { }
```

```error
```

**A `T Enum<U8>` cannot be passed on as a `T Enum<I32>`**

```metall module
fun accept<T Enum<I32>>(v T) void { }

fun foo<T Enum<U8>>(v T) void {
    accept(v)
}

fun main() void { }
```

```error
test.met:4:5: type mismatch: expected Enum<I32>, got Enum<U8>
    fun foo<T Enum<U8>>(v T) void {
        accept(v)
        ^^^^^^^^^
    }
```

**A `T Enum` cannot be passed on as a `T Enum<I32>`**

`T` can be any enum, also one that is backed by a `U8`.

```metall module
fun accept<T Enum<I32>>(v T) void { }

fun foo<T Enum>(v T) void {
    accept(v)
}

fun main() void { }
```

```error
test.met:4:5: type mismatch: expected Enum<I32>, got Enum
    fun foo<T Enum>(v T) void {
        accept(v)
        ^^^^^^^^^
    }
```

```error:self-host
test.met:4:5: type mismatch: expected Enum<I32>, got Enum<T.Item>
    fun foo<T Enum>(v T) void {
        accept(v)
        ^^^^^^^^^
    }
```

**An `I32` is a `T.Item` for a function that `T Enum<I32>` is passed on to**

```metall module
fun from_tag<T Enum>(tag T.Item) void { }

fun foo<T Enum<I32>>(tag I32) void {
    from_tag.<T>(tag)
}

fun main() void { }
```

```error
```

**An enum arm must name a variant or a subset of that enum**

```metall
{
    enum C U8 = a | b

    let c = C.a
    match c {
        case Int: 1
    }
}
```

```error
test.met:6:14: Int is not an enum variant or subset of C
        match c {
            case Int: 1
                 ^^^
        }
```

**A variant pattern under a type that declares no variants**

`never` is a type like any other here. It declares no variants, so `never.red`
names a variant of nothing, and it is reported rather than passed over for
being `never`.

```metall
{
    enum Color U8 = red | green

    let c = Color.red
    match c {
        case never.red: 1
        case Color.green: 2
    }
}
```

```error
test.met:6:14: never is not an enum
        match c {
            case never.red: 1
                 ^^^^^^^^^
            case Color.green: 2
```

**`==` compares two values of one enum, never values of two**

```metall
{
    enum A U8 = x | y
    enum B U8 = p | q
    let r = A.x == B.p
}
```

```error
test.met:4:13: type mismatch: expected A, got B
        enum B U8 = p | q
        let r = A.x == B.p
                ^^^^^^^^^^
    }
```

**Every enum has an `eq`**

```metall
{
    shape HasEq {
        pub fun HasEq.eq(e HasEq, other HasEq) Bool
    }
    enum Level U8 = low | high
    enum AppErr U32
    enum IOErr AppErr = closed
    enum NetErr AppErr = timeout
    fun same<T HasEq>(a T, b T) Bool { a.eq(b) }

    _ = same(Level.low, Level.high)
    _ = same(IOErr.closed, NetErr.timeout)
    _ = Level.eq(Level.low, Level.high)
}
```

```error
```

**A variant cannot be called `eq`, because `Op.eq` is the method**

```metall
enum Op U8 = eq | lt
```

```error
test.met:1:14: eq is a reserved enum member name
    enum Op U8 = eq | lt
                 ^^
```

**An associated-data field cannot be called `eq`**

```metall
enum Op(eq Int) U8 = lt(1)
```

```error
test.met:1:9: eq is a reserved associated-data field name
    enum Op(eq Int) U8 = lt(1)
            ^^^^^^
```

**An enum cannot declare its own `eq`**

Every enum has an `eq` that does the same as `==`. If `Level` could replace it,
`a == b` and `a.eq(b)` could give different answers.

```metall module
enum Level U8 = low | high
pub fun Level.eq(a Level, b Level) Bool { true }
```

```error
test.met:2:9: cannot declare `eq` on `Level`: every enum has an `eq`, and it is the same as `==`
    enum Level U8 = low | high
    pub fun Level.eq(a Level, b Level) Bool { true }
            ^^^^^^^^
```

**A subset of an open enum cannot declare its own `eq` either**

```metall module
enum AppErr U32
enum IOErr AppErr = closed
pub fun IOErr.eq(a IOErr, b IOErr) Bool { true }
```

```error
test.met:3:9: cannot declare `eq` on `IOErr`: every enum has an `eq`, and it is the same as `==`
    enum IOErr AppErr = closed
    pub fun IOErr.eq(a IOErr, b IOErr) Bool { true }
            ^^^^^^^^
```

**`eq` does not compare values of two enums**

```metall
{
    enum A U8 = x | y
    enum B U8 = p | q
    A.x.eq(B.p)
}
```

```error
test.met:4:12: type mismatch: expected A, got B
        enum B U8 = p | q
        A.x.eq(B.p)
               ^^^
    }
```

**A type parameter that must be an enum has `==`**

```metall
fun same<T Enum>(a T, b T) Bool { a == b }
```

```error
```

**An enum does not compare equal to its backing integer**

```metall
{
    enum A U8 = x | y
    let r = A.x == 5
}
```

```error
test.met:3:13: type mismatch: expected A, got Int
        enum A U8 = x | y
        let r = A.x == 5
                ^^^^^^^^
    }
```

## Match

`match` branches on a scrutinee's variant. Every arm binds the payload it
matches, by value or by reference.

**A match on a union takes an arm per variant**

```metall
{
    union Foo = Str | Int

    let x = Foo("hello")
    match x {
        case Str: "str"
        case Int: "int"
    }
}
```

```error
```

**An arm may bind the value its variant carries**

```metall
{
    union Foo = Str | Int

    let x = Foo(42)
    match x {
        case Int n: let y = n
        case Str s: let y = s
    }
}
```

```error
```

**An else covers the variants no arm names**

```metall
{
    union Foo = Str | Int | Bool

    let x = Foo("hello")
    match x {
        case Str: "found str"
        else: "other"
    }
}
```

```error
```

**A match whose arms all return satisfies the return type**

```metall
fun foo() Int {
    union Foo = Str | Int
    let x = Foo(42)
    match x {
        case Str: return 1
        case Int: return 2
    }
}
```

```error
```

**An arm that returns is not held to the other arms' type**

```metall
fun foo() Int {
    union Tri = Int | Bool | Str
    let x = Tri(42)
    match x {
        case Str: return 0
        case Int n: n
        case Bool: 99
    }
}
```

```error
```

**A union match's arms give []U8 the same way**

```metall
{
    let @a = Arena()
    union Foo = Str | Int

    let x = Foo("hello")
    match x {
        case Str: @a.slice.<U8>(2, 0)
        case Int: b"ab"
    }
}
```

```error
```

**A match on a generic union binds the type argument**

```metall
{
    union Maybe<T> = T | Bool

    let x = Maybe<Int>(42)
    match x {
        case Int n: n
        case Bool: 0
    }
}
```

```error
```

**An arm may carry an `if` guard**

```metall
{
    union Foo = Int | Str

    let x = Foo(42)
    match x {
        case Int n if n > 10: "big"
        case Int: "small"
        case Str: "str"
    }
}
```

```error
```

**A guarded arm may sit beside an else**

```metall
{
    union Tri = Int | Bool | Str

    let x = Tri(42)
    match x {
        case Int n if n > 0: "positive"
        case Int: "non-positive"
        else: "other"
    }
}
```

```error
```

**One variant may have several guarded arms**

```metall
{
    union Foo = Int | Bool

    let x = Foo(42)
    match x {
        case Int n if n > 100: "big"
        case Int n if n > 10: "medium"
        case Int: "small"
        case Bool: "bool"
    }
}
```

```error
```

**When every arm is guarded, an else is still allowed**

```metall
{
    union Foo = Int | Bool

    let x = Foo(42)
    match x {
        case Int n if n > 0: "pos int"
        case Bool b if b: "true bool"
        else: "other"
    }
}
```

```error
```

**An else may bind the one variant left**

```metall
{
    union Foo = Str | Int

    let x = Foo(42)
    match x {
        case Str s: let y = s
        else i: let y = i
    }
}
```

```error
```

**An else binding more than one variant left binds the union**

```metall
{
    union Tri = Str | Int | Bool

    let x = Tri(42)
    match x {
        case Str s: let str_match = s
        else e: let else_match = e
    }
}
```

```error
```

**An enum match's arms give []U8 the same way**

```metall
{
    let @a = Arena()
    enum Color U8 = red | green

    let c = Color.red
    match c {
        case Color.red: @a.slice.<U8>(2, 0)
        case Color.green: b"ab"
    }
}
```

```error
```

**Enum match binds the subset type, else binds the root**

```metall
{
    enum AppErr U32
    enum IOErr AppErr = file_not_found | broken_pipe

    let e AppErr = IOErr.file_not_found
    match e {
        case IOErr io: let got = io
        else other: let got = other
    }
}
```

```error
```

**try narrows an open enum to a subset**

```metall
{
    enum AppErr U32
    enum IOErr AppErr = file_not_found | broken_pipe
    fun narrow(e AppErr) AppErr {
        let io = try e is IOErr
        io
    }
}
```

```error
```

**Match on a mutable reference binds references**

```metall
{
    struct A { v Int }
    struct B { v Int }
    union U = A | B

    mut u = U(A(1))
    match &mut u {
        case A &mut x: let p = x
        case B &y: let q = y
    }
}
```

```error
```

**Match else on a reference binds a reference**

```metall
{
    union Foo = Str | Int

    mut x = Foo(42)
    match &x {
        case Str &s: let y = s
        else &i: let y = i
    }
}
```

```error
```

**Match on a reference to an enum binds references**

```metall
{
    enum Coin(cents U8) U8 = penny(1) | dime(10)

    let c = Coin.dime
    match &c {
        case Coin.penny &p: let a = p
        case Coin.dime &d: let b = d
    }
}
```

```error
```

**Enum or-pattern groups variants and stays exhaustive**

```metall
{
    enum Color U8 = red | green | blue

    let c = Color.red
    match c {
        case Color.red or Color.green: 1
        case Color.blue: 2
    }
}
```

```error
```

**Enum or-pattern binds the enum type**

```metall
{
    enum Color U8 = red | green | blue

    let c = Color.red
    match c {
        case Color.red or Color.green x: x.debug_name
        else: "other"
    }
}
```

```error
```

**Union or-pattern binds the whole union**

```metall
{
    union Foo = Str | Int | Bool

    let x = Foo(1)
    match x {
        case Int or Bool y: 1
        case Str: 2
    }
}
```

```error
```

**Closed enum match is exhaustive over its variants**

```metall
{
    enum Color U8 = red | green | blue

    let c = Color.red
    match c {
        case Color.red: 1
        case Color.green: 2
        case Color.blue: 3
    }
}
```

```error
```

**Open enum match with a subset arm, a variant arm, and else**

```metall
{
    enum AppErr U32
    enum IOErr AppErr = file_not_found | broken_pipe

    let e AppErr = IOErr.file_not_found
    match e {
        case IOErr.file_not_found: 1
        case IOErr io: 2
        else: 3
    }
}
```

```error
```

**A union listing an enum may be matched on one variant and on the whole enum**

```metall
{
    enum Color U8 = red | green | blue
    union U = Int | Color

    let u U = Color.red
    match u {
        case Int n: n
        case Color.red: 2
        case Color c: 3
    }
}
```

```error
```

**A union listing a closed enum is exhaustive when every variant is named**

```metall
{
    enum Color U8 = red | green | blue
    union U = Int | Color

    let u U = Color.red
    match u {
        case Int n: n
        case Color.red: 1
        case Color.green: 2
        case Color.blue: 3
    }
}
```

```error
```

**A `!Int` may be matched on the Int, on one error variant, and on Err**

```metall
{
    enum IOErr Err = not_found | broken_pipe
    fun parse(ok Bool) !Int { if ok { 1 } else { IOErr.not_found } }

    match parse(false) {
        case Int n: n
        case IOErr.not_found: 2
        case Err e: 3
    }
}
```

```error
```

**A match on a `!Int` must cover Err**

```metall
{
    enum IOErr Err = not_found | broken_pipe
    fun parse(ok Bool) !Int { if ok { 1 } else { IOErr.not_found } }

    match parse(false) {
        case Int n: n
        case IOErr.not_found: 2
    }
}
```

```error
test.met:5:5: non-exhaustive match: missing variant Err
    
        match parse(false) {
        ^
            case Int n: n
            case IOErr.not_found: 2
        }
        ^
    }
```

**A guarded arm is covered by a later unguarded arm for the same variant**

```metall
{
    enum Color U8 = red | green | blue

    let c = Color.red
    match c {
        case Color.red if true: 1
        case Color.red: 2
        case Color.green: 3
        case Color.blue: 4
    }
}
```

```error
```

**A match needs a union or an enum to branch on**

```metall
{
    let x = 42
    match x { case Int: 1 }
}
```

```error
test.met:3:11: match expression must be a union or enum type, got Int
        let x = 42
        match x { case Int: 1 }
              ^
    }
```

**A slice is not something to match on whatever its element type is**

Only a union or an enum is matched on. `xs` is a slice however `Nope` turns
out, so both messages are reported.

```metall module
fun f(xs []Nope) Int {
    match xs {
        case Int n: 0
    }
}

fun main() void {
}
```

```error
test.met:1:12: unknown type: Nope
    fun f(xs []Nope) Int {
               ^^^^
        match xs {

test.met:2:11: match expression must be a union or enum type, got []Nope
    fun f(xs []Nope) Int {
        match xs {
              ^^
            case Int n: 0
```

**A match must cover every variant**

```metall
{
    union Foo = Str | Int
    let x = Foo("hi")
    match x { case Str: "s" }
}
```

```error
test.met:4:5: non-exhaustive match: missing variant Int
        let x = Foo("hi")
        match x { case Str: "s" }
        ^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**One variant gets one arm**

```metall
{
    union Foo = Str | Int

    let x = Foo(1)
    match x {
        case Str: "s"
        case Str: "s2"
        case Int: "i"
    }
}
```

```error
test.met:7:14: duplicate match arm for variant Str
            case Str: "s"
            case Str: "s2"
                 ^^^
            case Int: "i"
```

**Every arm of a match yields one type**

```metall
{
    union Foo = Str | Int

    let x = Foo("hi")
    match x {
        case Str: "s"
        case Int: 42
    }
}
```

```error
test.met:7:19: match arm type mismatch: expected Str, got Int
            case Str: "s"
            case Int: 42
                      ^^
        }
```

**An empty match arm is void**

```metall module
union Blank = void | Int

fun res(v Blank) !void {
    match v {
        case void:
        case Int: DebugIntern.print_str("int")
    }
}

fun opt(v Blank) ?void {
    match v {
        case void: DebugIntern.print_str("void")
        case Int:
    }
}

fun blank(v Blank) Blank {
    match v {
        case void:
        else: 5
    }
}

fun main() void {
    match res(void) {
        case void: DebugIntern.print_str("res void")
        case Err: DebugIntern.print_str("res err")
    }
    match opt(5) {
        case void: DebugIntern.print_str("opt void")
        case None: DebugIntern.print_str("opt none")
    }
    match blank(void) {
        case void: DebugIntern.print_str("blank void")
        case Int: DebugIntern.print_str("blank int")
    }
}
```

```error
```

**A match arm must yield a variant of the return type**

```metall module
union Blank = void | Int

fun step(v Blank) !void {
    match v {
        case void:
        case Int: 5
    }
}

fun main() void {
    match step(void) {
        case void: DebugIntern.print_str("stepped")
        case Err: DebugIntern.print_str("failed")
    }
}
```

```error
test.met:6:19: match arm type mismatch: expected Result<void>, got Int
            case void:
            case Int: 5
                      ^
        }
```

**An arm's body may shadow the arm's binding**

```metall module
union Blank = void | Int

fun f(v Blank) Int {
    match v {
        case Int i:
            let i = i * 3
            i
        else:
            0
    }
}

fun main() void {
    DebugIntern.print_int(f(5))
}
```

```error
```

**An arm must name a variant the union lists**

```metall
{
    union Foo = Str | Int

    let x = Foo(1)
    match x {
        case Bool: true
        case Str: "s"
        case Int: "i"
    }
}
```

```error
test.met:6:14: type Bool is not a variant of Foo
        match x {
            case Bool: true
                 ^^^^
            case Str: "s"
```

**A match arm is held to a variant written as a reference whatever it refers to**

`Deep` lists a `Dot` and a reference. `Str` is neither, and it could not be the
reference either, so the arm is reported even though `Nope` does not exist. Both
bodies are read like any other block, so the two names written in them are
reported too.

```metall module
struct Dot {
    x Int
}

union Deep = Dot | &Nope

fun f(d Deep) Int {
    match d {
        case Str s: no_such_name()
        else: other_missing()
    }
}

fun main() void {
}
```

```error
test.met:5:21: unknown type: Nope
    
    union Deep = Dot | &Nope
                        ^^^^
    

test.met:9:14: type Str is not a variant of Deep
        match d {
            case Str s: no_such_name()
                 ^^^
            else: other_missing()

test.met:9:21: unknown identifier: no_such_name
        match d {
            case Str s: no_such_name()
                        ^^^^^^^^^^^^
            else: other_missing()

test.met:10:15: unknown identifier: other_missing
            case Str s: no_such_name()
            else: other_missing()
                  ^^^^^^^^^^^^^
        }
```

**A match arm is not held to a variant whose whole type does not exist**

`Deep` lists a `Dot` and whatever `Nope` was going to be. `Str` could have been
it, so the arm stands and only the name that does not exist is reported. The
two names written in the bodies are reported as well, which is what tells this
case apart from the one above it: there the arm itself is reported too.

```metall module
struct Dot {
    x Int
}

union Deep = Dot | Nope

fun f(d Deep) Int {
    match d {
        case Str s: no_such_name()
        else: other_missing()
    }
}

fun main() void {
}
```

```error
test.met:5:20: unknown type: Nope
    
    union Deep = Dot | Nope
                       ^^^^
    

test.met:9:21: unknown identifier: no_such_name
        match d {
            case Str s: no_such_name()
                        ^^^^^^^^^^^^
            else: other_missing()

test.met:10:15: unknown identifier: other_missing
            case Str s: no_such_name()
            else: other_missing()
                  ^^^^^^^^^^^^^
        }
```

**A match guard must be a Bool**

```metall
{
    union Foo = Int | Str

    let x = Foo(42)
    match x {
        case Int n if n: "int"
        case Int: "int"
        case Str: "str"
    }
}
```

```error
test.met:6:23: guard condition must be Bool, got Int
        match x {
            case Int n if n: "int"
                          ^
            case Int: "int"
```

**A match guard must be a Bool whatever its type is made of**

`g` is a slice however `Nope` turns out, and a slice is not a `Bool`, so both
messages are reported.

```metall module
union U = Int | Bool

fun f(u U, g []Nope) Int {
    match u {
        case Int n if g: 0
        else: 1
    }
}

fun main() void {
}
```

```error
test.met:3:16: unknown type: Nope
    
    fun f(u U, g []Nope) Int {
                   ^^^^
        match u {

test.met:5:23: guard condition must be Bool, got []Nope
        match u {
            case Int n if g: 0
                          ^
            else: 1
```

**A guarded arm alone does not cover its variant**

```metall
{
    union Foo = Int | Str

    let x = Foo(42)
    match x {
        case Int n if n > 0: "positive"
        case Str: "str"
    }
}
```

```error
test.met:5:5: non-exhaustive match: missing variant Int
        let x = Foo(42)
        match x {
        ^
            case Int n if n > 0: "positive"
            case Str: "str"
        }
        ^
    }
```

**An else is not allowed when the arms already cover the union**

```metall
{
    union Foo = Int | Str

    let x = Foo(42)
    match x {
        case Int: "i"
        case Str: "s"
        else: "other"
    }
}
```

```error
test.met:5:5: else is not allowed in a match on Foo; it is exhaustive
        let x = Foo(42)
        match x {
        ^
            case Int: "i"
            case Str: "s"
            else: "other"
        }
        ^
    }
```

**try needs a union or an enum too**

```metall
fun foo() Int {
    let x = try 42
}
```

```error
test.met:2:17: try expression must be a union or enum type, got Int
    fun foo() Int {
        let x = try 42
                    ^^
    }

test.met:2:5: type mismatch: expected Int, got void
    fun foo() Int {
        let x = try 42
        ^^^^^^^^^^^^^^
    }
```

**A `try ... is` must name a variant the union lists**

```metall
{
    union Foo = Int | Str
    fun foo() Foo {
        let x = try Foo(42) is Bool
    }
}
```

```error
test.met:4:32: type Bool is not a variant of Foo
        fun foo() Foo {
            let x = try Foo(42) is Bool
                                   ^^^^
        }

test.met:4:9: type mismatch: expected Foo, got void
        fun foo() Foo {
            let x = try Foo(42) is Bool
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
```

**A `try` hands the variant it does not take back to the caller**

`try Foo(42)` yields the `Int` and returns anything else, so `foo` would have
to be able to return a `Str`, and it returns `Bool`. The `let` is the last
statement of the body and produces no value, so the body is reported against
`Bool` as well.

```metall
{
    union Foo = Int | Str
    fun foo() Bool {
        let x = try Foo(42)
    }
}
```

```error
test.met:4:17: type mismatch: expected Bool, got Str
        fun foo() Bool {
            let x = try Foo(42)
                    ^^^^^^^^^^^
        }

test.met:4:9: type mismatch: expected Bool, got void
        fun foo() Bool {
            let x = try Foo(42)
            ^^^^^^^^^^^^^^^^^^^
        }
```

**Try else must break control flow**

```metall
{
    union Foo = Int | Str
    fun foo() Int {
        try Foo(42) else e {
            42
        }
    }
}
```

```error
test.met:4:28: try else block must break control flow
        fun foo() Int {
            try Foo(42) else e {
                               ^
                42
            }
            ^
        }
```

**A closed enum match must name every variant**

```metall
{
    enum Color U8 = red | green | blue

    let c = Color.red
    match c {
        case Color.red: 1
        case Color.green: 2
    }
}
```

```error
test.met:5:5: non-exhaustive match: missing variant Color.blue
        let c = Color.red
        match c {
        ^
            case Color.red: 1
            case Color.green: 2
        }
        ^
    }
```

**An else is not allowed when every variant of a closed enum is named**

```metall
{
    enum Color U8 = red | green

    let c = Color.red
    match c {
        case Color.red: 1
        case Color.green: 2
        else: 3
    }
}
```

```error
test.met:5:5: else is not allowed in a match on closed enum Color; it is exhaustive
        let c = Color.red
        match c {
        ^
            case Color.red: 1
            case Color.green: 2
            else: 3
        }
        ^
    }
```

**An else covers the variants a closed enum match leaves out**

```metall
{
    enum Color U8 = red | green | blue

    let c = Color.red
    match c {
        case Color.red: 1
        else: 2
    }
}
```

```error
```

**Open enum match requires else**

```metall
{
    enum AppErr U32
    enum IOErr AppErr = a | b

    let e AppErr = IOErr.a
    match e {
        case IOErr.a: 1
        case IOErr.b: 2
    }
}
```

```error
test.met:6:5: non-exhaustive match on open enum AppErr: an else arm is required
        let e AppErr = IOErr.a
        match e {
        ^
            case IOErr.a: 1
            case IOErr.b: 2
        }
        ^
    }
```

**An arm may not name a variant of another enum**

```metall
{
    enum Color U8 = red | green
    enum Size U8 = small | big

    let c = Color.red
    match c {
        case Color.red: 1
        case Size.small: 2
    }
}
```

```error
test.met:8:14: Size.small is not a variant of Color
            case Color.red: 1
            case Size.small: 2
                 ^^^^^^^^^^
        }
```

**An arm below one that covers the whole subset is unreachable**

```metall
{
    enum AppErr U32
    enum IOErr AppErr = a | b

    let e AppErr = IOErr.a
    match e {
        case IOErr e2: 1
        case IOErr.a: 2
        else: 3
    }
}
```

```error
test.met:8:14: unreachable match arm: all variants already covered
            case IOErr e2: 1
            case IOErr.a: 2
                 ^^^^^^^
            else: 3
```

```error:self-host
test.met:8:14: duplicate match arm for variant IOErr.a
            case IOErr e2: 1
            case IOErr.a: 2
                 ^^^^^^^
            else: 3
```

**A closed enum match is not exhaustive when a variant is only guarded**

```metall
{
    enum Color U8 = red | green | blue

    let c = Color.red
    match c {
        case Color.red if true: 1
        case Color.green: 2
        case Color.blue: 3
    }
}
```

```error
test.met:5:5: non-exhaustive match: missing variant Color.red
        let c = Color.red
        match c {
        ^
            case Color.red if true: 1
            case Color.green: 2
            case Color.blue: 3
        }
        ^
    }
```

**try on an enum needs a subset to narrow to**

```metall
{
    enum AppErr U32
    enum IOErr AppErr = a | b
    fun f(e AppErr) AppErr {
        let x = try e
        e
    }
}
```

```error
test.met:5:17: `try` on an enum requires a subset pattern, e.g. `try e is IOErr`
        fun f(e AppErr) AppErr {
            let x = try e
                    ^^^^^
            e
```

**try on a closed enum has no subset to narrow to**

```metall
{
    enum Color U8 = red | green | blue
    fun f(c Color) Color {
        try c is Color else { return c }
        c
    }
}
```

```error
test.met:4:18: Color is not a subset of Color
        fun f(c Color) Color {
            try c is Color else { return c }
                     ^^^^^
            c
```

**An arm cannot bind a reference when the match is on a value**

Each arm writes its own binding, so each is held to the rule on its own and
both are reported.

```metall
{
    union Foo = Str | Int

    let x = Foo(42)
    match x {
        case Str &s: 1
        case Int &i: 2
    }
}
```

```error
test.met:6:14: cannot bind a reference here: the matched value is not a reference; match on `&value` to bind references
        match x {
            case Str &s: 1
                 ^^^
            case Int &i: 2

test.met:7:14: cannot bind a reference here: the matched value is not a reference; match on `&value` to bind references
            case Str &s: 1
            case Int &i: 2
                 ^^^
        }
```

**An arm cannot bind by value when the match is on a reference**

Each arm writes its own binding, so each is held to the rule on its own and
both are reported.

```metall
{
    union Foo = Str | Int

    mut x = Foo(42)
    match &x {
        case Str s: 1
        case Int i: 2
    }
}
```

```error
test.met:6:14: the matched value is a reference; bind with `&` or `&mut`, not by value
        match &x {
            case Str s: 1
                 ^^^
            case Int i: 2

test.met:7:14: the matched value is a reference; bind with `&` or `&mut`, not by value
            case Str s: 1
            case Int i: 2
                 ^^^
        }
```

**An arm cannot bind `&mut` when the match is on a `&`**

Each arm writes its own binding, so each is held to the rule on its own and
both are reported.

```metall
{
    union Foo = Str | Int

    mut x = Foo(42)
    match &x {
        case Str &mut s: 1
        case Int &mut i: 2
    }
}
```

```error
test.met:6:14: cannot take a `&mut` binding from a `&` value
        match &x {
            case Str &mut s: 1
                 ^^^
            case Int &mut i: 2

test.met:7:14: cannot take a `&mut` binding from a `&` value
            case Str &mut s: 1
            case Int &mut i: 2
                 ^^^
        }
```

**A field cannot be written through an arm's `&` binding**

```metall
{
    struct A { v Int }
    struct B { v Int }
    union U = A | B

    mut u = U(A(1))
    match &u {
        case A &x: x.v = 5
        case B &y: y.v = 6
    }
}
```

```error
test.met:8:20: cannot assign to field of immutable value
        match &u {
            case A &x: x.v = 5
                       ^^^
            case B &y: y.v = 6

test.met:9:20: cannot assign to field of immutable value
            case A &x: x.v = 5
            case B &y: y.v = 6
                       ^^^
        }
```

**An or-pattern must still cover every variant**

```metall
{
    enum Color U8 = red | green | blue

    let c = Color.red
    match c {
        case Color.red or Color.green: 1
    }
}
```

```error
test.met:5:5: non-exhaustive match: missing variant Color.blue
        let c = Color.red
        match c {
        ^
            case Color.red or Color.green: 1
        }
        ^
    }
```

**An or-pattern may not name one variant twice**

```metall
{
    enum Color U8 = red | green | blue

    let c = Color.red
    match c {
        case Color.red or Color.red: 1
        else: 0
    }
}
```

```error
test.met:6:14: duplicate variant Color.red in or-pattern
        match c {
            case Color.red or Color.red: 1
                 ^^^^^^^^^
            else: 0
```

**A union or-pattern may not name one variant twice**

```metall
{
    union Foo = Int | Bool | Str

    let x = Foo(1)
    match x {
        case Int or Int: 1
        else: 0
    }
}
```

```error
test.met:6:21: duplicate match arm for variant Int
        match x {
            case Int or Int: 1
                        ^^^
            else: 0
```

**A pattern naming a type that does not exist does not hide the other arms**

`Pair` does not exist, so the arm that names it dispatches on nothing. Every
arm is still written beside the others, and each body is a block of its own, so
the two names that do not exist in them are reported exactly as they would be
in the two branches of an `if`.

```metall module
union U = Pair | Int

fun first(u U) Int {
    match u {
        case Pair p: no_such_name()
        else: other_missing()
    }
}

fun main() void {
}
```

```error
test.met:1:11: unknown type: Pair
    union U = Pair | Int
              ^^^^
    

test.met:5:14: unknown type: Pair
        match u {
            case Pair p: no_such_name()
                 ^^^^
            else: other_missing()

test.met:5:22: unknown identifier: no_such_name
        match u {
            case Pair p: no_such_name()
                         ^^^^^^^^^^^^
            else: other_missing()

test.met:6:15: unknown identifier: other_missing
            case Pair p: no_such_name()
            else: other_missing()
                  ^^^^^^^^^^^^^
        }
```

**A subject with no type does not hide the arms written under it**

`Nope` does not exist, so there is no union to dispatch on and no arm can name
a variant of it. The bodies are written here all the same and each reports what
is wrong inside it.

```metall module
fun f(x Nope) Int {
    match x {
        case Str s: no_such_name()
        else: other_missing()
    }
}

fun main() void {
}
```

```error
test.met:1:9: unknown type: Nope
    fun f(x Nope) Int {
            ^^^^
        match x {

test.met:3:21: unknown identifier: no_such_name
        match x {
            case Str s: no_such_name()
                        ^^^^^^^^^^^^
            else: other_missing()

test.met:4:15: unknown identifier: other_missing
            case Str s: no_such_name()
            else: other_missing()
                  ^^^^^^^^^^^^^
        }
```

**A redundant else is reported and its body is still read**

`Int` and `Str` are every variant of `Foo`, so the else can never run and is
reported. It is written here, so the name in it is reported too.

```metall
{
    union Foo = Int | Str

    let x = Foo(1)
    match x {
        case Int: 1
        case Str: 2
        else: no_such_name()
    }
}
```

```error
test.met:5:5: else is not allowed in a match on Foo; it is exhaustive
        let x = Foo(1)
        match x {
        ^
            case Int: 1
            case Str: 2
            else: no_such_name()
        }
        ^
    }

test.met:8:15: unknown identifier: no_such_name
            case Str: 2
            else: no_such_name()
                  ^^^^^^^^^^^^
        }
```

**An enum arm naming a variant of another enum does not hide the other arms**

`Color.red` is not a variant of `Shade`, so that arm dispatches on nothing.
Both bodies are read, so the two names that do not exist are reported.

```metall
{
    enum Color U8 = red | green
    enum Shade U8 = light | dark

    let s = Shade.light
    match s {
        case Color.red: no_such_name()
        else: other_missing()
    }
}
```

```error
test.met:7:14: Color.red is not a variant of Shade
        match s {
            case Color.red: no_such_name()
                 ^^^^^^^^^
            else: other_missing()

test.met:7:25: unknown identifier: no_such_name
        match s {
            case Color.red: no_such_name()
                            ^^^^^^^^^^^^
            else: other_missing()

test.met:8:15: unknown identifier: other_missing
            case Color.red: no_such_name()
            else: other_missing()
                  ^^^^^^^^^^^^^
        }
```

## When with a subject

A `when` with a subject compares it with the constants each arm lists. The
subject is anything `==` compares except an enum, a pattern is a constant of
the subject's type, and an integer also takes a range of them.

**An Int is compared with the values of each arm**

```metall
{
    let n = 2
    when n {
        case 1: "one"
        case 2 or 3: "few"
        else: "many"
    }
}
```

```error
```

**A Str is a subject**

```metall
{
    let verb = "GET"
    when verb {
        case "GET" or "HEAD": 1
        case "PUT": 2
        else: 0
    }
}
```

```error
```

**A `[]U8` is compared with byte literals**

```metall
{
    let verb = b"GET"
    when verb {
        case b"GET": 1
        else: 0
    }
}
```

```error
```

**A Float is a subject**

```metall
{
    let ratio = 0.5
    when ratio {
        case 0.5: 1
        else: 0
    }
}
```

```error
```

**`true` and `false` exhaust a Bool, which then takes no else**

```metall
{
    let done = true
    when done {
        case true: 1
        case false: 0
    }
}
```

```error
```

**A range takes every integer between its bounds**

```metall
{
    let n = 15
    when n {
        case 0..10: 1
        case 10..=20: 2
        else: 0
    }
}
```

```error
```

**A character range on a U8 is a range of U8**

```metall
{
    let c = U8(113)
    when c {
        case 'a'..='z' or 'A'..='Z': 1
        case '_': 2
        else: 0
    }
}
```

```error
```

**A character range on a Rune is a range of Rune**

```metall
{
    let r = 'q'
    when r {
        case 'a'..'z': 1
        else: 0
    }
}
```

```error
```

**A pattern may be arithmetic on literals**

```metall
{
    let n = 16
    when n {
        case 1 << 4: 1
        case -1: 2
        else: 0
    }
}
```

```error
```

**A literal pattern takes the subject's type**

`200` fits a `U8`, so it is one here.

```metall
{
    let n = U8(200)
    when n {
        case 200: 1
        else: 0
    }
}
```

```error
```

**An arm with an `if` does not use its value up**

`3` may be taken again after `case 3 if n > 100`, because that arm falls
through when its `if` is false.

```metall
{
    let n = 3
    when n {
        case 3 if n > 100: 1
        case 3: 2
        else: 0
    }
}
```

```error
```

**Ranges may overlap, and so may a range and a value**

The first arm that takes a value wins, so `5` and `0..10` reach their own arms
and `5..20` gets what is left.

```metall
{
    let n = 7
    when n {
        case 5: 1
        case 0..10: 2
        case 5..20: 3
        else: 0
    }
}
```

```error
```

**A `when` on an Int requires an else**

```metall
{
    let n = 2
    when n {
        case 1: "one"
    }
}
```

```error
test.met:3:5: non-exhaustive when on Int: an else arm is required
        let n = 2
        when n {
        ^
            case 1: "one"
        }
        ^
    }
```

**A `when` on a Bool must take both values**

```metall
{
    let done = true
    when done {
        case true: 1
    }
}
```

```error
test.met:3:5: non-exhaustive when: missing false
        let done = true
        when done {
        ^
            case true: 1
        }
        ^
    }
```

**An else after `true` and `false` is not allowed**

```metall
{
    let done = true
    when done {
        case true: 1
        case false: 0
        else: 2
    }
}
```

```error
test.met:3:5: else is not allowed in a when on Bool: true and false cover it
        let done = true
        when done {
        ^
            case true: 1
            case false: 0
            else: 2
        }
        ^
    }
```

**A value is taken by one arm only**

```metall
{
    let n = 2
    when n {
        case 1: "one"
        case 1: "uno"
        else: "many"
    }
}
```

```error
test.met:5:14: duplicate when arm for 1
            case 1: "one"
            case 1: "uno"
                 ^
            else: "many"
```

**A value is written once in an arm**

```metall
{
    let n = 2
    when n {
        case 2 or 2: "two"
        else: "many"
    }
}
```

```error
test.met:4:19: duplicate when arm for 2
        when n {
            case 2 or 2: "two"
                      ^
            else: "many"
```

**A Str is taken by one arm only**

```metall
{
    let verb = "GET"
    when verb {
        case "GET": 1
        case "GET": 2
        else: 0
    }
}
```

```error
test.met:5:14: duplicate when arm for "GET"
            case "GET": 1
            case "GET": 2
                 ^^^^^
            else: 0
```

**A pattern must be a constant**

```metall module
fun f(n Int, m Int) Int {
    when n {
        case 1 + m: 1
        else: 0
    }
}

fun main() void {}
```

```error
test.met:3:14: when pattern must be a constant
        when n {
            case 1 + m: 1
                 ^^^^^
            else: 0
```

**A pattern must have the subject's type**

```metall
{
    let n = U8(1)
    when n {
        case "a": 1
        else: 0
    }
}
```

```error
test.met:4:14: when pattern type mismatch: expected U8, got Str
        when n {
            case "a": 1
                 ^^^
            else: 0
```

**A literal pattern must fit the subject's type**

```metall
{
    let n = U8(1)
    when n {
        case 300: 1
        else: 0
    }
}
```

```error
test.met:4:14: literal 300 out of range for U8
        when n {
            case 300: 1
                 ^^^
            else: 0
```

**A range needs an integer to range over**

```metall
{
    let ratio = 0.5
    when ratio {
        case 0.0..1.0: 1
        else: 0
    }
}
```

```error
test.met:4:14: a range pattern needs an integer type, got Float
        when ratio {
            case 0.0..1.0: 1
                 ^^^^^^^^
            else: 0
```

**A range must hold a value**

```metall
{
    let n = 5
    when n {
        case 9..3: 1
        case 4..4: 2
        else: 0
    }
}
```

```error
test.met:4:14: range pattern 9..3 holds no value
        when n {
            case 9..3: 1
                 ^^^^
            case 4..4: 2

test.met:5:14: range pattern 4..4 holds no value
            case 9..3: 1
            case 4..4: 2
                 ^^^^
            else: 0
```

**A range's bounds must be constants**

```metall module
fun f(n Int, m Int) Int {
    when n {
        case 1..1 + m: 1
        else: 0
    }
}

fun main() void {}
```

```error
test.met:3:17: when pattern must be a constant
        when n {
            case 1..1 + m: 1
                    ^^^^^
            else: 0
```

**A pattern and a range's bound may be a module-level constant**

```metall module
let limit = 10

fun f(n Int) Int {
    when n {
        case 0..limit: 1
        case limit: 2
        case limit + 1: 3
        else: 0
    }
}

fun main() void {}
```

```error
```

**An array is a subject, and its pattern an array written out**

```metall
{
    let pair = [1, 2]
    when pair {
        case [2, 3]: 1
        case [1, 2]: 2
        else: 0
    }
}
```

```error
```

**A slice is a subject**

A subslice of an array literal is how a slice is written out.

```metall module
fun f(s []Int) Int {
    when s {
        case [1][..]: 1
        case [1, 2][..]: 2
        else: 0
    }
}

fun main() void {}
```

```error
```

**An array pattern is taken by one arm only**

```metall
{
    let pair = [1, 2]
    when pair {
        case [1, 2]: 1
        case [1, 2]: 2
        else: 0
    }
}
```

```error
test.met:5:14: duplicate when arm for [1, 2]
            case [1, 2]: 1
            case [1, 2]: 2
                 ^^^^^^
            else: 0
```

**A type is no pattern**

A `when` compares, and a type is nothing to compare with. Telling variants
apart by their type is what `match` does.

```metall
{
    let n = 42
    when n {
        case Int: 1
        else: 0
    }
}
```

```error
test.met:4:14: Int is a type, not a value
        when n {
            case Int: 1
                 ^^^
            else: 0
```

**An enum is matched, not compared**

`match` checks that every variant has an arm. A `when` on an enum would
compare the same values and check nothing.

```metall module
enum Color U8 = red | green

fun f(c Color) Int {
    when c {
        case Color.red: 1
        else: 0
    }
}

fun main() void {}
```

```error
test.met:4:10: when expression must not be an enum, got Color: match covers its variants
    fun f(c Color) Int {
        when c {
             ^
            case Color.red: 1
```

**A subject is something `==` compares**

```metall
{
    struct Point { x Int y Int }
    let p = Point(1, 2)
    when p {
        case Point(1, 2): 1
        else: 0
    }
}
```

```error
test.met:4:10: when expression must be a type `==` compares, got Point
        let p = Point(1, 2)
        when p {
             ^
            case Point(1, 2): 1
```

**The arms of a `when` with a broken subject are still read**

The subject offers nothing to hold a pattern to, but every arm is still an
expression of its own and reports what is wrong inside it.

```metall
{
    when nowhere {
        case 1 if missing: lost
        else: gone
    }
}
```

```error
test.met:2:10: unknown identifier: nowhere
    {
        when nowhere {
             ^^^^^^^
            case 1 if missing: lost

test.met:3:19: unknown identifier: missing
        when nowhere {
            case 1 if missing: lost
                      ^^^^^^^
            else: gone

test.met:3:28: unknown identifier: lost
        when nowhere {
            case 1 if missing: lost
                               ^^^^
            else: gone

test.met:4:15: unknown identifier: gone
            case 1 if missing: lost
            else: gone
                  ^^^^
        }
```

**The arms agree on a type the way the branches of an `if` do**

```metall
{
    let n = 2
    let s = when n {
        case 1: "one"
        else: 2
    }
}
```

```error
test.met:5:15: branch type mismatch: expected Str, got Int
            case 1: "one"
            else: 2
                  ^
        }
```

## Arrays and slices

**A subslice of a call result is immutable**

An array a call produced sits in storage of its own, which the binding does
not own, so a slice of it cannot be written through. An array written out at
the `let` lives in that binding's own storage, so slicing that one is fine.

```metall
{
    fun arr() [4]Int { [1, 2, 3, 4] }
    mut sut = arr()[..]
    sut[0] = 99
}
```

```error
test.met:4:5: cannot assign to element of immutable array or slice
        mut sut = arr()[..]
        sut[0] = 99
        ^^^^^^
    }
```

**A parameter may be an array of a fixed length**

```metall
fun foo(a [5]Int) void {}
```

```error
```

**Two `[5]Int` are one type and `[6]Int` is another**

```metall
fun foo(a [5]Int, b [5]Int, c [6]Int) void { _ = [1, 2, 3, 4, 5]}
```

```error
```

**Array literal**

```metall
[1, 2, 3]
```

```error
```

**Index read**

```metall
{
    let x = [1, 2, 3]
    x[1]
}
```

```error
```

**Index write**

```metall
{
    mut x = [1, 2, 3]
    x[1] = 5
}
```

```error
```

**Subslice array lo..hi**

```metall
{
    let x = [1, 2, 3]
    x[0..2]
}
```

```error
```

**Subslice array lo..=hi**

```metall
{
    let x = [1, 2, 3]
    x[0..=2]
}
```

```error
```

**Subslice array ..hi**

```metall
{
    let x = [1, 2, 3]
    x[..2]
}
```

```error
```

**Subslice array lo..**

```metall
{
    let x = [1, 2, 3]
    x[1..]
}
```

```error
```

**Array len**

```metall
{
    let x = [1, 2, 3]
    x.len
}
```

```error
```

**A length cannot be assigned to**

```metall
{
    mut x = [1, 2, 3]
    x.len = 5
}
```

```error
test.met:3:5: cannot assign to this expression
        mut x = [1, 2, 3]
        x.len = 5
        ^^^^^
    }
```

**Slice index read**

```metall
{
    let @myalloc = Arena()
    let x = unsafe @myalloc.slice_uninit.<Int>(3)
    x[1]
}
```

```error
```

**Slice index write**

```metall
{
    let @myalloc = Arena()
    let x = unsafe @myalloc.slice_uninit.<Int>(3)
    x[1] = 5
}
```

```error
```

**Slice len**

```metall
{
    let @myalloc = Arena()
    let x = unsafe @myalloc.slice_uninit.<Int>(3)
    x.len
}
```

```error
```

**Slice as fun param**

```metall
{
    let @a = Arena()
    fun foo(s []Int) Int { s[0] }

    let x = unsafe @a.slice_uninit.<Int>(3)
    foo(x)
}
```

```error
```

**Slice as fun param and return**

```metall
{
    let @a = Arena()
    fun foo(s []Int) []Int { s }

    let x = unsafe @a.slice_uninit.<Int>(3)
    foo(x)
}
```

```error
```

**Struct with slice field**

```metall
{
    let @a = Arena()
    struct Foo { one []Int }

    let s = unsafe @a.slice_uninit.<Int>(3)
    let x = Foo(s)
    x.one[0]
}
```

```error
```

**Ref to slice**

```metall
{
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(3)
    &x
}
```

```error
```

**Slice index through ref**

```metall
{
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(3)
    let y = &x
    y[0]
}
```

```error
```

**Slice len through ref**

```metall
{
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(3)
    let y = &x
    y.len
}
```

```error
```

**Mut ref slice index write**

```metall
{
    let @a = Arena()
    mut x = unsafe @a.slice_uninit.<Int>(3)
    let y = &mut x
    y[0] = 42
}
```

```error
```

**`@a.slice_uninit` gives a mutable slice**

```metall
{
    let @a = Arena()
    unsafe @a.slice_uninit.<Int>(5)
}
```

```error
```

**A `let` holding a mutable slice still writes its elements**

```metall
{
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(3)
    x[0] = 5
}
```

```error
```

**Subslice mut array**

```metall
{
    mut x = [1, 2, 3]
    x[0..2]
}
```

```error
```

**Subslice mut slice**

```metall
{
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(5)
    x[1..3]
}
```

```error
```

**Subslice mut slice through mut ref**

```metall
{
    let @a = Arena()
    mut x = unsafe @a.slice_uninit.<Int>(5)
    let y = &mut x
    y[1..3]
}
```

```error
```

**Subslice mut slice through immutable ref**

```metall
{
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(5)
    let y = &x
    y[1..3]
}
```

```error
```

**Subslice through ref**

```metall
{
    let x = [1, 2, 3]
    let y = &x
    y[0..2]
}
```

```error
```

**`[]` takes its type from the element type it fills**

```metall
{
    let @a = Arena()
    let x = @a.slice.<[]Int>(2, [])
}
```

```error
```

**`[]` takes its type from the binding assigned to**

```metall
{
    let @a = Arena()
    mut x = unsafe @a.slice_uninit.<Int>(3)
    x = []
}
```

```error
```

**`[]` takes its type from the parameter**

```metall
{
    fun foo(s []Int) void {}
    foo([])
}
```

```error
```

**`[]` takes its type from the field**

```metall
{
    struct Foo { items []Int }
    Foo([])
}
```

```error
```

**`[]` may be the default a slice is filled with**

```metall
{
    let @a = Arena()
    let x = @a.slice.<[]Int>(3, [])
}
```

```error
```

**An array of arrays is written `[3][4]Int`**

```metall
fun foo(a [3][4]Int) void {}
```

```error
```

**A slice of slices is written `[][]Int`**

```metall
fun foo(a [][]Int) void {}
```

```error
```

**An array of slices is written `[3][]Int`**

```metall
fun foo(a [3][]Int) void {}
```

```error
```

**Array fill construction infers the element type from the value**

```metall
[4 of U8(42)]
```

```error
```

**A `[4]U8` annotation gives an array literal's elements their type**

```metall
{
    let a [4]U8 = [1, 2, 3, 4]
    _ = a
}
```

```error
```

**A `[4]U8` annotation gives a fill construction its element type**

```metall
{
    let a [4]U8 = [4 of 1]
    _ = a
}
```

```error
```

**A field's type gives the fill construction written for it its element type**

```metall module
struct A { a [4]U8 }
fun f() void {
    let x = A([4 of 1])
    _ = x
}
```

```error
```

**A `[]U8` annotation gives a sliced array literal's elements their type**

```metall
let bytes []U8 = [1, 2, 3][..]
```

```error
```

**A `[]U8` annotation gives a sliced fill construction its element type**

```metall
let zeros []U8 = [4 of 0][..]
```

```error
```

**A `[]U8` parameter gives the sliced array literal written for it its element type**

```metall module
fun sum(bytes []U8) void {}

fun main() void {
    sum([1, 2, 3][..])
}
```

```error
```

**A literal in a sliced array must fit the element type**

```metall
let bytes []U8 = [1, 300][..]
```

```error
test.met:1:22: literal 300 out of range for U8
    let bytes []U8 = [1, 300][..]
                         ^^^
```

**An array literal is not a slice, whatever its elements are**

```metall
let bytes []U8 = [1, 2]
```

```error
test.met:1:18: type mismatch: expected []U8, got [2]U8
    let bytes []U8 = [1, 2]
                     ^^^^^^
```

**A subslice may fill an optional slice**

```metall
{
    let bytes = [U8(5), 6][..]
    let tail ?[]U8 = bytes[1..]
}
```

```error
```

**`unsafe [3 uninit Int]` leaves the elements unwritten**

```metall
unsafe [3 uninit Int]
```

```error
```

**An array's length is part of its type**

```metall
{
    let x [5]Int = [6 of 3]
    _ = x
}
```

```error
test.met:2:20: type mismatch: expected [5]Int, got [6]Int
    {
        let x [5]Int = [6 of 3]
                       ^^^^^^^^
        _ = x
```

**Uninitialized array requires unsafe**

```metall
[3 uninit Int]
```

```error
test.met:1:1: uninitialized array requires unsafe: write [N of v] to fill it
    [3 uninit Int]
    ^^^^^^^^^^^^^^
```

**Uninitialized array with an unknown element type still requires unsafe**

Leaving the elements unwritten is what `unsafe` is there for, and that is
read off the `[N uninit T]` form, not off `T`. Naming a type that does not
exist does not excuse the missing keyword, so both are reported.

```metall
[3 uninit Nope]
```

```error
test.met:1:11: unknown type: Nope
    [3 uninit Nope]
              ^^^^
test.met:1:1: uninitialized array requires unsafe: write [N of v] to fill it
    [3 uninit Nope]
    ^^^^^^^^^^^^^^^
```

**Unsafe applies only to an uninitialized array**

```metall
unsafe [3 of Int(5)]
```

```error
test.met:1:8: unsafe applies only to an uninitialized array [N uninit T]
    unsafe [3 of Int(5)]
           ^^^^^^^^^^^^^
```

**A fill value is checked even where `unsafe` does not belong**

`unsafe` belongs to `[N uninit T]`, which leaves the elements unwritten, and
`[3 of Nope(1)]` writes all three, so there is nothing here for the keyword to
allow. The fill value is written out all the same, so `Nope` is reported too.

```metall
unsafe [3 of Nope(1)]
```

```error
test.met:1:8: unsafe applies only to an uninitialized array [N uninit T]
    unsafe [3 of Nope(1)]
           ^^^^^^^^^^^^^^
test.met:1:14: unknown type: Nope
    unsafe [3 of Nope(1)]
                 ^^^^
```

**Every element of an array literal is checked, whatever the first one turned out to be**

The first element gives the array its element type, and `Nope` gives it none.
The rest are written out all the same, so `Other` is reported where it stands
rather than waiting for the first element to be fixed.

```metall
{
    [Nope(1), Other(2)]
}
```

```error
test.met:2:6: unknown type: Nope
    {
        [Nope(1), Other(2)]
         ^^^^
    }

test.met:2:15: unknown type: Other
    {
        [Nope(1), Other(2)]
                  ^^^^^
    }
```

**Only an array or a slice may be indexed**

```metall
{
    let x = 123
    x[0]
}
```

```error
test.met:3:5: not an array or slice: Int
        let x = 123
        x[0]
        ^
    }
```

**Only an array or a slice may be indexed, and a fun value is neither whatever it takes**

`g` is a fun value however `Nope` turns out, so both messages are reported.

```metall module
fun f(g fun(Nope) Int) Int {
    g[0]
}

fun main() void {
}
```

```error
test.met:1:13: unknown type: Nope
    fun f(g fun(Nope) Int) Int {
                ^^^^
        g[0]

test.met:2:5: not an array or slice: fun(Nope) Int
    fun f(g fun(Nope) Int) Int {
        g[0]
        ^
    }
```

**What stands between the brackets is checked whatever is being indexed**

`zs` is bound to nothing, so nothing is indexed here. The index and the range
are expressions written on their own, so the names inside them are reported
too, and `zs` is reported once for each line that names it.

```metall
{
    zs[Nope(1)]
    zs[Other(2)..3]
}
```

```error
test.met:2:5: unknown identifier: zs
    {
        zs[Nope(1)]
        ^^
        zs[Other(2)..3]

test.met:2:8: unknown type: Nope
    {
        zs[Nope(1)]
           ^^^^
        zs[Other(2)..3]

test.met:3:5: unknown identifier: zs
        zs[Nope(1)]
        zs[Other(2)..3]
        ^^
    }

test.met:3:8: unknown type: Other
        zs[Nope(1)]
        zs[Other(2)..3]
           ^^^^^
    }
```

**An index must be an Int**

```metall
{
    let x = [1, 2, 3]
    x["hello"]
}
```

```error
test.met:3:7: index type mismatch: expected Int, got Str
        let x = [1, 2, 3]
        x["hello"]
          ^^^^^^^
    }
```

**Only an array or a slice may be subsliced**

```metall
{
    let x = 123
    x[0..1]
}
```

```error
test.met:3:5: not an array or slice: Int
        let x = 123
        x[0..1]
        ^
    }
```

**A subslice bound must be an Int**

```metall
{
    let x = [1, 2, 3]
    x["a"..2]
}
```

```error
test.met:3:7: range bound must be Int, got Str
        let x = [1, 2, 3]
        x["a"..2]
          ^^^
    }
```

**A slice has only the members the language gives it**

```metall
{
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(3)
    x.foo
}
```

```error
test.met:4:5: unknown field or member: foo on []mut Int
        let x = unsafe @a.slice_uninit.<Int>(3)
        x.foo
        ^^^^^
    }
```

**The members a slice has do not depend on its element type**

Every slice has the same members whatever it holds, and `nonsense` is not one
of them, so both messages are reported.

```metall module
fun f(xs []Nope) Int {
    xs.nonsense
}

fun main() void {
}
```

```error
test.met:1:12: unknown type: Nope
    fun f(xs []Nope) Int {
               ^^^^
        xs.nonsense

test.met:2:5: unknown field or member: nonsense on []Nope
    fun f(xs []Nope) Int {
        xs.nonsense
        ^^^^^^^^^^^
    }
```

**An array has only the members the language gives it**

```metall
{
    let x = [1, 2, 3]
    x.foo
}
```

```error
test.met:3:5: unknown field or member: foo on [3]Int
        let x = [1, 2, 3]
        x.foo
        ^^^^^
    }
```

**`[]` with nothing to take its element type from does not compile**

```metall
[]
```

```error
test.met:1:1: cannot infer type of empty slice []
    []
    ^^
```

**Mut binding of array literal subslice is mutable**

```metall
{
    mut sut = [3, 2, 4, 1][..]
    sut[0] = 99
}
```

```error
```

**Mut binding of array construction subslice is mutable**

```metall
{
    mut sut = [4 of Int(0)][..]
    sut[0] = 99
}
```

```error
```

**Rebinding immutable slice param to mut does not make it mutable**

```metall
{
    fun foo(s []Int) void {
        mut s2 = s
        s2[0] = 99
    }
}
```

```error
test.met:4:9: cannot assign to element of immutable array or slice
            mut s2 = s
            s2[0] = 99
            ^^^^^
        }
```

**A mut binding of a bytes literal may be given another**

```metall
{
    mut a = b"abc"
    a = b"xyz"
}
```

```error
```

**The bytes of a bytes literal cannot be written**

```metall
{
    mut a = b"abc"
    a[0] = U8(99)
}
```

```error
test.met:3:5: cannot assign to element of immutable array or slice
        mut a = b"abc"
        a[0] = U8(99)
        ^^^^
    }
```

## References

A reference borrows storage. `&mut` coerces to `&`, never the other way.

**A `&` may be bound to a name**

```metall
{
    let x = 5
    let y = &x
    y
}
```

```error
```

**A `&mut` may be bound to a name**

```metall
{
    mut x = 5
    let y = &mut x
    y
}
```

```error
```

**A mut binding may hold a `&`**

```metall
{
    let x = 5
    mut y = &x
    y
}
```

```error
```

**A `&` may borrow a mut binding**

```metall
{
    mut x = 5
    mut y = &x
    y
}
```

```error
```

**A field may be borrowed**

```metall
{
    struct Foo { one Int }

    let x = Foo(42)
    let y = &x.one
    y
}
```

```error
```

**A field of a field may be borrowed**

```metall
{
    struct Bar { one Int }
    struct Foo { bar Bar }

    let x = Foo(Bar(1))
    let y = &x.bar.one
    y
}
```

```error
```

**A dereference may be borrowed again**

```metall
{
    mut x = 5
    let y = &mut x
    let z = &y.*
    z
}
```

```error
```

**A field of a mut binding may be borrowed `&mut`**

```metall
{
    struct Foo { one Int }

    mut x = Foo(42)
    let y = &mut x.one
    y
}
```

```error
```

**Deref**

```metall
{
    let x = 5
    let y = &x
    y.*
}
```

```error
```

**A field may be read while a reference to the struct is bound**

```metall
{
    struct Foo { one Str }

    let x = Foo("hello")
    let y = &x
    x.one
}
```

```error
```

**Deref assign**

```metall
{
    mut x = 1
    mut y = &mut x
    y.* = 321
}
```

```error
```

**Nested deref assign**

```metall
{
    mut x = 1
    mut y = &mut x
    mut z = &mut y
    y.* = 123
    z.*.* = 321
}
```

```error
```

**A `&mut` parameter may be written through**

```metall
{
    fun foo(a &mut Int) void { a.* = 321 }
    mut x = 123
    foo(&mut x)
}
```

```error
```

**A `&` of a mut binding fills a `&Int` parameter**

```metall
{
    fun foo(a &Int) void {}
    mut x = 123
    foo(&x)
}
```

```error
```

**A `&` of a mut binding fills a `&Int` field**

```metall
{
    struct Foo { one &Int }
    mut x = 1
    let y = Foo(&x)
}
```

```error
```

**A function may hand back a reference it was given**

```metall
{
    fun foo(a &Int) &Int { a }
    let x = 123
    foo(&x)
}
```

```error
```

**A `&mut` held in a field may be written through**

```metall
{
    struct Foo { one &mut Int }

    mut x = 1
    let y = Foo(&mut x)
    y.one.* = 42
}
```

```error
```

**A `&mut` field may be given another reference**

```metall
{
    struct Foo { one &mut Int }

    mut x = 1
    mut y = 2
    mut z = Foo(&mut x)
    z.one = &mut y
    z.one.* = 99
}
```

```error
```

**An immutable slice takes a more permissive element**

Nothing can be written through an immutable slice, so reading its elements at
a narrower type is safe however deep it sits. `[]mut Int` reads as `[]Int`,
and so does a slice of them.

```metall
{
    let @a = Arena()
    let buf = unsafe @a.slice_uninit.<Int>(8)

    fun take(x [][]Int) Int { 1 }

    _ = take([buf][..])
}
```

```error
```

**An immutable slice takes a more permissive reference element**

```metall
{
    mut x = 123

    fun take(a []&Int) Int { 1 }

    _ = take([&mut x][..])
}
```

```error
```

**A mutable slice's element type must match exactly**

```metall
{
    mut x = 1
    mut arr = [&mut x]
    let s = arr[..]
    let s2 []mut &Int = s
}
```

```error
test.met:5:25: type mismatch: expected []mut &Int, got []mut &mut Int
        let s = arr[..]
        let s2 []mut &Int = s
                            ^
    }
```

**What a `&mut` points at must match exactly**

```metall
{
    mut x = 1
    mut r = &mut x
    let rr &mut &Int = &mut r
}
```

```error
test.met:4:24: type mismatch: expected &mut &Int, got &mut &mut Int
        mut r = &mut x
        let rr &mut &Int = &mut r
                           ^^^^^^
    }
```

**A `&` cannot be bound where a `&mut` is declared**

```metall
{
    let x = 1
    let y &mut Int = &x
}
```

```error
test.met:3:22: type mismatch: expected &mut Int, got &Int
        let x = 1
        let y &mut Int = &x
                         ^^
    }
```

**`.*` needs a reference to dereference**

```metall
{
    let x = 5
    x.*
}
```

```error
test.met:3:5: cannot dereference Int
        let x = 5
        x.*
        ^^^
    }
```

**A `&` cannot be written through with `.*`**

```metall
{
    let x = 5
    let y = &x
    y.* = 321
}
```

```error
test.met:4:5: cannot assign through dereference: expected mutable reference, got &Int
        let y = &x
        y.* = 321
        ^^^
    }
```

**A value does not fill a `&` parameter on its own**

```metall
{
    fun foo(a &Int) void {}
    let x = 123
    foo(x)
}
```

```error
test.met:4:9: type mismatch: expected &Int, got Int
        let x = 123
        foo(x)
            ^
    }
```

**A `&mut` cannot borrow a let binding**

```metall
{
    let x = 123
    let y = &mut x
}
```

```error
test.met:3:18: cannot borrow x mutably: it is immutable
        let x = 123
        let y = &mut x
                     ^
    }
```

**A `&mut` cannot borrow a let binding whose declared type does not exist**

`Nope` does not exist, so nothing says what `x` holds. What may be borrowed
mutably is read off the binding instead, and `x` is a `let`.

```metall
{
    let x Nope = 123
    let y = &mut x
}
```

```error
test.met:2:11: unknown type: Nope
    {
        let x Nope = 123
              ^^^^
        let y = &mut x

test.met:3:18: cannot borrow x mutably: it is immutable
        let x Nope = 123
        let y = &mut x
                     ^
    }
```

**A `&mut` of a value whose type does not exist is still a mutable reference**

`Nope` does not exist, so nothing says what `h` holds. `&mut h` is written
`&mut` whatever it points at, so `r` is a mutable reference: a write through it
and another `&mut` taken out of it are both allowed, and the name is the only
thing reported.

```metall
{
    mut h = Nope(1)
    let r = &mut h
    r.data = 2
    let p = &mut r.data
}
```

```error
test.met:2:13: unknown type: Nope
    {
        mut h = Nope(1)
                ^^^^
        let r = &mut h
```

**A `&` does not fill a `&mut` field**

```metall
{
    struct Foo { one &mut Int }
    let x = 123
    let y = Foo(&x)
}
```

```error
test.met:4:17: type mismatch: expected &mut Int, got &Int
        let x = 123
        let y = Foo(&x)
                    ^^
    }
```

**A `&mut` field cannot be assigned a `&`**

```metall
{
    struct Foo { one &mut Int }

    mut x = 1
    mut y = 2
    mut z = Foo(&mut x)
    z.one = &y
}
```

```error
test.met:7:13: type mismatch: expected &mut Int, got &Int
        mut z = Foo(&mut x)
        z.one = &y
                ^^
    }
```

**A `&mut` parameter is a binding like any other and cannot be assigned**

`&x` is a `&Int` where `a` is declared `&mut Int`, and a parameter is an
immutable binding, so both are reported.

```metall
{
    fun foo(a &mut Int) void {
        mut x = 1
        a = &x
    }
}
```

```error
test.met:4:13: type mismatch: expected &mut Int, got &Int
            mut x = 1
            a = &x
                ^^
        }

test.met:4:9: cannot assign to immutable a
            mut x = 1
            a = &x
            ^
        }
```

## Reading through a `&` or a `[]T`

What is read from an immutable place is immutable too. A `[]mut T` becomes a
`[]T`, and a `&mut T` becomes a `&T`.

**The elements of a `[]mut T` field cannot be written through a `&` to the struct**

```metall module
struct View {
    items []mut Int
}

fun foo(v &View) void {
    v.items[0] = 1
}
```

```error
test.met:6:5: cannot assign to element of immutable array or slice
    fun foo(v &View) void {
        v.items[0] = 1
        ^^^^^^^^^^
    }
```

**A `[]mut T` field read through a `&` cannot be passed as a `[]mut T`**

```metall module
struct View {
    items []mut Int
}

fun fill(items []mut Int) void { }

fun foo(v &View) void {
    fill(v.items)
}
```

```error
test.met:8:10: type mismatch: expected []mut Int, got []Int
    fun foo(v &View) void {
        fill(v.items)
             ^^^^^^^
    }
```

**A `&mut T` field cannot be written through a `&` to the struct**

```metall module
struct View {
    count &mut Int
}

fun foo(v &View) void {
    v.count.* = 1
}
```

```error
test.met:6:5: cannot assign through dereference: expected mutable reference, got &Int
    fun foo(v &View) void {
        v.count.* = 1
        ^^^^^^^^^
    }
```

**A field of a nested struct cannot be written through a `&` to the outer struct**

```metall module
struct View {
    items []mut Int
}

struct Outer {
    view View
}

fun foo(o &Outer) void {
    o.view.items[0] = 1
}
```

```error
test.met:10:5: cannot assign to element of immutable array or slice
    fun foo(o &Outer) void {
        o.view.items[0] = 1
        ^^^^^^^^^^^^^^^
    }
```

**A `[]mut T` field cannot be written through an element of a `[]T`**

```metall module
struct View {
    items []mut Int
}

fun foo(views []View) void {
    views[0].items[0] = 1
}
```

```error
test.met:6:5: cannot assign to element of immutable array or slice
    fun foo(views []View) void {
        views[0].items[0] = 1
        ^^^^^^^^^^^^^^^^^
    }
```

**A `&&mut T` cannot be written through**

```metall module
fun foo(r &&mut Int) void {
    r.*.* = 1
}
```

```error
test.met:2:5: cannot assign through dereference: expected mutable reference, got &Int
    fun foo(r &&mut Int) void {
        r.*.* = 1
        ^^^^^
    }
```

**The mutable fields of a `let`, a parameter and a `&mut` can be written through**

A `let` or a parameter only protects the value it holds. What a reference in
that value points at is a different place.

```metall module
struct View {
    items []mut Int
    count &mut Int
}

fun foo(param View, ref &mut View) void {
    let v = param
    v.items[0] = 1
    v.count.* = 1
    param.items[0] = 1
    param.count.* = 1
    ref.items[0] = 1
    ref.count.* = 1
}
```

```error
```

## Allocators

An arena is an `@`-bound allocator. Everything it hands out lives as long as
the arena does.

**An arena is bound with `let @a = Arena()`**

```metall
let @myalloc = Arena()
```

```error
```

**`@a.new` puts a struct in the arena and hands back a reference**

```metall
{
    let @myalloc = Arena()
    struct Foo { one Str }

    let x = @myalloc.new.<Foo>(Foo("hello"))
    x
}
```

```error
```

**An arena may be passed to an `@`-parameter**

```metall
{
    fun foo(@a Arena) void {}
    let @a = Arena()
    foo(@a)
}
```

```error
```

**An arena allocation may be the block's result**

```metall
{
    let @a = Arena()
    struct Bar { one Str }
    @a.new.<Bar>(Bar("hello"))
}
```

```error
```

**`unsafe @a.slice_uninit.<Int>(5)` gives a slice with nothing written**

```metall
{
    let @a = Arena()
    unsafe @a.slice_uninit.<Int>(5)
}
```

```error
```

**A struct may have an `@`-field holding an arena**

```metall
{
    struct Foo { @myalloc Arena }
    let @myalloc = Arena()
    let x = Foo(@myalloc)
}
```

```error
```

**An arena reached through a field allocates like any other**

```metall
{
    struct Foo { one Str }
    struct Bar { @myalloc Arena }

    let @myalloc = Arena()
    let x = Bar(@myalloc)
    let y = x.@myalloc.new.<Foo>(Foo("hello"))
}
```

```error
```

**`@a.slice` fills every element with the value given**

```metall
{
    let @a = Arena()
    @a.slice.<Int>(5, 42)
}
```

```error
```

**An arena bound under any name allocates the same way**

```metall
{
    let @myalloc = Arena()
    @myalloc.slice.<Int>(5, 42)
}
```

```error
```

**An uninitialized slice may be bound to a name**

```metall
{
    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Int>(5)
}
```

```error
```

**A slice of structs may be left uninitialized**

```metall
{
    struct Foo {
        one Int
        two Int
    }

    let @a = Arena()
    let x = unsafe @a.slice_uninit.<Foo>(3)
}
```

```error
```

**A slice of Bool may be filled with false**

```metall
{
    let @a = Arena()
    let x = @a.slice.<Bool>(5, false)
}
```

```error
```

**An `@`-binding may be bound to another `@`-binding**

```metall
{
    let @a = Arena()
    let @b = @a
}
```

```error
```

**An `@`-binding may be bound to an arena read out of a field**

```metall
{
    struct Foo { @a Arena }
    fun get(f &Foo) void { let @b = f.@a }
}
```

```error
```

**An `@`-binding must be given an allocator**

```metall
let @x = 42
```

```error
test.met:1:10: allocator binding '@x' must be initialized with an allocator, got Int
    let @x = 42
             ^^
```

**An @-binding holds no allocator when it is given a reference, whatever it refers to**

`p` is a reference however `Nope` turns out, and a reference is not an
allocator, so both messages are reported.

```metall module
fun f(p &Nope) void {
    let @a = p
}

fun main() void {
}
```

```error
test.met:1:10: unknown type: Nope
    fun f(p &Nope) void {
             ^^^^
        let @a = p

test.met:2:14: allocator binding '@a' must be initialized with an allocator, got &Nope
    fun f(p &Nope) void {
        let @a = p
                 ^
    }
```

**Giving `Arena()` an argument is an error, and the argument is still checked**

`Arena` takes no arguments, which is the first report. `nope` does not exist
and is reported as well: what is written inside an argument is checked whatever
it is an argument of.

```metall module
fun main() void {
    let @a = Arena(nope)
}
```

```error
test.met:2:14: expected 0 arguments, got 1
    fun main() void {
        let @a = Arena(nope)
                 ^^^^^^^^^^^
    }

test.met:2:20: unknown identifier: nope
    fun main() void {
        let @a = Arena(nope)
                       ^^^^
    }
```

**Passing `Arena()` as an argument is an error**

```metall module
fun fill(@a Arena) void {}

fun main() void {
    fill(Arena())
}
```

```error
test.met:4:10: an arena cannot be created without a name: write `let @name = Arena()`
    fun main() void {
        fill(Arena())
             ^^^^^^^
    }
```

**Building a struct from `Arena()` is an error**

```metall module
struct Holder {
    @a Arena
    n Int
}

fun main() void {
    let h = Holder(Arena(), 1)
}
```

```error
test.met:7:20: an arena cannot be created without a name: write `let @name = Arena()`
    fun main() void {
        let h = Holder(Arena(), 1)
                       ^^^^^^^
    }
```

**`Arena()` on the right side of `and` is an error**

`fill(Arena())` is an error here like anywhere else. This is the form the rule
is there for: the right side of `and` runs only when `c` holds. An arena
created there would be destroyed at the end of `skip` also when it was never
created.

```metall module
fun fill(@a Arena) Bool {
    true
}

fun skip(c Bool) void {
    _ = c and fill(Arena())
}

fun main() void {}
```

```error
test.met:6:20: an arena cannot be created without a name: write `let @name = Arena()`
    fun skip(c Bool) void {
        _ = c and fill(Arena())
                       ^^^^^^^
    }
```

**`Arena()` inside a larger initializer of `let @a` is an error**

The `Arena()` in the `if` branch is an error. Only an `Arena()` that is the
whole initializer of a `let` gets a name, and the initializer of `@a` is the
`if`.

```metall module
fun pick(c Bool) void {
    let @b = Arena()
    let @a = if c { Arena() } else { @b }
}

fun main() void {}
```

```error
test.met:3:21: an arena cannot be created without a name: write `let @name = Arena()`
        let @b = Arena()
        let @a = if c { Arena() } else { @b }
                        ^^^^^^^
    }
```

**`let x = Arena()` is an error about the name alone**

`x` has to be written `@x`, and that is the only report. The `Arena()` is the
whole initializer of a `let`, so it is not reported as an arena without a name
on top.

```metall module
fun main() void {
    let x = Arena()
}
```

```error
test.met:2:5: allocators must be bound to an @-identifier (e.g. `let @x = ...`)
    fun main() void {
        let x = Arena()
        ^^^^^^^^^^^^^^^
    }
```

**`let x ?Arena = Arena()` is an error about the name alone**

`x` has to be written `@x`, and that is the only report. The telling part is
the annotation: an `Arena` fits a `?Arena` like every value fits its optional,
so `Arena()` is not reported as a type mismatch in front of the real error.

```metall module
fun main() void {
    let x ?Arena = Arena()
}
```

```error
test.met:2:5: allocators must be bound to an @-identifier (e.g. `let @x = ...`)
    fun main() void {
        let x ?Arena = Arena()
        ^^^^^^^^^^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:2:12: an arena cannot be a type argument
    fun main() void {
        let x ?Arena = Arena()
               ^^^^^
    }
```

**`let @sub = @a.arena()` creates an arena inside `@a`**

`@sub` is an `Arena` like `@a`. It is passed to an `@`-parameter here, and it
has a sub-arena of its own.

```metall module
fun fill(@a Arena) void {}

fun main() void {
    let @a = Arena()
    let @sub = @a.arena()
    let @nested = @sub.arena()
    fill(@nested)
}
```

```error
```

**An arena reached through a field may have a sub-arena**

```metall module
struct Holder {
    @a Arena
}

fun split(h &Holder) void {
    let @sub = h.@a.arena()
}

fun main() void {}
```

```error
```

**Passing `@a.arena()` as an argument is an error**

```metall module
fun fill(@a Arena) void {}

fun main() void {
    let @a = Arena()
    fill(@a.arena())
}
```

```error
test.met:5:10: a sub-arena cannot be created without a name: write `let @name = @a.arena()`
        let @a = Arena()
        fill(@a.arena())
             ^^^^^^^^^^
    }
```

**Building a struct from `@a.arena()` is an error**

```metall module
struct Holder {
    @a Arena
}

fun main() void {
    let @a = Arena()
    let h = Holder(@a.arena())
}
```

```error
test.met:7:20: a sub-arena cannot be created without a name: write `let @name = @a.arena()`
        let @a = Arena()
        let h = Holder(@a.arena())
                       ^^^^^^^^^^
    }
```

**`@a.arena()` as the result of a block is an error**

Only an `@a.arena()` that is the whole initializer of a `let` gets a name. The
initializer of `@sub` is the block.

```metall module
fun main() void {
    let @a = Arena()
    let @sub = {
        @a.arena()
    }
}
```

```error
test.met:4:9: a sub-arena cannot be created without a name: write `let @name = @a.arena()`
        let @sub = {
            @a.arena()
            ^^^^^^^^^^
        }
```

**Allocating from `@a.arena()` without a name for it is an error**

```metall module
fun main() void {
    let @a = Arena()
    let x = @a.arena().new(1)
}
```

```error
test.met:3:13: a sub-arena cannot be created without a name: write `let @name = @a.arena()`
        let @a = Arena()
        let x = @a.arena().new(1)
                ^^^^^^^^^^
    }
```

**`let x = @a.arena()` is an error about the name alone**

```metall module
fun main() void {
    let @a = Arena()
    let x = @a.arena()
}
```

```error
test.met:3:5: allocators must be bound to an @-identifier (e.g. `let @x = ...`)
        let @a = Arena()
        let x = @a.arena()
        ^^^^^^^^^^^^^^^^^^
    }
```

**Giving `@a.arena()` an argument is an error**

```metall module
fun main() void {
    let @a = Arena()
    let @sub = @a.arena(1024)
}
```

```error
test.met:3:16: expected 0 arguments, got 1
        let @a = Arena()
        let @sub = @a.arena(1024)
                   ^^^^^^^^^^^^^^
    }
```

**`@a.arena` without a call is an error**

```metall module
fun main() void {
    let @a = Arena()
    let make = @a.arena
}
```

```error
test.met:3:16: `arena` cannot be used as a value: write `let @name = @a.arena()`
        let @a = Arena()
        let make = @a.arena
                   ^^^^^^^^
    }
```

**A reference to an arena cannot have a sub-arena**

```metall module
fun split(r &Arena) void {
    let @sub = r.arena()
}

fun main() void {}
```

```error
test.met:2:16: type mismatch: expected Allocator, got &Allocator
    fun split(r &Arena) void {
        let @sub = r.arena()
                   ^
    }
```

```error:self-host
test.met:1:14: an arena cannot be the target of a reference
    fun split(r &Arena) void {
                 ^^^^^
        let @sub = r.arena()
```

**A struct may have a method `arena` of its own**

The result of `p.arena()` is an `Int`, so it needs no `@`-name, and it may stand
anywhere.

```metall module
struct Plot {
    n Int
}

fun Plot.arena(p Plot) Int {
    p.n
}

fun main() void {
    let p = Plot(1)
    let n = p.arena()
    let m = p.arena() + 1
}
```

```error
```

**Allocator must be bound to an @-identifier**

```metall
{
    let @a = Arena()
    let x = @a
}
```

```error
test.met:3:5: allocators must be bound to an @-identifier (e.g. `let @x = ...`)
        let @a = Arena()
        let x = @a
        ^^^^^^^^^^
    }
```

**An @-parameter whose type does not exist is reported once**

`Aren` does not exist, and that is the whole story. Whether `@a` holds an
allocator is read off its type, and there is no type here to read it off, so
`Aren` might have been one.

```metall module
fun use_it(@a Aren) void {
}

fun main() void {}
```

```error
test.met:1:15: unknown type: Aren
    fun use_it(@a Aren) void {
                  ^^^^
    }
```

**An @-binding whose initializer names nothing is still bound**

`Nope` does not exist, and that is all there is to say about the initializer.
`@a` is not reported a second time for holding no allocator. The name is bound
all the same, so `@a.slice` below is not reported as an unknown name, and the
closure still has to name `@a` in its capture list.

```metall module
fun main() void {
    let @a = Nope()
    _ = @a.slice.<Int>(1, 0)
    _ = fun() void { @a }
}
```

```error
test.met:2:14: unknown type: Nope
    fun main() void {
        let @a = Nope()
                 ^^^^
        _ = @a.slice.<Int>(1, 0)

test.met:4:22: cannot reference "@a" from outer scope
        _ = @a.slice.<Int>(1, 0)
        _ = fun() void { @a }
                         ^^
    }
```

**An @-identifier cannot be a module-level binding**

An allocator lives as long as the function that made it, and a module has no
such scope, so there is nowhere for `@a` to end.

```metall module
let @a = Arena()

fun main() void {}
```

```error
test.met:1:1: an @-identifier is only valid inside a function
    let @a = Arena()
    ^^^^^^^^^^^^^^^^
```

```error:self-host
test.met:1:1: an @-identifier is only valid inside a function
    let @a = Arena()
    ^^^^^^
```

**An allocator cannot be a module-level constant either**

Dropping the `@` does not help: what cannot live at module level is the
allocator, not the spelling.

```metall module
let a = Arena()

fun main() void {}
```

```error
test.met:1:1: an allocator cannot be a module-level constant: create it inside a function
    let a = Arena()
    ^^^^^^^^^^^^^^^
```

**A module-level `let a ?Arena = Arena()` is an error about the allocator alone**

The allocator at module level is the only report. `Arena()` fits the declared
`?Arena`, so there is no type mismatch in front of it.

```metall module
let a ?Arena = Arena()

fun main() void {}
```

```error
test.met:1:1: an allocator cannot be a module-level constant: create it inside a function
    let a ?Arena = Arena()
    ^^^^^^^^^^^^^^^^^^^^^^
```

```error:self-host
test.met:1:8: an arena cannot be a type argument
    let a ?Arena = Arena()
           ^^^^^
```

**Allocator param must be an @-identifier**

```metall
{ fun foo(a Arena) void {} }
```

```error
test.met:1:11: allocator 'a' must be bound to an @-identifier
    { fun foo(a Arena) void {} }
              ^^^^^^^
```

**@-identifier param must be an allocator**

```metall
{ fun foo(@x Int) void {} }
```

```error
test.met:1:11: @-identifier '@x' must hold an allocator, got Int
    { fun foo(@x Int) void {} }
              ^^^^^^
```

**@-identifier struct field must be an allocator**

```metall
{ struct Foo { @x Int } }
```

```error
test.met:1:16: @-identifier '@x' must hold an allocator, got Int
    { struct Foo { @x Int } }
                   ^^^^^^
```

**Optional allocator must be bound to an @-identifier**

```metall
{ fun foo(maybe ?Arena) void {} }
```

```error
test.met:1:11: allocator 'maybe' must be bound to an @-identifier
    { fun foo(maybe ?Arena) void {} }
              ^^^^^^^^^^^^
```

```error:self-host
test.met:1:18: an arena cannot be a type argument
    { fun foo(maybe ?Arena) void {} }
                     ^^^^^
```

**@-identifier may hold an optional or result allocator**

```metall
{ fun foo(@maybe ?Arena, @res !Arena) void {} }
```

```error
```

```error:self-host
test.met:1:19: an arena cannot be a type argument
    { fun foo(@maybe ?Arena, @res !Arena) void {} }
                      ^^^^^
```

**An @-identifier has to be bound like any other name**

```metall
{
    struct Foo { one Str }
    let x = @myalloc.new.<Foo>(Foo("hello"))
}
```

```error
test.met:3:13: unknown identifier: @myalloc
        struct Foo { one Str }
        let x = @myalloc.new.<Foo>(Foo("hello"))
                ^^^^^^^^
    }
```

**A slice's length must be an Int**

```metall
{
    let @a = Arena()
    unsafe @a.slice_uninit.<Int>("hello")
}
```

```error
test.met:3:34: type mismatch: expected Int, got Str
        let @a = Arena()
        unsafe @a.slice_uninit.<Int>("hello")
                                     ^^^^^^^
    }
```

**A slice's fill value must have the element type**

```metall
{
    let @a = Arena()
    @a.slice.<Int>(5, "hello")
}
```

```error
test.met:3:23: type mismatch: expected Int, got Str
        let @a = Arena()
        @a.slice.<Int>(5, "hello")
                          ^^^^^^^
    }
```

**A function cannot return an allocator**

`Arena` is not a return type a function may have, so `foo` is left with none,
which is why the empty body is not also reported for producing no `Arena`.

```metall
fun foo() Arena { }
```

```error
test.met:1:11: cannot return an allocator from a function
    fun foo() Arena { }
              ^^^^^
```

```error:self-host
test.met:1:17: type mismatch: expected Arena, got void
    fun foo() Arena { }
                    ^^^
```

**A body is still checked when the return type is an error**

`make` is left with no return type, so its last line is compared against
nothing and `@a` is not reported. The misspelled name above it has
nothing to do with the return type and is reported like any other.

```metall module
fun make() Arena {
    let n = mising_size
    let @a = Arena()
    @a
}
```

```error
test.met:1:12: cannot return an allocator from a function
    fun make() Arena {
               ^^^^^
        let n = mising_size

test.met:2:13: unknown identifier: mising_size
    fun make() Arena {
        let n = mising_size
                ^^^^^^^^^^^
        let @a = Arena()
```

```error:self-host
test.met:2:13: unknown identifier: mising_size
    fun make() Arena {
        let n = mising_size
                ^^^^^^^^^^^
        let @a = Arena()
```

## Format strings

An f-string is a call chain into a StrWriter, so its holes type like
ordinary arguments.

**Format string is a Str**

```metall fullprelude
{
    let @a = Arena()
    let x = 1
    f"x is {x}".build(@a)
}
```

```error
```

**Bytes format string is a byte slice**

```metall fullprelude
{
    let @a = Arena()
    let x = 1
    fb"x is {x}".build(@a)
}
```

```error
```

**A format specifier dispatches to fmt_ext, resolving named arguments by name**

```metall module fullprelude
struct Hex { v Int }

fun Hex.fmt_ext(h Hex, sw &mut StrWriter, base Int, upper Bool) void {
    sw.write(h.v)
}

fun show(h Hex, @a Arena) Str {
    f"x={h:upper=true, base=16}".build(@a)
}
```

```error
```

**An interpolated value must satisfy HasFmt**

```metall module fullprelude
struct Point { x Int  y Int }

fun show(p Point, @a Arena) Str {
    f"point {p}".build(@a)
}
```

```error
test.met:4:14: type test.Point does not satisfy shape HasFmt: missing method fmt
    fun show(p Point, @a Arena) Str {
        f"point {p}".build(@a)
                 ^
    }
```

**A format specifier needs an fmt_ext on the type it formats**

```metall module fullprelude
struct Point { x Int  y Int }

fun show(p Point, @a Arena) Str {
    f"p={p:base=16}".build(@a)
}
```

```error
test.met:4:10: unknown field or member: fmt_ext on Point
    fun show(p Point, @a Arena) Str {
        f"p={p:base=16}".build(@a)
             ^
    }
```

## Unsafe

The `unsafe` keyword at a call is how the site takes on the obligations an
unsafe function puts on it, so the keyword and the declaration have to agree
in both directions.

**the unsafe keyword and the callee must agree**

Calling an unsafe function without the keyword is an error, because nothing
would mark the site a reader has to check. Writing the keyword on a call that
needs none is an error too: a keyword that appears where nothing is unsafe
trains readers to skip over it.

```metall module
unsafe fun poke(n Int) Int { n }

fun safe_one() Int { 1 }

fun main() void {
    DebugIntern.print_int(poke(1))
    DebugIntern.print_int(unsafe poke(2))
    DebugIntern.print_int(unsafe safe_one())
}
```

```error
test.met:6:27: calling unsafe function requires the unsafe keyword
    fun main() void {
        DebugIntern.print_int(poke(1))
                              ^^^^^^^
        DebugIntern.print_int(unsafe poke(2))

test.met:8:34: unsafe keyword can only be used on unsafe functions
        DebugIntern.print_int(unsafe poke(2))
        DebugIntern.print_int(unsafe safe_one())
                                     ^^^^^^^^^^
    }
```

**The keyword is still demanded when a parameter type does not exist**

Whether a call needs the keyword is read off the word `unsafe` in front of the
declaration, which is written there whatever the parameter types turn out to
be. Both calls are held to it exactly as they would be without the typos, and
the typos are separate things to fix.

```metall module
unsafe fun poke(n Nope) Int { 1 }

fun safe_one(k Nope) Int { 1 }

fun main() void {
    DebugIntern.print_int(poke(1))
    DebugIntern.print_int(unsafe safe_one(1))
}
```

```error
test.met:1:19: unknown type: Nope
    unsafe fun poke(n Nope) Int { 1 }
                      ^^^^
    

test.met:3:16: unknown type: Nope
    
    fun safe_one(k Nope) Int { 1 }
                   ^^^^
    

test.met:6:27: calling unsafe function requires the unsafe keyword
    fun main() void {
        DebugIntern.print_int(poke(1))
                              ^^^^^^^
        DebugIntern.print_int(unsafe safe_one(1))

test.met:7:34: unsafe keyword can only be used on unsafe functions
        DebugIntern.print_int(poke(1))
        DebugIntern.print_int(unsafe safe_one(1))
                                     ^^^^^^^^^^^
    }
```

**An unsafe function called through a binding still needs the keyword**

```metall module
extern fun abs(n I32) I32
fun main() void {
    let f = abs
    _ = f(I32(-5))
}
```

```error
test.met:4:9: calling unsafe function requires the unsafe keyword
        let f = abs
        _ = f(I32(-5))
            ^^^^^^^^^^
    }
```

**The keyword on a call through a binding is enough**

```metall module
extern fun abs(n I32) I32
fun main() void {
    let f = abs
    let r = unsafe f(I32(-5))
    _ = r
}
```

```error
```

**Cannot pass an unsafe function where a safe one is expected**

```metall module
extern fun abs(n I32) I32
fun apply(f fun(I32) I32, x I32) I32 {
    f(x)
}
fun main() void {
    _ = apply(abs, I32(-5))
}
```

```error
test.met:6:15: type mismatch: expected fun(I32) I32, got unsafe sync fun(I32) I32
    fun main() void {
        _ = apply(abs, I32(-5))
                  ^^^
    }
```

**A generic unsafe function is unsafe at every type argument**

```metall module
unsafe fun id<T>(x T) T {
    x
}
fun main() void {
    _ = id(5)
}
```

```error
test.met:5:9: calling unsafe function requires the unsafe keyword
    fun main() void {
        _ = id(5)
            ^^^^^
    }
```

**Extern function requires unsafe to call**

```metall module
extern fun foo() Int
fun main() void { _ = foo() }
```

```error
test.met:2:23: calling unsafe function requires the unsafe keyword
    extern fun foo() Int
    fun main() void { _ = foo() }
                          ^^^^^
```

## Noescape

`noescape` binds a reference to the call it crosses. Two things about it hold
from the written form alone: the annotation sits on a type a reference can
reach, and it does not split one fun type into two. Whether a body keeps the
promise is lifetime analysis, not typing.

**noescape on a reference parameter is accepted**

```metall
{
    fun read(x noescape &Int) Int { x.* }
}
```

```error
```

**noescape is meaningless on a parameter no reference can reach**

```metall
{
    fun first(n noescape Int) Int { n }
}
```

```error
test.met:2:15: noescape is meaningless on a parameter that cannot carry a reference
    {
        fun first(n noescape Int) Int { n }
                  ^^^^^^^^^^^^^^
    }
```

**noescape is meaningless on a return type no reference can reach**

```metall
{
    fun first(x Int) noescape Int { x }
}
```

```error
test.met:2:31: noescape is meaningless on a return type that cannot carry a reference
    {
        fun first(x Int) noescape Int { x }
                                  ^^^
    }
```

**noescape on a type parameter is accepted**

A type parameter may be bound to a reference, so the annotation is not
meaningless on the declaration.

```metall module
fun keep<T>(x noescape T) void {}

fun main() void {
    keep.<Int>(1)
}
```

```error
```

**noescape inside a written fun type follows the same rule**

A fun type is held to the same rule wherever it is written: a reference has to
be able to reach the annotated type. A type parameter may be bound to one, so
`fun(noescape T) Int` passes.

```metall module
fun keep<T>(f fun(noescape T) Int) Int { 0 }

fun apply(f fun(noescape &Int) Int) Int {
    let x = 42
    f(&x)
}

fun main() void {
    DebugIntern.print_int(apply(fun[](v &Int) Int { v.* }))
}
```

```error
```

**noescape on the Int parameter of a fun-typed parameter is meaningless**

```metall module
fun apply(f fun(noescape Int) Int) Int { f(1) }

fun main() void {
    DebugIntern.print_int(apply(fun[](n Int) Int { n }))
}
```

```error
test.met:1:26: noescape is meaningless on a parameter that cannot carry a reference
    fun apply(f fun(noescape Int) Int) Int { f(1) }
                             ^^^
    
```

**noescape on the Int return of a fun-typed field is meaningless**

```metall module
struct Holder { f fun(&Int) noescape Int }

fun main() void {
    DebugIntern.print_int(1)
}
```

```error
test.met:1:38: noescape is meaningless on a return type that cannot carry a reference
    struct Holder { f fun(&Int) noescape Int }
                                         ^^^
    
```

**noescape on the Bool parameter of a fun-typed let is meaningless**

```metall module
fun main() void {
    let f fun(noescape Bool) Int = fun[](b Bool) Int { 1 }
    DebugIntern.print_int(f(true))
}
```

```error
test.met:2:24: noescape is meaningless on a parameter that cannot carry a reference
    fun main() void {
        let f fun(noescape Bool) Int = fun[](b Bool) Int { 1 }
                           ^^^^
        DebugIntern.print_int(f(true))
```

**noescape is not reported on a struct whose field has no known type**

`Chain` stores a `Chain`, so it has no size, and `Nope` does not exist. Each is
reported where it is written. What either `next` should have been is not
known, so neither is whether `noescape` on a `Chain` or a `Lost` confines
anything, and nothing more is reported.

```metall module
struct Chain {
    next Chain
}

struct Lost {
    next Nope
}

fun walk(c noescape Chain, l noescape Lost) void {}
```

```error
test.met:2:5: recursive type Chain has infinite size; break the cycle with a reference (`&` or `?&`)
    struct Chain {
        next Chain
        ^^^^^^^^^^
    }

test.met:6:10: unknown type: Nope
    struct Lost {
        next Nope
             ^^^^
    }
```

**A plain function cannot stand where a noescape parameter is expected**

`noescape` on a parameter is a promise BY the function. Whoever holds the
expected type relies on it, so a function that promises nothing cannot stand
there, however well behaved its body happens to be.

```metall module
fun read(x &Int) Int { x.* }

fun apply(f fun(noescape &Int) Int) Int {
    let x = 42
    f(&x)
}

fun main() void {
    DebugIntern.print_int(apply(read))
}
```

```error
test.met:9:33: type mismatch: expected fun(noescape &Int) Int, got sync fun(&Int) Int
    fun main() void {
        DebugIntern.print_int(apply(read))
                                    ^^^^
    }
```

**a noescape function is accepted where a plain fun type is expected**

The other direction promises more than the destination requires.

```metall module
fun read(x noescape &Int) Int { x.* }

fun apply(f fun(&Int) Int) Int {
    let x = 42
    f(&x)
}

fun main() void {
    DebugIntern.print_int(apply(read))
}
```

```error
```

**a function literal adopts an expected noescape parameter**

A literal takes the annotation from the type it is written for, exactly as it
takes the expected parameter type, and is then held to it like a declaration.

```metall module
fun apply(f fun(noescape &Int) Int) Int {
    let x = 42
    f(&x)
}

fun main() void {
    DebugIntern.print_int(apply(fun[](v &Int) Int { v.* }))
}
```

```error
```

**A function literal adopts an expected noescape parameter whose type does not exist**

`with_temp` takes a `fun(noescape &mut Int) void`, so the literal written for
it promises `noescape` too, and it promises it however its own parameter type
reads. `Nope` does not exist, which is the one thing to fix.

```metall module
fun with_temp(f fun(noescape &mut Int) void) void {
    mut v = 1
    f(&mut v)
}

fun main() void {
    with_temp(fun[](inner &mut Nope) void {
    })
}
```

```error
test.met:7:32: unknown type: Nope
    fun main() void {
        with_temp(fun[](inner &mut Nope) void {
                                   ^^^^
        })
```

**a plain function is accepted where a noescape return is expected**

`noescape` on a return type is a restriction ON THE CALLER: the result must
not outlive the call. The destination's callers confine the result whatever
the function promised, so a function needing no confinement fits.

```metall module
fun get(x &Int) &Int { x }

fun apply(f fun(&Int) noescape &Int) void {}

fun main() void {
    apply(get)
}
```

```error
```

**A noescape-returning function cannot stand where a plain return is expected**

The reverse loses the restriction: callers of the destination type keep the
result past the call, which is exactly what the function said they may not
do.

```metall module
fun borrow(x &Int) noescape &Int { x }

fun apply(f fun(&Int) &Int) void {}

fun main() void {
    apply(borrow)
}
```

```error
test.met:6:11: type mismatch: expected fun(&Int) &Int, got sync fun(&Int) noescape &Int
    fun main() void {
        apply(borrow)
              ^^^^^^
    }
```

## Nostore

`nostore` on a parameter is a promise by the function: it stores nothing into
what that parameter reaches, unless the parameter brought it along itself. Like
`noescape`, the mark sits on a type that can hold a reference, and it is part
of the fun type. Whether a body keeps the promise is lifetime analysis, not
typing.

**`nostore` on a reference parameter is allowed**

```metall module
struct Box {
    r &Int
}

fun read(b nostore &mut Box) Int {
    b.r.*
}
```

```error
```

**`nostore` on a parameter that cannot hold a reference is an error**

```metall module
fun count(n nostore Int) Int {
    n
}
```

```error
test.met:1:11: nostore is meaningless on a parameter that cannot carry a reference
    fun count(n nostore Int) Int {
              ^^^^^^^^^^^^^
        n
```

**`nostore` on a parameter of a type parameter's type is allowed**

A type parameter may stand for a type that holds a reference.

```metall module
fun keep<T>(x nostore T) void {}

fun main() void {
    keep.<Int>(1)
}
```

```error
```

**`nostore` in a fun type on a parameter that cannot hold a reference is an error**

```metall module
fun apply(f fun(nostore Int) Int) Int {
    f(1)
}
```

```error
test.met:1:25: nostore is meaningless on a parameter that cannot carry a reference
    fun apply(f fun(nostore Int) Int) Int {
                            ^^^
        f(1)
```

**`nostore` on an arena is an error**

Nothing is stored into an arena itself. `fill` can only allocate new memory in
it.

```metall module
fun fill(@a nostore Arena) void {}
```

```error
```

```error:self-host
test.met:1:10: an arena cannot be nostore
    fun fill(@a nostore Arena) void {}
             ^^^^^^^^^^^^^^^^
```

**`nostore` in a fun type on an arena is an error**

```metall module
fun apply(f fun(nostore Arena) void) void {}
```

```error
```

```error:self-host
test.met:1:25: an arena cannot be nostore
    fun apply(f fun(nostore Arena) void) void {}
                            ^^^^^
```

**`nostore` in a function literal on an arena is an error**

```metall module
fun main() void {
    let fill = fun(@a nostore Arena) void {}
}
```

```error
```

```error:self-host
test.met:2:20: an arena cannot be nostore
    fun main() void {
        let fill = fun(@a nostore Arena) void {}
                       ^^^^^^^^^^^^^^^^
    }
```

**Passing a function that promises nothing where a `nostore` parameter is expected is an error**

`with_box` relies on the promise. A function that does not make it cannot be
passed, whatever its body does.

```metall module
struct Box {
    r &Int
}

fun clear(b &mut Box) void {}

fun with_box(b &mut Box, f fun(nostore &mut Box) void) void {
    f(b)
}

fun main() void {
    let zero = 0
    mut box = Box(&zero)
    with_box(&mut box, clear)
}
```

```error
test.met:14:24: type mismatch: expected fun(nostore &mut Box) void, got sync fun(&mut Box) void
        mut box = Box(&zero)
        with_box(&mut box, clear)
                           ^^^^^
    }
```

**Passing a `nostore` function where a plain fun type is expected is allowed**

The function promises more than `with_box` asks for.

```metall module
struct Box {
    r &Int
}

fun clear(b nostore &mut Box) void {}

fun with_box(b &mut Box, f fun(&mut Box) void) void {
    f(b)
}

fun main() void {
    let zero = 0
    mut box = Box(&zero)
    with_box(&mut box, clear)
}
```

```error
```

**A function literal takes `nostore` from the fun type it is written for**

The literal does not say `nostore`. It makes the promise because `with_box`
asks for it, and so it can be passed.

```metall module
struct Box {
    r &Int
}

fun with_box(b &mut Box, f fun(nostore &mut Box) void) void {
    f(b)
}

fun main() void {
    let zero = 0
    mut box = Box(&zero)
    with_box(&mut box, fun(b &mut Box) void {})
}
```

```error
```

**Passing a function that is only `nostore` where `noescape nostore` is expected is an error**

The two marks are separate promises, and `with_box` asks for both.

```metall module
struct Box {
    r &Int
}

fun clear(b nostore &mut Box) void {}

fun with_box(b &mut Box, f fun(noescape nostore &mut Box) void) void {
    f(b)
}

fun main() void {
    let zero = 0
    mut box = Box(&zero)
    with_box(&mut box, clear)
}
```

```error
test.met:14:24: type mismatch: expected fun(noescape nostore &mut Box) void, got sync fun(nostore &mut Box) void
        mut box = Box(&zero)
        with_box(&mut box, clear)
                           ^^^^^
    }
```

**`noescape nostore` on a result that holds a reference is allowed**

`nostore` on a result binds the caller, as `noescape` on a result does. The
caller stores nothing through the result that the object does not hold
already. The body of `view` promises nothing.

```metall module
struct Box {
    r &Int
}

fun view(b &mut Box) noescape nostore &mut Box {
    b
}
```

```error
```

```error:self-host
test.met:5:39: a result cannot be nostore
    
    fun view(b &mut Box) noescape nostore &mut Box {
                                          ^^^^^^^^
        b
```

**`nostore` on a result without `noescape` is an error**

A result that may leave the block of the call can be stored anywhere, and
then nothing says any more that it is `nostore`.

```metall module
struct Box {
    r &Int
}

fun view(b &mut Box) nostore &mut Box {
    b
}
```

```error
test.met:5:30: a result cannot be nostore without noescape
    
    fun view(b &mut Box) nostore &mut Box {
                                 ^^^^^^^^
        b
```

```error:self-host
test.met:5:30: a result cannot be nostore
    
    fun view(b &mut Box) nostore &mut Box {
                                 ^^^^^^^^
        b
```

**`nostore` in a fun type on a result without `noescape` is an error**

```metall module
struct Box {
    r &Int
}

fun apply(b &mut Box, f fun(&mut Box) nostore &mut Box) void {
    f(b).r = f(b).r
}
```

```error
test.met:5:47: a result cannot be nostore without noescape
    
    fun apply(b &mut Box, f fun(&mut Box) nostore &mut Box) void {
                                                  ^^^^^^^^
        f(b).r = f(b).r
```

```error:self-host
test.met:5:47: a result cannot be nostore
    
    fun apply(b &mut Box, f fun(&mut Box) nostore &mut Box) void {
                                                  ^^^^^^^^
        f(b).r = f(b).r
```

**`nostore` on the result of a function literal without `noescape` is an error**

```metall module
struct Box {
    r &Int
}

fun main() void {
    let view = fun(b &mut Box) nostore &mut Box {
        b
    }
}
```

```error
test.met:6:40: a result cannot be nostore without noescape
    fun main() void {
        let view = fun(b &mut Box) nostore &mut Box {
                                           ^^^^^^^^
            b
```

```error:self-host
test.met:6:40: a result cannot be nostore
    fun main() void {
        let view = fun(b &mut Box) nostore &mut Box {
                                           ^^^^^^^^
            b
```

**`nostore` on the result of a shape fun without `noescape` is an error**

```metall module
struct Box {
    r &Int
}

shape Viewer {
    fun Viewer.view(v Viewer, b &mut Box) nostore &mut Box
}
```

```error
test.met:6:51: a result cannot be nostore without noescape
    shape Viewer {
        fun Viewer.view(v Viewer, b &mut Box) nostore &mut Box
                                                      ^^^^^^^^
    }
```

```error:self-host
test.met:6:51: a result cannot be nostore
    shape Viewer {
        fun Viewer.view(v Viewer, b &mut Box) nostore &mut Box
                                                      ^^^^^^^^
    }
```

**`noescape nostore` on a result that cannot hold a reference is one error**

`noescape` already says that the mark is a mistake on such a type, and
`nostore` only ever stands beside it.

```metall module
fun count() noescape nostore Int {
    1
}
```

```error
test.met:1:30: noescape is meaningless on a return type that cannot carry a reference
    fun count() noescape nostore Int {
                                 ^^^
        1
```

```error:self-host
test.met:1:30: a result cannot be nostore
    fun count() noescape nostore Int {
                                 ^^^
        1
```

**Passing a function with a `nostore` result where the fun type has none is an error**

Whoever calls through `f` may store anything through the result. That is what
`view` says its callers may not do.

```metall module
struct Box {
    r &Int
}

fun view(b &mut Box) noescape nostore &mut Box {
    b
}

fun apply(b &mut Box, f fun(&mut Box) noescape &mut Box) void {}

fun main() void {
    let zero = 0
    mut box = Box(&zero)
    apply(&mut box, view)
}
```

```error
test.met:14:21: type mismatch: expected fun(&mut Box) noescape &mut Box, got sync fun(&mut Box) noescape nostore &mut Box
        mut box = Box(&zero)
        apply(&mut box, view)
                        ^^^^
    }
```

```error:self-host
test.met:5:39: a result cannot be nostore
    
    fun view(b &mut Box) noescape nostore &mut Box {
                                          ^^^^^^^^
        b
```

**Passing a function without the mark where a `nostore` result is expected is allowed**

The callers of `f` hold back more than `open` asks of them.

```metall module
struct Box {
    r &Int
}

fun open(b &mut Box) noescape &mut Box {
    b
}

fun apply(b &mut Box, f fun(&mut Box) noescape nostore &mut Box) void {}

fun main() void {
    let zero = 0
    mut box = Box(&zero)
    apply(&mut box, open)
}
```

```error
```

```error:self-host
test.met:9:56: a result cannot be nostore
    
    fun apply(b &mut Box, f fun(&mut Box) noescape nostore &mut Box) void {}
                                                           ^^^^^^^^
    
```

## Shadowed names

The minimal prelude's declarations are reached by name from constructs that
never spell them, so their names are reserved. Everything else may be
shadowed, and a diagnostic that contrasts two types of one name says which is
which.

**a declaration may not reuse a minimal-prelude name**

```metall module
struct Range { lo Int }

fun main() void {
    DebugIntern.print_int(1)
}
```

```error
test.met:1:8: reserved symbol: Range (defined in prelude)
    struct Range { lo Int }
           ^^^^^
    
```

**a mismatch between two types of one name names the module of each**

```metall module
struct Pair { a Int }

fun outer() Pair { Pair(1) }

fun main() void {
    struct Pair { b Str }
    let p Pair = outer()
    DebugIntern.print_str(p.b)
}
```

```error
test.met:7:18: type mismatch: expected Pair, got test.Pair
        struct Pair { b Str }
        let p Pair = outer()
                     ^^^^^^^
        DebugIntern.print_str(p.b)
```

**two declarations of one name in one module are told apart by location**

```metall module
fun main() void {
    struct P { a Int }
    fun makeA() P { P(1) }
    {
        struct P { b Str }
        let q P = makeA()
        DebugIntern.print_str(q.b)
    }
}
```

```error
test.met:6:19: type mismatch: expected P (test.met:5:9), got P (test.met:2:5)
            struct P { b Str }
            let q P = makeA()
                      ^^^^^^^
            DebugIntern.print_str(q.b)
```

**a program may declare a type the standard prelude also declares**

The standard prelude has an `Ordering` of its own, but only the minimal
prelude's names are reserved. In this program `Ordering` is this enum, with
these variants and this `label`.

```metall module fullprelude
enum Ordering U8 = worse | same | better

fun Ordering.label(o Ordering) Str {
    match o {
        case Ordering.worse: "worse"
        case Ordering.same: "same"
        case Ordering.better: "better"
    }
}

fun main() void {
    let text = Ordering.better.label()
}
```

```error
```

**the shadowed type's own members do not come along with the name**

The prelude's `Ordering` has a `less`, this one has `worse`, `same` and
`better`. Members belong to the type that declares them, not to its name.

```metall module fullprelude
enum Ordering U8 = worse | same | better

fun main() void {
    let o = Ordering.less
}
```

```error
test.met:4:13: unknown member: Ordering.less
    fun main() void {
        let o = Ordering.less
                ^^^^^^^^^^^^^
    }
```

**a shadowing declaration leaves the prelude's own uses alone**

`Int.cmp` was written against the prelude's `Ordering` and keeps returning
it. The program's `Ordering` is a different type that happens to share the
name, which the message says by naming the module of each.

```metall module fullprelude
enum Ordering U8 = worse | same | better

fun main() void {
    let o Ordering = 1.cmp(2)
}
```

```error
test.met:4:22: type mismatch: expected test.Ordering, got Ordering
    fun main() void {
        let o Ordering = 1.cmp(2)
                         ^^^^^^^^
    }
```

## Function literal return inference

**a `return` fixes the inferred result alongside the last expression**

A `return` yields from the literal, not from the function around it, so both
say what `apply` gets back. `a` agrees with its last expression, `b` has only
the `return` to go on, and `c` says two different things.

```metall module
fun apply<B>(f fun(Int) B) B {
    f(1)
}

fun a() Int {
    apply(fun(x) {
        if x > 0 {
            return 7
        }
        8
    })
}

fun b() Int {
    apply(fun(x) {
        return 7
    })
}

fun c() Int {
    let s = apply(fun(x) {
        if x > 0 {
            return 999
        }
        "text"
    })
    0
}

fun main() void {}
```

```error
test.met:23:13: branch type mismatch: expected Str, got Int
            if x > 0 {
                return 999
                ^^^^^^^^^^
            }
```

## Never

`never` is the type of an expression that does not finish, because control
leaves instead: `panic`, `return`, `break`, `continue`, and a call to anything
declared `never`. No value ever has the type. In every other way it is an
ordinary type, so it needs no rule of its own beyond that.

**A branch that leaves drops out and the other branch gives the type**

```metall
{
    fun f(c Bool) Int { if c { 1 } else { panic("gone") } }
    fun g(c Bool) Int { if c { panic("gone") } else { 2 } }
    fun h(c Bool) Int { if c { return 1 } else { return 2 } }
}
```

```error
```

**A body may be nothing but a panic or a call that never comes back**

```metall
{
    fun f() Int { panic("gone") }
    fun g() never { panic("gone") }
    fun h() Int { g() }
}
```

```error
```

**Calling an expression that never arrives calls nothing**

`boom()` leaves before it can yield a fun, so nothing is called and no
argument is ever reached. An argument is written here all the same, so what is
wrong inside one is still reported.

```metall
{
    fun boom() never { panic("gone") }
    fun a() void { boom()(42) }
    fun b() void { boom()(nowhere) }
}
```

```error
test.met:4:27: unknown identifier: nowhere
        fun a() void { boom()(42) }
        fun b() void { boom()(nowhere) }
                              ^^^^^^^
    }
```

A value that never arrives has no operators, so it cannot be called.

```error:self-host
test.met:3:20: cannot call never
        fun boom() never { panic("gone") }
        fun a() void { boom()(42) }
                       ^^^^^^
        fun b() void { boom()(nowhere) }
```

**A binding may take an expression that never arrives**

Nothing reaches either binding, so neither holds a value and neither can.
Naming the type changes nothing: `never` describes the expression either way.

```metall
{
    fun a() void { let x = panic("gone") }
    fun b() void { let y never = panic("gone") }
}
```

```error
```

**`never` cannot be used as a value**

```metall
{
    fun a() void {
        let x = never
    }
}
```

```error
test.met:3:17: never is a type, not a value
        fun a() void {
            let x = never
                    ^^^^^
        }
```

**A match whose arms all leave has type never**

```metall
{
    union Foo = Str | Int
    fun f(v Foo) Int {
        let y = match v {
            case Str: return 1
            case Int: return 2
        }
    }
}
```

```error
```

**A `for` without a condition and without a `break` can end a function that returns a value**

```metall module
fun foo(n Int) Int {
    mut i = 0
    for {
        i += 1
        if i == n { return i }
    }
}
```

```error
```

**A `for` with a `break` cannot end a function that returns a value**

```metall module
fun foo(n Int) Int {
    for {
        if n == 1 { break }
    }
}
```

```error
test.met:2:5: type mismatch: expected Int, got void
    fun foo(n Int) Int {
        for {
        ^
            if n == 1 { break }
        }
        ^
    }
```

**A `break` of an inner loop does not end the `for` around it**

```metall module
fun foo() Int {
    for {
        for { break }
    }
}
```

```error
```

**A `for` with a condition cannot end a function that returns a value, even if the condition is `true`**

```metall module
fun foo() Int {
    for true {}
}
```

```error
test.met:2:5: type mismatch: expected Int, got void
    fun foo() Int {
        for true {}
        ^^^^^^^^^^^
    }
```

**Code after a `for` without a condition and without a `break` is unreachable**

```metall module
fun foo() void {
    for {}
    foo()
}
```

```error
test.met:3:5: unreachable code
        for {}
        foo()
        ^^^^^
    }
```

**never can only be the type of a block's last expression**

Wherever control leaves, the statement after it is not reached. That holds
however the leaving is written, so `never` can only ever be the type of the
last expression of a block: anywhere earlier, what follows is dead.

```metall
{
    fun a() Int { panic("gone")  1 }
    fun b() Int { return 1  2 }
    fun c() Int { let x = panic("gone")  1 }
}
```

```error
test.met:2:34: unreachable code
    {
        fun a() Int { panic("gone")  1 }
                                     ^
        fun b() Int { return 1  2 }

test.met:3:29: unreachable code
        fun a() Int { panic("gone")  1 }
        fun b() Int { return 1  2 }
                                ^
        fun c() Int { let x = panic("gone")  1 }

test.met:4:42: unreachable code
        fun b() Int { return 1  2 }
        fun c() Int { let x = panic("gone")  1 }
                                             ^
    }
```

**A return leaves whatever value it was written with**

A `return` leaves the function because it is a `return`. What it hands back
is a separate matter, so what follows it is unreachable even when the value
names nothing.

```metall
{
    fun f() Int {
        return missing_name
        1
    }
}
```

```error
test.met:3:16: unknown identifier: missing_name
        fun f() Int {
            return missing_name
                   ^^^^^^^^^^^^
            1

test.met:4:9: unreachable code
            return missing_name
            1
            ^
        }
```

**Nothing can follow a binding whose value never arrives**

The `match` leaves through every arm, so `y` is never bound and the `0` after
it never runs. A binding is not a place where control comes back.

```metall
{
    union Foo = Str | Int
    fun f(v Foo) Int {
        let y = match v {
            case Str: return 1
            case Int: return 2
        }
        0
    }
}
```

```error
test.met:8:9: unreachable code
            }
            0
            ^
        }
```

**never may be a type argument, and then part of the type cannot be built**

`?never` is `Option<never>`: its `Some` holds a value that cannot exist, so
`None` is the only one left. A slice of them can only ever be empty.

```metall
{
    let x ?never = None()
    let xs []never = []
}
```

```error
```

**never may be written as storage, and then nothing can build it**

A field, a parameter or a variant may say `never`. Each is simply a thing no
value fits, so `S` cannot be constructed, `f` cannot be called, and `U` can
only ever be an `Int`.

```metall
{
    struct S { x never }
    union U = Int | never
    fun f(x never) void { }
}
```

```error
```

## Shape constraints

A shape is a contract, never a name. Whether one constraint satisfies another
follows from the funs they declare and the signatures those funs have, so
two shapes that demand the same things are interchangeable however they are
declared.

**a shape cannot be the type of a value**

`Show` says what a type must provide, so it has no layout and nothing can
hold one: neither the parameter `s` of `peek` nor the field `s` of `Holder`.
A value reaches a shape by constraining a type parameter, `<T Show>`. The
`Show` written inside `Show`'s own contract is not reported: there the name
means whichever type is satisfying the shape.

```metall module
shape Show {
    fun Show.show(s Show) Int
}

fun peek(s Show) Int { 1 }

struct Holder {
    s Show
}

fun main() void {}
```

```error
test.met:8:7: Show is a shape, so it constrains a type parameter (`<T Show>`) rather than typing a value
    struct Holder {
        s Show
          ^^^^
    }

test.met:5:12: Show is a shape, so it constrains a type parameter (`<T Show>`) rather than typing a value
    
    fun peek(s Show) Int { 1 }
               ^^^^
```

**a shape's contract names its own shape and no other**

`Show`'s contract may spell `Show`, which stands for whichever type is
satisfying it. `Ord` is a shape as well, and inside `Show` it stands for
nothing: `x` could hold no value, so `Ord` is reported where it is written
and `cmp` cannot be declared at all, rather than becoming a member no type
could ever provide.

```metall module
shape Ord {
    fun Ord.cmp(a Ord) Int
}

shape Show {
    fun Show.show(s Show) Int
    fun Show.cmp(x Ord) Int
}

fun main() void {}
```

```error
test.met:7:20: Ord is a shape, so it constrains a type parameter (`<T Ord>`) rather than typing a value
        fun Show.show(s Show) Int
        fun Show.cmp(x Ord) Int
                       ^^^
    }
```

**a constraint satisfies an identically shaped constraint of another name**

The self type stands in both a parameter and the receiver here, so the two
match only if each shape's mentions of its own self type line up with the
other's.

```metall module
shape Reader {
    fun Reader.read(r &Reader) Int
    fun Reader.merge(r &Reader, other &Reader) Int
}

shape Source {
    fun Source.read(r &Source) Int
    fun Source.merge(r &Source, other &Source) Int
}

struct File { fd Int }

fun File.read(f &File) Int { f.fd }

fun File.merge(f &File, other &File) Int { f.fd + other.fd }

fun via_source<T Source>(x &T) Int { x.read() }

fun via_reader<T Reader>(x &T) Int { via_source.<T>(x) }

fun main() void {
    let f = File(3)
    DebugIntern.print_int(via_reader.<File>(&f))
}
```

```error
```

**a constraint satisfies a smaller one of another name**

A shape that demands more than another still guarantees everything the other
demands.

```metall module
shape Cmp {
    pub fun Cmp.cmp(c Cmp, other Cmp) Int
}

shape CmpFmt {
    pub fun CmpFmt.cmp(c CmpFmt, other CmpFmt) Int
    pub fun CmpFmt.rank(f CmpFmt) Int
}

struct Heap<T Cmp> { data []T }

fun Heap.rank_all<U CmpFmt>(h &Heap<U>) Int { h.data.len }

fun main() void {
    DebugIntern.print_int(0)
}
```

```error
```

**a constraint of the same name but a different contract does not satisfy**

```metall module
shape Reader {
    fun Reader.read(r &Reader) Int
}

fun outer<T Reader>(x &T) Int { x.read() }

fun main() void {
    shape Reader {
        fun Reader.count(r &Reader) Int
    }
    fun inner<T Reader>(x &T) Int { outer.<T>(x) }
    DebugIntern.print_int(0)
}
```

```error
test.met:11:37: type parameter T with constraint Reader does not satisfy shape test.Reader
        }
        fun inner<T Reader>(x &T) Int { outer.<T>(x) }
                                        ^^^^^^^^^
        DebugIntern.print_int(0)
```

```error:self-host
test.met:11:37: type T does not satisfy shape Reader: missing method read
        }
        fun inner<T Reader>(x &T) Int { outer.<T>(x) }
                                        ^^^^^^^^^
        DebugIntern.print_int(0)
```

**a method satisfies a shape fun when a call can reach it**

Satisfaction is whether the method can be CALLED the way the shape promises,
not whether the two signatures are spelled alike. `T` is a `&mut Bag` in both
calls. `Bag.take` takes exactly that, and `Bag.eq` takes a `&Bag`, which a
`&mut Bag` can always be passed for.

```metall module
shape HasEq {
    pub fun HasEq.eq(a HasEq, other HasEq) Bool
}

shape Sink {
    pub fun Sink.take(s Sink, n Int) Int
}

struct Bag { n Int }

pub fun Bag.eq(b &Bag, other &Bag) Bool { b.n == other.n }

pub fun Bag.take(s &mut Bag, n Int) Int { s.n + n }

fun same<T HasEq>(a T, b T) Bool { a.eq(b) }

fun drain<T Sink>(s T) Int { s.take(1) }

fun main() void {
    mut bag = Bag(1)
    DebugIntern.print_bool(same(&mut bag, &mut bag))
    DebugIntern.print_int(drain(&mut bag))
}
```

```error
```

**A mutable slice satisfies a shape whose fun takes an immutable one**

The prelude's `Slice.eq` takes `[]U`, and a `[]mut Int` is usable wherever a
`[]Int` is read, so `[]mut Int` has the `eq` that `HasEq` promises. Only the
prelude declares `Slice`, so the prelude is where a slice gets its members.

```metall module fullprelude
fun same<T HasEq>(a T, b T) Bool { a.eq(b) }

fun main() void {
    mut items = [1, 2]
    let equal = same(items[..], items[..])
}
```

```error
```

**A constrained type parameter's value may call the shape's fun**

```metall
{
    shape Showable {
        fun Showable.show(self Showable) Str
    }
    struct Guitar {
        name Str
    }
    fun Guitar.show(g Guitar) Str { g.name }
    fun display<T Showable>(t T) Str { t.show() }

    display.<Guitar>(Guitar("Telecaster"))
}
```

```error
```

**A shape fun written on `&HasValue` is called through a `&T`**

```metall
{
    shape HasValue {
        fun HasValue.val(self &HasValue) Int
    }
    struct Foo { one Int }
    fun Foo.val(self &Foo) Int { self.one }
    fun peek<T HasValue>(t &T) Int { t.val() }

    let f = Foo(42)
    peek.<Foo>(&f)
}
```

```error
```

**A method taking `&mut` satisfies a shape fun spelled with `&`**

```metall
{
    shape HasValue {
        fun HasValue.val(self &HasValue) Int
    }
    struct Foo { one Int }
    fun Foo.val(self &Foo) Int { self.one }
    fun peek<T HasValue>(t &mut T) Int { t.val() }

    mut f = Foo(42)
    peek.<Foo>(&mut f)
}
```

```error
```

**A shape fun named on the type parameter is an ordinary function value**

`T.bump` names the fun the constraint promises without calling it. Calling
`f` later reaches the `bump` of whatever type `bump_it` was called with.

```metall
{
    shape Counter {
        fun Counter.bump(c &mut Counter) void
    }

    struct C { n Int }
    fun C.bump(c &mut C) void { c.n += 1 }

    fun bump_it<T Counter>(v &mut T) void {
        let f = T.bump
        f(v)
    }

    mut c = C(0)
    bump_it(&mut c)
}
```

```error
```

**A shape fun named on a value is an ordinary function value**

`t.get` names the same fun through a value instead of through the type
parameter. It still takes the receiver, so the call passes `t` itself.

```metall
{
    shape Source {
        fun Source.get(s Source) Str
    }

    struct Word { w Str }
    fun Word.get(s Word) Str { s.w }

    fun read<T Source>(t T) Str {
        let g = t.get
        g(t)
    }

    let x Str = read(Word("shaped"))
}
```

```error
```

```error:self-host
test.met:10:17: cannot use the method get of a value as a value: write fun[t](..) { t.get(..) }
        fun read<T Source>(t T) Str {
            let g = t.get
                    ^^^^^
            g(t)
```

**A function may constrain two type parameters with different shapes**

```metall
{
    shape HasName { fun HasName.name(self HasName) Str }
    shape HasAge { fun HasAge.age(self HasAge) Int }
    struct Foo { n Str }
    struct Bar { a Int }
    fun Foo.name(f Foo) Str { f.n }
    fun Bar.age(b Bar) Int { b.a }
    fun combine<A HasName, B HasAge>(a A, b B) Str { a.name() }

    combine.<Foo, Bar>(Foo("x"), Bar(1))
}
```

```error
```

**A shape fun may return the self type**

```metall
{
    shape Clonable {
        fun Clonable.clone(self Clonable) Clonable
    }
    struct Foo { x Int }
    fun Foo.clone(f Foo) Foo { Foo(f.x) }
    fun dup<T Clonable>(t T) T { t.clone() }

    dup.<Foo>(Foo(1))
}
```

```error
```

**A shape fun may take a second value of the self type**

```metall
{
    shape Eq {
        fun Eq.eq(self Eq, other Eq) Bool
    }
    struct Num { x Int }
    fun Num.eq(a Num, b Num) Bool { a.x == b.x }
    fun same<T Eq>(a T, b T) Bool { a.eq(b) }

    same.<Num>(Num(1), Num(1))
}
```

```error
```

**Two structs may satisfy one shape**

```metall
{
    shape Showable {
        fun Showable.show(self Showable) Str
    }
    struct A { }
    struct B { }
    fun A.show(a A) Str { "a" }
    fun B.show(b B) Str { "b" }
    fun display<T Showable>(t T) Str { t.show() }

    let x = display.<A>(A())
    display.<B>(B())
}
```

```error
```

**A shape may demand more than one fun**

```metall
{
    shape S {
        fun S.foo(self S) Int
        fun S.bar(self S) Str
    }
    struct X { }
    fun X.foo(x X) Int { 1 }
    fun X.bar(x X) Str { "x" }
    fun test<T S>(t T) Str { let n = t.foo() t.bar() }

    test.<X>(X())
}
```

```error
```

**A subset has its root's methods and satisfies shapes through them**

```metall
{
    shape Labeled {
        fun Labeled.label(self Labeled) Str
    }
    enum AppErr U32
    enum IOErr AppErr = file_not_found | broken_pipe
    fun AppErr.label(e AppErr) Str { e.debug_name }
    fun describe<T Labeled>(t T) Str { t.label() }

    _ = IOErr.file_not_found.label()
    describe.<IOErr>(IOErr.broken_pipe)
}
```

```error
```

**A subset and its root meet at the root as one type argument**

```metall
{
    shape HasRank {
        fun HasRank.outranks(e HasRank, other HasRank) Bool
    }
    enum AppErr U32
    enum IOErr AppErr = file_not_found | broken_pipe
    fun AppErr.outranks(e AppErr, other AppErr) Bool { e.tag > other.tag }
    fun check<T HasRank>(want T, got T) Bool { want.outranks(got) }

    let e AppErr = IOErr.file_not_found
    check(IOErr.file_not_found, e)
}
```

```error
```

**Two subsets of one open enum meet at their root**

`IOErr` and `NetErr` are two subsets of `AppErr`, neither of them the other.
One type parameter takes both, because what they have in common is that they
are `AppErr` values, and that is what `T` becomes.

```metall
{
    enum AppErr U32
    enum IOErr AppErr = file_not_found | broken_pipe
    enum NetErr AppErr = timeout

    fun both<T>(a T, b T) T { a }

    let x AppErr = both(IOErr.file_not_found, NetErr.timeout)
}
```

```error
```

**A union that lists `AppErr` accepts an `IOErr`**

`IOErr` is a subset of `AppErr`, so `IOErr.oops` is an `AppErr`. `U` holds an
`AppErr`, so it holds this one.

```metall module
enum AppErr U32
enum IOErr AppErr = oops

union U = AppErr | Str

fun main() void {
    let u U = IOErr.oops
}
```

```error
```

**Two subsets meet at their root whichever one comes first**

```metall
{
    enum AppErr U32
    enum IOErr AppErr = file_not_found | broken_pipe
    enum NetErr AppErr = timeout

    fun both<T>(a T, b T) T { a }

    let x AppErr = both(NetErr.timeout, IOErr.broken_pipe)
}
```

```error
```

**A type parameter satisfies its own constraint**

```metall
{
    shape Displayable {
        fun Displayable.display(self Displayable) Int
    }
    struct Foo { n Int }
    fun Foo.display(f Foo) Int { f.n }
    fun show<T Displayable>(t T) Int { t.display() }
    fun wrap<K Displayable>(k K) Int { show.<K>(k) }

    wrap.<Foo>(Foo(7))
}
```

```error
```

**A type parameter bound by a bigger shape satisfies a smaller one**

```metall
{
    shape Fmt {
        fun Fmt.fmt(self Fmt, x Int) Int
    }
    shape EqFmt {
        fun EqFmt.eq(self EqFmt, other EqFmt) Bool
        fun EqFmt.fmt(self EqFmt, x Int) Int
    }
    struct Foo { n Int }
    fun Foo.fmt(f Foo, x Int) Int { f.n + x }
    fun Foo.eq(f Foo, other Foo) Bool { true }
    fun format<T Fmt>(t T, x Int) Int { t.fmt(x) }
    fun compare_and_format<T EqFmt>(a T, b T, x Int) Int {
        if a.eq(b) { format.<T>(a, x) } else { 0 }
    }

    compare_and_format.<Foo>(Foo(1), Foo(2), 3)
}
```

```error
```

**A generic struct may satisfy a shape with a function that has no parameters**

```metall module
shape Maker {
    fun new() Maker
}
struct Box<T> { v ?T }
fun Box.new() Box<T> { Box<T>(None()) }
fun make<M Maker>() M { M.new() }
fun foo() void {
    _ = make.<Box<Int>>()
}
```

```error
```

**A struct with a value parameter may satisfy a shape with a function that has no parameters**

```metall module
shape Maker {
    fun new() Maker
}
struct Box<n Int> { v [n]U8 }
fun Box.new() Box<n> { Box<n>([n of 0]) }
fun make<M Maker>() M { M.new() }
fun foo() void {
    _ = make.<Box<4>>()
}
```

```error
```

**A shape function without a receiver is held against the type arguments of the generic struct**

```metall module
shape FromInt {
    fun of(v Int) FromInt
}
struct Box<T> { v T }
fun Box.of(v T) Box<T> { Box<T>(v) }
fun make<F FromInt>() F { F.of(7) }
fun foo() void {
    _ = make.<Box<Str>>()
}
```

```error
test.met:8:9: type test.Box<Str> does not satisfy shape FromInt: method of has signature fun(Str) test.Box<Str>, expected fun(Int) test.Box<Str>
    fun foo() void {
        _ = make.<Box<Str>>()
            ^^^^^^^^^^^^^^^
    }
```

**A generic struct may satisfy a shape**

```metall
{
    shape Displayable {
        fun Displayable.display(self Displayable) Int
    }
    struct Wrapper<T> { value T }
    fun Wrapper.display<U Displayable>(w Wrapper<U>) Int { w.value.display() }
    struct Foo { n Int }
    fun Foo.display(f Foo) Int { f.n }
    fun show<T Displayable>(t T) Int { t.display() }

    show.<Wrapper<Foo>>(Wrapper<Foo>(Foo(42)))
}
```

```error
```

**A shape may declare a type parameter**

```metall
{
    shape Seq<T> {
        fun Seq.next(it Seq) ?T
    }
    struct Counter { cur Int max Int }
    fun Counter.next(r Counter) ?Int {
        if r.cur >= r.max { return None() }
        Option(r.cur)
    }
    fun sum<T Seq<Int>>(it T) Int { 0 }

    sum.<Counter>(Counter(0, 10))
}
```

```error
```

**A shape's type parameter fixes what its fun returns**

```metall
{
    shape Seq<T> {
        fun Seq.next(it &mut Seq) ?T
    }
    struct Nums { i Int }
    fun Nums.next(n &mut Nums) ?Int { let v = n.i n.i = n.i + 1 Option(v) }
    fun first<E, T Seq<E>>(it &mut T) ?E { it.next() }

    mut n = Nums(0)
    first.<Int, Nums>(&mut n)
}
```

```error
```

**A call may take both type arguments from the argument's own type**

```metall
{
    shape Seq<T> {
        fun Seq.next(it &mut Seq) ?T
    }
    struct Nums { i Int }
    fun Nums.next(n &mut Nums) ?Int { let v = n.i n.i = n.i + 1 Option(v) }
    fun first<E, T Seq<E>>(it &mut T) ?E { it.next() }

    mut n = Nums(0)
    first(&mut n)
}
```

```error
```

**a shape may not declare one method twice**

```metall
{
    shape S {
        fun S.foo(s S) Int
        fun S.foo(s S) Str
    }
}
```

```error
test.met:4:13: symbol already defined: S.foo
            fun S.foo(s S) Int
            fun S.foo(s S) Str
                ^^^^^
        }
```

**A shape's associated type must appear somewhere in its contract**

`Item` is filled in by whichever type satisfies `Marker`, and only a signature
in the contract carries it there. `Marker` declares no funs, so nothing at a
use site would ever fix `Item`.

```metall
{
    shape Marker<Item> {}
}
```

```error
test.met:2:18: unused associated type: Item is not used by the shape contract
    {
        shape Marker<Item> {}
                     ^^^^
    }
```

**A constraint still holds at a call whose function has an unknown parameter type**

The constraint is written in the angle brackets and `tag`'s type after them,
so a typo in one leaves the other standing. `Quiet` has no `greet`, so it does
not satisfy `Greeter`, and that is what the call is reported for.

```metall module
shape Greeter {
    fun Greeter.greet(g Greeter) Str
}

struct Quiet { n Int }

fun call<G Greeter>(g G, tag Nope) Str { g.greet() }

fun main() void {
    let s = call(Quiet(1), 2)
}
```

```error
test.met:7:30: unknown type: Nope
    
    fun call<G Greeter>(g G, tag Nope) Str { g.greet() }
                                 ^^^^
    

test.met:10:13: type test.Quiet does not satisfy shape Greeter: missing method greet
    fun main() void {
        let s = call(Quiet(1), 2)
                ^^^^^^^^^^^^^^^^^
    }
```

**A shape fun whose type does not exist still demands the method, not its signature**

`Nope` does not exist, so `Zeroed.zero` never says what `zero` takes.
`Counter` has a `zero`, which is all the contract can demand of it, so neither
its signature nor the arguments at `t.zero(0)` are reported. Every other fun
of the contract is a demand of its own, so the missing `one` is reported.

```metall module
shape Zeroed {
    fun Zeroed.zero(z Zeroed, step Nope) Int
    fun Zeroed.one(z Zeroed) Int
}

struct Counter { n Int }

fun Counter.zero(c Counter, step Int) Int { 0 }

fun reset<T Zeroed>(t T) Int { t.zero(0) }

fun main() void {
    let r = reset(Counter(1))
}
```

```error
test.met:2:36: unknown type: Nope
    shape Zeroed {
        fun Zeroed.zero(z Zeroed, step Nope) Int
                                       ^^^^
        fun Zeroed.one(z Zeroed) Int

test.met:13:13: type test.Counter does not satisfy shape Zeroed: missing method one
    fun main() void {
        let r = reset(Counter(1))
                ^^^^^^^^^^^^^^^^^
    }
```

**A shape fun naming an unknown type still demands a method of that name**

Whether `Foo` has a method called `foo` does not depend on the contract's
signature, so `Nope` does not excuse it and `Foo` does not satisfy `S`. Only
the demands that compare the two signatures wait on the typo.

```metall module
shape S {
    fun S.foo(s S, x Nope) Int
}

struct Foo {
    n Int
}

fun bar<T S>(t T) Int {
    t.foo(1)
}

fun main() void {
    DebugIntern.print_int(bar(Foo(1)))
}
```

```error
test.met:2:22: unknown type: Nope
    shape S {
        fun S.foo(s S, x Nope) Int
                         ^^^^
    }

test.met:14:27: type test.Foo does not satisfy shape S: missing method foo
    fun main() void {
        DebugIntern.print_int(bar(Foo(1)))
                              ^^^^^^^^^^^
    }
```

**A shape fun naming an unknown type still demands pub and its parameter count**

`pub` is written beside the fun rather than inside its types, so `Greet`
demands a public `greet` even though `Nope` does not exist, and `Foo.greet` is
not public. How many parameters `Greet.greet` takes sits beside the types too,
so `t.greet()` is one argument short.

```metall module
shape Greet {
    pub fun Greet.greet(g &Greet, x Nope) Str
}

struct Foo {
    name Str
}

fun Foo.greet(f &Foo) Str {
    f.name
}

fun show<T Greet>(t &T) Str {
    t.greet()
}

fun main() void {
    let f = Foo("hi")
    _ = show.<Foo>(&f)
}
```

```error
test.met:2:37: unknown type: Nope
    shape Greet {
        pub fun Greet.greet(g &Greet, x Nope) Str
                                        ^^^^
    }

test.met:14:5: missing argument: x
    fun show<T Greet>(t &T) Str {
        t.greet()
        ^^^^^^^^^
    }

test.met:19:9: type test.Foo does not satisfy shape Greet: method greet must be public
        let f = Foo("hi")
        _ = show.<Foo>(&f)
            ^^^^^^^^^^
    }
```

**A shape fun naming an unknown type fixes no associated type**

`Item` is filled in by whatever satisfies `Source`, and the only signature
that could say what fills it names `Nope`. `Counter` is therefore not taken to
satisfy `Source`, `S.Item` is never `Int`, and the `?Int` binding is not
reported. `Source.next` is still written with two parameters, so `s.next()` is
one argument short.

```metall module
shape Source<Item> {
    fun Source.next(s &mut Source, step Nope) ?Item
}

struct Counter { value Int }

fun Counter.next(c &mut Counter) ?Int { c.value }

fun first<S Source>(s &mut S) ?S.Item { s.next() }

fun main() void {
    mut c = Counter(3)
    let x ?Int = first(&mut c)
}
```

```error
test.met:2:41: unknown type: Nope
    shape Source<Item> {
        fun Source.next(s &mut Source, step Nope) ?Item
                                            ^^^^
    }

test.met:9:41: missing argument: step
    
    fun first<S Source>(s &mut S) ?S.Item { s.next() }
                                            ^^^^^^^^
```

**A shape's unknown type argument still demands a method of that name**

`Show<Nope>` still names `Show`, and which methods `Show` demands is written
where `Show` is declared, not between the brackets at the use. `Int` has no
`render` however `A` was meant to turn out.

```metall module
shape Show<A> {
    fun Show.render(self Show) A
}

fun show_all<T Show<Nope>>(x T) Int {
    1
}

fun main() void {
    DebugIntern.print_int(show_all(1))
}
```

```error
test.met:5:21: unknown type: Nope
    
    fun show_all<T Show<Nope>>(x T) Int {
                        ^^^^
        1

test.met:10:27: type Int does not satisfy shape Show: missing method render
    fun main() void {
        DebugIntern.print_int(show_all(1))
                              ^^^^^^^^^^^
    }
```

**A shape's unknown type argument still demands pub**

`pub` is written beside the fun rather than inside its types, so `Show` demands
a public `render` however `A` was meant to turn out, and `Card.render` is not
public.

```metall module
shape Show<A> {
    pub fun Show.render(self Show) A
}

struct Card {
    n Int
}

fun Card.render(self Card) Int {
    1
}

fun show_all<T Show<Nope>>(x T) Int {
    1
}

fun main() void {
    DebugIntern.print_int(show_all(Card(1)))
}
```

```error
test.met:13:21: unknown type: Nope
    
    fun show_all<T Show<Nope>>(x T) Int {
                        ^^^^
        1

test.met:18:27: type test.Card does not satisfy shape Show: method render must be public
    fun main() void {
        DebugIntern.print_int(show_all(Card(1)))
                              ^^^^^^^^^^^^^^^^^
    }
```

**A shape's unknown type argument only excuses the funs that name it**

`Two.h` mentions `A` nowhere, so nothing about it waits on the typo and `P` is
short of it. `Two.f` does name `A`, so only its signature goes uncompared.

```metall module
shape Two<A> {
    fun Two.f(self Two, y A) Int
    fun Two.h(self Two) Int
}

struct P {
    n Int
}

fun P.f(self P, y Int) Int {
    1
}

fun g<T Two<Nope>>(x T) Int {
    1
}

fun main() void {
    DebugIntern.print_int(g(P(1)))
}
```

```error
test.met:14:13: unknown type: Nope
    
    fun g<T Two<Nope>>(x T) Int {
                ^^^^
        1

test.met:19:27: type test.P does not satisfy shape Two: missing method h
    fun main() void {
        DebugIntern.print_int(g(P(1)))
                              ^^^^^^^
    }
```

**One shape guarantees another only where the two signatures can be compared**

Whether `Drain` guarantees what `Sink` demands follows from comparing the two
contracts' signatures. `Sink.take` has no return type, so there is no
comparison to make and `sink_it(u)` is not reported.

```metall module
shape Sink {
    fun Sink.take(s Sink, n Int) Nope
}

shape Drain {
    fun Drain.take(d Drain, n Int) Int
}

fun sink_it<T Sink>(t T) void {}

fun drain_it<U Drain>(u U) void { sink_it(u) }
```

```error
test.met:2:34: unknown type: Nope
    shape Sink {
        fun Sink.take(s Sink, n Int) Nope
                                     ^^^^
    }
```

**A type parameter whose bound is an error promises nothing**

A bound is the whole of what a type parameter provides. `Nope` does not exist
and `Int` is not a shape, so neither bound stands, and `t.count()` and
`u.count()` are not reported on top of the bounds themselves.

```metall
{
    fun show<T Nope>(t T) Int { t.count() }
    fun tell<U Int>(u U) Int { u.count() }
}
```

```error
test.met:2:16: unknown type: Nope
    {
        fun show<T Nope>(t T) Int { t.count() }
                   ^^^^
        fun tell<U Int>(u U) Int { u.count() }

test.met:3:16: constraint must be a shape
        fun show<T Nope>(t T) Int { t.count() }
        fun tell<U Int>(u U) Int { u.count() }
                   ^^^
    }
```

**A call is still held to the signature when the bound is an error**

There is no contract left for `T` to provide anything. The rest of the
declaration is written out and still says what the call means: `show` takes
one argument and returns an `Int`, so both lines below are reported.

```metall
{
    fun show<T Nope>(t T) Int { 1 }
    let a = show(1, 2)
    let b Str = show(3)
}
```

```error
test.met:2:16: unknown type: Nope
    {
        fun show<T Nope>(t T) Int { 1 }
                   ^^^^
        let a = show(1, 2)

test.met:3:13: expected at most 1 arguments, got 2
        fun show<T Nope>(t T) Int { 1 }
        let a = show(1, 2)
                ^^^^^^^^^^
        let b Str = show(3)

test.met:4:17: type mismatch: expected Str, got Int
        let a = show(1, 2)
        let b Str = show(3)
                    ^^^^^^^
    }
```

**an unconstrained type parameter has no members**

```metall module
struct Guitar {
    value Int
}

fun Guitar.answer(g Guitar) Int {
    g.value
}

fun unchecked<T>(x T) Int {
    x.answer()
}

fun main() void {
    DebugIntern.print_int(unchecked(Guitar(42)))
}
```

```error
test.met:10:5: unconstrained type parameter has no fields or methods: T
    fun unchecked<T>(x T) Int {
        x.answer()
        ^^^^^^^^
    }
```

**an unconstrained type parameter cannot be iterated**

A loop reaches for `next` on the type it is given. `T` promises nothing, so
there is nowhere to look, exactly as when a member is reached with a dot.

```metall
{
    fun count<T>(x T) Int {
        mut n = 0
        for v in x {
            n += 1
        }
        n
    }
}
```

```error
test.met:4:18: unconstrained type parameter has no fields or methods: T
            mut n = 0
            for v in x {
                     ^
                n += 1
```

```error:self-host
test.met:4:18: type parameter T without a constraint does not satisfy shape Iter
            mut n = 0
            for v in x {
                     ^
                n += 1
```

**a constrained type parameter has only what its constraint declares**

`Enum` promises the backing type `T.Item` and nothing else. `tag` and
`debug_name` live on concrete enum types, so a `T Enum` value has no member
to reach for.

```metall
{
    fun tag_of<T Enum>(v T) Int { v.tag }
}
```

```error
test.met:2:35: shape Enum<Item> (constraint on T) has no member tag; available: []
    {
        fun tag_of<T Enum>(v T) Int { v.tag }
                                      ^^^^^
    }
```

```error:self-host
test.met:2:35: unknown field or member: tag on T
    {
        fun tag_of<T Enum>(v T) Int { v.tag }
                                      ^^^^^
    }
```

**a type parameter may not appear in its own bound**

`<T Comparable<T>>` is reaching for a contract whose funs speak of the type
satisfying it, which is what the self type inside a shape already gives. Write
`<T Comparable>`. With no bound left, `a.cmp(b)` has nothing to reach for.

```metall
{
    shape Comparable<T> {
        fun Comparable.cmp(self Comparable, other T) Int
    }
    fun mymax<T Comparable<T>>(a T, b T) T { if a.cmp(b) > 0 { a } else { b } }
}
```

```error
test.met:5:15: type parameter "T" may not appear in its own bound; use a self-type shape (e.g. `<T Comparable>`)
        }
        fun mymax<T Comparable<T>>(a T, b T) T { if a.cmp(b) > 0 { a } else { b } }
                  ^
    }

test.met:5:49: unconstrained type parameter has no fields or methods: T
        }
        fun mymax<T Comparable<T>>(a T, b T) T { if a.cmp(b) > 0 { a } else { b } }
                                                    ^^^^^
    }
```

```error:self-host
test.met:5:28: unknown type: T
        }
        fun mymax<T Comparable<T>>(a T, b T) T { if a.cmp(b) > 0 { a } else { b } }
                               ^
    }
```

**A shape demanding a pub fun is satisfied by a pub method**

```metall module
shape Greet { pub fun Greet.greet(g &Greet) Str }
struct Foo { name Str }
pub fun Foo.greet(f &Foo) Str { f.name }
fun foo<T Greet>(t &T) Str { t.greet() }
fun main() void { let f = Foo("hi") _ = foo.<Foo>(&f) }
```

```error
```

**A shape demanding a pub fun is not satisfied by a private method**

```metall module
shape Greet { pub fun Greet.greet(g &Greet) Str }
struct Foo { name Str }
fun Foo.greet(f &Foo) Str { f.name }
fun foo<T Greet>(t &T) Str { t.greet() }
fun main() void { let f = Foo("hi") _ = foo.<Foo>(&f) }
```

```error
test.met:5:41: type test.Foo does not satisfy shape Greet: method greet must be public
    fun foo<T Greet>(t &T) Str { t.greet() }
    fun main() void { let f = Foo("hi") _ = foo.<Foo>(&f) }
                                            ^^^^^^^^^
```

**A shape demanding a private fun is not satisfied by a pub method**

```metall module
shape Greet { fun Greet.greet(g &Greet) Str }
struct Foo { name Str }
pub fun Foo.greet(f &Foo) Str { f.name }
fun foo<T Greet>(t &T) Str { t.greet() }
fun main() void { let f = Foo("hi") _ = foo.<Foo>(&f) }
```

```error
test.met:5:41: type test.Foo does not satisfy shape Greet: method greet must not be public
    fun foo<T Greet>(t &T) Str { t.greet() }
    fun main() void { let f = Foo("hi") _ = foo.<Foo>(&f) }
                                            ^^^^^^^^^
```

**A struct's constrained type parameter keeps its shape inside methods**

```metall
{
    shape Same { fun Same.same(a Same, b Same) Bool }
    struct Score { n Int }
    fun Score.same(a Score, b Score) Bool { a.n == b.n }
    struct EqualBox<T Same> { value T }
    fun EqualBox.same(a EqualBox, b EqualBox) Bool { a.value.same(b.value) }

    let x Bool = EqualBox(Score(1)).same(EqualBox(Score(1)))
}
```

```error
```

**A method's own constrained type parameter may spell the owner's argument**

```metall
{
    shape Same { fun Same.same(a Same, b Same) Bool }
    struct Score { n Int }
    fun Score.same(a Score, b Score) Bool { a.n == b.n }
    struct Box<T> { value T }
    fun Box.same<U Same>(a Box<U>, b Box<U>) Bool { a.value.same(b.value) }

    let x Bool = Box<Score>(Score(1)).same(Box<Score>(Score(1)))
}
```

```error
```

**An associated type must be introduced before it is projected**

```metall
{
    shape Cell<Value> { fun Cell.get(c Cell) Value }
    struct Pair<Right Cell<Left.Value>, Left Cell> {
        right Right
        left Left
    }
}
```

```error
test.met:3:28: unknown type: Left
        shape Cell<Value> { fun Cell.get(c Cell) Value }
        struct Pair<Right Cell<Left.Value>, Left Cell> {
                               ^^^^
            right Right
```

**An explicit shape argument introduces the associated type**

```metall
{
    shape Source<Item> { fun Source.next(s &mut Source) ?Item }
    struct Counter { value Int }
    fun Counter.next(c &mut Counter) ?Int { c.value }
    fun first<S Source<Int>>(s &mut S) ?S.Item { s.next() }

    mut c = Counter(3)
    let x ?Int = first(&mut c)
}
```

```error
```

**An explicit shape argument fixes the associated type**

```metall
{
    shape Source<Item> { fun Source.next(s &mut Source) ?Item }
    struct Counter { value Int }
    fun Counter.next(c &mut Counter) ?Int { c.value }
    fun use_item<S Source<Int>>(s &mut S, value S.Item) void {
        _ = s
        _ = value
    }

    mut c = Counter(3)
    use_item(&mut c, "wrong")
}
```

```error
test.met:11:22: type mismatch: expected Int, got Str
        mut c = Counter(3)
        use_item(&mut c, "wrong")
                         ^^^^^^^
    }
```

**A shape's type parameter follows from the type that implements it**

`Counter` never says what its `Item` is. Its `next` returns `?Int`, and the
shape says `next` returns `?Item`, so `Item` is `Int`. Writing `Source<Int>`
would say the same thing again, which is why `<S Source>` is enough and
`S.Item` still means `Int`.

```metall
{
    shape Source<Item> { fun Source.next(s &mut Source) ?Item }

    struct Counter { value Int }
    fun Counter.next(c &mut Counter) ?Int { c.value }

    fun first<S Source>(s &mut S) ?S.Item { s.next() }

    mut c = Counter(3)
    let x ?Int = first(&mut c)
}
```

```error
```

**A shape's type parameter can be used as a parameter type**

```metall
{
    shape Source<Item> { fun Source.next(s &mut Source) ?Item }

    struct Counter { value Int }
    fun Counter.next(c &mut Counter) ?Int { c.value }

    fun feed<S Source>(s &mut S, v S.Item) void {
        _ = s
        _ = v
    }

    mut c = Counter(3)
    feed(&mut c, "wrong")
}
```

```error
test.met:13:18: type mismatch: expected Int, got Str
        mut c = Counter(3)
        feed(&mut c, "wrong")
                     ^^^^^^^
    }
```

**A call that offers only a projection must spell its type argument**

`from_tag` takes an `Int`, but it takes it as `T.Item`, the backing type of
whatever enum `T` is, and any number of enums are backed by `Int`. The
argument cannot say which one is meant, so the call has to spell it out.

```metall
{
    fun from_tag<T Enum>(t T.Item) ?T { None() }
    from_tag(1)
}
```

```error
test.met:3:5: cannot infer type argument T for from_tag
        fun from_tag<T Enum>(t T.Item) ?T { None() }
        from_tag(1)
        ^^^^^^^^^^^
    }
```

**A fixed return type cannot stand where the shape's type parameter belongs**

`<S Source>` accepts any `Source`, and different ones produce different types,
so a function taking any of them cannot promise `?Int`. Write `?S.Item` to
return whatever that particular `S` produces, or `<S Source<Int>>` to accept
only the ones producing `Int`.

```metall
{
    shape Source<Item> { fun Source.next(s &mut Source) ?Item }

    struct Counter { value Int }
    fun Counter.next(c &mut Counter) ?Int { c.value }

    fun first<S Source>(s &mut S) ?Int { s.next() }
}
```

```error
test.met:7:42: type mismatch: expected Option<Int>, got Option<S.Item>
    
        fun first<S Source>(s &mut S) ?Int { s.next() }
                                             ^^^^^^^^
    }
```

**A type's methods must agree about what the shape's type parameter is**

`Pair` says `first` and `second` both produce `Item`. `Mixed.first` gives an
`Int` and `Mixed.second` a `Str`, so no single `Item` fits and `Mixed` does
not satisfy `Pair`.

```metall
{
    shape Pair<Item> {
        fun Pair.first(p Pair) Item
        fun Pair.second(p Pair) Item
    }

    struct Mixed { value Int }
    fun Mixed.first(m Mixed) Int { m.value }
    fun Mixed.second(m Mixed) Str { "no" }

    fun take<P Pair>(p P) P.Item { p.first() }

    let x = take(Mixed(1))
}
```

```error
test.met:13:13: type Mixed does not satisfy shape Pair: method second has signature fun(Mixed) Str, expected fun(Mixed) Int
    
        let x = take(Mixed(1))
                ^^^^^^^^^^^^^^
    }
```

**A struct's type parameter can be constrained by a shape and used the same way**

```metall
{
    shape Source<Item> { fun Source.next(s &mut Source) ?Item }

    struct Counter { value Int }
    fun Counter.next(c &mut Counter) ?Int { c.value }

    struct Pipeline<In Source> { source In }
    fun Pipeline.first(p &mut Pipeline) ?In.Item {
        (&mut p.source).next()
    }

    mut p = Pipeline(Counter(3))
    let x ?Int = (&mut p).first()
}
```

```error
```

**A field written as a projection does not stop the type arguments following from the values**

`Mapped` leaves both `In` and `Out` to follow from the arguments. `In` is
`IntCell`, which makes `In.Value` be `Int`, and `Out` comes from `add1`.
Neither has to be written at the construction.

```metall
{
    shape Cell<Value> { fun Cell.get(c Cell) Value }

    struct IntCell { value Int }
    fun IntCell.get(c IntCell) Int { c.value }

    struct Mapped<In Cell, Out> {
        input In
        map fun(In.Value) Out
    }
    fun Mapped.value(m Mapped) Out { m.map(m.input.get()) }

    fun add1(x Int) Int { x + 1 }

    let x Int = Mapped(IntCell(4), add1).value()
}
```

```error
```

**A type parameter may declare a default**

`Pair` is written with one argument, so `B` takes the `Int` it declared.

```metall
{
    struct Pair<A, B = Int> {
        a A
        b B
    }

    let x Pair<Str, Int> = Pair<Str>("hello", 42)
}
```

```error
```

```error:self-host
test.met:2:22: expected `,` or `>`, got `=`
    {
        struct Pair<A, B = Int> {
                         ^
            a A
```

**A default fills a parameter no argument reached**

`MyResult(42)` says what `T` is and nothing about `E`, which takes its default
rather than being reported as unknown.

```metall
{
    union MyResult<T, E = Bool> = T | E

    let r MyResult<Int, Bool> = MyResult(42)
}
```

```error
```

```error:self-host
test.met:2:25: expected `,` or `>`, got `=`
    {
        union MyResult<T, E = Bool> = T | E
                            ^
    
```

**A function's type parameter may declare a default**

```metall
{
    shape ToStr {
        fun ToStr.to_str(self ToStr) Str
    }

    struct Foo {}
    fun Foo.to_str(f Foo) Str { "foo" }

    fun show<T ToStr = Foo>(x T) Str { x.to_str() }

    let s Str = show(Foo())
}
```

```error
```

```error:self-host
test.met:9:22: expected `,` or `>`, got `=`
    
        fun show<T ToStr = Foo>(x T) Str { x.to_str() }
                         ^
    
```

**A default must satisfy the constraint on its own parameter**

A default stands in wherever the parameter is left out, so it has to hold up
to what every written argument does.

```metall
{
    shape Showable {
        fun Showable.show(self Showable) Str
    }

    struct Box<T Showable = Int> {
        value T
    }
}
```

```error
test.met:6:29: type Int does not satisfy shape Showable: missing method show
    
        struct Box<T Showable = Int> {
                                ^^^
            value T
```

```error:self-host
test.met:6:27: expected `,` or `>`, got `=`
    
        struct Box<T Showable = Int> {
                              ^
            value T
```

**Two generics may name each other through references**

Neither `Foo` nor `Bar` can be written before the other, so a declaration has
to be able to name one written further down.

```metall
{
    struct Foo<T> {
        value T
        next &Bar<T>
    }

    struct Bar<T> {
        tag T
        prev &Foo<T>
    }

    fun build(f &Foo<Int>, b &Bar<Int>) Int { f.next.tag + b.prev.value }
}
```

```error
```

**A shape's type parameter can constrain another type parameter**

`SameValuePair` demands that both cells produce the same type: whatever `Left`
turns out to produce, `Right` has to produce it too. `IntCell` and
`OtherIntCell` are different types that both produce `Int`, so the pair holds.

```metall
{
    shape Cell<Value> { fun Cell.get(c Cell) Value }

    struct IntCell { value Int }
    fun IntCell.get(c IntCell) Int { c.value }

    struct OtherIntCell { value Int }
    fun OtherIntCell.get(c OtherIntCell) Int { c.value }

    struct SameValuePair<Left Cell, Right Cell<Left.Value>> {
        left Left
        right Right
    }
    fun SameValuePair.right_value(p SameValuePair) Left.Value { p.right.get() }

    let x Int = SameValuePair(IntCell(1), OtherIntCell(2)).right_value()
}
```

```error
```

**A shape's type parameter can be reached through in turn**

`Holder` says its `Inner` is itself a `Cell`, so `H.Inner` is a `Cell` and
`H.Inner.Value` is that cell's value type. The chain can be as long as the
shapes constrain each other.

```metall
{
    shape Cell<Value> { fun Cell.get(c Cell) Value }
    shape Holder<Inner Cell> { fun Holder.inner(h Holder) Inner }

    struct IntCell { value Int }
    fun IntCell.get(c IntCell) Int { c.value }

    struct IntHolder { cell IntCell }
    fun IntHolder.inner(h IntHolder) IntCell { h.cell }

    struct Boxed<H Holder> { holder H }
    fun Boxed.value(b Boxed) H.Inner.Value { b.holder.inner().get() }

    let x Int = Boxed(IntHolder(IntCell(7))).value()
}
```

```error
```

**An unconstrained type parameter has no associated type to project**

`T.Item` reads an associated type out of `T`'s constraint. `T` has no
constraint, so there is nothing to read it out of.

```metall
{
    fun project<T>(x T.Item) Int { 1 }
}
```

```error
test.met:2:22: type parameter T is unconstrained: cannot project Item
    {
        fun project<T>(x T.Item) Int { 1 }
                         ^^^^^^
    }
```

**A projection must name an associated type the constraint declares**

`Source` declares its associated type as `T`, so `In.T` is the projection.
`In.Item` names nothing `Source` has.

```metall
{
    shape Source<T> { fun Source.next(s &mut Source) ?T }
    struct Counter { value Int }
    fun Counter.next(c &mut Counter) ?Int { c.value }
    struct Pipeline<In Source> { source In }
    fun Pipeline.next(p &mut Pipeline) ?In.Item {
        (&mut p.source).next()
    }
}
```

```error
test.met:6:41: unknown associated type: In.Item
        struct Pipeline<In Source> { source In }
        fun Pipeline.next(p &mut Pipeline) ?In.Item {
                                            ^^^^^^^
            (&mut p.source).next()
```

**A projection chain reports only its first bad segment**

`Holder` declares `Inner`, not `Bogus`, so `H.Bogus` names nothing and there
is no type left for `.Value` to be read out of. Only the segment to fix is
reported.

```metall
{
    shape Cell<Value> { fun Cell.get(c Cell) Value }
    shape Holder<Inner Cell> { fun Holder.inner(h Holder) Inner }

    struct Boxed<H Holder> { holder H }
    fun Boxed.value(b Boxed) H.Bogus.Value { 1 }
}
```

```error
test.met:6:30: unknown associated type: H.Bogus
        struct Boxed<H Holder> { holder H }
        fun Boxed.value(b Boxed) H.Bogus.Value { 1 }
                                 ^^^^^^^
    }
```

**A call must match the associated type the constraint spells**

```metall
{
    shape Source<Item> { fun Source.next(s &mut Source) ?Item }
    struct Counter { value Int }
    fun Counter.next(c &mut Counter) ?Int { c.value }
    fun wants_str<S Source<Str>>(s &mut S) void {
        _ = s
    }

    mut c = Counter(8)
    wants_str(&mut c)
}
```

```error
test.met:10:5: type mismatch: expected Source<Str>, got Source<Int>
        mut c = Counter(8)
        wants_str(&mut c)
        ^^^^^^^^^^^^^^^^^
    }
```

**One constraint does not satisfy another that spells a different associated type**

```metall
{
    shape Source<Item> { fun Source.next(s &mut Source) ?Item }
    fun needs_int<S Source<Int>>(s &mut S) void {
        _ = s
    }
    fun forwards_str<S Source<Str>>(s &mut S) void {
        needs_int.<S>(s)
    }
}
```

```error
test.met:7:9: type mismatch: expected Source<Int>, got Source<Str>
        fun forwards_str<S Source<Str>>(s &mut S) void {
            needs_int.<S>(s)
            ^^^^^^^^^^^^^
        }
```

**A constraint argument that does not exist contradicts nothing**

`needs_int` and `forwards_str` both constrain by `Source`, so what they could
disagree about is the argument. `Nope` does not exist, so there is no argument
to hold `Str` against and the call is not reported.

```metall module
shape Source<Item> {
    fun Source.get(s Source) Item
}

fun needs_int<S Source<Nope>>(s S) Int {
    1
}

fun forwards_str<S Source<Str>>(s S) Int {
    needs_int.<S>(s)
}

fun main() void {
}
```

```error
test.met:5:24: unknown type: Nope
    
    fun needs_int<S Source<Nope>>(s S) Int {
                           ^^^^
        1
```

**A constraint that spells the associated type fixes it for the function it is passed on to**

```metall module
shape Box<V> {
    fun Box.get(b Box) V
}

fun same<T Box>(b T, v T.V) T.V { v }

fun foo<T Box<Int>>(b T) Int {
    same.<T>(b, 1)
}

fun main() void { }
```

```error
```

**A bare constraint does not satisfy one that spells the associated type**

```metall module
shape Box<V> {
    fun Box.get(b Box) V
}

fun need_int<T Box<Int>>(b T) Int { b.get() }

fun foo<T Box>(b T) void {
    _ = need_int(b)
}

fun main() void { }
```

```error
test.met:8:9: type mismatch: expected Box<Int>, got Box
    fun foo<T Box>(b T) void {
        _ = need_int(b)
            ^^^^^^^^^^^
    }
```

```error:self-host
test.met:8:9: type mismatch: expected Box<Int>, got Box<T.V>
    fun foo<T Box>(b T) void {
        _ = need_int(b)
            ^^^^^^^^^^^
    }
```

**A bare constraint does not satisfy one of another name that spells the associated type**

```metall module
shape Box<V> {
    fun Box.get(b Box) V
}

shape Cup<V> {
    fun Cup.get(c Cup) V
}

fun need_int<T Cup<Int>>(b T) Int { b.get() }

fun foo<T Box>(b T) void {
    _ = need_int(b)
}

fun main() void { }
```

```error
test.met:12:9: type mismatch: expected Cup<Int>, got Box
    fun foo<T Box>(b T) void {
        _ = need_int(b)
            ^^^^^^^^^^^
    }
```

```error:self-host
test.met:12:9: type mismatch: expected Cup<Int>, got Cup<T.V>
    fun foo<T Box>(b T) void {
        _ = need_int(b)
            ^^^^^^^^^^^
    }
```

**A constraint that spells the associated type satisfies a bare one of another name**

```metall module
shape Box<V> {
    fun Box.get(b Box) V
}

shape Cup<V> {
    fun Cup.get(c Cup) V
}

fun need_any<T Cup>(b T) void { }

fun foo<T Box<Int>>(b T) void {
    need_any(b)
}

fun main() void { }
```

```error
```

**An associated type that is a type parameter of the caller is not the one that a constraint spells**

The caller of `foo` picks `N`, and it does not have to be an `Int`.

```metall module
shape Box<V> {
    fun Box.get(b Box) V
}

shape Cup<V> {
    fun Cup.get(c Cup) V
}

fun need<N, T Cup<N>>(b T, n N) N { b.get() }

fun foo<N, T Box<Int>>(b T, n N) void {
    _ = need.<N, T>(b, n)
}

fun main() void { }
```

```error
test.met:12:9: type mismatch: expected Cup<N>, got Box<Int>
    fun foo<N, T Box<Int>>(b T, n N) void {
        _ = need.<N, T>(b, n)
            ^^^^^^^^^^^
    }
```

```error:self-host
test.met:12:9: type mismatch: expected Cup<N>, got Cup<Int>
    fun foo<N, T Box<Int>>(b T, n N) void {
        _ = need.<N, T>(b, n)
            ^^^^^^^^^^^
    }
```

**A bigger shape does not satisfy a smaller one at a different associated type**

```metall
{
    shape Source<Item> { fun Source.next(s &mut Source) ?Item }
    shape Rewindable<Item> {
        fun Rewindable.next(s &mut Rewindable) ?Item
        fun Rewindable.rewind(s &mut Rewindable) void
    }
    fun needs_int<S Source<Int>>(s &mut S) void {
        _ = s
    }
    fun forwards_rewindable_str<S Rewindable<Str>>(s &mut S) void {
        needs_int.<S>(s)
    }
}
```

```error
test.met:11:9: type mismatch: expected Source<Int>, got Rewindable<Str>
        fun forwards_rewindable_str<S Rewindable<Str>>(s &mut S) void {
            needs_int.<S>(s)
            ^^^^^^^^^^^^^
        }
```

```error:self-host
test.met:11:9: type mismatch: expected Source<Int>, got Source<Str>
        fun forwards_rewindable_str<S Rewindable<Str>>(s &mut S) void {
            needs_int.<S>(s)
            ^^^^^^^^^^^^^
        }
```

**A reference argument satisfies a generic shape**

`use_rc` is called with `&b`, so `R` is a reference. Its methods are
`Buf`'s, and `T` is not written anywhere: it follows from `R` satisfying
`RC<T>`, which is read off those same methods.

```metall module
shape RC<T> {
    fun RC.read(r &RC, buf []T) ![]T
}

struct Buf<T> {}

fun Buf.read(b &Buf, buf []T) ![]T { buf }

fun use_rc<T, R RC<T>>(r R) !Int { 1 }

fun main() !void {
    let b = Buf<Int>()
    _ = try use_rc(&b)
}
```

```error
```

**Passing `&` where a method needs a mutable receiver**

The value passed for `T` becomes the receiver at `bump`, and it passes on as
it stands. `bump` writes through its receiver, so it needs a `&mut Sut`, and
`&a` is not one however `a` is bound.

```metall module
shape Bump {
    fun Bump.bump(self &mut Bump) void
}

struct Sut {}

fun Sut.bump(s &mut Sut) void { }

fun run<T Bump>(t T) void { }

fun main() void {
    mut a = Sut()
    run(&mut a)
    run(&a)
}
```

```error
test.met:14:5: type &test.Sut does not satisfy shape Bump: method bump has signature fun(&mut test.Sut) void, expected fun(&test.Sut) void
        run(&mut a)
        run(&a)
        ^^^^^^^
    }
```

**A method whose type parameter the contract does not reach cannot stand in**

`U` appears nowhere in `f`'s signature, so nothing about `S`'s contract says
what it is, and `Foo` does not provide the method the shape demands.

```metall
{
    shape S {
        fun S.f(x S) Int
    }

    struct Foo {}
    fun Foo.f<U>(x Foo) Int { 1 }

    fun use_it<T S>(t T) Int { t.f() }

    let n = use_it(Foo())
}
```

```error
test.met:11:13: type Foo does not satisfy shape S: method f has a type parameter U the contract does not determine
    
        let n = use_it(Foo())
                ^^^^^^^^^^^^^
    }
```

**A type whose next yields Str does not satisfy `Seq<Int>`**

```metall
{
    shape Seq<T> {
        fun Seq.next(it &mut Seq) ?T
    }
    struct Foo { }
    fun Foo.next(f &mut Foo) ?Str { None() }
    fun first<E, T Seq<E>>(it &mut T) ?E { it.next() }

    mut f = Foo()
    first.<Int, Foo>(&mut f)
}
```

```error
test.met:10:5: type mismatch: expected Seq<Int>, got Seq<Str>
        mut f = Foo()
        first.<Int, Foo>(&mut f)
        ^^^^^^^^^^^^^^^^
    }
```

**A `&Foo` does not satisfy a shape whose funs `Foo` has by value**

`t.show()` would hand a `&Foo` to a method that takes a `Foo`. Calling
`show` on a reference directly is refused as well.

```metall
{
    shape S { fun S.show(s S) Int }
    struct Foo { x Int }
    fun Foo.show(f Foo) Int { f.x }
    fun check<T S>(t T) Int { t.show() }

    let f = Foo(1)
    _ = check(&f)
}
```

```error
test.met:8:9: type &Foo does not satisfy shape S: method show has signature fun(Foo) Int, expected fun(&Foo) Int
        let f = Foo(1)
        _ = check(&f)
            ^^^^^^^^^
    }
```

**A `&Foo` does not satisfy a shape whose fun returns the type if `Foo` returns a value**

`check` promises to return its own `T`, which is `&Foo` here, and `Foo.dup`
returns a `Foo`.

```metall
{
    shape S { fun S.dup(s S) S }
    struct Foo { x Int }
    fun Foo.dup(f &Foo) Foo { Foo(f.x) }
    fun check<T S>(t T) T { t.dup() }

    let f = Foo(1)
    _ = check(&f)
}
```

```error
test.met:8:9: type &Foo does not satisfy shape S: method dup has signature fun(&Foo) Foo, expected fun(&Foo) &Foo
        let f = Foo(1)
        _ = check(&f)
            ^^^^^^^^^
    }
```

**A `Foo` does not satisfy a shape by value if `Foo` has the fun by `&`**

The shape says that `show` takes a value, and `Foo.show` takes a reference. A
`&Foo` satisfies the shape, because that is what `Foo.show` takes.

```metall
{
    shape S { fun S.show(s S) Int }
    struct Foo { x Int }
    fun Foo.show(f &Foo) Int { f.x }
    fun check<T S>(t T) Int { t.show() }

    let f = Foo(1)
    _ = check(&f)
    _ = check(f)
}
```

```error
test.met:9:9: type Foo does not satisfy shape S: method show has signature fun(&Foo) Int, expected fun(Foo) Int
        _ = check(&f)
        _ = check(f)
            ^^^^^^^^
    }
```

**A `Foo` does not satisfy a shape by value if `Foo` has the fun by `&mut`**

`t` is immutable in `check`, and `bump` would change it. A `&mut Foo` satisfies
the shape, because the caller lets `check` change `f` then.

```metall
{
    shape S { fun S.bump(s S) void }
    struct Foo { x Int }
    fun Foo.bump(f &mut Foo) void { f.x += 1 }
    fun check<T S>(t T) void { t.bump() }

    mut f = Foo(1)
    check(&mut f)
    check(f)
}
```

```error
test.met:9:5: type Foo does not satisfy shape S: method bump has signature fun(&mut Foo) void, expected fun(Foo) void
        check(&mut f)
        check(f)
        ^^^^^^^^
    }
```

**A `&Foo` does not satisfy a shape by value if `Foo` has the fun by `&mut`**

`f` cannot be changed through `&f`, and `bump` would change it.

```metall
{
    shape S { fun S.bump(s S) void }
    struct Foo { x Int }
    fun Foo.bump(f &mut Foo) void { f.x += 1 }
    fun check<T S>(t T) void { t.bump() }

    let f = Foo(1)
    check(&f)
}
```

```error
test.met:8:5: type &Foo does not satisfy shape S: method bump has signature fun(&mut Foo) void, expected fun(&Foo) void
        let f = Foo(1)
        check(&f)
        ^^^^^^^^^
    }
```

**A `&Foo` does not satisfy a shape if `Foo` takes another parameter by `&mut`**

`copy` would write to `g` through `&g`.

```metall
{
    shape S { fun S.copy(from &S, to &mut S) void }
    struct Foo { x Int }
    fun Foo.copy(from &Foo, to &mut Foo) void { to.x = from.x }
    fun check<T S>(t T, u T) void {
        mut v = u
        t.copy(&mut v)
    }

    let f = Foo(1)
    let g = Foo(2)
    check(&f, &g)
}
```

```error
test.met:12:5: type &Foo does not satisfy shape S: method copy has signature fun(&Foo, &mut Foo) void, expected fun(&Foo, &Foo) void
        let g = Foo(2)
        check(&f, &g)
        ^^^^^^^^^^^^^
    }
```

**A `&Foo` satisfies a shape whose funs `Foo` has by reference**

```metall
{
    shape S { fun S.eq(a S, b S) Bool }
    struct Foo { x Int }
    fun Foo.eq(a &Foo, b &Foo) Bool { a.x == b.x }
    fun check<T S>(a T, b T) Bool { a.eq(b) }

    let f = Foo(1)
    _ = check(&f, &f)
}
```

```error
```

**A `&mut Foo` satisfies a shape whose funs take `&mut Foo`**

```metall
{
    shape S { fun S.eq(a S, b S) Bool }
    struct Foo { x Int }
    fun Foo.eq(a &mut Foo, b &mut Foo) Bool { a.x == b.x }
    fun check<T S>(a T, b T) Bool { a.eq(b) }

    mut f = Foo(1)
    _ = check(&mut f, &mut f)
}
```

```error
```

**A `&mut Box<Foo>` satisfies a shape through a generic method**

```metall
{
    shape S { fun S.eq(a S, b S) Bool }
    struct Box<T> { value T }
    fun Box.eq<U S>(a &mut Box<U>, b &mut Box<U>) Bool { a.value.eq(b.value) }
    struct Foo { x Int }
    fun Foo.eq(a Foo, b Foo) Bool { a.x == b.x }
    fun check<T S>(a T, b T) Bool { a.eq(b) }

    mut x = Box<Foo>(Foo(1))
    mut y = Box<Foo>(Foo(2))
    _ = check(&mut x, &mut y)
}
```

```error
```

**A `&mut Foo` satisfies a shape whose funs take `&Foo`**

```metall
{
    shape S { fun S.eq(a S, b S) Bool }
    struct Foo { x Int }
    fun Foo.eq(a &Foo, b &Foo) Bool { a.x == b.x }
    fun check<T S>(a T, b T) Bool { a.eq(b) }

    mut f = Foo(1)
    _ = check(&mut f, &mut f)
}
```

```error
```

**A type without the fun the shape demands does not satisfy it**

```metall
{
    shape S { fun S.foo(s S) Int }
    struct Foo { }
    fun bar<T S>(t T) Int { t.foo() }

    bar.<Foo>(Foo())
}
```

```error
test.met:6:5: type Foo does not satisfy shape S: missing method foo
    
        bar.<Foo>(Foo())
        ^^^^^^^^^
    }
```

**A namespaced constant does not satisfy a shape's fun**

`Con.greet` is a constant that happens to have the name the shape uses. A
shape demands a fun, so `greet` counts as missing.

```metall
{
    shape Greeter {
        fun Greeter.greet(g Greeter) Int
    }

    struct Con { x Int }
    let Con.greet = 1

    fun call_it<T Greeter>(v T) Int { v.greet() }

    call_it.<Con>(Con(4))
}
```

```error
test.met:11:5: type Con does not satisfy shape Greeter: missing method greet
    
        call_it.<Con>(Con(4))
        ^^^^^^^^^^^^^
    }
```

**A method returning the wrong type does not satisfy the shape**

```metall
{
    shape S { fun S.foo(s S) Int }
    struct Foo { }
    fun Foo.foo(f Foo) Str { "x" }
    fun bar<T S>(t T) Int { t.foo() }

    bar.<Foo>(Foo())
}
```

```error
test.met:7:5: type Foo does not satisfy shape S: method foo has signature fun(Foo) Str, expected fun(Foo) Int
    
        bar.<Foo>(Foo())
        ^^^^^^^^^
    }
```

**A method taking an extra parameter does not satisfy the shape**

`Loud.greet` is named right and returns the right type, but it takes a second
argument the shape's `greet` is never given.

```metall
{
    shape Greeter {
        fun Greeter.greet(g Greeter) Int
    }

    struct Loud { x Int }
    fun Loud.greet(l Loud, n Int) Int { l.x + n }

    fun call_it<T Greeter>(v T) Int { v.greet() }

    call_it.<Loud>(Loud(2))
}
```

```error
test.met:11:5: type Loud does not satisfy shape Greeter: method greet has signature fun(Loud, Int) Int, expected fun(Loud) Int
    
        call_it.<Loud>(Loud(2))
        ^^^^^^^^^^^^^^
    }
```

**A method with a receiver does not satisfy a receiver-less shape fun**

The shape's `zero` takes nothing: it is called on the type, `T.zero()`.
`Q.zero` takes a `Q`, so it can only be called on a value.

```metall
{
    shape HasZero {
        fun HasZero.zero() HasZero
    }

    struct Q { y Int }
    fun Q.zero(q Q) Q { q }

    fun mk<T HasZero>(witness T) Int { 5 }

    mk.<Q>(Q(6))
}
```

```error
test.met:11:5: type Q does not satisfy shape HasZero: method zero has signature fun(Q) Q, expected fun() Q
    
        mk.<Q>(Q(6))
        ^^^^^^
    }
```

**A method that promises nothing does not satisfy a noescape shape parameter**

A shape's `noescape` is the same promise a fun type's is. `keep_local` relies
on it to hand `keep` a reference to its own local, and `Box.keep` stores `x`.

```metall module
shape Keeper {
    fun Keeper.keep(k &mut Keeper, x noescape &Int) void
}

struct Box {
    held &Int
}

fun Box.keep(b &mut Box, x &Int) void {
    b.held = x
}

fun keep_local<K Keeper>(k &mut K) void {
    let local = 5
    k.keep(&local)
}

fun store(b &mut Box) void {
    keep_local(b)
}
```

```error
test.met:19:5: type test.Box does not satisfy shape Keeper: method keep has signature fun(&mut test.Box, &Int) void, expected fun(&mut test.Box, noescape &Int) void
    fun store(b &mut Box) void {
        keep_local(b)
        ^^^^^^^^^^^^^
    }
```

**A method that promises noescape satisfies a shape parameter that asks for nothing**

```metall module
shape Keeper {
    fun Keeper.keep(k &mut Keeper, x &Int) void
}

struct Counter {
    n Int
}

fun Counter.keep(c &mut Counter, x noescape &Int) void {
    c.n += x.*
}

fun keep_one<K Keeper>(k &mut K, x &Int) void {
    k.keep(x)
}

fun count(c &mut Counter, x &Int) void {
    keep_one(c, x)
}
```

```error
```

**A method with a noescape result does not satisfy a shape fun whose result is plain**

A `noescape` result restricts whoever calls. `first` keeps what `peek`
returns, which the shape allows and `Cell.peek` does not.

```metall module
shape Peek {
    fun Peek.peek(p &Peek) &Int
}

struct Cell {
    value Int
}

fun Cell.peek(c &Cell) noescape &Int {
    &c.value
}

fun first<P Peek>(p &P) &Int {
    p.peek()
}

fun read(c &Cell) &Int {
    first(c)
}
```

```error
test.met:18:5: type test.Cell does not satisfy shape Peek: method peek has signature fun(&test.Cell) noescape &Int, expected fun(&test.Cell) &Int
    fun read(c &Cell) &Int {
        first(c)
        ^^^^^^^^
    }
```

**A method with a plain result satisfies a shape fun whose result is noescape**

```metall module
shape Peek {
    fun Peek.peek(p &Peek) noescape &Int
}

struct Cell {
    value Int
}

fun Cell.peek(c &Cell) &Int {
    &c.value
}

fun peek_value<P Peek>(p &P) Int {
    p.peek().*
}

fun read(c &Cell) Int {
    peek_value(c)
}
```

```error
```

**A shape whose fun promises nothing does not cover one whose fun promises noescape**

Whatever `forward` passes on has a `keep` that is only known to satisfy
`Loose`, which makes no promise about `x`, and `keep_local` relies on
`Strict`'s.

```metall module
shape Loose {
    fun Loose.keep(k &mut Loose, x &Int) void
}

shape Strict {
    fun Strict.keep(k &mut Strict, x noescape &Int) void
}

fun keep_local<S Strict>(s &mut S) void {
    let local = 5
    s.keep(&local)
}

fun forward<L Loose>(l &mut L) void {
    keep_local(l)
}
```

```error
test.met:15:5: type mismatch: expected Strict, got Loose
    fun forward<L Loose>(l &mut L) void {
        keep_local(l)
        ^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:15:5: type L does not satisfy shape Strict: method keep has signature fun(&mut L, &Int) void, expected fun(&mut L, noescape &Int) void
    fun forward<L Loose>(l &mut L) void {
        keep_local(l)
        ^^^^^^^^^^^^^
    }
```

**A method that promises nothing does not satisfy a nostore shape parameter**

A shape's `nostore` is the same promise a fun type's is. `fill_with` relies on
it, and `Plain.fill` does not make it.

```metall module
struct Box {
    r &Int
}

shape Filler {
    fun Filler.fill(f Filler, dst nostore &mut Box) void
}

struct Plain {}

fun Plain.fill(p Plain, dst &mut Box) void {}

fun fill_with<F Filler>(f F, dst &mut Box) void {
    f.fill(dst)
}

fun run(dst &mut Box) void {
    fill_with(Plain(), dst)
}
```

```error
test.met:18:5: type test.Plain does not satisfy shape Filler: method fill has signature fun(test.Plain, &mut test.Box) void, expected fun(test.Plain, nostore &mut test.Box) void
    fun run(dst &mut Box) void {
        fill_with(Plain(), dst)
        ^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A method that promises nostore satisfies a shape parameter that asks for nothing**

```metall module
struct Box {
    r &Int
}

shape Filler {
    fun Filler.fill(f Filler, dst &mut Box) void
}

struct Careful {}

fun Careful.fill(c Careful, dst nostore &mut Box) void {}

fun fill_with<F Filler>(f F, dst &mut Box) void {
    f.fill(dst)
}

fun run(dst &mut Box) void {
    fill_with(Careful(), dst)
}
```

```error
```

**A shape whose fun promises nothing does not cover one whose fun promises nostore**

Whatever `forward` passes on has a `fill` that is only known to satisfy
`Loose`, which makes no promise about `dst`, and `fill_strict` relies on
`Strict`'s.

```metall module
struct Box {
    r &Int
}

shape Loose {
    fun Loose.fill(l Loose, dst &mut Box) void
}

shape Strict {
    fun Strict.fill(s Strict, dst nostore &mut Box) void
}

fun fill_strict<S Strict>(s S, dst &mut Box) void {
    s.fill(dst)
}

fun forward<L Loose>(l L, dst &mut Box) void {
    fill_strict(l, dst)
}
```

```error
test.met:18:5: type mismatch: expected Strict, got Loose
    fun forward<L Loose>(l L, dst &mut Box) void {
        fill_strict(l, dst)
        ^^^^^^^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:18:5: type L does not satisfy shape Strict: method fill has signature fun(L, &mut test.Box) void, expected fun(L, nostore &mut test.Box) void
    fun forward<L Loose>(l L, dst &mut Box) void {
        fill_strict(l, dst)
        ^^^^^^^^^^^^^^^^^^^
    }
```

**A method with a nostore result does not satisfy a shape fun whose result has no nostore**

A `nostore` result binds whoever calls the method. `touch_with` calls through
`Viewer`, which lets it store anything through the result.

```metall module
struct Box {
    r &Int
}

shape Viewer {
    fun Viewer.view(v Viewer, b &mut Box) noescape &mut Box
}

struct Sealed {}

fun Sealed.view(s Sealed, b &mut Box) noescape nostore &mut Box {
    b
}

fun touch_with<V Viewer>(v V, b &mut Box) void {
    v.view(b).r = v.view(b).r
}

fun run(b &mut Box) void {
    touch_with(Sealed(), b)
}
```

```error
test.met:20:5: type test.Sealed does not satisfy shape Viewer: method view has signature fun(test.Sealed, &mut test.Box) noescape nostore &mut test.Box, expected fun(test.Sealed, &mut test.Box) noescape &mut test.Box
    fun run(b &mut Box) void {
        touch_with(Sealed(), b)
        ^^^^^^^^^^^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:11:56: a result cannot be nostore
    
    fun Sealed.view(s Sealed, b &mut Box) noescape nostore &mut Box {
                                                           ^^^^^^^^
        b
```

**A method without the mark satisfies a shape fun whose result is nostore**

```metall module
struct Box {
    r &Int
}

shape Viewer {
    fun Viewer.view(v Viewer, b &mut Box) noescape nostore &mut Box
}

struct Open {}

fun Open.view(o Open, b &mut Box) noescape &mut Box {
    b
}

fun touch_with<V Viewer>(v V, b &mut Box) void {
    v.view(b).r = v.view(b).r
}

fun run(b &mut Box) void {
    touch_with(Open(), b)
}
```

```error
```

```error:self-host
test.met:6:60: a result cannot be nostore
    shape Viewer {
        fun Viewer.view(v Viewer, b &mut Box) noescape nostore &mut Box
                                                               ^^^^^^^^
    }
```

**A shape whose fun has a nostore result does not cover one whose result has none**

Whatever `forward` passes on has a `view` that is only known to satisfy
`Strict`. Its callers may store nothing from outside through the result, and
`touch_loose` calls through `Loose`, which lets it.

```metall module
struct Box {
    r &Int
}

shape Loose {
    fun Loose.view(l Loose, b &mut Box) noescape &mut Box
}

shape Strict {
    fun Strict.view(s Strict, b &mut Box) noescape nostore &mut Box
}

fun touch_loose<L Loose>(l L, b &mut Box) void {
    l.view(b).r = l.view(b).r
}

fun forward<S Strict>(s S, b &mut Box) void {
    touch_loose(s, b)
}
```

```error
test.met:18:5: type mismatch: expected Loose, got Strict
    fun forward<S Strict>(s S, b &mut Box) void {
        touch_loose(s, b)
        ^^^^^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:10:60: a result cannot be nostore
    shape Strict {
        fun Strict.view(s Strict, b &mut Box) noescape nostore &mut Box
                                                               ^^^^^^^^
    }
```

**A type parameter bound by one shape does not satisfy another**

```metall module
shape A { fun A.foo(a A) Int }
shape B { fun B.bar(b B) Int }
fun call_a<T A>(t T) Int { t.foo() }
fun caller<U B>(u U) Int { call_a(u) }
```

```error
test.met:4:28: type parameter U with constraint test.B does not satisfy shape test.A
    fun call_a<T A>(t T) Int { t.foo() }
    fun caller<U B>(u U) Int { call_a(u) }
                               ^^^^^^^^^
```

```error:self-host
test.met:4:28: type U does not satisfy shape A: missing method foo
    fun call_a<T A>(t T) Int { t.foo() }
    fun caller<U B>(u U) Int { call_a(u) }
                               ^^^^^^^^^
```

**A constraint missing a method the other demands, whose signature does not exist**

Which methods a shape demands is the list of funs it declares, and `B`
declares no `g` at all. `Nope` does not exist, which is a mistake in `A.g`'s
signature and says nothing about which names `B` has.

```metall module
shape A {
    fun A.f(x A) Int
    fun A.g(x A) Nope
}

shape B {
    fun B.f(x B) Int
}

fun take_a<T A>(x T) void {}

fun fwd<U B>(x U) void {
    take_a(x)
}
```

```error
test.met:3:18: unknown type: Nope
        fun A.f(x A) Int
        fun A.g(x A) Nope
                     ^^^^
    }

test.met:13:5: type parameter U with constraint test.B does not satisfy shape test.A
    fun fwd<U B>(x U) void {
        take_a(x)
        ^^^^^^^^^
    }
```

**Type-param argument without any shape constraint**

Inside `pass` there is no concrete type to look a `greet` up on, only `U`,
so `U`'s own constraint has to promise the shape. It has none.

```metall module
shape Greeter {
    fun Greeter.greet(g Greeter) Int
}

fun call_it<T Greeter>(v T) Int { v.greet() }

fun pass<U>(v U) Int { call_it(v) }
```

```error
test.met:7:24: type parameter U without a constraint does not satisfy shape test.Greeter
    
    fun pass<U>(v U) Int { call_it(v) }
                           ^^^^^^^^^^
```

**A constraint whose fun takes `&mut` does not satisfy one whose fun takes a value**

The `bump` of `T` may change its receiver, and `t` is immutable in `by_value`.

```metall
{
    shape ByMut { fun ByMut.bump(b &mut ByMut) void }
    shape ByValue { fun ByValue.bump(b ByValue) void }
    fun by_value<T ByValue>(t T) void { t.bump() }
    fun by_mut<T ByMut>(t T) void { by_value(t) }
}
```

```error
test.met:5:37: type mismatch: expected ByValue, got ByMut
        fun by_value<T ByValue>(t T) void { t.bump() }
        fun by_mut<T ByMut>(t T) void { by_value(t) }
                                        ^^^^^^^^^^^
    }
```

```error:self-host
test.met:5:37: type T does not satisfy shape ByValue: method bump has signature fun(&mut T) void, expected fun(T) void
        fun by_value<T ByValue>(t T) void { t.bump() }
        fun by_mut<T ByMut>(t T) void { by_value(t) }
                                        ^^^^^^^^^^^
    }
```

**A constraint whose fun takes a value does not satisfy one whose fun takes `&`**

The `get` of `T` may take its receiver by value, and `by_ref` only has a
reference to pass.

```metall
{
    shape ByValue { fun ByValue.get(b ByValue) Int }
    shape ByRef { fun ByRef.get(b &ByRef) Int }
    fun by_ref<T ByRef>(t &T) Int { t.get() }
    fun by_value<T ByValue>(t T) Int { by_ref(&t) }
}
```

```error
test.met:5:40: type mismatch: expected ByRef, got ByValue
        fun by_ref<T ByRef>(t &T) Int { t.get() }
        fun by_value<T ByValue>(t T) Int { by_ref(&t) }
                                           ^^^^^^^^^^
    }
```

```error:self-host
test.met:5:40: type T does not satisfy shape ByRef: method get has signature fun(T) Int, expected fun(&T) Int
        fun by_ref<T ByRef>(t &T) Int { t.get() }
        fun by_value<T ByValue>(t T) Int { by_ref(&t) }
                                           ^^^^^^^^^^
    }
```

**A constraint whose fun takes `&` does not satisfy one whose fun takes a value**

The `get` of `T` takes a reference, and `by_value` passes a value.

```metall
{
    shape ByRef { fun ByRef.get(b &ByRef) Int }
    shape ByValue { fun ByValue.get(b ByValue) Int }
    fun by_value<T ByValue>(t T) Int { t.get() }
    fun by_ref<T ByRef>(t T) Int { by_value(t) }
}
```

```error
test.met:5:36: type mismatch: expected ByValue, got ByRef
        fun by_value<T ByValue>(t T) Int { t.get() }
        fun by_ref<T ByRef>(t T) Int { by_value(t) }
                                       ^^^^^^^^^^^
    }
```

```error:self-host
test.met:5:36: type T does not satisfy shape ByValue: method get has signature fun(&T) Int, expected fun(T) Int
        fun by_value<T ByValue>(t T) Int { t.get() }
        fun by_ref<T ByRef>(t T) Int { by_value(t) }
                                       ^^^^^^^^^^^
    }
```

**A constraint whose fun takes `&` satisfies one whose fun takes `&mut`**

```metall
{
    shape ByRef { fun ByRef.get(b &ByRef) Int }
    shape ByMut { fun ByMut.get(b &mut ByMut) Int }
    fun by_mut<T ByMut>(t &mut T) Int { t.get() }
    fun by_ref<T ByRef>(t &mut T) Int { by_mut(t) }
}
```

```error
```

**A constraint does not satisfy another whose fun has a different first parameter without a receiver**

```metall
{
    shape FromInt { fun FromInt.make(n Int) FromInt }
    shape FromStr { fun FromStr.make(s Str) FromStr }
    fun from_str<T FromStr>(t T) T { T.make("x") }
    fun from_int<T FromInt>(t T) T { from_str(t) }
}
```

```error
test.met:5:38: type mismatch: expected FromStr, got FromInt
        fun from_str<T FromStr>(t T) T { T.make("x") }
        fun from_int<T FromInt>(t T) T { from_str(t) }
                                         ^^^^^^^^^^^
    }
```

```error:self-host
test.met:5:38: type T does not satisfy shape FromStr: method make has signature fun(Int) T, expected fun(Str) T
        fun from_str<T FromStr>(t T) T { T.make("x") }
        fun from_int<T FromInt>(t T) T { from_str(t) }
                                         ^^^^^^^^^^^
    }
```

**A constraint demanding a private fun does not satisfy one demanding a pub fun**

```metall module
shape PublicFoo { pub fun PublicFoo.foo(x PublicFoo) Int }
shape PrivateFoo { fun PrivateFoo.foo(x PrivateFoo) Int }
fun call_foo<T PublicFoo>(t T) Int { t.foo() }
fun caller<U PrivateFoo>(u U) Int { call_foo(u) }
```

```error
test.met:4:37: type mismatch: expected PublicFoo, got PrivateFoo
    fun call_foo<T PublicFoo>(t T) Int { t.foo() }
    fun caller<U PrivateFoo>(u U) Int { call_foo(u) }
                                        ^^^^^^^^^^^
```

```error:self-host
test.met:4:37: type U does not satisfy shape PublicFoo: method foo must be public
    fun call_foo<T PublicFoo>(t T) Int { t.foo() }
    fun caller<U PrivateFoo>(u U) Int { call_foo(u) }
                                        ^^^^^^^^^^^
```

**Whether a demanded fun is pub is read off the shape, not off its signature**

`PublicFoo` demands a public `foo` and `PrivateFoo` promises a private one,
which is written on the two declarations and settles the call whatever the
signatures say. `Nope` does not exist, and that is the other thing to fix.

```metall module
shape PublicFoo {
    pub fun PublicFoo.foo(x PublicFoo) Nope
}

shape PrivateFoo {
    fun PrivateFoo.foo(x PrivateFoo) Int
}

fun call_foo<T PublicFoo>(t T) Int {
    t.foo()
}

fun caller<U PrivateFoo>(u U) Int {
    call_foo(u)
}
```

```error
test.met:2:40: unknown type: Nope
    shape PublicFoo {
        pub fun PublicFoo.foo(x PublicFoo) Nope
                                           ^^^^
    }

test.met:14:5: type mismatch: expected PublicFoo, got PrivateFoo
    fun caller<U PrivateFoo>(u U) Int {
        call_foo(u)
        ^^^^^^^^^^^
    }
```

**A struct field compiles when the method its type argument needs is declared further down**

`Wrap<Conn>` needs `Conn.read`, which stands below `Client`. Nothing is
reported, because the order of the declarations does not matter.

```metall module
shape Reader {
    fun Reader.read(r &mut Reader) Int
}

struct Wrap<R Reader> { r &mut R }

struct Client { w &mut Wrap<Conn> }

struct Conn { n Int }

fun Conn.read(c &mut Conn) Int { c.n }

fun main() void {}
```

**A union variant compiles when the method its type argument needs is declared further down**

```metall module
shape Reader {
    fun Reader.read(r &mut Reader) Int
}

struct Wrap<R Reader> { r &mut R }

union Input = Int | Wrap<Conn>

struct Conn { n Int }

fun Conn.read(c &mut Conn) Int { c.n }

fun main() void {}
```

**A signature compiles when the method its type argument needs is declared further down**

`take` stands above `Conn.read`, and `Conn.read` itself takes a `Wrap<Conn>`.

```metall module
shape Reader {
    fun Reader.read(r &mut Reader, other &Wrap<Conn>) Int
}

struct Wrap<R Reader> { r &mut R }

struct Conn { n Int }

fun take(w &mut Wrap<Conn>) void {}

fun Conn.read(c &mut Conn, other &Wrap<Conn>) Int { c.n }

fun main() void {}
```

**The default of a type parameter compiles when the method it needs is declared further down**

```metall module
shape Reader {
    fun Reader.read(r &mut Reader) Int
}

struct Wrap<R Reader = Conn> { r &mut R }

struct Conn { n Int }

fun Conn.read(c &mut Conn) Int { c.n }

fun main() void {}
```

```error:self-host
test.met:5:22: expected `,` or `>`, got `=`
    
    struct Wrap<R Reader = Conn> { r &mut R }
                         ^
    
```

**A struct in a block compiles when the method its type argument needs is declared further down**

```metall
{
    shape Reader { fun Reader.read(r &Reader) Int }
    struct Wrap<R Reader> { r R }
    struct Client { w Wrap<Conn> }
    struct Conn { n Int }
    fun Conn.read(c &Conn) Int { c.n }

    Client(Wrap<Conn>(Conn(1)))
}
```

**A struct field is an error when no declaration provides the method its type argument needs**

`Conn` has no `read`. The mistake is reported once, at the field. The call
`c.w.go()` uses the same type and adds no second report.

```metall module
shape Reader {
    fun Reader.read(r &mut Reader) Int
}

struct Wrap<R Reader> { r &mut R }

fun Wrap.go(w &Wrap) Int { 1 }

struct Client { w &mut Wrap<Conn> }

struct Conn { n Int }

fun use_it(c &Client) Int { c.w.go() }

fun main() void {}
```

```error
test.met:9:24: type test.Conn does not satisfy shape Reader: missing method read
    
    struct Client { w &mut Wrap<Conn> }
                           ^^^^^^^^^^
```

**A field of an associated type has the type that a method further down gives it**

`Count.next` returns an Int, so `h.p.peeked` is an Int. Without that the
return type of `get` would not match. `Deep` reaches `Peek<Count>` only
through its own type parameter.

```metall module
shape Source<Item> {
    fun Source.next(s &Source) Item
}

struct Peek<S Source> { peeked S.Item }

struct Deep<S Source> { p Peek<S> }

struct Holder { p Peek<Count>  d Deep<Count> }

struct Count { n Int }

let first = Peek<Count>(1)

fun get(h &Holder) Int { h.p.peeked + h.d.p.peeked + first.peeked }

fun Count.next(c &Count) Int { c.n }

fun main() void {}
```

**A field of an associated type has the backing type of an enum that is declared further down**

The compiler crashed on this program, because `Color` had no backing type yet
when the field of `Raw<Color>` was read.

```metall module
struct Raw<T Enum> { value T.Item }

struct Holder { r Raw<Color> }

enum Color U8 = red | green

fun get(h &Holder) U8 { h.r.value }

fun main() void {}
```

**A struct that contains itself through an associated type is an error**

`Count.next` makes `S.Item` a `Holder`, so `Holder` holds a `Peek` that holds
a `Holder`.

```metall module
shape Source<Item> {
    fun Source.next(s &Source) Item
}

struct Peek<S Source> { peeked S.Item }

struct Holder { p Peek<Count> }

struct Count { n Int }

fun Count.next(c &Count) Holder { c.next() }

fun main() void {}
```

```error
test.met:7:17: recursive type Holder has infinite size; break the cycle with a reference (`&` or `?&`)
    
    struct Holder { p Peek<Count> }
                    ^^^^^^^^^^^^^
```

## Sync

`sync` marks a value safe to hand to another thread. A function never declares
it: it follows from what the function captures, and a destination that demands
`sync` accepts only a function that has it.

**a function is sync when it captures only sync values, by value**

Every capture must be taken by value and be of a sync type. `fun[&counter]`
captures by reference, which points back into the frame it came from, and
`fun[h]` captures a `Handle` that holds a reference of its own. Neither is
sync, so neither may be passed to `run`.

```metall module
struct Job { id Int }

struct Handle { at &Int }

fun run(f sync fun() Int) Int { f() }

fun main() void {
    let job = Job(7)
    DebugIntern.print_int(run(fun[job]() Int { job.id }))
    mut counter = 1
    DebugIntern.print_int(run(fun[&counter]() Int { counter.* }))
    let n = 3
    let h = Handle(&n)
    DebugIntern.print_int(run(fun[h]() Int { h.at.* }))
}
```

```error
test.met:11:35: capture `counter` keeps this function from being sync: a sync function captures only sync values, by value
        mut counter = 1
        DebugIntern.print_int(run(fun[&counter]() Int { counter.* }))
                                      ^^^^^^^^
        let n = 3

test.met:14:35: capture `h` keeps this function from being sync: a sync function captures only sync values, by value
        let h = Handle(&n)
        DebugIntern.print_int(run(fun[h]() Int { h.at.* }))
                                      ^
    }
```

**A function literal that differs from a sync fun type in more than its captures is a type mismatch**

`fun[&counter](n Int)` captures by reference, but it also takes a parameter
`run` never passes, so the two fun types are what is reported.

```metall module
fun run(f sync fun() Int) Int { f() }

fun main() void {
    mut counter = 1
    DebugIntern.print_int(run(fun[&counter](n Int) Int { counter.* + n }))
}
```

```error
test.met:5:31: type mismatch: expected sync fun() Int, got fun(Int) Int
        mut counter = 1
        DebugIntern.print_int(run(fun[&counter](n Int) Int { counter.* + n }))
                                  ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A declaration overrides what its members would say**

`unsync` on a declaration makes its values unsafe to share whatever they hold,
so `Plain` is not sync despite its lone `Int`. `unsafe sync` goes the other
way and vouches for `Vouched`, whose reference would otherwise rule it out.

```metall module
unsync struct Plain { n Int }

unsafe sync struct Vouched { at &Int }

fun run(f sync fun() Int) Int { f() }

fun main() void {
    let p = Plain(1)
    DebugIntern.print_int(run(fun[p]() Int { p.n }))
    let n = 2
    let v = Vouched(&n)
    DebugIntern.print_int(run(fun[v]() Int { v.at.* }))
}
```

```error
test.met:9:35: capture `p` keeps this function from being sync: a sync function captures only sync values, by value
        let p = Plain(1)
        DebugIntern.print_int(run(fun[p]() Int { p.n }))
                                      ^
        let n = 2
```

```error:self-host
```

**A sync declaration needs the unsafe keyword**

Everything else about sync follows from what a type can reach. Writing `sync`
overrides that and asserts the type is safe to share anyway, which is a
soundness claim only the author can make and only in writing.

```metall module
sync struct Shared { data Int }

fun main() void {}
```

```error
test.met:1:6: a sync struct must be declared `unsafe sync struct`: asserting it is safe to share across threads is a soundness claim
    sync struct Shared { data Int }
         ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**A sync struct declared in a block needs the unsafe keyword too**

```metall module
fun main() void {
    sync struct Counter {
        n Int
    }
}
```

```error
test.met:2:10: a sync struct must be declared `unsafe sync struct`: asserting it is safe to share across threads is a soundness claim
    fun main() void {
        sync struct Counter {
             ^
            n Int
        }
        ^
    }
```

**unsafe on a type declaration only accompanies sync**

The soundness claim is the only thing `unsafe` means on a struct or union, so
`unsafe` alone claims nothing and is rejected.

```metall module
unsafe struct Alone { data Int }

unsafe union Either = Int | Bool

fun main() void {}
```

```error
test.met:1:8: `unsafe` on a struct only accompanies `sync`: write `unsafe sync struct`
    unsafe struct Alone { data Int }
           ^^^^^^^^^^^^^^^^^^^^^^^^^
    

test.met:3:8: `unsafe` on a union only accompanies `sync`: write `unsafe sync union`
    
    unsafe union Either = Int | Bool
           ^^^^^^^^^^^^^^^^^^^^^^^^^
```

**A sync type parameter takes only a sync type argument**

```metall
{
    struct Box<sync T> { value T }
    struct Refs { r &Int }

    let x = 1
    let b = Box<Refs>(Refs(&x))
}
```

```error
test.met:6:13: type argument T must be sync, got Refs
        let x = 1
        let b = Box<Refs>(Refs(&x))
                ^^^^^^^^^
    }
```

**A sync type parameter that is inferred from the result of a function is an error when the result type is not sync**

The function literal captures nothing, so it is sync itself. `T` is its result
type, and a reference is not sync.

```metall module
let zero = 0

fun spawn<sync T>(f sync fun() T) void {}

fun main() void {
    spawn(fun() &Int { &zero })
}
```

```error
test.met:6:5: type argument T must be sync, got &Int
    fun main() void {
        spawn(fun() &Int { &zero })
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A closure capturing nothing is sync**

```metall
{
    fun takes_sync(f sync fun() void) void {}
    takes_sync(fun() void {})
}
```

```error
```

**A plain fun value does not fill a sync fun parameter**

```metall
{
    fun takes_sync(f sync fun() void) void {}
    fun not_sync(f fun() void) fun() void { f }

    let f = not_sync(fun() void {})
    takes_sync(f)
}
```

```error
test.met:6:16: type mismatch: expected sync fun() void, got fun() void
        let f = not_sync(fun() void {})
        takes_sync(f)
                   ^
    }
```

**A sync closure fills a plain fun parameter**

```metall
{
    fun takes_fun(f fun() void) void {}
    let x = 42
    takes_fun(fun[x]() void { _ = x })
}
```

```error
```

**A named function is sync**

```metall
{
    fun takes_sync(f sync fun(Int) Int) void {}
    fun add_one(x Int) Int { x }
    takes_sync(add_one)
}
```

```error
```

**A function that captures nothing is sync although the type of a parameter is not**

A reference is not sync. The caller passes it, so the function does not bring
it along from another thread.

```metall
{
    fun takes_sync(f sync fun(&Int) void) void {}
    fun use_ref(r &Int) void {}
    takes_sync(use_ref)
}
```

```error
```

**A function that captures nothing is sync although its result type is not**

`make` allocates in the arena that the caller passes, so its result cannot
lead back to the thread that `make` came from.

```metall module
fun make(@a Arena) &mut Int { @a.new(42) }
fun takes_sync(f sync fun(Arena) &mut Int) void {}
fun main() void {
    takes_sync(make)
}
```

```error
```

**A plain fun cannot be assigned to a sync fun binding**

```metall
{
    unsync fun plain() void {}
    mut x sync fun() void = plain
    _ = x
}
```

```error
test.met:3:29: type mismatch: expected sync fun() void, got fun() void
        unsync fun plain() void {}
        mut x sync fun() void = plain
                                ^^^^^
        _ = x
```

**A sync fun may be returned where a plain fun is promised**

```metall module
fun make_fun() fun() void {
    fun inner() void {}
    inner
}
fun main() void {
    _ = make_fun()
}
```

```error
```

**A plain fun cannot be returned where a sync fun is declared**

```metall module
fun make_sync() sync fun() void {
    unsync fun inner() void {}
    inner
}
fun main() void {
    _ = make_sync()
}
```

```error
test.met:3:5: type mismatch: expected sync fun() void, got fun() void
        unsync fun inner() void {}
        inner
        ^^^^^
    }
```

**array of sync type is sync**

```metall
{
    fun takes_sync(f sync fun() void) void {}
    let arr = [1, 2, 3]
    takes_sync(fun[arr]() void { _ = arr })
}
```

```error
```

**array of non-sync type is not sync**

```metall
{
    fun takes_sync(f sync fun() void) void {}

    mut v = 42
    mut arr = [&v]
    takes_sync(fun[arr]() void { _ = arr })
}
```

```error
test.met:6:20: capture `arr` keeps this function from being sync: a sync function captures only sync values, by value
        mut arr = [&v]
        takes_sync(fun[arr]() void { _ = arr })
                       ^^^
    }
```

**union with all sync variants is sync**

```metall module
union IntOrBool = Int | Bool
fun takes_sync(f sync fun() void) void {}
fun main() void {
    let u = IntOrBool(42)
    takes_sync(fun[u]() void { _ = u })
}
```

```error
```

**union with non-sync variant is not sync**

```metall module
union RefOrInt = &Int | Int
fun takes_sync(f sync fun() void) void {}
fun main() void {
    mut v = 42
    mut u = RefOrInt(&v)
    takes_sync(fun[u]() void { _ = u })
}
```

```error
test.met:6:20: capture `u` keeps this function from being sync: a sync function captures only sync values, by value
        mut u = RefOrInt(&v)
        takes_sync(fun[u]() void { _ = u })
                       ^
    }
```

**`unsafe sync` on a union vouches for a variant that would rule it out**

```metall module
unsafe sync union MaybeRef = &Int | Int
fun is_sync(x sync fun() void) void {}
fun main() void {
    let v = 42
    let u = MaybeRef(&v)
    is_sync(fun[u]() void { _ = u })
}
```

```error
```

**A sync union needs the unsafe keyword too**

```metall module
sync union MaybeRef = &Int | Int
fun main() void {}
```

```error
test.met:1:6: a sync union must be declared `unsafe sync union`: asserting it is safe to share across threads is a soundness claim
    sync union MaybeRef = &Int | Int
         ^^^^^^^^^^^^^^^^^^^^^^^^^^^
    fun main() void {}
```

**closure capturing sync fun is sync**

```metall
{
    fun takes_sync(f sync fun() void) void {}
    fun inner() void {}
    takes_sync(fun[inner]() void { inner() })
}
```

```error
```

**A sync type parameter takes Int**

```metall
{
    struct Box<sync T> { value T }
    let b = Box<Int>(42)
}
```

```error
```

**unsync union with all-sync variants is not sync**

```metall module
unsync union NotSync = Int | Bool
fun is_sync(f sync fun() void) void {}
fun main() void {
    let u = NotSync(42)
    is_sync(fun[u]() void { _ = u })
}
```

```error
test.met:5:17: capture `u` keeps this function from being sync: a sync function captures only sync values, by value
        let u = NotSync(42)
        is_sync(fun[u]() void { _ = u })
                    ^
    }
```

```error:self-host
```

**An `unsync` function is not sync although it captures nothing**

```metall
{
    fun takes_sync(f sync fun() void) void {}
    unsync fun inner() void {}
    takes_sync(inner)
}
```

```error
test.met:4:16: type mismatch: expected sync fun() void, got fun() void
        unsync fun inner() void {}
        takes_sync(inner)
                   ^^^^^
    }
```

**unsync fun closure with all-sync captures is not sync**

```metall
{
    fun takes_sync(f sync fun() void) void {}
    let x = 42
    takes_sync(unsync fun[x]() void { _ = x })
}
```

```error
test.met:4:23: type mismatch: expected sync fun() void, got fun() void
        let x = 42
        takes_sync(unsync fun[x]() void { _ = x })
                          ^^^^^^^^^^^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:4:16: type mismatch: expected sync fun() void, got fun() void
        let x = 42
        takes_sync(unsync fun[x]() void { _ = x })
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A binding may declare `unsync fun` and take a plain function**

```metall
{
    fun is_sync(x Int) void { _ = x }
    mut x unsync fun(Int) void = is_sync
    _ = x
}
```

```error
```

**struct with unsync field is not sync**

```metall module
unsync struct Inner { x Int }
struct Outer { i Inner }
fun is_sync(f sync fun() void) void {}
fun main() void {
    let o = Outer(Inner(1))
    is_sync(fun[o]() void { _ = o })
}
```

```error
test.met:6:17: capture `o` keeps this function from being sync: a sync function captures only sync values, by value
        let o = Outer(Inner(1))
        is_sync(fun[o]() void { _ = o })
                    ^
    }
```

```error:self-host
```

**a function that captures an arena is not sync**

An arena is not made for two threads, so a function that holds one cannot be
handed to another thread.

```metall module
fun is_sync(f sync fun() void) void {}

fun main() void {
    let @a = Arena()
    is_sync(fun[@a]() void {
        let n = @a.new(1)
    })
}
```

```error
test.met:5:17: capture `@a` keeps this function from being sync: a sync function captures only sync values, by value
        let @a = Arena()
        is_sync(fun[@a]() void {
                    ^^
            let n = @a.new(1)
```

**A sync type parameter is an error for a struct that is declared further down and is not sync**

`Inner` holds a reference, so `Shared<Inner>` is an error. The order matters
for this case: `Outer` stands above `Inner`, so the field `r` is not known yet
when `Shared<Inner>` is read. The call of `lock` adds no second report.

```metall module
struct Shared<sync T> { value T }

fun Shared.lock(s &Shared) Int { 1 }

struct Outer { s Shared<Inner> }

struct Inner { r &Int }

fun use_it(o &Outer) Int { o.s.lock() }

fun main() void {}
```

```error
test.met:5:18: type argument T must be sync, got Inner
    
    struct Outer { s Shared<Inner> }
                     ^^^^^^^^^^^^^
```

**A sync type parameter takes a struct whose field is of an associated type that is sync**

`Inner` is sync only because `Count.next` makes `S.Item` an Int. That is known
last, after `Shared<Inner>` and `Peek<Count>` are read.

```metall module
shape Source<Item> {
    fun Source.next(s &Source) Item
}

struct Peek<S Source> { peeked S.Item }

struct Shared<sync T> { value T }

struct Outer { s Shared<Inner> }

struct Inner { p Peek<Count> }

struct Count { n Int }

fun Count.next(c &Count) Int { c.n }

fun main() void {}
```

## Modules

A case with `module.<name>` fences checks against those modules alongside it,
the way a program is checked against the modules it imports.

**the modules every case below imports**

```metall
```

```module.std.ffi
pub unsync struct Ptr<T> {}
pub unsync struct PtrMut<T> {}
```

```module.generic
pub struct Pair<A, B> { pub first A pub second B }
pub fun identity<T>(x T) T { x }
```

```module.broken
pub fun scale(factor Nope) Int { 1 }
```

```module.lib
pub struct Point { pub x Int pub y Int }
pub struct Secret { hidden Int }
struct Priv { pub n Int }
pub fun make_priv() Priv { Priv(7) }
pub struct RefHolder { pub r &mut Int }
pub fun make_mixed() Mixed { Mixed(1, 2) }
pub struct Mixed { pub visible Int internal Int }
pub fun get_lib() Int { 42 }
pub fun Point.sum(p Point) Int { p.x + p.y }
pub fun Point.origin() Point { Point(0, 0) }
fun Point.secret(p Point) Int { p.x }
fun internal_helper() Int { 99 }
pub let public_const = 42
let private_const = 99
pub enum IOErr U8 = not_found | denied
pub union Either = Int | Str
```

```module.lib_test
use lib
pub fun test_internal() Int { lib.internal_helper() }
```

```module.geo
struct Meter { pub n Int }
```

```module.geo_test
use geo.Meter

pub fun Meter.double(m Meter) Int { m.n * 2 }
```

```module.extra
pub fun Str.bytes_len(s Str) Int { 2 }
pub let Int.answer = 42
```

```module.local.hello
pub fun get_hello() Str { "hello" }
```

```module.priv
fun secret() Int { 7 }
pub fun ok() Int { 1 }
```

```module.priv_test
pub use priv.secret
```

```module.reexport
pub use lib.Point
pub use lib.get_lib
use lib.Secret
pub use generic.identity
```

```module.errs_a
pub enum IOErr Err = not_found | denied
```

```module.errs_b
pub enum IOErr Err = not_found | timed_out
```

```module.shapes
pub shape Showable {
    pub fun Showable.show(self Showable) Int
}
pub fun show<T Showable>(x T) Int { x.show() }
pub fun show_twice<T Showable>(x T) Int { show.<T>(x) + show.<T>(x) }
```

**A module may be imported and not used**

```metall module
use lib
fun main() void {}
```

```error
```

**A `local.` module may be imported and not used**

```metall module
use local.hello
fun main() void {}
```

```error
```

**A function is called through the module name**

```metall module
use lib
fun main() void { _ = lib.get_lib() }
```

```error
```

**A call through the module name has the declared return type**

```metall module
use lib
fun main() void { let x = lib.get_lib() }
```

```error
```

**An imported struct is constructed and read through the module name**

```metall module
use lib
fun main() void { let p = lib.Point(1, 2) _ = p.x _ = p.y }
```

```error
```

**A method on an imported struct is called on the value**

```metall module
use lib
fun main() void { let p = lib.Point(1, 2) _ = p.sum() }
```

```error
```

**A method on an imported struct may be called by naming its owner**

```metall module
use lib
fun main() void { let p = lib.Point(1, 2) _ = lib.Point.sum(p) }
```

```error
```

**An imported function may be bound to a name**

```metall module
use lib
fun main() void { let f = lib.get_lib _ = f() }
```

```error
```

**A `local.` module's function is called through its last name**

```metall module
use local.hello
fun main() void { let s = hello.get_hello() }
```

```error
```

**A module may be imported under another name**

```metall module
use l = lib
fun main() void { _ = l.get_lib() }
```

```error
```

**An imported generic function may be called with a type argument**

```metall module
use generic
fun main() void { let x = generic.identity.<Int>(42) }
```

```error
```

**An imported generic function takes its type argument from the argument**

```metall module
use generic
fun main() void { let x = generic.identity(42) }
```

```error
```

**An imported generic struct is constructed with its type arguments**

```metall module
use generic
fun main() void {
    let p = generic.Pair<Int, Str>(1, "hi")
    _ = p.first
    _ = p.second
}
```

```error
```

**A type here satisfies a shape declared in another module**

```metall module
use shapes

pub struct Widget { pub value Int }
pub fun Widget.show(w Widget) Int { w.value }

fun main() void {
    let w = Widget(42)
    let r = shapes.show_twice(w)
}
```

```error
```

**`use lib.Point` brings the name in**

```metall module
use lib.Point
fun main() void {
    let p = Point(1, 2)
    _ = p.x
}
```

```error
```

**A symbol may be imported under another name**

```metall module
use Pt = lib.Point
fun main() void {
    let p Pt = Pt(1, 2)
    _ = p.sum()
    _ = Pt.sum(p)
}
```

```error
```

**A function may be imported by name**

```metall module
use lib.get_lib
fun main() void {
    _ = get_lib()
}
```

```error
```

**A constant may be imported by name**

```metall module
use lib.public_const
fun main() void {
    let x = public_const
}
```

```error
```

**An enum may be imported by name**

```metall module
use lib.IOErr
fun main() void {
    let e IOErr = IOErr.not_found
    _ = IOErr.denied.tag
}
```

```error
```

**an enum variant through a module-qualified type**

```metall module
use lib
fun main() void {
    let e lib.IOErr = lib.IOErr.denied
}
```

```error
```

**A union may be imported by name, and a value wraps into it**

```metall module
use lib.Either
fun main() void {
    let u Either = 5
}
```

```error
```

**An imported type's methods are reached on the value and by name**

```metall module
use lib.Point
fun main() void {
    let p = Point(1, 2)
    _ = p.sum()
    _ = Point.sum(p)
    let o Point = Point.origin()
}
```

```error
```

**A `pub use` symbol is reachable through the re-exporting module**

```metall module
use reexport
fun main() void {
    let p = reexport.Point(1, 2)
    _ = reexport.get_lib()
}
```

```error
```

**A re-exported symbol may itself be imported by name**

```metall module
use reexport.Point
fun main() void {
    let p = Point(1, 2)
}
```

```error
```

**A re-exported generic function may be called**

```metall module
use reexport
fun main() void {
    let x = reexport.identity(5)
}
```

```error
```

**A generic struct may be imported by name**

```metall module
use generic.Pair
fun main() void {
    let p = Pair<Int, Str>(1, "hi")
    _ = p.first
}
```

```error
```

**An imported shape may bound a type parameter**

```metall module
use shapes.Showable
pub struct Widget { pub v Int }
pub fun Widget.show(w Widget) Int { w.v }
fun render<T Showable>(x T) Int { x.show() }
fun main() void {
    _ = render(Widget(1))
}
```

```error
```

**imported type in field, param, and return positions**

```metall module
use lib.Point
struct Holder { pub p Point }
fun mid(a Point) Point { a }
fun main() void {
    let h = Holder(mid(Point(1, 2)))
    _ = h.p.x
}
```

```error
```

**match on an imported enum**

```metall module
use lib.IOErr
fun classify(e IOErr) Int {
    match e {
        case IOErr.not_found: 1
        case IOErr.denied: 2
    }
}
fun main() void {
    _ = classify(IOErr.not_found)
}
```

```error
```

**match on an imported union**

```metall module
use lib.Either
fun first(u Either) Int {
    match u {
        case Int n: n
        case Str s: 0
    }
}
fun main() void {
    _ = first(5)
}
```

```error
```

**A method may be named through the re-exporting module**

```metall module
use reexport
fun main() void {
    let p = reexport.Point(1, 2)
    _ = reexport.Point.sum(p)
}
```

```error
```

**a non-void call in statement position is held to the function's return type**

```metall module
use lib

fun main() void { lib.get_lib() }
```

```error
test.met:3:19: type mismatch: expected void, got Int
    
    fun main() void { lib.get_lib() }
                      ^^^^^^^^^^^^^
```

**A method may not be declared on a type another module declares**

`Point` is imported, not declared here, and importing a type does not make it
this module's. `lib` declares it, so `lib` is the only place a member of it may
be declared.

```metall module
use lib.Point

fun Point.twice(p Point) Int { p.x * 2 }

fun main() void {}
```

```error
test.met:3:5: cannot declare a method on `Point`: module lib declares it
    
    fun Point.twice(p Point) Int { p.x * 2 }
        ^^^^^^^^^^^
```

**A `_test` companion may not declare a method on the types it tests**

A companion sees the private declarations of the module it tests, which is what
lets `geo_test` name `geo`'s private `Meter` at all. Seeing a type is not
declaring it: `geo` declares `Meter`, so `geo` is where every member of it is
declared.

```metall module
use geo_test

fun main() void {}
```

```error
lib/geo_test.met:3:9: cannot declare a method on `Meter`: module geo declares it
    
    pub fun Meter.double(m Meter) Int { m.n * 2 }
            ^^^^^^^^^^^^
```

**A module may not declare a member on a type the prelude declares**

The prelude's types belong to the prelude, whether the member written on one is
a method or a constant. `Str` already has a `bytes_len`, and a second one
declared here would take the name from it for every module in the program.

```metall module
use extra

fun main() void {}
```

```error
lib/extra.met:1:9: cannot declare a method on `Str`: the prelude declares it
    pub fun Str.bytes_len(s Str) Int { 2 }
            ^^^^^^^^^^^^^
    pub let Int.answer = 42

lib/extra.met:2:9: cannot declare a constant on `Int`: the prelude declares it
    pub fun Str.bytes_len(s Str) Int { 2 }
    pub let Int.answer = 42
            ^^^^^^^^^^
    
```

**A program may not declare a method on a type the prelude declares**

```metall module
fun Str.bytes_len(s Str) Int { 2 }

fun main() void {}
```

```error
test.met:1:5: cannot declare a method on `Str`: the prelude declares it
    fun Str.bytes_len(s Str) Int { 2 }
        ^^^^^^^^^^^^^
    
```

**A type parameter may be bound by a shape named through its module**

```metall module
use shapes

pub struct Widget { pub value Int }
pub fun Widget.show(w Widget) Int { w.value }

fun show_here<T shapes.Showable>(x T) Int { x.show() }

fun main() void {
    let w = Widget(42)
    let r = show_here.<Widget>(w)
}
```

```error
```

**A module path must name a symbol the module declares**

```metall module
use lib
fun main() void { lib.unknown() }
```

```error
test.met:2:19: symbol not defined in lib: unknown
    use lib
    fun main() void { lib.unknown() }
                      ^^^^^^^^^^^
```

**An imported function is held to its parameter count**

```metall module
use lib
fun main() void { lib.get_lib("oops") }
```

```error
test.met:2:19: expected at most 0 arguments, got 1
    use lib
    fun main() void { lib.get_lib("oops") }
                      ^^^^^^^^^^^^^^^^^^^
```

**An imported generic struct needs an argument for every type parameter**

```metall module
use generic
fun main() void { generic.Pair<Int>(1) }
```

```error
test.met:2:19: type argument count mismatch: expected 2, got 1
    use generic
    fun main() void { generic.Pair<Int>(1) }
                      ^^^^^^^^^^^^^^^^^
```

**An imported generic function takes only the type parameters it declares**

```metall module
use generic
fun main() void { generic.identity.<Int, Str>(42) }
```

```error
test.met:2:19: type argument count mismatch: expected 1, got 2
    use generic
    fun main() void { generic.identity.<Int, Str>(42) }
                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**test module can access non-pub symbols in its subject module**

```metall module
use lib_test
fun main() void { _ = lib_test.test_internal() }
```

```error
```

**A function that is not pub cannot be called from another module**

```metall module
use lib
fun main() void { _ = lib.internal_helper() }
```

```error
test.met:2:23: lib::internal_helper is not public
    use lib
    fun main() void { _ = lib.internal_helper() }
                          ^^^^^^^^^^^^^^^^^^^
```

```error:self-host
test.met:2:23: lib.internal_helper is not public
    use lib
    fun main() void { _ = lib.internal_helper() }
                          ^^^^^^^^^^^^^^^^^^^
```

**A struct with a non-pub field cannot be constructed from another module**

```metall module
use lib
fun main() void {
    let s = lib.Secret(1)
}
```

```error
test.met:3:13: cannot construct lib.Secret from outside its module: field hidden is not public
    fun main() void {
        let s = lib.Secret(1)
                ^^^^^^^^^^^^^
    }
```

**a pub function may return a non-pub type**

`lib.Priv` cannot be named from here, but a value of it flows out of
`make_priv` all the same, and its pub field reads like any other.

```metall module
use lib
fun main() void {
    let p = lib.make_priv()
    _ = p.n
}
```

```error
```

**A pub constant may be read from another module**

```metall module
use lib
fun main() void { _ = lib.public_const }
```

```error
```

**A pub `&mut` field may be written through from another module**

```metall module
use lib

fun main() void {
    mut x = 42
    let h = lib.RefHolder(&mut x)
    h.r.* = 99
}
```

```error
```

**A pub field of a mut binding may be assigned from another module**

```metall module
use lib

fun main() void {
    mut x = 42
    mut y = 99
    mut h = lib.RefHolder(&mut x)
    h.r = &mut y
}
```

```error
```

**A field that is not pub cannot be reached from another module**

```metall module
use lib

fun main() void {
    mut m = lib.make_mixed()
    m.internal = 99
}
```

```error
test.met:5:7: field lib.Mixed.internal is not public
        mut m = lib.make_mixed()
        m.internal = 99
          ^^^^^^^^
    }
```

**cannot re-export a module**

```metall module
pub use lib
fun main() void {}
```

```error
test.met:1:5: cannot re-export a module; only symbols can be re-exported
    pub use lib
        ^^^^^^^
    fun main() void {}
```

**An import must name a symbol the module declares**

```metall module
use lib.Nope
fun main() void {}
```

```error
test.met:1:1: symbol not defined in lib: Nope
    use lib.Nope
    ^^^^^^^^^^^^
    fun main() void {}
```

**A symbol that is not pub cannot be imported**

```metall module
use lib.internal_helper
fun main() void {}
```

```error
test.met:1:1: lib::internal_helper is not public
    use lib.internal_helper
    ^^^^^^^^^^^^^^^^^^^^^^^
    fun main() void {}
```

```error:self-host
test.met:1:1: lib.internal_helper is not public
    use lib.internal_helper
    ^^^^^^^^^^^^^^^^^^^^^^^
    fun main() void {}
```

**A `use` without `pub` does not re-export the symbol**

```metall module
use reexport
fun main() void {
    _ = reexport.Secret(1)
}
```

```error
test.met:3:9: reexport::Secret is not public
    fun main() void {
        _ = reexport.Secret(1)
            ^^^^^^^^^^^^^^^
    }
```

```error:self-host
test.met:3:9: reexport.Secret is not public
    fun main() void {
        _ = reexport.Secret(1)
            ^^^^^^^^^^^^^^^
    }
```

**a non-pub type cannot be named in a signature**

A value of the type may cross the boundary, but the name may not: nothing
outside `lib` can write `lib.Priv` down.

```metall module
use lib
fun show(p lib.Priv) void {}
fun main() void {}
```

```error
test.met:2:12: lib::Priv is not public
    use lib
    fun show(p lib.Priv) void {}
               ^^^^^^^^
    fun main() void {}
```

```error:self-host
test.met:2:12: lib.Priv is not public
    use lib
    fun show(p lib.Priv) void {}
               ^^^^^^^^
    fun main() void {}
```

**a call on a value respects method visibility**

```metall module
use lib
fun main() void {
    let p = lib.Point(1, 2)
    _ = p.secret()
}
```

```error
test.met:4:11: method lib.Point.secret is not public
        let p = lib.Point(1, 2)
        _ = p.secret()
              ^^^^^^
    }
```

**static call through an import respects method visibility**

```metall module
use lib.Point
fun main() void {
    let p = Point(1, 2)
    _ = Point.secret(p)
}
```

```error
test.met:4:15: method lib.Point.secret is not public
        let p = Point(1, 2)
        _ = Point.secret(p)
                  ^^^^^^
    }
```

**A type must be imported under a capitalized name**

```metall module
use point = lib.Point
fun main() void {}
```

```error
test.met:1:1: a type imported as `point` must be capitalized
    use point = lib.Point
    ^^^^^^^^^^^^^^^^^^^^^
    fun main() void {}
```

**A value must be imported under a name that is not capitalized**

```metall module
use Get = lib.get_lib
fun main() void {}
```

```error
test.met:1:1: a value imported as `Get` must not be capitalized
    use Get = lib.get_lib
    ^^^^^^^^^^^^^^^^^^^^^
    fun main() void {}
```

**import name collides with a local declaration**

```metall module
use lib.Point
struct Point { x Int }
fun main() void {}
```

```error
test.met:2:8: symbol already defined: Point
    use lib.Point
    struct Point { x Int }
           ^^^^^
    fun main() void {}
```

**A whole-module rename must stay lowercase**

```metall module
use M = lib
fun main() void {}
```

```error
test.met:1:1: a module imported as `M` must not be capitalized
    use M = lib
    ^^^^^^^^^^^
    fun main() void {}
```

**a _test companion cannot re-export a private symbol**

```metall module
use priv_test
fun main() void {}
```

```error
lib/priv_test.met:1:5: priv::secret is not public
    pub use priv.secret
        ^^^^^^^^^^^^^^^
```

```error:self-host
lib/priv_test.met:1:5: priv.secret is not public
    pub use priv.secret
        ^^^^^^^^^^^^^^^
```

**two modules may each add a variant of the same name to one open enum**

`errs_a` and `errs_b` both extend `Err` with an enum they both call `IOErr`,
and both call one of its variants `not_found`. They are two different
variants, so an arm for each covers something the other does not.

```metall module
use errs_a
use errs_b

fun classify(e Err) Int {
    match e {
        case errs_a.IOErr.not_found: 1
        case errs_b.IOErr.not_found: 2
        else: 0
    }
}
```

```error
```

## Exports

An `export` names a Metall function under a C symbol, so the rule is what a C
caller can be handed: the target must be one Metall function of this module
and every type in its signature must have a C spelling.

**A function taking and returning Int may be exported**

```metall module
fun add(a Int, b Int) Int { a + b }
export metall_add = add
```

```error
```

**A function returning void may be exported**

```metall module
fun do_nothing() void { }
export metall_noop = do_nothing
```

```error
```

**One C symbol may be exported once**

```metall module
fun first(a Int) Int { a }
fun second(a Int) Int { a }
export metall_dup = first
export metall_dup = second
```

```error
test.met:3:8: export name already used: metall_dup
    fun second(a Int) Int { a }
    export metall_dup = first
           ^^^^^^^^^^
    export metall_dup = second

test.met:4:8: export name already used: metall_dup
    export metall_dup = first
    export metall_dup = second
           ^^^^^^^^^^
```

**An export's target must be a function**

```metall module
let value = 42
export metall_value = value
```

```error
test.met:2:23: export target must be a function
    let value = 42
    export metall_value = value
                          ^^^^^
```

**An export's target is read whatever the export's own rules say**

Two things are wrong and neither depends on the other: `no_such_name` does not
exist, and `memory` is a name an export may not claim because the wasm module
already has one.

```metall module
export memory = no_such_name

fun main() void {
}
```

```error
test.met:1:17: symbol not defined: no_such_name
    export memory = no_such_name
                    ^^^^^^^^^^^^
    

test.met:1:8: export name "memory" is reserved because it collides with the wasm module's built-in exports
    export memory = no_such_name
           ^^^^^^
```

**An export reports nothing about a parameter whose type does not exist**

Whether C can be handed a value is settled by its type, and `factor` has none
because `Nope` does not exist. That parameter waits for the typo to be fixed
rather than naming a C rule about nothing.

```metall module
fun scale(factor Nope) Int { 1 }
export metall_scale = scale
```

```error
test.met:1:18: unknown type: Nope
    fun scale(factor Nope) Int { 1 }
                     ^^^^
    export metall_scale = scale
```

**An export still turns down a parameter C cannot take beside an unknown one**

Every parameter names a type of its own, and whether C can take it is settled
by that type alone. `name` is a `Str` whatever `tag` turned out to be, and a
`Str` has no C spelling, so the export is reported now.

```metall module
fun greet(name Str, tag Nope) void {}
export metall_greet = greet
```

```error
test.met:1:25: unknown type: Nope
    fun greet(name Str, tag Nope) void {}
                            ^^^^
    export metall_greet = greet

test.met:1:11: parameter type 'Str' is not exportable to C
    fun greet(name Str, tag Nope) void {}
              ^^^^^^^^
    export metall_greet = greet
```

**The export rules that read the declaration outlive an unknown type in it**

Being `extern` and having type parameters are written on the declaration
itself rather than in its types, so a typo in the signature hides neither.
`abs` is extern and `id` is generic, and both exports are reported for that.

```metall module
extern fun abs(x Nope) Int

fun id<T>(x T, y Nope) T {
    x
}

export metall_abs = abs
export metall_id = id
```

```error
test.met:1:18: unknown type: Nope
    extern fun abs(x Nope) Int
                     ^^^^
    

test.met:3:18: unknown type: Nope
    
    fun id<T>(x T, y Nope) T {
                     ^^^^
        x

test.met:7:21: cannot export a builtin or extern function
    
    export metall_abs = abs
                        ^^^
    export metall_id = id

test.met:8:20: cannot export a generic function
    export metall_abs = abs
    export metall_id = id
                       ^^
    
```

**Only the module that declares a function may export it, whatever its signature**

The symbol an export claims belongs to the whole linked program, so only the
module that declares the function may claim one. Which module `scale` was
declared in reads the same however its parameter types turned out, so
importing it changes nothing.

```metall module
use broken.scale

export metall_scale = scale

fun main() void {
}
```

```error
lib/broken.met:1:22: unknown type: Nope
    pub fun scale(factor Nope) Int { 1 }
                         ^^^^
test.met:3:23: export target must be declared in the current main module
    
    export metall_scale = scale
                          ^^^^^
    
```

**A generic function has no single C signature to export**

```metall module
fun id<T>(x T) T { x }
export metall_id = id
```

```error
test.met:2:20: cannot export a generic function
    fun id<T>(x T) T { x }
    export metall_id = id
                       ^^
```

**An extern function is not this module's to export**

```metall module
extern fun abs(x Int) Int
export metall_abs = abs
```

```error
test.met:2:21: cannot export a builtin or extern function
    extern fun abs(x Int) Int
    export metall_abs = abs
                        ^^^
```

**A Str parameter has no C spelling**

```metall module
fun greet(s Str) void { }
export metall_greet = greet
```

```error
test.met:1:11: parameter type 'Str' is not exportable to C
    fun greet(s Str) void { }
              ^^^^^
    export metall_greet = greet
```

**A Str return has no C spelling**

```metall module
fun get_name() Str { "hello" }
export metall_get_name = get_name
```

```error
test.met:1:16: return type 'Str' is not exportable to C
    fun get_name() Str { "hello" }
                   ^^^
    export metall_get_name = get_name
```

**A void parameter has no C spelling**

```metall module
fun bad(v void) Int { 0 }
export metall_bad = bad
```

```error
test.met:1:9: parameter type 'void' is not exportable to C
    fun bad(v void) Int { 0 }
            ^^^^^^
    export metall_bad = bad
```
**A reference has no C spelling whatever it refers to**

C has no spelling for a Metall reference, and that reads off the parameter and
the return type alone. `Nope` does not exist, which is reported at each mention
and changes neither export rule. `a` is an `Int` and not a reference, which is
reported as well.

```metall module
fun greet(name &Nope) void {
}

fun ok(a Int) &Nope {
    a
}

export metall_greet = greet
export metall_ok = ok
```

```error
test.met:1:17: unknown type: Nope
    fun greet(name &Nope) void {
                    ^^^^
    }

test.met:4:16: unknown type: Nope
    
    fun ok(a Int) &Nope {
                   ^^^^
        a

test.met:5:5: type mismatch: expected &Nope, got Int
    fun ok(a Int) &Nope {
        a
        ^
    }

test.met:1:11: parameter type '&Nope' is not exportable to C
    fun greet(name &Nope) void {
              ^^^^^^^^^^
    }

test.met:4:15: return type '&Nope' is not exportable to C
    
    fun ok(a Int) &Nope {
                  ^^^^^
        a
```

**What an extern signature may carry**

C has these, so they cross as themselves: the integers and floats by width, a
`Bool`, an enum as its backing integer, a reference or an `ffi.Ptr` as a
pointer.

```metall module
use std.ffi

enum Level U8 = low

extern fun c_scalars(a Int, b U8, c I32, d F32, e Bool, f Level) void

extern fun c_pointers(a &Int, b &mut Int, c ffi.Ptr<U8>, d ffi.PtrMut<U8>) void

fun main() void {
}
```

```error
```

**What an extern signature may not carry**

Each of these is a block of memory or several values travelling together, and
C names no such argument. A `Str` and a slice are a pointer and a length, an
array is its elements, a fun value is a code pointer and a context, and Metall
fixes no C layout for a struct or a union.

```metall module
struct S {
    x Int
}

union U = Int | Bool

extern fun c_str(a Str) void

extern fun c_struct(a S) void

extern fun c_union(a U) void

extern fun c_slice(a []U8) void

extern fun c_array(a [3]Int) void

extern fun c_fun(a fun(Int) Int) void

fun main() void {
}
```

```error
test.met:7:18: extern function parameter type 'Str' cannot be passed by value across the C ABI: pass it by pointer (ffi.Ptr)
    
    extern fun c_str(a Str) void
                     ^
    

test.met:9:21: extern function parameter type 'test.S' cannot be passed by value across the C ABI: pass it by pointer (ffi.Ptr)
    
    extern fun c_struct(a S) void
                        ^
    

test.met:11:20: extern function parameter type 'test.U' cannot be passed by value across the C ABI: pass it by pointer (ffi.Ptr)
    
    extern fun c_union(a U) void
                       ^
    

test.met:13:20: extern function parameter type '[]U8' cannot be passed by value across the C ABI: pass a pointer (ffi.Ptr) and the length beside it
    
    extern fun c_slice(a []U8) void
                       ^
    

test.met:15:20: extern function parameter type '[3]Int' cannot be passed by value across the C ABI: pass it by pointer (ffi.Ptr)
    
    extern fun c_array(a [3]Int) void
                       ^
    

test.met:17:18: extern function parameter type 'fun(Int) Int' cannot be passed by value across the C ABI: pass a function pointer (ffi.fun_ptr)
    
    extern fun c_fun(a fun(Int) Int) void
                     ^
```

**A type argument that cannot be read does not excuse the rule**

`Box<Nope>` is a struct however `Nope` turns out, so what it is made of never
comes into it. The name that does not exist and the declaration that cannot
cross are two separate things to fix, and both are said.

```metall module
struct Box<T> {
    v T
}

extern fun take(b Box<Nope>) Int

fun main() void {
}
```

```error
test.met:5:23: unknown type: Nope
    
    extern fun take(b Box<Nope>) Int
                          ^^^^
    

test.met:5:17: extern function parameter type 'test.Box<Nope>' cannot be passed by value across the C ABI: pass it by pointer (ffi.Ptr)
    
    extern fun take(b Box<Nope>) Int
                    ^
```

**An extern cannot take a type parameter by value**

```metall module
extern("abs") fun myabs<T>(x T) T

fun main() void {
}
```

```error
test.met:1:25: an extern function may only use T as ffi.Ptr<T> or ffi.PtrMut<T>
    extern("abs") fun myabs<T>(x T) T
                            ^
    
```

**An extern method is held to its owner's type parameters**

`get` writes no type parameters of its own and takes `Box`'s, so `T` decides
the layout of what it returns just as surely as a `T` it declared itself. The
underline is the method's name, there being no list to point at. `size` uses
the same `T` only inside a pointer, which is one machine word whatever `T`
turns out to be.

```metall module
use std.ffi

struct Box<T> {
    v T
}

extern("box_get") fun Box.get(b ffi.Ptr<Box>) T

extern("box_size") fun Box.size(b ffi.Ptr<Box>) Int

fun main() void {
}
```

```error
test.met:7:23: an extern function may only use T as ffi.Ptr<T> or ffi.PtrMut<T>
    
    extern("box_get") fun Box.get(b ffi.Ptr<Box>) T
                          ^^^^^^^
```

**An extern cannot take a shape-constrained type parameter by value**

```metall module
shape Show {
    fun Show.show(s Show) Int
}

extern("show_it") fun show_it<T Show>(x T) Int

fun main() void {
}
```

```error
test.met:5:31: an extern function may only use T as ffi.Ptr<T> or ffi.PtrMut<T>
    
    extern("show_it") fun show_it<T Show>(x T) Int
                                  ^
    
```

**A whole list of type parameters is underlined as one**

`Nope` does not exist, which is a mistake of its own and reported on its own.

```metall module
extern("convert") fun convert<From, To>(x Nope) To

fun main() void {
}
```

```error
test.met:1:43: unknown type: Nope
    extern("convert") fun convert<From, To>(x Nope) To
                                              ^^^^
    

test.met:1:31: an extern function may only use To as ffi.Ptr<To> or ffi.PtrMut<To>
    extern("convert") fun convert<From, To>(x Nope) To
                                  ^^^^^^^^
    
```

**An extern may use a type parameter through a pointer**

A pointer is one machine word whatever it points at, so `free` is still one C
function and `myfree` is a typed Metall face on it.

```metall module
use std.ffi

extern("free") fun myfree<T>(p ffi.PtrMut<T>) void

fun main() void {
}
```

```error
```

**A type parameter may sit behind several pointers, and in the return**


```metall module
use std.ffi

extern("swap") fun swap<A, B>(a ffi.Ptr<ffi.Ptr<A>>, b ffi.Ptr<B>) ffi.PtrMut<A>

fun main() void {
}
```

```error
```

**A type parameter used both through a pointer and by value is rejected**

`p` is fine, `x` is not.

```metall module
use std.ffi

extern("f") fun f<T>(p ffi.Ptr<T>, x T) void

fun main() void {
}
```

```error
test.met:3:19: an extern function may only use T as ffi.Ptr<T> or ffi.PtrMut<T>
    
    extern("f") fun f<T>(p ffi.Ptr<T>, x T) void
                      ^
    
```

**A variadic extern is called like any other function**

C declares `int fcntl(int fd, int cmd, ...)`. The declarations below name the
parameters each one passes after the `...`, so every call is checked against
them like any other call: a literal takes the parameter's type, a generic
takes its type arguments from them, and the function can be used as a value.

```metall module
use std.ffi

extern("fcntl") fun fcntl_get(fd I32, cmd I32, ...) I32

extern("fcntl") fun fcntl_set(fd I32, cmd I32, ... flags I32) I32

extern("printf") fun printf_all(format ffi.Ptr<U8>, ... a I32, b U32, c Int, d U64, e Float, f &Int) I32

struct File {
}

extern("fprintf") fun File.print_int(f &File, format ffi.Ptr<U8>, ... n I32) I32

extern("fprintf") fun fprintf_to<F>(file ffi.PtrMut<F>, format ffi.Ptr<U8>, ... n I32) I32

fun show(format ffi.Ptr<U8>, file &File, out ffi.PtrMut<File>) void {
    let flags = unsafe fcntl_get(0, 3)
    let set = unsafe fcntl_set(0, 4, flags | 4)
    let n = 0
    let printed = unsafe printf_all(format, -1, 1, -2, 2, 2.5, &n)
    let written = unsafe file.print_int(format, 7)
    let generic = unsafe fprintf_to(out, format, 8)
    let as_value = fcntl_set
    let through_value = unsafe as_value(0, 4, 0)
}

fun main() void {
}
```

```error
```

**A parameter after `...` is declared at the type C widens it to**

C widens a smaller integer and a `Bool` to an int and an `F32` to a double
(`Float`) before it passes them in its variadic part, and the function reads
the widened value. Metall does not widen behind the caller's back, so the
declaration names the widened type. An enum passes as its backing integer, so
one backed by a `U8` is refused like a `U8`.

```metall module
use std.ffi

enum Small U8 = one | two

extern("printf") fun printf_small(format ffi.Ptr<U8>, ... a U8, b I16, c Bool, d F32, e Small) I32

fun main() void {
}
```

```error
test.met:5:61: a parameter after `...` cannot be U8: C passes it widened, declare it as U32
    
    extern("printf") fun printf_small(format ffi.Ptr<U8>, ... a U8, b I16, c Bool, d F32, e Small) I32
                                                                ^^
    

test.met:5:67: a parameter after `...` cannot be I16: C passes it widened, declare it as I32
    
    extern("printf") fun printf_small(format ffi.Ptr<U8>, ... a U8, b I16, c Bool, d F32, e Small) I32
                                                                      ^^^
    

test.met:5:74: a parameter after `...` cannot be Bool: C passes it widened, declare it as I32
    
    extern("printf") fun printf_small(format ffi.Ptr<U8>, ... a U8, b I16, c Bool, d F32, e Small) I32
                                                                             ^^^^
    

test.met:5:82: a parameter after `...` cannot be F32: C passes it widened, declare it as Float
    
    extern("printf") fun printf_small(format ffi.Ptr<U8>, ... a U8, b I16, c Bool, d F32, e Small) I32
                                                                                     ^^^
    

test.met:5:89: a parameter after `...` cannot be test.Small: C passes it widened, declare it as U32
    
    extern("printf") fun printf_small(format ffi.Ptr<U8>, ... a U8, b I16, c Bool, d F32, e Small) I32
                                                                                            ^^^^^
    
```

**A call passes every parameter after `...`**

The parameters after `...` are parameters like the ones before it. A call that
leaves one out is missing an argument.

```metall module
extern("fcntl") fun fcntl_set(fd I32, cmd I32, ... flags I32) I32

fun main() void {
    let set = unsafe fcntl_set(0, 4)
}
```

```error
test.met:4:22: missing argument: flags
    fun main() void {
        let set = unsafe fcntl_set(0, 4)
                         ^^^^^^^^^^^^^^^
    }
```


## Every expression is read

Whatever a program gets wrong in one place, every other expression written in
it is still read and still reports what is wrong inside it. Each case below
puts a name that does not exist beside a construct that cannot stand, and
expects both to be reported.

**A type argument that does not provide the shape does not hide the call's arguments**

`Showable` requires a `show` taking a `Nope`, which does not exist, so nothing
about `Guitar` can be held to that requirement and the call cannot be resolved.
The argument is an expression written at the call, so the name in it is
reported.

```metall module
shape Showable {
    fun Showable.show(self Nope) Str
}

struct Guitar {
    name Str
}

fun Guitar.show(g Guitar) Str { g.name }

fun display<T Showable>(t T) Str { t.show() }

fun main() void {
    _ = display.<Guitar>(Guitar(no_such_name()))
}
```

```error
test.met:2:28: unknown type: Nope
    shape Showable {
        fun Showable.show(self Nope) Str
                               ^^^^
    }

test.met:14:33: unknown identifier: no_such_name
    fun main() void {
        _ = display.<Guitar>(Guitar(no_such_name()))
                                    ^^^^^^^^^^^^
    }
```

**A boxed closure must be a literal, and what was handed over instead is read**

`@a.closure` relocates a closure's captures, which only a literal built at the
call allows. `f` is not one, and the call to build it is read like any other
expression.

```metall module
fun make(@a Arena) fun() Int {
    @a.closure(no_such_name())
}

fun main() void {
}
```

```error
test.met:2:5: Arena.closure() requires a closure literal, e.g. fun[c]() Int { c.* }
    fun make(@a Arena) fun() Int {
        @a.closure(no_such_name())
        ^^^^^^^^^^^^^^^^^^^^^^^^^^
    }

test.met:2:16: unknown identifier: no_such_name
    fun make(@a Arena) fun() Int {
        @a.closure(no_such_name())
                   ^^^^^^^^^^^^
    }
```

**A for-in over a range missing a bound still reads the bound that is there**

A range needs both ends to iterate over, and only one is written. What is
written is an expression like any other, so the name in it is reported too.

```metall
{
    for i in no_such_name().. {
    }
}
```

```error
test.met:2:14: for-in range requires both lower and upper bound
    {
        for i in no_such_name().. {
                 ^^^^^^^^^^^^^^^^
        }

test.met:2:14: unknown identifier: no_such_name
    {
        for i in no_such_name().. {
                 ^^^^^^^^^^^^
        }
```

**A variant's associated value and a field's default are each read**

Neither can stand: an enum with no params has nowhere to put a value, and an
associated-data field takes no default. Each is written out here, so each also
reports the name in it that does not exist. A value written on a declaration
may name anything the program declares, wherever that stands, so the two names
are looked up after the declarations themselves are read.

```metall module
enum Plain U8 = b(no_such_value)

enum Field(n Int = no_such_default) U8 = c

fun main() void {
}
```

```error
test.met:1:17: enum variant b has associated data but the enum declares no params
    enum Plain U8 = b(no_such_value)
                    ^^^^^^^^^^^^^^^^
    

test.met:3:20: associated-data field defaults are not supported; use ?T for an optional field
    
    enum Field(n Int = no_such_default) U8 = c
                       ^^^^^^^^^^^^^^^
    

test.met:1:19: unknown identifier: no_such_value
    enum Plain U8 = b(no_such_value)
                      ^^^^^^^^^^^^^
    

test.met:3:20: unknown identifier: no_such_default
    
    enum Field(n Int = no_such_default) U8 = c
                       ^^^^^^^^^^^^^^^
```

**Reading a binding whose type does not exist gives back that same type**

`r` is a reference to something `Nope` was going to be, and a reference is
never indexable however that turns out. The message names the type the way it
was written, exactly as it does for a parameter declared `&Nope`.

```metall module
fun f() void {
    let x Nope = 1
    let r = &x
    _ = r[0]
}

fun main() void {
}
```

```error
test.met:2:11: unknown type: Nope
    fun f() void {
        let x Nope = 1
              ^^^^
        let r = &x

test.met:4:9: not an array or slice: &Nope
        let r = &x
        _ = r[0]
            ^
    }
```

**A local declaration a generic function cannot carry does not hide the block around it**

A declaration written inside a generic function has to mean the same thing for
every type the function is called with, and one that takes type parameters of
its own does not. `bump` is written beside it and is read like any other
declaration, so the type it names that does not exist and the name in its body
that does not exist are both reported.

```metall module
fun describe<T>(x T) Int {
    struct Local<U> { n U }
    fun bump(t Tally) Int { no_such_name() }
    1
}

fun main() void {
    _ = describe.<Int>(1)
}
```

```error
test.met:2:5: metallc checker does not support declarations inside generic functions yet
    fun describe<T>(x T) Int {
        struct Local<U> { n U }
        ^^^^^^^^^^^^^^^^^^^^^^^
        fun bump(t Tally) Int { no_such_name() }

test.met:3:16: unknown type: Tally
        struct Local<U> { n U }
        fun bump(t Tally) Int { no_such_name() }
                   ^^^^^
        1

test.met:3:29: unknown identifier: no_such_name
        struct Local<U> { n U }
        fun bump(t Tally) Int { no_such_name() }
                                ^^^^^^^^^^^^
        1
```

```error:self-host
test.met:3:16: unknown type: Tally
        struct Local<U> { n U }
        fun bump(t Tally) Int { no_such_name() }
                   ^^^^^
        1
```

**A shape's fun takes no parameter default, and the value is read anyway**

A shape says what a fun looks like to whoever calls it, and a default value a
call leaves out is not part of that. The value is written beside the parameter
like any other, so the name in it that does not exist is reported too.

```metall
{
    shape Sh {
        fun Sh.f(s Sh, a Int = no_such_default) Int
    }
}
```

```error
test.met:3:24: metallc checker does not support shape fun parameter defaults yet
        shape Sh {
            fun Sh.f(s Sh, a Int = no_such_default) Int
                           ^^^^^^^^^^^^^^^^^^^^^^^
        }

test.met:3:32: unknown identifier: no_such_default
        shape Sh {
            fun Sh.f(s Sh, a Int = no_such_default) Int
                                   ^^^^^^^^^^^^^^^
        }
```

```error:self-host
test.met:3:24: shape fun parameters cannot have defaults: a shape's fun is called with every argument
        shape Sh {
            fun Sh.f(s Sh, a Int = no_such_default) Int
                           ^^^^^^^^^^^^^^^^^^^^^^^
        }
```

**A function literal's parameter takes no default, and the value is read anyway**

A function literal is only ever called through its fun type, and a fun type
has no defaults, so no call can leave `a` out. The value is written beside the
parameter like any other, so the name in it that does not exist is reported
too.

```metall
{
    let f = fun(a Int = no_such_default) Int { a }
}
```

```error
test.met:2:17: function literal parameters cannot have defaults: a fun value is called with every argument
    {
        let f = fun(a Int = no_such_default) Int { a }
                    ^^^^^^^^^^^^^^^^^^^^^^^
    }

test.met:2:25: unknown identifier: no_such_default
    {
        let f = fun(a Int = no_such_default) Int { a }
                            ^^^^^^^^^^^^^^^
    }
```

**A shape's fun takes no type parameters**

A shape says what a fun looks like to whoever calls it. A type parameter
belonging to the fun itself is picked fresh at every call, so no shape can say
what it will be. The signature is written in terms of `U` all the same, so
each place that reads it reports too, and the call in `go` reaches a contract
rather than a generic function.

```metall
{
    shape Mapper {
        fun Mapper.twice<U>(m Mapper, u U) U
    }
    struct Box { x Int }
    fun Box.twice<U>(b Box, u U) U { u }
    fun go<T Mapper>(t T) Int { t.twice(21) }
}
```

```error
test.met:3:26: a shape's fun cannot declare type parameters
        shape Mapper {
            fun Mapper.twice<U>(m Mapper, u U) U
                             ^
        }

test.met:3:41: unknown type: U
        shape Mapper {
            fun Mapper.twice<U>(m Mapper, u U) U
                                            ^
        }

test.met:3:44: unknown type: U
        shape Mapper {
            fun Mapper.twice<U>(m Mapper, u U) U
                                               ^
        }
```

**A name that is already taken still names its types**

The second `Point` is not a type, and the second `y` is not a field of one.
Both are still written out, so `Nope` is reported where it stands, exactly as
it would be in a struct whose name and fields are all new.

```metall module
struct Point {
    x Int
}

struct Point {
    y Int
    y Nope
}

fun main() void {
}
```

```error
test.met:5:8: symbol already defined: Point
    
    struct Point {
           ^^^^^
        y Int

test.met:7:7: unknown type: Nope
        y Int
        y Nope
          ^^^^
    }

test.met:7:5: duplicate field: y
        y Int
        y Nope
        ^^^^^^
    }
```

**A shape's second fun of a name still names its types**

`S.f` is declared twice, so only the first one is part of what `S` requires.
The second is written out with a parameter type of its own, and that type is
read where it stands.

```metall
{
    shape S {
        fun S.f(s S) Int
        fun S.f(s S, a Nope) Int
    }
}
```

```error
test.met:4:24: unknown type: Nope
            fun S.f(s S) Int
            fun S.f(s S, a Nope) Int
                           ^^^^
        }

test.met:4:13: symbol already defined: S.f
            fun S.f(s S) Int
            fun S.f(s S, a Nope) Int
                ^^^
        }
```

**Every type argument at a call names a type or is reported**

Which type parameter each argument fills in is the position it stands in, so
one that names nothing says nothing about the next. Both are reported, and the
call is not resolved.

```metall module
fun pair<A, B>(a A, b B) void {
}

fun main() void {
    pair.<NopeA, NopeB>(1, 2)
}
```

```error
test.met:5:11: unknown type: NopeA
    fun main() void {
        pair.<NopeA, NopeB>(1, 2)
              ^^^^^
    }

test.met:5:18: unknown type: NopeB
    fun main() void {
        pair.<NopeA, NopeB>(1, 2)
                     ^^^^^
    }
```

**A value written on a declaration may name a function declared below it**

An enum's associated value and a shape fun's parameter default are values, and
a value names whatever the program declares, in whatever order the file puts
it. Neither slot may carry what it carries here, and that is all that is
reported: `one` is a function and both mentions of it find it.

```metall module
enum E(n Int = one()) U8 = a(n = one())

shape Sh {
    fun Sh.f(s Sh, a Int = one()) Int
}

fun one() Int {
    1
}

fun main() void {
}
```

```error
test.met:4:20: metallc checker does not support shape fun parameter defaults yet
    shape Sh {
        fun Sh.f(s Sh, a Int = one()) Int
                       ^^^^^^^^^^^^^
    }

test.met:1:16: associated-data field defaults are not supported; use ?T for an optional field
    enum E(n Int = one()) U8 = a(n = one())
                   ^^^^^
```

```error:self-host
test.met:1:16: associated-data field defaults are not supported; use ?T for an optional field
    enum E(n Int = one()) U8 = a(n = one())
                   ^^^^^
    
```
