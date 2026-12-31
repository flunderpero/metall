# Metall - Systems Programming For Humans

Ok, that claim is a bit silly in today's day and age, but it perfectly sums
up the main goal __I__ had while designing and developing the language:

**I want to have fun in a systems programming language.**

"Fun" is very personal and to each their own. 

### Goals And Non-Goals

Metall shall be:

- A systems programming language close to the ... Metal(l).
- Faster than Rust (build and execute) and on par with C (see benchmarks/).
- Memory safe.
- Safe to write concurrent code.
- As complex as needed but not more.
- Pragmatic and not in your way.
- Batteries included. The standard library has what everyday programs need.

### Allocators And Lifetimes

Metall is a memory-safe language that uses scoped arena allocators and 
automatic, scope-based lifetime analysis. No need for lifetime annotations.

```metall
use std.io

fun main() void {
    let @main = Arena()
    let bytes = { 
        let @inner = Arena()

        -- `i` is bound to the scope of `@inner` and cannot outlive it.
        -- We could not yield `i` from this block.
        let i = @inner.new.<U64>(137)
        -- But we can pass it to functions. Yes, that's Zig-style deref.
        io.println(i.*)
        
        -- This allocation outlives the current scope up to scope of `@main`.
        @main.slice(3, 65)
    }
    io.println(bytes)
}
```

```output
137
[65, 65, 65]
```

An object cannot outlive its allocation:

```metall
fun main() void {
    let x = {
        let @inner = Arena()
        @inner.new(5)
    }
}
```

```error
test.met:4:9: reference escaping its allocation scope (via block result)
            let @inner = Arena()
            @inner.new(5)
            ^^^^^^^^^^^^^
        }
    trace:
      test.met:3:22: arena created here
                let @inner = Arena()
                             ^^^^^^^
      test.met:3:9: stored into `@inner` here
                let @inner = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:4:9: escapes here
                @inner.new(5)
                ^^^^^^^^^^^^^
```

The trace under the message follows the reference from where it was borrowed
to where it got away, which is what tells you which of the two scopes to
change.

The first allocations of an allocator are always on the stack. The size
of that (cheap) stack page can be configured - the default is 1024 bytes.

## Control Flow

```metall
use std.io

fun control_flow(a Int) void {

    -- if/else:
    if a > 5 {
        io.print("hello ")
    } else {
        io.print("no ")
    }

    -- There is no `else if`! Use `when`:
    when {
        case a > 10: io.print("there ")
        case a < 10: io.print("never ")
        else: io.print("otherwise ")
    }

    -- Sum types (tagged unions)
    union Foo = Str | Int | Bool
    let foo = Foo(a)

    -- `match` is _only_ a type discriminator.
    match foo {
        case Str s: io.print(s)
        case Int i if i < 10: io.print("small")
        case Int i: io.print(i)
        -- `match` has to be exhaustive, i.e. all possible variants of
        -- union type have to be included. In this case we either need
        -- a `case Bool` or `else`.
        else b: io.print(b)
    }
    io.println("!")
}

fun main() void {
    control_flow(42)
}
```

```output
hello there 42!
```

### For Loops

`for` is the only loop in Metall, and it takes three forms. It walks an iterable,
repeats while a condition holds, or, written bare, loops until a `break`. An
iterable is a slice, an array, a range, or any type with a `next` method. The loop
binds each item in turn. Add `, i` to also bind the index, or `&mut x` to change
items in place. `break` and `continue` work in every form.

```metall
use std.io

fun main() void {
    for fruit, i in ["apple", "pear", "plum"][..] {
        io.print(i)
        io.print(" = ")
        io.println(fruit)
    }
}
```

```output
0 = apple
1 = pear
2 = plum
```

A boolean condition makes it a `while`:

```metall
use std.io

fun main() void {
    mut count = 3
    for count > 0 {
        io.println(count)
        count = count - 1
    }
}
```

```output
3
2
1
```

### Ranges

`lo..hi` counts from `lo` up to but not including `hi`. `lo..=hi` includes `hi`.

```metall
use std.io

fun main() void {
    for i in 0..3 {
        io.print(i)
    }
    io.println("")
    for i in 0..=3 {
        io.print(i)
    }
    io.println("")
}
```

```output
012
0123
```

A range is a value, not just loop syntax: name it, pass it, return it, then iterate
it whenever you like. A loop uses up the range it walks, so a range with a name must
be `mut`. After a `break`, the next loop goes on where the first one stopped.

```metall
use std.io

fun main() void {
    mut r = 1..6
    for x in r {
        io.print(x)
        if x == 3 {
            break
        }
    }
    io.println("")
    for x in r {
        io.print(x)
    }
    io.println("")
}
```

```output
123
45
```

### Iterators

To loop over a `List`, call its `iter` method right in the loop:

```metall
use std.io
use std.list.List

fun main() void {
    let @a = Arena()
    let prices = List<Int>.from_slice([3, 5, 9][..], @a)
    mut total = 0
    for price in prices.iter() {
        total += price
    }
    io.println(total)
}
```

```output
17
```

If possible, use

```
for price in prices.iter() { ... }
```

instead of

```
mut it = prices.iter()
for price in it { ... }
```

The first loop is faster. A `List` stores its items in a few large blocks, and the
first loop takes a whole block at a time. The second loop has to fetch every item on
its own, because you could stop early and go on with `it` later.

### Slice Ranges

Inside `[]`, a range slices a slice or array instead. Either bound may be
left off: a missing lower bound starts at the front, a missing upper bound
runs to the end, and `[..]` is the whole slice.

