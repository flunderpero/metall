# Core Tests

## Numbers

**The smallest and the largest number of a type are allowed**

```metall
fun f() void {
    let min_i8 I8 = -128
    let max_i8 I8 = 127
    let min_i16 I16 = -32768
    let max_i16 I16 = 32767
    let min_i32 I32 = -2147483648
    let max_i32 I32 = 2147483647
    let min_int Int = -9223372036854775808
    let max_int Int = 9223372036854775807
    let min_i128 I128 = -170141183460469231731687303715884105728
    let max_i128 I128 = 170141183460469231731687303715884105727
    let min_u8 U8 = 0
    let max_u8 U8 = 255
    let min_u16 U16 = 0
    let max_u16 U16 = 65535
    let min_u32 U32 = 0
    let max_u32 U32 = 4294967295
    let min_u64 U64 = 0
    let max_u64 U64 = 18446744073709551615
    let min_u128 U128 = 0
    let max_u128 U128 = 340282366920938463463374607431768211455
}
```

```error
```

**A number above the largest one of its type is an error**

```metall
fun f() void {
    let a I8 = 128
}
```

```error
test.met:2:16: literal 128 out of range for I8
    fun f() void {
        let a I8 = 128
                   ^^^
    }
```

**A negative number for an unsigned type is an error**

```metall
fun f() void {
    let a U8 = -1
}
```

```error
test.met:2:16: literal -1 out of range for U8
    fun f() void {
        let a U8 = -1
                   ^^
    }
```

**A number that is too large for every integer type is an error**

```metall
fun f() void {
    let a = 340282366920938463463374607431768211456
}
```

```error
test.met:2:13: literal 340282366920938463463374607431768211456 out of range for Int
    fun f() void {
        let a = 340282366920938463463374607431768211456
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A `-0` for an unsigned type is 0**

```metall
fun f() void {
    let a U8 = -0
}
```

```core
static test.f.a U8 = 0

fun test.f() void {
}
```

**A rune literal takes the integer type of the `let` around it**

```metall
fun f() void {
    let a U8 = 'a'
    let b = 'a'
}
```

```core
static test.f.a U8 = 97
static test.f.b Rune = 97

fun test.f() void {
}
```

**A rune literal that does not fit the integer type is an error**

```metall
fun f() void {
    let a U8 = 'ā'
}
```

```error
test.met:2:16: type mismatch: expected U8, got Rune
    fun f() void {
        let a U8 = 'ā'
                   ^^^
    }
```

**A number that is no valid rune is an error for a `Rune`**

```metall
fun f() void {
    let a Rune = 0xD800
}
```

```error
test.met:2:18: literal 55296 out of range for Rune
    fun f() void {
        let a Rune = 0xD800
                     ^^^^^^
    }
```

## Conversions

**A float literal becomes the nearest number of its type**

The number of `a` lies just above the middle between the `F32` numbers `1.0` and `1.0000001`, so the
second one is the nearest. The nearest `Float` is exactly that middle. A compiler that rounds to a
`Float` first and then to an `F32` gets `1.0`.

```metall
fun f() void {
    let a F32 = 1.000000059604644775390625000000001
    let b F32 = 0.1
    let c = 1_000.0
}
```

```core
static test.f.a F32 = 1.0000001
static test.f.b F32 = 0.1
static test.f.c Float = 1000.0

fun test.f() void {
}
```

**A float literal that is too large for an `F32` is an error**

```metall
fun f() void {
    let a F32 = 1e40
}
```

```error
test.met:2:17: type mismatch: expected F32, got Float
    fun f() void {
        let a F32 = 1e40
                    ^^^^
    }
```

**A float literal that is too large for a `Float` is an error**

```metall
fun f() void {
    let a = 1e400
}
```

```error
test.met:2:13: invalid float literal: 1e400
    fun f() void {
        let a = 1e400
                ^^^^^
    }
```

**A number in `U8(..)` becomes a `U8`**

```metall
fun f() void {
    let a = U8(1)
}
```

```core
static test.f.a U8 = 1

fun test.f() void {
}
```

**A local in `U8(..)` goes into `steps`**

So `U8(a)` is only a value, and an assignment to it is an error.

```metall
fun f(a U8) void {
    let b = U8(a)
}
```

```core
fun test.f(a U8) void {
    let b U8 = steps {
        a
    }
}
```

**A function that converts a number is called like every other function**

```metall
fun f(a U8) Int {
    U8.to_int(a)
}
```

```core
fun test.f(a U8) Int {
    U8.to_int(a)
}
```

**A `U8(..)` with two arguments is an error**

```metall
fun f() void {
    let a = U8(1, 2)
}
```

```error
test.met:2:13: expected 1 argument, got 2
    fun f() void {
        let a = U8(1, 2)
                ^^^^^^^^
    }
```

**A `U8(..)` with a named argument is an error**

```metall
fun f() void {
    let a = U8(value = 1)
}
```

```error
test.met:2:13: named arguments are only supported when constructing a struct
    fun f() void {
        let a = U8(value = 1)
                ^^^^^^^^^^^^^
    }
```

## `let`

**A `let` has the type that is written, or else the type of its value**

```metall
fun f() void {
    let a = 1
    let b U8 = 1
    let c = b
}
```

```core
static test.f.a Int = 1
static test.f.b U8 = 1
static test.f.c U8 = 1

fun test.f() void {
}
```

**A local can have the name of a parameter, and its value still reads the parameter**

```metall
fun f(a Int) Int {
    let a = a
    a
}
```

```core
fun test.f(a#0 Int) Int {
    let a#1 Int = a#0
    a#1
}
```

**Two locals with the same name in a block are an error**

```metall
fun f() void {
    let a = 1
    let a = 2
}
```

```error
test.met:3:9: symbol already defined: a
        let a = 1
        let a = 2
            ^
    }
```

**Several parameters and locals can have the name `_`**

```metall
fun f(_ Int, _ Int) void {
    let _ = 1
    let _ = 2
}
```

```error
```

## Assignments and `_ =`

**An assignment changes the innermost local with the name**

```metall
fun f() void {
    mut a = 1
    {
        mut a = 2
        a = 3
    }
    a = 4
}
```

```core
fun test.f() void {
    mut a#0 Int = 1
    {
        mut a#1 Int = 2
        a#1 = 3
    }
    a#0 = 4
}
```

**A number that is assigned gets the type of the local**

```metall
fun f() void {
    mut a U8 = 1
    a = 2
}
```

```error
```

**A `+=` borrows its place, and then reads and writes through the reference**

```metall
fun f() void {
    mut x = 1
    x += 2
}
```

```core
fun test.f() void {
    mut x Int = 1
    steps {
        let place &mut Int = &mut x
        place.* = place.* + 2
    }
}
```

**An assignment to a parameter is an error**

```metall
fun f(a Int) void {
    a = 1
}
```

```error
test.met:2:5: cannot assign to immutable a
    fun f(a Int) void {
        a = 1
        ^
    }
```

**A `_ =` with a call that never returns is an error**

```metall
fun stop() never {
    _ = stop()
}
```

```error
test.met:2:9: cannot discard expression of type never
    fun stop() never {
        _ = stop()
            ^^^^^^
    }
```

## Blocks

**A number at the end of a block gets its type from the `let` around the block**

```metall
fun f() void {
    let a U8 = {
        1
    }
}
```

```error
```

**A block that ends in a value of another type is an error at the block**

```metall
fun f() void {
    let a Int = {
        "x"
    }
}
```

```error
test.met:2:17: type mismatch: expected Int, got Str
    fun f() void {
        let a Int = {
                    ^
            "x"
        }
        ^
    }
```

**A value that is not used is an error**

```metall
fun f() void {
    1
    f()
}
```

```error
test.met:2:5: expression result of type Int is unused, assign to _ to discard
    fun f() void {
        1
        ^
        f()
```

**Code behind a call that never returns is an error**

```metall
fun stop() never {
    stop()
}

fun f() void {
    stop()
    f()
}
```

```error
test.met:7:5: unreachable code
        stop()
        f()
        ^^^
    }
```

## Control flow

**An `if` with a branch that returns has the type of the other branch**

```metall
fun f(a Bool) void {
    let b = if a {
        1
    } else {
        return void
    }
}
```

```core
fun test.f(a Bool) void {
    let b Int = if a {
        1
    } else {
        return void
    }
}
```

**A `when` becomes a chain of `if`**

```metall
fun f(a Bool, b Bool) Int {
    when {
        case a: 1
        case b: 2
        else: 3
    }
}
```

```core
fun test.f(a Bool, b Bool) Int {
    if a {
        1
    } else if b {
        2
    } else {
        3
    }
}
```

**An `and` evaluates its right side only if the left one is true**

```metall
fun f(a Bool, b Bool) Bool {
    a and b
}
```

```core
fun test.f(a Bool, b Bool) Bool {
    if a then b else false
}
```

**An `or` evaluates its right side only if the left one is false**

```metall
fun f(a Bool, b Bool) Bool {
    a or b
}
```

```core
fun test.f(a Bool, b Bool) Bool {
    if a then true else b
}
```

**A `not` becomes a comparison with `false`**

```metall
fun f(a Bool) Bool {
    not a
}
```

```core
fun test.f(a Bool) Bool {
    a == false
}
```

**A loop with a condition ends when the condition is false**

```metall
fun f(a Bool) void {
    for a {
        f(a)
    }
}
```

```core
fun test.f(a Bool) void {
    loop#0 {
        if a {
            test.f(a)
        } else break#0
    }
}
```

**A `break` in the condition of a loop leaves the loop around it**

```metall
fun f(a Bool) void {
    for {
        for if a { true } else { break } {}
    }
}
```

```core
fun test.f(a Bool) void {
    loop#0 {
        loop#1 {
            if if a {
                true
            } else {
                break#0
            } {
            } else break#1
        }
    }
}
```

**A loop body that ends in a value is an error**

```metall
fun f() void {
    for {
        1
    }
}
```

```error
test.met:2:5: loop body type mismatch: expected void, got Int
    fun f() void {
        for {
        ^
            1
        }
        ^
    }
```

**A `return` with a value of another type is an error**

```metall
fun f() Int {
    return "x"
}
```

```error
test.met:2:12: type mismatch: expected Int, got Str
    fun f() Int {
        return "x"
               ^^^
    }
```

## `defer`

The tag `defers` shows the program without `defer`, where each body stands at the exits of its block.

**A `defer` is a statement of its block**

```metall
fun f(x &mut Int) Int {
    defer { x.* = 1 }
    defer { x.* = 2 }
    x.*
}
```

```core
fun test.f(x &mut Int) Int {
    defer {
        x.* = 1
    }
    defer {
        x.* = 2
    }
    x.*
}
```

**The last `defer` of a block runs first, and the value of the block is read before that**

```metall defers
fun f(x &mut Int) Int {
    defer { x.* = 1 }
    defer { x.* = 2 }
    x.*
}
```

```core
fun test.f(x &mut Int) Int {
    let result Int = x.*
    {
        x.* = 2
    }
    {
        x.* = 1
    }
    result
}
```

**A `return` runs every `defer` in front of it, from the inner block to the outer one**

```metall defers
fun f(x &mut Int, a Bool) Int {
    defer { x.* = 1 }
    if a {
        defer { x.* = 2 }
        return 7
    }
    defer { x.* = 3 }
    8
}
```

```core
fun test.f(x &mut Int, a Bool) Int {
    if a {
        let result#2 Int = 7
        {
            x.* = 2
        }
        {
            x.* = 1
        }
        return result#2
    } else void
    let result#3 Int = 8
    {
        x.* = 3
    }
    {
        x.* = 1
    }
    result#3
}
```

**A `break` runs every `defer` inside of its loop**

```metall defers
fun f(x &mut Int, a Bool) void {
    defer { x.* = 1 }
    for a {
        defer { x.* = 2 }
        break
    }
}
```

```core
fun test.f(x &mut Int, a Bool) void {
    loop#0 {
        if a {
            {
                x.* = 2
            }
            break#0
        } else break#0
    }
    {
        x.* = 1
    }
}
```

**A `continue` runs every `defer` of the iteration, and so does the end of the loop body**

```metall defers
fun f(x &mut Int, a Bool) void {
    for {
        defer { x.* = 1 }
        if a {
            continue
        }
    }
}
```

```core
fun test.f(x &mut Int, a Bool) void {
    loop#0 {
        if a {
            {
                x.* = 1
            }
            continue#0
        } else void
        {
            x.* = 1
        }
    }
}
```

**Nothing runs after a `defer` that never ends**

```metall defers
fun f(x &mut Int) Int {
    defer { x.* = 1 }
    defer { for {} }
    7
}
```

```core
fun test.f(x &mut Int) Int {
    let result Int = 7
    {
        loop#0 {
        }
    }
}
```

**Nothing runs after a `return` of a call that never ends**

```metall defers
fun g() never {
    for {}
}

fun f(x &mut Int) never {
    defer { x.* = 1 }
    return g()
}
```

```core
fun test.g() never {
    loop#0 {
    }
}

fun test.f(x &mut Int) never {
    test.g()
}
```

**Every copy of a deferred body has locals of its own**

```metall defers
fun f() Int {
    defer { mut x = 5 }
    if true {
        return 7
    }
    8
}
```

```core
fun test.f() Int {
    if true {
        let result#0 Int = 7
        {
            mut x#1 Int = 5
        }
        return result#0
    } else void
    let result#2 Int = 8
    {
        mut x#3 Int = 5
    }
    result#2
}
```

**A `defer` with a value is an error**

```metall
fun f() void {
    defer { 1 }
}
```

```error
test.met:2:5: defer block must not yield a value, got Int
    fun f() void {
        defer { 1 }
        ^^^^^^^^^^^
    }
```

**A `return` in a `defer` is an error, also if its value has the wrong type**

```metall
fun f() void {
    defer { return 5 }
}
```

```error
test.met:2:13: cannot return from a defer
    fun f() void {
        defer { return 5 }
                ^^^^^^^^
    }
```

**A `try` without an `else` in a `defer` is an error**

```metall
fun f(x !void) !void {
    defer { try x }
}
```

```error
test.met:2:13: cannot return from a defer: a `try` without an `else` returns the failure
    fun f(x !void) !void {
        defer { try x }
                ^^^^^
    }
```

**A `break` in a `defer` is an error if its loop is outside**

```metall
fun f() void {
    for {
        defer { break }
    }
}
```

```error
test.met:3:17: cannot break from a defer
        for {
            defer { break }
                    ^^^^^
        }
```

**A `continue` in a `defer` is an error if its loop is outside**

```metall
fun f() void {
    for {
        defer { continue }
    }
}
```

```error
test.met:3:17: cannot continue from a defer
        for {
            defer { continue }
                    ^^^^^^^^
        }
```

## Arenas

**`Arena()` makes an arena, and `@a.new` puts a value into it**

```metall
fun f() Int {
    let @a = Arena()
    let x = @a.new(5)
    x.*
}
```

```core
fun test.f() Int {
    let @a Arena = Arena()
    let x &mut Int = @a.new(5)
    x.*
}
```

**A new value in an arena has the type that the call writes**

```metall
fun f(@a Arena, n &mut Int) void {
    let x = @a.new.<&Int>(n)
}
```

```core
fun test.f(@a Arena, n &mut Int) void {
    let x &mut &Int = @a.new(n)
}
```

**Writing through a new `&Int` in an arena is an error**

```metall
fun f(@a Arena, n &mut Int) void {
    let x = @a.new.<&Int>(n)
    x.*.* = 9
}
```

```error
test.met:3:5: cannot assign through dereference: expected mutable reference, got &Int
        let x = @a.new.<&Int>(n)
        x.*.* = 9
        ^^^^^
    }
```

**An arena is destroyed at the end of its block, and the value of the block is read before that**

```metall defers
fun f() Int {
    let @a = Arena()
    let x = @a.new(5)
    x.*
}
```

```core
fun test.f() Int {
    let @a Arena = Arena()
    let x &mut Int = @a.new(5)
    let result Int = x.*
    destroy @a
    result
}
```

**A `return` destroys only the arenas that stand in front of it, and the last one first**

```metall defers
fun f(c Bool) void {
    let @a = Arena()
    let @b = Arena()
    if c {
        return void
    }
    let @c = Arena()
}
```

```core
fun test.f(c Bool) void {
    let @a Arena = Arena()
    let @b Arena = Arena()
    if c {
        let result void = void
        destroy @b
        destroy @a
        return result
    } else void
    let @c Arena = Arena()
    destroy @c
    destroy @b
    destroy @a
}
```

**An alias of an arena does not end the arena a second time**

```metall defers
fun f() void {
    let @a = Arena()
    let @b = @a
}
```

```core
fun test.f() void {
    let @a Arena = Arena()
    let @b Arena = @a
    destroy @a
}
```

**All deferred bodies of a block run before its arenas are destroyed**

```metall defers
fun f(x &mut Int) void {
    defer { x.* = 1 }
    let @a = Arena()
    defer { x.* = 2 }
}
```

```core
fun test.f(x &mut Int) void {
    let @a Arena = Arena()
    {
        x.* = 2
    }
    {
        x.* = 1
    }
    destroy @a
}
```

**A new value that never arrives has the type `&mut never`**

```metall
fun f(@a Arena) void {
    let x = @a.new(panic("x"))
}
```

```core
fun test.f(@a Arena) void {
    let x &mut never = @a.new(panic("x", "test.met:2:20"))
}
```

**`@a.slice` gives a slice that can be written, and its elements have the type of the value**

```metall
fun f(@a Arena, c U8) void {
    let xs = @a.slice(3, c)
}
```

```core
fun test.f(@a Arena, c U8) void {
    let xs []mut U8 = @a.slice(3, c)
}
```

**A new slice with a value that never arrives has the type `[]mut never`**

```metall
fun f(@a Arena) void {
    let xs = @a.slice(3, panic("x"))
}
```

```core
fun test.f(@a Arena) void {
    let xs []mut never = @a.slice(3, panic("x", "test.met:2:26"))
}
```

**The elements of a new slice have the type that the call writes**

```metall
fun f(@a Arena, n &mut Int) void {
    let xs = @a.slice.<&Int>(3, n)
}
```

```core
fun test.f(@a Arena, n &mut Int) void {
    let xs []mut &Int = @a.slice(3, n)
}
```

**`@a.slice_uninit` gives a slice without a value for its elements**

```metall
fun f(@a Arena) void {
    let xs = unsafe @a.slice_uninit.<Int>(3)
}
```

```core
fun test.f(@a Arena) void {
    let xs []mut Int = @a.slice_uninit(3)
}
```

**The new elements of a slice that grows have the type of the old ones**

```metall
fun f(@a Arena, xs []mut U8) void {
    let ys = @a.grow(xs, 6, 0)
}
```

```core
fun test.f(@a Arena, xs []mut U8) void {
    let ys []mut U8 = @a.grow(xs, 6, 0)
}
```

**Growing a slice with other elements than the call writes is an error**

```metall
fun f(@a Arena, xs []mut U8) void {
    let ys = @a.grow.<Int>(xs, 6, 0)
}
```

```error
test.met:2:28: type mismatch: expected []mut Int, got []mut U8
    fun f(@a Arena, xs []mut U8) void {
        let ys = @a.grow.<Int>(xs, 6, 0)
                               ^^
    }
```

**`@a.grow_uninit` gives a longer slice without a value for the new elements**

```metall
fun f(@a Arena, xs []mut Int) void {
    let ys = unsafe @a.grow_uninit(xs, 6)
}
```

```core
fun test.f(@a Arena, xs []mut Int) void {
    let ys []mut Int = @a.grow_uninit(xs, 6)
}
```

**Growing a slice that cannot be written is an error**

The longer slice can lie in the same memory, so `ys` could change the elements of `xs`.

```metall
fun f(@a Arena, xs []Int) void {
    let ys = @a.grow(xs, 6, 0)
}
```

```error
test.met:2:22: type mismatch: expected []mut Int, got []Int
    fun f(@a Arena, xs []Int) void {
        let ys = @a.grow(xs, 6, 0)
                         ^^
    }
```

**Growing something that is no slice is an error**

```metall
fun f(@a Arena, xs &mut []mut Int) void {
    xs.* = @a.grow(xs, xs.len + 1, 0)
}
```

```error
test.met:2:20: type mismatch: expected []mut Int, got &mut []mut Int
    fun f(@a Arena, xs &mut []mut Int) void {
        xs.* = @a.grow(xs, xs.len + 1, 0)
                       ^^
    }
```

**`@a.slice_uninit` without a type argument is an error**

```metall
fun f(@a Arena) void {
    let xs = unsafe @a.slice_uninit(3)
}
```

```error
test.met:2:21: cannot infer type argument T for slice_uninit
    fun f(@a Arena) void {
        let xs = unsafe @a.slice_uninit(3)
                        ^^^^^^^^^^^^^^^^^^
    }
```

**`@a.arena()` makes an arena that ends together with `@a`**

```metall defers
fun f() void {
    let @a = Arena()
    let @b = @a.arena()
}
```

```core
fun test.f() void {
    let @a Arena = Arena()
    let @b Arena = @a.arena()
    destroy @a
}
```

**A sub-arena without a name is an error**

```metall
fun f(@a Arena) void {
    f(@a.arena())
}
```

```error
test.met:2:7: a sub-arena cannot be created without a name: write `let @name = @a.arena()`
    fun f(@a Arena) void {
        f(@a.arena())
          ^^^^^^^^^^
    }
```

**A sub-arena in a `let` without an `@` is an error**

```metall
fun f(@a Arena) void {
    let b = @a.arena()
}
```

```error
test.met:2:5: allocators must be bound to an @-identifier (e.g. `let @b = ...`)
    fun f(@a Arena) void {
        let b = @a.arena()
        ^^^^^^^^^^^^^^^^^^
    }
```

**`@a.arena` without a call is an error**

```metall
fun f(@a Arena) void {
    let @b = @a.arena
}
```

```error
test.met:2:14: `arena` cannot be used as a value: write `let @name = @a.arena()`
    fun f(@a Arena) void {
        let @b = @a.arena
                 ^^^^^^^^
    }
```

**A sub-arena with an argument is an error**

```metall
fun f(@a Arena) void {
    let @b = @a.arena(1024)
}
```

```error
test.met:2:14: expected 0 arguments, got 1
    fun f(@a Arena) void {
        let @b = @a.arena(1024)
                 ^^^^^^^^^^^^^^
    }
```

**A sub-arena with a type argument is an error**

```metall
fun f(@a Arena) void {
    let @b = @a.arena.<Int>()
}
```

```error
test.met:2:14: type argument count mismatch: expected 0, got 1
    fun f(@a Arena) void {
        let @b = @a.arena.<Int>()
                 ^^^^^^^^^^^^^^
    }
```

**`unsafe` in front of a sub-arena is an error**

```metall
fun f(@a Arena) void {
    let @b = unsafe @a.arena()
}
```

```error
test.met:2:21: unsafe keyword can only be used on unsafe functions
    fun f(@a Arena) void {
        let @b = unsafe @a.arena()
                        ^^^^^^^^^^
    }
```

**An arena without a name is an error**

```metall
fun f(@a Arena) void {
    f(Arena())
}
```

```error
test.met:2:7: an arena cannot be created without a name: write `let @name = Arena()`
    fun f(@a Arena) void {
        f(Arena())
          ^^^^^^^
    }
```

**An arena in a `let` without an `@` is an error**

```metall
fun f() void {
    let x = Arena()
}
```

```error
test.met:2:5: allocators must be bound to an @-identifier (e.g. `let @x = ...`)
    fun f() void {
        let x = Arena()
        ^^^^^^^^^^^^^^^
    }
```

**A `let` with an `@` and another value is an error**

```metall
fun f() void {
    let @a = 5
}
```

```error
test.met:2:14: allocator binding '@a' must be initialized with an allocator, got Int
    fun f() void {
        let @a = 5
                 ^
    }
```

**An arena in a parameter without an `@` is an error**

```metall
fun f(a Arena) void {}
```

```error
test.met:1:7: allocator 'a' must be bound to an @-identifier
    fun f(a Arena) void {}
          ^^^^^^^
```

**An `@` in front of a parameter of another type is an error**

```metall
fun f(@a Int) void {}
```

```error
test.met:1:7: @-identifier '@a' must hold an allocator, got Int
    fun f(@a Int) void {}
          ^^^^^^
```

**An arena in a constant is an error**

```metall
let a = Arena()
```

```error
test.met:1:1: an allocator cannot be a module-level constant: create it inside a function
    let a = Arena()
    ^^^^^^^^^^^^^^^
```

**An arena as a written type argument is an error**

```metall
struct Box<T> {
    value T
}

fun f(b Box<Arena>) void {}
```

```error
test.met:5:13: an arena cannot be a type argument
    
    fun f(b Box<Arena>) void {}
                ^^^^^
```

**An arena behind a `?` is an error**

```metall
fun f(@m ?Arena) void {}
```

```error
test.met:1:11: an arena cannot be a type argument
    fun f(@m ?Arena) void {}
              ^^^^^
```

**A call that makes an arena its type argument is an error**

```metall
fun id<T>(x T) T {
    x
}

fun f(@a Arena) void {
    let @b = id(@a)
}
```

```error
test.met:6:14: an arena cannot be a type argument
    fun f(@a Arena) void {
        let @b = id(@a)
                 ^^^^^^
    }
```

**A struct with an arena can be a type argument**

```metall
struct Memory {
    @a Arena
}

fun f(m ?Memory) void {}
```

```error
```

**An arena as a variant of a union is an error**

```metall
union Maybe = Arena | Int
```

```error
test.met:1:15: an arena cannot be a variant of a union
    union Maybe = Arena | Int
                  ^^^^^
```

**An arena as an element of an array type is an error**

```metall
fun f(xs [2]Arena) void {}
```

```error
test.met:1:13: an arena cannot be an element of an array
    fun f(xs [2]Arena) void {}
                ^^^^^
```

**An arena as an element of a slice type is an error**

```metall
fun f(xs []Arena) void {}
```

```error
test.met:1:12: an arena cannot be an element of a slice
    fun f(xs []Arena) void {}
               ^^^^^
```

**An array of arenas is an error**

```metall
fun f(@a Arena) void {
    let xs = [@a, @a]
}
```

```error
test.met:2:15: an arena cannot be an element of an array
    fun f(@a Arena) void {
        let xs = [@a, @a]
                  ^^
    }
```

**An array filled with an arena is an error**

```metall
fun f(@a Arena) void {
    let xs = [2 of @a]
}
```

```error
test.met:2:20: an arena cannot be an element of an array
    fun f(@a Arena) void {
        let xs = [2 of @a]
                       ^^
    }
```

**A reference to an arena is an error**

```metall
fun f(r &Arena) void {}
```

```error
test.met:1:10: an arena cannot be the target of a reference
    fun f(r &Arena) void {}
             ^^^^^
```

**A reference to the name of an arena is an error**

```metall
fun f(@a Arena) void {
    let r = &@a
}
```

```error
test.met:2:14: an arena cannot be the target of a reference
    fun f(@a Arena) void {
        let r = &@a
                 ^^
    }
```

## Operators

**A `-x` becomes a subtraction from 0**

```metall
fun f(a Int) Int {
    -a
}
```

```core
fun test.f(a Int) Int {
    0 - a
}
```

**A `-x` of a float does not become a subtraction**

A subtraction that gives a NaN does not say which sign the NaN has.

```metall
fun f(a Float) Float {
    -a
}
```

```core
fun test.f(a Float) Float {
    -a
}
```

**A `-` in front of a float in parentheses keeps the parentheses**

`-(1.5)` changes the sign of a number, and `-1.5` is a number.

```metall
fun f() Float {
    -(1.5)
}
```

```core
fun test.f() Float {
    -(1.5)
}
```

**A `~x` becomes a `^` with a number that has all bits set**

```metall
fun f(a U8) U8 {
    ~a
}
```

```core
fun test.f(a U8) U8 {
    a ^ 255
}
```

**A number on the left side takes the type of the right side**

```metall
fun f(a U8) void {
    let b = 1 + a
}
```

```core
fun test.f(a U8) void {
    let b U8 = 1 + a
}
```

**A `==` on two `Str` becomes a call**

```metall
fun f(a Str) Bool {
    a == "b"
}
```

```core
fun test.f(a Str) Bool {
    str_equal(a, "b")
}
```

**A `-x` of an unsigned number is an error**

```metall
fun f(a U8) U8 {
    -a
}
```

```error
test.met:2:6: type mismatch: unary minus expects a signed integer or float, got U8
    fun f(a U8) U8 {
        -a
         ^
    }
```

**A sum of a `Rune` and a `U32` is an error**

Both have 32 bits, but they are two types.

```metall
fun f(letter Rune, n U32) void {
    let sum = letter + n
}
```

```error
test.met:2:15: type mismatch: expected Rune, got U32
    fun f(letter Rune, n U32) void {
        let sum = letter + n
                  ^^^^^^^^^^
    }
