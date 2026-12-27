# MIR Tests

## `let`

**A `let` stores its value in the local, and a use of the local copies it**

```metall
fun f(n Int) Int {
    let a = n
    a
}
```

```mir
fun test.f(n#0 Int) Int {
    block b0 locals n#0 Int, a#1 Int {
        a#1 = copy n#0
        s1 = copy a#1
        return s1
    }
}
```

## `_ =`

**A `_ =` with a local does not read the local**

```metall
fun f(a Int) void {
    _ = a
}
```

```mir
fun test.f(a#0 Int) void {
    block b0 locals a#0 Int {
        return
    }
}
```

## Assignments

**A `^=` stores the address of its place, and reads the place before the value changes it**

```metall
fun f() void {
    mut x = 1
    x ^= {
        x = 5
        2
    }
}
```

```mir
fun test.f() void {
    block b0 locals mut x#0 Int, place#1 &mut Int, temp#2 Int {
        x#0 = 1
        place#1 = address x#0
        s2 = copy place#1.*
        block b1 {
            x#0 = 5
            temp#2 = 2
        }
        s6 = copy temp#2
        place#1.* = bit_xor s2, s6
        return
    }
}
```

**An assignment to a field stores into a place inside the local**

```metall
struct Point {
    x Int
}

struct Circle {
    center Point
}

fun f(c Circle) void {
    mut d = c
    d.center.x = 2
}
```

```mir
fun test.f(c#0 test.Circle) void {
    block b0 locals c#0 test.Circle, mut d#1 test.Circle {
        d#1 = copy c#0
        d#1.center.x = 2
        return
    }
}
```

**The result of a call is assigned in a statement of its own, because the function can still read the old value**

```metall
fun turn(xs &[2]Int) [2]Int {
    [xs[1], xs[0]]
}

fun f() void {
    mut xs = [1, 2]
    xs = turn(&xs)
}
```

```mir
fun test.turn(xs#0 &[2]Int) [2]Int {
    block b0 locals xs#0 &[2]Int {
        s0 = copy xs#0.*[1]
        s1 = copy xs#0.*[0]
        s2 = array [2]Int(s0, s1)
        return s2
    }
}

fun test.f() void {
    block b0 locals mut xs#0 [2]Int {
        xs#0 = array [2]Int(1, 2)
        s1 = address xs#0
        s2 = call test.turn(s1)
        xs#0 = s2
        return
    }
}
```

**An assignment through a reference takes the address before the value changes the reference**

```metall
fun f(a &mut Int, b &mut Int) void {
    mut target = a
    target.* = {
        target = b
        5
    }
}
```

```mir
fun test.f(a#0 &mut Int, b#1 &mut Int) void {
    block b0 locals a#0 &mut Int, b#1 &mut Int, mut target#2 &mut Int, temp#3 &mut Int {
        target#2 = copy a#0
        temp#3 = address target#2.*
        block b1 {
            target#2 = copy b#1
            temp#3.* = 5
        }
        return
    }
}
```

## Constants

**A constant is data, and a use copies it from there**

```metall
struct Pair { n Int  s Str }

let pair = Pair(1, "a")
let s = &pair.s

fun f() Pair {
    pair
}
```

```mir
static test.pair test.Pair = struct test.Pair(1, "a")
static test.s &Str = address test.pair.s

fun test.f() test.Pair {
    block b0 {
        s0 = copy test.pair
        return s0
    }
}
```

## References

**A field behind two references is one place**

```metall
struct Point {
    x Int
}

struct Line {
    start &mut Point
}

fun f(l &mut Line) void {
    l.start.x = 1
}
```

```mir
fun test.f(l#0 &mut test.Line) void {
    block b0 locals l#0 &mut test.Line, temp#1 &mut Int {
        temp#1 = address l#0.*.start.*.x
        temp#1.* = 1
        return
    }
}
```

**A reference to the result of a call points at a temporary**

```metall
fun one() Int {
    1
}

fun f() void {
    let r = &one()
}
```

```mir
fun test.one() Int {
    block b0 {
        return 1
    }
}

fun test.f() void {
    block b0 locals r#0 &Int, temp#1 Int {
        temp#1 = call test.one()
        r#0 = address temp#1
        return
    }
}
```

**A temporary of a named argument lives as long as the block around the call**

```metall
struct Pair {
    n Int
    ref &Int
}

fun one() Int {
    1
}

fun two() Int {
    2
}

fun f() void {
    let p = Pair(ref = &one(), n = two())
}
```

```mir
fun test.one() Int {
    block b0 {
        return 1
    }
}

fun test.two() Int {
    block b0 {
        return 2
    }
}

fun test.f() void {
    block b0 locals p#2 test.Pair, ref#0 &Int, temp#3 Int, n#1 Int {
        temp#3 = call test.one()
        ref#0 = address temp#3
        n#1 = call test.two()
        s3 = copy n#1
        s4 = copy ref#0
        p#2 = struct test.Pair(s3, s4)
        return
    }
}
```

**A temporary on the right side of an `and` lives as long as the block around the `and`**

```metall
fun is_set(r &mut Int) Bool {
    true
}

fun f(a Bool) Bool {
    a and is_set(&mut 1)
}
```

```mir
fun test.is_set(r#0 &mut Int) Bool {
    block b0 locals r#0 &mut Int {
        return true
    }
}

fun test.f(a#0 Bool) Bool {
    block b0 locals a#0 Bool, temp#1 Bool, temp#2 Int {
        s0 = copy a#0
        if s0 b1 {
            temp#2 = 1
            s3 = address temp#2
            temp#1 = call test.is_set(s3)
        } else b2 {
            temp#1 = false
        }
        s6 = copy temp#1
        return s6
    }
}
```

**A temporary in the condition of a loop lives for one iteration**

```metall
fun is_set(r &mut Int) Bool {
    true
}

fun f() void {
    for is_set(&mut 1) {}
}
```

```mir
fun test.is_set(r#0 &mut Int) Bool {
    block b0 locals r#0 &mut Int {
        return true
    }
}

fun test.f() void {
    block b0 {
        loop b1 locals temp#0 Int {
            temp#0 = 1
            s2 = address temp#0
            s3 = call test.is_set(s2)
            if s3 b2 {
            } else b3 {
                break b1
            }
        }
        return
    }
}
```

**A `_ =` with a value behind a reference does not read it, but still calls the function in front**

```metall
fun same(r &Int) &Int {
    r
}

fun f(r &Int) void {
    _ = same(r).*
}
```

```mir
fun test.same(r#0 &Int) &Int {
    block b0 locals r#0 &Int {
        s0 = copy r#0
        return s0
    }
}

fun test.f(r#0 &Int) void {
    block b0 locals r#0 &Int, temp#1 &Int {
        s0 = copy r#0
        temp#1 = call test.same(s0)
        return
    }
}
```

## Blocks

**A block stores its value for the block around it, and its own locals end with it**

```metall
fun f(n Int) Int {
    let a = {
        let b = n
        b
    }
    a
}
```

```mir
fun test.f(n#0 Int) Int {
    block b0 locals n#0 Int, a#2 Int {
        block b1 locals b#1 Int {
            b#1 = copy n#0
            a#2 = copy b#1
        }
        s3 = copy a#2
        return s3
    }
}
```

**There is no code behind a block with a `defer` that never ends**

```metall
fun f() Int {
    let a = {
        defer { for {} }
        1
    }
    let b = a
    b
}
```

```mir
fun test.f() Int {
    block b0 locals a#1 Int {
        block b1 locals result#0 Int {
            result#0 = 1
            block b2 {
                loop b3 {
                }
                unreachable
            }
            unreachable
        }
        unreachable
    }
}
```

## Control flow

**An `if` with a value stores the value of either branch in the same temporary**

```metall
fun f(a Bool) Int {
    if a {
        1
    } else {
        2
    }
}
```

