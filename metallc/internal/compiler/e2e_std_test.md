# E2E Std Tests

Tests that use the full prelude and standard library (`lib/` in include paths).

## Std

**io println**

```metall
use std.io

fun main() void {
    io.println("hello std")
}
```

```output
hello std
```

## Macros

**setup macro modules**

These are the modules the macro cases below import. A macro is an ordinary
function that takes a `comp.Type` and writes Metall source into a `StrWriter`,
and what it writes is compiled as part of the file that calls it.

```metall
```

```module.type_name_macro
use std.comp

pub fun type_name(name Str, info comp.Type, sw &mut StrWriter) void {
    sw.write("fun ")
    sw.write(name)
    sw.write("() Str { ")
    sw.write('"')
    match info {
        case comp.BoolType b: { sw.write("Bool") }
        case comp.StrType s: { sw.write("Str") }
        case comp.VoidType v: { sw.write("void") }
        case comp.NeverType v: { sw.write("never") }
        case comp.IntType i: { sw.write(i.name) }
        case comp.FloatType f: { sw.write(f.name) }
        case comp.StructType s: { sw.write("struct ") sw.write(s.name) }
        case comp.UnionType u: { sw.write("union ") sw.write(u.name) }
        case comp.EnumType e: { sw.write("enum ") sw.write(e.name) }
    }
    sw.write('"')
    sw.write(" }")
    sw.write("\n")
}

pub fun field_count(name Str, info comp.Type, sw &mut StrWriter) void {
    match info {
        case comp.StructType s: {
            sw.write("fun ")
            sw.write(name)
            sw.write("() Int { ")
            sw.write(s.fields.len)
            sw.write(" }")
            sw.write("\n")
        }
        else: { }
    }
}
```

```module.fmtstr_macro
use std.comp

fun quote(sw &mut StrWriter) void {
    sw.write('"')
}

pub fun gen_fmt(info comp.Type, sw &mut StrWriter) void {
    match info {
        case comp.StructType s: {
            sw.write("fun ")
            sw.write(s.name)
            sw.write(".fmt(v ")
            sw.write(s.name)
            sw.write(", sw &mut StrWriter) void {")
            sw.write("\n")
            sw.write("    sw.write(")
            quote(sw)
            sw.write(s.name)
            sw.write("{")
            quote(sw)
            sw.write(")")
            sw.write("\n")
            for i in 0..s.fields.len {
                let f = s.fields[i]
                if i > 0 {
                    sw.write("    sw.write(")
                    quote(sw)
                    sw.write(", ")
                    sw.write(f.name)
                    sw.write("=")
                    quote(sw)
                    sw.write(")")
                    sw.write("\n")
                } else {
                    sw.write("    sw.write(")
                    quote(sw)
                    sw.write(f.name)
                    sw.write("=")
                    quote(sw)
                    sw.write(")")
                    sw.write("\n")
                }
                sw.write("    sw.write(v.") sw.write(f.name) sw.write(")") sw.write("\n")
            }
            sw.write("    sw.write(")
            quote(sw)
            sw.write("}")
            quote(sw)
            sw.write(")")
            sw.write("\n")
            sw.write("}")
            sw.write("\n")
        }
        case comp.BoolType b: { }
        case comp.StrType s: { }
        case comp.VoidType v: { }
        case comp.NeverType v: { }
        case comp.IntType i: { }
        case comp.FloatType f: { }
        case comp.UnionType u: { }
        case comp.EnumType e: { }
    }
}
```

**`comp.type_of.<T>()` describes built-ins, a struct and a union alike**

`type_name` matches the `comp.Type` it is given and writes a function returning
that type's name, so every line of output comes from reflection rather than from
a literal in the source. `field_count` writes a function only for a struct, and
the two structs report 2 fields each.

The case is `!wasm` because of the printing, not the reflection: `io.println`
writes straight out while `DebugIntern.print_int` goes through libc's buffered
printf, and wasm has no such buffering, so the two interleave differently there.