```

## `when` with a subject

**The subject is evaluated once, and every pattern is compared with it**

```metall
fun f(a Int) Int {
    when a {
        case 1: 10
        case 3..5: 20
        else: 30
    }
}
```

```core
fun test.f(a Int) Int {
    steps {
        let subject Int = a
        if subject == 1 {
            10
        } else if if subject >= 3 then subject < 5 else false {
            20
        } else {
            30
        }
    }
}
```

**The last case of a `Bool` is not tested, because nothing else is left**

```metall
fun f(a Bool) Int {
    when a {
        case true: 1
        case false: 2
    }
}
```

```core
fun test.f(a Bool) Int {
    steps {
        let subject Bool = a
        if subject == true {
            1
        } else {
            2
        }
    }
}
```

**A pattern of another type than the subject is an error**

```metall
fun f(a Int) Int {
    when a {
        case "b": 1
        else: 2
    }
}
```

```error
test.met:3:14: when pattern type mismatch: expected Int, got Str
        when a {
            case "b": 1
                 ^^^
            else: 2
```

**A rune and a number with the same value are the same pattern**

```metall
fun f(a U8) Int {
    when a {
        case 97: 1
        case 'a': 2
        else: 3
    }
}
```

```error
test.met:4:14: duplicate when arm for 'a'
            case 97: 1
            case 'a': 2
                 ^^^
            else: 3
```

**A case of a `when` with an `if` is an error if an earlier case takes its value**

```metall
fun f(n Int, b Bool) Int {
    when n {
        case 1 or 2: 1
        case 2 if b: 2
        else: 3
    }
}
```

```error
test.met:4:14: duplicate when arm for 2
            case 1 or 2: 1
            case 2 if b: 2
                 ^
            else: 3
```

**A constant and a number with the same value are the same pattern**

```metall
let limit = 10

fun f(a Int) Int {
    when a {
        case 10: 1
        case limit: 2
        else: 3
    }
}
```

```error
test.met:6:14: duplicate when arm for limit
            case 10: 1
            case limit: 2
                 ^^^^^
            else: 3
```

**A range with `..` and one with `..=` that hold the same numbers are the same pattern**

```metall
fun f(a Int) Int {
    when a {
        case 1..3: 1
        case 1..=2: 2
        else: 3
    }
}
```

```error
test.met:4:14: duplicate when arm for 1..=2
            case 1..3: 1
            case 1..=2: 2
                 ^^^^^
            else: 3
```

**`0.0` and `-0.0` are the same pattern**

```metall
fun f(a Float) Int {
    when a {
        case 0.0: 1
        case -0.0: 2
        else: 3
    }
}
```

```error
test.met:4:14: duplicate when arm for -0.0
            case 0.0: 1
            case -0.0: 2
                 ^^^^
            else: 3
```

**Two patterns that are a NaN are allowed, because a NaN is not equal to itself**

```metall
fun f(a Float) Int {
    when a {
        case 0.0 / 0.0: 1
        case 0.0 / 0.0: 2
        else: 3
    }
}
```

```error
```

**A pattern can be arithmetic on constants**

```metall
let limit = 10

fun f(a Int) Bool {
    when a {
        case limit - 1..1 << 4: true
        else: false
    }
}
```

```core
static test.limit Int = 10

fun test.f(a Int) Bool {
    steps {
        let subject Int = a
        if if subject >= 9 then subject < 16 else false {
            true
        } else {
            false
        }
    }
}
```

**A pattern with a slice in it that the program can write to is an error**

```metall
fun f(rows [1][]mut Int) Bool {
    when rows {
        case [[1, 2][..]]: true
        else: false
    }
}
```

```error
test.met:3:14: when pattern must be a constant
        when rows {
            case [[1, 2][..]]: true
                 ^^^^^^^^^^^^
            else: false
```

**A sum of floats and a float with the same value are the same pattern**

```metall
fun f(a Float) Int {
    when a {
        case 0.5: 1
        case 0.25 + 0.25: 2
        else: 3
    }
}
```

```error
test.met:4:14: duplicate when arm for 0.25 + 0.25
            case 0.5: 1
            case 0.25 + 0.25: 2
                 ^^^^^^^^^^^
            else: 3
```

**A constant that is `true`, and `false`, are all patterns of a `Bool`**

```metall
let yes = true

fun f(a Bool) Int {
    when a {
        case yes: 1
        case false: 2
    }
}
```

```core
static test.yes Bool = true

fun test.f(a Bool) Int {
    steps {
        let subject Bool = a
        if subject == true {
            1
        } else {
            2
        }
    }
}
```

**A case with an `if` runs only if the pattern matches and the condition is true**

```metall
fun f(a Int, b Bool) Int {
    when a {
        case 1 if b: 10
        else: 20
    }
}
```

```core
fun test.f(a Int, b Bool) Int {
    steps {
        let subject Int = a
        if if subject == 1 then b else false {
            10
        } else {
            20
        }
    }
}
```

**An `if` behind a pattern is an error if its condition is no `Bool`**

```metall
fun f(a Int) Int {
    when a {
        case 1 if 2: 10
        else: 20
    }
}
```

```error
test.met:3:19: guard condition must be Bool, got Int
        when a {
            case 1 if 2: 10
                      ^
            else: 20
```

## Expressions that never arrive

**A `panic` gets its position in the source as a second argument**

```metall
fun f() void {
    panic("no")
}
```

```core
fun test.f() void {
    panic("no", "test.met:2:5")
}
```

**A `let` with a value that never arrives declares no local**

```metall
fun f() void {
    let a = panic("no")
}
```

```core
fun test.f() void {
    panic("no", "test.met:2:13")
}
```

**A call that never returns as an argument is an error**

```metall
fun f(a Int) void {
    f(panic("no"))
}
```

```error
test.met:2:7: type mismatch: expected Int, got never
    fun f(a Int) void {
        f(panic("no"))
          ^^^^^^^^^^^
    }
```

## The type `never`

No value has this type. It can stand wherever a type can, and a value that never arrives fits there.

**A value that never arrives becomes the variant `never` of a union**

```metall
union Outcome<T, E> = T | E

fun f() void {
    let o Outcome<never, Str> = panic("x")
}
```

```core
fun test.f() void {
    let o test.Outcome<never, Str> = test.Outcome<never, Str>(panic("x", "test.met:4:33"))
}
```

**An `Option` of a value that never arrives is an `Option<never>`**

```metall
fun f() void {
    let o = Option(panic("x"))
}
```

```core
fun test.f() void {
    let o Option<never> = Option<never>(panic("x", "test.met:2:20"))
}
```

**A new struct with a value that never arrives has the type argument `never`**

```metall
struct Box<T> {
    v T
}

fun f() void {
    let b = Box(panic("x"))
}
```

```core
fun test.f() void {
    let b test.Box<never> = test.Box<never>(v = panic("x", "test.met:6:17"))
}
```

**A `+=` on a place of the type `never` is an error**

```metall
fun f(r &mut never, x never) void {
    r.* += x
}
```

```error
test.met:2:5: type mismatch: binary operation '+' expects an integer or float, got never
    fun f(r &mut never, x never) void {
        r.* += x
        ^^^
    }
```

**A `match` without a case for the variant `never` of a union is an error**

```metall
union Outcome<T, E> = T | E

fun f(o Outcome<never, Str>) void {
    match o {
        case Str: {}
    }
}
```

```error
test.met:4:5: non-exhaustive match: missing variant never
    fun f(o Outcome<never, Str>) void {
        match o {
        ^
            case Str: {}
        }
        ^
    }
```

**A `match` without a case for the `never` of an `Option<never>` is an error**

```metall
fun f(o Option<never>) void {
    match o {
        case None: {}
    }
}
```

```error
test.met:2:5: non-exhaustive match: missing variant never
    fun f(o Option<never>) void {
        match o {
        ^
            case None: {}
        }
        ^
    }
```

**A union with the variant `never` twice is an error**

```metall
union Twice = never | never
```

```error
test.met:1:23: duplicate union variant: never
    union Twice = never | never
                          ^^^^^
```

**An enum variant without a value for data of the type `never` is an error**

```metall
enum Color(x never) U8 = red
```

```error
test.met:1:26: enum variant red: missing associated value for x
    enum Color(x never) U8 = red
                             ^^^
```

**A number for a `let` of the type `never` is an error**

```metall
fun f() void {
    let x never = 5
}
```

```error
test.met:2:19: type mismatch: expected never, got Int
    fun f() void {
        let x never = 5
                      ^
    }
```

**A number for a field of the type `never` is an error**

```metall
struct S {
    x never
}

fun f(s &mut S) void {
    s.x = 5
}
```

```error
test.met:6:11: type mismatch: expected never, got Int
    fun f(s &mut S) void {
        s.x = 5
              ^
    }
```

**A number for a call that never returns is an error about the number**

```metall
fun f() void {
    panic("x") = 5
}
```

```error
test.met:2:18: type mismatch: expected never, got Int
    fun f() void {
        panic("x") = 5
                     ^
    }
```

**A parameter of the type `never` as a condition is an error**

```metall
fun f(x never) void {
    if x {}
}
```

```error
test.met:2:8: type mismatch: expected Bool, got never
    fun f(x never) void {
        if x {}
           ^
    }
```

**A `_ =` with a parameter of the type `never` is an error**

```metall
fun f(x never) void {
    _ = x
}
```

```error
test.met:2:9: cannot discard expression of type never
    fun f(x never) void {
        _ = x
            ^
    }
```

**Code behind a parameter of the type `never` is an error**

```metall
fun f(x never) void {
    x
    f(x)
}
```

```error
test.met:3:5: unreachable code
        x
        f(x)
        ^^^^
    }
```

## Functions and calls

**An empty body of a function with a result is an error**

```metall
fun f() Int {}
```

```error
test.met:1:13: type mismatch: expected Int, got void
    fun f() Int {}
                ^^
```

**Named arguments end up in the order of the parameters**

```metall
fun f(a Int, b Str) void {
    f(b = "x", a = 1)
}
```

```core
fun test.f(a Int, b Str) void {
    test.f(1, "x")
}
```

**A call that leaves out arguments gets their defaults**

```metall
fun f(a Int, b I8 = -1, c Str = "x") void {
    f(1)
}
```

```core
fun test.f(a Int, b I8, c Str) void {
    test.f(1, -1, "x")
}
```

**A default of another type is an error**

```metall
fun f(a Int = "x") void {}
```

```error
test.met:1:15: type mismatch: expected Int, got Str
    fun f(a Int = "x") void {}
                  ^^^
```

**A default that is a block is an error**

```metall
fun f(a Int = { 1 }) void {}
```

```error
test.met:1:15: default value must be a constant expression
    fun f(a Int = { 1 }) void {}
                  ^^^^^
```

**A value of another type as an argument is an error**

```metall
fun f(a Int) void {
    f("x")
}
```

```error
test.met:2:7: type mismatch: expected Int, got Str
    fun f(a Int) void {
        f("x")
          ^^^
    }
```

**An argument without a parameter is an error**

```metall
fun f(a Int) void {
    f(1, 2)
}
```

```error
test.met:2:5: expected at most 1 arguments, got 2
    fun f(a Int) void {
        f(1, 2)
        ^^^^^^^
    }
```

**A missing argument is an error**

```metall
fun f(a Int) void {
    f()
}
```

```error
test.met:2:5: missing argument: a
    fun f(a Int) void {
        f()
        ^^^
    }
```

**A named argument that is no parameter is an error**

```metall
fun f(a Int) void {
    f(z = 1)
}
```

```error
test.met:2:11: unknown parameter: z
    fun f(a Int) void {
        f(z = 1)
              ^
    }
```

**Two arguments for the same parameter are an error**

```metall
fun f(a Int) void {
    f(1, a = 2)
}
```

```error
test.met:2:14: parameter a given twice
    fun f(a Int) void {
        f(1, a = 2)
                 ^
    }
```

**A type argument for a function without type parameters is an error**

```metall
fun f() void {
    f.<Int>()
}
```

```error
test.met:2:5: type argument count mismatch: expected 0, got 1
    fun f() void {
        f.<Int>()
        ^^^^^^^
    }
```

**A call of a value that is not a function is an error**

```metall
fun f(a Int) void {
    a()
}
```

```error
test.met:2:5: cannot call Int
    fun f(a Int) void {
        a()
        ^
    }
```

## Unsafe functions

**A call with `unsafe` of an unsafe function is allowed**

```metall
unsafe fun f() void {
    unsafe f()
}
```

```error
```

**A call with `unsafe` of a function that is not unsafe is an error**

```metall
fun f() void {
    unsafe f()
}
```

```error
test.met:2:12: unsafe keyword can only be used on unsafe functions
    fun f() void {
        unsafe f()
               ^^^
    }
```

## Generic functions

The tag `mono` shows the program without type parameters. Each instance of a generic function is a function of
its own there.

**A generic function keeps its type parameters, and a call has the type arguments**

```metall
fun id<T>(x T) T {
    x
}

fun f() void {
    _ = id(1)
    _ = id("a")
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.f() void {
    _ = test.id.<Int>(1)
    _ = test.id.<Str>("a")
}
```

**A generic function becomes one function for each type that it is called with**

```metall mono
fun id<T>(x T) T {
    x
}

fun f() void {
    _ = id(1)
    _ = id("a")
}
```

```core
fun test.f() void {
    _ = test.id<Int>(1)
    _ = test.id<Str>("a")
}

fun test.id<Int>(x Int) Int {
    x
}

fun test.id<Str>(x Str) Str {
    x
}
```

**A call can write the type arguments**

```metall
fun size<T>() Int {
    1
}

fun f() Int {
    size.<Str>()
}
```

```core
fun test.size<T>() Int {
    1
}

fun test.f() Int {
    test.size.<Str>()
}
```

**A generic function can pass its type parameter on**

```metall
fun id<T>(x T) T {
    x
}

fun f<T>(x &T) &T {
    id(x)
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.f<T>(x &T) &T {
    test.id.<&T>(x)
}
```

**An instance calls other instances with its own type arguments**

```metall mono
fun id<T>(x T) T {
    x
}

fun f<T>(x &T) &T {
    id(x)
}

fun g(x &Int) &Int {
    f(x)
}
```

```core
fun test.g(x &Int) &Int {
    test.f<Int>(x)
}

fun test.f<Int>(x &Int) &Int {
    test.id<&Int>(x)
}

fun test.id<&Int>(x &Int) &Int {
    x
}
```

**A generic function that nobody calls gets a struct for its type parameter**

```metall mono
fun id<T>(x T) T {
    x
}
```

```core
fun test.id<test.id.T>(x test.id.T) test.id.T {
    x
}
```

**A generic function can put a value into an arena**

```metall mono
fun put<T>(v T, @a Arena) &mut T {
    @a.new(v)
}

fun f(@a Arena) &mut Int {
    put(1, @a)
}
```

```core
fun test.f(@a Arena) &mut Int {
    test.put<Int>(1, @a)
}

fun test.put<Int>(v Int, @a Arena) &mut Int {
    @a.new(v)
}
```

**All instances of an `extern` function are one symbol**

```metall mono
use std.ffi

extern("free") fun release<T>(p ffi.PtrMut<T>) void

fun f(a ffi.PtrMut<Int>, b ffi.PtrMut<Str>) void {
    unsafe release(a)
    unsafe release(b)
}
```

```core
fun test.f(a PtrMut<Int>, b PtrMut<Str>) void {
    test.release<Int>(a)
    test.release<Str>(b)
}

extern("free") fun test.release<Int>(p PtrMut<Int>) void

extern("free") fun test.release<Str>(p PtrMut<Str>) void
```

**A `&mut` that an instance reads through a `&` stays a `&mut`**

The body reads a `T` as a `T`, because it does not know that the `T` is a `&mut`.

```metall mono
fun get<T>(x &T) T {
    x.*
}

fun f(x & &mut Int) void {
    get(x).* = 1
}
```

```core
fun test.f(x &&mut Int) void {
    test.get<&mut Int>(x).* = 1
}

fun test.get<&mut Int>(x &&mut Int) &mut Int {
    x.*
}
```

**The trace of an error names the instance, with its type arguments without their modules**

```metall mono traced
struct Point {}

enum FErr Err =
    | broken

fun f<T>(x T) !void {
    return FErr.broken
}

fun g() !void {
    f(Point())
}
```

```core
fun test.g() Result<void> {
    steps {
        let value Result<void> = test.f<test.Point>(test.Point())
        match value {
            case Err error: std$errors.record_frame("test.met:11:5", "test.g")
            else: void
        }
        value
    }
}

fun test.f<test.Point>(x test.Point) Result<void> {
    return Result<void>(steps {
        let value test.FErr = test.FErr.broken
        std$errors.restart_trace("test.met:7:5", "test.f<Point>")
        value
    })
}
```

**A number without a type gives the type argument only if no other argument does**

```metall
fun pick<T>(a T, b T) T {
    a
}

fun f(u U8) U8 {
    pick(1, u)
}
```

```core
fun test.pick<T>(a T, b T) T {
    a
}

fun test.f(u U8) U8 {
    test.pick.<U8>(1, u)
}
```

**A number that does not fit the type of another argument is an error**

```metall
fun pick<T>(a T, b T) T {
    a
}

fun f() void {
    _ = pick(1, "a")
}
```

```error
test.met:6:14: type mismatch: expected Str, got Int
    fun f() void {
        _ = pick(1, "a")
                 ^
    }
```

**Two arguments whose types have nothing in common are an error for one type parameter**

```metall
fun pick<T>(a T, b T) T {
    a
}

fun f() void {
    _ = pick(true, "a")
}
```

```error
test.met:6:20: type mismatch: expected Bool, got Str
    fun f() void {
        _ = pick(true, "a")
                       ^^^
    }
```

**A `&mut` and a `&` are a `&` together, as arguments for one type parameter and as elements of an array**

```metall
fun pick<T>(a T, b T) void {}

fun f(a &mut Int, b &Int) void {
    pick(a, b)
    let c = [a, b]
}
```

```core
fun test.pick<T>(a T, b T) void {
}

fun test.f(a &mut Int, b &Int) void {
    test.pick.<&Int>(a, b)
    let c [2]&Int = [a, b]
}
```

**A value and a union that holds it are the union together, as arguments for one type parameter and as elements of an array**

```metall
union Answer<T> = T | Str

fun pick<T>(a T, b T) void {}

fun f(n Int, w Answer<Int>, o Option<Int>) void {
    pick(n, w)
    pick(o, n)
    let a = [n, o]
    let b = [w, n]
}
```

```core
fun test.pick<T>(a T, b T) void {
}

fun test.f(n Int, w test.Answer<Int>, o Option<Int>) void {
    test.pick.<test.Answer<Int>>(test.Answer<Int>(n), w)
    test.pick.<Option<Int>>(o, Option<Int>(n))
    let a [2]Option<Int> = [Option<Int>(n), o]
    let b [2]test.Answer<Int> = [w, test.Answer<Int>(n)]
}
```

**A receiver of the wrong type is an error, also if only an argument behind it gives the type argument**

```metall
struct P {}

fun P.first<T>(xs []T, y T) void {}

fun f(p P) void {
    p.first(1)
}
```

```error
test.met:6:5: type mismatch: expected []Int, got P
    fun f(p P) void {
        p.first(1)
        ^
    }
```

**A `mut` receiver is an error if an argument behind it widens the type argument to the whole enum**

`NetErr.timeout` makes `T` an `Err`. With a `&mut Err` the method could store a `NetErr` in `e`.

```metall
enum IOErr Err =
    | broken

enum NetErr Err =
    | timeout

fun IOErr.set<T>(x &mut T, y T) void {}

fun f() void {
    mut e = IOErr.broken
    e.set(NetErr.timeout)
}
```

```error
test.met:11:5: type mismatch: expected &mut Err, got IOErr
        mut e = IOErr.broken
        e.set(NetErr.timeout)
        ^
    }
```

**An argument that does not fit the type argument of the receiver is an error at the argument**

```metall
struct Box<T> {
    v T
}

fun Box.set(b &mut Box, v T) void {
    b.v = v
}

fun f(b &mut Box<U8>, o ?U8) void {
    b.set(o)
}
```

```error
test.met:10:11: type mismatch: expected U8, got Option<U8>
    fun f(b &mut Box<U8>, o ?U8) void {
        b.set(o)
              ^
    }
```

**A type parameter that no argument gives is an error**

```metall
fun size<T>() Int {
    1
}

fun f() Int {
    size()
}
```

```error
test.met:6:5: cannot infer type argument T for size
    fun f() Int {
        size()
        ^^^^^^
    }
```

**A number has the type that the place gives, and gives the type argument**

```metall
fun id<T>(x T) T {
    x
}

fun f(@a Arena) void {
    let x U8 = id(200)
    let y &mut U8 = @a.new(200)
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.f(@a Arena) void {
    let x U8 = test.id.<U8>(200)
    let y &mut U8 = @a.new(200)
}
```

**A number gives the type argument, and the result becomes the union that is wanted**

```metall
union Answer<T> = T | Str

fun id<T>(x T) T {
    x
}

fun f() void {
    let a Answer<U8> = id(200)
    let b Option<U8> = id(200)
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.f() void {
    let a test.Answer<U8> = test.Answer<U8>(test.id.<U8>(200))
    let b Option<U8> = Option<U8>(test.id.<U8>(200))
}
```

**An array of numbers gives the type argument, and the result becomes the union that is wanted**

```metall
fun id<T>(x T) T {
    x
}

fun f() Option<[2]U8> {
    id([1, 2])
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.f() Option<[2]U8> {
    Option<[2]U8>(test.id.<[2]U8>([1, 2]))
}
```

**An array of numbers in an array gives the type argument, and the result becomes the union that is wanted**

```metall
union Answer<T> = T | Str

fun first<T>(x [2]T) T {
    x[0]
}

fun f() void {
    let a Answer<[1]U8> = first([[1], [2]])
    let b Option<[1]U8> = first([[1], [2]])
}
```

```core
fun test.first<T>(x [2]T) T {
    x[0]
}

fun test.f() void {
    let a test.Answer<[1]U8> = test.Answer<[1]U8>(test.first.<[1]U8>([[1], [2]]))
    let b Option<[1]U8> = Option<[1]U8>(test.first.<[1]U8>([[1], [2]]))
}
```

**A slice of numbers in an array gives the type argument, and the result becomes the union that is wanted**

```metall
union Answer<T> = T | Str

fun first<T>(x [2]T) T {
    x[0]
}

fun f(s []U8) void {
    let a Answer<[]U8> = first([[], s])
    let b Option<[]U8> = first([[], s])
}
```

```core
fun test.first<T>(x [2]T) T {
    x[0]
}

fun test.f(s []U8) void {
    let a test.Answer<[]U8> = test.Answer<[]U8>(test.first.<[]U8>([[], s]))
    let b Option<[]U8> = Option<[]U8>(test.first.<[]U8>([[], s]))
}
```

**A number for a type argument that is a union in the place is an error**

```metall
struct Box<T> {
    v T
}

fun make<T>(v T) Box<T> {
    Box(v)
}

fun f() Box<?Int> {
    make(5)
}
```

```error
test.met:10:5: type mismatch: expected Box<Option<Int>>, got Box<Int>
    fun f() Box<?Int> {
        make(5)
        ^^^^^^^
    }
```

**A call gets its type argument from the variant of a union that its place wants**

```metall
union Answer<T> = T | Str

struct Box<T> {
    v ?T
}

fun make<T>() Box<T> {
    Box<T>(None())
}

fun f() void {
    let a Answer<Box<Int>> = make()
    let b Option<Box<Int>> = make()
}
```

```core
fun test.make<T>() test.Box<T> {
    test.Box<T>(v = Option<T>(None()))
}

fun test.f() void {
    let a test.Answer<test.Box<Int>> = test.Answer<test.Box<Int>>(test.make.<Int>())
    let b Option<test.Box<Int>> = Option<test.Box<Int>>(test.make.<Int>())
}
```

**A call is an error if two variants of the union could give its type argument**

```metall
struct Box<T> {
    v ?T
}

union Two = Box<Int> | Box<Str>

fun make<T>() Box<T> {
    Box<T>(None())
}

fun f() Two {
    make()
}
```

```error
test.met:12:5: cannot infer type argument T for make
    fun f() Two {
        make()
        ^^^^^^
    }
```

**An argument with a type gives the type argument before the place does**

```metall
fun id<T>(x T) T {
    x
}

fun f(x Int) ?Int {
    id(x)
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.f(x Int) Option<Int> {
    Option<Int>(test.id.<Int>(x))
}
```

**An argument that never arrives gives the type argument `never`**

The call of `id` returns a `never`, so the program cannot discard the result.

```metall
fun id<T>(x T) T {
    x
}

fun f() void {
    _ = id(panic("x"))
}
```

```error
test.met:6:9: cannot discard expression of type never
    fun f() void {
        _ = id(panic("x"))
            ^^^^^^^^^^^^^^
    }
```

**A default with a type parameter in its type is a function that the call calls**

```metall
fun f<T>(x T, other ?T = None()) void {
    f(1)
}
```

```core
fun test.f<T>(x T, other Option<T>) void {
    test.f.<Int>(1, test.f.__default_0.<Int>())
}

fun test.f.__default_0<T>() Option<T> {
    Option<T>(None())
}
```

**The default of a parameter can be a generic function with the type parameter of the function**

```metall
fun id<T>(x T) T {
    x
}

fun apply<T>(x T, g fun(T) T = id.<T>) T {
    g(x)
}

fun f() Int {
    apply(1)
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.apply<T>(x T, g fun(T) T) T {
    g(x)
}

fun test.f() Int {
    test.apply.<Int>(1, test.apply.__default_0.<Int>())
}

fun test.apply.__fun_value_0<T>(captures Ptr<void>, x T) T {
    test.id.<T>(x)
}

fun test.apply.__default_0<T>() fun(T) T {
    (test.apply.__fun_value_0.<T>, Ptr<void>.null())
}
```

**A call with too many type arguments is an error**

```metall
fun id<T>(x T) T {
    x
}

fun f() Int {
    id.<Int, Str>(1)
}
```

```error
test.met:6:5: type argument count mismatch: expected 1, got 2
    fun f() Int {
        id.<Int, Str>(1)
        ^^^^^^^^^^^^^
    }
```

**A field of a type parameter is an error**

```metall
fun f<T>(x T) void {
    _ = x.y
}
```

```error
test.met:2:9: unconstrained type parameter has no fields or methods: T
    fun f<T>(x T) void {
        _ = x.y
            ^^^
    }
```

**An operator on a type parameter is an error**

```metall
fun f<T>(x T) T {
    x + x
}
```

```error
test.met:2:5: type mismatch: binary operation '+' expects an integer or float, got T
    fun f<T>(x T) T {
        x + x
        ^
    }
```

**A `match` on a type parameter is an error**

```metall
fun f<T>(x T) void {
    match x {
        else: {}
    }
}
```

```error
test.met:2:11: match expression must be a union or enum type, got T
    fun f<T>(x T) void {
        match x {
              ^
            else: {}
```

**A literal for a type parameter is an error**

```metall
fun f<T>() void {
    let x T = 5
}
```

```error
test.met:2:15: type mismatch: expected T, got Int
    fun f<T>() void {
        let x T = 5
                  ^
    }
```

## Values that do not know their type

A literal like `5` or `[]` does not know its type. If values belong together, the ones that know their type tell it
to the others.

**A call in a call gives the type of its place to a number**

```metall
fun id<T>(x T) T {
    x
}

fun f() ?U8 {
    id(id(200))
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.f() Option<U8> {
    Option<U8>(test.id.<U8>(test.id.<U8>(200)))
}
```

**A number and a `None()` in the sides of an `if` get the union that the place of the call wants**

```metall
fun id<T>(x T) T {
    x
}

fun f(is_empty Bool) ?U8 {
    id(if is_empty { None() } else { 5 })
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.f(is_empty Bool) Option<U8> {
    test.id.<Option<U8>>(if is_empty {
        Option<U8>(None())
    } else {
        Option<U8>(5)
    })
}
```

**A call with a number takes the type of the argument behind it**

The `count` is a `U8`, so the 5 is one too.

```metall
fun id<T>(x T) T {
    x
}

fun max<T>(a T, b T) T {
    b
}

fun f(count U8) U8 {
    max(id(5), count)
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.max<T>(a T, b T) T {
    b
}

fun test.f(count U8) U8 {
    test.max.<U8>(test.id.<U8>(5), count)
}
```

**The elements of an array take the type of the parameter although its length is still open**

Nobody has said the `size` when the elements are checked. But each element goes to a `?U8`, whatever the `size` is.

```metall
fun count<size Int>(ages [size]?U8) Int {
    size
}

fun f(age U8) void {
    let a = count([age])
    let b = count([age, 40, None()])
    let c = count([3 of None()])
}
```

```core
fun test.count<size Int>(ages [size]Option<U8>) Int {
    size
}

fun test.f(age U8) void {
    let a Int = test.count.<1>([Option<U8>(age)])
    let b Int = test.count.<3>([Option<U8>(age), Option<U8>(40), Option<U8>(None())])
    let c Int = test.count.<3>([3 of Option<U8>(None())])
}
```

**The fields of a new struct take the types that the parameter gives although another one is still open**

The parameter wants a `U8` as the `value`, so the 5 is one. The `key` can be anything.

```metall
struct Entry<K, V> {
    key K
    value V
}

fun value<K>(entry Entry<K, U8>) U8 {
    entry.value
}

fun f() U8 {
    value(Entry("age", 5))
}
```

```core
fun test.value<K>(entry test.Entry<K, U8>) U8 {
    entry.value
}

fun test.f() U8 {
    test.value.<Str>(test.Entry<Str, U8>(key = "age", value = 5))
}
```

**A side of an `if` that is a number takes the type of the other side in both orders**

```metall
fun f(is_empty Bool, count U8) void {
    let a = if is_empty { 0 } else { count }
    let b = if is_empty { count } else { 0 }
}
```

```core
fun test.f(is_empty Bool, count U8) void {
    let a U8 = if is_empty {
        0
    } else {
        count
    }
    let b U8 = if is_empty {
        count
    } else {
        0
    }
}
```

**A number in a side takes the type of a call in the other side that gets its type from its last argument**

`limit` says that the call returns a `U8`, so the 5 is a `U8` too. The 2 is an `Int`, and the result does not depend on
it.

```metall
fun last<T, N>(first T, count N, second T) T {
    second
}

fun f(is_small Bool, limit U8) void {
    let size = if is_small { 5 } else { last(0, 2, limit) }
}
```

```error
```

**A number in a call takes the type of a call behind it that gets its type from its last argument**

```metall
fun last<T, N>(first T, count N, second T) T {
    second
}

fun same<T>(a T, b T) void {}

fun f(limit U8) void {
    same(5, last(0, 2, limit))
}
```

```error
```

**A case of a `when` or a `match` that is a number takes the type of the other cases**

```metall
fun f(level Int, count U8, found ?U8) void {
    let a = when level {
        case 1: 0
        case 2: count
        else: 9
    }
    let b = match found {
        case None: 0
        case U8 n: n
    }
}
```

```core
fun test.f(level Int, count U8, found Option<U8>) void {
    let a U8 = steps {
        let subject Int = level
        if subject == 1 {
            0
        } else if subject == 2 {
            count
        } else {
            9
        }
    }
    let b U8 = match found {
        case None: {
            0
        }
        case U8 n: {
            n
        }
    }
}
```

**A number that meets a union in a union takes the type of the outer union, also in a call or a side**

A `Size` can hold a number as a `U8` and as an `Int`. The `U8` is a variant of the `Size` itself, so it counts first.

```metall
union Size = U8 | ?Int

fun id<T>(x T) T {
    x
}

fun f(is_empty Bool, size Size) void {
    let a = [5, size]
    let b = [id(5), size]
    let c = if is_empty { 5 } else { size }
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.f(is_empty Bool, size test.Size) void {
    let a [2]test.Size = [test.Size(5), size]
    let b [2]test.Size = [test.Size(test.id.<U8>(5)), size]
    let c test.Size = if is_empty {
        test.Size(5)
    } else {
        size
    }
}
```

**A number in a side is an error if it does not fit the type of the other side**

The 300 could be the `Int` in the `?Int`. But a number in a `Size` is a `U8`, and a 300 is too large for it.

```metall
union Size = U8 | ?Int

fun f(is_empty Bool, size Size) Size {
    let next = if is_empty { 300 } else { size }
    next
}
```

```error
test.met:4:30: literal 300 out of range for U8
    fun f(is_empty Bool, size Size) Size {
        let next = if is_empty { 300 } else { size }
                                 ^^^
        next
```

**Two structs that know their type fit together if the first one can hold more**

```metall
struct Box<T> {
    value T
}

fun both<T>(a Box<T>, b Box<T>) void {}

fun f(count U8, found ?U8) void {
    both(Box(found), Box(count))
}
```

```error
```

**Two structs that know their type are an error if the second one can hold more**

```metall
struct Box<T> {
    value T
}

fun both<T>(a Box<T>, b Box<T>) void {}

fun f(count U8, found ?U8) void {
    both(Box(count), Box(found))
}
```

```error
test.met:8:26: type mismatch: expected U8, got Option<U8>
    fun f(count U8, found ?U8) void {
        both(Box(count), Box(found))
                             ^^^^^
    }
```

**A block whose number takes the type of the other side declares its `let` only once**

```metall
fun f(is_small Bool, n Int, limit U8) void {
    let size = if is_small {
        let count = n
        5
    } else {
        limit
    }
}
```

```core
fun test.f(is_small Bool, n Int, limit U8) void {
    let size U8 = if is_small {
        let count Int = n
        5
    } else {
        limit
    }
}
```

**A number that becomes a `U8` leaves no `Int` in a generic function**

The 5 could be an `Int` until `other` says that it is a `U8`. An `Either<Int, Int>` would be an error, because it has
the same variant twice.

```metall mono
union Either<A, B> = A | B

fun either<A, B>(a A, b B) Either<A, B> {
    b
}

fun first<T>(a T, count Int) T {
    a
}

fun same<T>(a T, b T) void {}

fun one() Int {
    1
}

fun f<T>(item T, other Either<T, U8>) void {
    same(first(count = one(), a = either(item, 5)), other)
}

fun g() void {
    f(1, U8(7))
}
```

```core
fun test.one() Int {
    1
}

fun test.g() void {
    test.f<Int>(1, test.Either<Int, U8>(7))
}

fun test.f<Int>(item Int, other test.Either<Int, U8>) void {
    test.same<test.Either<Int, U8>>(steps {
        let count Int = test.one()
        let a test.Either<Int, U8> = test.either<Int, U8>(item, 5)
        test.first<test.Either<Int, U8>>(a, count)
    }, other)
}

fun test.either<Int, U8>(a Int, b U8) test.Either<Int, U8> {
    test.Either<Int, U8>(b)
}

fun test.first<test.Either<Int, U8>>(a test.Either<Int, U8>, count Int) test.Either<Int, U8> {
    a
}

fun test.same<test.Either<Int, U8>>(a test.Either<Int, U8>, b test.Either<Int, U8>) void {
}
```

## Generic structs and unions

The tag `mono` shows the program without type parameters. A `Box<Int>` is a type of its own in both forms.

**Each new struct of a generic struct gets its type arguments from its values**

```metall
struct Box<T> {
    v T
}

fun f() void {
    _ = Box(1)
    _ = Box("a")
}
```

```core
fun test.f() void {
    _ = test.Box<Int>(v = 1)
    _ = test.Box<Str>(v = "a")
}
```

**An instance of a function builds the struct with its own type argument**

```metall mono
struct Box<T> {
    v T
}

fun box<T>(x T) Box<T> {
    Box(x)
}

fun f() void {
    _ = box(1)
    _ = box("a")
}
```

```core
fun test.f() void {
    _ = test.box<Int>(1)
    _ = test.box<Str>("a")
}

fun test.box<Int>(x Int) test.Box<Int> {
    test.Box<Int>(v = x)
}

fun test.box<Str>(x Str) test.Box<Str> {
    test.Box<Str>(v = x)
}
```

**A method of a generic struct has the type parameter of the struct if its header names it**

```metall
struct Box<T> {
    v T
}

fun Box.get(b Box) T {
    b.v
}

fun f(b Box<Int>) Int {
    b.get()
}
```

```core
fun test.Box.get<T>(b test.Box<T>) T {
    b.v
}

fun test.f(b test.Box<Int>) Int {
    test.Box.get.<Int>(b)
}
```

**A method of a generic struct becomes one function for each instance**

```metall mono
struct Box<T> {
    v T
}

fun Box.get(b Box) T {
    b.v
}

fun f(b Box<Int>) Int {
    b.get()
}
```

```core
fun test.f(b test.Box<Int>) Int {
    test.Box.get<Int>(b)
}

fun test.Box.get<Int>(b test.Box<Int>) Int {
    b.v
}
```

**A type parameter of the method comes behind the ones of the struct**

```metall
struct Box<T> {
    v T
}

fun Box.pick<U>(b Box, u U) U {
    u
}

fun f(b Box<Int>) Bool {
    b.pick(true)
}
```

```core
fun test.Box.pick<T, U>(b test.Box<T>, u U) U {
    u
}

fun test.f(b test.Box<Int>) Bool {
    test.Box.pick.<Int, Bool>(b, true)
}
```

**An instance of a method has the type arguments of the struct and its own**

```metall mono
struct Box<T> {
    v T
}

fun Box.pick<U>(b Box, u U) U {
    u
}

fun f(b Box<Int>) Bool {
    b.pick(true)
}
```

```core
fun test.f(b test.Box<Int>) Bool {
    test.Box.pick<Int, Bool>(b, true)
}

fun test.Box.pick<Int, Bool>(b test.Box<Int>, u Bool) Bool {
    u
}
```

**A method for one instance has no type parameter**

```metall
struct Box<T> {
    v T
}

fun Box.twice(b Box<Int>) Int {
    b.v * 2
}

fun f() Int {
    Box(3).twice()
}
```

```core
fun test.Box.twice(b test.Box<Int>) Int {
    b.v * 2
}

fun test.f() Int {
    test.Box.twice(test.Box<Int>(v = 3))
}
```

**The type in front of a method gives the type arguments of the struct**

```metall
struct Box<T> {
    v ?T
}

fun Box.new() Box {
    Box<T>(None())
}

fun f() void {
    _ = Box<Int>.new()
}
```

```core
fun test.Box.new<T>() test.Box<T> {
    test.Box<T>(v = Option<T>(None()))
}

fun test.f() void {
    _ = test.Box.new.<Int>()
}
```

**A `Box<T>` learns its type argument from a `Box<Int>`**

```metall
struct Box<T> {
    v T
}

fun open<T>(b Box<T>) T {
    b.v
}

fun f(b Box<Int>) Int {
    open(b)
}
```

```core
fun test.open<T>(b test.Box<T>) T {
    b.v
}

fun test.f(b test.Box<Int>) Int {
    test.open.<Int>(b)
}
```

**A value goes into an instance of a generic union**

```metall
union Either<A, B> = A | B

fun f<T>(x T) Either<T, Str> {
    x
}

fun g() Either<Int, Str> {
    f(1)
}
```

```core
fun test.f<T>(x T) test.Either<T, Str> {
    test.Either<T, Str>(x)
}

fun test.g() test.Either<Int, Str> {
    test.f.<Int>(1)
}
```

**An instance of a function puts the value into the same variant of the union**

```metall mono
union Either<A, B> = A | B

fun f<T>(x T) Either<T, Str> {
    x
}

fun g() Either<Int, Str> {
    f(1)
}
```

```core
fun test.g() test.Either<Int, Str> {
    test.f<Int>(1)
}

fun test.f<Int>(x Int) test.Either<Int, Str> {
    test.Either<Int, Str>(x)
}
```

**The place that a new union goes to gives a type argument that is still open**

```metall
fun f() ?Int {
    Option(None())
}
```

```core
fun test.f() Option<Int> {
    Option<Int>(None())
}
```

**The place that a new struct goes to decides its type argument, and the value only has to fit**

```metall
struct Box<T> {
    v T
}

fun f() Box<?Int> {
    Box(5)
}
```

```core
fun test.f() test.Box<Option<Int>> {
    test.Box<Option<Int>>(v = Option<Int>(5))
}
```

**A new struct gets its type argument from the variant of a union that its place wants**

```metall
union Answer<T> = T | Str

struct Box<T> {
    v T
}

fun f() void {
    let a Answer<Box<U8>> = Box(5)
    let b Option<Box<U8>> = Box(5)
}
```

```core
static test.f.a test.Answer<test.Box<U8>> = test.Answer<test.Box<U8>>(test.Box<U8>(v = 5))
static test.f.b Option<test.Box<U8>> = Option<test.Box<U8>>(test.Box<U8>(v = 5))

fun test.f() void {
}
```

**A new struct in a method of the same struct has the type parameter of the method if no value gives another type**

```metall
struct List<T> {
    len Int
}

fun List.new(len Int) List {
    let l = List(len)
    l
}
```

```core
fun test.List.new<T>(len Int) test.List<T> {
    let l test.List<T> = test.List<T>(len = len)
    l
}
```

**A new union that gets a value of the same union in a method of the union holds that union**

```metall
union Cell<T> = T | Str

fun Cell.twice(c Cell) void {
    let twice = Cell(c)
}
```

```core
fun test.Cell.twice<T>(c test.Cell<T>) void {
    let twice test.Cell<test.Cell<T>> = test.Cell<test.Cell<T>>(c)
}
```

**A new struct in a method of the same struct is an error if a value gives another type and leaves a type parameter open**

```metall
struct Two<A, B> {
    a A
}

fun Two.again(t Two) void {
    let x = Two("s")
}
```

```error
test.met:6:13: cannot infer type argument B for Two
    fun Two.again(t Two) void {
        let x = Two("s")
                ^^^
    }
```

**A value goes through a `?T` into the union inside of it**

```metall
union Num = Int | Str

fun f() ?Num {
    "a"
}
```

```core
fun test.f() Option<test.Num> {
    Option<test.Num>(test.Num("a"))
}
```

**A union that gets the same variant twice from its type argument is an error**

```metall
union Pair<T> = T | Int

fun f(p Pair<Int>) void {}
```

```error
test.met:3:9: duplicate union variant: Int in Pair<Int>
    
    fun f(p Pair<Int>) void {}
            ^^^^^^^^^
    
```

**A call that returns a union with the same variant twice is an error**

```metall
fun wrap<T>(x T) ?T {
    x
}

fun f() void {
    match wrap(None()) {
        case None: {}
    }
}
```

```error
test.met:6:11: duplicate union variant: None in ?None
    fun f() void {
        match wrap(None()) {
              ^^^^^^^^^^^^
            case None: {}
```

**A call in a generic function that gives a parameter the same variant twice is an error, also if nobody calls that function**

```metall
fun f<T>(x ?T) void {}

fun g<U>(u U) void {
    f.<None>(None())
}
```

```error
test.met:4:5: duplicate union variant: None in ?None
    fun g<U>(u U) void {
        f.<None>(None())
        ^^^^^^^^^^^^^^^^
    }
```

**A new struct with a field that gets the same variant twice is an error**

```metall
struct Box<T> {
    v T
    next ?T
}

fun f() void {
    _ = Box(None(), None())
}
```

```error
test.met:7:9: duplicate union variant: None in ?None
    fun f() void {
        _ = Box(None(), None())
            ^^^^^^^^^^^^^^^^^^^
    }
```

**A struct whose type argument grows in its own field is an error, also if nobody uses it**

```metall
struct Box<T> {
    v T
}

struct Nest<T> {
    child ?&Nest<Box<T>>
}
```

```error
test.met:5:1: generic type test.Nest nests deeper than 64 levels; likely unbounded recursion
    
    struct Nest<T> {
    ^
        child ?&Nest<Box<T>>
    }
    ^
    
```

**A field with a type of 65 levels is an error**

```metall
struct Box<T> {
    v T
}

struct Deep {
    v ?&Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Int>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>
}
```

```error
test.met:6:7: type nests deeper than 64 levels
    struct Deep {
        v ?&Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Box<Int>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>>
          ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A parameter with a type of 65 levels is an error**

```metall
fun f(x &&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&Int) void {}
```

```error
test.met:1:9: type nests deeper than 64 levels
    fun f(x &&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&Int) void {}
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    
```

**The type parameter of the struct is an error in a method whose header has only an instance of the struct**

```metall
struct Box<T> {
    v T
}

fun Box.twice(b Box<Int>) void {
    let x ?T = None()
}
```

```error
test.met:6:12: T belongs to Box, but the header of this method does not name it
    fun Box.twice(b Box<Int>) void {
        let x ?T = None()
               ^
    }
```

**A type parameter of the struct is an error in a method whose header names only another one**

```metall
struct Two<A, B> {
    a A
    b B
}

fun Two.first(a A) A {
    let x ?B = None()
    a
}
```

```error
test.met:7:12: B belongs to Two, but the header of this method does not name it
    fun Two.first(a A) A {
        let x ?B = None()
               ^
        a
```

**The bare name of the struct is an error in a method whose header has only an instance of the struct**

```metall
struct Box<T> {
    v T
}

fun Box.twice(b Box<Int>) void {
    let x ?Box = None()
}
```

```error
test.met:6:12: T belongs to Box, but the header of this method does not name it
    fun Box.twice(b Box<Int>) void {
        let x ?Box = None()
               ^^^
    }
```

**A call of a method whose header does not name the struct is an error without the type argument**

```metall
struct Box<T> {
    v T
}

fun Box.show() void {}

fun main() void {
    Box.show()
}
```

```error
test.met:8:5: cannot infer type argument T for show
    fun main() void {
        Box.show()
        ^^^^^^^^^^
    }
```

**The type parameter of the struct is an error in a function inside of a method that does not have it**

```metall
struct Box<T> {
    v T
}

fun Box.twice(b Box<Int>) void {
    fun f(x T) void {}
}
```

```error
test.met:6:13: T belongs to Box, but the header of this method does not name it
    fun Box.twice(b Box<Int>) void {
        fun f(x T) void {}
                ^
    }
```

**The type parameter of the struct is an error in a method of another generic struct inside of a method that does not have it**

```metall
struct Box<T> {
    v T
}

fun Box.twice(b Box<Int>) void {
    struct Item<U> {
        u U
    }

    fun Item.first(i Item) ?T {
        None()
    }
}
```

```error
test.met:10:29: T belongs to Box, but the header of this method does not name it
    
        fun Item.first(i Item) ?T {
                                ^
            None()
```

**Two methods with the same name for two instances are an error**

```metall
struct Box<T> {
    v T
}

fun Box.get(b Box<Int>) Int {
    b.v
}

fun Box.get(b Box<Str>) Str {
    b.v
}
```

```error
test.met:9:5: symbol already defined: test.Box.get
    
    fun Box.get(b Box<Str>) Str {
        ^^^^^^^
        b.v
```

**A method that takes the struct by value is an error on a reference to one**

```metall
struct Box<T> {
    v T
}

fun Box.get(b Box) T {
    b.v
}

fun f(r &Box<Int>) Int {
    r.get()
}
```

```error
test.met:10:5: type mismatch: expected Box<Int>, got &Box<Int>
    fun f(r &Box<Int>) Int {
        r.get()
        ^
    }
```

**A public union with a private type in a type argument of a variant is an error**

```metall
struct Private {}

pub struct Box<T> {
    v T
}

pub union Shape = Box<Private> | Int
```

```error
test.met:7:19: public union Shape contains non-public variant type test.Private
    
    pub union Shape = Box<Private> | Int
                      ^^^^^^^^^^^^
    
```

**A type with too many type arguments is an error**

```metall
struct Box<T> {
    v T
}

fun f(b Box<Int, Str>) void {}
```

```error
test.met:5:9: type argument count mismatch: expected 1, got 2
    
    fun f(b Box<Int, Str>) void {}
            ^^^^^^^^^^^^^
    
```

**A new struct with a type parameter that no value gives is an error**

```metall
struct Empty<T> {}

fun f() void {
    _ = Empty()
}
```

```error
test.met:4:9: cannot infer type argument T for Empty
    fun f() void {
        _ = Empty()
            ^^^^^
    }
```

**A type parameter of a struct with a name of the prelude is an error**

```metall
struct Box<Int> {
    v Int
}
```

```error
test.met:1:12: reserved symbol: Int (defined in prelude)
    struct Box<Int> {
               ^^^
        v Int
```

**A struct with a type parameter is an error in an `extern` function that is generic**

```metall
struct Box<T> {
    v T
}

extern fun g<T>(b &Box<T>) void
```

```error
test.met:5:14: an extern function may only use T as ffi.Ptr<T> or ffi.PtrMut<T>
    
    extern fun g<T>(b &Box<T>) void
                 ^
    
```

## Value parameters

A type parameter with a small letter stands for a number. Behind the tag `mono` the number is in its place.

**A body reads a value parameter by its name**

```metall
fun fill<n Int>() [n]Int {
    [n of n * 2]
}

fun f() void {
    _ = fill.<2>()
    _ = fill.<3>()
}
```

```core
fun test.fill<n Int>() [n]Int {
    [n of n * 2]
}

fun test.f() void {
    _ = test.fill.<2>()
    _ = test.fill.<3>()
}
```

**A function becomes one function for each number that it is called with**

```metall mono
fun fill<n Int>() [n]Int {
    [n of n * 2]
}

fun f() void {
    _ = fill.<2>()
    _ = fill.<3>()
}
```

```core
fun test.f() void {
    _ = test.fill<2>()
    _ = test.fill<3>()
}

fun test.fill<2>() [2]Int {
    [2 of 2 * 2]
}

fun test.fill<3>() [3]Int {
    [3 of 3 * 2]
}
```

**A method gets the number from the type of its receiver**

```metall
struct Ring<size Int> {
    items [size]Bool
}

fun Ring.size(r &Ring) Int {
    size
}

fun f(r &Ring<4>) Int {
    r.size()
}
```

```core
fun test.Ring.size<size Int>(r &test.Ring<size>) Int {
    size
}

fun test.f(r &test.Ring<4>) Int {
    test.Ring.size.<4>(r)
}
```

**A method of a struct with a number becomes one function for each number**

```metall mono
struct Ring<size Int> {
    items [size]Bool
}

fun Ring.size(r &Ring) Int {
    size
}

fun f(r &Ring<4>) Int {
    r.size()
}
```

```core
fun test.f(r &test.Ring<4>) Int {
    test.Ring.size<4>(r)
}

fun test.Ring.size<4>(r &test.Ring<4>) Int {
    4
}
```

**A method whose header does not name its struct takes the number from the type in front of it**

```metall
struct Ring<size Int> {
    items [size]Bool
}

fun Ring.size() Int {
    size
}

fun f() Int {
    Ring<4>.size()
}
```

```core
fun test.Ring.size<size Int>() Int {
    size
}

fun test.f() Int {
    test.Ring.size.<4>()
}
```

**A `==` on two arrays with an unknown length calls a generic function**

```metall
fun f<n Int>(a [n]Bool, b [n]Bool) Bool {
    a == b
}
```

```core
fun test.f<n Int>(a [n]Bool, b [n]Bool) Bool {
    test.equal.<n>(a, b)
}

fun test.equal<n Int>(a [n]Bool, b [n]Bool) Bool {
    steps {
        mut next Int = 0
        let end Int = a.len
        loop#0 {
            if next < end then steps {
                let i Int = next
                next = next +% 1
                if a[i] == b[i] then void else return false
            } else break#0
        }
    }
    true
}
```

**The function for a `==` has an instance for each length**

```metall mono
fun same<n Int>(a [n]Bool, b [n]Bool) Bool {
    a == b
}

fun f() Bool {
    same([true], [false])
}
```

```core
fun test.f() Bool {
    test.same<1>([true], [false])
}

fun test.same<1>(a [1]Bool, b [1]Bool) Bool {
    test.equal<1>(a, b)
}

fun test.equal<1>(a [1]Bool, b [1]Bool) Bool {
    steps {
        mut next Int = 0
        let end Int = a.len
        loop#0 {
            if next < end then steps {
                let i Int = next
                next = next +% 1
                if a[i] == b[i] then void else return false
            } else break#0
        }
    }
    true
}
```

**An index is compared when the program runs if the length or the index is a value parameter**

The `steps` around a number say that nobody has compared it with the length yet.

```metall
fun f<n Int>(a [n]Int, b [3]Int) void {
    _ = a[0]
    _ = b[n]
}
```

```core
fun test.f<n Int>(a [n]Int, b [3]Int) void {
    _ = a[steps {
        0
    }]
    _ = b[steps {
        n
    }]
}
```

**The bounds of a slice are compared when the program runs if one of them is a value parameter**

```metall
fun f<n Int>(a &[3]Int) void {
    _ = a[1..n]
}
```

```core
fun test.f<n Int>(a &[3]Int) void {
    _ = a.*[1..steps {
        n
    }]
}
```

**An array whose length is a value parameter stays in the function**

```metall
fun f<n Int>() void {
    let a = [n of 1][..]
}
```

```core
fun test.f<n Int>() void {
    let a []Int = [n of 1][..]
}
```

**The length of an array without a type is known before its elements**

```metall
struct Bytes<size Int> {
    data [size]U8
}

fun f() void {
    let a = Bytes([1, 2])
}
```

```core
static test.f.a test.Bytes<2> = test.Bytes<2>(data = [1, 2])

fun test.f() void {
}
```

**A number that an argument gives is an error if it does not fit the type of the parameter**

```metall
fun count<n U8>(a [n]Bool) void {}

fun f() void {
    count([300 of true])
}
```

```error
test.met:4:5: literal 300 out of range for U8
    fun f() void {
        count([300 of true])
        ^^^^^^^^^^^^^^^^^^^^
    }
```

**A value parameter does not go to one with another integer type**

```metall
fun wide<n Int>(a [n]Bool) void {}

fun narrow<n U8>(a [n]Bool) void {
    wide(a)
}
```

```error
test.met:4:5: type mismatch: expected Int, got U8
    fun narrow<n U8>(a [n]Bool) void {
        wide(a)
        ^^^^^^^
    }
```

**A number is an error where a function of `std.ffi` needs a type**

```metall
use std.ffi

fun f() Int {
    ffi.sizeof.<3>()
}
```

```error
test.met:4:5: type argument T must be a type, got 3
    fun f() Int {
        ffi.sizeof.<3>()
        ^^^^^^^^^^^^^^
    }
```

**A value parameter cannot be borrowed with `&mut`**

```metall
fun f<n Int>() void {
    let x = &mut n
}
```

```error
test.met:2:18: cannot borrow n mutably: it is immutable
    fun f<n Int>() void {
        let x = &mut n
                     ^
    }
```

**A parameter cannot have the name of a value parameter**

```metall
fun f<n Int>(n Int) void {}
```

```error
test.met:1:14: symbol already defined: n
    fun f<n Int>(n Int) void {}
                 ^
    
```

**A union that has the same array twice after the numbers are in it is an error**

```metall
union Either<a Int, b Int> = [a]Bool | [b]Bool

fun f(e Either<2, 2>) void {}
```

```error
test.met:3:9: duplicate union variant: [2]Bool in Either<2, 2>
    
    fun f(e Either<2, 2>) void {}
            ^^^^^^^^^^^^
    
```

**A value parameter that can be larger than an `Int` is an error as the length of an array**

```metall
fun f<n U64>(a [n]Bool) void {}
```

```error
test.met:1:17: n cannot be an array length: not every U64 fits an Int
    fun f<n U64>(a [n]Bool) void {}
                    ^
    
```

## Shapes

In a dump, `T.show` is the function that the constraint of `T` asks for. Behind the tag `mono` it is the function
of the type argument.

**A function with a constraint calls the function of the shape**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct A {}

fun A.show(a &A) Int {
    1
}

fun f<T Show>(t &T) Int {
    t.show()
}

fun g(a &A) Int {
    f(a)
}
```

```core
fun test.A.show(a &test.A) Int {
    1
}

fun test.f<T test.Show>(t &T) Int {
    T.show(t)
}

fun test.g(a &test.A) Int {
    test.f.<test.A>(a)
}
```

**Each instance calls the function of its own type argument**

```metall mono
shape Show {
    fun Show.show(s &Show) Int
}

struct A {}

fun A.show(a &A) Int {
    1
}

struct B {}

fun B.show(b &B) Int {
    2
}

fun f<T Show>(t &T) Int {
    t.show()
}

fun g(a &A, b &B) void {
    _ = f(a)
    _ = f(b)
}
```

```core
fun test.A.show(a &test.A) Int {
    1
}

fun test.B.show(b &test.B) Int {
    2
}

fun test.g(a &test.A, b &test.B) void {
    _ = test.f<test.A>(a)
    _ = test.f<test.B>(b)
}

fun test.f<test.A>(t &test.A) Int {
    test.A.show(t)
}

fun test.f<test.B>(t &test.B) Int {
    test.B.show(t)
}
```

**A function of the shape without a receiver is called on the type parameter**

```metall
shape Zero {
    fun Zero.new() Zero
}

fun f<T Zero>() T {
    T.new()
}
```

```core
fun test.f<T test.Zero>() T {
    T.new()
}
```

**A result that has the type of the shape has the function of the shape too**

```metall
shape Node {
    fun Node.next(n Node) Node
}

fun f<T Node>(t T) T {
    t.next().next()
}
```

```core
fun test.f<T test.Node>(t T) T {
    T.next(T.next(t))
}
```

**A method with a constraint of its own satisfies a shape if the type argument satisfies that constraint**

```metall mono
shape Show {
    fun Show.show(s Show) Int
}

struct Box<T> {
    v T
}

fun Box.show<U Show>(b Box<U>) Int {
    b.v.show()
}

struct A {}

fun A.show(a A) Int {
    1
}

fun f<T Show>(t T) Int {
    t.show()
}

fun g() Int {
    f(Box(A()))
}
```

```core
fun test.A.show(a test.A) Int {
    1
}

fun test.g() Int {
    test.f<test.Box<test.A>>(test.Box<test.A>(v = test.A()))
}

fun test.f<test.Box<test.A>>(t test.Box<test.A>) Int {
    test.Box.show<test.A>(t)
}

fun test.Box.show<test.A>(b test.Box<test.A>) Int {
    test.A.show(b.v)
}
```

**A method of a struct can use the constraint that the struct has**

```metall
shape Show {
    fun Show.show(s Show) Int
}

struct Box<T Show> {
    v T
}

fun Box.get(b Box) Int {
    b.v.show()
}
```

```core
fun test.Box.get<T test.Show>(b test.Box<T>) Int {
    T.show(b.v)
}
```

**A type parameter satisfies the shape that it has as its constraint**

```metall
shape Show {
    fun Show.show(s Show) Int
}

fun f<T Show>(t T) Int {
    t.show()
}

fun g<U Show>(u U) Int {
    f(u)
}
```

```core
fun test.f<T test.Show>(t T) Int {
    T.show(t)
}

fun test.g<U test.Show>(u U) Int {
    test.f.<U>(u)
}
```

**A receiver of the type `&T` is read through if `T` is a `&Foo`**

```metall mono
shape Show {
    fun Show.show(s &Show) Int
}

struct Foo {}

fun Foo.show(f &Foo) Int {
    1
}

fun f<T Show>(t &T) Int {
    t.show()
}

fun g(foo &Foo) Int {
    f(&foo)
}
```

```core
fun test.Foo.show(f &test.Foo) Int {
    1
}

fun test.g(foo &test.Foo) Int {
    test.f<&test.Foo>(&foo)
}

fun test.f<&test.Foo>(t &&test.Foo) Int {
    test.Foo.show(t.*)
}
```

**Every argument of the type `&T` is read through if `T` is a `&Foo`**

```metall mono
shape Same {
    fun Same.same(s Same, other &Same) Bool
}

struct Foo {}

fun Foo.same(f &Foo, other &Foo) Bool {
    true
}

fun f<T Same>(a T, b &T) Bool {
    a.same(b)
}

fun g(foo &Foo) Bool {
    f(foo, &foo)
}
```

```core
fun test.Foo.same(f &test.Foo, other &test.Foo) Bool {
    true
}

fun test.g(foo &test.Foo) Bool {
    test.f<&test.Foo>(foo, &foo)
}

fun test.f<&test.Foo>(a &test.Foo, b &&test.Foo) Bool {
    test.Foo.same(a, b.*)
}
```

**A function that takes a `&Foo` satisfies a shape that passes its own type by value if the type is a `&Foo`**

```metall mono
shape Show {
    fun Show.show(s Show) Int
}

struct Foo {}

fun Foo.show(f &Foo) Int {
    1
}

fun f<T Show>(t T) Int {
    t.show()
}

fun g(foo &Foo) Int {
    f(foo)
}
```

```core
fun test.Foo.show(f &test.Foo) Int {
    1
}

fun test.g(foo &test.Foo) Int {
    test.f<&test.Foo>(foo)
}

fun test.f<&test.Foo>(t &test.Foo) Int {
    test.Foo.show(t)
}
```

**A `&K` does not satisfy the constraint of `K`, because `K` can be a reference itself**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

fun inner<T Show>(t T) void {}

fun outer<K Show>(k &K) void {
    inner(k)
}
```

```error
test.met:8:5: type &K does not satisfy shape Show: missing method show
    fun outer<K Show>(k &K) void {
        inner(k)
        ^^^^^^^^
    }
```

**A `&K` goes to a parameter of the type `&T`, and then `T` is `K`**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

fun inner<T Show>(t &T) void {}

fun outer<K Show>(k &K) void {
    inner(k)
}
```

```core
fun test.inner<T test.Show>(t &T) void {
}

fun test.outer<K test.Show>(k &K) void {
    test.inner.<K>(k)
}
```

**A function of a shape can use a type that has the shape as its constraint**

```metall
shape Sink {
    fun Sink.put(s Sink, n Box<Sink>) Int
}

struct Box<V Sink> {
    v V
}

fun f<T Sink>(t T) Int {
    t.put(Box(t))
}
```

```core
fun test.f<T test.Sink>(t T) Int {
    T.put(t, test.Box<T>(v = t))
}
```

**Two methods that need each other for their constraints get one instance each**

```metall mono
shape Sink {
    fun Sink.put(s Sink, n Box<Sink>) Int
}

shape Go {
    fun Go.go(g Go) Int
}

struct Box<V> {
    v V
}

struct A {}

fun Box.go<W Sink>(b Box<W>) Int {
    b.v.put(b)
}

fun A.put<U Go>(a A, n U) Int {
    1
}

fun f() Int {
    Box(A()).go()
}
```

```core
fun test.f() Int {
    test.Box.go<test.A>(test.Box<test.A>(v = test.A()))
}

fun test.Box.go<test.A>(b test.Box<test.A>) Int {
    test.A.put<test.Box<test.A>>(b.v, b)
}

fun test.A.put<test.Box<test.A>>(a test.A, n test.Box<test.A>) Int {
    1
}
```

**A type without a function of the shape is an error**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct A {}

fun f<T Show>(t &T) void {}

fun g(a &A) void {
    f(a)
}
```

```error
test.met:10:5: type test.A does not satisfy shape Show: missing method show
    fun g(a &A) void {
        f(a)
        ^^^^
    }
```

**A type that does not satisfy the shape is an error in code that never runs too**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct A {}

fun f<T Show>(t &T) void {}

fun g(a &A) void {
    if false {
        f(a)
    }
}
```

```error
test.met:11:9: type test.A does not satisfy shape Show: missing method show
        if false {
            f(a)
            ^^^^
        }
```

**A constant with the name of the function does not satisfy a shape**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct A {}

let A.show = 1

fun f<T Show>(t &T) void {}

fun g(a &A) void {
    f(a)
}
```

```error
test.met:12:5: type test.A does not satisfy shape Show: missing method show
    fun g(a &A) void {
        f(a)
        ^^^^
    }
```

**A method that is not `pub` does not satisfy a `pub` function of a shape**

```metall
shape Show {
    pub fun Show.show(s &Show) Int
}

struct A {}

fun A.show(a &A) Int {
    1
}

fun f<T Show>(t &T) void {}

fun g(a &A) void {
    f(a)
}
```

```error
test.met:14:5: type test.A does not satisfy shape Show: method show must be public
    fun g(a &A) void {
        f(a)
        ^^^^
    }
```

**A `pub` method does not satisfy a function of a shape that is not `pub`**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct A {}

pub fun A.show(a &A) Int {
    1
}

fun f<T Show>(t &T) void {}

fun g(a &A) void {
    f(a)
}
```

```error
test.met:14:5: type test.A does not satisfy shape Show: method show must not be public
    fun g(a &A) void {
        f(a)
        ^^^^
    }
```

**A type that is declared in a function satisfies a shape with a `pub` function**

Nobody can write `pub` in front of the `Cat.show` in the function.

```metall
shape Show {
    pub fun Show.show(s Show) Int
}

fun f<T Show>(t T) void {
}

fun g() void {
    struct Cat {}

    fun Cat.show(c Cat) Int {
        1
    }

    f(Cat())
}
```

```error
```

**A method with another result than the function of the shape is an error**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct A {}

fun A.show(a &A) Str {
    ""
}

fun f<T Show>(t &T) void {}

fun g(a &A) void {
    f(a)
}
```

```error
test.met:14:5: type test.A does not satisfy shape Show: method show has signature fun(&test.A) Str, expected fun(&test.A) Int
    fun g(a &A) void {
        f(a)
        ^^^^
    }
```

**A method that takes a union does not satisfy a shape that passes one of its variants**

```metall
shape Put {
    fun Put.put(p &Put, n Int) void
}

union Number = Int | Bool

struct A {}

fun A.put(a &A, n Number) void {}

fun f<T Put>(t &T) void {}

fun g(a &A) void {
    f(a)
}
```

```error
test.met:14:5: type test.A does not satisfy shape Put: method put has signature fun(&test.A, test.Number) void, expected fun(&test.A, Int) void
    fun g(a &A) void {
        f(a)
        ^^^^
    }
```

**A method that takes a `?Int` does not satisfy a shape that passes an `Int`**

```metall
shape Put {
    fun Put.put(p &Put, n Int) void
}

struct A {}

fun A.put(a &A, n ?Int) void {}

fun f<T Put>(t &T) void {}

fun g(a &A) void {
    f(a)
}
```

```error
test.met:12:5: type test.A does not satisfy shape Put: method put has signature fun(&test.A, Option<Int>) void, expected fun(&test.A, Int) void
    fun g(a &A) void {
        f(a)
        ^^^^
    }
```

**An `unsafe` method does not satisfy a shape**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct A {}

unsafe fun A.show(a &A) Int {
    1
}

fun f<T Show>(t &T) void {}

fun g(a &A) void {
    f(a)
}
```

```error
test.met:14:5: type test.A does not satisfy shape Show: method show has signature unsafe fun(&test.A) Int, expected fun(&test.A) Int
    fun g(a &A) void {
        f(a)
        ^^^^
    }
```

**A method with a type parameter that the function of the shape does not give is an error**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct A {}

fun A.show<U>(a &A) Int {
    1
}

fun f<T Show>(t &T) void {}

fun g(a &A) void {
    f(a)
}
```

```error
test.met:14:5: type test.A does not satisfy shape Show: method show has a type parameter U the contract does not determine
    fun g(a &A) void {
        f(a)
        ^^^^
    }
```

**A method whose type parameter would be an arena does not satisfy a shape**

```metall
shape Put {
    fun Put.put(p &Put, @a Arena) void
}

struct A {}

fun A.put<U>(a &A, u U) void {}

fun f<T Put>(t &T) void {}

fun g(a &A) void {
    f(a)
}
```

```error
test.met:12:5: an arena cannot be a type argument
    fun g(a &A) void {
        f(a)
        ^^^^
    }
```

**A method that needs a longer type at every step to satisfy its own constraint is an error**

```metall
shape Go {
    fun Go.go(g Go, b Box<Go>) void
}

struct Box<T> {
    v T
}

fun Box.go<W, U Go>(b Box<W>, u U) void {}

fun f<T Go>(t T) void {}

fun g(b Box<Int>) void {
    f(b)
}
```

```error
test.met:14:5: type nests deeper than 64 levels
    fun g(b Box<Int>) void {
        f(b)
        ^^^^
    }
```

**A type parameter without a constraint does not satisfy a shape**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

fun f<T Show>(t &T) void {}

fun g<U>(u &U) void {
    f(u)
}
```

```error
test.met:8:5: type parameter U without a constraint does not satisfy shape test.Show
    fun g<U>(u &U) void {
        f(u)
        ^^^^
    }
```

**A type parameter with a constraint has nothing but the functions of its shape**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

fun f<T Show>(t &T) void {
    t.hide()
}
```

```error
test.met:6:5: unknown field or member: hide on T
    fun f<T Show>(t &T) void {
        t.hide()
        ^^^^^^
    }
```

**The type of a field has to satisfy the constraint of the struct that it names**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct Box<T Show> {
    v T
}

struct A {}

struct Pair {
    b Box<A>
}
```

```error
test.met:12:7: type test.A does not satisfy shape Show: missing method show
    struct Pair {
        b Box<A>
          ^^^^^^
    }
```

**The value of a new struct has to satisfy the constraint of the struct**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct Box<T Show> {
    v T
}

struct A {}

fun f(a A) void {
    _ = Box(a)
}
```

```error
test.met:12:9: type test.A does not satisfy shape Show: missing method show
    fun f(a A) void {
        _ = Box(a)
            ^^^
    }
```

**The value of a new union has to satisfy the constraint of the union**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct A {}

union Maybe<T Show> = T | Int

fun f() void {
    _ = Maybe(A())
}
```

```error
test.met:10:9: type test.A does not satisfy shape Show: missing method show
    fun f() void {
        _ = Maybe(A())
            ^^^^^
    }
```

**A built-in function of a raw pointer satisfies a shape**

```metall
use std.ffi

shape Nullable {
    pub fun Nullable.is_null(n Nullable) Bool
}

fun f<T Nullable>(x T) Bool {
    x.is_null()
}

fun g(p ffi.Ptr<Int>) Bool {
    f(p)
}
```

```core
fun test.f<T test.Nullable>(x T) Bool {
    T.is_null(x)
}

fun test.g(p Ptr<Int>) Bool {
    test.f.<Ptr<Int>>(p)
}
```

**An unsafe built-in function does not satisfy a shape that asks for a safe one**

```metall
use std.ffi

shape Readable {
    pub fun Readable.read(r Readable) Int
}

fun f<T Readable>(x T) Int {
    x.read()
}

fun g(p ffi.Ptr<Int>) Int {
    f(p)
}
```

```error
test.met:12:5: type Ptr<Int> does not satisfy shape Readable: method read has signature unsafe fun(Ptr<Int>) Int, expected fun(Ptr<Int>) Int
    fun g(p ffi.Ptr<Int>) Int {
        f(p)
        ^^^^
    }
```

**A built-in function that does not fit a shape is shown with the type of the raw pointer**

```metall
use std.ffi

shape Nullable {
    pub fun Nullable.is_null(n &Nullable) Bool
}

fun f<T Nullable>(x T) void {}

fun g(p ffi.Ptr<Int>) void {
    f(p)
}
```

```error
test.met:10:5: type Ptr<Int> does not satisfy shape Nullable: method is_null has signature fun(Ptr<Int>) Bool, expected fun(&Ptr<Int>) Bool
    fun g(p ffi.Ptr<Int>) void {
        f(p)
        ^^^^
    }
```

**A shape as the type of a parameter is an error**

```metall
shape Show {
    fun Show.show(s &Show) Int
}

struct A {
    s Show
}
```

```error
test.met:6:7: Show is a shape, so it constrains a type parameter (`<T Show>`) rather than typing a value
    struct A {
        s Show
          ^^^^
    }
```

**A constraint that is no shape is an error**

```metall
struct A {}
fun f<T A>(t &T) void {
}
```

```error
test.met:2:9: constraint must be a shape
    struct A {}
    fun f<T A>(t &T) void {
            ^
    }
```

**Type arguments for a shape without type parameters are an error**

```metall
shape Show {
    fun Show.show(s &Show) Int
}
fun f<T Show<Int>>(t &T) void {
}
```

```error
test.met:4:9: Show does not take type arguments
    }
    fun f<T Show<Int>>(t &T) void {
            ^^^^^^^^^
    }
```

**Two functions with the same name in one shape are an error**

```metall
shape Show {
    fun Show.show(s &Show) Int
    fun Show.show(s Show) Int
}
```

```error
test.met:3:9: symbol already defined: Show.show
        fun Show.show(s &Show) Int
        fun Show.show(s Show) Int
            ^^^^^^^^^
    }
```

**A type parameter of a function of a shape is an error**

```metall
shape Show {
    fun Show.show<U>(s &Show, u U) Int
}
```

```error
test.met:2:19: a shape's fun cannot declare type parameters
    shape Show {
        fun Show.show<U>(s &Show, u U) Int
                      ^
    }
```

**A function with the name of a shape in front is an error outside of the shape**

```metall
shape Named {
    fun Named.name(n Named) Str
}

fun Named.twice<N Named>(n N) void {
}
```

```error
test.met:5:5: cannot declare Named.twice outside of the shape Named
    
    fun Named.twice<N Named>(n N) void {
        ^^^^^^^^^^^
    }
```

## Associated types

`<S Source>` is short for `<S Source<S.Item>, S.Item>`. The checker adds the type parameter `S.Item`, and behind it
nothing knows that no one has written it.

**A constraint that leaves out the type arguments of its shape adds them as type parameters**

```metall
shape Source<Item> {
    fun Source.get(s Source) Item
}

struct A {}

fun A.get(a A) Int {
    1
}

fun f<S Source>(s S) S.Item {
    s.get()
}

fun g(a A) Int {
    f(a)
}
```

```core
fun test.A.get(a test.A) Int {
    1
}

fun test.f<S test.Source<S.Item>, S.Item>(s S) S.Item {
    S.get(s)
}

fun test.g(a test.A) Int {
    test.f.<test.A, Int>(a)
}
```

**An instance has the types that the associated types stand for**

```metall mono
shape Source<Item> {
    fun Source.get(s Source) Item
}

struct A {}

fun A.get(a A) Int {
    1
}

fun f<S Source>(s S) S.Item {
    s.get()
}

fun g(a A) Int {
    f(a)
}
```

```core
fun test.A.get(a test.A) Int {
    1
}

fun test.g(a test.A) Int {
    test.f<test.A>(a)
}

fun test.f<test.A>(s test.A) Int {
    test.A.get(s)
}
```

**A field can have an associated type, and a method can return it**

```metall
shape Source<Item> {
    fun Source.get(s Source) Item
}

struct Peek<S Source> {
    peeked S.Item
}

fun Peek.get(p Peek) S.Item {
    p.peeked
}

struct A {}

fun A.get(a A) Int {
    1
}

fun f(p Peek<A>) Int {
    p.get()
}
```

```core
fun test.Peek.get<S test.Source<S.Item>, S.Item>(p test.Peek<S>) S.Item {
    p.peeked
}

fun test.A.get(a test.A) Int {
    1
}

fun test.f(p test.Peek<test.A>) Int {
    test.Peek.get.<test.A, Int>(p)
}
```

**A field of an associated type has its type in each instance of the struct**

```metall mono
shape Source<Item> {
    fun Source.get(s Source) Item
}

struct Peek<S Source> {
    peeked S.Item
}

fun Peek.get(p Peek) S.Item {
    p.peeked
}

struct A {}

fun A.get(a A) Int {
    1
}

fun f(p Peek<A>) Int {
    p.get()
}
```

```core
fun test.A.get(a test.A) Int {
    1
}

fun test.f(p test.Peek<test.A>) Int {
    test.Peek.get<test.A>(p)
}

fun test.Peek.get<test.A>(p test.Peek<test.A>) Int {
    p.peeked
}
```

**The associated type of an associated type is one more type parameter**

```metall
shape Cell<Value> {
    fun Cell.get(c Cell) Value
}

shape Holder<Inner Cell> {
    fun Holder.inner(h Holder) Inner
}

struct C {}

fun C.get(c C) Int {
    1
}

struct H {}

fun H.inner(h H) C {
    C()
}

fun f<H Holder>(h H) H.Inner.Value {
    h.inner().get()
}

fun g(h H) Int {
    f(h)
}
```

```core
fun test.C.get(c test.C) Int {
    1
}

fun test.H.inner(h test.H) test.C {
    test.C()
}

fun test.f<H test.Holder<H.Inner>, H.Inner test.Cell<H.Inner.Value>, H.Inner.Value>(h H) H.Inner.Value {
    H.Inner.get(H.inner(h))
}

fun test.g(h test.H) Int {
    test.f.<test.H, test.C, Int>(h)
}
```

**An instance finds the associated type of an associated type**

```metall mono
shape Cell<Value> {
    fun Cell.get(c Cell) Value
}

shape Holder<Inner Cell> {
    fun Holder.inner(h Holder) Inner
}

struct C {}

fun C.get(c C) Int {
    1
}

struct H {}

fun H.inner(h H) C {
    C()
}

fun f<H Holder>(h H) H.Inner.Value {
    h.inner().get()
}

fun g(h H) Int {
    f(h)
}
```

```core
fun test.C.get(c test.C) Int {
    1
}

fun test.H.inner(h test.H) test.C {
    test.C()
}

fun test.g(h test.H) Int {
    test.f<test.H>(h)
}

fun test.f<test.H>(h test.H) Int {
    test.C.get(test.H.inner(h))
}
```

**An associated type can be a variant of a union, and an own union works like `?T`**

```metall
union Maybe<T> = T | Nothing

struct Nothing {}

shape Source<Item> {
    fun Source.next(s Source) Maybe<Item>
}

struct A {}

fun A.next(a A) Maybe<Int> {
    1
}

fun f<S Source>(s S) Maybe<S.Item> {
    s.next()
}

fun g(a A) Maybe<Int> {
    f(a)
}
```

```core
fun test.A.next(a test.A) test.Maybe<Int> {
    test.Maybe<Int>(1)
}

fun test.f<S test.Source<S.Item>, S.Item>(s S) test.Maybe<S.Item> {
    S.next(s)
}

fun test.g(a test.A) test.Maybe<Int> {
    test.f.<test.A, Int>(a)
}
```

**`==` on two values of an `E Enum` calls the `eq` that the shape `Enum` asks for**

```metall
fun f<E Enum>(a E, b E) Bool {
    a == b
}
```

```core
fun test.f<E Enum<E.Item>, E.Item>(a E, b E) Bool {
    E.eq(a, b)
}
```

**The compiler writes the functions of the shape `Enum` for an enum that satisfies it**

```metall mono
enum Color U8 = red | green

fun f<E Enum>(a E, b E) Bool {
    a == b
}

fun g(c Color) Bool {
    f(c, Color.red)
}
```

```core
static test.Color.enum_variants@2 [2]test.Color = [test.Color.red, test.Color.green]

fun test.g(c test.Color) Bool {
    test.f<test.Color>(c, test.Color.red)
}

fun test.Color.enum_variants() []test.Color {
    test.Color.enum_variants@2[..]
}

fun test.Color.enum_from_tag(tag U8) Option<test.Color> {
    if tag == 0 then return Option<test.Color>(test.Color.red) else void
    if tag == 1 then return Option<test.Color>(test.Color.green) else void
    Option<test.Color>(None())
}

fun test.Color.enum_eq(e test.Color, other test.Color) Bool {
    e == other
}

fun test.f<test.Color>(a test.Color, b test.Color) Bool {
    test.Color.enum_eq(a, b)
}
```

**The constraint gives a type argument before a number does**

The 200 has no type of its own, so it becomes a `U8` like the type argument `A`.

```metall
shape Source<Item> {
    fun Source.get(s Source) Item
}

struct Bytes {}

fun Bytes.get(b Bytes) U8 {
    1
}

fun push<A, S Source<A>>(s S, x A) A {
    x
}

fun f(b Bytes) U8 {
    push(b, 200)
}
```

```core
fun test.Bytes.get(b test.Bytes) U8 {
    1
}

fun test.push<A, S test.Source<A>>(s S, x A) A {
    x
}

fun test.f(b test.Bytes) U8 {
    test.push.<U8, test.Bytes>(b, 200)
}
```

**The constraint gives a type argument before the place does, and it is an error if they differ**

```metall
shape Source<Item> {
    fun Source.get(s Source) Item
}

struct Bytes {}

fun Bytes.get(b Bytes) U8 {
    1
}

fun first<A, S Source<A>>(s S) A {
    s.get()
}

fun f(b Bytes) Int {
    first(b)
}
```

```error
test.met:16:5: type mismatch: expected Int, got U8
    fun f(b Bytes) Int {
        first(b)
        ^^^^^^^^
    }
```

**The constraint gives the type of an empty slice**

```metall
shape Source<Item> {
    fun Source.get(s Source) Item
}

struct Bytes {}

fun Bytes.get(b Bytes) U8 {
    1
}

fun collect<A, S Source<A>>(s S, into []A) Int {
    into.len
}

fun f(b Bytes) Int {
    collect(b, [])
}
```

```core
fun test.Bytes.get(b test.Bytes) U8 {
    1
}

fun test.collect<A, S test.Source<A>>(s S, into []A) Int {
    into.len
}

fun test.f(b test.Bytes) Int {
    test.collect.<U8, test.Bytes>(b, [])
}
```

**A constraint counts for a type parameter that only the place gives**

```metall
shape Source<Item> {
    fun Source.new() Source
    fun Source.get(s Source) Item
}

struct Bytes {}

fun Bytes.new() Bytes {
    Bytes()
}

fun Bytes.get(b Bytes) U8 {
    1
}

fun build<A, S Source<A>>() S {
    S.new()
}

fun f() Bytes {
    build()
}
```

```core
fun test.Bytes.new() test.Bytes {
    test.Bytes()
}

fun test.Bytes.get(b test.Bytes) U8 {
    1
}

fun test.build<A, S test.Source<A>>() S {
    S.new()
}

fun test.f() test.Bytes {
    test.build.<U8, test.Bytes>()
}
```

**A constraint with some of the type arguments of its shape is an error**

```metall
shape Entry<K, V> {
    fun Entry.key(e Entry) K
    fun Entry.value(e Entry) V
}

fun f<E Entry<Str>>(e E) void {}
```

```error
test.met:6:9: type argument count mismatch: expected 2, got 1
    
    fun f<E Entry<Str>>(e E) void {}
            ^^^^^^^^^^
    
```

**A union that lists two associated types is an error in an instance where both are the same type**

```metall
shape Source<Item> {
    fun Source.get(s Source) Item
}

union Either<S Source, R Source> = S.Item | R.Item

struct A {}

fun A.get(a A) Int {
    1
}

fun f(e Either<A, A>) void {}
```

```error
test.met:13:9: duplicate union variant: Int in Either<A, A>
    
    fun f(e Either<A, A>) void {}
            ^^^^^^^^^^^^
    
```

**An associated type cannot be an arena**

```metall
shape Has<Item> {
    fun Has.get(h Has) Item
}

struct Holder {
    @a Arena
}

fun Holder.get(h Holder) Arena {
    h.@a
}

fun take<H Has>(h H) void {}

fun f(h Holder) void {
    take(h)
}
```

```error
test.met:16:5: an arena cannot be a type argument
    fun f(h Holder) void {
        take(h)
        ^^^^^^^
    }
```

## Structs

**A struct can hold a slice of itself**

```metall
struct Node {
    children []Node
}
```

```error
```

**Two fields with the same name are an error**

```metall
struct Point {
    x Int
    x Str
}
```

```error
test.met:3:5: duplicate field: x
        x Int
        x Str
        ^^^^^
    }
```

**An `unsafe` struct without `sync` is an error**

```metall
unsafe struct Point {}
```

```error
test.met:1:8: `unsafe` on a struct only accompanies `sync`: write `unsafe sync struct`
    unsafe struct Point {}
           ^^^^^^^^^^^^^^^
```

**Values of a struct in another order are evaluated as written, and end up in the order of the fields**

```metall
struct Point {
    x Int
    y Int
}

fun f(a Int, b Int) Point {
    Point(y = a + 1, x = b)
}
```

```core
fun test.f(a Int, b Int) test.Point {
    steps {
        let y Int = a + 1
        let x Int = b
        test.Point(x = x, y = y)
    }
}
```

**An assignment to a field of a field changes the local that holds both**

```metall
struct Point {
    x Int
}

struct Circle {
    center Point
}

fun f() void {
    mut c = Circle(Point(1))
    c.center.x = 2
}
```

```core
fun test.f() void {
    mut c test.Circle = test.Circle(center = test.Point(x = 1))
    c.center.x = 2
}
```

**A `+=` on a field borrows only the field**

```metall
struct Point {
    x Int
}

fun f(p Point) void {
    mut q = p
    q.x += 1
}
```

```core
fun test.f(p test.Point) void {
    mut q test.Point = p
    steps {
        let place &mut Int = &mut q.x
        place.* = place.* + 1
    }
}
```

**An assignment to a field of a value that is stored nowhere is an error**

```metall
struct Point {
    x Int
}

fun f() void {
    Point(1).x = 2
}
```

```error
test.met:6:5: cannot assign to this expression
    fun f() void {
        Point(1).x = 2
        ^^^^^^^^^^
    }
```

**A name that is no field in a new struct is an error**

```metall
struct Point {
    x Int
}

fun f() void {
    let p = Point(y = 1)
}
```

```error
test.met:6:23: unknown field: y
    fun f() void {
        let p = Point(y = 1)
                          ^
    }
```

**Two values for the same field are an error**

```metall
struct Point {
    x Int
    y Int
}

fun f() void {
    let p = Point(1, x = 2)
}
```

```error
test.met:7:26: field x given twice
    fun f() void {
        let p = Point(1, x = 2)
                             ^
    }
```

## Methods

**A method can be called above its declaration, and declared above its type**

```metall
fun f() void {
    Point.reset()
}

fun Point.reset() void {}

struct Point {}
```

```error
```

**Two methods with the same name are an error**

```metall
struct Point {}

fun Point.reset() void {}

fun Point.reset() void {}
```

```error
test.met:5:5: symbol already defined: test.Point.reset
    
    fun Point.reset() void {}
        ^^^^^^^^^^^
```

**A method of a type that does not exist is an error**

```metall
fun Point.reset() void {}
```

```error
test.met:1:5: method receiver type not found: Point
    fun Point.reset() void {}
        ^^^^^^^^^^^
```

**A call of a method that does not exist is an error**

```metall
struct Point {}

fun f() void {
    Point.reset()
}
```

```error
test.met:4:5: unknown member: Point.reset
    fun f() void {
        Point.reset()
        ^^^^^^^^^^^
    }
```

**A misspelled method of `Int` is an error**

```metall
fun parse(text []U8) !Int {
    Int.from_asci_str(text)
}
```

```error
test.met:2:5: unknown member: Int.from_asci_str
    fun parse(text []U8) !Int {
        Int.from_asci_str(text)
        ^^^^^^^^^^^^^^^^^
    }
```

**The value in front of a method is its first argument**

```metall
fun f(a Int) I128 {
    a.to_i128()
}
```

```core
fun test.f(a Int) I128 {
    Int.to_i128(a)
}
```

**A minus in front of a method call applies to the result**

```metall
fun f() I128 {
    -5.to_i128()
}
```

```core
fun test.f() I128 {
    0 - Int.to_i128(5)
}
```

**A method call with too many arguments does not count the value in front of it**

```metall
fun f() I128 {
    5.to_i128(6)
}
```

```error
test.met:2:5: expected at most 0 arguments, got 1
    fun f() I128 {
        5.to_i128(6)
        ^^^^^^^^^^^^
    }
```

**The value in front of a method is evaluated before the arguments**

```metall
struct Point {
    x Int
}

fun Point.add(p Point, a Int, b Int) Int {
    p.add(b = a + 1, a = b)
}
```

```core
fun test.Point.add(p#0 test.Point, a#1 Int, b#2 Int) Int {
    steps {
        let p#3 test.Point = p#0
        let b#4 Int = a#1 + 1
        let a#5 Int = b#2
        test.Point.add(p#3, a#5, b#4)
    }
}
```

**A call of a method without parameters on a value is an error**

```metall
struct Point { x Int }
fun Point.origin() Int { 0 }
fun f(p Point) Int {
    p.origin()
}
```

```error
test.met:4:5: origin takes no self parameter
    fun f(p Point) Int {
        p.origin()
        ^^^^^^^^^^
    }
```

**A named argument for the first parameter of a method called on a value is an error**

```metall
fun f() I128 {
    5.to_i128(self = 6)
}
```

```error
test.met:2:22: parameter self given twice
    fun f() I128 {
        5.to_i128(self = 6)
                         ^
    }
```

**A value in front of a method whose first parameter has another type is an error**

```metall
struct Point { x Int }
fun Point.scale(factor Int) Int { factor }
fun f(p Point) Int {
    p.scale()
}
```

```error
test.met:4:5: type mismatch: expected Int, got Point
    fun f(p Point) Int {
        p.scale()
        ^
    }
```

## Enums

**A constant can be a variant, and `==` compares two of them**

```metall
enum Color U8 = red | blue

let Color.best = Color.blue
let is_red = Color.best == Color.red
```

```core
static test.Color.best test.Color = test.Color.blue
static test.is_red Bool = false
```

**A method can be called on a variant**

```metall
enum Color U8 = red | blue

fun Color.is_red(c Color) Bool {
    c == Color.red
}

fun f() Bool {
    Color.blue.is_red()
}
```

```core
fun test.Color.is_red(c test.Color) Bool {
    c == test.Color.red
}

fun test.f() Bool {
    test.Color.is_red(test.Color.blue)
}
```

**Every enum has the functions `variants` and `from_tag`**

`Color` declares neither of them. The compiler writes both for every enum.

```metall
enum Color U8 = red | green

fun count() Int {
    Color.variants().len
}

fun find() ?Color {
    Color.from_tag(1)
}
```

```core
static test.Color.enum_variants@2 [2]test.Color = [test.Color.red, test.Color.green]

fun test.count() Int {
    test.Color.enum_variants().len
}

fun test.find() Option<test.Color> {
    test.Color.enum_from_tag(1)
}

fun test.Color.enum_variants() []test.Color {
    test.Color.enum_variants@2[..]
}

fun test.Color.enum_from_tag(tag U8) Option<test.Color> {
    if tag == 0 then return Option<test.Color>(test.Color.red) else void
    if tag == 1 then return Option<test.Color>(test.Color.green) else void
    Option<test.Color>(None())
}
```

**The data of a variant is a static, and only the statics that the program reads exist**

```metall
enum Color(rgb Int) U8 = red(10) | green(20)

fun f() Int {
    Color.green.rgb
}
```

```core
static test.Color.green.enum_data test.Color.EnumData = test.Color.EnumData(debug_name = "green", tag = 1, rgb = 20)

fun test.f() Int {
    test.Color.green.enum_data.rgb
}
```

**The data of a value comes from a function that finds the static of its variant**

```metall
enum Color(rgb Int) U8 = red(10) | green(20)

fun f(c Color) Int {
    c.rgb
}
```

```core
static test.Color.red.enum_data test.Color.EnumData = test.Color.EnumData(debug_name = "red", tag = 0, rgb = 10)
static test.Color.green.enum_data test.Color.EnumData = test.Color.EnumData(debug_name = "green", tag = 1, rgb = 20)

fun test.f(c test.Color) Int {
    test.Color.enum_data(c).*.rgb
}

fun test.Color.enum_data(value test.Color) &test.Color.EnumData {
    match value {
        case test.Color.red: &test.Color.red.enum_data
        case test.Color.green: &test.Color.green.enum_data
    }
}
```

**The data of a variant can use a constant and the data of a variant in front of it**

```metall
let base = 5

enum Color(rgb Int) U8 = red(base * 2) | green(Color.red.rgb + 1)

let green = Color.green.rgb
```

```core
static test.base Int = 5
static test.Color.red.enum_data test.Color.EnumData = test.Color.EnumData(debug_name = "red", tag = 0, rgb = 10)
static test.Color.green.enum_data test.Color.EnumData = test.Color.EnumData(debug_name = "green", tag = 1, rgb = 11)
static test.green Int = 11
```

**A constant that reads the data of a later enum is an error**

```metall
let red = Color.red.rgb

enum Color(rgb Int) U8 = red(10)
```

```error
test.met:1:11: unknown identifier: Color.red.rgb
    let red = Color.red.rgb
              ^^^^^^^^^^^^^
    
```

**An assignment to the data of an enum is an error**

```metall
enum Color(rgb Int) U8 = red(10)

fun f() void {
    mut c = Color.red
    c.rgb = 1
}
```

```error
test.met:5:5: cannot assign to field of immutable value
        mut c = Color.red
        c.rgb = 1
        ^^^^^
    }
```

**A `&mut` to the data of an enum is an error**

```metall
enum Color(rgb Int) U8 = red(10)

fun f() void {
    mut c = Color.red
    let rgb = &mut c.rgb
}
```

```error
test.met:5:20: cannot take mutable reference to immutable value
        mut c = Color.red
        let rgb = &mut c.rgb
                       ^^^^^
    }
```

**A variant with data for a field that the enum does not have is an error**

```metall
enum Color(rgb Int) U8 = red(size = 10)
```

```error
test.met:1:37: unknown associated field: size
    enum Color(rgb Int) U8 = red(size = 10)
                                        ^^
```

**A variant that gives the data of a field twice is an error**

```metall
enum Color(rgb Int) U8 = red(10, rgb = 20)
```

```error
test.met:1:40: associated field rgb given twice
    enum Color(rgb Int) U8 = red(10, rgb = 20)
                                           ^^
```

**An unknown name in the data of a variant is reported before a value with the wrong type**

```metall
enum Failure(text Str, code Int) U8 = lost(5, nope)
```

```error
test.met:1:47: unknown identifier: nope
    enum Failure(text Str, code Int) U8 = lost(5, nope)
                                                  ^^^^
```

**A number that is no rune is an error if the enum is stored as a `Rune`**

```metall
enum Sign Rune = a = 97 | half = 0xD800
```

```error
test.met:1:34: tag 55296 does not fit backing type Rune
    enum Sign Rune = a = 97 | half = 0xD800
                                     ^^^^^^
```

**More variants than the integer type has numbers are an error**

The largest I8 is 127, so this enum has one variant too many.

```metall
enum Many I8 =
    a0 | a1 | a2 | a3 | a4 | a5 | a6 | a7 | a8 | a9 | b0 | b1 | b2 | b3 | b4 | b5 | b6 | b7 | b8 | b9 |
    c0 | c1 | c2 | c3 | c4 | c5 | c6 | c7 | c8 | c9 | d0 | d1 | d2 | d3 | d4 | d5 | d6 | d7 | d8 | d9 |
    e0 | e1 | e2 | e3 | e4 | e5 | e6 | e7 | e8 | e9 | f0 | f1 | f2 | f3 | f4 | f5 | f6 | f7 | f8 | f9 |
    g0 | g1 | g2 | g3 | g4 | g5 | g6 | g7 | g8 | g9 | h0 | h1 | h2 | h3 | h4 | h5 | h6 | h7 | h8 | h9 |
    i0 | i1 | i2 | i3 | i4 | i5 | i6 | i7 | i8 | i9 | j0 | j1 | j2 | j3 | j4 | j5 | j6 | j7 | j8 | j9 |
    k0 | k1 | k2 | k3 | k4 | k5 | k6 | k7 | k8 | k9 | l0 | l1 | l2 | l3 | l4 | l5 | l6 | l7 | l8 | l9 |
    m0 | m1 | m2 | m3 | m4 | m5 | m6 | m7 | m8
```

```error
test.met:1:1: enum Many has 129 variants, exceeding backing type I8
    enum Many I8 =
    ^
        a0 | a1 | a2 | a3 | a4 | a5 | a6 | a7 | a8 | a9 | b0 | b1 | b2 | b3 | b4 | b5 | b6 | b7 | b8 | b9 |
        c0 | c1 | c2 | c3 | c4 | c5 | c6 | c7 | c8 | c9 | d0 | d1 | d2 | d3 | d4 | d5 | d6 | d7 | d8 | d9 |
        e0 | e1 | e2 | e3 | e4 | e5 | e6 | e7 | e8 | e9 | f0 | f1 | f2 | f3 | f4 | f5 | f6 | f7 | f8 | f9 |
        g0 | g1 | g2 | g3 | g4 | g5 | g6 | g7 | g8 | g9 | h0 | h1 | h2 | h3 | h4 | h5 | h6 | h7 | h8 | h9 |
        i0 | i1 | i2 | i3 | i4 | i5 | i6 | i7 | i8 | i9 | j0 | j1 | j2 | j3 | j4 | j5 | j6 | j7 | j8 | j9 |
        k0 | k1 | k2 | k3 | k4 | k5 | k6 | k7 | k8 | k9 | l0 | l1 | l2 | l3 | l4 | l5 | l6 | l7 | l8 | l9 |
        m0 | m1 | m2 | m3 | m4 | m5 | m6 | m7 | m8
                                                 ^
```

**Subsets with more variants together than the integer type has numbers are an error**

A `U8` has 256 numbers. The first subset has 130 variants and the second one has 127.

```metall
enum App U8

enum First App =
    a0 | a1 | a2 | a3 | a4 | a5 | a6 | a7 | a8 | a9 | b0 | b1 | b2 | b3 | b4 | b5 | b6 | b7 | b8 | b9 |
    c0 | c1 | c2 | c3 | c4 | c5 | c6 | c7 | c8 | c9 | d0 | d1 | d2 | d3 | d4 | d5 | d6 | d7 | d8 | d9 |
    e0 | e1 | e2 | e3 | e4 | e5 | e6 | e7 | e8 | e9 | f0 | f1 | f2 | f3 | f4 | f5 | f6 | f7 | f8 | f9 |
    g0 | g1 | g2 | g3 | g4 | g5 | g6 | g7 | g8 | g9 | h0 | h1 | h2 | h3 | h4 | h5 | h6 | h7 | h8 | h9 |
    i0 | i1 | i2 | i3 | i4 | i5 | i6 | i7 | i8 | i9 | j0 | j1 | j2 | j3 | j4 | j5 | j6 | j7 | j8 | j9 |
    k0 | k1 | k2 | k3 | k4 | k5 | k6 | k7 | k8 | k9 | l0 | l1 | l2 | l3 | l4 | l5 | l6 | l7 | l8 | l9 |
    m0 | m1 | m2 | m3 | m4 | m5 | m6 | m7 | m8 | m9

enum Second App =
    a0 | a1 | a2 | a3 | a4 | a5 | a6 | a7 | a8 | a9 | b0 | b1 | b2 | b3 | b4 | b5 | b6 | b7 | b8 | b9 |
    c0 | c1 | c2 | c3 | c4 | c5 | c6 | c7 | c8 | c9 | d0 | d1 | d2 | d3 | d4 | d5 | d6 | d7 | d8 | d9 |
    e0 | e1 | e2 | e3 | e4 | e5 | e6 | e7 | e8 | e9 | f0 | f1 | f2 | f3 | f4 | f5 | f6 | f7 | f8 | f9 |
    g0 | g1 | g2 | g3 | g4 | g5 | g6 | g7 | g8 | g9 | h0 | h1 | h2 | h3 | h4 | h5 | h6 | h7 | h8 | h9 |
    i0 | i1 | i2 | i3 | i4 | i5 | i6 | i7 | i8 | i9 | j0 | j1 | j2 | j3 | j4 | j5 | j6 | j7 | j8 | j9 |
    k0 | k1 | k2 | k3 | k4 | k5 | k6 | k7 | k8 | k9 | l0 | l1 | l2 | l3 | l4 | l5 | l6 | l7 | l8 | l9 |
    m0 | m1 | m2 | m3 | m4 | m5 | m6
```

```error
test.met:1:1: open enum App has 257 variants across all subsets, exceeding backing type U8
    enum App U8
    ^^^^^^^^^^^
    
```

**A method with the name of a variant is an error**

```metall
enum Color U8 = red | blue

fun Color.red() void {}
```

```error
test.met:3:5: symbol already defined: test.Color.red
    
    fun Color.red() void {}
        ^^^^^^^^^
```

**A method called `tag` is an error, because every value of an enum has a `tag`**

```metall
enum Color U8 = red | blue

fun Color.tag(c Color) Int {
    1
}
```

```error
test.met:3:5: method name conflicts with field: test.Color.tag
    
    fun Color.tag(c Color) Int {
        ^^^^^^^^^
        1
```

**A function called `variants` is an error, because every enum has a `variants`**

`Color.variants()` returns all colors already. With a second one, nobody could say which of the two a call means.

```metall
enum Color U8 = red | green

fun Color.variants() Int {
    7
}
```

```error
test.met:3:5: cannot declare `variants` on `Color`: every enum has a `variants`
    
    fun Color.variants() Int {
        ^^^^^^^^^^^^^^
        7
```

**A variant called `variants` is an error, because every enum has a `variants`**

`Part.variants` would be a variant of `Part`, and `Part.variants()` returns all of them.

```metall
enum Part U8 = variants | constants
```

```error
test.met:1:16: variants is a reserved enum member name
    enum Part U8 = variants | constants
                   ^^^^^^^^
```

**A data field called `variants` is an error, because every enum has a `variants`**

A field and a function of one type cannot have the same name, and `Shape.variants()` returns all shapes.

```metall
enum Shape(variants Int) U8 = round(3) | square(4)
```

```error
test.met:1:12: variants is a reserved associated-data field name
    enum Shape(variants Int) U8 = round(3) | square(4)
               ^^^^^^^^^^^^
```

**A `&mut` to a variant is an error**

```metall
enum Color U8 = red | blue

fun f() void {
    let c = &mut Color.red
}
```

```error
test.met:4:18: cannot take mutable reference to immutable value
    fun f() void {
        let c = &mut Color.red
                     ^^^^^^^^^
    }
```

**A variant without a value for an optional field has `None()` there**

```metall
enum Color(rgb Int, note ?Str) U8 = red(1) | blue(2, "deep")

let note = Color.red.note
```

```core
static test.Color.red.enum_data test.Color.EnumData = test.Color.EnumData(debug_name = "red", tag = 0, rgb = 1, note = Option<Str>(None()))
static test.note Option<Str> = Option<Str>(None())
```

## Open enums and subsets

**The subsets of an open enum share its numbers, in the order of their names**

```metall
enum AppErr U32
enum NetErr AppErr = timeout | closed
enum IOErr AppErr = broken

let broken = IOErr.broken.tag
let timeout = NetErr.timeout.tag
let closed = NetErr.closed.tag
```

```core
static test.IOErr.broken.enum_data test.AppErr.EnumData = test.AppErr.EnumData(debug_name = "test.IOErr.broken", tag = 0)
static test.broken U32 = 0
static test.NetErr.timeout.enum_data test.AppErr.EnumData = test.AppErr.EnumData(debug_name = "test.NetErr.timeout", tag = 1)
static test.timeout U32 = 1
static test.NetErr.closed.enum_data test.AppErr.EnumData = test.AppErr.EnumData(debug_name = "test.NetErr.closed", tag = 2)
static test.closed U32 = 2
```

**A subset in a function body gets the numbers behind all subsets of the module**

```metall
enum AppErr U32
enum NetErr AppErr = timeout

fun f() U32 {
    enum IOErr AppErr = broken
    IOErr.broken.tag
}
```

```core
static test.f.IOErr.broken.enum_data test.AppErr.EnumData = test.AppErr.EnumData(debug_name = "test.IOErr.broken", tag = 1)

fun test.f() U32 {
    test.f.IOErr.broken.enum_data.tag
}
```

**The name of a variant of a subset has its module in front, as a `use` line writes it**

```metall
use net.tcp

let name = tcp.NetErr.closed.debug_name
```

```module.net.tcp
pub enum AppErr U32
pub enum NetErr AppErr = closed
```

```core
static net$tcp.NetErr.closed.enum_data net$tcp.AppErr.EnumData = net$tcp.AppErr.EnumData(debug_name = "net.tcp.NetErr.closed", tag = 0)
static test.name Str = "net.tcp.NetErr.closed"
```

**The name of a variant of a subset in the prelude has no module in front**

```metall fullprelude
let name = NumConvErr.out_of_range.debug_name
```

```core
static test.name Str = "NumConvErr.out_of_range"
```

**A type argument behind the name of the open enum that a subset extends is an error**

```metall
enum AppErr U32
enum IOErr AppErr<Int> = broken
```

```error
test.met:2:12: AppErr does not take type arguments
    enum AppErr U32
    enum IOErr AppErr<Int> = broken
               ^^^^^^^^^^^
    
```

**A variant of a subset behind the name of the open enum is an error**

```metall
enum AppErr U32
enum IOErr AppErr = broken

let broken = AppErr.broken
```

```error
test.met:4:14: unknown member: AppErr.broken
    
    let broken = AppErr.broken
                 ^^^^^^^^^^^^^
    
```

**`==` compares variants of two subsets**

```metall
enum AppErr U32
enum IOErr AppErr = broken
enum NetErr AppErr = timeout

let is_same = IOErr.broken == NetErr.timeout
```

```core
static test.is_same Bool = false
```

**Two subsets of one enum are that enum together, as the sides of an `if` and as elements of an array**

```metall
enum AppErr U32
enum IOErr AppErr = broken
enum NetErr AppErr = timeout

fun f(a Bool) void {
    let b = if a { IOErr.broken } else { NetErr.timeout }
    let c = [IOErr.broken, NetErr.timeout]
}
```

```core
static test.f.c [2]test.AppErr = [test.IOErr.broken, test.NetErr.timeout]

fun test.f(a Bool) void {
    let b test.AppErr = if a {
        test.IOErr.broken
    } else {
        test.NetErr.timeout
    }
}
```

**A `&mut` to a subset is allowed where a `&` to the open enum is wanted**

```metall
enum AppErr U32
enum IOErr AppErr = broken

fun f(e &mut IOErr) &AppErr {
    e
}
```

```core
fun test.f(e &mut test.IOErr) &test.AppErr {
    e
}
```

**A `&mut` to a subset is an error where a `&mut` to the open enum is wanted**

The function could store a variant of another subset there.

```metall
enum AppErr U32
enum IOErr AppErr = broken

fun f(e &mut IOErr) &mut AppErr {
    e
}
```

```error
test.met:5:5: type mismatch: expected &mut AppErr, got &mut IOErr
    fun f(e &mut IOErr) &mut AppErr {
        e
        ^
    }
```

**A `[]mut` of a subset is allowed where a slice of the open enum is wanted**

```metall
enum AppErr U32
enum IOErr AppErr = broken

fun f(all []mut IOErr) []AppErr {
    all
}
```

```core
fun test.f(all []mut test.IOErr) []test.AppErr {
    all
}
```

**A subset has the methods of the open enum, but its own method wins**

```metall
enum AppErr U32
enum IOErr AppErr = broken

fun AppErr.code(e AppErr) Int {
    1
}

fun AppErr.text(e AppErr) Str {
    "app"
}

fun IOErr.text(e IOErr) Str {
    "io"
}

fun f(e IOErr) Str {
    _ = e.code()
    e.text()
}
```

```core
fun test.AppErr.code(e test.AppErr) Int {
    1
}

fun test.AppErr.text(e test.AppErr) Str {
    "app"
}

fun test.IOErr.text(e test.IOErr) Str {
    "io"
}

fun test.f(e test.IOErr) Str {
    _ = test.AppErr.code(e)
    test.IOErr.text(e)
}
```

**The function that finds the data of an open enum panics if no variant has the value**

```metall
enum AppErr U32
enum IOErr AppErr = broken

fun f(e AppErr) U32 {
    e.tag
}
```

```core
static test.IOErr.broken.enum_data test.AppErr.EnumData = test.AppErr.EnumData(debug_name = "test.IOErr.broken", tag = 0)

fun test.f(e test.AppErr) U32 {
    test.AppErr.enum_data(e).*.tag
}

fun test.AppErr.enum_data(value test.AppErr) &test.AppErr.EnumData {
    match value {
        case test.IOErr.broken: &test.IOErr.broken.enum_data
        else: panic("the value is no variant of its enum", "test.met:1:1")
    }
}
```

**A case with a subset takes all of its variants, and binds a value of the subset**

```metall
enum AppErr U32
enum IOErr AppErr = broken | closed

fun f(e AppErr) IOErr {
    match e {
        case IOErr io: io
        else: IOErr.broken
    }
}
```

```core
fun test.f(e test.AppErr) test.IOErr {
    match e {
        case test.IOErr.broken or test.IOErr.closed io: {
            io
        }
        else: {
            test.IOErr.broken
        }
    }
}
```

## `match`

**A case can name several variants, bind the value and have an `if`**

```metall
enum Color U8 = red | green | blue | black

fun f(c Color, b Bool) Color {
    match c {
        case Color.red x if b: x
        case Color.red or Color.green: Color.black
        else rest: rest
    }
}
```

```core
fun test.f(c test.Color, b Bool) test.Color {
    match c {
        case test.Color.red x if b: {
            x
        }
        case test.Color.red or test.Color.green: {
            test.Color.black
        }
        else rest: {
            rest
        }
    }
}
```

**A `match` on a reference binds references**

```metall
enum Color U8 = red | green | blue

fun f(c &mut Color) &Color {
    match c {
        case Color.red &mut x: x
        case Color.green &y: y
        else &rest: rest
    }
}
```

```core
fun test.f(c &mut test.Color) &test.Color {
    match c {
        case test.Color.red &mut x: {
            x
        }
        case test.Color.green &y: {
            y
        }
        else &rest: {
            rest
        }
    }
}
```

**A variant that an earlier case takes is left out of a later case for the whole subset**

```metall
enum AppErr U32

enum IOErr AppErr = broken | closed

fun f(e AppErr) Int {
    match e {
        case IOErr.broken: 1
        case IOErr: 2
        else: 3
    }
}
```

```core
fun test.f(e test.AppErr) Int {
    match e {
        case test.IOErr.broken: {
            1
        }
        case test.IOErr.closed: {
            2
        }
        else: {
            3
        }
    }
}
```

**A variant of an enum in two cases is an error**

```metall
enum Color U8 = red | blue

fun f(c Color) Int {
    match c {
        case Color.red: 1
        case Color.red or Color.blue: 2
    }
}
```

```error
test.met:6:14: duplicate match arm for variant Color.red
            case Color.red: 1
            case Color.red or Color.blue: 2
                 ^^^^^^^^^
        }
```

**A case with an `if` is an error if an earlier case takes its variant**

```metall
enum Color U8 = red | blue

fun f(c Color, b Bool) Int {
    match c {
        case Color.red: 1
        case Color.red if b: 2
        case Color.blue: 3
    }
}
```

```error
test.met:6:14: duplicate match arm for variant Color.red
            case Color.red: 1
            case Color.red if b: 2
                 ^^^^^^^^^
            case Color.blue: 3
```

**The name that a case binds does not exist in the next one**

```metall
enum Color U8 = red | blue

fun f(c Color) Color {
    match c {
        case Color.red x: x
        case Color.blue: x
    }
}
```

```error
test.met:6:26: unknown identifier: x
            case Color.red x: x
            case Color.blue: x
                             ^
        }
```

## Unions

**Every side of an `if` becomes the union that is wanted**

```metall
union Shape = Int | Str

fun f(b Bool) Shape {
    if b { 5 } else { "a" }
}
```

```core
fun test.f(b Bool) test.Shape {
    if b {
        test.Shape(5)
    } else {
        test.Shape("a")
    }
}
```

**A side of an `if` becomes the union that the other side has**

```metall
union Answer<T> = T | Str

fun f(c Bool, n Int, w Answer<Int>, o Option<Int>) void {
    let a = if c { n } else { w }
    let b = if c { o } else { n }
}
```

```core
fun test.f(c Bool, n Int, w test.Answer<Int>, o Option<Int>) void {
    let a test.Answer<Int> = if c then test.Answer<Int>({
        n
    }) else {
        w
    }
    let b Option<Int> = if c {
        o
    } else Option<Int>({
        n
    })
}
```

**A `case` of a `when` with a subject becomes the union that another one has**

```metall
union Answer<T> = T | Str

fun f(n Int, w Answer<Int>) void {
    let a = when n {
        case 1: n
        case 2: w
        else: n
    }
}
```

```core
fun test.f(n Int, w test.Answer<Int>) void {
    let a test.Answer<Int> = steps {
        let subject Int = n
        if subject == 1 then test.Answer<Int>({
            n
        }) else if subject == 2 {
            w
        } else test.Answer<Int>({
            n
        })
    }
}
```

**A `case` of a `match` becomes the union that another one has**

```metall
union Answer<T> = T | Str

fun f(n Int, w Answer<Int>) void {
    let a = match w {
        case Int: w
        case Str: n
    }
    let b = match w {
        case Int: n
        case Str: w
    }
}
```

```core
fun test.f(n Int, w test.Answer<Int>) void {
    let a test.Answer<Int> = match w {
        case Int: {
            w
        }
        case Str: test.Answer<Int>({
            n
        })
    }
    let b test.Answer<Int> = match w {
        case Int: test.Answer<Int>({
            n
        })
        case Str: {
            w
        }
    }
}
```

**Two cases of a `when` have nothing together but the union of a third one, which can be the first or the last**

```metall
union Answer<T> = T | Str

fun f(n Int, w Answer<Int>, o Option<Int>) void {
    let a = when n {
        case 1: "a"
        case 2: n
        else: w
    }
    let b = when {
        case n == 1: w
        case n == 2: "a"
        else: n
    }
    let c = when n {
        case 1: None()
        case 2: n
        else: o
    }
    let d = when {
        case n == 1: o
        case n == 2: None()
        else: n
    }
}
```

```error
```

**Two cases of a `match` have nothing together but the union of a third one, which can be the first or the last**

```metall
union Answer<T> = T | Str

enum Color U8 = red | green | blue

fun f(color Color, n Int, w Answer<Int>, o Option<Int>) void {
    let a = match color {
        case Color.red: "a"
        case Color.green: n
        case Color.blue: w
    }
    let b = match color {
        case Color.red: w
        case Color.green: "a"
        case Color.blue: n
    }
    let c = match color {
        case Color.red: None()
        case Color.green: n
        case Color.blue: o
    }
    let d = match color {
        case Color.red: o
        case Color.green: None()
        case Color.blue: n
    }
}
```

```error
```

**A body without a value becomes the `void` of a union**

```metall
union Blank = void | Int

fun f() Blank {
    let a = 1
}
```

```core
static test.f.a Int = 1

fun test.f() test.Blank {
    test.Blank({
    })
}
```

**A number that does not fit the only variant that is a number is an error**

```metall
union Byte = U8 | Str

let a Byte = 300
```

```error
test.met:3:14: literal 300 out of range for U8
    
    let a Byte = 300
                 ^^^
    
```

**A number is an `Int` if several variants are numbers, and this is an error without an `Int`**

```metall
union Small = U8 | U16

let a Small = 7
```

```error
test.met:3:15: type mismatch: expected Small, got Int
    
    let a Small = 7
                  ^
    
```

**A number is an `Int` if variants of two unions in the union are numbers, and this is an error without an `Int`**

```metall
union Small = U8 | U16
union Other = I32 | Str
union Outer = Small | Other

let a Outer = 7
```

```error
test.met:5:15: type mismatch: expected Outer, got Int
    
    let a Outer = 7
                  ^
    
```

**A value goes through a union in the union if no variant takes it**

```metall
union Inner = Int | Str
union Outer = Inner | Bool

let a Outer = 42
```

```core
static test.a test.Outer = test.Outer(test.Inner(42))
```

**A new union in a new union of the same kind is a variant of the outer one**

```metall
union Cell<T> = T | Str

let outer_none ??U8 = Option(None())
let inner_none ??U8 = Option(Option(None()))
let outer_str Cell<Cell<U8>> = Cell("a")
let inner_str Cell<Cell<U8>> = Cell(Cell("a"))
```

```core
static test.outer_none Option<Option<U8>> = Option<Option<U8>>(None())
static test.inner_none Option<Option<U8>> = Option<Option<U8>>(Option<U8>(None()))
static test.outer_str test.Cell<test.Cell<U8>> = test.Cell<test.Cell<U8>>("a")
static test.inner_str test.Cell<test.Cell<U8>> = test.Cell<test.Cell<U8>>(test.Cell<U8>("a"))
```

**A new union is an error in a new union of the same kind that has no such variant**

```metall
let a ?Int = Option(Option(5))
```

```error
test.met:1:21: type Option<Int> is not a variant of Option<Int>
    let a ?Int = Option(Option(5))
                        ^^^^^^^^^
```

**A value that two unions in the union take is an error**

```metall
union A = Int | Str
union B = Int | Bool
union C = A | B

let a C = 42
```

```error
test.met:5:11: cannot wrap Int in C: A and B both take it
    
    let a C = 42
              ^^
    
```

**A number that does not fit the variant of a union in the union is an error**

```metall
union Inner = U8 | Str
union Outer = Inner | Bool

let a Outer = 300
```

```error
test.met:4:15: literal 300 out of range for U8
    
    let a Outer = 300
                  ^^^
    
```

**A union of a value that never arrives is an error**

```metall
union Shape = Int | Str

fun f() Shape {
    Shape(panic("x"))
}
```

```error
test.met:4:11: type never is not a variant of Shape
    fun f() Shape {
        Shape(panic("x"))
              ^^^^^^^^^^
    }
```

**A write through a `&mut` that a case binds behind a `&` is an error**

```metall
union Target = &mut Int | Bool

fun f(t &Target) void {
    match t.* {
        case &mut Int n: n.* = 5
        case Bool: {}
    }
}
```

```error
test.met:5:26: cannot assign through dereference: expected mutable reference, got &Int
        match t.* {
            case &mut Int n: n.* = 5
                             ^^^
            case Bool: {}
```

**A write through a reference to a `&mut` that a case binds behind a `&` is an error**

```metall
union Target = &mut Int | Bool

fun f(t &Target) void {
    match t {
        case &mut Int &n: n.*.* = 5
        case Bool: {}
    }
}
```

```error
test.met:5:27: cannot assign through dereference: expected mutable reference, got &Int
        match t {
            case &mut Int &n: n.*.* = 5
                              ^^^^^
            case Bool: {}
```

**A case with a variant of an enum in the union becomes a case with an `if`**

```metall
enum Color U8 = red | green | blue

union Paint = Int | Color

fun f(p Paint) Int {
    match p {
        case Int: 1
        case Color.red: 2
        case Color: 3
    }
}
```

```core
fun test.f(p test.Paint) Int {
    match p {
        case Int: {
            1
        }
        case test.Color &value if match value {
            case test.Color.red: true
            else: false
        }: {
            2
        }
        case test.Color: {
            3
        }
    }
}
```

**A case with `or` can take a variant of the union and a variant of an enum in it**

The two cases take every value, so the `else` at the end never runs.

```metall
enum Color U8 = red | green

union Paint = Int | Color

fun f(p Paint) Int {
    match p {
        case Int or Color.red: 1
        case Color.green: 2
    }
}
```

```core
fun test.f(p test.Paint) Int {
    match p {
        case Int or test.Color &value#1 if match value#1 {
            case test.Color &value#2: match value#2 {
                case test.Color.red: true
                else: false
            }
            else: true
        }: {
            1
        }
        case test.Color: {
            2
        }
        else: panic("no case of a `match` takes the value", "test.met:6:5")
    }
}
```

**A case with `or` can take a variant of every enum in the union**

```metall
enum Color U8 = red | green
enum Size U8 = small | large

union Both = Color | Size

fun f(b Both) Int {
    match b {
        case Color.red or Size.small: 1
        case Color or Size: 2
    }
}
```

```core
fun test.f(b test.Both) Int {
    match b {
        case test.Color or test.Size &value#1 if match value#1 {
            case test.Color &value#2: match value#2 {
                case test.Color.red: true
                else: false
            }
            case test.Size &value#3: match value#3 {
                case test.Size.small: true
                else: false
            }
        }: {
            1
        }
        case test.Color or test.Size: {
            2
        }
    }
}
```

**An `else` that is left with one variant of the union binds a value of that type**

```metall
enum Color U8 = red | green

union Paint = Int | Color

fun f(p Paint) Color {
    match p {
        case Int: Color.red
        case Color.red: Color.green
        else rest: rest
    }
}
```

```core
fun test.f(p test.Paint) test.Color {
    match p {
        case Int: {
            test.Color.red
        }
        case test.Color &value if match value {
            case test.Color.red: true
            else: false
        }: {
            test.Color.green
        }
        case test.Color rest: {
            rest
        }
    }
}
```

## `?T` and `!T`

**A number and a `None()` become the `?Int` that is wanted**

```metall
fun f(b Bool) ?Int {
    if b { 1 } else { None() }
}
```

```core
fun test.f(b Bool) Option<Int> {
    if b {
        Option<Int>(1)
    } else {
        Option<Int>(None())
    }
}
```

**A number and a `None()` go through the `?Int` in a `!?Int`**

```metall
fun f(key Int) !?Int {
    if key < 0 {
        return None()
    }
    return key * 10
}
```

```core
fun test.f(key Int) Result<Option<Int>> {
    if key < 0 {
        return Result<Option<Int>>(Option<Int>(None()))
    } else void
    return Result<Option<Int>>(Option<Int>(key * 10))
}
```

**A variant of a subset of `Err` is the value of a `!T` with that subset, and the error of another one**

```metall
enum IOErr Err = broken

fun value() !IOErr {
    IOErr.broken
}

fun failure() !Int {
    IOErr.broken
}
```

```core
fun test.value() Result<test.IOErr> {
    Result<test.IOErr>(test.IOErr.broken)
}

fun test.failure() Result<Int> {
    Result<Int>(test.IOErr.broken)
}
```

**A `?None` is an error**

```metall
fun f(x ?None) void {}
```

```error
test.met:1:9: duplicate union variant: None in ?None
    fun f(x ?None) void {}
            ^^^^^
    
```

**A `!Err` is an error**

```metall
fun f(x !Err) void {}
```

```error
test.met:1:9: duplicate union variant: Err in !Err
    fun f(x !Err) void {}
            ^^^^
    
```

**`Option(1)` is an `Option<Int>`**

```metall
let x = Option(1)
```

```core
static test.x Option<Int> = Option<Int>(1)
```

**`Option(None())` has the type that is wanted**

```metall
let x ?Int = Option(None())
```

```core
static test.x Option<Int> = Option<Int>(None())
```

**`Option(None())` is an error if no type is wanted**

```metall
let x = Option(None())
```

```error
test.met:1:9: cannot infer type argument T for Option
    let x = Option(None())
            ^^^^^^
    
```

**Two optionals of types with the same name are shown with the place of the types**

```metall
fun f() void {
    let a = {
        struct Point {}
        Option(Point())
    }
    struct Point {}
    let b ?Point = a
}
```

```error
test.met:7:20: type mismatch: expected Option<Point> (test.met:6:5), got Option<Point> (test.met:3:9)
        struct Point {}
        let b ?Point = a
                       ^
    }
```

## `try`

**A `try` returns the error in the result type of the function around it**

```metall
fun f(r !Int) !Str {
    let x = try r
    "a"
}
```

```core
fun test.f(r Result<Int>) Result<Str> {
    let x Int = match r {
        case Int value: value
        case Err failure: return Result<Str>(failure)
    }
    Result<Str>("a")
}
```

**A `try` with an `else` runs the block for the failure**

```metall
fun f(o ?Int) Int {
    try o else { return 0 }
}
```

```core
fun test.f(o Option<Int>) Int {
    match o {
        case Int value: value
        case None: {
            return 0
        }
    }
}
```

**The `else` of a `try` can bind the failure**

```metall
fun f(r !Int) !Int {
    try r else e { return e }
}
```

```core
fun test.f(r Result<Int>) Result<Int> {
    Result<Int>(match r {
        case Int value: value
        case Err e: {
            return Result<Int>(e)
        }
    })
}
```

**A `try` with an `is` returns every variant that the pattern does not take**

```metall
union Shape = Int | Str | Bool

fun f(s Shape) Shape {
    try s is Str
}
```

```core
fun test.f(s test.Shape) test.Shape {
    test.Shape(match s {
        case Str value: value
        else failure: return failure
    })
}
```

**A `try` on an open enum takes the variants of a subset**

```metall
enum AppErr U32
enum IOErr AppErr = broken

fun f(e AppErr) AppErr {
    try e is IOErr
}
```

```core
fun test.f(e test.AppErr) test.AppErr {
    match e {
        case test.IOErr.broken value: value
        else failure: return failure
    }
}
```

**A `try` on a union can take the variants of a subset of one variant**

```metall
enum IOErr Err = broken

fun f(r !Int) !IOErr {
    try r is IOErr else { return IOErr.broken }
}
```

```core
fun test.f(r Result<Int>) Result<test.IOErr> {
    Result<test.IOErr>(match r {
        case Err value if match value {
            case test.IOErr.broken: true
            else: false
        }: value
        else: {
            return Result<test.IOErr>(test.IOErr.broken)
        }
    })
}
```

**A `try` on a reference is an error**

```metall
fun f(o &?Int) ?Int {
    try o
}
```

```error
test.met:2:5: the matched value is a reference; bind with `&` or `&mut`, not by value
    fun f(o &?Int) ?Int {
        try o
        ^^^^^
    }
```

**A `try` in a constant of a function body is an error**

```metall
fun f(r !Int) !Int {
    struct Point {}
    let Point.x = try r
    1
}
```

```error
test.met:3:19: module-level constant must be a constant expression
        struct Point {}
        let Point.x = try r
                      ^^^^^
        1
```

## The trace of an error

A case with the tag `traced` is compiled with error traces.

**A `return` of a call adds a frame to the trace of the call**

```metall traced
fun read() !Int { 1 }

fun f() !Int {
    return read()
}
```

```core
fun test.read() Result<Int> {
    Result<Int>(1)
}

fun test.f() Result<Int> {
    return steps {
        let value Result<Int> = test.read()
        match value {
            case Err error: std$errors.record_frame("test.met:4:5", "test.f")
            else: void
        }
        value
    }
}
```

**A call that returns a union of errors only adds a frame for each of them**

```metall traced
enum IOErr Err = broken
enum NetErr Err = closed

union Failure = IOErr | NetErr

fun read() Failure { IOErr.broken }

fun f() Failure { read() }
```

```core
fun test.read() test.Failure {
    test.Failure(steps {
        let value test.IOErr = test.IOErr.broken
        std$errors.restart_trace("test.met:6:22", "test.read")
        value
    })
}

fun test.f() test.Failure {
    steps {
        let value test.Failure = test.read()
        match value {
            case test.IOErr error#1: std$errors.record_frame("test.met:8:19", "test.f")
            case test.NetErr error#2: std$errors.record_frame("test.met:8:19", "test.f")
        }
        value
    }
}
```

**A `return` of a parameter starts the trace again**

```metall traced
fun f(r !Int) !Int {
    return r
}
```

```core
fun test.f(r Result<Int>) Result<Int> {
    return steps {
        let value Result<Int> = r
        match value {
            case Err error: std$errors.restart_trace("test.met:2:5", "test.f")
            else: void
        }
        value
    }
}
```

**A `return` of an error starts the trace again without a test**

```metall traced
enum IOErr Err = broken

fun f() !Int {
    return IOErr.broken
}
```

```core
fun test.f() Result<Int> {
    return Result<Int>(steps {
        let value test.IOErr = test.IOErr.broken
        std$errors.restart_trace("test.met:4:5", "test.f")
        value
    })
}
```

**Each side of an `if` at the end of a function has a trace of its own**

The frame shows the place of the `if`. The number is no error, so its side writes nothing.

```metall traced
fun read() !Int { 1 }

fun f(b Bool) !Int {
    if b { read() } else { 5 }
}
```

```core
fun test.read() Result<Int> {
    Result<Int>(1)
}

fun test.f(b Bool) Result<Int> {
    if b {
        steps {
            let value Result<Int> = test.read()
            match value {
                case Err error: std$errors.record_frame("test.met:4:5", "test.f")
                else: void
            }
            value
        }
    } else {
        Result<Int>(5)
    }
}
```

**An error in a `!Int` in a `?!Int` is found**

```metall traced
fun f(r ?!Int) ?!Int {
    r
}
```

```core
fun test.f(r Option<Result<Int>>) Option<Result<Int>> {
    steps {
        let value Option<Result<Int>> = r
        match value {
            case Result<Int> error#2: match error#2 {
                case Err error#3: std$errors.restart_trace("test.met:2:5", "test.f")
                else: void
            }
            else: void
        }
        value
    }
}
```

**A `try` on a call adds a frame to the trace of the call**

```metall traced
fun read() !Int { 1 }

fun f() !Str {
    let x = try read()
    "a"
}
```

```core
fun test.read() Result<Int> {
    Result<Int>(1)
}

fun test.f() Result<Str> {
    let x Int = match test.read() {
        case Int value: value
        case Err failure: return steps {
            std$errors.record_frame("test.met:4:13", "test.f")
            Result<Str>(failure)
        }
    }
    Result<Str>("a")
}
```

**A `try` on a parameter starts the trace again**

```metall traced
fun f(r !Int) !Str {
    let x = try r
    "a"
}
```

```core
fun test.f(r Result<Int>) Result<Str> {
    let x Int = match r {
        case Int value: value
        case Err failure: return steps {
            std$errors.restart_trace("test.met:2:13", "test.f")
            Result<Str>(failure)
        }
    }
    Result<Str>("a")
}
```

**The entry prints the trace of the error**

```metall traced
fun main() !void {}
```

```core
fun test.main() Result<void> {
    Result<void>({
    })
}

entry
export main
fun main(argc I32, argv Ptr<Ptr<U8>>) I32 {
    runtime$entry.start(argc, argv)
    match test.main() {
        case void: 0
        case Err error: {
            DebugIntern.print_str("failed: ", 2, false)
            DebugIntern.print_str(Err.enum_data(error).*.debug_name, 2, true)
            std$errors.dump()
            1
        }
    }
}
```

**A program that is compiled without error traces writes no frame**

```metall
fun read() !Int { 1 }

fun f() !Int {
    return read()
}
```

```core
fun test.read() Result<Int> {
    Result<Int>(1)
}

fun test.f() Result<Int> {
    return test.read()
}
```

## Declarations in a function body

**A function in a function body has the name of the function around it in front of its own**

```metall
fun f() Int {
    fun g(a Int) Int { a }
    g(1)
}

fun h() void {}
```

```core
fun test.f() Int {
    test.f.g(1)
}

fun test.h() void {
}

fun test.f.g(a Int) Int {
    a
}
```

**A function in a block can be called above its declaration**

```metall
fun f() Int {
    let a = g()
    fun g() Int { 1 }
    a
}
```

```core
fun test.f() Int {
    let a Int = test.f.g()
    a
}

fun test.f.g() Int {
    1
}
```

**Two functions with the same name in two blocks are two functions**

```metall
fun f() void {
    {
        fun g() void {}
        g()
    }
    {
        fun g() void {}
        g()
    }
}
```

```core
fun test.f() void {
    {
        test.f.g()
    }
    {
        test.f.g@2()
    }
}

fun test.f.g() void {
}

fun test.f.g@2() void {
}
```

**A method of a struct in a block has the name of the struct in front of its own**

```metall
fun f() Int {
    struct Point {}
    fun Point.size() Int { 2 }
    Point.size()
}
```

```core
fun test.f() Int {
    test.f.Point.size()
}

fun test.f.Point.size() Int {
    2
}
```

**A method in a function body on a struct of the module is an error**

```metall
struct Point {}

fun f() void {
    fun Point.size() Int { 2 }
}
```

```error
test.met:4:9: cannot declare a method on `Point`: `Point` is not declared in this block
    fun f() void {
        fun Point.size() Int { 2 }
            ^^^^^^^^^^
    }
```

**A mistake next to a generic union in a block is an error before the union is not supported yet**

```metall
fun f() void {
    union Number<T> = Int | T
    let a Int = true
}
```

```error
test.met:3:17: type mismatch: expected Int, got Bool
        union Number<T> = Int | T
        let a Int = true
                    ^^^^
    }
```

**A struct and a function in a generic function have its type parameter, and nobody writes it**

`Box` means `Box<T>` in all of `wrap`, and `open(..)` is `open.<T>(..)`.

```metall
fun wrap<T>(x T) T {
    struct Box {
        inner T
    }

    fun open(box Box) T {
        box.inner
    }

    open(Box(x))
}
```

```core
fun test.wrap<T>(x T) T {
    test.wrap.open.<T>(test.wrap.Box<T>(inner = x))
}

fun test.wrap.open<T>(box test.wrap.Box<T>) T {
    box.inner
}
```

**A function in a generic function has its type parameter also if it does not use it**

```metall mono
fun count<T>(x T) Int {
    fun next(n Int) Int {
        n + 1
    }

    next(1)
}

fun f() void {
    _ = count(1)
    _ = count("a")
}
```

```core
fun test.f() void {
    _ = test.count<Int>(1)
    _ = test.count<Str>("a")
}

fun test.count<Int>(x Int) Int {
    test.count.next<Int>(1)
}

fun test.count<Str>(x Str) Int {
    test.count.next<Str>(1)
}

fun test.count.next<Int>(n Int) Int {
    n + 1
}

fun test.count.next<Str>(n Int) Int {
    n + 1
}
```

**A generic function in a generic function has the type parameter of the outer one in front of its own**

```metall
fun outer<T>(x T) T {
    fun first<U>(a T, b U) T {
        a
    }

    first(x, 5)
}
```

```core
fun test.outer<T>(x T) T {
    test.outer.first.<T, Int>(x, 5)
}

fun test.outer.first<T, U>(a T, b U) T {
    a
}
```

**A struct in a generic function can hold what a shape gives the type parameter of the function**

```metall mono
shape Source<Item> {
    fun Source.next(s Source) Item
}

struct Ones {}

fun Ones.next(ones Ones) Int {
    1
}

fun first<S Source>(source S) S.Item {
    struct Held {
        item S.Item
    }

    Held(source.next()).item
}

fun f() Int {
    first(Ones())
}
```

```core
fun test.Ones.next(ones test.Ones) Int {
    1
}

fun test.f() Int {
    test.first<test.Ones>(test.Ones())
}

fun test.first<test.Ones>(source test.Ones) Int {
    test.first.Held<test.Ones>(item = test.Ones.next(source)).item
}
```

**A type parameter with the name of one of the function around is an error**

```metall
fun outer<T>(x T) T {
    fun same<T>(v T) T {
        v
    }

    same(x)
}
```

```error
test.met:2:14: type parameter T shadows owner type parameter
    fun outer<T>(x T) T {
        fun same<T>(v T) T {
                 ^
            v
```

**Type arguments for a struct that declares no type parameters are an error, also in a generic function**

```metall
fun outer<T>(x T) void {
    struct Box {
        inner T
    }

    _ = Box<T>(x)
}
```

```error
test.met:6:9: Box does not take type arguments
    
        _ = Box<T>(x)
            ^^^^^^
    }
```

**The bare name of a generic type means the same in a method of a struct inside of its own method**

`Box` is the `Box<T>` of `Box.read` in `Held.to_box` too.

```metall
struct Box<T> {
    inner T
}

fun Box.read(b Box) T {
    struct Held {
        left T
    }

    fun Held.to_box(h Held) Box {
        Box(h.left)
    }

    Held(b.inner).to_box().inner
}
```

```error
```

**A struct in a generic function can satisfy a shape**

```metall
shape Show {
    fun Show.show(s Show) Int
}

fun print<S Show>(s S) void {}

fun outer<T>(x T) void {
    struct Cat {
        name T
    }

    fun Cat.show(c Cat) Int {
        3
    }

    print(Cat(x))
}
```

```error
```

**A type parameter in the method of an enum does not become the type that a shape wants**

`T` is a `Str` if somebody calls `outer("a")`, so `Side.show` does not take the `Int` of the shape.

```metall
shape Show {
    fun Show.show(s Show, n Int) void
}

fun print<S Show>(s S) void {}

fun outer<T>(x T) void {
    enum Side U8 = left | right

    fun Side.show(s Side, v T) void {}

    print(Side.left)
}
```

```error
test.met:12:5: type Side does not satisfy shape Show: method show has signature fun(Side, T) void, expected fun(Side, Int) void
    
        print(Side.left)
        ^^^^^^^^^^^^^^^^
    }
```

## Functions as values

**The value of a function is a small function that calls it, and a null pointer**

```metall
fun double(n Int) Int { n * 2 }

fun f() Int {
    let g = double
    g(4)
}
```

```core
static test.f.g sync fun(Int) Int = (test.f.__fun_value_0, Ptr<void>.null())

fun test.double(n Int) Int {
    n * 2
}

fun test.f() Int {
    test.f.g(4)
}

fun test.f.__fun_value_0(captures Ptr<void>, n Int) Int {
    test.double(n)
}
```

**A method that is named on its type is a value that takes the receiver first**

```metall
struct Box<T> { item T }

fun Box.get(b Box<T>) T { b.item }

fun f() void {
    let g = Box<Int>.get
}
```

```core
static test.f.g sync fun(test.Box<Int>) Int = (test.f.__fun_value_0, Ptr<void>.null())

fun test.Box.get<T>(b test.Box<T>) T {
    b.item
}

fun test.f() void {
}

fun test.f.__fun_value_0(captures Ptr<void>, b test.Box<Int>) Int {
    test.Box.get.<Int>(b)
}
```

**An `extern` function is an `unsafe sync` value**

```metall
extern fun abs(n I32) I32

fun f() I32 {
    let g = abs
    unsafe g(1)
}
```

```core
static test.f.g unsafe sync fun(I32) I32 = (test.f.__fun_value_0, Ptr<void>.null())

extern("abs") fun test.abs(n I32) I32

fun test.f() I32 {
    test.f.g(1)
}

fun test.f.__fun_value_0(captures Ptr<void>, n I32) I32 {
    test.abs(n)
}
```

**The small function has type parameters only if the type arguments of the value name one**

```metall
fun id<T>(x T) T { x }

fun f<T>() void {
    let g = id.<T>
    let h = id.<Int>
}
```

```core
static test.f.g<T> sync fun(T) T = (test.f.__fun_value_0.<T>, Ptr<void>.null())
static test.f.h sync fun(Int) Int = (test.f.__fun_value_1, Ptr<void>.null())

fun test.id<T>(x T) T {
    x
}

fun test.f<T>() void {
}

fun test.f.__fun_value_0<T>(captures Ptr<void>, x T) T {
    test.id.<T>(x)
}

fun test.f.__fun_value_1(captures Ptr<void>, x Int) Int {
    test.id.<Int>(x)
}
```

**A function of a shape is a value that is not `sync`**

The method behind it can be `unsync`.

```metall
shape Get {
    fun Get.get(g &Get) Int
}

fun f<T Get>() void {
    let g = T.get
}
```

```core
static test.f.g<T> fun(&T) Int = (test.f.__fun_value_0.<T>, Ptr<void>.null())

fun test.f<T test.Get>() void {
}

fun test.f.__fun_value_0<T test.Get>(captures Ptr<void>, g &T) Int {
    T.get(g)
}
```

**A function that the compiler writes itself can be a value**

```metall
fun f(@a Arena) &Int {
    let g = Arena.new.<Int>
    g(@a, 5)
}
```

```core
static test.f.g sync fun(Arena, Int) &mut Int = (test.f.__fun_value_0, Ptr<void>.null())

fun test.f(@a Arena) &Int {
    test.f.g(@a, 5)
}

fun test.f.__fun_value_0(captures Ptr<void>, @a Arena, value Int) &mut Int {
    Arena.new.<Int>(@a, value)
}
```

**A function of `std.ffi` as a value gets its type arguments from the place**

```metall
use std.ffi

fun f() fun(ffi.Ptr<Int>) Bool {
    ffi.Ptr.is_null
}
```

```error
```

**A function of `std.ffi` as a value keeps the type in front of its name**

```metall
use std.ffi

fun f() fun(ffi.Ptr<Int>) Bool {
    ffi.Ptr<U8>.is_null
}
```

```error
test.met:4:5: type mismatch: expected fun(Ptr<Int>) Bool, got sync fun(Ptr<U8>) Bool
    fun f() fun(ffi.Ptr<Int>) Bool {
        ffi.Ptr<U8>.is_null
        ^^^^^^^^^^^^^^^^^^^
    }
```

**A function in a field can be called like a method**

```metall
struct Op {
    run fun(Int) Int
}

fun f(op &Op) Int {
    op.run(4)
}
```

```core
fun test.f(op &test.Op) Int {
    op.*.run(4)
}
```

**The result of a call can be called**

```metall
fun f(make fun() fun() Int) Int {
    make()()
}
```

```core
fun test.f(make fun() fun() Int) Int {
    make()()
}
```

**The called value stands in front of its arguments, so an argument that changes the variable comes too late**

```metall
fun f(a fun(Int) Int, b fun(Int) Int) void {
    mut g = a
    _ = g({
        g = b
        5
    })
}
```

```core
fun test.f(a fun(Int) Int, b fun(Int) Int) void {
    mut g fun(Int) Int = a
    _ = g({
        g = b
        5
    })
}
```

**An `if` with an `unsafe` and a safe function gives an `unsafe` one**

```metall
extern fun abs(n I32) I32

fun same(n I32) I32 { n }

fun f(is_abs Bool) void {
    let g = if is_abs { abs } else { same }
}
```

```core
extern("abs") fun test.abs(n I32) I32

fun test.same(n I32) I32 {
    n
}

fun test.f(is_abs Bool) void {
    let g unsafe sync fun(I32) I32 = if is_abs {
        (test.f.__fun_value_0, Ptr<void>.null())
    } else {
        (test.f.__fun_value_1, Ptr<void>.null())
    }
}

fun test.f.__fun_value_0(captures Ptr<void>, n I32) I32 {
    test.abs(n)
}

fun test.f.__fun_value_1(captures Ptr<void>, n I32) I32 {
    test.same(n)
}
```

**A generic function takes its type arguments from a function type that is known**

```metall
fun id<T>(x T) T { x }

fun apply(g fun(Int) Int) void {}

fun f() void { apply(id) }
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.apply(g fun(Int) Int) void {
}

fun test.f() void {
    test.apply((test.f.__fun_value_0, Ptr<void>.null()))
}

fun test.f.__fun_value_0(captures Ptr<void>, x Int) Int {
    test.id.<Int>(x)
}
```

**A module constant can hold functions**

```metall
fun one() Int { 1 }

struct Entry {
    name Str
    run fun() Int
}

let table = [Entry("one", one), Entry("again", one)]
```

```core
static test.table [2]test.Entry = [test.Entry(name = "one", run = (test.table.__fun_value_0, Ptr<void>.null())), test.Entry(name = "again", run = (test.table.__fun_value_1, Ptr<void>.null()))]

fun test.one() Int {
    1
}

fun test.table.__fun_value_0(captures Ptr<void>) Int {
    test.one()
}

fun test.table.__fun_value_1(captures Ptr<void>) Int {
    test.one()
}
```

**A function can be a default value**

```metall
fun one() Int { 1 }

fun call(g fun() Int = one) void {}

fun f() void { call() }
```

```core
fun test.one() Int {
    1
}

fun test.call(g fun() Int) void {
}

fun test.f() void {
    test.call((test.call.__fun_value_0, Ptr<void>.null()))
}

fun test.call.__fun_value_0(captures Ptr<void>) Int {
    test.one()
}
```

**A constant with a function that depends on a type parameter has the parameter too, although its type does not name it**

```metall
fun size<n Int>() Int { n }

fun f<n Int>() void {
    let sizes = &[size.<n>]
}
```

```core
static test.f.value<n> [1]sync fun() Int = [(test.f.__fun_value_0.<n>, Ptr<void>.null())]
static test.f.sizes<n> &[1]sync fun() Int = &test.f.value

fun test.size<n Int>() Int {
    n
}

fun test.f<n Int>() void {
}

fun test.f.__fun_value_0<n Int>(captures Ptr<void>) Int {
    test.size.<n>()
}
```

**A function with the result `never` does not fit a function type with another result**

```metall
fun stop() never { panic("stop") }

fun f() void {
    let g fun() Int = stop
}
```

```error
test.met:4:23: type mismatch: expected fun() Int, got sync fun() never
    fun f() void {
        let g fun() Int = stop
                          ^^^^
    }
```

**A function that takes a `&` does not fit a function type that takes a `&mut`**

```metall
fun read(x &Int) Int { x.* }

fun f() void {
    let g fun(&mut Int) Int = read
}
```

```error
test.met:4:31: type mismatch: expected fun(&mut Int) Int, got sync fun(&Int) Int
    fun f() void {
        let g fun(&mut Int) Int = read
                                  ^^^^
    }
```

**An `unsafe` function does not fit a function type without `unsafe`**

```metall
extern fun abs(n I32) I32

fun f() void {
    let g fun(I32) I32 = abs
}
```

```error
test.met:4:26: type mismatch: expected fun(I32) I32, got unsafe sync fun(I32) I32
    fun f() void {
        let g fun(I32) I32 = abs
                             ^^^
    }
```

**An `unsync` function does not fit a `sync` function type**

```metall
unsync fun plain() void {}

fun f() void {
    let g sync fun() void = plain
}
```

```error
test.met:4:29: type mismatch: expected sync fun() void, got fun() void
    fun f() void {
        let g sync fun() void = plain
                                ^^^^^
    }
```

**A method of a value cannot be a value**

```metall
struct Foo { n Int }

fun Foo.add(f Foo, m Int) Int { f.n + m }

fun f(foo Foo) void {
    let g = foo.add
}
```

```error
test.met:6:13: cannot use the method add of a value as a value: write fun[foo](..) { foo.add(..) }
    fun f(foo Foo) void {
        let g = foo.add
                ^^^^^^^
    }
```

**A generic function without type arguments cannot be a value if nothing says its type**

```metall
fun id<T>(x T) T { x }

fun f() void {
    let g = id
}
```

```error
test.met:4:13: generic functions as values are not supported yet: write id.<..>
    fun f() void {
        let g = id
                ^^
    }
```

**`panic` cannot be a value**

```metall
fun f() void {
    let g = panic
}
```

```error
test.met:2:13: panic as a value is not supported yet
    fun f() void {
        let g = panic
                ^^^^^
    }
```

**A call through a value needs an argument for a parameter that has a default**

```metall
fun add(a Int, b Int = 2) Int { a + b }

fun f() void {
    let g = add
    _ = g(1)
}
```

```error
test.met:5:9: expected 2 arguments, got 1
        let g = add
        _ = g(1)
            ^^^^
    }
```

**A call through a value cannot name its arguments**

```metall
fun f(g fun(Int) Int) void {
    _ = g(n = 1)
}
```

```error
test.met:2:15: named arguments require a direct function call
    fun f(g fun(Int) Int) void {
        _ = g(n = 1)
                  ^
    }
```

**A call through an `unsafe` value without `unsafe` is an error**

```metall
extern fun abs(n I32) I32

fun f() void {
    let g = abs
    _ = g(1)
}
```

```error
test.met:5:9: calling unsafe function requires the unsafe keyword
        let g = abs
        _ = g(1)
            ^^^^
    }
```

**A call through a safe value with `unsafe` is an error**

```metall
fun f(g fun() Int) void {
    _ = unsafe g()
}
```

```error
test.met:2:16: unsafe keyword can only be used on unsafe functions
    fun f(g fun() Int) void {
        _ = unsafe g()
                   ^^^
    }
```

**A reference to a function cannot be called**

```metall
fun f(g &fun() Int) void {
    _ = g()
}
```

```error
test.met:2:9: cannot call &fun() Int
    fun f(g &fun() Int) void {
        _ = g()
            ^
    }
```

**The name of a function cannot be assigned**

```metall
fun one() Int { 1 }

fun f() void {
    one = one
}
```

```error
test.met:4:5: cannot assign to immutable one
    fun f() void {
        one = one
        ^^^
    }
```

**The name of a function cannot be borrowed with `&mut`**

```metall
fun one() Int { 1 }

fun f() void {
    let g = &mut one
}
```

```error
test.met:4:18: cannot borrow one mutably: it is immutable
    fun f() void {
        let g = &mut one
                     ^^^
    }
```

**A generic function without type arguments takes them from the other arguments of a call**

`map` hands an `Int` to `id`, so `id` returns an `Int`, and this is the `B`.

```metall
fun id<T>(x T) T { x }

fun map<A, B>(x A, g fun(A) B) B { g(x) }

fun f() void {
    let n = map(4, id)
}
```

```core
fun test.id<T>(x T) T {
    x
}

fun test.map<A, B>(x A, g fun(A) B) B {
    g(x)
}

fun test.f() void {
    let n Int = test.map.<Int, Int>(4, (test.f.__fun_value_0, Ptr<void>.null()))
}

fun test.f.__fun_value_0(captures Ptr<void>, x Int) Int {
    test.id.<Int>(x)
}
```

## Function literals

**A function literal is a function with a name of its own, and its value has a null pointer**

```metall
fun f() Int {
    let g = fun(n Int) Int { n * 2 }
    g(4)
}
```

```core
static test.f.g sync fun(Int) Int = (test.f.__fun_lit_0, Ptr<void>.null())

fun test.f() Int {
    test.f.g(4)
}

fun test.f.__fun_lit_0(captures Ptr<void>, n Int) Int {
    n * 2
}
```

**A function literal in a function literal has the name of the outer one in front**

```metall
fun f() void {
    let first = fun() void {}
    let second = fun() void {
        let inner = fun() void {}
    }
}
```

```core
static test.f.first sync fun() void = (test.f.__fun_lit_0, Ptr<void>.null())
static test.f.__fun_lit_1.inner sync fun() void = (test.f.__fun_lit_1.__fun_lit_0, Ptr<void>.null())
static test.f.second sync fun() void = (test.f.__fun_lit_1, Ptr<void>.null())

fun test.f() void {
}

fun test.f.__fun_lit_0(captures Ptr<void>) void {
}

fun test.f.__fun_lit_1.__fun_lit_0(captures Ptr<void>) void {
}

fun test.f.__fun_lit_1(captures Ptr<void>) void {
}
```

**A function literal in a generic function has all its type parameters**

```metall
fun f<T, size Int>(x T) Int {
    let g = fun() Int { size }
    g()
}
```

```core
static test.f.g<T, size> sync fun() Int = (test.f.__fun_lit_0.<T, size>, Ptr<void>.null())

fun test.f<T, size Int>(x T) Int {
    test.f.g()
}

fun test.f.__fun_lit_0<T, size Int>(captures Ptr<void>) Int {
    size
}
```

**Each instance of a generic function has its own instance of a function literal**

```metall mono
fun f<size Int>() Int {
    let g = fun() Int { size }
    g()
}

fun both() void {
    _ = f.<1>()
    _ = f.<2>()
}
```

```core
static test.f.g<1> sync fun() Int = (test.f.__fun_lit_0<1>, Ptr<void>.null())
static test.f.g<2> sync fun() Int = (test.f.__fun_lit_0<2>, Ptr<void>.null())

fun test.both() void {
    _ = test.f<1>()
    _ = test.f<2>()
}

fun test.f<1>() Int {
    test.f.g<1>()
}

fun test.f<2>() Int {
    test.f.g<2>()
}

fun test.f.__fun_lit_0<1>(captures Ptr<void>) Int {
    1
}

fun test.f.__fun_lit_0<2>(captures Ptr<void>) Int {
    2
}
```

**`&mut` can borrow a function literal**

```metall
fun f() void {
    let g = &mut fun() void {}
}
```

```error
```

**A parameter of a function literal can have the name of a local around the literal**

```metall
fun f() void {
    let n = 1
    let g = fun(n Str) Str { n }
}
```

```error
```

**A `break` in a function literal does not leave the loop around the literal**

```metall
fun f() void {
    for {
        let g = fun() void { break }
    }
}
```

```error
test.met:3:30: break statement outside of loop
        for {
            let g = fun() void { break }
                                 ^^^^^
        }
```

**Two parameters of a function literal cannot have the same name**

```metall
fun f() void {
    let g = fun(n Int, n Int) void {}
}
```

```error
test.met:2:24: symbol already defined: n
    fun f() void {
        let g = fun(n Int, n Int) void {}
                           ^
    }
```

**A function literal in code that never runs can divide by zero**

```metall
fun f() void {
    if false {
        let g = fun() Int {
            let n = 5 / 0
            n
        }
    }
}
```

```error
```

**A division by zero in a function literal is an error although nothing calls the literal**

```metall
fun f() void {
    let g = fun() Int {
        let n = 5 / 0
        n
    }
}
```

```error
test.met:3:17: division by zero
        let g = fun() Int {
            let n = 5 / 0
                    ^^^^^
            n
```

**A function literal takes the types that it leaves out from the function type in a union**

```metall
union Action = fun(Int) Int | Str

fun f() void {
    let a Action = fun(n) { n + 1 }
    let b ?fun(Int) Int = fun(n) { n + 1 }
}
```

```error
```

**A function literal without its result type returns what the place wants**

The 3 becomes a `?Int`.

```metall
fun run(g fun() ?Int) void {}

fun f() void {
    run(fun() { 3 })
}
```

```error
```

**A function literal with a parameter too many cannot leave out the type of that parameter**

```metall
fun run(g fun(Int) Int) void {}

fun f() void {
    run(fun(a, b) { a })
}
```

```error
test.met:4:16: cannot infer type of parameter 'b'
    fun f() void {
        run(fun(a, b) { a })
                   ^
    }
```

**A function literal with another parameter type does not fit the parameter that it goes to**

```metall
fun run(g fun(Int) Int) void {}

fun f() void {
    run(fun(a Str) Int { 1 })
}
```

```error
test.met:4:9: type mismatch: expected fun(Int) Int, got sync fun(Str) Int
    fun f() void {
        run(fun(a Str) Int { 1 })
            ^^^^^^^^^^^^^^^^^^^^
    }
```

**The value of a function literal has to fit the result type of the parameter that the literal goes to**

```metall
fun run(g fun(Int) Int) void {}

fun f() void {
    run(fun(a) { "x" })
}
```

```error
test.met:4:18: type mismatch: expected Int, got Str
    fun f() void {
        run(fun(a) { "x" })
                     ^^^
    }
```

**A function literal takes a parameter type from a number that stands behind it**

```metall
fun fold<T, R>(xs []T, g fun(R, T) R, first R) R { first }

fun f(xs []Int) void {
    let sum Int = fold(xs, fun(acc, n) { acc + n }, 10)
}
```

```error
```

**A number takes its type from a function literal that writes its types**

The 200 is a `U8`.

```metall
fun run<T>(g fun(T) void, x T) T { x }

fun f() void {
    let x U8 = run(fun(a U8) void {}, 200)
    let y = run(fun(a U8) void {}, 200)
    let z U8 = y
}
```

```error
```

**The place of a call says the result type of a function literal**

The 200 is a `U8`. The `if` gives a `?Int`, although neither side is one.

```metall
fun run<T>(g fun(Bool) T) T { g(true) }

fun f() void {
    let x U8 = run(fun(a) { 200 })
    let y ?Int = run(fun(a) { if a { 1 } else { None() } })
}
```

```error
```

**The body of a function literal says its result type if no place does, and the next literal can use it**

```metall
fun both<T>(a fun() T, b fun(T) Int) void {}

fun f() void {
    both(fun() { 4 }, fun(x) { x + 1 })
}
```

```error
```

**A function literal takes a parameter type from a function literal that stands behind it**

```metall
fun both<T>(b fun(T) Int, a fun() T) void {}

fun f() void {
    both(fun(x) { x + 1 }, fun() { 4 })
}
```

```error
```

**The last value and the value of each `return` give a function literal its result type**

```metall
fun run<T>(g fun(Int) T) T { g(1) }

fun f() void {
    let a Int = run(fun(n) {
        if n > 0 {
            return 7
        }
        8
    })
    let b Int = run(fun(n) { return 7 })
}
```

```error
```

**A number in a `return` is an error beside a `U8` if a function literal leaves out its result type**

The 5 is an `Int`, because the last value does not tell a `return` its type.

```metall
fun f(limit U8) void {
    let size = fun[limit](is_small Bool) {
        if is_small {
            return 5
        }
        limit
    }
}
```

```error
test.met:4:13: branch type mismatch: expected U8, got Int
            if is_small {
                return 5
                ^^^^^^^^
            }
```

**A function literal cannot return an `Int` and a `Str` if nothing says its result type**

```metall
fun run<T>(g fun(Int) T) T { g(1) }

fun f() void {
    let a = run(fun(n) {
        if n > 0 {
            return "a"
        }
        8
    })
}
```

```error
test.met:6:13: branch type mismatch: expected Int, got Str
            if n > 0 {
                return "a"
                ^^^^^^^^^^
            }
```

**A function literal without its result type can stand where nothing wants a function**

`answer` returns the type of its last value, so it is a `fun(Int) Int`.

```metall
fun f() Int {
    let answer = fun(n Int) { 42 }
    answer(5)
}
```

```error
```

**Two `return` of different types are an error if a function literal leaves out its result type**

```metall
fun f() void {
    let answer = fun(is_known Bool) {
        if is_known {
            return 42
        }
        return "unknown"
    }
}
```

```error
test.met:6:9: branch type mismatch: expected Int, got Str
            }
            return "unknown"
            ^^^^^^^^^^^^^^^^
        }
```

**A function literal without a value returns `void`**

```metall
fun run<T>(g fun() T) T { g() }

fun f() void {
    let a void = run(fun() {})
}
```

```error
```

**A function literal can return a type that it declares**

```metall
fun run<T>(g fun() T) T { g() }

fun f() void {
    let p = run(fun() {
        struct Point {
            x Int
        }

        if true {
            return Point(1)
        }
        Point(2)
    })
}
```

```error
```

**A `try` in a guard works in a function literal without its result type**

```metall
fun check() !Bool { true }

fun run<T>(g fun() T) T { g() }

fun f() void {
    let a = run(fun() {
        when true {
            case true if try check(): Result(1)
            else: Result(2)
        }
    })
}
```

```error
```

**A function literal in a constant can use a constant that stands behind it and call a function with a default**

```metall
let table = [fun() Int { later }, fun() Int { next() }]

let later = 5

fun next(n Int = 6) Int { n }
```

```core
static test.table [2]sync fun() Int = [(test.table.__fun_lit_0, Ptr<void>.null()), (test.table.__fun_lit_1, Ptr<void>.null())]
static test.later Int = 5

fun test.next(n Int) Int {
    n
}

fun test.table.__fun_lit_0(captures Ptr<void>) Int {
    test.later
}

fun test.table.__fun_lit_1(captures Ptr<void>) Int {
    test.next(6)
}
```

**A function literal can be a default value and the data of a variant**

```metall
enum Op(run fun(Int) Int) U8 =
    | twice(fun(n) { n * 2 }) = 1

fun call(g fun() Int = fun() Int { 4 }) Int { g() }
```

```error
```

## Format strings

**The function of an f-string gets the values that are not known**

The 6 is the same at any time, so it stands in the function.

```metall fullprelude
fun f(name Str, age Int) void {
    let line = f"{name} is {age:width = 6}"
}
```

```core
fun test.f(name Str, age Int) void {
    let line FStr = FStr(f = steps {
        mut captures test.f.Captures0 = test.f.Captures0(value0 = name, value1 = age)
        (test.f.__fun_lit_0, &mut captures)
    })
}

fun test.f.__fun_lit_0(captures &mut test.f.Captures0, sw &mut StrWriter) void {
    StrWriter.write.<Str>(sw, captures.*.value0)
    StrWriter.write.<Str>(sw, " is ")
    Int.fmt_ext(captures.*.value1, sw, 10, false, 6, 32)
}
```

**An f-string without a value in it captures nothing**

```metall fullprelude
fun f() void {
    let title = f"Users"
}
```

```core
fun test.f() void {
    let title FStr = FStr(f = (test.f.__fun_lit_0, Ptr<void>.null()))
}

fun test.f.__fun_lit_0(captures Ptr<void>, sw &mut StrWriter) void {
    StrWriter.write.<Str>(sw, "Users")
}
```

**A setting of an f-string that is not known is captured with the settings beside it**

```metall fullprelude
fun f(age Int, width Int) void {
    let line = f"{age:fill = '0', width = width}"
}
```

```core
fun test.f(age Int, width Int) void {
    let line FStr = FStr(f = steps {
        mut captures test.f.Captures0 = test.f.Captures0(value0 = age, value1 = 48, value2 = width)
        (test.f.__fun_lit_0, &mut captures)
    })
}

fun test.f.__fun_lit_0(captures &mut test.f.Captures0, sw &mut StrWriter) void {
    Int.fmt_ext(captures.*.value0, sw, 10, false, captures.*.value2, captures.*.value1)
}
```

**A value with a setting in an f-string is an error if `fmt_ext` takes a reference to it**

`{temp}` is the value itself. The program writes the `&` if it wants a reference.

```metall
struct Temp { degrees Int }

pub fun Temp.fmt_ext(t &Temp, sw &mut StrWriter, width Int) void {}

fun f(temp Temp) void {
    let by_reference = f"{&temp:width = 3}"
    let by_value = f"{temp:width = 3}"
}
```

```error
test.met:7:23: type mismatch: expected &Temp, got Temp
        let by_reference = f"{&temp:width = 3}"
        let by_value = f"{temp:width = 3}"
                          ^^^^
    }
```

**A `fmt_ext` with a result is an error in an f-string**

```metall
struct Temp { degrees Int }

pub fun Temp.fmt_ext(t Temp, sw &mut StrWriter, width Int) Int { width }

fun f(temp Temp) void {
    let line = f"{temp:width = 3}"
}
```

```error
test.met:6:19: expression result of type Int is unused, assign to _ to discard
    fun f(temp Temp) void {
        let line = f"{temp:width = 3}"
                      ^^^^
    }
```

**A `fmt_ext` without a parameter for the writer is an error in an f-string**

```metall
struct Temp { degrees Int }

pub fun Temp.fmt_ext(t Temp) void {}

fun f(temp Temp) void {
    let line = f"{temp:3}"
}
```

```error
test.met:6:19: expected at most 0 arguments, got 2
    fun f(temp Temp) void {
        let line = f"{temp:3}"
                      ^^^^
    }
```

**A field with the name `fmt_ext` is an error in an f-string with a setting**

```metall
struct Temp { fmt_ext Int }

fun f(temp Temp) void {
    let line = f"{temp:3}"
}
```

```error
test.met:4:19: fmt_ext is no method of Temp
    fun f(temp Temp) void {
        let line = f"{temp:3}"
                      ^^^^
    }
```

**An f-string uses the `fmt_ext` of a type parameter if its shape has one**

```metall
shape Padded {
    fun Padded.fmt_ext(p Padded, sw &mut StrWriter, width Int) void
}

fun f<T Padded>(x T) void {
    let line = f"{x:width = 3}"
}
```

```core
fun test.f<T test.Padded>(x T) void {
    let line FStr = FStr(f = steps {
        mut captures test.f.Captures0<T> = test.f.Captures0<T>(value0 = x)
        (test.f.__fun_lit_0.<T>, &mut captures)
    })
}

fun test.f.__fun_lit_0<T test.Padded>(captures &mut test.f.Captures0<T>, sw &mut StrWriter) void {
    T.fmt_ext(captures.*.value0, sw, 3)
}
```

## Captures

A function literal names in `[..]` what it takes from the function around it. The captures are the fields of a struct,
and the function value points at that struct. A `let` whose value is known does not have to be captured.

**The captures are a struct, and its fields stand for the names in the body**

```metall
fun f(price Int, count Int) Int {
    mut sum = 0
    let add = fun[price, &count, &mut sum](extra Int) void {
        sum.* = price * count.* + extra
    }
    add(5)
    sum
}
```

```core
fun test.f(price Int, count Int) Int {
    mut sum Int = 0
    let add fun(Int) void = steps {
        mut captures test.f.Captures0 = test.f.Captures0(price = price, count = &count, sum = &mut sum)
        (test.f.__fun_lit_0, &mut captures)
    }
    add(5)
    sum
}

fun test.f.__fun_lit_0(captures &mut test.f.Captures0, extra Int) void {
    captures.*.sum.* = (captures.*.price * captures.*.count.*) + extra
}
```

**A reference to a captured name points at the captures**

`&n` is not a reference to a local of the closure. So it is still right when the call is over.

```metall
fun f(n Int) Int {
    let get = fun[n]() &Int { &n }
    get().*
}
```

```error
```

**A function literal in a function literal can capture what the outer one captured**

```metall
fun f(n Int) Int {
    let outer = fun[n]() Int {
        let inner = fun[&n]() Int { n.* }
        inner()
    }
    outer()
}
```

```core
fun test.f(n Int) Int {
    let outer sync fun() Int = steps {
        mut captures test.f.Captures0 = test.f.Captures0(n = n)
        (test.f.__fun_lit_0, &mut captures)
    }
    outer()
}

fun test.f.__fun_lit_0.__fun_lit_0(captures &mut test.f.__fun_lit_0.Captures0) Int {
    captures.*.n.*
}

fun test.f.__fun_lit_0(captures#0 &mut test.f.Captures0) Int {
    let inner fun() Int = steps {
        mut captures#1 test.f.__fun_lit_0.Captures0 = test.f.__fun_lit_0.Captures0(n = &captures#0.*.n)
        (test.f.__fun_lit_0.__fun_lit_0, &mut captures#1)
    }
    inner()
}
```

**The captures in a generic function have all its type parameters**

A value parameter like `size` can be captured too. It is a number.

```metall
fun f<T, size Int>(value T) T {
    let get = fun[value, size]() T { value }
    get()
}
```

```core
fun test.f<T, size Int>(value T) T {
    let get fun() T = steps {
        mut captures test.f.Captures0<T, size> = test.f.Captures0<T, size>(value = value, size = size)
        (test.f.__fun_lit_0.<T, size>, &mut captures)
    }
    get()
}

fun test.f.__fun_lit_0<T, size Int>(captures &mut test.f.Captures0<T, size>) T {
    captures.*.value
}
```

**Each instance of a generic function has its own captures**

```metall mono
fun get<T>(value T) T {
    let read = fun[value]() T { value }
    read()
}

fun f() void {
    _ = get(1)
    _ = get(true)
}
```

```core
fun test.f() void {
    _ = test.get<Int>(1)
    _ = test.get<Bool>(true)
}

fun test.get<Int>(value Int) Int {
    let read fun() Int = steps {
        mut captures test.get.Captures0<Int> = test.get.Captures0<Int>(value = value)
        (test.get.__fun_lit_0<Int>, &mut captures)
    }
    read()
}

fun test.get<Bool>(value Bool) Bool {
    let read fun() Bool = steps {
        mut captures test.get.Captures0<Bool> = test.get.Captures0<Bool>(value = value)
        (test.get.__fun_lit_0<Bool>, &mut captures)
    }
    read()
}

fun test.get.__fun_lit_0<Int>(captures &mut test.get.Captures0<Int>) Int {
    captures.*.value
}

fun test.get.__fun_lit_0<Bool>(captures &mut test.get.Captures0<Bool>) Bool {
    captures.*.value
}
```

**An assignment to a captured name is an error**

`count` is a copy that belongs to the closure. To change the variable outside, capture `&mut count`.

```metall
fun f() void {
    mut count = 0
    let add = fun[count]() void {
        count = 1
    }
}
```

```error
test.met:4:9: cannot assign to immutable count
        let add = fun[count]() void {
            count = 1
            ^^^^^
        }
```

**A mutable reference to a captured name is an error**

```metall
fun f() void {
    mut count = 0
    let add = fun[count]() &mut Int { &mut count }
}
```

```error
test.met:3:44: cannot borrow count mutably: it is immutable
        mut count = 0
        let add = fun[count]() &mut Int { &mut count }
                                               ^^^^^
    }
```

**An assignment to a field of a captured name is an error**

```metall
struct Point {
    x Int
}

fun f(p Point) void {
    let move = fun[p]() void {
        p.x = 1
    }
}
```

```error
test.met:7:9: cannot assign to field of immutable value
        let move = fun[p]() void {
            p.x = 1
            ^^^
        }
```

**Capturing one name twice is an error**

```metall
fun f(n Int) void {
    let g = fun[n, &n]() void {}
}
```

```error
test.met:2:21: symbol already defined: n
    fun f(n Int) void {
        let g = fun[n, &n]() void {}
                        ^
    }
```

**A parameter with the name of a capture is an error**

```metall
fun f(n Int) void {
    let g = fun[n](n Int) void {}
}
```

```error
test.met:2:20: symbol already defined: n
    fun f(n Int) void {
        let g = fun[n](n Int) void {}
                       ^
    }
```

**Capturing a module is an error**

```metall
use std.math

fun f() void {
    let g = fun[math]() void {}
}
```

```error
test.met:4:17: math is a module, not a value
    fun f() void {
        let g = fun[math]() void {}
                    ^^^^
    }
```

**A `let` with a known value can be read without a capture**

`g` captures nothing. So its value has a null pointer.

```metall
fun f() Int {
    let one = 1
    let g = fun(n Int) Int { n + one }
    g(2)
}
```

```core
static test.f.one Int = 1
static test.f.g sync fun(Int) Int = (test.f.__fun_lit_0, Ptr<void>.null())

fun test.f() Int {
    test.f.g(2)
}

fun test.f.__fun_lit_0(captures Ptr<void>, n Int) Int {
    n + test.f.one
}
```

**A `let` with a value that is not known has to be captured**

```metall
fun f(n Int) void {
    let next = n + 1
    let g = fun() Int { next }
}
```

```error
test.met:3:25: cannot reference "next" from outer scope
        let next = n + 1
        let g = fun() Int { next }
                            ^^^^
    }
```

**A `mut` has to be captured, also if it starts with a known value**

```metall
fun f() void {
    mut count = 1
    let g = fun() Int { count }
}
```

```error
test.met:3:25: cannot reference "count" from outer scope
        mut count = 1
        let g = fun() Int { count }
                            ^^^^^
    }
```

**A function can return a reference to a known `let` of the function around it**

`&one` points at a value in the binary, not at the `one` in the frame of `f`.

```metall
fun f() &Int {
    let one = 1
    let g = fun() &Int { &one }
    g()
}
```

```error
```

**An assignment to a known `let` of the function around is an error**

```metall
fun f() void {
    let one = 1
    let g = fun() void {
        one = 2
    }
}
```

```error
test.met:4:9: cannot assign to immutable one
        let g = fun() void {
            one = 2
            ^^^
        }
```

**A function in an inner block can read a known `let` of the function around it, also in a default**

```metall
fun f() Int {
    let one = 1
    if true {
        fun add(a Int, b Int = one) Int { a + b + one }
        return add(2)
    }
    0
}
```

```error
```

**A function declared in a function reads a known `let` that stands above it in the same block**

```metall
fun f() Int {
    let one = 1
    fun add(n Int) Int { n + one }
    add(2)
}
```

```error
```

**Reading a `let` in a function that stands above it in the same block is an error**

```metall
fun f() void {
    fun add(n Int) Int { n + one }
    let one = 1
}
```

```error
test.met:2:30: unknown identifier: one
    fun f() void {
        fun add(n Int) Int { n + one }
                                 ^^^
        let one = 1
```

**A default of a function in a block reads the known `let` above the function, like the body**

`b` is 1 in `add(2)`. The `one` of the module has another value, and the `let` in `f` hides it.

```metall
let one = 5

fun f() Int {
    let one = 1
    fun add(a Int, b Int = one) Int { a + b }
    add(2)
}
```

```core
static test.one Int = 5
static test.f.one Int = 1

fun test.f() Int {
    test.f.add(2, test.f.add.__default_0())
}

fun test.f.add(a Int, b Int) Int {
    a + b
}

fun test.f.add.__default_0() Int {
    1
}
```

**A call above a function gets its default, also if the default reads a `let` between the two**

```metall
fun f() void {
    let sum = add(2)
    let one = 1
    fun add(a Int, b Int = one) Int { a + b }
}
```

```core
static test.f.one Int = 1

fun test.f() void {
    let sum Int = test.f.add(2, test.f.add.__default_0())
}

fun test.f.add(a Int, b Int) Int {
    a + b
}

fun test.f.add.__default_0() Int {
    1
}
```

**A default of a function in a block is an error if it reads a `mut`**

Nobody knows the value of a `mut` before the program runs.

```metall
fun f() void {
    mut one = 1
    fun add(a Int, b Int = one) Int { a + b }
}
```

```error
test.met:3:28: default value must be a constant expression
        mut one = 1
        fun add(a Int, b Int = one) Int { a + b }
                               ^^^
    }
```

**The data of an enum in a block reads the known `let` above the enum**

The data of `E.a` is 1. The `one` of the module has another value, and the `let` in `f` hides it.

```metall
let one = 5

fun f() Int {
    let one = 1
    enum E(n Int) U8 = a(one)
    E.a.n
}
```

```core
static test.one Int = 5
static test.f.one Int = 1
static test.f.E.a.enum_data test.f.E.EnumData = test.f.E.EnumData(debug_name = "a", tag = 0, n = 1)

fun test.f() Int {
    test.f.E.a.enum_data.n
}
```

**Reading the data of an enum above the enum in the same block is an error**

The data can read a `let` that stands between the two, and no `let` can be read above its place.

```metall
fun f() void {
    let n = E.a.n
    let one = 1
    enum E(n Int) U8 = a(one)
}
```

```error
test.met:2:13: the data of `E.a` cannot be read above the declaration of `E`
    fun f() void {
        let n = E.a.n
                ^^^^^
        let one = 1
```

**The data of an enum in a block is an error if it reads a `mut`**

```metall
let one = 5

fun f() void {
    mut one = 1
    enum E(n Int) U8 = a(one)
}
```

```error
test.met:5:26: enum associated value must be a constant expression
        mut one = 1
        enum E(n Int) U8 = a(one)
                             ^^^
    }
```

**A constant of a type in a block reads the known `let` above it**

```metall
let one = 5

fun f() Int {
    let one = 1
    struct S {}
    let S.k = one
    S.k
}
```

```core
static test.one Int = 5
static test.f.one Int = 1
static test.f.S.k Int = 1

fun test.f() Int {
    test.f.S.k
}
```

**Reading a constant of a type above its place in the same block is an error**

```metall
fun f() Int {
    struct S {}
    let k = S.k
    let S.k = 1
    k
}
```

```error
test.met:3:13: unknown member: S.k
        struct S {}
        let k = S.k
                ^^^
        let S.k = 1
```

**A closure can leave its function if the values of all its captures are known**

```metall
fun triple() fun(Int) Int {
    let factor = 3
    fun[factor](n Int) Int { n * factor }
}
```

```core
static test.triple.factor Int = 3
static test.triple.value Int = 3

fun test.triple() fun(Int) Int {
    (test.triple.__fun_lit_0, Ptr<void>.null())
}

fun test.triple.__fun_lit_0(captures Ptr<void>, n Int) Int {
    n * test.triple.value
}
```

**A captured name with a known value can be a pattern**

```metall
fun f() void {
    let limit = 3
    let name = fun[limit](n Int) Str {
        when n {
            case limit: "limit"
            else: "other"
        }
    }
}
```

```error
```

**An index that is a captured name with a known value is checked against the length of the array**

```metall
fun f() void {
    let last = 3
    let get = fun[last](numbers [3]Int) Int { numbers[last] }
}
```

```error
test.met:3:47: index out of bounds: 3 is not below the length 3
        let last = 3
        let get = fun[last](numbers [3]Int) Int { numbers[last] }
                                                  ^^^^^^^^^^^^^
    }
```

**Functions with and without captures can stand in one array**

```metall
fun f(k Int) void {
    let both = [fun() Int { 1 }, fun[k]() Int { k }]
}
```

```core
fun test.f(k Int) void {
    let both [2]sync fun() Int = [(test.f.__fun_lit_0, Ptr<void>.null()), steps {
        mut captures test.f.Captures1 = test.f.Captures1(k = k)
        (test.f.__fun_lit_1, &mut captures)
    }]
}

fun test.f.__fun_lit_0(captures Ptr<void>) Int {
    1
}

fun test.f.__fun_lit_1(captures &mut test.f.Captures1) Int {
    captures.*.k
}
```

## Boxes

`@a.closure(..)` puts the captures of a function literal into the arena `@a`. So the closure can live as long as the
arena.

**A closure whose captures lie in an arena can leave its function**

`adder` returns a closure that remembers `base`. The arena holds the copy of `base`, and it comes from the caller.

```metall
fun adder(@a Arena, base Int) fun(Int) Int {
    @a.closure(fun[base](n Int) Int { base + n })
}
```

```core
fun test.adder(@a Arena, base Int) fun(Int) Int {
    steps {
        (test.adder.__fun_lit_0, @a.new(test.adder.Captures0(base = base)))
    }
}

fun test.adder.__fun_lit_0(captures &mut test.adder.Captures0, n Int) Int {
    captures.*.base + n
}
```

**A function literal without captures takes no memory from the arena**

The arena here is a field of what `choose` returns. `choose` is still called, because it can do more than return a value.

```metall
struct Tools {
    @a Arena
}

fun choose(tools Tools) Tools {
    tools
}

fun make(tools Tools) fun() Int {
    choose(tools).@a.closure(fun() Int { 3 })
}
```

```core
fun test.choose(tools test.Tools) test.Tools {
    tools
}

fun test.make(tools test.Tools) fun() Int {
    steps {
        _ = test.choose(tools).@a
        (test.make.__fun_lit_0, Ptr<void>.null())
    }
}

fun test.make.__fun_lit_0(captures Ptr<void>) Int {
    3
}
```

**The place of `@a.closure(..)` gives the types that the function literal leaves out**

The result of `scaler` says that `n` is an `Int` and that the closure returns an `Int`.

```metall
fun scaler(@a Arena, factor Int) fun(Int) Int {
    @a.closure(fun[factor](n) { n * factor })
}
```

```error
```

**`Arena.closure` without a call is an error**

A box is made from a function literal, and `box` could be called with any function.

```metall
fun f() void {
    let box = Arena.closure.<fun() Int>
}
```

```error
test.met:2:15: Arena.closure() requires a closure literal, e.g. fun[c]() Int { c.* }
    fun f() void {
        let box = Arena.closure.<fun() Int>
                  ^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

## Marks

`noescape` and `nostore` are a contract between a function and its callers. They stand on a parameter, and `noescape`
also stands on a result.

**`noescape` on a struct that has a reference in it is allowed**

`view` can hand out the reference in `v`, and that is what `noescape` forbids.

```metall
struct View { items []Int }

fun count(v noescape View) Int { v.items.len }
```

```error
```

**`noescape` on a struct that has only numbers in it is an error**

A `Point` points at nothing, so nothing can leave the function through it.

```metall
struct Point { x Int }

fun read(p noescape Point) Int { p.x }
```

```error
test.met:3:10: noescape is meaningless on a parameter that cannot carry a reference
    
    fun read(p noescape Point) Int { p.x }
             ^^^^^^^^^^^^^^^^
    
```

**`noescape` on a parameter of a function literal that is an `Int` is an error**

```metall
fun f() void {
    let double = fun(n noescape Int) Int { n * 2 }
}
```

```error
test.met:2:22: noescape is meaningless on a parameter that cannot carry a reference
    fun f() void {
        let double = fun(n noescape Int) Int { n * 2 }
                         ^^^^^^^^^^^^^^
    }
```

**`noescape` on a type parameter is allowed when the type argument is an `Int`**

The `noescape T` of `Button` makes sense, because a `T` can be a reference. The literal takes the mark over.

```metall
struct Button<T> { press fun(noescape T) Int }

fun f() void {
    let b = Button<Int>(fun(n) { n })
}
```

```error
```

**`nostore` on the result of a function is an error**

`nostore` is a promise about a parameter. A result has nothing that it could mean.

```metall
fun same(x &mut Int) nostore &mut Int { x }
```

```error
test.met:1:30: a result cannot be nostore
    fun same(x &mut Int) nostore &mut Int { x }
                                 ^^^^^^^^
    
```

**`nostore` on the result of a function type is an error, also behind `noescape`**

```metall
fun call(f fun(&mut Int) noescape nostore &mut Int) void {}
```

```error
test.met:1:43: a result cannot be nostore
    fun call(f fun(&mut Int) noescape nostore &mut Int) void {}
                                              ^^^^^^^^
    
```

**`nostore` on the result of a function literal is an error**

```metall
fun f() void {
    let same = fun(x &mut Int) nostore &mut Int { x }
}
```

```error
test.met:2:40: a result cannot be nostore
    fun f() void {
        let same = fun(x &mut Int) nostore &mut Int { x }
                                           ^^^^^^^^
    }
```

**`nostore` on the result of a method of a shape is an error**

```metall
shape Source {
    fun Source.get(s &Source) nostore &mut Int
}
```

```error
test.met:2:39: a result cannot be nostore
    shape Source {
        fun Source.get(s &Source) nostore &mut Int
                                          ^^^^^^^^
    }
```

**A struct that holds itself through an associated type is an error, also as a `noescape` parameter**

```metall
shape Source<Item> { fun Source.get(s &Source) Item }

struct Peek<S Source> { item S.Item }

struct Counter { peek Peek<Counter> }

fun Counter.get(c &Counter) Counter { c.* }

fun read(c noescape Counter) void {}
```

```error
test.met:5:18: recursive type Counter has infinite size; break the cycle with a reference (`&` or `?&`)
    
    struct Counter { peek Peek<Counter> }
                     ^^^^^^^^^^^^^^^^^^
    
```

**A function literal in a variable does not get `noescape` from the place it goes to later**

`read` is made in the first line, and its type says nothing about `noescape`. A literal that stands in the call itself
would get the mark.

```metall
fun call(f fun(noescape &Int) Int) void {}

fun f() void {
    let read = fun(x &Int) Int { x.* }
    call(read)
}
```

```error
test.met:5:10: type mismatch: expected fun(noescape &Int) Int, got sync fun(&Int) Int
        let read = fun(x &Int) Int { x.* }
        call(read)
             ^^^^
    }
```

**A function literal takes `noescape` from a parameter that has a type parameter in it**

The literal gives the `T`, and `call` gives the `noescape`.

```metall
fun call<T>(f fun(noescape &T) Int) void {}

fun f() void {
    call(fun(x &Int) Int { x.* })
}
```

```error
```

**An array of a function with `noescape` and one without it promises nothing**

A caller of `readers[0]` does not know which of the two functions it gets.

```metall
fun peek(x noescape &Int) Int { x.* }

fun read(x &Int) Int { x.* }

fun f() void {
    let readers = [peek, read]
    let first fun(noescape &Int) Int = readers[0]
}
```

```error
test.met:7:40: type mismatch: expected fun(noescape &Int) Int, got sync fun(&Int) Int
        let readers = [peek, read]
        let first fun(noescape &Int) Int = readers[0]
                                           ^^^^^^^^^^
    }
```

## `sync`

**A `<T>` cannot be the argument of a `<sync T>`**

`run` works for every type. So its `x` can be a `&Int`, and `send` does not take one.

```metall
fun send<sync T>(x T) void {}

fun run<T>(x T) void {
    send(x)
}
```

```error
test.met:4:5: type argument T must be sync, got T
    fun run<T>(x T) void {
        send(x)
        ^^^^^^^
    }
```

**The `S.Item` of a shape with a `sync Item` can be the argument of a `<sync T>`**

Every type that satisfies `Source` has a `sync` item. So `source.get()` can go to `send`.

```metall
shape Source<sync Item> {
    fun Source.get(s &Source) Item
}

fun send<sync T>(x T) void {}

fun send_from<S Source>(source &S) void {
    send(source.get())
}
```

```error
```

**A type that gives a `&Int` for the `sync Item` of a shape does not satisfy the shape**

`View.get` returns a `&Int`, and another thread can change the `Int` behind it.

```metall
shape Source<sync Item> {
    fun Source.get(s &Source) Item
}

struct View { n &Int }

fun View.get(v &View) &Int { v.n }

fun read<S Source>(source &S) void {}

fun f(view &View) void {
    read(view)
}
```

```error
test.met:12:5: type argument Item must be sync, got &Int
    fun f(view &View) void {
        read(view)
        ^^^^^^^^^^
    }
```

**A type argument that is not `sync` and does not satisfy the shape is reported because of `sync`**

```metall
shape Close {
    fun Close.close(c Close) void
}

fun send<sync T Close>(x T) void {}

fun f(n &Int) void {
    send(n)
}
```

```error
test.met:8:5: type argument T must be sync, got &Int
    fun f(n &Int) void {
        send(n)
        ^^^^^^^
    }
```

**A struct that holds itself through an associated type is an error, also as the argument of a `<sync T>`**

`Counter.get` returns a `Node`. So the `item` of a `Peek<Counter>` is a `Node`, and `Node` holds a `Node`.

```metall
shape Source<Item> {
    fun Source.get(s &Source) Item
}

struct Peek<S Source> { item S.Item }

struct Counter { n Int }

fun Counter.get(c &Counter) Node { panic("empty") }

struct Node { next Peek<Counter> }

struct Shared<sync T> { value T }

struct Holder { node Shared<Node> }
```

```error
test.met:11:15: recursive type Node has infinite size; break the cycle with a reference (`&` or `?&`)
    
    struct Node { next Peek<Counter> }
                  ^^^^^^^^^^^^^^^^^^
```

**An `unsync` function cannot be the argument of a `<sync T>`**

```metall
unsync fun read() Int { 1 }

fun send<sync T>(x T) void {}

fun f() void {
    send(read)
}
```

```error
test.met:6:5: type argument T must be sync, got fun() Int
    fun f() void {
        send(read)
        ^^^^^^^^^^
    }
```

**An `unsync` struct cannot be the argument of a `<sync T>`, although all of its fields are `sync`**

```metall
unsync struct Handle { id Int }

fun send<sync T>(x T) void {}

fun f(handle Handle) void {
    send(handle)
}
```

```error
test.met:6:5: type argument T must be sync, got Handle
    fun f(handle Handle) void {
        send(handle)
        ^^^^^^^^^^^^
    }
```

**A function literal that captures a `T` cannot go to a `sync fun`**

`later` works for every type. So `x` can be a reference to something that another thread changes.

```metall
fun run(f sync fun() void) void {}

fun later<T>(x T) void {
    run(fun[x]() void {})
}
```

```error
test.met:4:13: capture `x` keeps this function from being sync: a sync function captures only sync values, by value
    fun later<T>(x T) void {
        run(fun[x]() void {})
                ^
    }
```

**A function literal that captures the `T` of a `<sync T>` can go to a `sync fun`**

```metall
fun run(f sync fun() void) void {}

fun later<sync T>(x T) void {
    run(fun[x]() void {})
}
```

```error
```

**A capture that is not `sync` is an error, also if the literal gives the `T` of a `sync fun() T`**

```metall
fun spawn<T>(f sync fun() T) void {}

fun f(n &Int) void {
    spawn(fun[n]() Int { n.* })
}
```

```error
test.met:4:15: capture `n` keeps this function from being sync: a sync function captures only sync values, by value
    fun f(n &Int) void {
        spawn(fun[n]() Int { n.* })
                  ^
    }
```

**An `unsync` function literal with a capture that is not `sync` is a type mismatch where a `sync fun` is wanted**

The word `unsync` is in the way first, so the capture is not to blame.

```metall
fun run(f sync fun() Int) void {}

fun f(n &Int) void {
    run(unsync fun[n]() Int { n.* })
}
```

```error
test.met:4:9: type mismatch: expected sync fun() Int, got fun() Int
    fun f(n &Int) void {
        run(unsync fun[n]() Int { n.* })
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

## Constants

**A constant is a static, and every use refers to it**

```metall
let limit = 10

fun f() Int {
    limit
}
```

```core
static test.limit Int = 10

fun test.f() Int {
    test.limit
}
```

**A constant holds the value of its expression**

```metall
let a = 1 + 2 * 3
let b = I8(-7) >> 1
let c = "x" == "y" or not (a < 7)
```

```core
static test.a Int = 7
static test.b I8 = -4
static test.c Bool = true
```

**A constant of the type `F32` is calculated with `F32` numbers**

No `F32` lies between `16777216.0` and `16777218.0`, so each addition rounds back down.

```metall
let a F32 = 16777216.0 + 1.0 + 1.0
let b Float = 16777216.0 + 1.0 + 1.0
```

```core
static test.a F32 = 1.6777216e+07
static test.b Float = 1.6777218e+07
```

**A constant that is built from another one has a copy of its value**

```metall
struct Point { x Int  y Int }

struct Line { from Point  to Point }

let start = Point(1, 2)
let line = Line(start, Point(start.x, 5))
```

```core
static test.start test.Point = test.Point(x = 1, y = 2)
static test.line test.Line = test.Line(from = test.Point(x = 1, y = 2), to = test.Point(x = 1, y = 5))
```

**A constant with named arguments in another order is allowed**

```metall
struct Point { x Int  y Int }

let point = Point(y = 1 + 1, x = 2 + 3)
```

```core
static test.point test.Point = test.Point(x = 5, y = 2)
```

**A constant can refer to another one, and to a field of it**

```metall
struct Point { x Int  y Int }

let point = Point(1, 2)
let all = &point
let y = &all.y
```

```core
static test.point test.Point = test.Point(x = 1, y = 2)
static test.all &test.Point = &test.point
static test.y &Int = &test.point.y
```

**A reference to a value in a constant refers to a static of its own**

```metall
let five = &5
```

```core
static test.five.value Int = 5
static test.five &Int = &test.five.value
```

**A constant can be read through a reference with `.*`**

```metall
let a = 5
let b = &a
let c = b.*
```

```core
static test.a Int = 5
static test.b &Int = &test.a
static test.c Int = 5
```

**A constant can be an `if`, and has the value of the side that is taken**

```metall
let is_small = false
let size = if is_small { 1 } else { 2 }
```

```core
static test.is_small Bool = false
static test.size Int = 2
```

**An `if` in a constant can divide by zero in the side that is not taken**

```metall
let count = 0
let share = if count > 0 { 100 / count } else { 100 }
```

```core
static test.count Int = 0
static test.share Int = 100
```

**A constant can be a `when` with conditions**

```metall
let size = 5
let kind = when {
    case size < 3: 1
    case size < 6: 2
    else: 3
}
```

```core
static test.size Int = 5
static test.kind Int = 2
```

**A constant can be a `when` with a subject**

```metall
let size = 5
let kind = when size + 1 {
    case 5: 1
    case 6..9 if size > 5: 2
    case 6..9: 3
    else: 4
}
```

```core
static test.size Int = 5
static test.kind Int = 3
```

**A `case` in a constant can have braces around its expression**

```metall
let size = when 5 {
    case 5: { 1 }
    else: { 2 }
}
```

```core
static test.size Int = 1
```

**A constant is an error if a side of its `if` has more than an expression**

```metall
let a = if true {
    let b = 1
    b
} else {
    2
}
```

```error
test.met:1:9: module-level constant must be a constant expression
    let a = if true {
            ^
        let b = 1
        b
    } else {
        2
    }
    ^
    
```

**An overflow in a constant is an error, even if nothing uses the constant**

```metall
let a = I8(100) + I8(100)
```

```error
test.met:1:9: integer overflow: 200 does not fit I8
    let a = I8(100) + I8(100)
            ^^^^^^^^^^^^^^^^^
    
```

**An overflow of more than 128 bits is an error with both numbers**

```metall
let a = U128.max_value + 1
```

```error
test.met:1:9: integer overflow: 340282366920938463463374607431768211455 + 1
    let a = U128.max_value + 1
            ^^^^^^^^^^^^^^^^^^
    
```

**A division by zero in a constant is an error**

```metall
let a = 1 / 0
```

```error
test.met:1:9: division by zero
    let a = 1 / 0
            ^^^^^
    
```

**A division of a float by zero in a constant is infinite**

```metall
let a = 1.0 / 0.0
let b F32 = -1.0 / 0.0
```

```core
static test.a Float = Float.from_bits(0x7ff0000000000000)
static test.b F32 = F32.from_bits(0xff800000)
```

**A `-x` of a float in a constant has the other sign**

```metall
let a = 1.5
let b = -a
```

```core
static test.a Float = 1.5
static test.b Float = -1.5
```

**A shift in a constant by the width of its type is an error**

```metall
let a = U8(1) << 8
```

```error
test.met:1:9: shift out of range: 8 is not below the 8 bits of U8
    let a = U8(1) << 8
            ^^^^^^^^^^
    
```

**A sum of runes in a constant that is no rune is an error**

```metall
let a = '\u{D7FF}' + '\x01'
```

```error
test.met:1:9: illegal rune: 55296
    let a = '\u{D7FF}' + '\x01'
            ^^^^^^^^^^^^^^^^^^^
    
```

**A constant that never gets a value is an error**

```metall
let a = panic("no")
```

```error
test.met:1:9: module-level constant must be a constant expression
    let a = panic("no")
            ^^^^^^^^^^^
    
```

**A `return` in the value of a constant is an error**

```metall
let a = {
    return 1
}
```

```error
test.met:2:5: return outside of a function
    let a = {
        return 1
        ^^^^^^^^
    }
```

**A default can use a constant, and every call gets the value**

```metall
let limit = 10

fun f(a Int = limit + 1) void {
    f()
}
```

```core
static test.limit Int = 10

fun test.f(a Int) void {
    test.f(11)
}
```

**A default that uses a later constant is an error**

```metall
fun f(a Int = limit) void {}

let limit = 10
```

```error
test.met:1:15: unknown identifier: limit
    fun f(a Int = limit) void {}
                  ^^^^^
    
```

**An assignment to a constant is an error**

```metall
struct Point { x Int }

let Point.start = Point(1)

fun f() void {
    Point.start = Point(2)
}
```

```error
test.met:6:5: cannot assign to immutable Point.start
    fun f() void {
        Point.start = Point(2)
        ^^^^^^^^^^^
    }
```

**A `&mut` to a constant is an error**

```metall
let limit = 10

fun f() void {
    let a = &mut limit
}
```

```error
test.met:4:18: cannot borrow limit mutably: it is immutable
    fun f() void {
        let a = &mut limit
                     ^^^^^
    }
```

**A constant of a type that is read through a value is an error**

```metall
struct Point {}

let Point.size = 7

fun f(p Point) Int {
    p.size
}
```

```error
test.met:6:5: cannot read the constant `Point.size` through a value
    fun f(p Point) Int {
        p.size
        ^^^^^^
    }
```

**A constant for a type that does not exist is an error**

```metall
let Point.size = 2
```

```error
test.met:1:5: constant owner type not found: Point
    let Point.size = 2
        ^^^^^^^^^^
    
```

**A type argument behind a constant is an error**

```metall
let limit = 10

fun f() Int {
    limit.<Int>
}
```

```error
test.met:4:5: limit does not take type arguments
    fun f() Int {
        limit.<Int>
        ^^^^^^^^^^^
    }
```

**A constant without `pub` cannot be used in another module**

```metall
use lib

fun f() Int {
    lib.Point.size
}
```

```error
test.met:4:15: lib.Point.size is not public
    fun f() Int {
        lib.Point.size
                  ^^^^
    }
```

```module.lib
pub struct Point {}

let Point.size = 2
```

**A constant cannot take the value of another one if the value cannot be copied**

```metall
nocopy struct Conn {
    fd Int
}

let a = Conn(1)
let b = a
```

```error
test.met:6:9: cannot copy value of nocopy type test.Conn
    let a = Conn(1)
    let b = a
            ^
    
```

**A constant can read a number out of an element that cannot be copied**

```metall
nocopy struct Conn {
    fd Int
}

let xs = [Conn(1), Conn(2)][..]
let n = xs[1].fd
```

```core
static test.xs.value [2]test.Conn = [test.Conn(fd = 1), test.Conn(fd = 2)]
static test.xs []test.Conn = test.xs.value[0..2]
static test.n Int = 2
```

**A constant can read a number out of another one that cannot be copied**

```metall
nocopy struct Conn {
    fd Int
}

let shared = Conn(2)
let n = (&shared).fd
let m = [shared.fd, 5][0]
```

```core
static test.shared test.Conn = test.Conn(fd = 2)
static test.n Int = 2
static test.m Int = 2
```

## Constants in a function

**An index that is a `let` is an error if its value is not below the length**

```metall
fun f(a [3]Int) Int {
    let i = 2 + 3
    a[i]
}
```

```error
test.met:3:5: index out of bounds: 5 is not below the length 3
        let i = 2 + 3
        a[i]
        ^^^^
    }
```

**A bound that is a `let` is an error if its value is above the length**

```metall
fun f(a [3]Int) void {
    let n = 4
    let b = a[1..n]
}
```

```error
test.met:3:13: slice out of bounds: 1..4 of the length 3
        let n = 4
        let b = a[1..n]
                ^^^^^^^
    }