```mir
fun test.f(a#0 Bool) Int {
    block b0 locals a#0 Bool, temp#1 Int {
        s0 = copy a#0
        if s0 b1 {
            temp#1 = 1
        } else b2 {
            temp#1 = 2
        }
        s4 = copy temp#1
        return s4
    }
}
```

**A branch that returns stores nothing**

```metall
fun f(a Bool) Int {
    let b = if a {
        1
    } else {
        return 2
    }
    b
}
```

```mir
fun test.f(a#0 Bool) Int {
    block b0 locals a#0 Bool, b#1 Int {
        s0 = copy a#0
        if s0 b1 {
            b#1 = 1
        } else b2 {
            return 2
        }
        s4 = copy b#1
        return s4
    }
}
```

**A `break` and a `continue` name the body of their loop**

```metall
fun f(a Bool) void {
    for {
        if a {
            break
        }
        continue
    }
}
```

```mir
fun test.f(a#0 Bool) void {
    block b0 locals a#0 Bool {
        loop b1 {
            s1 = copy a#0
            if s1 b2 {
                break b1
            } else b3 {
            }
            continue b1
        }
        return
    }
}
```

**Nothing is reached behind a loop without a `break`**

```metall
fun f() Int {
    for {
        return 1
    }
}
```

```mir
fun test.f() Int {
    block b0 {
        loop b1 {
            return 1
        }
        unreachable
    }
}
```

**Nothing is reached behind an `if` whose two branches return**

```metall
fun f(a Bool) Int {
    if a {
        return 1
    } else {
        return 2
    }
}
```

```mir
fun test.f(a#0 Bool) Int {
    block b0 locals a#0 Bool {
        s0 = copy a#0
        if s0 b1 {
            return 1
        } else b2 {
            return 2
        }
        unreachable
    }
}
```

**A `break` behind a `defer` that never ends does not end its loop**

```metall
fun f() void {
    for {
        defer { for {} }
        break
    }
}
```

```mir
fun test.f() void {
    block b0 {
        loop b1 {
            block b2 {
                loop b3 {
                }
                unreachable
            }
            unreachable
        }
        unreachable
    }
}
```

## `match`

**A `match` is one `switch` over the numbers of the variants**

```metall
enum Color U8 = red = 10 | green = 20 | blue = 30

fun f(c Color) Int {
    match c {
        case Color.red or Color.blue: 1
        else: 2
    }
}
```

```mir
fun test.f(c#0 test.Color) Int {
    block b0 locals c#0 test.Color, temp#1 Int {
        s0 = copy c#0
        switch s0 {
            10, 30: b1 {
                temp#1 = 1
            }
            else: b2 {
                temp#1 = 2
            }
        }
        s4 = copy temp#1
        return s4
    }
}
```

**The name that a case binds is a local of the block of the case**

```metall
enum Color U8 = red | blue

fun f(c Color) void {
    match c {
        case Color.red x: _ = x
        case Color.blue: {}
    }
}
```

```mir
fun test.f(c#0 test.Color) void {
    block b0 locals c#0 test.Color {
        s0 = copy c#0
        switch s0 {
            0: b1 locals x#1 test.Color {
                x#1 = copy c#0
            }
            1: b2 {
                block b3 {
                }
            }
        }
        return
    }
}
```

**A `match` with an `if` is a loop, and every case leaves it with a `break`**

If `b` is false, control gets to the second `switch`.

```metall
enum Color U8 = red | blue

fun f(c Color, b Bool) Int {
    match c {
        case Color.red if b: 1
        case Color.red: 2
        case Color.blue: 3
    }
}
```

```mir
fun test.f(c#0 test.Color, b#1 Bool) Int {
    block b0 locals c#0 test.Color, b#1 Bool, temp#2 Int, temp#3 test.Color {
        temp#3 = copy c#0
        loop b1 {
            s2 = copy temp#3
            switch s2 {
                0: b2 {
                    s4 = copy b#1
                    if s4 b3 {
                        temp#2 = 1
                        break b1
                    } else b4 {
                    }
                }
                else: b5 {
                }
            }
            s8 = copy temp#3
            switch s8 {
                0: b6 {
                    temp#2 = 2
                    break b1
                }
                1: b7 {
                    temp#2 = 3
                    break b1
                }
            }
            unreachable
        }
        s15 = copy temp#2
        return s15
    }
}
```

**A `match` with an `if` on a reference reads the variant only once**

The function `g` can change `c`.

```metall
enum Color U8 = red | blue

fun g(c &mut Color) Bool {
    true
}

fun f(c &mut Color) void {
    match c {
        case Color.red if g(c): {}
        else: {}
    }
}
```

```mir
fun test.g(c#0 &mut test.Color) Bool {
    block b0 locals c#0 &mut test.Color {
        return true
    }
}

fun test.f(c#0 &mut test.Color) void {
    block b0 locals c#0 &mut test.Color, temp#1 &mut test.Color, temp#2 test.Color {
        temp#1 = copy c#0
        temp#2 = copy temp#1.*
        loop b1 {
            s3 = copy temp#2
            switch s3 {
                0: b2 {
                    s5 = copy c#0
                    s6 = call test.g(s5)
                    if s6 b3 {
                        block b4 {
                        }
                        break b1
                    } else b5 {
                    }
                }
                else: b6 {
                }
            }
            s10 = copy temp#2
            switch s10 {
                else: b7 {
                    block b8 {
                    }
                    break b1
                }
            }
            unreachable
        }
        return
    }
}
```

**A `match` with an `if` on a reference to a union reads the variant only once**

The function `g` can change `s`.

```metall
union Shape = Int | Str

fun g(s &mut Shape) Bool {
    true
}

fun f(s &mut Shape) void {
    match s {
        case Int if g(s): {}
        else: {}
    }
}
```

```mir
fun test.g(s#0 &mut test.Shape) Bool {
    block b0 locals s#0 &mut test.Shape {
        return true
    }
}

fun test.f(s#0 &mut test.Shape) void {
    block b0 locals s#0 &mut test.Shape, temp#1 &mut test.Shape, temp#2 Int {
        temp#1 = copy s#0
        temp#2 = copy temp#1.*.tag
        loop b1 {
            s3 = copy temp#2
            switch s3 {
                0: b2 {
                    s5 = copy s#0
                    s6 = call test.g(s5)
                    if s6 b3 {
                        block b4 {
                        }
                        break b1
                    } else b5 {
                    }
                }
                else: b6 {
                }
            }
            s10 = copy temp#2
            switch s10 {
                else: b7 {
                    block b8 {
                    }
                    break b1
                }
            }
            unreachable
        }
        return
    }
}
```

**Nothing is reached behind a `match` whose cases all return**

```metall
enum Color U8 = red | blue

fun f(c Color) Int {
    match c {
        case Color.red: return 1
        case Color.blue: return 2
    }
}
```

```mir
fun test.f(c#0 test.Color) Int {
    block b0 locals c#0 test.Color {
        s0 = copy c#0
        switch s0 {
            0: b1 {
                return 1
            }
            1: b2 {
                return 2
            }
        }
        unreachable
    }
}
```

## Unions

**A new union has the position of its variant**

```metall
union Shape = Int | Str

fun f() Shape {
    "a"
}
```

```mir
fun test.f() test.Shape {
    block b0 {
        s0 = union test.Shape.1("a")
        return s0
    }
}
```

**A `&mut` becomes the variant `&mut Int`, also if `&Int` is the first variant**

```metall
union Target = &Int | &mut Int

fun f(n &mut Int) Target {
    n
}
```

```mir
fun test.f(n#0 &mut Int) test.Target {
    block b0 locals n#0 &mut Int {
        s0 = copy n#0
        s1 = union test.Target.1(s0)
        return s1
    }
}
```

**A `[]mut U8` becomes the variant `[]mut U8`, also if `[]U8` is the first variant**