```metall !wasm !self-host
use std.comp
use std.io
use local.type_name_macro

type_name_macro.type_name("bool_name", comp.type_of.<Bool>())
type_name_macro.type_name("str_name", comp.type_of.<Str>())
type_name_macro.type_name("int_name", comp.type_of.<Int>())
type_name_macro.type_name("u8_name", comp.type_of.<U8>())
type_name_macro.type_name("u16_name", comp.type_of.<U16>())
type_name_macro.type_name("u32_name", comp.type_of.<U32>())
type_name_macro.type_name("u64_name", comp.type_of.<U64>())
type_name_macro.type_name("i8_name", comp.type_of.<I8>())
type_name_macro.type_name("i16_name", comp.type_of.<I16>())
type_name_macro.type_name("i32_name", comp.type_of.<I32>())
type_name_macro.type_name("rune_name", comp.type_of.<Rune>())
type_name_macro.type_name("float_name", comp.type_of.<Float>())
type_name_macro.type_name("f32_name", comp.type_of.<F32>())

struct Point { x Int y Int }

type_name_macro.type_name("point_name", comp.type_of.<Point>())
type_name_macro.field_count("point_fields", comp.type_of.<Point>())

struct Vec2 { x Float y F32 }

type_name_macro.type_name("vec2_name", comp.type_of.<Vec2>())
type_name_macro.field_count("vec2_fields", comp.type_of.<Vec2>())

union Shape = Point | Bool

type_name_macro.type_name("shape_name", comp.type_of.<Shape>())

fun main() void {
    io.println(bool_name())
    io.println(str_name())
    io.println(int_name())
    io.println(u8_name())
    io.println(u16_name())
    io.println(u32_name())
    io.println(u64_name())
    io.println(i8_name())
    io.println(i16_name())
    io.println(i32_name())
    io.println(rune_name())
    io.println(float_name())
    io.println(f32_name())
    io.println(point_name())
    DebugIntern.print_int(point_fields())
    io.println(vec2_name())
    DebugIntern.print_int(vec2_fields())
    io.println(shape_name())
}
```

```output
Bool
Str
Int
U8
U16
U32
U64
I8
I16
I32
Rune
Float
F32
struct Point
2
struct Vec2
2
union Shape
```

**a macro can write a method that the rest of the file calls**

`gen_fmt` reads `Point`'s fields and writes `Point.fmt`, which `main` then calls
as `p.fmt(sw)` like any hand-written method. Nothing in the file declares `fmt`
itself.

```metall !self-host
use std.comp
use std.io
use local.fmtstr_macro

struct Point { x Int y Int }

fmtstr_macro.gen_fmt(comp.type_of.<Point>())

fun main() void {
    let @a = Arena()
    let sw = StrWriter.new(256, @a)
    let p = Point(10, 20)
    p.fmt(sw)
    io.println(sw.as_str())
}
```

```output
Point{x=10, y=20}
```

**a macro called inside a function body declares at file scope**

`gen_fmt` runs from inside `main`, and what it writes is `Pair.fmt`, a method on
`Pair` rather than something local to `main`. The call two lines below finds it.

```metall !self-host
use std.comp
use std.io
use local.fmtstr_macro

struct Pair { a Str b Int }

fun main() void {
    fmtstr_macro.gen_fmt(comp.type_of.<Pair>())

    let @a = Arena()
    let sw = StrWriter.new(256, @a)
    Pair("hello", 42).fmt(sw)
    io.println(sw.as_str())
}
```

```output
Pair{a=hello, b=42}
```

**reflection reaches `Float` and `F32` fields like any other field**

`Vec2` holds a `Float` and an `F32`, and `gen_fmt` writes `sw.write(v.x)` and
`sw.write(v.y)` for them without knowing their types. Both print through the
same `StrWriter`.

```metall !self-host
use std.comp
use std.io
use local.fmtstr_macro

struct Vec2 { x Float y F32 }

fmtstr_macro.gen_fmt(comp.type_of.<Vec2>())

fun main() void {
    let @a = Arena()
    let sw = StrWriter.new(256, @a)
    Vec2(1.5, 2.5).fmt(sw)
    io.println(sw.as_str())
}
```

```output
Vec2{x=1.5, y=2.5}
```

**an enum reflects its variants, and an enum with none reflects an empty list**

`Suit` has four variants and `variant_names` writes them out in the order they
are declared. `Event` declares a backing type and no variants at all, which
reflects as an empty list rather than as an absent one.