```

**An index that is a field of a `let` is an error if its value is not below the length**

```metall
struct Point {
    x Int
}

fun f(a [3]Int) Int {
    let p = Point(5)
    a[p.x]
}
```

```error
test.met:7:5: index out of bounds: 5 is not below the length 3
        let p = Point(5)
        a[p.x]
        ^^^^^^
    }
```

**An index that is the length of a longer array is an error**

```metall
fun f(a [3]Int) Int {
    let b = [1, 2, 3, 4, 5]
    a[b.len]
}
```

```error
test.met:3:5: index out of bounds: 5 is not below the length 3
        let b = [1, 2, 3, 4, 5]
        a[b.len]
        ^^^^^^^^
    }
```

**An index that is an `if` is an error if the side that is taken is not below the length**

```metall
fun f(a [3]Int) Int {
    let is_last = true
    let i = if is_last { 5 } else { 2 }
    a[i]
}
```

```error
test.met:4:5: index out of bounds: 5 is not below the length 3
        let i = if is_last { 5 } else { 2 }
        a[i]
        ^^^^
    }
```

**An overflow in a `let` of a function is an error, even if nothing uses the `let`**

```metall
fun f() void {
    let k = 9223372036854775807 + 1
}
```

```error
test.met:2:13: integer overflow: 9223372036854775808 does not fit Int
    fun f() void {
        let k = 9223372036854775807 + 1
                ^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A `-` in front of a `let` that is the smallest `Int` is an error in another `let`**

```metall
fun f() void {
    let n = Int.min_value
    let k = -n
}
```

```error
test.met:3:13: integer overflow: 9223372036854775808 does not fit Int
        let n = Int.min_value
        let k = -n
                ^^
    }
```

**A division by a `let` that is 0 is an error in another `let`**

```metall
fun f() void {
    let n = 0
    let k = 5 / n
}
```

```error
test.met:3:13: division by zero
        let n = 0
        let k = 5 / n
                ^^^^^
    }
```

**A shift by a `let` that is the width of the type is an error in another `let`**

```metall
fun f() void {
    let n = 64
    let k = 1 << n
}
```

```error
test.met:3:13: shift out of range: 64 is not below the 64 bits of Int
        let n = 64
        let k = 1 << n
                ^^^^^^
    }
```

**An index that is a `let` in the body of a loop is an error if it is not below the length**

```metall
fun f(a [3]Int) void {
    for i in 0..2 {
        let k = 5
        let b = a[k]
    }
}
```

```error
test.met:4:17: index out of bounds: 5 is not below the length 3
            let k = 5
            let b = a[k]
                    ^^^^
        }
```

**An index that is a `let` in a `defer` is an error if it is not below the length**

```metall
fun f(a [3]Int) void {
    defer {
        let k = 5
        let b = a[k]
    }
}
```

```error
test.met:4:17: index out of bounds: 5 is not below the length 3
            let k = 5
            let b = a[k]
                    ^^^^
        }
```

**A `mut` with the name of an outer `let` does not have its value**

```metall
fun f(a [3]Int) Int {
    let k = 5
    if true {
        mut k = 2
        return a[k]
    }
    0
}
```

```error
```

**An index that is a `mut` is only checked when the program runs**

```metall
fun f(a [3]Int) Int {
    let i = 5
    mut j = i
    a[j]
}
```

```error
```

**An overflow in a `mut` is only checked when the program runs**

```metall
fun f() void {
    mut k = 9223372036854775807 + 1
}
```

```error
```

**A `let` with a known value is a static, and every use refers to it**

```metall
fun f(n Int) void {
    let x = 1
    let a = [2, 3]
    let r = &x
    let s = a[..]
    let y = x + a[n]
}
```

```core
static test.f.x Int = 1
static test.f.a [2]Int = [2, 3]
static test.f.r &Int = &test.f.x
static test.f.s []Int = test.f.a[0..2]

fun test.f(n Int) void {
    let y Int = test.f.x + test.f.a[n]
}
```

**A `let` whose value comes from a parameter stays a local**

```metall
fun f(n Int) void {
    let x = n
    let r = &x
}
```

```core
fun test.f(n Int) void {
    let x Int = n
    let r &Int = &x
}
```

**A known `let` of a `nocopy` type stays a local**

`close` takes the `Conn` over. Nothing can be moved out of a constant.

```metall
nocopy struct Conn {
    fd Int
}

fun close(c Conn) void {}

fun f() void {
    let conn = Conn(3)
    close(conn)
}
```

```core
fun test.close(c test.Conn) void {
}

fun test.f() void {
    let conn test.Conn = test.Conn(fd = 3)
    test.close(conn)
}
```

**Two known `let`s with the same name in two blocks are two statics**

```metall
fun f(is_small Bool) &Int {
    let limit = 100
    if is_small {
        let limit = 10
        return &limit
    }
    &limit
}
```

```core
static test.f.limit Int = 100
static test.f.limit@2 Int = 10

fun test.f(is_small Bool) &Int {
    if is_small {
        return &test.f.limit@2
    } else void
    &test.f.limit
}
```

**A known `let` in a generic function is one static for all instances**

```metall mono
fun limit<T>(x T) &Int {
    let max = 100
    &max
}

fun f() void {
    let a = limit(1)
    let b = limit("a")
}
```

```core
static test.limit.max Int = 100

fun test.f() void {
    let a &Int = test.limit<Int>(1)
    let b &Int = test.limit<Str>("a")
}

fun test.limit<Int>(x Int) &Int {
    &test.limit.max
}

fun test.limit<Str>(x Str) &Int {
    &test.limit.max
}
```

**A known `let` with a wider type than its value is a static of the wider type**

```metall
enum AppErr U32
enum IOErr AppErr = broken

fun f() &AppErr {
    let failure AppErr = IOErr.broken
    &failure
}
```

```core
static test.f.failure test.AppErr = test.IOErr.broken

fun test.f() &test.AppErr {
    &test.f.failure
}
```

**A slice of a new array refers to a constant, also if an element is a `let` of the function**

```metall
fun f() void {
    let x = 1
    let a = [x, 2][..]
}
```

```core
static test.f.x Int = 1
static test.f.value [2]Int = [1, 2]
static test.f.a []Int = test.f.value[0..2]

fun test.f() void {
}
```

**A `&` of a new value in a function refers to a constant, and a `&mut` does not**

```metall
fun f() void {
    let r = &5
    let w = &mut 6
}
```

```core
static test.f.value Int = 5
static test.f.r &Int = &test.f.value

fun test.f() void {
    let w &mut Int = &mut 6
}
```

**A `let` of the function can be a pattern**

```metall
fun f(x Int) Bool {
    let one = 1
    when x {
        case one: true
        else: false
    }
}
```

```core
static test.f.one Int = 1

fun test.f(x Int) Bool {
    steps {
        let subject Int = x
        if subject == 1 {
            true
        } else {
            false
        }
    }
}
```

**A slice of a new array with a `let` of the function in it can be a pattern**

```metall
fun f(a []Int) Bool {
    let x = 1
    when a {
        case [x, 2][..]: true
        else: false
    }
}
```

```error
```

**A field behind a `&` of a new struct can be a pattern**

```metall
struct Point {
    x Int
    y Int
}

fun f(n Int) Bool {
    when n {
        case (&Point(1, 2)).y: true
        else: false
    }
}
```

```error
```

**A `let` of the function around a nested function does not change the values in it**

```metall
struct Size {
    w Int
    h Int
}

fun f() void {
    let k = 5
    if true {
        fun sizes() []Size {
            [Size(h = 1 + 1, w = 2 + 1)][..]
        }
    }
}
```

```core
static test.f.k Int = 5
static test.f.sizes.value [1]test.Size = [test.Size(w = 3, h = 2)]

fun test.f() void {
    if true {
    } else void
}

fun test.f.sizes() []test.Size {
    test.f.sizes.value[..]
}
```

**A slice of a new array can hold the data of an enum behind a reference**

```metall
enum Color U8 = red = 2

struct P {
    c Color
}

fun f() []U8 {
    [(&P(Color.red)).c.tag][..]
}
```

```core
static test.f.value test.P = test.P(c = test.Color.red)
static test.Color.red.enum_data test.Color.EnumData = test.Color.EnumData(debug_name = "red", tag = 2)
static test.f.value@2 [1]U8 = [2]

fun test.f() []U8 {
    test.f.value@2[..]
}
```

**A slice of a new array cannot have the same value in every element if the value cannot be copied**

```metall
nocopy struct Conn {
    fd Int
}

fun f() []Conn {
    [3 of Conn(1)][..]
}
```

```error
test.met:6:5: cannot fill an array with nocopy type test.Conn; use unsafe [N uninit T] and set each element
    fun f() []Conn {
        [3 of Conn(1)][..]
        ^^^^^^^^^^^^^^
    }
```

**A slice of a new array can have the same union in every element if what it holds can be copied**

```metall
nocopy struct Conn {
    fd Int
}

union Outcome<T, E> = T | E

fun f() []Outcome<Conn, Int> {
    [3 of Outcome<Conn, Int>(7)][..]
}
```

```core
static test.f.value [3]test.Outcome<test.Conn, Int> = [3 of test.Outcome<test.Conn, Int>(7)]

fun test.f() []test.Outcome<test.Conn, Int> {
    test.f.value[..]
}
```

**A slice of a new array can have a `None` in every element if the other variant cannot be copied**

```metall
nocopy struct Conn {
    fd Int
}

fun f() []Option<Conn> {
    [3 of Option<Conn>(None())][..]
}
```

```core
static test.f.value [3]Option<test.Conn> = [3 of Option<test.Conn>(None())]

fun test.f() []Option<test.Conn> {
    test.f.value[..]
}
```

**A `let` with a known value of a generic type is one static for each instance**

`f` runs twice for `Int`, and both runs refer to the same static.

```metall mono
fun none_of<T>() &?T {
    let none ?T = None()
    &none
}

fun f() void {
    let a = none_of.<Int>()
    let b = none_of.<Int>()
    let c = none_of.<Str>()
}
```

```core
static test.none_of.none<Int> Option<Int> = Option<Int>(None())
static test.none_of.none<Str> Option<Str> = Option<Str>(None())

fun test.f() void {
    let a &Option<Int> = test.none_of<Int>()
    let b &Option<Int> = test.none_of<Int>()
    let c &Option<Str> = test.none_of<Str>()
}

fun test.none_of<Int>() &Option<Int> {
    &test.none_of.none<Int>
}

fun test.none_of<Str>() &Option<Str> {
    &test.none_of.none<Str>
}
```

**A function literal refers to the static of the instance around it**

```metall mono
fun f<T>() ?T {
    let none ?T = None()
    let get = fun() ?T { none }
    get()
}

fun g() void {
    _ = f.<Int>()
}
```

```core
static test.f.get<Int> sync fun() Option<Int> = (test.f.__fun_lit_0<Int>, Ptr<void>.null())
static test.f.none<Int> Option<Int> = Option<Int>(None())

fun test.g() void {
    _ = test.f<Int>()
}

fun test.f<Int>() Option<Int> {
    test.f.get<Int>()
}

fun test.f.__fun_lit_0<Int>(captures Ptr<void>) Option<Int> {
    test.f.none<Int>
}
```

**A static of an instance refers to another static of the same instance**

```metall mono
fun f<T>() &&?T {
    let r = &Option<T>(None())
    &r
}

fun g() void {
    let r = f.<Int>()
}
```

```core
static test.f.value<Int> Option<Int> = Option<Int>(None())
static test.f.r<Int> &Option<Int> = &test.f.value<Int>

fun test.g() void {
    let r &&Option<Int> = test.f<Int>()
}

fun test.f<Int>() &&Option<Int> {
    &test.f.r<Int>
}
```

**A `let` that no instance uses is no static after `mono`**

```metall mono
fun f<T>() void {
    let none ?T = None()
}

fun g() void {
    f.<Int>()
}
```

```core
fun test.g() void {
    test.f<Int>()
}

fun test.f<Int>() void {
}
```

**An array in a generic function can have a `None` in every element, also if the other variant cannot be copied**

```metall mono
nocopy struct Conn {
    fd Int
}

fun f<T>() []?T {
    let xs = [3 of Option<T>(None())]
    xs[..]
}

fun g() void {
    let xs = f.<Conn>()
}
```

```core
static test.f.xs<test.Conn> [3]Option<test.Conn> = [3 of Option<test.Conn>(None())]

fun test.g() void {
    let xs []Option<test.Conn> = test.f<test.Conn>()
}

fun test.f<test.Conn>() []Option<test.Conn> {
    test.f.xs<test.Conn>[..]
}
```

**An array in a generic function cannot have the same value in every element if the value cannot be copied**

```metall
nocopy struct Box<T> {
    item ?T
}

fun f<T>() void {
    let xs = &[3 of Box<T>(None())]
}
```

```error
test.met:6:15: cannot fill an array with nocopy type test.Box<T>; use unsafe [N uninit T] and set each element
    fun f<T>() void {
        let xs = &[3 of Box<T>(None())]
                  ^^^^^^^^^^^^^^^^^^^^^
    }
```

## Constants in code that never runs

**A condition that divides by zero is an error if the compiler knows its values**

```metall
fun f() void {
    let n = 0
    if 10 / n > 1 {}
}
```

```error
test.met:3:8: division by zero
        let n = 0
        if 10 / n > 1 {}
           ^^^^^^
    }
```

**An index that is not below the length is allowed behind an `if` whose condition is known and false**

```metall
fun f(a [3]Int) void {
    let n = 0
    if n > 0 {
        let last = a[n - 1]
    }
}
```

```error
```

**An index that is not below the length is allowed in the `else` of an `if` whose condition is known and true**

```metall
fun f(a [3]Int) Int {
    if true {
        a[2]
    } else {
        a[4]
    }
}
```

```error
```

**An index that is not below the length is allowed behind an `if` if one side of an `and` is known and false**

```metall
let debug = false

fun f(a [3]Int, x Int) void {
    if debug and x > 1 {
        let b = a[5]
    }
    if x > 1 and debug {
        let c = a[6]
    }
}
```

```error
```

**An index that is not below the length is allowed in the `else` of an `if` whose condition is the `not` of a known `false`**

```metall
let debug = false

fun f(a [3]Int, x Int) Int {
    if not (debug and x > 1) {
        a[2]
    } else {
        a[4]
    }
}
```

```error
```

**An index that is not below the length is allowed in the body of a `for` whose condition is known and false**

```metall
fun f(a [3]Int) void {
    let n = 0
    for n > 0 {
        let last = a[n - 1]
    }
}
```

```error
```

**An index that is not below the length is an error behind an `if` whose condition is not known**

```metall
fun f(a [3]Int, n Int) void {
    if n > 5 {
        let b = a[5]
    }
}
```

```error
test.met:3:17: index out of bounds: 5 is not below the length 3
        if n > 5 {
            let b = a[5]
                    ^^^^
        }
```

**An index that is not below the length is allowed behind a known and false `if` in a generic function, also if the known value holds a function that depends on a type parameter**

```metall
struct Op {
    is_on Bool
    run fun() Int
}

fun f<T>(t T, a [3]Int) void {
    fun one() Int { 1 }
    let op = Op(false, one)
    if op.is_on {
        let b = a[5]
    }
}
```

```error
```

**An index that is not below the length is an error behind the end of an `if` that never runs**

```metall
fun f(a [3]Int) void {
    if false {
        let b = a[4]
    }
    let c = a[5]
}
```

```error
test.met:5:13: index out of bounds: 5 is not below the length 3
        }
        let c = a[5]
                ^^^^
    }
```

**An index that is not below the length is allowed on the right side of an `and` if the left side is known and false**

```metall
fun f(a [3]Int) Bool {
    let n = 0
    n > 0 and a[n - 1] > 1
}
```

```error
```

**An index that is not below the length is allowed everywhere in a chain of `and` behind a known `false`**

```metall
fun f(a [3]Int) Bool {
    let n = 0
    n > 0 and a[n - 1] > 1 and a[n - 1] < 9
}
```

```error
```

**An index that is not below the length is allowed on the right side of an `or` if the left side is known and true**

```metall
fun f(a [3]Int) Bool {
    let n = 0
    n == 0 or a[n - 1] > 1
}
```

```error
```

**An index that is not below the length is allowed in the cases of a `when` that are never taken**

```metall
fun f(a [3]Int) Int {
    let n = 1
    when {
        case n > 3: a[3]
        case n > 0: a[0]
        case n > -1: a[4]
        else: a[5]
    }
}
```

```error
```

**An index that is not below the length is allowed in the cases of a `when` that do not have the subject**

```metall
fun f(a [3]Int) Int {
    let n = 1
    when n {
        case 3..=5: a[n + 2]
        case 6 if a[6] > 0: 6
        case 1 if n > 1: a[7]
        case 1: a[0]
        else: a[8]
    }
}
```

```error
```

**An index that is not below the length is allowed in a case of a `match` whose `if` is known and false**

```metall
fun f(o ?Int, a [3]Int) Int {
    let debug = false
    match o {
        case Int n if debug: a[9]
        case Int n: n
        case None: 0
    }
}
```

```error
```

**An index that is not below the length is allowed in the cases of a `match` that do not take the known value**

```metall
enum Mode U8 = fast | slow | off

fun f(a [3]Int) Int {
    let mode = Mode.fast
    match mode {
        case Mode.slow if a[6] > 0: 6
        case Mode.slow: a[7]
        case Mode.fast: a[0]
        else: a[8]
    }
}
```

```error
```

**An index that is not below the length is an error in the case of a `match` that takes the known value**

```metall
enum Mode U8 = fast | slow

fun f(a [3]Int) Int {
    let mode = Mode.slow
    match mode {
        case Mode.fast: a[0]
        case Mode.slow: a[7]
    }
}
```

```error
test.met:7:25: index out of bounds: 7 is not below the length 3
            case Mode.fast: a[0]
            case Mode.slow: a[7]
                            ^^^^
        }
```

**An index that is not below the length is an error in every case of a `match` on a value that is not known**

```metall
enum Mode U8 = fast | slow

fun f(a [3]Int, mode Mode) Int {
    match mode {
        case Mode.fast: a[0]
        case Mode.slow: a[7]
    }
}
```

```error
test.met:6:25: index out of bounds: 7 is not below the length 3
            case Mode.fast: a[0]
            case Mode.slow: a[7]
                            ^^^^
        }
```

**An index that is not below the length is an error behind the end of a `match` with a case that never runs**

```metall
fun f(a [3]Int) void {
    let o ?Int = 1
    match o {
        case Int: {}
        case None:
            let b = a[4]
    }
    let c = a[5]
}
```

```error
test.met:8:13: index out of bounds: 5 is not below the length 3
        }
        let c = a[5]
                ^^^^
    }
```

**An index that is not below the length is allowed in the cases of a `match` that do not take what a known reference points at**

```metall
fun f(a [3]Int) Int {
    let o ?Int = None()
    let r = &o
    match r {
        case Int &n: a[7]
        case None: a[0]
    }
}
```

```error
```

**An index that is not below the length is allowed in a case for another variant of an enum in a known union**

```metall
enum Mode U8 = fast | slow

fun f(a [3]Int) Int {
    let o ?Mode = Mode.slow
    match o {
        case Mode.fast: a[7]
        case Mode: a[0]
        case None: a[8]
    }
}
```

```error
```

**An index that is not below the length is allowed in a case that never runs, also if another case gives it its type**

```metall
enum Mode U8 = fast | slow

fun f(a [3]Int, n U8) U8 {
    let mode = Mode.fast
    let r = match mode {
        case Mode.slow:
            let b = a[7]
            5
        case Mode.fast: n
    }
    r
}
```

```error
```

**A bound that is above the length is allowed in code that never runs**

```metall
fun f(a [3]Int) void {
    if false {
        let b = a[2..4]
    }
}
```

```error
```

**An index that is not below the length is allowed in a function that is declared in code that never runs**

```metall
fun f() void {
    if false {
        fun outer(a [3]Int) Int {
            fun inner(b [2]Int) Int { b[2] }
            a[3] + inner([1, 2])
        }
    }
}
```

```error
```

**A `let` that divides by zero is allowed in code that never runs**

```metall
fun f() void {
    let n = 0
    if n > 0 {
        let k = 10 / n
    }
}
```

```error
```

**A `let` that divides by zero cannot be a pattern in code that never runs**

```metall
fun f(key Int) void {
    let n = 0
    if n > 0 {
        let k = 10 / n
        when key {
            case k: return void
            else: {}
        }
    }
}
```

```error
test.met:6:18: when pattern must be a constant
            when key {
                case k: return void
                     ^
                else: {}
```

**A slice of a new array that divides by zero is allowed in code that never runs**

```metall
fun f() void {
    if false {
        let a = [10 / 0, 2][..]
    }
}
```

```error
```

**A slice of a new array with an element outside of a constant slice is allowed in code that never runs**

```metall
let s = [1, 2][..]

fun f() void {
    if false {
        let a = [s[7], 2][..]
    }
}
```

```error
```

**A `let` in code that never runs can be a pattern**

```metall
fun f(key Int) void {
    let has_keys = false
    if has_keys {
        let codes = [27, 100 + 13]
        let quit = codes[codes.len - 1]
        when key {
            case quit: return void
            else: {}
        }
    }
}
```

```core
static test.f.has_keys Bool = false
static test.f.codes [2]Int = [27, 113]
static test.f.quit Int = 113

fun test.f(key Int) void {
    if test.f.has_keys {
        steps {
            let subject Int = key
            if subject == 113 {
                return void
            } else {
                {
                }
            }
        }
    } else void
}
```

## References

**A new value behind a `&` gets its type from what the wanted reference points at**

```metall
struct Box<T> {
    v T
}

let number &U8 = &1
let box &Box<U8> = &Box(1)
let array &[2]U8 = &[1, 2]
let empty &[]U8 = &[]
let maybe_ref ?&U8 = &1
let some &?U8 = &1
let none &?U8 = &None()

fun f() void {
    let writable &mut U8 = &mut 1
    let closure &fun(Int) Int = &fun(n) { n + 1 }
}
```

```core
static test.number.value U8 = 1
static test.number &U8 = &test.number.value
static test.box.value test.Box<U8> = test.Box<U8>(v = 1)
static test.box &test.Box<U8> = &test.box.value
static test.array.value [2]U8 = [1, 2]
static test.array &[2]U8 = &test.array.value
static test.empty.value []U8 = []
static test.empty &[]U8 = &test.empty.value
static test.maybe_ref.value U8 = 1
static test.maybe_ref Option<&U8> = Option<&U8>(&test.maybe_ref.value)
static test.some.value Option<U8> = Option<U8>(1)
static test.some &Option<U8> = &test.some.value
static test.none.value Option<U8> = Option<U8>(None())
static test.none &Option<U8> = &test.none.value
static test.f.value sync fun(Int) Int = (test.f.__fun_lit_0, Ptr<void>.null())
static test.f.closure &fun(Int) Int = &test.f.value

fun test.f() void {
    let writable &mut U8 = &mut 1
}

fun test.f.__fun_lit_0(captures Ptr<void>, n Int) Int {
    n + 1
}
```

**A local behind a `&` does not become the union that the wanted reference points at**

The reference would point at a copy.

```metall
fun f() void {
    let n = 1
    let r &?Int = &n
}
```

```error
test.met:3:19: type mismatch: expected &Option<Int>, got &Int
        let n = 1
        let r &?Int = &n
                      ^^
    }
```

**A field of a reference to a struct is reached through the reference**

```metall
struct Point {
    x Int
}

fun f(p &mut Point) void {
    p.x = 1
}
```

```core
fun test.f(p &mut test.Point) void {
    p.*.x = 1
}
```

**A method that takes a reference borrows the value in front of it, but not a reference**

```metall
struct Point {
    x Int
}

fun Point.move(p &mut Point) void {}

fun f(r &mut Point) void {
    mut p = Point(1)
    p.move()
    r.move()
}
```

```core
fun test.Point.move(p &mut test.Point) void {
}

fun test.f(r &mut test.Point) void {
    mut p test.Point = test.Point(x = 1)
    test.Point.move(&mut p)
    test.Point.move(r)
}
```

**A new constant value in front of a method that takes a `&` lives as long as the program**

```metall
struct Point {
    x Int
}

fun Point.x_ref(p &Point) &Int {
    &p.x
}

fun f() &Int {
    Point(1).x_ref()
}
```

```core
static test.f.value test.Point = test.Point(x = 1)

fun test.Point.x_ref(p &test.Point) &Int {
    &p.*.x
}

fun test.f() &Int {
    test.Point.x_ref(&test.f.value)
}
```

**A new constant value in front of a method that takes a `&mut` stays in its function**

```metall
struct Point {
    x Int
}

fun Point.move(p &mut Point) void {}

fun f() void {
    Point(1).move()
}
```

```core
fun test.Point.move(p &mut test.Point) void {
}

fun test.f() void {
    test.Point.move(&mut test.Point(x = 1))
}
```

**A field behind two references is an error**

```metall
struct Point {
    x Int
}

fun f(p &&Point) Int {
    p.x
}
```

```error
test.met:6:5: unknown field or member: x on &Point
    fun f(p &&Point) Int {
        p.x
        ^^^
    }
```

**A `&mut` that is read through a `&` is a `&`**

```metall
struct Counter {
    n &mut Int
}

fun f(c &Counter) void {
    let n = c.n
}
```

```core
fun test.f(c &test.Counter) void {
    let n &Int = c.*.n
}
```

**A `&mut &mut Int` is allowed where a `&&Int` is wanted**

Nothing can be written through the outer `&`. So the inner reference may lose its `mut` too.

```metall
fun f(r &mut &mut Int) void {
    let a &&Int = r
}
```

```core
fun test.f(r &mut &mut Int) void {
    let a &&Int = r
}
```

**A `+=` on a field of a reference borrows the field**

```metall
struct Point {
    x Int
}

fun f(p &mut Point) void {
    p.x += 1
}
```

```core
fun test.f(p &mut test.Point) void {
    steps {
        let place &mut Int = &mut p.*.x
        place.* = place.* + 1
    }
}
```

**A reference to a value that never arrives has the type `&never`**

```metall
fun f() void {
    let r = &panic("a")
}
```

```core
fun test.f() void {
    let r &never = &panic("a", "test.met:2:14")
}
```

## Arrays

**An array without a wanted type gets its type from its elements**

```metall
fun f() void {
    let a = [1, 2, 3]
}
```

```core
static test.f.a [3]Int = [1, 2, 3]

fun test.f() void {
}
```

**A number in an array has the type of the elements that have one, also if it is the first element**

```metall
union Answer<T> = T | Str

fun f(u U8, w Answer<U8>, o Option<U8>) void {
    let a = [1, u]
    let b = [2, w]
    let c = [3, o]
}
```

```core
fun test.f(u U8, w test.Answer<U8>, o Option<U8>) void {
    let a [2]U8 = [1, u]
    let b [2]test.Answer<U8> = [test.Answer<U8>(2), w]
    let c [2]Option<U8> = [Option<U8>(3), o]
}
```

**The numbers of an array in an array have the type of an element of a later one**

```metall
fun f(u U8) void {
    let a = [[1, 2], [3, u]]
}
```

```core
fun test.f(u U8) void {
    let a [2][2]U8 = [[1, 2], [3, u]]
}
```

**Two subsets of one enum and a union that holds both are the union in an array, in every order**

```metall
enum AppErr U32
enum IOErr AppErr = broken
enum NetErr AppErr = timeout

union Failure = IOErr | NetErr | Str

fun f(w Failure) void {
    let a = [IOErr.broken, NetErr.timeout, w]
    let b = [IOErr.broken, w, NetErr.timeout]
    let c = [w, IOErr.broken, NetErr.timeout]
}
```

```error
```

**An element that never arrives is an error behind a number**

```metall
fun f() void {
    let a = [1, panic("a")]
}
```

```error
test.met:2:17: array literal element type mismatch: expected Int, got never
    fun f() void {
        let a = [1, panic("a")]
                    ^^^^^^^^^^
    }
```

**The elements of an array become the union that is wanted**

```metall
union Shape = Int | Bool

fun f() void {
    let a [2]Shape = [1, true]
}
```

```core
static test.f.a [2]test.Shape = [test.Shape(1), test.Shape(true)]

fun test.f() void {
}
```

**An array becomes the variant of a union with as many elements**

```metall
union Shape = [2]U8 | [3]U8

fun f() void {
    let a Shape = [1, 2, 3]
}
```

```core
static test.f.a test.Shape = test.Shape([1, 2, 3])

fun test.f() void {
}
```

**The elements keep their own type if two variants of a union have as many elements**

```metall
union Shape = [2]U8 | [2]Int

fun f(n Int) void {
    let a Shape = [1, n]
}
```

```core
fun test.f(n Int) void {
    let a test.Shape = test.Shape([1, n])
}
```

**An array becomes the variant of a union before a variant of a union in it**

```metall
union Shape = [1]U8 | ?[1]I32

fun f() void {
    let a Shape = [1]
}
```

```core
static test.f.a test.Shape = test.Shape([1])

fun test.f() void {
}
```

**The value of a fill becomes the union that is wanted**

```metall
union Shape = Int | Bool

fun f() void {
    let a [4]Shape = [4 of true]
}
```

```core
static test.f.a [4]test.Shape = [4 of test.Shape(true)]

fun test.f() void {
}
```

**An array without values has the type that is written**

```metall
fun f() void {
    let a = unsafe [4 uninit U8]
}
```

```core
fun test.f() void {
    let a [4]U8 = unsafe [4 uninit U8]
}
```

**An array whose elements never arrive is an array of `never`**

```metall
fun f() void {
    let a = [panic("a"), panic("b")]
    let b = [3 of panic("c")]
}
```

```core
fun test.f() void {
    let a [2]never = [panic("a", "test.met:2:14"), panic("b", "test.met:2:26")]
    let b [3]never = [3 of panic("c", "test.met:3:19")]
}
```

**An element that never arrives is an error in front of a number too**

```metall
fun f() void {
    let a = [panic("a"), 1]
}
```

```error
test.met:2:14: array literal element type mismatch: expected Int, got never
    fun f() void {
        let a = [panic("a"), 1]
                 ^^^^^^^^^^
    }
```

**An index and a length look through a reference**

```metall
fun f(a &mut [2]Int, i Int) void {
    a[i] = a.len
}
```

```core
fun test.f(a &mut [2]Int, i Int) void {
    a.*[i] = a.*.len
}
```

**A constant can be an array, an element of one, a reference to it or its length**

```metall
let a = [[1, 2], [3, 4]]
let b = a[1][0]
let c = &a[1]
let d = a.len
let e = [2 of 7]
```

```core
static test.a [2][2]Int = [[1, 2], [3, 4]]
static test.b Int = 3
static test.c &[2]Int = &test.a[1]
static test.d Int = 2
static test.e [2]Int = [2 of 7]
```

**A constant index that is not below the length is an error**

```metall
fun f(a [3]Int) Int {
    a[5]
}
```

```error
test.met:2:5: index out of bounds: 5 is not below the length 3
    fun f(a [3]Int) Int {
        a[5]
        ^^^^
    }
```

**A constant index below 0 is an error**

```metall
fun f(a [3]Int) Int {
    a[-1]
}
```

```error
test.met:2:5: index out of bounds: -1 is below 0
    fun f(a [3]Int) Int {
        a[-1]
        ^^^^^
    }
```

**An index in a constant is an error if its value is not below the length**

```metall
let a = [1, 2, 3]
let b = a[1 + 2]
```

```error
test.met:2:9: index out of bounds: 3 is not below the length 3
    let a = [1, 2, 3]
    let b = a[1 + 2]
            ^^^^^^^^
```

**A negative length is an error**

```metall
fun f() void {
    let a = [-1 of 7]
}
```

```error
test.met:2:14: an array length cannot be negative
    fun f() void {
        let a = [-1 of 7]
                 ^^
    }
```

**A constant as a length is an error**

```metall
let size = 3

fun f(a [size]Int) void {}
```

```error
test.met:3:10: array length must be an integer literal or a value parameter, got size
    
    fun f(a [size]Int) void {}
             ^^^^
```

**An assignment to an element of an immutable array is an error**

```metall
fun f(a [2]Int) void {
    a[0] = 1
}
```

```error
test.met:2:5: cannot assign to element of immutable array or slice
    fun f(a [2]Int) void {
        a[0] = 1
        ^^^^
    }
```

## Slices

**The bounds of a sub-slice can be left out, and `..=` includes the last element**

```metall
fun f(s []Int, n Int) void {
    let a = s[..]
    let b = s[n..3]
    let c = s[1..]
    let d = s[..=n]
}
```

```core
fun test.f(s []Int, n Int) void {
    let a []Int = s[..]
    let b []Int = s[n..3]
    let c []Int = s[1..]
    let d []Int = s[..(n + 1)]
}
```

**Bytes are a `[]U8`**

```metall
fun f() void {
    let a = b"a\xff"
}
```

```core
static test.f.a []U8 = b"a\xff"

fun test.f() void {
}
```

**A parameter with the type `[]void` takes a slice of `void`**

```metall
fun f(a []void) Int {
    a.len
}

fun g() Int {
    f([void, void][..])
}
```

```error
```

**An index, a length and a sub-slice look through a reference to a slice**

```metall
fun f(s &[]Int, i Int) void {
    let a = s[i]
    let b = s.len
    let c = s[1..]
}
```

```core
fun test.f(s &[]Int, i Int) void {
    let a Int = s.*[i]
    let b Int = s.*.len
    let c []Int = s.*[1..]
}
```

**A sub-slice of an array is mutable only if the array is**

```metall
fun f() void {
    let a = [1, 2]
    mut b = [1, 2]
    let c = a[..]
    let d = b[..]
}
```

```core
static test.f.a [2]Int = [1, 2]
static test.f.c []Int = test.f.a[0..2]

fun test.f() void {
    mut b [2]Int = [1, 2]
    let d []mut Int = b[..]
}
```

**A sub-slice of a `[]mut Int` is mutable, but not through a `&`**

```metall
fun f(a []mut Int, b &[]mut Int) void {
    let c = a[1..]
    let d = b[1..]
}
```

```core
fun test.f(a []mut Int, b &[]mut Int) void {
    let c []mut Int = a[1..]
    let d []Int = b.*[1..]
}
```

**A slice of a new array is mutable behind a `mut`, unless the `mut` has another type**

```metall
fun f() void {
    mut a = [1, 2][..]
    mut b []mut Int = [1, 2][..]
    mut c []Int = [1, 2][..]
}
```

```core
static test.f.value [2]Int = [1, 2]

fun test.f() void {
    mut a []mut Int = [1, 2][..]
    mut b []mut Int = [1, 2][..]
    mut c []Int = test.f.value[..]
}
```

**A slice of a new array is mutable where a `[]mut Int` is wanted**

```metall
fun fill(a []mut Int) void {
    a[0] = 9
}

fun f() void {
    fill([1, 2][..])
}
```

```core
fun test.fill(a []mut Int) void {
    a[0] = 9
}

fun test.f() void {
    test.fill([1, 2][..])
}
```

**A slice of a new array is mutable for a `[]mut T` whose `T` is not known yet**

```metall
struct Stack<T> {
    items []mut T
}

fun fill<T>(a []mut T) void {}

fun f(n Int) void {
    fill([1, 2][..])
    fill([n, 2][..])
    let s = Stack([1, 2][..])
}
```

```core
fun test.fill<T>(a []mut T) void {
}

fun test.f(n Int) void {
    test.fill.<Int>([1, 2][..])
    test.fill.<Int>([n, 2][..])
    let s test.Stack<Int> = test.Stack<Int>(items = [1, 2][..])
}
```

**A slice of a new array in a constant is not mutable**

```metall
let a []mut Int = [1, 2][..]
```

```error
test.met:1:19: type mismatch: expected []mut Int, got []Int
    let a []mut Int = [1, 2][..]
                      ^^^^^^^^^^
```

**A slice of an array that a function returns is not mutable**

```metall
fun f() [2]Int {
    f()
}

fun g() void {
    mut a = f()[..]
    a[0] = 1
}
```

```error
test.met:7:5: cannot assign to element of immutable array or slice
        mut a = f()[..]
        a[0] = 1
        ^^^^
    }
```

**A `[]mut Int` that is read out of a `[][]mut Int` is a `[]Int`**

```metall
fun f(a [][]mut Int, b [1][]mut Int) void {
    let c = a[0]
    let d = b[0]
}
```

```core
fun test.f(a [][]mut Int, b [1][]mut Int) void {
    let c []Int = a[0]
    let d []mut Int = b[0]
}
```

**A slice of a new array refers to a constant if all elements are constants**

```metall
let three = 3

fun f(n Int) void {
    let a = [1, three][..]
    let b = [4 of 0][..]
    let c = [n, 2][..]
}
```

```core
static test.three Int = 3
static test.f.value [2]Int = [1, 3]
static test.f.a []Int = test.f.value[0..2]
static test.f.value@2 [4]Int = [4 of 0]
static test.f.b []Int = test.f.value@2[0..4]

fun test.f(n Int) void {
    let c []Int = [n, 2][..]
}
```

**A slice of a new array refers to a constant if its elements are calculations with literals**

```metall
fun f() []Int {
    [1, 2 + 3][..]
}
```

```core
static test.f.value [2]Int = [1, 5]

fun test.f() []Int {
    test.f.value[..]
}
```

**A slice of a new array refers to a constant if an element is a calculation with a constant**

```metall
let k = 4

fun f() []Int {
    [1, k + 1][..]
}
```

```core
static test.k Int = 4
static test.f.value [2]Int = [1, 5]

fun test.f() []Int {
    test.f.value[..]
}
```

**A calculation that overflows in an array of constants is an error**

```metall
fun f() []Int {
    [1, 9223372036854775807 + 1][..]
}
```

```error
test.met:2:9: integer overflow: 9223372036854775808 does not fit Int
    fun f() []Int {
        [1, 9223372036854775807 + 1][..]
            ^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**An array refers to no constant if the program can write to a slice in it**

```metall
struct Buf {
    data []mut Int
}

fun f() void {
    let a = [Buf([1, 2][..])][..]
}
```

```core
fun test.f() void {
    let a []test.Buf = [test.Buf(data = [1, 2][..])][..]
}
```

**A slice of a new array refers to a constant with a type parameter if the type of an element has one**

```metall
fun f<T>() void {
    let a []?T = [None()][..]
}
```

```core
static test.f.value<T> [1]Option<T> = [Option<T>(None())]
static test.f.a<T> []Option<T> = test.f.value[0..1]

fun test.f<T>() void {
}
```

**An array of slices is a constant if every slice refers to a constant**

```metall
fun f() void {
    let a = [[1][..], [2, 3][1..]][..]
}
```

```core
static test.f.value [1]Int = [1]
static test.f.value@2 [2]Int = [2, 3]
static test.f.value@3 [2][]Int = [test.f.value[0..1], test.f.value@2[1..2]]
static test.f.a [][]Int = test.f.value@3[0..2]

fun test.f() void {
}
```

**A slice in a constant refers to the array of another constant**

```metall
let a = [1, 2, 3, 4]
let b = a[1..]
let c = b[1..=2]
let d = &b[1]
let e = b"hello"[1..3]
let f = b.len
let g = [5, 6][1..]
```

```core
static test.a [4]Int = [1, 2, 3, 4]
static test.b []Int = test.a[1..4]
static test.c []Int = test.a[2..4]
static test.d &Int = &test.a[2]
static test.e []U8 = b"el"
static test.f Int = 3
static test.g.value [2]Int = [5, 6]
static test.g []Int = test.g.value[1..2]
```

**An empty slice can be a constant and a default**

```metall
let a []Int = []

fun f(s []Int = []) void {
    f()
}
```

```core
static test.a []Int = []

fun test.f(s []Int) void {
    test.f([])
}
```

**An empty slice becomes the variant of a union before a variant of a union in it**

```metall
union Shape = []U8 | ?[]I32

let a Shape = []
```

```core
static test.a test.Shape = test.Shape([])
```

**A constant bound that is outside of an array is an error**

```metall
fun f(a [3]Int, i Int) void {
    let b = a[i..=4]
}
```

```error
test.met:2:13: slice out of bounds: ..5 of the length 3
    fun f(a [3]Int, i Int) void {
        let b = a[i..=4]
                ^^^^^^^^
    }
```

**A bound below 0 of an array is an error**

```metall
fun f(a [3]Int) void {
    let b = a[-1..2]
}
```

```error
test.met:2:13: slice out of bounds: -1..2 of the length 3
    fun f(a [3]Int) void {
        let b = a[-1..2]
                ^^^^^^^^
    }
```

**A constant bound of a slice is only checked when the program runs**

```metall
fun f(s []Int) void {
    let a = s[5..2]
}
```

```error
```

**A bound that is outside of a slice in a constant is an error**

```metall
let a = [1, 2, 3][1..]
let b = a[0..3]
```

```error
test.met:2:9: slice out of bounds: 0..3 of the length 2
    let a = [1, 2, 3][1..]
    let b = a[0..3]
            ^^^^^^^
```

**A `[]Int` where a `[]mut Int` is wanted is an error**

```metall
fun f(a []Int) []mut Int {
    a
}
```

```error
test.met:2:5: type mismatch: expected []mut Int, got []Int
    fun f(a []Int) []mut Int {
        a
        ^
    }
```

**A `[]mut []mut Int` is allowed where a `[][]Int` is wanted**

```metall
fun f(a []mut []mut Int) [][]Int {
    a
}
```

```core
fun test.f(a []mut []mut Int) [][]Int {
    a
}
```

## Ranges

**A `..=` becomes a range that ends one behind**

```metall
fun f(n Int) void {
    let a = 1..=n
}
```

```core
fun test.f(n Int) void {
    let a Range = Range(start = 1, end = n + 1)
}
```

**A range can be a constant**

```metall
let a = 1..=3
```

```core
static test.a Range = Range(start = 1, end = 4)
```

**A constant `..=` up to the largest `Int` is an error**

The end of a range is one behind its last number, and here no `Int` is.

```metall
let r = 0..=Int.max_value
```

```error
test.met:1:9: integer overflow: 9223372036854775808 does not fit Int
    let r = 0..=Int.max_value
            ^^^^^^^^^^^^^^^^^
```

**A range without an upper side is an error outside of a sub-slice**

```metall
fun f() void {
    let a = [0..]
}
```

```error
test.met:2:14: range requires both lower and upper bound
    fun f() void {
        let a = [0..]
                 ^^^
    }
```

**A bound that is no `Int` is an error, also if the other side is left out**

`try` takes everything to its right, so this is `try (f()..)`.

```metall
fun f() !Int {
    1
}

fun g(a []Int) !Int {
    a[try f()..].len
}
```

```error
test.met:6:11: range bound must be Int, got Result<Int>
    fun g(a []Int) !Int {
        a[try f()..].len
              ^^^
    }
```

## `for` with `in`

**A loop over a slice counts up in front of its body**

```metall
fun f(xs []Int) void {
    for x, i in xs {
        f(xs)
    }
}
```

```core
fun test.f(xs []Int) void {
    steps {
        let list []Int = xs
        mut next Int = 0
        loop#0 {
            if next < list.len then steps {
                let x Int = list[next]
                let i Int = next
                next = next +% 1
                {
                    test.f(xs)
                }
            } else break#0
        }
    }
}
```

**A loop over a range evaluates the upper side once**

```metall
fun f(n Int) void {
    for i in 1..n {
        f(i)
    }
}
```

```core
fun test.f(n Int) void {
    steps {
        mut next Int = 1
        let end Int = n
        loop#0 {
            if next < end then steps {
                let i Int = next
                next = next +% 1
                {
                    test.f(i)
                }
            } else break#0
        }
    }
}
```

**The index in a range is a second counter, which starts at 0**

```metall
fun f(n Int) void {
    for x, i in 1..n {}
}
```

```core
fun test.f(n Int) void {
    steps {
        mut next Int = 1
        let end Int = n
        mut count Int = 0
        loop#0 {
            if next < end then steps {
                let x Int = next
                let i Int = count
                next = next +% 1
                count = count +% 1
                {
                }
            } else break#0
        }
    }
}
```

**A `for &mut` over an array refers to the array and not to a copy**

```metall
fun f() void {
    mut a = [1, 2]
    for &mut x in a {
        x.* = 3
    }
}
```

```core
fun test.f() void {
    mut a [2]Int = [1, 2]
    steps {
        let list &mut [2]Int = &mut a
        mut next Int = 0
        loop#0 {
            if next < list.*.len then steps {
                let x &mut Int = &mut list.*[next]
                next = next +% 1
                {
                    x.* = 3
                }
            } else break#0
        }
    }
}
```

**A `for &` over a new array of constants refers to an array that lives as long as the program**

```metall
fun f() void {
    for &x in [4, 5] {}
}
```

```core
static test.f.value [2]Int = [4, 5]