```metall
union Bytes = []U8 | []mut U8

fun f(b []mut U8) Bytes {
    b
}
```

```mir
fun test.f(b#0 []mut U8) test.Bytes {
    block b0 locals b#0 []mut U8 {
        s0 = copy b#0
        s1 = union test.Bytes.1(s0)
        return s1
    }
}
```

**A function with `noescape` becomes the variant that has `noescape`, also if a variant without it is the first**

```metall
union Reader = fun(&Int) Int | fun(noescape &Int) Int

fun f(read fun(noescape &Int) Int) Reader {
    read
}
```

```mir
fun test.f(read#0 fun(noescape &Int) Int) test.Reader {
    block b0 locals read#0 fun(noescape &Int) Int {
        s0 = copy read#0
        s1 = union test.Reader.1(s0)
        return s1
    }
}
```

**A `match` on a union is a `switch` over its tag**

```metall
union Shape = Int | Str | Bool

fun f(s Shape) Int {
    match s {
        case Int or Str: 1
        else: 2
    }
}
```

```mir
fun test.f(s#0 test.Shape) Int {
    block b0 locals s#0 test.Shape, temp#1 Int {
        s0 = copy s#0.tag
        switch s0 {
            0, 1: b1 {
                temp#1 = 1
            }
            2: b2 {
                temp#1 = 2
            }
        }
        s4 = copy temp#1
        return s4
    }
}
```

**The name that a case binds is a copy of the variant**

```metall
union Shape = Int | Str

fun f(s Shape) void {
    match s {
        case Int n: _ = n
        case Str: {}
    }
}
```

```mir
fun test.f(s#0 test.Shape) void {
    block b0 locals s#0 test.Shape {
        s0 = copy s#0.tag
        switch s0 {
            0: b1 locals n#1 Int {
                n#1 = copy s#0.as<Int>
            }
            1: b2 {
                block b3 {
                }
            }
        }
        return
    }
}
```

**A case with a subset copies the open enum out of the union before its `if` looks at the variant**

```metall
enum AppErr U32
enum IOErr AppErr = broken

union Answer = Int | AppErr

fun f(a Answer) void {
    match a {
        case IOErr e: _ = e
        else: {}
    }
}
```

```mir
fun test.f(a#0 test.Answer) void {
    block b0 locals a#0 test.Answer, temp#2 test.Answer {
        temp#2 = copy a#0
        loop b1 {
            s2 = copy temp#2.tag
            switch s2 {
                1: b2 locals e#1 test.IOErr, temp#3 Bool {
                    e#1 = copy temp#2.as<test.AppErr>.as<test.IOErr>
                    s5 = copy e#1
                    switch s5 {
                        0: b3 {
                            temp#3 = true
                        }
                        else: b4 {
                            temp#3 = false
                        }
                    }
                    s9 = copy temp#3
                    if s9 b5 {
                        break b1
                    } else b6 {
                    }
                }
                else: b7 {
                }
            }
            s12 = copy temp#2.tag
            switch s12 {
                else: b8 {
                    block b9 {
                    }
                    break b1
                }
            }
            unreachable
        }
        return
    }
}
```

**The name that a case binds by reference is the address of the variant**

```metall
union Shape = Int | Str

fun f(s &mut Shape) void {
    match s {
        case Int &mut n: n.* = 1
        case Str: {}
    }
}
```

```mir
fun test.f(s#0 &mut test.Shape) void {
    block b0 locals s#0 &mut test.Shape {
        s0 = copy s#0.*.tag
        switch s0 {
            0: b1 locals n#1 &mut Int {
                n#1 = address s#0.*.as<Int>
                n#1.* = 1
            }
            1: b2 {
                block b3 {
                }
            }
        }
        return
    }
}
```

## Operators

**An addition that overflows panics**

```metall
fun f(a Int) Int {
    a + 1
}
```

```mir
fun test.f(a#0 Int) Int {
    block b0 locals a#0 Int {
        s0 = copy a#0
        s1 = checked add s0, 1 else b1 {
            call panic("integer overflow", "test.met:2:5")
            unreachable
        }
        return s1
    }
}
```

**An addition at the opt level `fast` wraps around**

```metall fast
fun f(a Int) Int {
    a + 1
}
```

```mir
fun test.f(a#0 Int) Int {
    block b0 locals a#0 Int {
        s0 = copy a#0
        s1 = wrap_add s0, 1
        return s1
    }
}
```

**A division panics if the divisor is 0, or if the result does not fit**

```metall
fun f(a I8, b I8) I8 {
    a / b
}
```

```mir
fun test.f(a#0 I8, b#1 I8) I8 {
    block b0 locals a#0 I8, b#1 I8 {
        s0 = copy a#0
        s1 = copy b#1
        s2 = equal s1, 0
        if s2 b1 {
            call panic("division by zero", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s6 = equal s0, -128
        s7 = equal s1, -1
        s8 = bit_and s6, s7
        if s8 b3 {
            call panic("integer overflow", "test.met:2:5")
            unreachable
        } else b4 {
        }
        s12 = div s0, s1
        return s12
    }
}
```

**A division at the opt level `fast` panics only if the divisor is 0**

```metall fast
fun f(a I8, b I8) I8 {
    a / b
}
```

```mir
fun test.f(a#0 I8, b#1 I8) I8 {
    block b0 locals a#0 I8, b#1 I8 {
        s0 = copy a#0
        s1 = copy b#1
        s2 = equal s1, 0
        if s2 b1 {
            call panic("division by zero", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s6 = div s0, s1
        return s6
    }
}
```

**A division of unsigned numbers panics only if the divisor is 0**

```metall
fun f(a U8, b U8) U8 {
    a / b
}
```

```mir
fun test.f(a#0 U8, b#1 U8) U8 {
    block b0 locals a#0 U8, b#1 U8 {
        s0 = copy a#0
        s1 = copy b#1
        s2 = equal s1, 0
        if s2 b1 {
            call panic("division by zero", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s6 = div s0, s1
        return s6
    }
}
```

**An operation on floats never panics**

```metall
fun f(a Float, b Float) Float {
    a + b / 0.0
}
```

```mir
fun test.f(a#0 Float, b#1 Float) Float {
    block b0 locals a#0 Float, b#1 Float {
        s0 = copy a#0
        s1 = copy b#1
        s2 = div s1, 0.0
        s3 = add s0, s2
        return s3
    }
}
```

**A `-x` of a float is one statement**

```metall
fun f(a Float) Float {
    -a
}
```

```mir
fun test.f(a#0 Float) Float {
    block b0 locals a#0 Float {
        s0 = copy a#0
        s1 = negate s0
        return s1
    }
}
```

**A shift panics if the count is negative or not less than the width**

```metall
fun f(a I8, b I8) I8 {
    a << b
}
```

```mir
fun test.f(a#0 I8, b#1 I8) I8 {
    block b0 locals a#0 I8, b#1 I8 {
        s0 = copy a#0
        s1 = copy b#1
        s2 = greater_equal s1, 8
        s3 = less s1, 0
        s4 = bit_or s2, s3
        if s4 b1 {
            call panic("shift count out of range", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s8 = shl s0, s1
        return s8
    }
}
```

**A shift of unsigned numbers panics only if the count is not less than the width**

```metall
fun f(a U8, b U8) U8 {
    a << b
}
```

```mir
fun test.f(a#0 U8, b#1 U8) U8 {
    block b0 locals a#0 U8, b#1 U8 {
        s0 = copy a#0
        s1 = copy b#1
        s2 = greater_equal s1, 8
        if s2 b1 {
            call panic("shift count out of range", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s6 = shl s0, s1
        return s6
    }
}
```

**An addition of runes panics if the result is no valid rune**

```metall fast
fun f(a Rune) Rune {
    a + 1
}
```