```metall !self-host
use std.comp
use std.io
use local.enum_reflect_macro

enum Suit U8 = hearts | spades | clubs | diamonds

-- An open root has no variants of its own, so it reflects an empty variant list.
enum Event U16

enum_reflect_macro.variant_names("suits", comp.type_of.<Suit>())
enum_reflect_macro.variant_names("events", comp.type_of.<Event>())

fun main() void {
    io.println(suits())
    io.println(events())
}
```

```module.enum_reflect_macro
use std.comp

pub fun variant_names(name Str, info comp.Type, sw &mut StrWriter) void {
    match info {
        case comp.EnumType e: {
            sw.write("fun ") sw.write(name) sw.write("() Str { ")
            sw.write('"')
            sw.write(e.name)
            sw.write(":")
            for i in 0..e.variants.len {
                if i > 0 { sw.write(",") }
                sw.write(e.variants[i].name)
            }
            sw.write('"')
            sw.write(" }")
            sw.write("\n")
        }
        else: { }
    }
}
```

```output
Suit:hearts,spades,clubs,diamonds
Event:
```

**a struct declared inside a function can satisfy a shape**

`Point` and `Point.eq` are declared in `main`'s body, and `assert_eq.<T Eq>`
accepts `Point` because `Point.eq` matches the member `Eq` names. Where a type
is declared does not change which shapes it satisfies.

```metall
use std.io

shape Eq {
    fun Eq.eq(a Eq, b Eq) Bool
}

fun assert_eq<T Eq>(a T, b T) void {
    if a.eq(b) { io.println("equal") } else { io.println("not equal") }
}

fun main() void {
    struct Point { x Int y Int }
    fun Point.eq(a Point, b Point) Bool { a.x == b.x and a.y == b.y }

    assert_eq(Point(1, 2), Point(1, 2))
    assert_eq(Point(1, 2), Point(3, 4))
}
```

```output
equal
not equal
```

**`debug.location()` is the place it is written, not the place it is defined**

The call sits at line 5, column 16 of the program, and that is what prints,
rather than a line inside `std.debug`.

```metall
use std.debug
use std.io

fun main() void {
    io.println(debug.location())
}
```

```output
test.met:5:16
```

**a default argument may be a struct or a union value**

`move_to` defaults `target` to `Point(0, 0)` and `dx` to 1, and `sum` defaults
`s` to `Shape(0)`. Arguments are filled left to right, so passing only a
`Point` still takes `dx` from the default and moves it by 1.

```metall
use std.io

struct Point { x Int y Int }

union Shape = Point | Int

fun move_to(target Point = Point(0, 0), dx Int = 1) Point {
    Point(target.x + dx, target.y)
}

fun sum(s Shape = Shape(0)) Int {
    match s {
        case Point p: p.x + p.y
        case Int n: n
    }
}

fun main() void {
    -- default struct argument
    io.println(move_to().x)
    io.println(move_to().y)
    io.println(move_to(Point(10, 20)).x)
    io.println(move_to(Point(10, 20)).y)
    io.println(move_to(Point(10, 20), 5).x)

    -- default union argument
    io.println(sum())
    io.println(sum(Shape(Point(3, 4))))
    io.println(sum(Shape(99)))
}
```

```output
1
0
11
20
15
0
7
99
```

**os.args returns at least the program name**

```metall !wasm
use std.os
use std.io

fun main() void {
    let a = os.args()
    io.println(a.len > 0)
}
```

```output
true
```

## References To Temporaries

**`&mut` on a call result borrows the temporary for the whole statement**

`"xyz".iter()` produces a value with no name. `&mut` on it yields a reference
that `next()` can advance, and the temporary is still alive when it does. The
first rune of "xyz" is `x`, code point 120.

```metall
use std.io

fun main() void {
    let first = (&mut "xyz".iter()).next()
    match first {
        case Rune r: io.println(r.to_u32())
        else: io.println("none")
    }
}
```

```output
120
```

## Conditional Compilation

A `tag:` on the fence supplies a compile-time tag, the way `-tag` does on the
command line. `#if tag.name` keeps its lines only when that tag is present.

**conditional import with matching tag**

```metall tag:use_io
#if tag.use_io
use std.io
#end

fun main() void {
    io.println("imported")
}
```

```output
imported
```

**conditional import with non-matching tag skips import**