```metall
use std.io

fun main() void {
    let xs = [10, 20, 30, 40][..]
    io.println(xs[1..3])
    io.println(xs[2..])
    io.println(xs[..2])
    io.println(xs[..])
}
```

```output
[20, 30]
[30, 40]
[10, 20]
[10, 20, 30, 40]
```

### When With A Subject

`when` also takes a subject, which is anything `==` compares: numbers, `Bool`,
`Str`, slices and arrays. An arm then lists the constants it takes, separated
by `or`, an integer also takes a range, and the first arm that takes the value
wins. No list of constants covers every `Str` or `Int`, so an `else` is
required.

```metall
use std.io

fun access(verb Str) Str {
    when verb {
        case "GET" or "HEAD": "read"
        case "PUT": "write"
        else: "unknown"
    }
}

fun main() void {
    io.println(access("HEAD"))
    io.println(access("PATCH"))
}
```

```output
read
unknown
```

A range in a pattern is written like any other, `lo..hi` or `lo..=hi`. A
character is an integer, so it ranges too.

```metall
use std.io

fun kind(c U8) Str {
    when c {
        case 'a'..='z' or 'A'..='Z' or '_': "letter"
        case '0'..='9': "digit"
        else: "other"
    }
}

fun main() void {
    io.println(kind('q'))
    io.println(kind('7'))
    io.println(kind('-'))
}
```

```output
letter
digit
other
```

An array is written out as its pattern.

```metall
use std.io

fun heading(step [2]Int) Str {
    when step {
        case [0, 1]: "up"
        case [1, 0]: "right"
        else: "elsewhere"
    }
}

fun main() void {
    io.println(heading([1, 0]))
    io.println(heading([2, 2]))
}
```

```output
right
elsewhere
```

`true` and `false` are all a `Bool` has, so a `when` that takes both is
complete and takes no `else`.

```metall
use std.io

fun answer(yes Bool) Str {
    when yes {
        case true: "yes"
        case false: "no"
    }
}

fun main() void {
    io.println(answer(1 < 2))
}
```

```output
yes
```

An arm is always a constant. To compare with a variable, use the form without
a subject and write the comparison out: `when { case n == other: ... }`.

## Mutability

Everything in Metall is immutable by default.

## Closures

A function literal captures variables from its surrounding scope, named in
`[...]`: by value or by reference.

```metall
use std.io

fun apply(f fun(Int) Int, x Int) Int { f(x) }

fun main() void {
    let base = 10
    io.println(apply(fun[base](n Int) Int { base + n }, 5))

    mut count = 0
    let bump = fun[&mut count]() void { count.* += 1 }
    bump()
    bump()
    io.println(count)
}
```

```output
15
2
```

A closure's captures live on the frame that built it, so a plain closure cannot
be returned:

```metall
fun adder(base Int) fun(Int) Int {
    fun[base](n Int) Int { base + n }
}

fun main() void {
    _ = adder(1)
}
```

```error
test.met:2:5: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
    fun adder(base Int) fun(Int) Int {
        fun[base](n Int) Int { base + n }
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

`@a.closure` boxes the captures into an arena, so the closure outlives the frame
and can be returned and stored:

```metall
use std.io

fun adder(@a Arena, base Int) fun(Int) Int {
    @a.closure(fun[base](n Int) Int { base + n })
}

fun main() void {
    let @main = Arena()
    let add10 = adder(@main, 10)
    let add100 = adder(@main, 100)
    io.println(add10(5))
    io.println(add100(5))
}
```

```output
15
105
```

### A Closure Is A Struct And A Function

A closure is nothing more than a struct holding the captures and a function
that takes that struct as its first argument. The compiler writes both for
you. This is `fun[base](n Int) Int { base + n }` by hand:

```metall
use std.io

struct Env { base Int }

fun body(env &Env, n Int) Int {
    env.base + n
}

fun main() void {
    let env = Env(10)
    io.println(body(&env, 5))
}
```

```output
15
```

The struct lives on the frame of the function that wrote the closure, and the
lifetime analysis treats the closure exactly like that struct. A capture by
value is a copy inside the struct, and if the copy holds no reference, nothing
in the struct can die before the frame does. A capture by reference is
different: a struct holding a reference cannot outlive what the reference
points at, and neither can the closure:

```metall
use std.io