```mir
fun test.f(a#0 Rune) Rune {
    block b0 locals a#0 Rune {
        s0 = copy a#0
        s1 = wrap_add s0, 1
        s2 = greater s1, 1114111
        s3 = greater_equal s1, 55296
        s4 = less_equal s1, 57343
        s5 = bit_and s3, s4
        s6 = bit_or s2, s5
        if s6 b1 {
            call panic("illegal rune", "test.met:2:5")
            unreachable
        } else b2 {
        }
        return s1
    }
}
```

## Arrays

**The three ways to make an array are one statement each**

```metall
fun f(n Int) void {
    let a = [n, 2]
    let b = [4 of n]
    let c = unsafe [4 uninit Int]
}
```

```mir
fun test.f(n#0 Int) void {
    block b0 locals n#0 Int, a#1 [2]Int, b#2 [4]Int, c#3 [4]Int {
        s0 = copy n#0
        a#1 = array [2]Int(s0, 2)
        s2 = copy n#0
        b#2 = fill [4]Int(s2)
        c#3 = uninit [4]Int
        return
    }
}
```

**An index panics if it is negative or not below the length**

```metall
fun f(a [2]Int, i Int) Int {
    a[i]
}
```

```mir
fun test.f(a#0 [2]Int, i#1 Int) Int {
    block b0 locals a#0 [2]Int, i#1 Int {
        s0 = copy i#1
        s1 = unsigned greater_equal s0, 2
        if s1 b1 {
            call panic("index out of bounds", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s5 = copy a#0[s0]
        return s5
    }
}
```

**An index is checked at the opt level `fast` too**

```metall fast
fun f(a [2]Int, i Int) Int {
    a[i]
}
```

```mir
fun test.f(a#0 [2]Int, i#1 Int) Int {
    block b0 locals a#0 [2]Int, i#1 Int {
        s0 = copy i#1
        s1 = unsigned greater_equal s0, 2
        if s1 b1 {
            call panic("index out of bounds", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s5 = copy a#0[s0]
        return s5
    }
}
```

**A constant index has no check**

```metall
fun f(a [2]Int) Int {
    a[1]
}
```

```mir
fun test.f(a#0 [2]Int) Int {
    block b0 locals a#0 [2]Int {
        s0 = copy a#0[1]
        return s0
    }
}
```

**The address of an array is taken before the index can change the reference to it**

```metall
fun next() Int {
    next()
}

fun f(a &mut [2]Int) void {
    mut r = a
    r[next()] = 5
}
```

```mir
fun test.next() Int {
    block b0 {
        s0 = call test.next()
        return s0
    }
}

fun test.f(a#0 &mut [2]Int) void {
    block b0 locals a#0 &mut [2]Int, mut r#1 &mut [2]Int, temp#2 &mut [2]Int {
        r#1 = copy a#0
        temp#2 = address r#1.*
        s2 = call test.next()
        s3 = unsigned greater_equal s2, 2
        if s3 b1 {
            call panic("index out of bounds", "test.met:7:5")
            unreachable
        } else b2 {
        }
        temp#2.*[s2] = 5
        return
    }
}
```

**A `match` on an element reads it in its place**

```metall
fun f(a [2]?Int, i Int) void {
    match a[i] {
        case Int n: {}
        case None: {}
    }
}
```

```mir
fun test.f(a#0 [2]Option<Int>, i#1 Int) void {
    block b0 locals a#0 [2]Option<Int>, i#1 Int {
        s0 = copy i#1
        s1 = unsigned greater_equal s0, 2
        if s1 b1 {
            call panic("index out of bounds", "test.met:2:11")
            unreachable
        } else b2 {
        }
        s5 = copy a#0[s0].tag
        switch s5 {
            0: b3 locals n#2 Int {
                n#2 = copy a#0[s0].as<Int>
                block b4 {
                }
            }
            1: b5 {
                block b6 {
                }
            }
        }
        return
    }
}
```

**A `match` on an element with a constant index does not copy it**

```metall
fun f(a [2]?Int) void {
    match a[1] {
        case Int n: {}
        case None: {}
    }
}
```

```mir
fun test.f(a#0 [2]Option<Int>) void {
    block b0 locals a#0 [2]Option<Int> {
        s0 = copy a#0[1].tag
        switch s0 {
            0: b1 locals n#1 Int {
                n#1 = copy a#0[1].as<Int>
                block b2 {
                }
            }
            1: b3 {
                block b4 {
                }
            }
        }
        return
    }
}
```

**The length of another array as an index is checked, because it can be outside**

```metall
fun f(a [2]Int, b [5]Int) Int {
    a[b.len]
}
```

```mir
fun test.f(a#0 [2]Int, b#1 [5]Int) Int {
    block b0 locals a#0 [2]Int, b#1 [5]Int, temp#2 Int {
        temp#2 = 5
        s1 = copy temp#2
        s2 = unsigned greater_equal s1, 2
        if s2 b1 {
            call panic("index out of bounds", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s6 = copy a#0[s1]
        return s6
    }
}
```

**The length of an array is a constant, but a call in front of it still runs**

```metall
fun f() [2]Int {
    f()
}

fun g() Int {
    f().len
}
```

```mir
fun test.f() [2]Int {
    block b0 {
        s0 = call test.f()
        return s0
    }
}

fun test.g() Int {
    block b0 {
        s0 = call test.f()
        return 2
    }
}
```

**A reference to a length points at a copy**

```metall
fun f(a [2]Int) void {
    let r = &a.len
}
```

```mir
fun test.f(a#0 [2]Int) void {
    block b0 locals a#0 [2]Int, r#1 &Int, temp#2 Int {
        temp#2 = 2
        r#1 = address temp#2
        return
    }
}
```

**An `if` that is assigned to an element writes to the element in both branches**

```metall
fun f(xs &mut [2]Int, i Int, a Bool) void {
    xs[i] = if a {
        1
    } else {
        2
    }
}
```

```mir
fun test.f(xs#0 &mut [2]Int, i#1 Int, a#2 Bool) void {
    block b0 locals xs#0 &mut [2]Int, i#1 Int, a#2 Bool {
        s0 = copy i#1
        s1 = unsigned greater_equal s0, 2
        if s1 b1 {
            call panic("index out of bounds", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s5 = copy a#2
        if s5 b3 {
            xs#0.*[s0] = 1
        } else b4 {
            xs#0.*[s0] = 2
        }
        return
    }
}
```

**A constant with an array is data, and a reference to an element is its address**

```metall
let a = [1, 1]
let b = &a[1]
```

```mir
static test.a [2]Int = array [2]Int(1, 1)
static test.b &Int = address test.a[1]
```

**A constant with the same value in every element has the value once**

```metall
let a = [1000000 of 0]
```

```mir
static test.a [1000000]Int = fill [1000000]Int(0)
```

## Slices

**An index into a slice is compared with the length of the slice, also if it is a constant**

```metall
fun f(s []Int) Int {
    s[1]
}
```

```mir
fun test.f(s#0 []Int) Int {
    block b0 locals s#0 []Int {
        s0 = copy s#0.len
        s1 = unsigned greater_equal 1, s0
        if s1 b1 {
            call panic("index out of bounds", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s5 = copy s#0[1]
        return s5
    }
}
```

**A sub-slice panics if its bounds are not in order between 0 and the length**

```metall
fun f(s []Int, lo Int, hi Int) []Int {
    s[lo..hi]
}
```

```mir
fun test.f(s#0 []Int, lo#1 Int, hi#2 Int) []Int {
    block b0 locals s#0 []Int, lo#1 Int, hi#2 Int {
        s0 = copy lo#1
        s1 = copy hi#2
        s2 = copy s#0.len
        s3 = unsigned greater s0, s1
        s4 = unsigned greater s1, s2
        s5 = bit_or s3, s4
        if s5 b1 {
            call panic("slice out of bounds", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s9 = wrap_sub s1, s0
        s10 = slice []Int(s#0, s0, s9)
        return s10
    }
}
```

**A bound that cannot be wrong is not checked**