No `nope` tag is set, so `use std.io` is not part of the program and `io` is not
in scope. The program still compiles, because nothing here refers to it.

```metall
#if tag.nope
use std.io
#end

fun main() void {
    DebugIntern.print_str("no import")
}
```

```output
no import
```

## Enums

**`enums.variants.<T>()` lists an enum's variants in declaration order**

The four `Suit` variants come back as a slice of values carrying a
`debug_name`, in the order they are written in the enum.

```metall
use std.io
use std.enums

enum Suit U8 = hearts | spades | clubs | diamonds

fun main() void {
    let all = enums.variants.<Suit>()
    for i in 0..all.len {
        io.println(all[i].debug_name)
    }
}
```

```output
hearts
spades
clubs
diamonds
```

**tag and from_tag convert between an enum and its backing integer**

`Color.green` is the second variant, so its tag is 1. `from_tag` returns an
`Option`, `blue` for 2 and `None` for 7, which no variant of `Color` carries.

```metall
use std.io
use std.enums

enum Color U8 = red | green | blue

fun main() void {
    io.println(Color.green.tag)
    match enums.from_tag.<Color>(2) {
        case None: io.println("none")
        else c: io.println(c.debug_name)
    }
    match enums.from_tag.<Color>(7) {
        case None: io.println("out of range")
        else c: io.println("BAD")
    }
}
```

```output
1
blue
out of range
```

## Format Strings

**every f-string form: `f`, `f#`, `f##`, `fm`, `fb` and `fbm`**

Each prefix decides what counts as an interpolation. `f` takes `{...}`, `f#`
takes `#{...}` and leaves bare braces alone, `f##` takes `##{...}`, `fm` dedents
its lines, and `fb`/`fbm` build bytes instead of a `Str`. `build(@a)` produces a
value in an arena and `sw.write(..)` appends to a `StrWriter` instead.

```metall
fun main() void {
    let @a = Arena()
    let x = 42
    -- Each line is labeled with the modifier it exercises, so the output maps
    -- one-to-one to the input.

    -- f: a string, an expression, a bool, and a float.
    DebugIntern.print_str(f"f: {"s"} {1 + 2} {true} {3.5}".build(@a))

    -- f#: #{...} interpolates; bare braces stay literal.
    DebugIntern.print_str(f#"f#: {bare} #{x}"#.build(@a))

    -- f##: needs ##{...}, so a lone #{ stays literal.
    DebugIntern.print_str(f##"f##: #{lone} ##{x}"##.build(@a))

    -- if-expression with braced, string-literal branches; the braces balance.
    DebugIntern.print_str(f"if: {if x > 0 { "pos" } else { "neg" }}".build(@a))

    -- fm: dedented; an interpolated value keeps its own newlines verbatim.
    let two = "p\n  q"
    DebugIntern.print_str(fm"
        fm: x={x}
        {two}
        ".build(@a))

    -- write: two f-strings append into one StrWriter, no intermediate Str.
    let sw = StrWriter.new(16, @a)
    sw.write(f"wr: a={x}")
    sw.write(f" b={true}")
    DebugIntern.print_str(sw.as_str())

    -- fb: bytes round-trip to text; é is multi-byte UTF-8.
    DebugIntern.print_str(Str.from_utf8_lossy(fb"fb: café {x}".build(@a), @a))

    -- fb byte length exceeds the character count: é is 2 bytes, \xff a raw byte.
    let raw = fb"é\xff".build(@a)
    DebugIntern.print_str(f"fb.len: {raw.len}".build(@a))

    -- fbm: multi-line bytes; \u{1F600} is a single 4-byte char.
    let smile = fbm"
        \u{1F600}
        ".build(@a)
    DebugIntern.print_str(f"fbm.len: {smile.len}".build(@a))
}
```

```output
f: s 3 true 3.5
f#: {bare} 42
f##: #{lone} 42
if: pos
fm: x=42
p
  q
wr: a=42 b=true
fb: café 42
fb.len: 3
fbm.len: 4
```

**an f-string is a value: it is printed, kept, passed on and built**

An f-string holds what it interpolates and writes its text when something asks
for it. Every interpolation is evaluated once, where the f-string is written:
`count` is 1 in `kept` however often it is printed and whatever `count` is by
then. `{&token}` interpolates a reference, which is how a `nocopy` value gets
in, and `&make(8)` keeps its temporary alive for the block.