fun main() void {
    mut bump fun() void = fun() void {
        io.println("nobody")
    }
    {
        mut count = 0
        bump = fun[&mut count]() void {
            count.* += 1
            io.println(count.*)
        }
    }
    bump()
}
```

```error
test.met:9:20: reference escaping its allocation scope (via mutation of outer variable)
            mut count = 0
            bump = fun[&mut count]() void {
                       ^^^^^^^^^^
                count.* += 1
```

`count` dies with the block, but `bump` lives on in `main`, so a struct holding
`&mut count` cannot be stored into `bump`. The closure needs that reference,
so the fix is to give `count` the lifetime the closure has:

```metall
use std.io

fun main() void {
    mut count = 0
    mut bump fun() void = fun() void {
        io.println("nobody")
    }
    {
        bump = fun[&mut count]() void {
            count.* += 1
            io.println(count.*)
        }
    }
    bump()
    bump()
}
```

```output
1
2
```

There is one struct per closure literal, not one per run. A loop runs the
literal again and writes over the struct, so a closure built in a loop cannot be
kept past the iteration that built it:

```metall
use std.io

fun main() void {
    mut fs = [3 of fun() Int { 0 }]
    for i in 0..3 {
        fs[i] = fun[i]() Int { i }
    }
    io.println(fs[0]())
}
```

```error
test.met:6:9: the captures of a closure cannot outlive the iteration they live in (via mutation of outer variable): box the closure with Arena.closure()
        for i in 0..3 {
            fs[i] = fun[i]() Int { i }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
```

`@a.closure` puts the captures in the arena instead, which gives every run its
own:

```metall
use std.io

fun main() void {
    let @a = Arena()
    mut fs = [3 of fun() Int { 0 }]
    for i in 0..3 {
        fs[i] = @a.closure(fun[i]() Int { i })
    }
    io.println(fs[0]())
    io.println(fs[1]())
    io.println(fs[2]())
}
```

```output
0
1
2
```

### When The Lifetime Analysis Says No

The compiler sees the whole program, so it knows which function every call
reaches, also a call through a fun value. It checks each call against what
that function really does. A closure may hold on to a reference it is called
with, as long as the reference lives long enough:

```metall
use std.io

fun main() void {
    let a = 1
    let b = 2
    mut last = &a
    let keep = fun[&mut last](r &Int) void {
        last.* = r
    }
    keep(&b)
    io.println(last.*)
}
```

```output
2
```

`b` lives as long as `last`, so `keep` may store `&b` there.

The same closure is an error where it is called with a reference that dies too
early. `with_temp` calls whatever it is given with a reference to its own
variable:

```metall
use std.io

fun with_temp(f fun(&Int) void) void {
    let tmp = 42
    f(&tmp)
}

fun main() void {
    let a = 1
    mut last = &a
    with_temp(fun(r &Int) void { io.println(r.*) })
    with_temp(fun[&mut last](r &Int) void { last.* = r })
    io.println(last.*)
}
```

```error
test.met:5:7: reference escaping its allocation scope (via mutation of outer variable)
        let tmp = 42
        f(&tmp)
          ^^^^
    }
    test.met:12:5: a fun value is handed to `test.with_temp` here
            with_temp(fun[&mut last](r &Int) void { last.* = r })
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:5:7: borrowed here
            f(&tmp)
              ^^^^
      test.met:5:7: passed to a called fun value here
            f(&tmp)
              ^^^^
      test.met:12:45: stored into `last` here
            with_temp(fun[&mut last](r &Int) void { last.* = r })
                                                    ^^^^^^^^^^
      test.met:5:5: escapes here
            f(&tmp)
            ^^^^^^^
```

The first call is fine, because that closure only reads `r`. The second
closure stores `r` in `last`, and `tmp` is gone when `with_temp` returns. The
report points at `f(&tmp)`, and it says which call handed the closure in.

The fix is to keep the number and not the reference:

```metall
use std.io

fun with_temp(f fun(&Int) void) void {
    let tmp = 42
    f(&tmp)
}

fun main() void {
    mut last = 0
    with_temp(fun[&mut last](r &Int) void { last.* = r.* })
    io.println(last)
}
```

```output
42
```

## Basic Types

### Enums

An enum is a set of named, integer-backed constants. Variants can carry constant
associated data and methods, and you `match` on them like on a union.

```metall
use std.io

-- Discriminants are auto-assigned from 0 if not set explicitly. 
enum Perm U8 = execute = 1 | write = 2 | read = 4

-- Methods are namespaced functions, just like on a struct.
pub fun Perm.symbol(p Perm) Str {
    match p {
        case Perm.read: "r"
        case Perm.write: "w"
        case Perm.execute: "x"
    }
}

fun main() void {
    io.println(Perm.read.symbol())
    io.println(Perm.execute.symbol())
}
```

```output
r
x
```

Each associated-data field becomes a read-only accessor, and every variant also
gets a generated `debug_name`.

```metall
use std.io

enum Planet(label Str, moons U8) U8 =
    | mercury("Mercury", 0) = 1
    | earth("Earth", 1) = 2
    | mars("Mars", 2) = 3

fun main() void {
    io.println(Planet.mars.label)
    io.println(Planet.mars.moons)
    io.println(Planet.earth.debug_name)
}
```

```output
Mars
2
earth
```

Every enum also has an `eq` method that does the same as `==`, so generic code can
compare its values. An enum cannot declare its own `eq`. If you need another
comparison, give the method another name.

An _open_ enum declares no variants of its own. Subsets add variants and coerce
up to the open root, so a hierarchy can grow across modules.

```metall
use std.io

enum Event U16
enum Mouse Event = press | release | move
enum Key Event = down | up

fun describe(e Event) Str {
    match e {
        -- A bare subset matches all of its variants. A dotted name matches one.
        case Mouse: "mouse event"
        case Key.down: "key down"
        case Key.up: "key up"
        -- A match on an open enum is never exhaustive, so it needs an else.
        else: "other event"
    }
}

fun main() void {
    -- A subset value coerces to the open root.
    let e = Mouse.move
    io.println(describe(e))
    io.println(describe(Key.down))
}
```

```output
mouse event
key down
```

`try e is Mouse` narrows the open enum to the subset, or short-circuits through
the else.

```metall
use std.io

enum Event U16
enum Mouse Event = press | release | move
enum Key Event = down | up

fun on_mouse(e Event) Str {
    let m = try e is Mouse else { return "not a mouse event" }
    -- m has type Mouse here, so the match is over just the subset.
    match m {
        case Mouse.press: "press"
        case Mouse.release: "release"
        case Mouse.move: "move"
    }
}

fun main() void {
    io.println(on_mouse(Mouse.move))
    io.println(on_mouse(Key.down))
}
```

```output
move
not a mouse event
```

`enums.variants.<T>()` returns every variant of an enum.

```metall
use std.io
use std.enums

enum Planet(label Str, moons U8) U8 =
    | mercury("Mercury", 0)
    | earth("Earth", 1)
    | mars("Mars", 2)

fun main() void {
    let all = enums.variants.<Planet>()
    for i in 0..all.len {
        io.println(all[i].label)
    }
}
```

```output
Mercury
Earth
Mars
```

### Arrays

A fixed-size array `[N]T` stores its `N` elements inline. Its length is part of
the type, which you can let the compiler infer or write out yourself. An array
is not printable on its own. `[..]` views it as a slice.

```metall
use std.io

fun main() void {
    let xs = [1, 2, 3]
    let ys [3]Int = [4, 5, 6]
    io.println(xs[..])
    io.println(ys[0])
}
```

```output
[1, 2, 3]
4
```

`[N of v]` builds one by filling every element with a copy of `v`. The element
type comes from the value, so this is a `[4]U8`.

```metall
use std.io

fun main() void {
    let zeros = [4 of U8(0)]
    io.println(zeros[..])
}
```

```output
[0, 0, 0, 0]
```

Slicing a freshly built array as you define it hands you a mutable slice you
own, so you can fill it in place.

```metall
use std.io

fun main() void {
    mut buf = [3 of Int(7)][..]
    buf[1] = 0
    io.println(buf)
}
```

```output
[7, 0, 7]
```

When every element will be overwritten anyway, `unsafe [N uninit T]` skips the
initialization. The `unsafe` marks that the storage starts undefined.

```metall
use std.io

fun main() void {
    mut scratch = unsafe [3 uninit Int]
    scratch[0] = 10
    scratch[1] = 20
    scratch[2] = 30
    io.println(scratch[..])
}
```

```output
[10, 20, 30]
```

## Strings

A string literal is a `Str`: UTF-8 text. A backslash starts an escape: `\n` is a
newline, `\t` a tab, `\"` a quote, `\\` a backslash, `\xNN` the code point with that
two-hex-digit value (so `\xe4` is `U+00E4`, 'ä'), and `\u{...}` any Unicode code
point by its hex number.

```metall
use std.io

fun main() void {
    io.println("line one\nline two")
    io.println("quote \" backslash \\ umlaut \xe4 (same as \u{E4})")
}
```

```output
line one
line two
quote " backslash \ umlaut ä (same as ä)
```

A byte string, written `b"..."`, is a `[]U8` of raw bytes rather than text. Reach
for it when you are working with binary data. Here `\xNN` is a literal byte rather
than a code point, so `\xe4` is the single byte `228` (in a `Str` it would be the
two UTF-8 bytes of 'ä').

```metall
use std.io

fun main() void {
    let bytes = b"AB\xe4"
    io.println(bytes.len)
    io.println(bytes)
}
```

```output
3
[65, 66, 228]
```

A multi-line string, written `m"..."`, spans several lines and lets you indent the
text to match your code. Two rules make that work:

- The opening `"` ends its line, and the closing `"` sits on its own line. The newline
  after the opening quote, and the whitespace and newline before the closing quote,
  are not part of the string. They are there only so each quote can sit on its own
  line. The string is exactly the lines in between, with no blank line above or below.
- The closing quote marks the left edge. The spaces up to its column are stripped
  from every line, so you indent the block to match your code and that indentation
  drops out, while anything indented past the edge is kept. Every line must reach the
  edge with spaces: a tab there, or text that starts before the edge, is an error.

Below, the same block appears twice, differing only in where the closing quote sits.
The first closes at eight spaces, so eight come off every line and the list items (two
further in) keep those two. The second closes at four, so only four come off and the
whole block stays indented:

```metall
use std.io

fun main() void {
    io.println(m"
        shopping list:
          - apples
          - pears
        ")
    io.println(m"
        shopping list:
          - apples
          - pears
    ")
}
```

```output
shopping list:
  - apples
  - pears
    shopping list:
      - apples
      - pears
```

## Format Strings

An f-string, written `f"..."`, fills its `{...}` placeholders with the values of the
expressions inside them. Each value must be printable: it needs a `fmt` method (the
`HasFmt` shape). Every built-in type has one, and you can add one to your own types.

An f-string is a value, and it is printable itself. Hand it to anything that
prints, like `io.println`, and its text is written right there, without building a
`Str` first. When you need a `Str` to keep, `.build(@a)` makes one in arena `@a`.

```metall
use std.io

fun main() void {
    let @a = Arena()
    let name = "Ada"
    let age = 36
    io.println(f"{name} is {age}")
    let next = f"next year: {age + 1}".build(@a)
    io.println(next)
}
```

```output
Ada is 36
next year: 37
```

For text that contains braces, wrap the f-string in `#` marks, written `f#"..."#`.
Inside, braces are ordinary characters, and you interpolate with `#{...}`.

```metall
use std.io

fun main() void {
    let n = 3
    io.println(f#"the set {1, 2, 3} has #{n} members"#)
}
```

```output
the set {1, 2, 3} has 3 members
```

Just like plain strings, an f-string can be a byte string (`fb"..."`) or multi-line
(`fm"..."`). A byte f-string holds bytes instead of text, so it cannot be printed.
Its `.build(@a)` gives you the bytes.

```metall
use std.io

fun main() void {
    let @a = Arena()
    let n = 42
    let bytes = fb"n={n}".build(@a)
    io.println(bytes.len)
    io.println(fm"
        name: Ada
        n:    {n}
        ")
}
```

```output
4
name: Ada
n:    42
```

Put a `:` after an expression to format it. Each type accepts its own settings:
integers take a `base` with an optional `upper` and `width`, floats take a
`precision` and a `width`, and bools take the word to print for each case.

```metall
use std.io

fun main() void {
    io.println(f"hex: {255:base=16, upper=true}")
    io.println(f"padded: {7:width=3}")
    io.println(f"pi: {3.14159:precision=2}")
    io.println(f"flag: {true:true_str="yes", false_str="no"}")
}
```

```output
hex: FF
padded:   7
pi: 3.14
flag: yes
```

To make your own type accept those settings, give it a `fmt_ext` method whose extra
parameters are the settings. A plain `fmt` is enough for `{x}`. The `{x:...}` form
calls `fmt_ext` instead.

```metall
use std.io

struct Temp { degrees Int }

-- `fmt` makes Temp printable, so it works in any f-string.
pub fun Temp.fmt(t Temp, sw &mut StrWriter) void {
    sw.write(t.degrees)
}

-- `fmt_ext` adds a setting for the `:` form: which unit to append.
pub fun Temp.fmt_ext(t Temp, sw &mut StrWriter, unit Str = "C") void {
    sw.write(t.degrees)
    sw.write(unit)
}

fun main() void {
    let t = Temp(20)
    io.println(f"plain {t}")
    io.println(f"with unit {t:unit="F"}")
}
```

```output
plain 20
with unit 20F
```

Writing an f-string into a `StrWriter` assembles a string from several pieces without
allocating for each one:

```metall
use std.io

fun main() void {
    let @a = Arena()
    let sw = StrWriter.new(64, @a)
    sw.write(f"x = {1}")
    sw.write(f", y = {2}")
    io.println(sw.as_str())
}
```

```output
x = 1, y = 2
```

An f-string takes the value of each placeholder at the moment it is written, not when
it is printed. To put in a reference instead of a copy, write `{&x}`. That is the way
to print a `nocopy` value.

```metall
use std.io

nocopy struct Token { id Int }

pub fun Token.fmt(t &Token, sw &mut StrWriter) void {
    sw.write(f"token {t.id}")
}

fun main() void {
    let token = Token(7)
    mut count = 1
    let message = f"{&token}, count {count}"
    count += 1
    io.println(message)
    io.println(count)
}
```

```output
token 7, count 1
2
```

An f-string holds what it was given on the frame of the function that wrote it, so it
cannot be returned from that function. Build a `Str` from it to hand it out:

```metall
fun describe(n Int) FStr {
    f"n = {n}"
}

fun main() void {
    _ = describe(1)
}
```

```error
test.met:2:5: an f-string cannot outlive the function it is written in (via block result): build a Str from it with .build(@a)
    fun describe(n Int) FStr {
        f"n = {n}"
        ^^^^^^^^^^
    }
```

## Integer Arithmetic And Optimization Levels

Integer arithmetic is checked by default. `+`, `-`, and `*` panic on overflow, `<<`
and `>>` panic when the shift amount is out of range for the type, and `INT_MIN / -1`
panics. When you want wraparound, ask for it: the `+%`, `-%`, and `*%` operators wrap.

```metall
use std.io

fun main() void {
    -- A checked `+` would panic here. `+%` wraps on purpose.
    io.println(U8(255) +% U8(1))
}
```

```output
0
```

The compiler's `--opt` flag selects how aggressively the compiler optimizes
and whether those arithmetic checks survive:

- `none`: checks on, no optimization. The development default.
- `safe`: checks on, full optimization. Same behavior as `none`, faster code.
- `fast`: full optimization, and the overflow, shift-range, and `INT_MIN / -1`
  checks are stripped. A plain `+` that overflows now wraps like `+%`, and `1 << 70`
  produces an undefined value instead of panicking. Bounds checks and the
  divide-by-zero check stay on at every level.

So the same source line can panic under `none`/`safe` and silently wrap under `fast`.
Reach for `fast` only once you have measured the need, and write the explicit `+%`
family wherever wraparound is intended, so the behavior does not depend on the
optimization level.

## Terminology

### Generic Type Terms

**Generic declaration**

A declaration with type parameters. Generic structs, unions, shapes, and
functions can be instantiated with different type arguments.

```metall
struct Box<T> {
    value T
}

fun main() void {
    DebugIntern.print_int(Box<Int>(42).value)
}
```

```output
42
```

**Type parameter**

A name declared by a generic declaration. In `Box<T>`, `T` is a type parameter.

**Type argument**

A type supplied for a type parameter. In `Box<Int>`, `Int` is a type argument.
A type takes its arguments directly, `List<Int>.new(8, @a)`, and a function
takes them after a `.`, `id.<Int>(x)`, which is what keeps `a < b` a comparison.

**Type constraint**

A requirement on a type parameter. In `T HasValue`, `HasValue` is a type
constraint on `T`. Other languages often call this a bound.

```metall
shape HasValue {
    -- A type conforms to HasValue by providing this method.
    fun HasValue.value(x HasValue) Int
}

struct Score {
    n Int
}

-- Score conforms to HasValue because this method matches the shape.
fun Score.value(s Score) Int {
    s.n
}

fun print_value<T HasValue>(x T) void {
    DebugIntern.print_int(x.value())
}

fun main() void {
    print_value(Score(7))
}
```

```output
7
```

**Phantom type parameter**

A type parameter that is not used by the runtime representation of a type.

```metall
struct Open {}
struct Closed {}

struct File<State> {
    fd Int
}

fun open_file() File<Open> {
    File<Open>(7)
}

fun read_open(f File<Open>) Int {
    f.fd
}

fun close(f File<Open>) File<Closed> {
    File<Closed>(f.fd)
}

fun main() void {
    let open = open_file()
    DebugIntern.print_int(read_open(open))
    let closed = close(open)
    _ = closed
}
```

```output
7
```

`File<Open>` and `File<Closed>` have the same runtime representation, but they
are different types. This is useful for state, capabilities, brands, units, and
typed handles.

### Shape And Associated Type Terms

**Shape**

A contract describing what a type must provide.

**Associated type**

A type member of a shape. Metall declares a shape's associated types in the
shape parameter list.

```metall
shape Source<Item> {
    -- Item is fixed by the return type of the required next method.
    fun Source.next(s &mut Source) ?Item
}

struct Counter {
    current Int
}

-- Counter conforms to Source, and this method fixes Counter.Item to Int.
fun Counter.next(c &mut Counter) ?Int {
    let value = c.current
    c.current = c.current + 1
    value
}

fun first<S Source>(s &mut S) ?S.Item {
    s.next()
}

fun main() void {
    mut c = Counter(5)
    match first(&mut c) {
        case None: DebugIntern.print_int(0)
        else value: DebugIntern.print_int(value)
    }
}
```

```output
5
```

Here `Item` is an associated type of `Source`.

Not every type parameter is an associated type. `Box<T>` declares a generic
type parameter. `Source<Item>` declares an associated type because `Item` can be
projected from an unknown type that satisfies `Source`, as in `S.Item`.

**Associated type projection**

An associated type selected through a constrained type parameter. If `In` is
constrained by `Source`, `In.Item` projects the `Item` associated type from
`In`.

```metall
shape Source<Item> {
    -- Item is the element type produced by a conforming source.
    fun Source.next(s &mut Source) ?Item
}

struct Once<Item> {
    value ?Item
}

-- Once<Item> conforms to Source, with Source.Item equal to its own Item.
fun Once.next(o &mut Once) ?Item {
    let value = o.value
    o.value = None()
    value
}

struct MapSource<In Source, Out> {
    source In
    -- In.Item is the associated type projected from the Source constraint.
    mapper fun(In.Item) Out
}

fun MapSource.next(m &mut MapSource) ?Out {
    match (&mut m.source).next() {
        case None: None()
        else value: m.mapper(value)
    }
}

fun double(x Int) Int {
    x * 2
}

fun main() void {
    mut source = MapSource(Once(Option(21)), double)
    match (&mut source).next() {
        case None: DebugIntern.print_int(0)
        else value: DebugIntern.print_int(value)
    }
}
```

```output
42
```

`In Source` means that `In` satisfies `Source<In.Item>`. An associated type's
name is part of the public shape API: renaming `Item` changes code that writes
`In.Item`.

Associated type projections can be used in generic data declarations too:

```metall
shape Boxer<Inner> {
    -- Inner is fixed by the return type of the required inner method.
    fun Boxer.inner(b Boxer) Inner
}

struct IntBoxer {
    value Int
}

-- IntBoxer conforms to Boxer, and this method fixes IntBoxer.Inner to Int.
fun IntBoxer.inner(b IntBoxer) Int {
    b.value
}

struct Box<T Boxer> {
    -- T.Inner belongs to the Boxer constraint on T, not to Box itself.
    boxer T.Inner
}

fun main() void {
    DebugIntern.print_int(Box<IntBoxer>(9).boxer)
}
```

```output
9
```

Here `Inner` is still an associated type of `Boxer`, not of `Box`. `Box<T>`
uses the projection `T.Inner` because its type parameter `T` is constrained by
`Boxer`.

**Unconstrained associated type**

An associated type that is not fixed by the shape contract and has no default.
Unconstrained associated types are rejected.

```metall
shape Marker<Item> {}

fun main() void {}
```

```error
test.met:1:14: unused associated type: Item is not used by the shape contract
    shape Marker<Item> {}
                 ^^^^
```

`Item` has nowhere to come from. A concrete `Token` could satisfy
`Marker<Int>`, `Marker<Str>`, or any other `Marker<X>` equally, so `Item` is not
associated with `Token` in a useful way.

### Compiler Terms

**Template**

The compiler-internal form of a generic declaration before concrete type
arguments are known.

**Monomorphization**

The compiler strategy of generating concrete code for each required
instantiation of a generic declaration.

**Monomorphizer**

The compiler pass that performs monomorphization.

**Instantiation**

The act of applying type arguments to a generic declaration, e.g. `Box<Int>`.

**Value parameter**

A lowercase parameter of a generic declaration. It is a constant of the type
written after it, fixed per instance, and it stands wherever a type argument
does, as an array length included. In `Digest<size Int>`, `size` is a value
parameter, and a method reads it as a value.

```metall
use std.io

struct Digest<size Int> {
    data [size]U8
}

fun Digest.bits(d &Digest) Int {
    size * 8
}

fun main() void {
    let d = Digest<4>([4 of U8(0)])
    io.println(d.bits())
    io.println(d.data[..])
}
```

```output
32
[0, 0, 0, 0]
```

**Value argument**

A value supplied for a value parameter: an integer literal, or a value
parameter of the enclosing declaration. In `Digest<32>`, `32` is a value
argument. A construction infers it from an array the way it infers a type
argument, so `Digest([8 of U8(0)])` is a `Digest<8>`, and `Digest<4>` and
`Digest<8>` are two types.

**Synthetic type parameter**

A compiler-created type parameter. The monomorphizer uses synthetic type
parameters internally to represent associated type projections such as
`In.Item` while it checks and instantiates templates.

## Parameterized Types ("Generics")

TODO

## Shapes

TODO

## Errors

## Optionals

## Modules

## Calling C

`extern fun` declares a C function in Metall types, and a call reaches the C
symbol of that name. Metall cannot see what the C side does, so every call is
`unsafe`.

```metall
use std.io

extern fun abs(n I32) I32

fun main() void {
    let x = unsafe abs(-42)
    io.println(x)
}
```

```output
42
```

### Variadic C Functions

Some C functions take more arguments than they name, like
`int fcntl(int fd, int cmd, ...)`. C passes the arguments in the `...` its own
way. On Apple's arm64 they go on the stack, while the named ones go in
registers. A Metall declaration writes the `...` where C has it and names the parameters it passes
there. Each way of calling the function is a declaration of its own, and
`extern("fcntl")` gives each one a Metall name of its own.

```metall !wasm
use std.io

-- F_GETFD passes nothing in the `...`, and F_SETFD passes the new flags.
extern("fcntl") fun fcntl_get(fd I32, cmd I32, ...) I32
extern("fcntl") fun fcntl_set(fd I32, cmd I32, ... flags I32) I32

let f_getfd = I32(1)
let f_setfd = I32(2)
let fd_cloexec = I32(1)

fun main() void {
    let before = unsafe fcntl_get(1, f_getfd)
    let set = unsafe fcntl_set(1, f_setfd, fd_cloexec)
    let after = unsafe fcntl_get(1, f_getfd)
    io.println(before)
    io.println(after)
}
```

```output
0
1
```

To the rest of Metall, `flags` is an ordinary parameter. A call passes it, a
literal takes its type, and `fcntl_set` can be a function value. Without the
`...`, the declaration would compile too, but `fcntl` would read `flags` from
the wrong place. `fcntl_get` still writes its `...`. The function it calls is
variadic, and some targets call such a function differently even when nothing
follows the `...`.

C widens a smaller integer or a `Bool` to an int and an `F32` to a double, a
`Float` in Metall, before it passes them in `...`. A parameter after `...` is
declared at the widened type, so the C side reads what the call passed. An enum
counts as its backing integer. A parameter for an enum backed by a `U8` is
declared as a `U32`.

```metall
use std.ffi

extern fun printf(format ffi.Ptr<U8>, ... c U8) I32

fun main() void {
}
```

```error
test.met:3:45: a parameter after `...` cannot be U8: C passes it widened, declare it as U32
    
    extern fun printf(format ffi.Ptr<U8>, ... c U8) I32
                                                ^^
```

## Standard Library

### Cryptography

The standard library has these building blocks:

- Hashes: `sha`, `sha3`, `blake2`
- Message authentication and key derivation: `hmac`, `hkdf`, `argon2`
- Encryption: `aesgcm`, `chacha20poly1305`
- Key exchange: `x25519`, `p256`, `p384`, `mlkem`
- Signatures: `ed25519`, `p256`, `p384`, `rsa`
- Random numbers: `rand`

The other crypto modules, such as `aes` and `bigmod`, are the parts that
these are built from.

`md5` and `rc4` are broken. They are only here for old formats that need them,
such as PDF.

`tls` is a client for TLS 1.3, and `x509` checks the certificate of the
server. `http.Client` uses both for a URL with `https`.

#### Keys, Secrets And Digests

The modules share three types of `std.crypto`:

- `Key<size>` is a key of exactly `size` bytes.
- `Secret<max_len>` is a secret of up to `max_len` bytes, such as a
  password.
- `Digest<size>` is the result of a hash. It is public.

A function takes a secret key as a `Key` or a `Secret`, never as a plain
slice. Neither of the two can be printed, so a key cannot end up in a log
by accident.

All three types have an `eq()` that compares in constant time. Its running
time does not show where two values differ.

```metall
use std.io
use std.sha

fun main() void {
    let digest = sha.sha256(b"hello")
    -- A digest is public and prints as hex.
    io.println(digest)
    -- `eq()` takes the same time for every other digest.
    let same = sha.sha256(b"hello")
    io.println(digest.eq(&same))
}
```

```output
2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
true
```

A `Secret` starts out empty and is filled with `write()`:

```metall
use std.io
use std.crypto.Secret

fun main() !void {
    -- This secret has room for 64 bytes.
    mut expected = Secret<64>.new()
    try expected.write(b"correct horse")
    mut given = Secret<64>.new()
    try given.write(b"battery staple")
    io.println(expected.eq(&given))
}
```

```output
false
```

#### Randomness

`rand.system()` is the cryptographically secure generator (CSPRNG). It
reads from the operating system. Use it for keys, nonces and everything
else that an attacker must not guess.

`rand.PCG` is a fast generator (PRNG) for tests and simulations. The same
seeds always give the same numbers. Never use it for a secret.

```metall
use std.io
use std.rand

fun main() void {
    -- Two keys from the operating system.
    mut system = rand.system()
    let a = system.key.<32>()
    let b = system.key.<32>()
    io.println(a.eq(&b))

    -- Two generators with the same seeds.
    mut first = rand.PCG.new(1, 2)
    mut second = rand.PCG.new(1, 2)
    io.println(first.u64() == second.u64())
}
```

```output
false
true
```

#### Short-Lived Secrets

`mem.wipe_after()` runs a function and then wipes what the function left
behind: the stack, the registers and every arena created inside it. The
result of the function is not wiped. So create and use a short-lived
secret inside the function, and return only what may stay in memory.

```metall
use std.io
use std.mem
use std.rand
use std.x25519

fun main() !void {
    -- Both private keys and both shared secrets exist only inside the
    -- function. Only the answer leaves it.
    let agree = try mem.wipe_after(fun() !Bool {
        mut system = rand.system()
        let alice = system.key.<32>()
        let bob = system.key.<32>()
        let alice_public = x25519.public_key(&alice)
        let bob_public = x25519.public_key(&bob)
        let alice_shared = try x25519.shared_secret(&alice, bob_public)
        let bob_shared = try x25519.shared_secret(&bob, alice_public)
        alice_shared.eq(&bob_shared)
    })
    io.println(agree)
}
```

```output
true
```

The wiping itself is not implemented yet. Today `mem.wipe_after()` only
runs the function. Code that uses it now gets the wiping later without a
change.

#### Review

An AI model reviewed these modules. No cryptographer has audited them.

- The model was Claude Fable 5.2 (`claude-fable-5-2`) by Anthropic. It ran
  in Claude Code 2.1.332 to 2.1.337 with effort `xhigh`.
- The review ran from 2026-11-27 to 2026-12-07.
- It covered `aes`, `aesgcm`, `argon2`, `bigmod`, `blake2`, `chacha`,
  `chacha20poly1305`, `crypto`, `ed25519`, `field25519`, `hkdf`, `hmac`,
  `mlkem`, `nistec`, `p256`, `p384`, `poly1305`, `rand`, `rsa`, `sha`,
  `sha3` and `x25519`.

The same model reviewed `der`, `tls`, `x509` and the part of `http.Client`
that uses them on 2026-12-27, in Claude Code 2.1.358 with effort `xhigh`.

Most of the reviewed modules were also written with an AI model. So this
review is not an independent audit.

The review looked for the known mistakes of each algorithm. It also left
two tests behind:

- The test vectors of Project Wycheproof, which are made to break
  implementations. About 7,700 of them apply, and all of those pass.
- A run under valgrind. It fails when compiled code jumps on a secret or
  uses one as a memory address.

#### Limitations

- The code is written against timing attacks. It makes no claim about
  power analysis or fault injection.
- Constant time is checked on Linux only, for arm64 and x86-64. X25519,
  Ed25519, ML-KEM and ChaCha20-Poly1305 are checked at opt `fast` only.
- `mem.wipe_after()` does not wipe yet.
- `tls` is a client for TLS 1.3 only. A server that only speaks TLS 1.2
  cannot be reached.
- `x509` does not check whether a certificate was revoked.
- The modules do not offer every variant of an algorithm. ML-KEM comes as
  ML-KEM-768 only, and RSA keys cannot be generated.

## Code From Other Projects

Some modules of the standard library follow the code of other projects.
Their licenses ask that the notices below stay with the code and with what
is built from it.

### Go

`std.mlkem` is a port of `crypto/internal/fips140/mlkem` of Go
(https://go.dev). `std.field25519` follows
`crypto/internal/fips140/edwards25519/field` and `std.x25519` follows
`crypto/ecdh`.

```
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

### BearSSL

`std.aes` follows `aes_ct` of BearSSL (https://bearssl.org) and `std.aesgcm`
follows its `ghash_ctmul64`.

```
Copyright (c) 2016 Thomas Pornin <pornin@bolet.org>

Permission is hereby granted, free of charge, to any person obtaining
a copy of this software and associated documentation files (the
"Software"), to deal in the Software without restriction, including
without limitation the rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to
the following conditions:

The above copyright notice and this permission notice shall be
included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND
NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS
BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN
ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

### jpegli

The encoder in `std.jpeg` follows jpegli (https://github.com/google/jpegli).
Its quantization tables and its adaptive quantization are from there.

```
Copyright (c) the JPEG XL Project Authors.
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this
   list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright notice,
   this list of conditions and the following disclaimer in the documentation
   and/or other materials provided with the distribution.

3. Neither the name of the copyright holder nor the names of its
   contributors may be used to endorse or promote products derived from
   this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

### libjpeg

The decoder in `std.jpeg` turns coefficients into pixels with the integer
arithmetic of libjpeg and libjpeg-turbo.

This software is based in part on the work of the Independent JPEG Group.

### Adobe

`std.pdf` has the names of characters and the tables for Chinese, Japanese and
Korean fonts from the Adobe Glyph List
(https://github.com/adobe-type-tools/agl-aglfn), the CMap Resources
(https://github.com/adobe-type-tools/cmap-resources) and the Mapping Resources
for PDF (https://github.com/adobe-type-tools/mapping-resources-pdf). The tables
are packed into another form.

```
Copyright 2002-2019 Adobe. All rights reserved.
Copyright 1990-2023 Adobe. All rights reserved.
Copyright 1990-2019 Adobe. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

Redistributions of source code must retain the above copyright notice,
this list of conditions and the following disclaimer.

Redistributions in binary form must reproduce the above copyright
notice, this list of conditions and the following disclaimer in the
documentation and/or other materials provided with the distribution.

Neither the name of Adobe nor the names of its contributors may be
used to endorse or promote products derived from this software without
specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

### PDFium

The tables in `std.ccitt`, `std.jbig2` and `std.mqcoder` are from PDFium
(https://pdfium.googlesource.com/pdfium).

```
Copyright 2014 The PDFium Authors

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

### pdf.js

`std.pdf` has the glyph numbers of the standard fonts of Windows from pdf.js
(https://github.com/mozilla/pdf.js). They are written in another form.

```
Copyright 2015 Mozilla Foundation

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
```

## TODO's

Things to document:

- Union autwrap wraps into the first matching variant. In general, there is no ambiguity because variants - like all types - are nominally typed.
  The only thing to watch out for would be mutability: `union Foo = &Int | &mut Int` would wrap a `&mut Int` into `&Int` because it comes first.