```metall
fun f(s []Int, a [4]Int, n Int) void {
    let b = s[2..]
    let c = a[..n]
}
```

```mir
fun test.f(s#0 []Int, a#1 [4]Int, n#2 Int) void {
    block b0 locals s#0 []Int, a#1 [4]Int, n#2 Int, b#3 []Int, c#4 []Int {
        s0 = copy s#0.len
        s1 = unsigned greater 2, s0
        if s1 b1 {
            call panic("slice out of bounds", "test.met:2:13")
            unreachable
        } else b2 {
        }
        s5 = wrap_sub s0, 2
        b#3 = slice []Int(s#0, 2, s5)
        s7 = copy n#2
        s8 = unsigned greater s7, 4
        if s8 b3 {
            call panic("slice out of bounds", "test.met:3:13")
            unreachable
        } else b4 {
        }
        c#4 = slice []Int(a#1, 0, s7)
        return
    }
}
```

**A sub-slice without bounds, and one of an array with constant bounds, have no check**

```metall
fun f(s []Int, a [4]Int) void {
    let b = s[..]
    let c = a[1..3]
}
```

```mir
fun test.f(s#0 []Int, a#1 [4]Int) void {
    block b0 locals s#0 []Int, a#1 [4]Int, b#2 []Int, c#3 []Int {
        s0 = copy s#0.len
        b#2 = slice []Int(s#0, 0, s0)
        c#3 = slice []Int(a#1, 1, 2)
        return
    }
}
```

**The address of an element is taken before the assigned value can change the slice**

```metall
fun f(a []mut Int, b []mut Int) void {
    mut s = a
    s[0] = {
        s = b
        9
    }
}
```

```mir
fun test.f(a#0 []mut Int, b#1 []mut Int) void {
    block b0 locals a#0 []mut Int, b#1 []mut Int, mut s#2 []mut Int, temp#3 &mut Int {
        s#2 = copy a#0
        s1 = copy s#2.len
        s2 = unsigned greater_equal 0, s1
        if s2 b1 {
            call panic("index out of bounds", "test.met:3:5")
            unreachable
        } else b2 {
        }
        temp#3 = address s#2[0]
        block b3 {
            s#2 = copy b#1
            temp#3.* = 9
        }
        return
    }
}
```

**A slice in a constant is a part of another constant**

```metall
let a = [1, 2, 3]
let b = a[1..]
let c = b"abc"
let d []Int = []
```

```mir
static test.a [3]Int = array [3]Int(1, 2, 3)
static test.b []Int = slice []Int(test.a, 1, 2)
static test.c []U8 = b"abc"
static test.d []Int = []
```

## Raw pointers

**A read through a raw pointer copies the value behind it**

```metall
use std.ffi

struct Point {
    x Int
    y Int
}

unsafe fun f(p ffi.Ptr<Point>) Int {
    (unsafe p.read()).y
}
```

```mir
fun test.f(p#0 Ptr<test.Point>) Int {
    block b0 locals p#0 Ptr<test.Point>, temp#1 test.Point {
        temp#1 = copy p#0.*
        s1 = copy temp#1.y
        return s1
    }
}
```

**A write goes to where the raw pointer points before its value is evaluated**

```metall
use std.ffi

unsafe fun f(p ffi.PtrMut<Int>, other ffi.PtrMut<Int>) void {
    mut q = p
    unsafe q.write({
        q = other
        1
    })
}
```

```mir
fun test.f(p#0 PtrMut<Int>, other#1 PtrMut<Int>) void {
    block b0 locals p#0 PtrMut<Int>, other#1 PtrMut<Int>, mut q#2 PtrMut<Int>, temp#3 &mut Int {
        q#2 = copy p#0
        temp#3 = address q#2.*
        block b1 {
            q#2 = copy other#1
            temp#3.* = 1
        }
        return
    }
}
```

**The pointer to the first element of a slice is a part of the slice**

```metall
use std.ffi

fun f(s []Int) ffi.Ptr<Int> {
    ffi.slice_ptr(s)
}
```

```mir
fun test.f(s#0 []Int) Ptr<Int> {
    block b0 locals s#0 []Int {
        s0 = copy s#0.ptr
        return s0
    }
}
```

## Arenas

The tag `arenas` shows the program behind the stage `arenas`, which turns every arena operation into calls.

**An arena, a new value in it and its end are one statement each**

```metall
fun f() Int {
    let @a = Arena()
    let x = @a.new(5)
    x.*
}
```

```mir
fun test.f() Int {
    block b0 locals @a#0 Arena, x#1 &mut Int, result#2 Int {
        @a#0 = arena
        s1 = copy @a#0
        x#1 = new s1, 5
        result#2 = copy x#1.*
        s4 = copy @a#0
        destroy s4
        s6 = copy result#2
        return s6
    }
}
```

**A new value becomes an allocation and a store**

```metall arenas
fun f(@a Arena) &mut Int {
    @a.new(5)
}
```

```mir
fun test.f(@a#0 Arena) &mut Int {
    block b0 locals @a#0 Arena, temp#1 &mut Int {
        s0 = copy @a#0
        s1 = cast s0 to &mut runtime$arena.ArenaAllocator
        s2 = call runtime$arena.arena_alloc(s1, sizeof(Int))
        temp#1 = cast s2 to &mut Int
        temp#1.* = 5
        s5 = copy temp#1
        return s5
    }
}
```

**The header and the first page of an arena are locals of its block**

```metall arenas
fun f() void {
    let @a = Arena()
}
```

```mir
fun test.f() void {
    block b0 locals @a#0 Arena, head#1 runtime$arena.ArenaAllocator, page#2 [64]U128 {
        s0 = address head#1
        s1 = address page#2
        s2 = cast s1 to PtrMut<U8>
        call runtime$arena.arena_create(s0, s2, 1024, 4096, 65536, false)
        @a#0 = cast s0 to Arena
        s5 = copy @a#0
        s6 = cast s5 to &mut runtime$arena.ArenaAllocator
        s7 = call runtime$arena.arena_destroy(s6)
        return
    }
}
```

**The length of a new slice is checked before the slice is made**

The first check is for a negative length. The second one is for a slice that has too many bytes for an `Int`.

```metall
fun f(@a Arena, n Int) []mut Int {
    @a.slice(n, 7)
}
```

```mir
fun test.f(@a#0 Arena, n#1 Int) []mut Int {
    block b0 locals @a#0 Arena, n#1 Int {
        s0 = copy @a#0
        s1 = copy n#1
        s2 = less s1, 0
        if s2 b1 {
            call panic("slice length out of range", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s6 = checked mul s1, sizeof(Int) else b3 {
            call panic("slice length out of range", "test.met:2:5")
            unreachable
        }
        s9 = new_slice s0, s1, 7
        return s9
    }
}
```

**A new slice becomes an allocation, a `fill` and a slice of the memory**

```metall arenas
fun f(@a Arena, n Int) []mut Int {
    @a.slice(n, 7)
}
```

```mir
fun test.f(@a#0 Arena, n#1 Int) []mut Int {
    block b0 locals @a#0 Arena, n#1 Int {
        s0 = copy @a#0
        s1 = copy n#1
        s2 = less s1, 0
        if s2 b1 {
            call panic("slice length out of range", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s6 = checked mul s1, sizeof(Int) else b3 {
            call panic("slice length out of range", "test.met:2:5")
            unreachable
        }
        s9 = cast s0 to &mut runtime$arena.ArenaAllocator
        s10 = wrap_mul s1, sizeof(Int)
        s11 = call runtime$arena.arena_alloc(s9, s10)
        s12 = cast s11 to PtrMut<Int>
        fill s12, s1, 7
        s14 = ptr_slice s12, s1
        return s14
    }
}
```

**A new slice without a value for its elements is allocated, but not filled**

```metall arenas
fun f(@a Arena, n Int) []mut Int {
    unsafe @a.slice_uninit.<Int>(n)
}
```