```metall
use std.io

nocopy struct Token { id Int }

pub fun Token.fmt(t &Token, sw &mut StrWriter) void {
    sw.write(f"token {t.id}")
}

fun make(id Int) Token { Token(id) }

enum HalfErr Err = odd

fun half(n Int) !Int {
    if n % 2 != 0 {
        return HalfErr.odd
    }
    n / 2
}

fun show<T HasFmt>(label Str, v T) void {
    io.println(f"{label}: {v}")
}

fun label(name Str, @a Arena) Str {
    f"<{name}>".build(@a)
}

fun run() !void {
    let @long = Arena()
    mut count = 1
    let kept = f"count = {count}"
    count += 1
    io.println(kept)
    io.println(kept)

    let token = Token(7)
    io.println(f"{&token} and {&make(8)}")
    io.println(f"half of 8 is {try half(8)}")
    show("passed on", f"inner {count}")

    let width = 6
    io.println(f"[{count:width=width}] [{255:base=16, upper=true}]")

    -- The text outlives what was interpolated into it.
    mut built = ""
    let sw = StrWriter.new(16, @long)
    {
        let @short = Arena()
        let word = "ab".repeat(2, @short)
        built = label(word, @long)
        sw.write(f"{word}!")
    }
    io.println(built)
    io.println(sw.as_str())
    io.println(f"half of 7 is {try half(7)}")
}

fun main() void {
    match run() {
        case Err e: io.println(e.debug_name)
        else:
    }
}
```

```output
count = 1
count = 1
token 7 and token 8
half of 8 is 4
passed on: inner 2
[     2] [FF]
<abab>
abab!
test.HalfErr.odd
```

**format specifier dispatches to fmt_ext**

A `:` specifier routes an interpolation through the value's `fmt_ext` instead of
`fmt`, passing the StrWriter first and the parsed spec arguments after it. Named
arguments reach their parameter by name regardless of order, and a bare specifier
passes positionally.

```metall
struct Labeled { n Int }

-- A test-only stand-in: it echoes the spec arguments so the test can assert they
-- arrive in the right slots whether written named or positional.
fun Labeled.fmt_ext(l Labeled, sw &mut StrWriter, base Int, upper Bool) void {
    sw.write(l.n)
    sw.write("/")
    sw.write(base)
    sw.write("/")
    sw.write(upper)
}

fun main() void {
    let @a = Arena()
    let lab = Labeled(7)
    DebugIntern.print_str(f"named: {lab:upper=true, base=16}".build(@a))
    DebugIntern.print_str(f"pos: {lab:8, false}".build(@a))
}
```

```output
named: 7/16/true
pos: 7/8/false
```

**format specifiers on built-in types**

Every integer type takes the same `base`/`upper`/`width` spec (the narrow types delegate
to `Int`/`U64`), so each line below prints that type's max in upper-case hex and the column
doubles as a range table. `Float`/`F32` take `precision` and a space-padded
`width`. `Bool` takes the word printed for each case.

```metall
fun main() void {
    let @a = Arena()

    DebugIntern.print_str(f"I8  {I8(0x7F):base=16, upper=true}".build(@a))
    DebugIntern.print_str(f"I16 {I16(0x7FFF):base=16, upper=true}".build(@a))
    DebugIntern.print_str(f"I32 {I32(0x7FFF_FFFF):base=16, upper=true}".build(@a))
    DebugIntern.print_str(f"Int {Int(0x7FFF_FFFF_FFFF_FFFF):base=16, upper=true}".build(@a))
    DebugIntern.print_str(f"U8  {U8(0xFF):base=16, upper=true}".build(@a))
    DebugIntern.print_str(f"U16 {U16(0xFFFF):base=16, upper=true}".build(@a))
    DebugIntern.print_str(f"U32 {U32(0xFFFF_FFFF):base=16, upper=true}".build(@a))
    DebugIntern.print_str(f"U64 {U64(0xFFFF_FFFF_FFFF_FFFF):base=16, upper=true}".build(@a))

    -- base 2/8/16 (lower-case) and a zero-padded width, sign ahead of the padding.
    DebugIntern.print_str(f"bin {5:base=2} oct {64:base=8} hex {255:base=16}".build(@a))
    DebugIntern.print_str(f"pad {42:width=6} neg {-42:width=6}".build(@a))

    -- Float / F32: fixed precision and a space-padded width.
    DebugIntern.print_str(f"Float {3.14159:precision=2} {-3.14:width=8}".build(@a))
    DebugIntern.print_str(f"F32   {1.5.to_f32():precision=3} {2.5.to_f32():width=8}".build(@a))

    -- Bool: the word printed for each case.
    DebugIntern.print_str(f"Bool  {true:true_str="yes"} {false:false_str="no"}".build(@a))
}
```