fun test.f() void {
    steps {
        let list &[2]Int = &test.f.value
        mut next Int = 0
        loop#0 {
            if next < list.*.len then steps {
                let x &Int = &list.*[next]
                next = next +% 1
                {
                }
            } else break#0
        }
    }
}
```

**A `for &` over a mutable slice binds a `&`**

```metall
fun f(xs []mut Int) void {
    for &x in xs {
        x.* = 1
    }
}
```

```error
test.met:3:9: cannot assign through dereference: expected mutable reference, got &Int
        for &x in xs {
            x.* = 1
            ^^^
        }
```

**A `[]mut Int` in a `[][]mut Int` is bound as a `[]Int`**

```metall
fun f(xs [][]mut Int) void {
    for x in xs {
        x[0] = 1
    }
}
```

```error
test.met:3:9: cannot assign to element of immutable array or slice
        for x in xs {
            x[0] = 1
            ^^^^
        }
```

**A `[]mut Int` in an array behind a `&` is bound as a `[]Int`**

```metall
fun f(xs &[1][]mut Int) void {
    for x in xs.* {
        x[0] = 1
    }
}
```

```error
test.met:3:9: cannot assign to element of immutable array or slice
        for x in xs.* {
            x[0] = 1
            ^^^^
        }
```

**A `break` in what a loop goes through leaves the loop around it**

```metall
fun f(xs []Int, a Bool) void {
    for {
        for x in if a { xs } else { break } {}
    }
}
```

```core
fun test.f(xs []Int, a Bool) void {
    loop#0 {
        steps {
            let list []Int = if a {
                xs
            } else {
                break#0
            }
            mut next Int = 0
            loop#1 {
                if next < list.len then steps {
                    let x Int = list[next]
                    next = next +% 1
                    {
                    }
                } else break#1
            }
        }
    }
}
```

**A loop over a reference to an array is an error**

```metall
fun f(xs &[3]Int) void {
    for x in xs {}
}
```

```error
test.met:2:14: type [3]Int does not satisfy shape Iter: missing method next
    fun f(xs &[3]Int) void {
        for x in xs {}
                 ^^
    }