```mir
fun test.f(@a#0 Arena, n#1 Int) []mut Int {
    block b0 locals @a#0 Arena, n#1 Int {
        s0 = copy @a#0
        s1 = copy n#1
        s2 = less s1, 0
        if s2 b1 {
            call panic("slice length out of range", "test.met:2:12")
            unreachable
        } else b2 {
        }
        s6 = checked mul s1, sizeof(Int) else b3 {
            call panic("slice length out of range", "test.met:2:12")
            unreachable
        }
        s9 = cast s0 to &mut runtime$arena.ArenaAllocator
        s10 = wrap_mul s1, sizeof(Int)
        s11 = call runtime$arena.arena_alloc(s9, s10)
        s12 = cast s11 to PtrMut<Int>
        s13 = ptr_slice s12, s1
        return s13
    }
}
```

**The new length of a slice that grows is checked against the old one at the opt level `fast` too**

```metall fast
fun f(@a Arena, xs []mut Int, n Int) []mut Int {
    @a.grow(xs, n, 7)
}
```

```mir
fun test.f(@a#0 Arena, xs#1 []mut Int, n#2 Int) []mut Int {
    block b0 locals @a#0 Arena, xs#1 []mut Int, n#2 Int, temp#3 []mut Int {
        s0 = copy @a#0
        temp#3 = copy xs#1
        s2 = copy n#2
        s3 = less s2, 0
        if s3 b1 {
            call panic("slice length out of range", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s7 = checked mul s2, sizeof(Int) else b3 {
            call panic("slice length out of range", "test.met:2:5")
            unreachable
        }
        s10 = copy temp#3.len
        s11 = less s2, s10
        if s11 b4 {
            call panic("a slice cannot shrink", "test.met:2:5")
            unreachable
        } else b5 {
        }
        s15 = grow s0, temp#3, s2, 7
        return s15
    }
}
```

**Only the new elements of a slice that grows are filled**

```metall arenas
fun f(@a Arena, xs []mut Int, n Int) []mut Int {
    @a.grow(xs, n, 7)
}
```

```mir
fun test.f(@a#0 Arena, xs#1 []mut Int, n#2 Int) []mut Int {
    block b0 locals @a#0 Arena, xs#1 []mut Int, n#2 Int, temp#3 []mut Int {
        s0 = copy @a#0
        temp#3 = copy xs#1
        s2 = copy n#2
        s3 = less s2, 0
        if s3 b1 {
            call panic("slice length out of range", "test.met:2:5")
            unreachable
        } else b2 {
        }
        s7 = checked mul s2, sizeof(Int) else b3 {
            call panic("slice length out of range", "test.met:2:5")
            unreachable
        }
        s10 = copy temp#3.len
        s11 = less s2, s10
        if s11 b4 {
            call panic("a slice cannot shrink", "test.met:2:5")
            unreachable
        } else b5 {
        }
        s15 = copy temp#3.ptr
        s16 = copy temp#3.len
        s17 = cast s0 to &mut runtime$arena.ArenaAllocator
        s18 = cast s15 to PtrMut<U8>
        s19 = wrap_mul s16, sizeof(Int)
        s20 = wrap_mul s2, sizeof(Int)
        s21 = call runtime$arena.arena_realloc(s17, s18, s19, s20)
        s22 = cast s21 to PtrMut<Int>
        s23 = ptr_offset s22, s16
        s24 = wrap_sub s2, s16
        fill s23, s24, 7
        s26 = ptr_slice s22, s2
        return s26
    }
}
```

**Growing a slice of `void` asks for no memory**

```metall arenas
fun f(@a Arena, xs []mut void) void {
    let ys = @a.grow(xs, 6, void)
}
```

```mir
fun test.f(@a#0 Arena, xs#1 []mut void) void {
    block b0 locals @a#0 Arena, xs#1 []mut void, ys#2 []mut void, temp#3 []mut void {
        s0 = copy @a#0
        temp#3 = copy xs#1
        s2 = less 6, 0
        if s2 b1 {
            call panic("slice length out of range", "test.met:2:14")
            unreachable
        } else b2 {
        }
        s6 = checked mul 6, sizeof(void) else b3 {
            call panic("slice length out of range", "test.met:2:14")
            unreachable
        }
        s9 = copy temp#3.len
        s10 = less 6, s9
        if s10 b4 {
            call panic("a slice cannot shrink", "test.met:2:14")
            unreachable
        } else b5 {
        }
        s14 = copy temp#3.ptr
        s15 = copy temp#3.len
        s16 = ptr_offset s14, s15
        s17 = wrap_sub 6, s15
        fill s16, s17, void
        ys#2 = ptr_slice s14, 6
        return
    }
}
```

**A sub-arena is one statement, and nothing destroys it**

```metall
fun f() void {
    let @a = Arena()
    let @b = @a.arena()
}
```

```mir
fun test.f() void {
    block b0 locals @a#0 Arena, @b#1 Arena {
        @a#0 = arena
        s1 = copy @a#0
        @b#1 = sub_arena s1
        s3 = copy @a#0
        destroy s3
        return
    }
}
```

**The first page of a sub-arena is a quarter of the page that an arena has on the stack**

```metall arenas
fun f(@a Arena) void {
    let @b = @a.arena()
}
```

```mir
fun test.f(@a#0 Arena) void {
    block b0 locals @a#0 Arena, @b#1 Arena {
        s0 = copy @a#0
        s1 = cast s0 to &mut runtime$arena.ArenaAllocator
        s2 = call runtime$arena.arena_sub(s1, 256, 4096)
        @b#1 = cast s2 to Arena
        return
    }
}
```

## Functions and calls

**A call of an `extern` function with `...` passes all arguments like any other call**

```metall
extern fun open(flags I32, ... mode U32) I32

fun f() I32 {
    unsafe open(1, 2)
}
```

```mir
extern("open") fun test.open(flags#0 I32, ... mode#1 U32) I32

fun test.f() I32 {
    block b0 {
        s0 = call test.open(1, 2)
        return s0
    }
}
```

**Nested calls become statements in the order of evaluation**

```metall
fun f(a Int, b Int) Int {
    f(f(a, 1), f(b, 2))
}
```

```mir
fun test.f(a#0 Int, b#1 Int) Int {
    block b0 locals a#0 Int, b#1 Int {
        s0 = copy a#0
        s1 = call test.f(s0, 1)
        s2 = copy b#1
        s3 = call test.f(s2, 2)
        s4 = call test.f(s1, s3)
        return s4
    }
}
```

**The result of a call is stored in a temporary before one of its fields is read**

```metall
struct Point {
    x Int
    y Int
}

fun f(a Int) Point {
    Point(a, f(1).y)
}
```

```mir
fun test.f(a#0 Int) test.Point {
    block b0 locals a#0 Int, temp#1 test.Point {
        s0 = copy a#0
        temp#1 = call test.f(1)
        s2 = copy temp#1.y
        s3 = struct test.Point(s0, s2)
        return s3
    }
}
```

**An argument keeps its value if a later argument changes the local**

```metall
struct Point {
    x Int
}

fun take(p Point, n Int) void {}

fun f() void {
    mut p = Point(1)
    take(p, {
        p.x = 2
        3
    })
}
```

```mir
fun test.take(p#0 test.Point, n#1 Int) void {
    block b0 locals p#0 test.Point, n#1 Int {
        return
    }
}

fun test.f() void {
    block b0 locals mut p#0 test.Point, temp#1 Int {
        p#0 = struct test.Point(1)
        s1 = copy p#0
        block b1 {
            p#0.x = 2
            temp#1 = 3
        }
        s5 = copy temp#1
        call test.take(s1, s5)
        return
    }
}
```

**A `return` with a value that never arrives does not return**

```metall
fun f() never {
    return panic("no")
}
```

```mir
fun test.f() never {
    block b0 {
        call panic("no", "test.met:2:12")
        unreachable
    }
}
```