```output
I8  7F
I16 7FFF
I32 7FFFFFFF
Int 7FFFFFFFFFFFFFFF
U8  FF
U16 FFFF
U32 FFFFFFFF
U64 FFFFFFFFFFFFFFFF
bin 101 oct 100 hex ff
pad     42 neg    -42
Float 3.14    -3.14
F32   1.500      2.5
Bool  yes no
```

## Arithmetic Overflow

`abs` is a full-prelude function, so its overflow test lives here rather than
with the minimal-prelude overflow tests in `e2e_test.md`. It is `!fast` because
`fast` disables the overflow check.

**abs of the most negative Int panics**

`Int.abs` negates with a checked subtract, and the most negative `Int` has no
positive counterpart, so the negation overflows and panics. The panic comes from
inside the prelude, so the line and column are redacted here.

```metall !fast
fun main() void {
    let min = -9223372036854775808
    DebugIntern.print_int(min.abs())
}
```

```panic
prelude.met:<ignored in test>: integer overflow
```

## Symbol Imports

`use a.b.Name` binds the name to the symbol itself, so construction, an instance
method, a static call, a factory, a function, an enum variant and a union all
behave exactly as they do in the module that declares them. `use Pt =
local.geo.Point` binds the same struct under a different local name.

**setup symbol-import module**

```metall
```

```module.geo
pub struct Point { pub x Int pub y Int }
pub fun Point.sum(p Point) Int { p.x + p.y }
pub fun Point.origin() Point { Point(10, 20) }
pub fun get_answer() Int { 42 }
pub enum Color U8 = red | green | blue
pub union Either = Int | Str
```

**imported symbols run as the real symbol**

```metall
use std.io
use Pt = local.geo.Point
use local.geo.get_answer
use local.geo.Color
use local.geo.Either

fun main() void {
    let p = Pt(3, 4)
    io.println(p.sum())
    io.println(Pt.sum(p))
    let o = Pt.origin()
    io.println(o.x)
    io.println(get_answer())
    io.println(Color.green.tag)
    let e Either = "hi"
    match e {
        case Int n: io.println(n)
        case Str s: io.println(s)
    }
}
```

```output
7
7
10
42
1
hi
```

## Method Visibility

A non-public method on a generic type cannot be called from another module, the
same rule a non-public field already enforces.

**setup generic module with a private method**

```metall
```

```module.holder
pub struct Holder<T> {
    pub v T
}
pub fun Holder.make(x T) Holder<T> { Holder<T>(x) }
fun Holder.secret(h Holder) T { h.v }
```

**a private method on a generic type is not callable cross-module**

```metall
use local.holder.Holder

fun main() void {
    let h = Holder<Int>.make(5)
    DebugIntern.print_int(h.secret())
}
```

```error
test.met:5:29: method holder.Holder<Int>.secret is not public
        let h = Holder<Int>.make(5)
        DebugIntern.print_int(h.secret())
                                ^^^^^^
    }
```
## Nocopy

**a nocopy value moves into a generic container and out again with `mem.replace`**

`push` moves `value` into the stack, and `main` moves `two` into `push`. `pop`
takes each one out of its slot with `mem.replace`, which leaves a `None`
behind, so the handles come out in reverse order. Replacing the field of `b`
hands back the old handle and
leaves the new one in the field. `is_some`, `is_none`, `is_ok` and `is_err`
only borrow, so `slot` and `res` are asked about while a handle is inside, and
`mem.replace` still takes the handle out of `slot` afterwards. The last
`mem.replace` gets its place from `pick(&mut seven)` and moves `eight` into it,
so `was` is the 7 and `seven` holds the 8.