```

**A loop over a new iterator calls its `next` until there is a `None`**

```metall
struct Countdown {
    left Int
}

pub fun Countdown.next(c &mut Countdown) ?Int {
    None()
}

fun print_all() void {
    for n in Countdown(3) {
        DebugIntern.print_int(n)
    }
}
```

```core
fun test.Countdown.next(c &mut test.Countdown) Option<Int> {
    Option<Int>(None())
}

fun test.print_all() void {
    steps {
        mut it test.Countdown = test.Countdown(left = 3)
        loop#0 {
            match test.Countdown.next(&mut it) {
                case Int n: steps {
                    {
                        DebugIntern.print_int(n, 1, true)
                    }
                }
                case None: break#0
            }
        }
    }
}
```

**A loop over an iterator with a name changes that iterator**

The program can go on with `countdown` behind the loop.

```metall
struct Countdown {
    left Int
}

pub fun Countdown.next(c &mut Countdown) ?Int {
    None()
}

fun drain() void {
    mut countdown = Countdown(3)
    for n in countdown {}
}
```

```core
fun test.Countdown.next(c &mut test.Countdown) Option<Int> {
    Option<Int>(None())
}

fun test.drain() void {
    mut countdown test.Countdown = test.Countdown(left = 3)
    steps {
        let it &mut test.Countdown = &mut countdown
        loop#0 {
            match test.Countdown.next(it) {
                case Int n: steps {
                    {
                    }
                }
                case None: break#0
            }
        }
    }
}
```

**A loop over an iterator of a type parameter calls the `next` of its constraint**

```metall
fun drain<I Iter<Int>>(items &mut I) void {
    for n in items {}
}
```

```core
fun test.drain<I Iter<Int>>(items &mut I) void {
    steps {
        let it &mut I = items
        loop#0 {
            match I.next(it) {
                case Int n: steps {
                    {
                    }
                }
                case None: break#0
            }
        }
    }
}
```

**A loop over an iterator that cannot change is an error if `next` takes a `&mut`**

```metall
struct Countdown {
    left Int
}