**A call that never returns ends its block**

```metall
fun stop() never {
    stop()
}
```

```mir
fun test.stop() never {
    block b0 {
        call test.stop()
        unreachable
    }
}
```

**A call through a value evaluates the value first, then the arguments**

```metall
fun one(n Int) Int { 1 }

fun f(n Int) Int {
    let g = one
    g(n)
}
```

```mir
static test.f.g sync fun(Int) Int = fun_value test.f.__fun_value_0, null

fun test.one(n#0 Int) Int {
    block b0 locals n#0 Int {
        return 1
    }
}

fun test.f(n#0 Int) Int {
    block b0 locals n#0 Int {
        s0 = copy test.f.g
        s1 = copy n#0
        s2 = call_value s0(s1)
        return s2
    }
}

fun test.f.__fun_value_0(captures#0 Ptr<void>, n#1 Int) Int {
    block b0 locals captures#0 Ptr<void>, n#1 Int {
        s0 = copy n#1
        s1 = call test.one(s0)
        return s1
    }
}
```

**A function in a constant is data**

```metall
fun one() Int { 1 }

let g = one
```

```mir
static test.g sync fun() Int = fun_value test.g.__fun_value_0, null

fun test.one() Int {
    block b0 {
        return 1
    }
}

fun test.g.__fun_value_0(captures#0 Ptr<void>) Int {
    block b0 locals captures#0 Ptr<void> {
        s0 = call test.one()
        return s0
    }
}
```

**The captures of a closure live as long as the turn of the loop**

`captures#4` is a local of the loop, next to `i#3`.

```metall
fun f(n Int) void {
    for i in 0..n {
        let get = fun[i]() Int { i }
        _ = get()
    }
}
```

```mir
fun test.f(n#0 Int) void {
    block b0 locals n#0 Int, mut next#1 Int, end#2 Int {
        next#1 = 0
        end#2 = copy n#0
        loop b1 locals i#3 Int, mut captures#4 test.f.Captures0 {
            s3 = copy next#1
            s4 = copy end#2
            s5 = less s3, s4
            if s5 b2 {
                i#3 = copy next#1
                s8 = copy next#1
                next#1 = wrap_add s8, 1
                block b3 locals get#5 sync fun() Int {
                    s11 = copy i#3
                    captures#4 = struct test.f.Captures0(s11)
                    s13 = address captures#4
                    get#5 = fun_value test.f.__fun_lit_0, s13
                    s15 = copy get#5
                    s16 = call_value s15()
                }
            } else b4 {
                break b1
            }
        }
        return
    }
}

fun test.f.__fun_lit_0(captures#0 &mut test.f.Captures0) Int {
    block b0 locals captures#0 &mut test.f.Captures0 {
        s0 = copy captures#0.*.i
        return s0
    }
}
```

**The captures of a closure live longer than the side of the `if` that makes it**

`get()` runs after the `if`. So `captures#1` is a local of the function.

```metall
fun f(k Int) Int {
    let get = if k > 0 {
        fun[k]() Int { k }
    } else {
        fun() Int { 0 }
    }
    get()
}
```

```mir
fun test.f(k#0 Int) Int {
    block b0 locals k#0 Int, get#2 sync fun() Int, mut captures#1 test.f.Captures0 {
        s0 = copy k#0
        s1 = greater s0, 0
        if s1 b1 {
            s3 = copy k#0
            captures#1 = struct test.f.Captures0(s3)
            s5 = address captures#1
            get#2 = fun_value test.f.__fun_lit_0, s5
        } else b2 {
            get#2 = fun_value test.f.__fun_lit_1, null
        }
        s8 = copy get#2
        s9 = call_value s8()
        return s9
    }
}

fun test.f.__fun_lit_0(captures#0 &mut test.f.Captures0) Int {
    block b0 locals captures#0 &mut test.f.Captures0 {
        s0 = copy captures#0.*.k
        return s0
    }
}

fun test.f.__fun_lit_1(captures#0 Ptr<void>) Int {
    block b0 locals captures#0 Ptr<void> {
        return 0
    }
}
```

**A function literal gets the `noescape` of the place that it is passed to**

`read` asks for a `noescape` parameter, so `n` is one. The captures are no parameter of the program and have no mark.

```metall
fun read(view fun(noescape &Int) Int) void {}

fun f(limit Int) void {
    read(fun[limit](n &Int) Int { limit })
}
```

```mir
fun test.read(view#0 fun(noescape &Int) Int) void {
    block b0 locals view#0 fun(noescape &Int) Int {
        return
    }
}

fun test.f(limit#0 Int) void {
    block b0 locals limit#0 Int, mut captures#1 test.f.Captures0 {
        s0 = copy limit#0
        captures#1 = struct test.f.Captures0(s0)
        s2 = address captures#1
        s3 = fun_value test.f.__fun_lit_0, s2
        call test.read(s3)
        return
    }
}

fun test.f.__fun_lit_0(captures#0 &mut test.f.Captures0, n#1 noescape &Int) Int {
    block b0 locals captures#0 &mut test.f.Captures0, n#1 &Int {
        s0 = copy captures#0.*.limit
        return s0
    }
}
```

## Values that cannot be copied

**A field that cannot be copied is moved, and the number next to it is copied**

```metall
nocopy struct Conn {
    fd Int
}

struct Client {
    conn Conn
    id Int
}

fun close(c Conn, id Int) void {}

fun f(client Client) void {
    close(client.conn, client.id)
}
```

```mir
fun test.close(c#0 test.Conn, id#1 Int) void {
    block b0 locals c#0 test.Conn, id#1 Int {
        return
    }
}

fun test.f(client#0 test.Client) void {
    block b0 locals client#0 test.Client {
        s0 = move client#0.conn
        s1 = copy client#0.id
        call test.close(s0, s1)
        return
    }
}
```

**The value of a block is moved out of the temporary that holds it**

```metall
nocopy struct Conn {
    fd Int
}

fun f(is_first Bool, a Conn, b Conn) Conn {
    if is_first { a } else { b }
}
```

```mir
fun test.f(is_first#0 Bool, a#1 test.Conn, b#2 test.Conn) test.Conn {
    block b0 locals is_first#0 Bool, a#1 test.Conn, b#2 test.Conn, temp#3 test.Conn {
        s0 = copy is_first#0
        if s0 b1 {
            temp#3 = move a#1
        } else b2 {
            temp#3 = move b#2
        }
        s4 = move temp#3
        return s4
    }
}
```

**A read through a raw pointer is a copy, also if the type cannot be copied**

The code around the read is `unsafe`, so it has to know who owns the value.

```metall
use std.ffi

nocopy struct Conn {
    fd Int
}

unsafe fun f(p ffi.Ptr<Conn>) Conn {
    unsafe p.read()
}
```

```mir
fun test.f(p#0 Ptr<test.Conn>) test.Conn {
    block b0 locals p#0 Ptr<test.Conn> {
        s0 = copy p#0.*
        return s0
    }
}
```

**A `let` whose type cannot be copied has no known value**

The index is read out of `c`. With a known value it would be the constant 1, and nobody would see that the program
uses `c` there.

```metall
nocopy struct Conn {
    fd Int
}

fun f() Int {
    let xs = [10, 20, 30]
    let c = Conn(1)
    xs[c.fd]
}
```

```mir
static test.f.xs [3]Int = array [3]Int(10, 20, 30)

fun test.f() Int {
    block b0 locals c#0 test.Conn {
        c#0 = struct test.Conn(1)
        s1 = copy c#0.fd
        s2 = unsigned greater_equal s1, 3
        if s2 b1 {
            call panic("index out of bounds", "test.met:8:5")
            unreachable
        } else b2 {
        }
        s6 = copy test.f.xs[s1]
        return s6
    }
}
```

**A case without a guard moves the payload out of the subject**