```metall
use std.mem

nocopy struct Handle { id Int }

struct Stack<T> {
    slots []mut ?T
    len Int
}

fun Stack.new(capacity Int, @a Arena) Stack {
    Stack(@a.slice.<?T>(capacity, None()), 0)
}

fun Stack.push(s &mut Stack, value T) void {
    s.slots[s.len] = Option(value)
    s.len += 1
}

fun Stack.pop(s &mut Stack) ?T {
    if s.len == 0 {
        return None()
    }
    s.len -= 1
    mem.replace(&mut s.slots[s.len], None())
}

struct Box { h Handle }

fun take(h Handle) Int { h.id }

fun pick(h &mut Handle) &mut Handle { h }

fun main() void {
    let @a = Arena()
    mut s = Stack<Handle>.new(4, @a)
    s.push(Handle(1))
    let two = Handle(2)
    s.push(two)
    for {
        let top = try s.pop() else { break }
        DebugIntern.print_int(take(top))
    }
    mut b = Box(Handle(3))
    let old = mem.replace(&mut b.h, Handle(4))
    DebugIntern.print_int(take(old))
    DebugIntern.print_int(b.h.id)
    mut slot = Option(Handle(5))
    DebugIntern.print_bool(slot.is_some())
    let five = mem.replace(&mut slot, None()).or_default(Handle(0))
    DebugIntern.print_int(take(five))
    DebugIntern.print_bool(slot.is_none())
    let res !Handle = Handle(6)
    DebugIntern.print_bool(res.is_ok())
    DebugIntern.print_bool(res.is_err())
    mut seven = Handle(7)
    let eight = Handle(8)
    let was = mem.replace(pick(&mut seven), eight)
    DebugIntern.print_int(take(was))
    DebugIntern.print_int(seven.id)
}
```

```output
2
1
3
4
true
5
true
true
false
7
8
```

**a nocopy value that was borrowed and changed through its name arrives where it is moved**

Each number printed is a `Handle` that reached `take` or a `Box` after its
name was used for something else first. `configured` changes `h` twice before
it moves it. `picked` moves `h` in a branch that returns and borrows it
otherwise. `refilled` moves `h`, assigns it again, and does both once more in
every iteration of the loop. In `deferred` the `defer` moves `h` when the
block is left, which is after `peek(&h)` ran. `wrap` borrows its `T` and then
moves it into the `Box`. `parted` moves `p.left`, reads `p.right` while that
field is gone, and moves `p.left` again once it has a new value.

```metall
nocopy struct Handle { id Int }

struct Box<T> { v T }

struct Pair {
    left Handle
    right Handle
}

fun Handle.bump(h &mut Handle) void {
    h.id += 1
}

fun take(h Handle) Int { h.id }

fun peek(h &Handle) Int { h.id }

fun size_of<T>(v &T) Int { 1 }

fun configured() Int {
    mut h = Handle(1)
    h.bump()
    h.id = h.id + peek(&h)
    take(h)
}

fun picked(c Bool) Int {
    let h = Handle(5)
    if c {
        return take(h)
    }
    peek(&h) + 1
}

fun refilled() Int {
    mut h = Handle(10)
    mut sum = take(h)
    h = Handle(20)
    for i in 0..2 {
        sum = sum + take(h)
        h = Handle(30 + i)
    }
    sum + take(h)
}

fun deferred() Int {
    mut sum = 0
    {
        let h = Handle(7)
        defer { sum = sum + take(h) }
        sum = sum + peek(&h) * 10
    }
    sum
}

fun wrap<T>(v T) Box<T> {
    DebugIntern.print_int(size_of(&v))
    Box(v)
}

fun parted() Int {
    mut p = Pair(Handle(1), Handle(2))
    let first = take(p.left) + peek(&p.right) * 10
    p.left = Handle(3)
    first + take(p.left) * 100
}

fun main() void {
    DebugIntern.print_int(configured())
    DebugIntern.print_int(picked(true))
    DebugIntern.print_int(picked(false))
    DebugIntern.print_int(refilled())
    DebugIntern.print_int(deferred())
    DebugIntern.print_int(wrap(Handle(9)).v.id)
    DebugIntern.print_int(parted())
}
```

```output
4
5
6
91
77
1
9
321
```