pub fun Countdown.next(c &mut Countdown) ?Int {
    None()
}

fun main() void {
    let countdown = Countdown(3)
    for n in countdown {}
}
```

```error
test.met:11:14: cannot iterate over immutable Countdown: its next() takes a &mut Countdown
        let countdown = Countdown(3)
        for n in countdown {}
                 ^^^^^^^^^
    }
```

**A loop over an iterator that cannot change is allowed if `next` takes a `&`**

```metall
struct Clock {
    now Int
}

pub fun Clock.next(c &Clock) ?Int {
    c.now
}

fun main() void {
    let clock = Clock(3)
    for time in clock {
        break
    }
}
```

```error
```

**A loop over a reference to a reference to an iterator is an error**

Like a method call, the loop looks through one reference.

```metall
fun drain(numbers &mut &mut Range) void {
    for n in numbers {}
}
```

```error
test.met:2:14: type &mut &mut Range does not satisfy shape Iter: missing method next
    fun drain(numbers &mut &mut Range) void {
        for n in numbers {}
                 ^^^^^^^
    }
```

**A loop over an iterator of another module is an error if its `next` has no `pub`**

```metall
use shop

fun main() void {
    for item in shop.Items(3) {}
}
```

```module.shop
pub struct Items {
    pub left Int
}