```metall
nocopy struct Conn {
    fd Int
}

union Outcome<T, E> = T | E

fun f(o Outcome<Conn, Int>) Conn {
    match o {
        case Conn c: c
        case Int fd: Conn(fd)
    }
}
```

```mir
fun test.f(o#0 test.Outcome<test.Conn, Int>) test.Conn {
    block b0 locals o#0 test.Outcome<test.Conn, Int>, temp#3 test.Conn {
        s0 = copy o#0.tag
        switch s0 {
            0: b1 locals c#1 test.Conn {
                c#1 = move o#0.as<test.Conn>
                temp#3 = move c#1
            }
            1: b2 locals fd#2 Int {
                fd#2 = copy o#0.as<Int>
                s5 = copy fd#2
                temp#3 = struct test.Conn(s5)
            }
        }
        s7 = move temp#3
        return s7
    }
}
```

**A case without a guard moves the payload out of an `Option`**

```metall
nocopy struct Conn {
    fd Int
}

fun f(o Option<Conn>) Conn {
    match o {
        case Conn c: c
        case None: Conn(0)
    }
}
```

```mir
fun test.f(o#0 Option<test.Conn>) test.Conn {
    block b0 locals o#0 Option<test.Conn>, temp#2 test.Conn {
        s0 = copy o#0.tag
        switch s0 {
            0: b1 locals c#1 test.Conn {
                c#1 = move o#0.as<test.Conn>
                temp#2 = move c#1
            }
            1: b2 {
                temp#2 = struct test.Conn(0)
            }
        }
        s5 = move temp#2
        return s5
    }
}
```

**A guard only looks at the payload, and the body of its case moves it**

If the guard is false, a later case can still take the value.

```metall
nocopy struct Conn {
    fd Int
}

union Outcome<T, E> = T | E

fun f(o Outcome<Conn, Int>) Conn {
    match o {
        case Conn c if c.fd > 0: c
        else: Conn(0)
    }
}
```

```mir
fun test.f(o#0 test.Outcome<test.Conn, Int>) test.Conn {
    block b0 locals o#0 test.Outcome<test.Conn, Int>, temp#2 test.Conn, temp#3 test.Outcome<test.Conn, Int> {
        temp#3 = look o#0
        loop b1 {
            s2 = copy temp#3.tag
            switch s2 {
                0: b2 locals c#1 test.Conn {
                    c#1 = look temp#3.as<test.Conn>
                    s5 = copy c#1.fd
                    s6 = greater s5, 0
                    if s6 b3 {
                        c#1 = move temp#3.as<test.Conn>
                        temp#2 = move c#1
                        break b1
                    } else b4 {
                    }
                }
                else: b5 {
                }
            }
            s11 = copy temp#3.tag
            switch s11 {
                else: b6 {
                    temp#2 = struct test.Conn(0)
                    break b1
                }
            }
            unreachable
        }
        s16 = move temp#2
        return s16
    }
}
```

**A guard only looks at the payload of an `Option`, and the body of its case moves it**

```metall
nocopy struct Conn {
    fd Int
}

fun f(o Option<Conn>) Conn {
    match o {
        case Conn c if c.fd > 0: c
        else: Conn(0)
    }
}
```

```mir
fun test.f(o#0 Option<test.Conn>) test.Conn {
    block b0 locals o#0 Option<test.Conn>, temp#2 test.Conn, temp#3 Option<test.Conn> {
        temp#3 = look o#0
        loop b1 {
            s2 = copy temp#3.tag
            switch s2 {
                0: b2 locals c#1 test.Conn {
                    c#1 = look temp#3.as<test.Conn>
                    s5 = copy c#1.fd
                    s6 = greater s5, 0
                    if s6 b3 {
                        c#1 = move temp#3.as<test.Conn>
                        temp#2 = move c#1
                        break b1
                    } else b4 {
                    }
                }
                else: b5 {
                }
            }
            s11 = copy temp#3.tag
            switch s11 {
                else: b6 {
                    temp#2 = struct test.Conn(0)
                    break b1
                }
            }
            unreachable
        }
        s16 = move temp#2
        return s16
    }
}
```

**A subject without a name is owned by its temporary, so nothing looks at it**

```metall
nocopy struct Conn {
    fd Int
}

fun open() Option<Conn> {
    None()
}

fun f() Conn {
    match open() {
        case Conn c if c.fd > 0: c
        else: Conn(0)
    }
}
```

```mir
fun test.open() Option<test.Conn> {
    block b0 {
        s0 = struct None()
        s1 = union Option<test.Conn>.1(s0)
        return s1
    }
}

fun test.f() test.Conn {
    block b0 locals temp#1 test.Conn, temp#2 Option<test.Conn> {
        temp#2 = call test.open()
        loop b1 {
            s2 = copy temp#2.tag
            switch s2 {
                0: b2 locals c#0 test.Conn {
                    c#0 = look temp#2.as<test.Conn>
                    s5 = copy c#0.fd
                    s6 = greater s5, 0
                    if s6 b3 {
                        c#0 = move temp#2.as<test.Conn>
                        temp#1 = move c#0
                        break b1
                    } else b4 {
                    }
                }
                else: b5 {
                }
            }
            s11 = copy temp#2.tag
            switch s11 {
                else: b6 {
                    temp#1 = struct test.Conn(0)
                    break b1
                }
            }
            unreachable
        }
        s16 = move temp#1
        return s16
    }
}
```

**A pattern for a variant of an enum in a union refers to the subject and moves nothing**

```metall
nocopy struct Conn {
    fd Int
}

enum Color U8 = red | blue

union Slot = Conn | Color

fun f(s Slot) Int {
    match s {
        case Color.red: 1
        case Color or Conn: 2
    }
}
```

```mir
fun test.f(s#0 test.Slot) Int {
    block b0 locals s#0 test.Slot, temp#2 Int, temp#3 test.Slot {
        temp#3 = look s#0
        loop b1 {
            s2 = copy temp#3.tag
            switch s2 {
                1: b2 locals value#1 &test.Color, temp#4 Bool {
                    value#1 = address temp#3.as<test.Color>
                    s5 = copy value#1.*
                    switch s5 {
                        0: b3 {
                            temp#4 = true
                        }
                        else: b4 {
                            temp#4 = false
                        }
                    }
                    s9 = copy temp#4
                    if s9 b5 {
                        temp#2 = 1
                        break b1
                    } else b6 {
                    }
                }
                else: b7 {
                }
            }
            s13 = copy temp#3.tag
            switch s13 {
                1, 0: b8 {
                    temp#2 = 2
                    break b1
                }
            }
            unreachable
        }
        s18 = copy temp#2
        return s18
    }
}
```

## The type `never`

**A read of a parameter of the type `never` ends its block**

```metall
fun f(x never) Int {
    x
}
```

```mir
fun test.f(x#0 never) Int {
    block b0 locals x#0 never {
        copy x#0
        unreachable
    }
}
```

**A `match` ends in the case that gives the variant `never` a name**

```metall
union Outcome<T, E> = T | E

fun f(o Outcome<never, Str>) Int {
    match o {
        case never n: n
        case Str: 5
    }
}
```

```mir
fun test.f(o#0 test.Outcome<never, Str>) Int {
    block b0 locals o#0 test.Outcome<never, Str>, temp#2 Int {
        s0 = copy o#0.tag
        switch s0 {
            0: b1 locals n#1 never {
                copy o#0.as<never>
                unreachable
            }
            1: b2 {
                temp#2 = 5
            }
        }
        s5 = copy temp#2
        return s5
    }
}
```

**An assignment of a value that never arrives stores nothing**

```metall
struct S {
    x never
}

fun f(s &mut S) void {
    s.x = panic("x")
}
```

```mir
fun test.f(s#0 &mut test.S) void {
    block b0 locals s#0 &mut test.S {
        call panic("x", "test.met:6:11")
        unreachable
    }
}
```