fun Items.next(i &mut Items) ?Int {
    None()
}
```

```error
test.met:4:17: type shop.Items does not satisfy shape Iter: method next must be public
    fun main() void {
        for item in shop.Items(3) {}
                    ^^^^^^^^^^^^^
    }
```

**A loop over a new iterator with a `next_slice` has a second loop over each slice**

A `break` leaves both loops, and a `continue` goes on with the next element of the slice.

```metall
struct Pieces {
    left Int
}

pub fun Pieces.next(p &mut Pieces) ?Int {
    None()
}

pub fun Pieces.next_slice(p &mut Pieces) ?[]Int {
    None()
}

fun skip_ones() void {
    for n in Pieces(3) {
        if n == 1 {
            continue
        }
        break
    }
}
```

```core
fun test.Pieces.next(p &mut test.Pieces) Option<Int> {
    Option<Int>(None())
}

fun test.Pieces.next_slice(p &mut test.Pieces) Option<[]Int> {
    Option<[]Int>(None())
}

fun test.skip_ones() void {
    steps {
        mut it test.Pieces = test.Pieces(left = 3)
        loop#0 {
            match test.Pieces.next_slice(&mut it) {
                case []Int part: steps {
                    steps {
                        let list []Int = part
                        mut next Int = 0
                        loop#1 {
                            if next < list.len then steps {
                                let n Int = list[next]
                                next = next +% 1
                                {
                                    if n == 1 {
                                        continue#1
                                    } else void
                                    break#0
                                }
                            } else break#1
                        }
                    }
                }
                case None: break#0
            }
        }
    }
}
```

**A loop over an iterator with a name does not call its `next_slice`**

Behind the `break` the program can go on with `pieces`, and no element may be missing.

```metall
struct Pieces {
    left Int
}

pub fun Pieces.next(p &mut Pieces) ?Int {
    None()
}

pub fun Pieces.next_slice(p &mut Pieces) ?[]Int {
    None()
}

fun take_one() void {
    mut pieces = Pieces(3)
    for n in pieces {
        break
    }
}
```

```core
fun test.Pieces.next(p &mut test.Pieces) Option<Int> {
    Option<Int>(None())
}

fun test.Pieces.next_slice(p &mut test.Pieces) Option<[]Int> {
    Option<[]Int>(None())
}

fun test.take_one() void {
    mut pieces test.Pieces = test.Pieces(left = 3)
    steps {
        let it &mut test.Pieces = &mut pieces
        loop#0 {
            match test.Pieces.next(it) {
                case Int n: steps {
                    {
                        break#0
                    }
                }
                case None: break#0
            }
        }
    }
}
```

**A loop can write through the `&mut` that `next` gives, also if there is a `next_slice`**

A `&mut` that is read out of the slice would be a `&`, so the loop calls `next`.

```metall
struct Cells {
    first &mut Int
}

pub fun Cells.next(c &mut Cells) ?&mut Int {
    c.first
}

pub fun Cells.next_slice(c &mut Cells) ?[]&mut Int {
    None()
}

fun clear(first &mut Int) void {
    for cell in Cells(first) {
        cell.* = 0
        break
    }
}
```

```error
```

## `==` on arrays and slices

**A `==` on slices calls a function that compares the elements**

```metall
fun f(a []Float, b []Float) Bool {
    a == b
}
```

```core
fun test.f(a []Float, b []Float) Bool {
    test.equal(a, b)
}

fun test.equal(a []Float, b []Float) Bool {
    if a.len == b.len then void else return false
    steps {
        mut next Int = 0
        let end Int = a.len
        loop#0 {
            if next < end then steps {
                let i Int = next
                next = next +% 1
                if a[i] == b[i] then void else return false
            } else break#0
        }
    }
    true
}
```

**A `==` on two `[]U8` compares them as a `Str`**

```metall
fun f(a []U8, b []U8) Bool {
    a == b
}
```

```core
fun test.f(a []U8, b []U8) Bool {
    str_equal(Str(data = a), Str(data = b))
}
```

**A `!=` on slices becomes a comparison of the result with `false`**

```metall
fun f(a []U8, b []U8) Bool {
    a != b
}
```

```core
fun test.f(a []U8, b []U8) Bool {
    str_equal(Str(data = a), Str(data = b)) == false
}
```

**A `[]mut Int` can be compared with a `[]Int`**

```metall
fun f(a []mut Int, b []Int) Bool {
    a == b and b == a
}
```

```error
```

**A `[]mut Int` can be the subject of a `when`**

```metall
fun f(a []mut Int) Int {
    when a {
        case [1, 2][..]: 1
        else: 2
    }
}
```

```error
```

**Two slices with equal elements are the same pattern of a `when`**

```metall
let table = [1, 2, 3]

fun f(a []Int) Int {
    when a {
        case [2, 3][..]: 1
        case table[1..]: 2
        else: 3
    }
}
```

```error
test.met:6:14: duplicate when arm for table[1..]
            case [2, 3][..]: 1
            case table[1..]: 2
                 ^^^^^^^^^^
            else: 3
```

## Raw pointers

**A reference becomes a raw pointer by a cast**

```metall
use std.ffi

fun f(n &mut Int) ffi.PtrMut<Int> {
    ffi.ref_ptr_mut(n)
}
```

```core
fun test.f(n &mut Int) PtrMut<Int> {
    ffi.cast.<PtrMut<Int>>(n)
}
```

**A raw pointer becomes a reference or another raw pointer by a cast**

```metall
use std.ffi

unsafe fun f(p ffi.PtrMut<Int>) &U8 {
    let bytes = unsafe p.as_ptr().cast_ptr.<U8>()
    unsafe bytes.cast()
}
```

```core
fun test.f(p PtrMut<Int>) &U8 {
    let bytes Ptr<U8> = ffi.cast.<Ptr<U8>>(ffi.cast.<Ptr<Int>>(p))
    ffi.cast.<&U8>(bytes)
}
```

**`slice_ptr` gives the pointer to the first element**

```metall
use std.ffi

fun f(s []Int) ffi.Ptr<Int> {
    ffi.slice_ptr(s)
}
```

```core
fun test.f(s []Int) Ptr<Int> {
    ffi.slice_ptr(s)
}
```

**`as_slice` makes a slice of a pointer and a length**

```metall
use std.ffi

unsafe fun f(p ffi.PtrMut<Int>) []mut Int {
    unsafe p.as_slice(3)
}
```

```core
fun test.f(p PtrMut<Int>) []mut Int {
    p.as_slice(3)
}
```

**`as_slice` makes a `[]void` of a `Ptr<void>`**

```metall
use std.ffi

unsafe fun f(p ffi.Ptr<void>) []void {
    unsafe p.as_slice(4)
}
```

```error
```

**A read through a raw pointer gives a value and no place**

```metall
use std.ffi

unsafe fun f(p ffi.Ptr<Int>) Int {
    unsafe p.read()
}
```

```core
fun test.f(p Ptr<Int>) Int {
    steps {
        p.*
    }
}
```

**A write through a raw pointer is an assignment**

```metall
use std.ffi

unsafe fun f(p ffi.PtrMut<Int>) void {
    unsafe p.write(1)
}
```

```core
fun test.f(p PtrMut<Int>) void {
    p.* = 1
}
```

**`offset` counts elements**

```metall
use std.ffi

fun f(p ffi.Ptr<Int>) ffi.Ptr<Int> {
    p.offset(3)
}
```

```core
fun test.f(p Ptr<Int>) Ptr<Int> {
    p.offset(3)
}
```

**A function that is declared inside of the first argument of `Ptr.offset` exists once**

```metall
use std.ffi

fun f(p ffi.Ptr<Int>) ffi.Ptr<Int> {
    ffi.Ptr.offset({
        fun g() void {}
        p
    }, 3)
}
```

```core
fun test.f(p Ptr<Int>) Ptr<Int> {
    {
        p
    }.offset(3)
}

fun test.f.g() void {
}
```

**A wrong name for the first argument of `Ptr.offset` is an error**

```metall
use std.ffi

fun f(p ffi.Ptr<Int>) void {
    _ = ffi.Ptr.offset(q = p, offset = 1)
}
```

```error
test.met:4:28: unknown parameter: q
    fun f(p ffi.Ptr<Int>) void {
        _ = ffi.Ptr.offset(q = p, offset = 1)
                               ^
    }
```

**`slice_ptr_mut` takes a slice of a new array**

Nothing else has the array, so the program can write to it through the pointer.

```metall
use std.ffi

fun f() void {
    let p = ffi.slice_ptr_mut([1, 2][..])
    unsafe p.write(3)
}
```

```error
```

**A null pointer has the address 0**

```metall
use std.ffi

fun f() Bool {
    ffi.Ptr<Int>.null().is_null()
}
```

```core
fun test.f() Bool {
    Ptr<Int>.null().as_u64() == 0
}
```

**The address of a raw pointer is handed out if the program gets it**

The program can make a pointer of the number again.

```metall
use std.ffi

fun f(p ffi.Ptr<Int>) U64 {
    p.as_u64()
}
```

```core
fun test.f(p Ptr<Int>) U64 {
    p.as_u64(handed out)
}
```

**The size and the alignment of a type are constants without a number, because they depend on the target**

```metall
use std.ffi

fun f() Int {
    ffi.sizeof.<Str>() - ffi.alignof.<Str>()
}
```

```core
fun test.f() Int {
    ffi.sizeof.<Str>() - ffi.alignof.<Str>()
}
```

**A `PtrMut` where a `Ptr` is expected is an error**

```metall
use std.ffi

fun f(p ffi.PtrMut<Int>) ffi.Ptr<Int> {
    p
}
```

```error
test.met:4:5: type mismatch: expected Ptr<Int>, got PtrMut<Int>
    fun f(p ffi.PtrMut<Int>) ffi.Ptr<Int> {
        p
        ^
    }
```

**A write through a `Ptr` is an error**

```metall
use std.ffi

unsafe fun f(p ffi.Ptr<Int>) void {
    unsafe p.write(1)
}
```

```error
test.met:4:12: unknown field or member: write on Ptr<Int>
    unsafe fun f(p ffi.Ptr<Int>) void {
        unsafe p.write(1)
               ^^^^^^^
    }
```

**A `==` on two raw pointers is an error**

```metall
use std.ffi

fun f(a ffi.Ptr<Int>, b ffi.Ptr<Int>) Bool {
    a == b
}
```

```error
test.met:4:5: type mismatch: binary operation '==' expects an integer, float, Bool, enum, Str, or a slice or array of those, got Ptr<Int>
    fun f(a ffi.Ptr<Int>, b ffi.Ptr<Int>) Bool {
        a == b
        ^
    }
```

**A method with `Ptr<U8>` in front takes no `Ptr<Int>`**

```metall
use std.ffi

unsafe fun f(p ffi.Ptr<Int>) Int {
    unsafe ffi.Ptr<U8>.read_at.<Int>(p, 0)
}
```

```error
test.met:4:38: type mismatch: expected Ptr<U8>, got Ptr<Int>
    unsafe fun f(p ffi.Ptr<Int>) Int {
        unsafe ffi.Ptr<U8>.read_at.<Int>(p, 0)
                                         ^
    }
```

**A null pointer gets its type from the place**

```metall
use std.ffi

fun f() ffi.Ptr<Int> {
    ffi.Ptr.null()
}
```

```core
fun test.f() Ptr<Int> {
    Ptr<Int>.null()
}
```

**A null pointer is an error if nothing gives its type**

```metall
use std.ffi

fun f() void {
    let p = ffi.Ptr.null()
}
```

```error
test.met:4:13: cannot infer type argument T for null
    fun f() void {
        let p = ffi.Ptr.null()
                ^^^^^^^^^^^^^^
    }
```

## Extern

**An `extern` function has the name that C knows and no body**

```metall
extern("abs") fun c_abs(n I32) I32

fun f() I32 {
    unsafe c_abs(1)
}
```

```core
extern("abs") fun test.c_abs(n I32) I32

fun test.f() I32 {
    test.c_abs(1)
}
```

**An `extern` function with `...` keeps the position of the dots**

```metall
extern fun open(flags I32, ... mode U32) I32
```

```core
extern("open") fun test.open(flags I32, ... mode U32) I32
```

## Inline assembly

**The code and the scratch registers are read out of constants**

```metall
use std.asm

let codes = ["nop", "add {0}, 1"]

fun f(a U64) [1]U64 {
    unsafe asm.asm(codes[1], [a], [asm.Reg.rcx, asm.Reg.xmm0][..])
}
```

```core
static test.codes [2]Str = ["nop", "add {0}, 1"]
static test.f.value [2]std$asm.Reg = [std$asm.Reg.rcx, std$asm.Reg.xmm0]

fun test.f(a U64) [1]U64 {
    asm("add {0}, 1", [a], [rcx, xmm0])
}
```

**The code can be a `let` of the function**

```metall
use std.asm

fun f(a U64) [1]U64 {
    let code = "nop"
    unsafe asm.asm(code, [a], [])
}
```

```core
static test.f.code Str = "nop"

fun test.f(a U64) [1]U64 {
    asm("nop", [a], [])
}
```

**The scratch registers can be a slice of a `let` of the function**

```metall
use std.asm

fun f(a U64) [1]U64 {
    let scratch = [asm.Reg.rcx, asm.Reg.xmm0]
    unsafe asm.asm("nop", [a], scratch[1..])
}
```

```core
static test.f.scratch [2]std$asm.Reg = [std$asm.Reg.rcx, std$asm.Reg.xmm0]

fun test.f(a U64) [1]U64 {
    asm("nop", [a], [xmm0])
}
```

**The scratch registers can be a new array with a `let` of the function in it**

```metall
use std.asm

fun f(a U64) [1]U64 {
    let r = asm.Reg.rcx
    unsafe asm.asm("nop", [a], [r][..])
}
```

```error
```

**Code that is not constant is an error**

```metall
use std.asm

fun f(code Str) void {
    _ = unsafe asm.asm(code, [U64(1)], [])
}
```

```error
test.met:4:16: the code and the scratch registers of `asm` must be literals or constants
    fun f(code Str) void {
        _ = unsafe asm.asm(code, [U64(1)], [])
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A scratch register that is not constant is an error**

```metall
use std.asm

fun f(reg asm.Reg) void {
    _ = unsafe asm.asm("nop", [U64(1)], [reg][..])
}
```

```error
test.met:4:16: the code and the scratch registers of `asm` must be literals or constants
    fun f(reg asm.Reg) void {
        _ = unsafe asm.asm("nop", [U64(1)], [reg][..])
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A `;` in the code goes to the assembler as it is**

```metall
use std.asm

fun f(a U64) [1]U64 {
    unsafe asm.asm("nop; add {0}, 1", [a], [])
}
```

```core
fun test.f(a U64) [1]U64 {
    asm("nop; add {0}, 1", [a], [])
}
```

**A number in braces that no value has is an error, but other braces are not**

```metall
use std.asm

fun f() void {
    _ = unsafe asm.asm("vaddps zmm0 {k1} { }, zmm0, zmm0", [U64(1), 2], [])
    _ = unsafe asm.asm("add {0}, {2}", [U64(1), 2], [])
}
```

```error
test.met:5:16: the code uses {2}, but there are 2 values
        _ = unsafe asm.asm("vaddps zmm0 {k1} { }, zmm0, zmm0", [U64(1), 2], [])
        _ = unsafe asm.asm("add {0}, {2}", [U64(1), 2], [])
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**The number of values can be a value parameter**

```metall
use std.asm

fun f<n Int>(a [n]U64) [n]U64 {
    unsafe asm.asm("add {0}, {1}", a, [])
}
```

```core
fun test.f<n Int>(a [n]U64) [n]U64 {
    asm("add {0}, {1}", a, [])
}
```

**A number in braces in a comment of the assembly is no value**

```metall
use std.asm

fun f() void {
    _ = unsafe asm.asm("add {0}, {1} // {2}", [U64(1), 2], [])
}
```

```error
```

**A written number of values gives the values their type**

```metall
use std.asm

fun f() void {
    _ = unsafe asm.asm.<2>("nop", [1, 2], [])
}
```

```error
```

**Values of another type than `U64` are an error**

```metall
use std.asm

fun f() void {
    _ = unsafe asm.asm("nop", [1, 2], [])
}
```

```error
test.met:4:31: type mismatch: expected [2]U64, got [2]Int
    fun f() void {
        _ = unsafe asm.asm("nop", [1, 2], [])
                                  ^^^^^^
    }
```

**Values that are no array are an error**

```metall
use std.asm

fun f() void {
    _ = unsafe asm.asm("nop", 5, [])
}
```

```error
test.met:4:16: cannot infer type argument n for asm
    fun f() void {
        _ = unsafe asm.asm("nop", 5, [])
                   ^^^^^^^^^^^^^^^^^^^^^
    }
```

## Names

**A name that does not exist is an error**

```metall
fun f() void {
    x
}
```

```error
test.met:2:5: unknown identifier: x
    fun f() void {
        x
        ^
    }
```

**A type as a value is an error**

```metall
fun f() void {
    let a = Str
}
```

```error
test.met:2:13: Str is a type, not a value
    fun f() void {
        let a = Str
                ^^^
    }
```

**A type argument for a type without type parameters is an error**

```metall
fun f(a Int<Str>) void {}
```

```error
test.met:1:9: Int does not take type arguments
    fun f(a Int<Str>) void {}
            ^^^^^^^^
```

**A parameter with an `@` that is not an allocator is an error**

```metall
fun f(@a Int) void {}
```

```error
test.met:1:7: @-identifier '@a' must hold an allocator, got Int
    fun f(@a Int) void {}
          ^^^^^^
```

**A local with a name of the prelude is an error**

```metall
fun f() void {
    let panic = 1
}
```

```error
test.met:2:9: reserved symbol: panic (defined in prelude)
    fun f() void {
        let panic = 1
            ^^^^^
    }
```

**A type parameter with a name of the prelude is an error**

```metall
fun f<Int>(x Int) void {}
```

```error
test.met:1:7: reserved symbol: Int (defined in prelude)
    fun f<Int>(x Int) void {}
          ^^^
```

**A program can declare `Void_`**

The prelude declares the type `void` as `Void_`. That name stays free for a program.

```metall
struct Void_ {}
```

```error
```

## Modules

**The types, functions and methods of a module are used through its alias**

```metall
use l = lib

fun f(p l.Point) Int {
    l.reset()
    l.Point.size()
}
```

```module.lib
pub struct Point {}

pub fun Point.size() Int {
    2
}

pub fun reset() void {}
```

```core
fun lib.Point.size() Int {
    2
}

fun lib.reset() void {
}

fun test.f(p lib.Point) Int {
    lib.reset()
    lib.Point.size()
}
```

**A name that an imported module does not have is an error**

```metall
use lib

fun f() void {
    lib.reset()
}
```

```module.lib
```

```error
test.met:4:5: symbol not defined in lib: reset
    fun f() void {
        lib.reset()
        ^^^^^^^^^
    }
```

**A module as a value is an error**

```metall
use lib

fun f() void {
    let a = lib
}
```

```module.lib
```

```error
test.met:4:13: lib is a module, not a value
    fun f() void {
        let a = lib
                ^^^
    }
```

**A call of a module is an error**

```metall
use lib

fun f() void {
    lib()
}
```

```module.lib
```

```error
test.met:4:5: cannot call module lib
    fun f() void {
        lib()
        ^^^
    }
```

**A type of a module that is not imported is an error**

```metall
fun f(p lib.Point) void {}
```

```error
test.met:1:9: module not found: lib
    fun f(p lib.Point) void {}
            ^^^^^^^^^
```

**A function of another module that is not `pub` is an error**

```metall
use lib

fun f() void {
    lib.reset()
}
```

```module.lib
fun reset() void {}
```

```error
test.met:4:5: lib.reset is not public
    fun f() void {
        lib.reset()
        ^^^^^^^^^
    }
```

**A type of another module that is not `pub` is an error**

```metall
use lib

fun f(p lib.Point) void {}
```

```module.lib
struct Point {}
```

```error
test.met:3:9: lib.Point is not public
    
    fun f(p lib.Point) void {}
            ^^^^^^^^^
```

**A method of another module that is not `pub` is an error**

```metall
use lib

fun f() void {
    lib.Point.reset()
}
```

```module.lib
pub struct Point {}

fun Point.reset() void {}
```

```error
test.met:4:15: method lib.Point.reset is not public
    fun f() void {
        lib.Point.reset()
                  ^^^^^
    }
```

**A method of another module does not satisfy a shape whose function is not `pub`**

Nobody can call `lib.Point.show` outside of `lib`, and `print` cannot do it through its shape either.

```metall
use lib

shape Show {
    fun Show.show(s Show) void
}

fun print<T Show>(value T) void {
    value.show()
}

fun f(p lib.Point) void {
    print(p)
}
```

```module.lib
pub struct Point {}

fun Point.show(p Point) void {}
```

```error
test.met:12:5: type lib.Point does not satisfy shape Show: its function show is private to the module of the shape
    fun f(p lib.Point) void {
        print(p)
        ^^^^^^^^
    }
```

**A `pub` method of another module does not satisfy a shape whose function is not `pub`**

```metall
use lib

shape Show {
    fun Show.show(s Show) void
}

fun print<T Show>(value T) void {
    value.show()
}

fun f(p lib.Point) void {
    print(p)
}
```

```module.lib
pub struct Point {}

pub fun Point.show(p Point) void {}
```

```error
test.met:12:5: type lib.Point does not satisfy shape Show: its function show is private to the module of the shape
    fun f(p lib.Point) void {
        print(p)
        ^^^^^^^^
    }
```

**A method that is not `pub` satisfies a shape of its own module, also if another module makes the call**

The module `lib` has the shape and the method, so `lib.print` can call `Point.show`.

```metall
use lib

fun f(p lib.Point) void {
    lib.print(p)
}
```

```module.lib
shape Show {
    fun Show.show(s Show) void
}

pub fun print<T Show>(value T) void {
    value.show()
}

pub struct Point {}

fun Point.show(p Point) void {}
```

```error
```

**A new struct with a field that is not `pub` in another module is an error**

```metall
use lib

fun f() lib.Point {
    lib.Point(1)
}
```

```module.lib
pub struct Point {
    x Int
}
```

```error
test.met:4:5: cannot construct lib.Point from outside its module: field x is not public
    fun f() lib.Point {
        lib.Point(1)
        ^^^^^^^^^^^^
    }
```

**A field of another module that is not `pub` is an error**

```metall
use lib

fun f(p lib.Point) Int {
    p.x
}
```

```module.lib
pub struct Point {
    x Int
}
```

```error
test.met:4:7: field lib.Point.x is not public
    fun f(p lib.Point) Int {
        p.x
          ^
    }
```

**The module `lib_test` can use what is not `pub` in `lib`**

```metall
use lib_test
```

```module.lib_test
use lib

fun f(p lib.Point) void {
    lib.Point.reset()
    lib.reset()
}
```

```module.lib
struct Point {}

fun Point.reset() void {}

fun reset() void {}
```

```error
```

**The use of a module through another one that imports it is an error**

```metall
use lib

fun f() void {
    lib.other.reset()
}
```

```module.lib
use other
```

```module.other
pub fun reset() void {}
```

```error
test.met:4:5: lib.other is not public
    fun f() void {
        lib.other.reset()
        ^^^^^^^^^
    }
```

**Two types with the same name are shown with their modules**

```metall
use shapes.flat

struct Point {}

fun f(p flat.Point) Point {
    p
}
```

```module.shapes.flat
pub struct Point {}
```

```error
test.met:6:5: type mismatch: expected test.Point, got shapes.flat.Point
    fun f(p flat.Point) Point {
        p
        ^
    }
```

**A module with the name `llvm` is an error**

```metall
use llvm
```

```module.llvm
fun trap() void {}
```

```error
lib/llvm.met:1:1: reserved module name: llvm (used by LLVM)
    fun trap() void {}
    ^
```

## `main`

**A program with a `main` gets an entry that calls it and returns 0**

```metall
fun main() void {}
```

```core
fun test.main() void {
}

entry
export main
fun main(argc I32, argv Ptr<Ptr<U8>>) I32 {
    runtime$entry.start(argc, argv)
    test.main()
    0
}
```

**The entry of a `main` that can fail prints the name of the error and returns 1**

```metall
fun main() !void {}
```

```core
fun test.main() Result<void> {
    Result<void>({
    })
}

entry
export main
fun main(argc I32, argv Ptr<Ptr<U8>>) I32 {
    runtime$entry.start(argc, argv)
    match test.main() {
        case void: 0
        case Err error: {
            DebugIntern.print_str("failed: ", 2, false)
            DebugIntern.print_str(Err.enum_data(error).*.debug_name, 2, true)
            1
        }
    }
}
```

**The entry has no parameters on wasm**

```metall wasm32
fun main() void {}
```

```core
fun test.main() void {
}

entry
export main
fun main() I32 {
    runtime$entry.start()
    test.main()
    0
}
```

**A `main` in an imported module is not the entry**

```metall
use lib
```

```module.lib
fun main() void {}
```

```core
fun lib.main() void {
}
```

**A `main` in a function body is not the entry, so it can have a parameter**

```metall
fun f() void {
    fun main(a Int) void {}
}
```

```error
```

**A `main` that returns an `Int` is an error**

```metall
fun main() Int {
    1
}
```

```error
test.met:1:12: main function must return void or !void
    fun main() Int {
               ^^^
        1
```

## Exports

**An export is a function with a C name that calls its target**

```metall
fun add(a Int, b Int) Int {
    a + b
}

export metall_add = add
```

```core
fun test.add(a Int, b Int) Int {
    a + b
}

export metall_add
fun test.metall_add(a Int, b Int) Int {
    test.add(a, b)
}
```

**Two exports of one function are two functions**

```metall
fun reset() void {}

export clear = reset
export start_again = reset
```

```core
fun test.reset() void {
}

export clear
fun test.clear() void {
    test.reset()
}

export start_again
fun test.start_again() void {
    test.reset()
}
```

**An export calls `std.cpu.init` first if the program uses `std.cpu`**

A C program can call `metall_width` before anything else of the library has run.

```metall
use std.cpu

fun width() Int {
    16
}

export metall_width = width
```

```module.std.cpu
fun init() void {}
```

```core
fun std$cpu.init() void {
}

fun test.width() Int {
    16
}

export metall_width
fun test.metall_width() Int {
    std$cpu.init()
    test.width()
}
```

**An export of a function of another module is an error**

```metall
use lib

export metall_reset = lib.reset
```

```module.lib
pub fun reset() void {}
```

```error
test.met:3:23: export target must be declared in the current main module
    
    export metall_reset = lib.reset
                          ^^^^^^^^^
```

**An export in an imported module is an error**

```metall
use lib
```

```module.lib
fun reset() void {}

export metall_reset = reset
```

```error
lib/lib.met:3:8: export is only allowed in the main module
    
    export metall_reset = reset
           ^^^^^^^^^^^^
```

**An export with the name of a C function that the runtime calls is an error**

```metall
fun save(n Int) void {}

export write = save
```

```error
test.met:3:8: cannot export a function as `write`: the runtime uses this name
    
    export write = save
           ^^^^^
```

**An export with the name of a function of the prelude is an error**

```metall
fun stop() void {}

export panic = stop
```

```error
test.met:3:8: cannot export a function as `panic`: the runtime uses this name
    
    export panic = stop
           ^^^^^
```

**An export can have the name of a reserved word of C or C++**

The compiler does not look at the word. A C compiler that reads the header of
this program refuses it, and JavaScript can call `double` in a wasm module.

```metall
fun twice(n Int) Int {
    2 * n
}

export double = twice
```

```core
fun test.twice(n Int) Int {
    2 * n
}

export double
fun test.double(n Int) Int {
    test.twice(n)
}
```

**An export with the name of an `extern` function of the program is an error**

A call of `abs` would reach `distance` and not the function of the C library.

```metall
extern fun abs(n I32) I32

fun distance(n I32) I32 {
    n
}

export abs = distance
```

```error
test.met:7:8: cannot export a function as `abs`: an `extern` function of the program has this name
    
    export abs = distance
           ^^^
```

**An export of a generic function is an error, also with its type arguments**

```metall
fun id<T>(value T) T {
    value
}

export metall_id = id.<Int>
```

```error
test.met:5:20: cannot export a generic function
    
    export metall_id = id.<Int>
                       ^^^^^^^^
```

**An export with a type argument for a function without type parameters is an error**

```metall
fun reset() void {}

export metall_reset = reset.<Int>
```

```error
test.met:3:23: type argument count mismatch: expected 0, got 1
    
    export metall_reset = reset.<Int>
                          ^^^^^^^^^^^
```

## The standard library

**The body of `args` in `std.os` never runs, because the runtime has the arguments of the program**

```metall
use std.os

fun count() Int {
    os.args().len
}
```

```module.std.os
pub fun args() []Str {
    panic("implemented by the runtime")
}
```

```core
runtime fun std$os.args() []Str

fun test.count() Int {
    std$os.args().len
}
```

**`debug.location()` as a default is an error**

It could mean the line of `log` or the line of the call.

```metall
use std.debug

fun log(at Str = debug.location()) void {}
```

```error
test.met:3:18: default value must be a constant expression
    
    fun log(at Str = debug.location()) void {}
                     ^^^^^^^^^^^^^^^^
```

## The prelude

**A field of the prelude that is not `pub` is an error**

```metall
fun f(s Str) void {
    _ = s.data
}
```

```error
test.met:2:11: field Str.data is not public
    fun f(s Str) void {
        _ = s.data
              ^^^^
    }
```

**A value of a type without a `fmt` cannot be written to a `StrWriter`**

```metall
struct Point {
    x Int
}

fun show(sw &mut StrWriter) void {
    sw.write(Point(1))
}
```

```error
test.met:6:5: type test.Point does not satisfy shape HasFmt: missing method fmt
    fun show(sw &mut StrWriter) void {
        sw.write(Point(1))
        ^^^^^^^^^^^^^^^^^^
    }
```

**A prelude without a type that the compiler needs is an error**

```metall
fun main() void {}
```

```module.prelude.prelude_min
pub struct Void_ {}
```

```error
lib/prelude/prelude_min.met:1:1: the library is broken: this file has to declare `Never_`
    pub struct Void_ {}
    ^
```
