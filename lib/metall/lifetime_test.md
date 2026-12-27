# Lifetime Tests

A block `facts` shows what each function does with pointers. `s0` is the value of the first statement of the
function, `s1` is the value of the second one, and so on. `b0` is the body of the function, and the blocks inside of
it are `b1`, `b2` and so on. A number points at nothing, so it has no facts. A call that ends with `in b1` has a
`noescape` result, and that stays in `b1`.

A block `error` shows what is wrong with a program. If it is empty, the program is right.

## Copies and references

**A copy of a reference is a load, and a copy of a number gives no fact**

```metall
fun f(r &Int, n Int) void {
    let a = r
    let b = n
}
```

```facts
facts test.f
    load s0 from r#0
    put s0 into a#2
```

**A `&x` points at `x`**

```metall
fun f(x Int) void {
    let r = &x
}
```

```facts
facts test.f
    point s0 at x#0
    put s0 into r#1
```

**A `&x` of a constant of the module points at the constant**

A constant never dies, so a function can return a reference to it.

```metall module
let one = 1

fun f() &Int {
    &one
}
```

```facts
facts test.f
    point s0 at test.one
    give s0
```

**A `Str` constant as the result of a function gives no fact**

The text of a constant is in the binary, so it never dies.

```metall
fun f() Str {
    "abc"
}
```

```facts
facts test.f
```

**A move and a look at a value are loads like a copy**

The guard looks at `o` and at its payload. The body of the case moves the payload into `c`, and `o` has no value
behind that.

```metall
nocopy struct Conn {
    host &Int
}

fun f(o Option<Conn>) void {
    match o {
        case Conn c if c.host.* > 0: {}
        else: {}
    }
}
```

```facts
facts test.f
    load s0 from o#0
    put s0 into temp#2
    hold temp#2 from s2 to s4
    load s4 from temp#2.as<test.Conn>
    put s4 into c#1
    hold temp#2 from s2 to s8
    load s8 from temp#2.as<test.Conn>
    moved s8 out of o#0
    put s8 into c#1
```

## Assignments

**An assignment to a field behind a reference puts the value into the place behind the reference**

```metall
struct Box {
    r &Int
}

fun f(b &mut Box, r &Int) void {
    b.r = r
}
```

```facts
facts test.f
    load s0 from r#1
    put s0 into b#0.*.r
```

**A value that exists before the assignment is joined and put into the place**

`g(a)` can still read the old `a`, so its result is there before `a` changes.

```metall
fun g(r &Int) &Int {
    r
}

fun f(r &Int) void {
    mut a = r
    a = g(a)
}
```

```facts
facts test.g
    load s0 from r#0
    give s0

facts test.f
    load s0 from r#0
    put s0 into a#1
    load s1 from a#1
    call s2 = test.g(s1)
    join s3 from s2
    put s3 into a#1
```

## Structs and unions

**A struct joins each field into its own part, and a field with a number is left out**

```metall
struct Item {
    name &Int
    count Int
    owner &Int
}

fun f(a &Int, n Int, b &Int) Item {
    Item(a, n, b)
}
```

```facts
facts test.f
    load s0 from a#0
    load s2 from b#2
    join s3.name from s0
    join s3.owner from s2
    give s3
```

**A union joins its value into the part of the variant**

```metall
union U = Int | &Int

fun f(r &Int) U {
    U(r)
}
```

```facts
facts test.f
    load s0 from r#0
    join s1.as<&Int> from s0
    give s1
```

**A `&` binding of a `case` points into the variant and is confined to the `case`**

Behind the `case`, the union can hold another variant.

```metall
union U = Int | Bool

fun f(u &U) void {
    match u {
        case Int &i: {}
        case Bool: {}
    }
}
```

```facts
facts test.f
    hold u#0.* from s0 to s2
    point s2 at u#0.*.as<Int>
    confine s2 to b1
    put s2 into i#1
```

**A `&` binding of a `case` with a part of an enum is confined to the `case`**

Behind the `case`, `e` can hold a value that is no `AErr`.

```metall
enum E U8

enum AErr E = a | b

enum BErr E = c | d

fun f(e &E) void {
    match e {
        case AErr &q: {}
        else: {}
    }
}
```

```facts
facts test.f
    hold e#0.* from s0 to s2
    point s2 at e#0.*.as<test.AErr>
    confine s2 to b1
    put s2 into q#1
```

**Each `case` of a `match` with a guard reads the variant that the union had at the start**

`s1` reads the variant. A guard can write the union behind that, and then `case Int &i` still runs.

```metall
union U = Int | Bool

fun f(u &U, c Bool) void {
    match u {
        case Int if c: {}
        case Int &i: {}
        case Bool: {}
    }
}
```

```facts
facts test.f
    load s0 from u#0
    put s0 into temp#3
    hold temp#3.* from s1 to s11
    point s11 at temp#3.*.as<Int>
    confine s11 to b7
    put s11 into i#2
```

**An assignment to a struct with a union in it can change the variant of the union**

`n` is no union and has none in it.

```metall
union U = Int | Bool

struct Item {
    u U
}

fun f(item &mut Item, n &mut Int) void {
    item.* = Item(U(5))
    n.* = 5
}
```

```facts
facts test.f
    retag item#0.*
```

## Arrays and slices

**An array joins all of its values without a part, also if one value fills it**

```metall
fun f(a &Int, b &Int) void {
    let xs = [a, b]
    let ys = [3 of a]
}
```

```facts
facts test.f
    load s0 from a#0
    load s1 from b#1
    join s2 from s0
    join s2 from s1
    put s2 into xs#2
    load s3 from a#0
    join s4 from s3
    put s4 into ys#3
```

**A slice of an array points at the array, and a slice of a slice is a load**

```metall
fun f(a [3]Int, s []Int) void {
    let x = a[..]
    let y = s[..]
}
```

```facts
facts test.f
    point s0 at a#0
    put s0 into x#2
    load s2 from s#1
    put s2 into y#3
```

## Arenas

**A new arena is allocated in its block**

```metall
fun f() void {
    let @a = Arena()
}
```

```facts
facts test.f
    allocate s0 in b0
    put s0 into @a#0
    load s1 from @a#0
```

**A sub-arena is allocated in the arena that it is made from**

```metall
fun f(@a Arena) void {
    let @b = @a.arena()
}
```

```facts
facts test.f
    load s0 from @a#0
    allocate s1 in s0
    put s1 into @b#1
```

**A `new` is allocated in its arena with the value**

```metall
fun f(@a Arena, r &Int) &mut &Int {
    @a.new(r)
}
```

```facts
facts test.f
    load s0 from @a#0
    load s1 from r#1
    allocate s2 in s0 with s1
    give s2
```

**A new slice is allocated in its arena with the value of its elements**

```metall
fun f(@a Arena, r &Int) []mut &Int {
    @a.slice(2, r)
}
```

```facts
facts test.f
    load s0 from @a#0
    load s1 from r#1
    allocate s9 in s0 with s1
    give s9
```

**A slice that grows is allocated with the value of its new elements and from the old slice**

The result can refer to the old elements, and otherwise the new ones hold what the old ones held.

```metall
fun f(@a Arena, xs []mut &Int, r &Int) []mut &Int {
    @a.grow(xs, 9, r)
}
```

```facts
facts test.f
    load s0 from @a#0
    load s1 from xs#1
    put s1 into temp#3
    load s2 from r#2
    allocate s15 in s0 with s2 from temp#3
    give s15
```

## Raw pointers

**A raw pointer that is made from a reference to the same type is a join**

```metall
use std.ffi

fun f(r &Int) ffi.Ptr<Int> {
    ffi.ref_ptr(r)
}
```

```facts
facts test.f
    load s0 from r#0
    join s1 from s0
    give s1
```

**A cast of a raw pointer to another type is a join and makes one piece**

The bytes of a field can be read through the new pointer, and so can the ones of the field behind it.

```metall
use std.ffi

unsafe fun f(p ffi.Ptr<Int>) ffi.Ptr<U8> {
    unsafe p.cast_ptr.<U8>()
}
```

```facts
facts test.f
    load s0 from p#0
    join s1 from s0
    one piece s1
    give s1
```

**An `offset` of a raw pointer is a join and makes one piece**

```metall
use std.ffi

fun f(p ffi.Ptr<Int>) ffi.Ptr<Int> {
    p.offset(1)
}
```

```facts
facts test.f
    load s0 from p#0
    join s1 from s0
    one piece s1
    give s1
```

**A slice that is made from a raw pointer is a join and makes one piece**

```metall
use std.ffi

unsafe fun f(p ffi.Ptr<Int>) []Int {
    unsafe p.as_slice(3)
}
```

```facts
facts test.f
    load s0 from p#0
    join s8 from s0
    one piece s8
    give s8
```

**A raw pointer is handed out if the program gets its address, but not if it is only compared with null**

The program can make a pointer of the number from `as_u64` again. The result of `is_null` does not say where `p` points.

```metall
use std.ffi

fun f(p ffi.Ptr<Int>) U64 {
    p.as_u64()
}

fun g(p ffi.Ptr<Int>) Bool {
    p.is_null()
}
```

```facts
facts test.f
    load s0 from p#0
    hand out s0

facts test.g
    load s0 from p#0
```

## Calls

**A call names its arguments, and a call with numbers only is left out**

The `_` stands for the argument `n`, which points at nothing.

```metall
fun g(n Int, r &Int) void {}

fun h(n Int) void {}

fun f(n Int, r &Int) void {
    g(n, r)
    h(n)
}
```

```facts
facts test.g

facts test.h

facts test.f
    load s1 from r#1
    call test.g(_, s1)
```

**A call of a function in a local names the function as its first argument, also if the rest is only numbers**

`s1` is the function that `twice` holds. The function `test.f.__fun_value_1` is what the compiler makes for the value
`same`. All that it does is to call `same`.

```metall
fun same(r &Int) &Int {
    r
}

fun double(n Int) Int {
    n * 2
}

fun f(r &Int) &Int {
    mut twice = double
    let two = twice(1)
    mut get = same
    get(r)
}
```

```facts
facts test.same
    load s0 from r#0
    give s0

facts test.double

facts test.f
    function s0 is test.double
    put s0 into twice#1
    load s1 from twice#1
    call s2 = s1(s1, _)
    function s3 is test.same
    put s3 into get#3
    load s4 from get#3
    load s5 from r#0
    call s6 = s4(s4, s5)
    give s6

facts test.f.__fun_value_0

facts test.f.__fun_value_1
    load s0 from r#1
    call s1 = test.same(s0)
    give s1
```

## Control flow

**The facts of both sides of an `if` stand in the order of the text**

```metall
fun f(c Bool, a &Int, b &Int) &Int {
    if c {
        a
    } else {
        b
    }
}
```

```facts
facts test.f
    load s2 from a#1
    put s2 into temp#3
    load s3 from b#2
    put s3 into temp#3
    load s4 from temp#3
    give s4
```

**The facts of the body of a loop stand between the ones in front of the loop and behind it**

```metall
fun f(a &Int, b &Int) &Int {
    mut r = a
    for {
        r = b
        break
    }
    r
}
```

```facts
facts test.f
    load s0 from a#0
    put s0 into r#2
    load s2 from b#1
    put s2 into r#2
    load s4 from r#2
    give s4
```

## A reference that lives too long

**The error names the block if a reference is the value of a block in an assignment**

```metall
fun f() void {
    let one = 1
    mut r = &one
    r = {
        mut z = 5
        &z
    }
}
```

```error
test.met:6:9: reference escaping its allocation scope (via block result)
            mut z = 5
            &z
            ^^
        }
```

**The error names the outer variable if the whole assignment is in the block**

```metall
fun f() void {
    let one = 1
    mut r = &one
    {
        mut z = 5
        r = &z
    }
}
```

```error
test.met:6:13: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 5
            r = &z
                ^^
        }
```

**The error names the `*` if a reference goes into a field of an element behind it**

```metall
struct Item {
    r &Int
}

fun f(items &mut [2]Item) void {
    mut z = 5
    items.*[0].r = &z
}
```

```error
test.met:7:20: reference escaping its allocation scope (via deref assignment)
        mut z = 5
        items.*[0].r = &z
                       ^^
    }
```

**A reference to a local that is stored behind two references of a parameter is an error**

```metall
fun f(r &mut &mut &Int) void {
    mut z = 5
    r.*.* = &z
}
```

```error
test.met:3:13: reference escaping its allocation scope (via deref assignment)
        mut z = 5
        r.*.* = &z
                ^^
    }
```

**A slice of a new array cannot be returned if an element comes from a local**

The array dies with `f`, because its element is not known before the program runs.

```metall
fun f() []&Int {
    mut x = 1
    let r = &x
    [r][..]
}
```

```error
test.met:4:5: reference escaping its allocation scope (via block result)
        let r = &x
        [r][..]
        ^^^^^^^
    }
```

**A slice of a new array cannot be returned if an element is a reference to a local**

```metall
fun f() []&Int {
    mut x = 1
    [&x][..]
}
```

```error
test.met:3:5: reference escaping its allocation scope (via block result)
        mut x = 1
        [&x][..]
        ^^^^^^^^
    }
```

**A function cannot return a reference to a `let` whose value comes from a parameter**

```metall
fun f(n Int) &Int {
    let x = n
    &x
}
```

```error
test.met:3:5: reference escaping its allocation scope (via block result)
        let x = n
        &x
        ^^
    }
```

**A function cannot return a reference to a `mut`, also if it starts with a known value**

```metall
fun f() &Int {
    mut x = 1
    &x
}
```

```error
test.met:3:5: reference escaping its allocation scope (via block result)
        mut x = 1
        &x
        ^^
    }
```

**A reference to the result of a call cannot be returned**

`z` is a local of `bad`, also if `t.get()` never ends.

```metall
struct T {}

fun T.get(t &T) Int {
    for {}
}

fun bad(t &T) &Int {
    let z = t.get()
    &z
}
```

```error
test.met:9:5: reference escaping its allocation scope (via block result)
        let z = t.get()
        &z
        ^^
    }
```

**A reference to a local that a generic function with a constraint returns is an error although nobody calls it**

`n` is a local of `count` for every type that has a `len`.

```metall
shape Sized {
    fun Sized.len(s &Sized) Int
}

fun count<T Sized>(items &T) &Int {
    let n = items.len()
    &n
}
```

```error
test.met:7:5: reference escaping its allocation scope (via block result)
        let n = items.len()
        &n
        ^^
    }
```

**A generic function cannot return the `noescape` result of a function of its constraint, although nobody calls it**

The shape says that nobody keeps the result of `view`. So `get` is wrong for every type.

```metall
shape View {
    fun View.view(v &View) noescape &Int
}

fun get<T View>(v &T) &Int {
    v.view()
}
```

```error
test.met:6:5: reference escaping its allocation scope (via block result)
    fun get<T View>(v &T) &Int {
        v.view()
        ^^^^^^^^
    }
```

**A reference that a call takes out of one variant of a union cannot be stored in an outer variable**

```metall
struct Near {
    r &Int
}

struct Far {
    r &Int
}

union Either = Near | Far

fun keep(out &mut &Int, e Either) void {
    match e {
        case Near: {}
        case Far f: out.* = f.r
    }
}

fun f(one &Int) void {
    mut out = one
    {
        mut two = 2
        keep(&mut out, Far(&two))
    }
}
```

```error
test.met:22:28: reference escaping its allocation scope (via mutation of outer variable)
            mut two = 2
            keep(&mut out, Far(&two))
                               ^^^^
        }
    trace:
      test.met:22:28: borrowed here
                keep(&mut out, Far(&two))
                                   ^^^^
      test.met:22:24: wrapped into a union here
                keep(&mut out, Far(&two))
                               ^^^^^^^^^
      test.met:22:24: passed to `test.keep` here
                keep(&mut out, Far(&two))
                               ^^^^^^^^^
      test.met:14:21: bound to `f` here
                case Far f: out.* = f.r
                            ^^^^^^^^^^^
      test.met:14:21: stored into `out` here
                case Far f: out.* = f.r
                            ^^^^^^^^^^^
      test.met:22:9: escapes here
                keep(&mut out, Far(&two))
                ^^^^^^^^^^^^^^^^^^^^^^^^^
```

**Two functions that call each other cannot store a reference to a local further out**

`ping` hands `long` to `pong` as `b`. Only when `pong` calls `ping` again, `long` is the `a` of a `pong`.

```metall
fun ping(a &mut &Int, b &mut &Int, r &Int) void {
    pong(b, a, r)
}

fun pong(a &mut &Int, b &mut &Int, r &Int) void {
    a.* = r
    ping(a, b, r)
}

fun f(one &Int) void {
    mut long = one
    {
        mut two = 2
        mut short = one
        ping(&mut long, &mut short, &two)
    }
}
```

```error
test.met:15:37: reference escaping its allocation scope (via mutation of outer variable)
            mut short = one
            ping(&mut long, &mut short, &two)
                                        ^^^^
        }
    trace:
      test.met:15:37: borrowed here
                ping(&mut long, &mut short, &two)
                                            ^^^^
      test.met:15:37: passed to `test.ping` here
                ping(&mut long, &mut short, &two)
                                            ^^^^
      test.met:2:16: passed to `test.pong` here
            pong(b, a, r)
                       ^
      test.met:7:16: passed to `test.ping` here
            ping(a, b, r)
                       ^
      test.met:6:5: stored into `a` here
            a.* = r
            ^^^^^^^
      test.met:15:9: escapes here
                ping(&mut long, &mut short, &two)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**A reference to a local that comes back through two functions that call each other cannot be returned**

`first` returns what `same` returns, and that is its own `r`. So `second` returns a reference to `short`.

```metall
fun first(r &Int, n Int) &Int {
    if n > 0 {
        return second(r, n - 1)
    }
    same(r)
}

fun second(r &Int, n Int) &Int {
    mut short = 5
    first(&short, n)
}

fun same(r &Int) &Int {
    r
}
```

```error
test.met:10:11: reference escaping its allocation scope (via block result)
        mut short = 5
        first(&short, n)
              ^^^^^^
    }
```

**The trace names what stores a reference, and not the calls between two functions**

`first` and `second` call each other until `n` is 0. The reference to `short` gets into `slot` only through `again` and
`more`.

```metall
struct Slot { r &Int }

fun first(n Int, slot &mut Slot, r &Int) void {
    if n == 0 {
        let again = r
        let more = again
        slot.r = more
        return void
    }
    second(n - 1, slot, r)
}

fun second(n Int, slot &mut Slot, r &Int) void {
    first(n, slot, r)
}

fun main() void {
    let long = 1
    mut slot = Slot(&long)
    {
        mut short = 2
        first(3, &mut slot, &short)
    }
}
```

```error
test.met:22:29: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            first(3, &mut slot, &short)
                                ^^^^^^
        }
    trace:
      test.met:22:29: borrowed here
                first(3, &mut slot, &short)
                                    ^^^^^^
      test.met:22:29: passed to `test.first` here
                first(3, &mut slot, &short)
                                    ^^^^^^
      test.met:5:9: stored into `again` here
                let again = r
                ^^^^^^^^^^^^^
      test.met:6:9: stored into `more` here
                let more = again
                ^^^^^^^^^^^^^^^^
      test.met:7:9: stored into `slot` here
                slot.r = more
                ^^^^^^^^^^^^^
      test.met:22:9: escapes here
                first(3, &mut slot, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**The trace of a read goes through a reference that was there before the read**

`p` refers to `a` only after the read. So the read got to `short` through `q`.

```metall
fun f(one &Int) &Int {
    mut short = 1
    mut x = &short
    mut y = one
    mut a = &mut x
    mut b = &mut y
    mut p = &mut b
    mut q = &mut a
    mut pp = &mut p
    pp = &mut q
    let r = pp.*.*.*
    p = &mut a
    r
}
```

```error
test.met:3:13: reference escaping its allocation scope (via block result)
        mut short = 1
        mut x = &short
                ^^^^^^
        mut y = one
    trace:
      test.met:3:13: borrowed here
            mut x = &short
                    ^^^^^^
      test.met:3:5: stored into `x` here
            mut x = &short
            ^^^^^^^^^^^^^^
      test.met:5:5: stored into `a` here
            mut a = &mut x
            ^^^^^^^^^^^^^^
      test.met:8:5: stored into `q` here
            mut q = &mut a
            ^^^^^^^^^^^^^^
      test.met:10:5: stored into `pp` here
            pp = &mut q
            ^^^^^^^^^^^
      test.met:11:5: stored into `r` here
            let r = pp.*.*.*
            ^^^^^^^^^^^^^^^^
      test.met:13:5: escapes here
            r
            ^
```

**A closure on the stack cannot be handed to its own function if it stores the one that it captures**

The compiler sees that `f` gets into `slot` before it knows that `f` can be the closure itself. The trace still finds the
way.

```metall
struct Slot { f fun(&mut &Int) void }

fun again(slot &mut Slot, f fun(&mut &Int) void, r &mut &Int) void {
    again(slot, fun[slot, f, r](q &mut &Int) void {
        slot.f = f
        f(r)
    }, r)
}
```

```error
test.met:4:5: the captures of a closure cannot outlive the frame they live on (via mutation of outer variable): box the closure with Arena.closure()
    fun again(slot &mut Slot, f fun(&mut &Int) void, r &mut &Int) void {
        again(slot, fun[slot, f, r](q &mut &Int) void {
        ^
            slot.f = f
            f(r)
        }, r)
            ^
    }
    test.met:4:5: a fun value is handed to `test.again` here and counts for every call in the recursion of `test.again`
            again(slot, fun[slot, f, r](q &mut &Int) void {
            ^
                slot.f = f
                f(r)
            }, r)
                ^
    trace:
      test.met:4:17: captured by a closure here
            again(slot, fun[slot, f, r](q &mut &Int) void {
                        ^
                slot.f = f
                f(r)
            }, r)
            ^
      test.met:4:17: passed to `test.again` here
            again(slot, fun[slot, f, r](q &mut &Int) void {
                        ^
                slot.f = f
                f(r)
            }, r)
            ^
      test.met:5:9: stored into `slot` here
                slot.f = f
                ^^^^^^^^^^
      test.met:4:5: escapes here
            again(slot, fun[slot, f, r](q &mut &Int) void {
            ^
                slot.f = f
                f(r)
            }, r)
                ^
```

**A field that a call finds behind two references cannot be stored in an outer variable if it refers to a local**

```metall
struct Inner {
    r &Int
    n Int
}

struct Outer {
    inner &mut Inner
}

fun field(o &mut Outer) &mut &Int {
    &mut o.inner.r
}

fun f(one &Int) void {
    mut keep = one
    {
        mut two = 2
        mut inner = Inner(&two, 1)
        mut outer = Outer(&mut inner)
        keep = field(&mut outer).*
    }
}
```

```error
test.met:18:27: reference escaping its allocation scope (via mutation of outer variable)
            mut two = 2
            mut inner = Inner(&two, 1)
                              ^^^^
            mut outer = Outer(&mut inner)
    trace:
      test.met:18:27: borrowed here
                mut inner = Inner(&two, 1)
                                  ^^^^
      test.met:18:9: stored into `inner` here
                mut inner = Inner(&two, 1)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:19:9: stored into `outer` here
                mut outer = Outer(&mut inner)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:20:22: passed to `test.field` here
                keep = field(&mut outer).*
                             ^^^^^^^^^^
      test.met:20:16: returned from `test.field` here
                keep = field(&mut outer).*
                       ^^^^^^^^^^^^^^^^^
      test.met:20:9: escapes here
                keep = field(&mut outer).*
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**A reference to a local cannot be stored further out by a function that casts a pointer to the struct it was in**

`save` reads `box.r` in front of the cast. The trace names the place where it stores the reference.

```metall
use std.ffi

struct Box {
    r &Int
}

fun save(to &mut &Int, box &mut Box) void {
    to.* = box.r
    _ = unsafe ffi.ref_ptr_mut(box).cast_ptr.<void>()
}

fun f(one &Int) void {
    mut keep = one
    {
        mut two = 2
        mut box = Box(&two)
        save(&mut keep, &mut box)
    }
}
```

```error
test.met:16:23: reference escaping its allocation scope (via mutation of outer variable)
            mut two = 2
            mut box = Box(&two)
                          ^^^^
            save(&mut keep, &mut box)
    trace:
      test.met:16:23: borrowed here
                mut box = Box(&two)
                              ^^^^
      test.met:16:9: stored into `box` here
                mut box = Box(&two)
                ^^^^^^^^^^^^^^^^^^^
      test.met:17:25: passed to `test.save` here
                save(&mut keep, &mut box)
                                ^^^^^^^^
      test.met:8:5: stored into `to` here
            to.* = box.r
            ^^^^^^^^^^^^
      test.met:17:9: escapes here
                save(&mut keep, &mut box)
                ^^^^^^^^^^^^^^^^^^^^^^^^^
```

**A reference to a local cannot be stored further out if the last call of a recursion casts a pointer to the struct it was in**

The first call of `save` stores the reference, and the second one casts.

```metall
use std.ffi

struct Box {
    r &Int
}

fun save(to &mut &Int, box &mut Box, n Int) void {
    if n > 0 {
        to.* = box.r
        save(to, box, n - 1)
        return void
    }
    _ = unsafe ffi.ref_ptr_mut(box).cast_ptr.<void>()
}

fun f(one &Int) void {
    mut keep = one
    {
        mut two = 2
        mut box = Box(&two)
        save(&mut keep, &mut box, 1)
    }
}
```

```error
test.met:20:23: reference escaping its allocation scope (via mutation of outer variable)
            mut two = 2
            mut box = Box(&two)
                          ^^^^
            save(&mut keep, &mut box, 1)
    trace:
      test.met:20:23: borrowed here
                mut box = Box(&two)
                              ^^^^
      test.met:20:9: stored into `box` here
                mut box = Box(&two)
                ^^^^^^^^^^^^^^^^^^^
      test.met:21:25: passed to `test.save` here
                save(&mut keep, &mut box, 1)
                                ^^^^^^^^
      test.met:9:9: stored into `to` here
                to.* = box.r
                ^^^^^^^^^^^^
      test.met:21:9: escapes here
                save(&mut keep, &mut box, 1)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**Memory of a sub-arena that a function makes in each call of itself cannot leave the block of the outermost arena**

`deep` calls itself with a new `@sub` each time. All of them end with the `@a` of `f`.

```metall
fun deep(@a Arena, n Int) &Int {
    let @sub = @a.arena()
    if n == 0 {
        return @sub.new(7)
    }
    deep(@sub, n - 1)
}

fun f(zero &Int) void {
    mut r = zero
    {
        let @a = Arena()
        r = deep(@a, 3)
    }
}
```

```error
test.met:13:9: reference escaping its allocation scope (via mutation of outer variable)
            let @a = Arena()
            r = deep(@a, 3)
            ^^^^^^^^^^^^^^^
        }
    trace:
      test.met:12:18: arena created here
                let @a = Arena()
                         ^^^^^^^
      test.met:12:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:13:18: passed to `test.deep` here
                r = deep(@a, 3)
                         ^^
      test.met:13:13: returned from `test.deep` here
                r = deep(@a, 3)
                    ^^^^^^^^^^^
      test.met:13:9: escapes here
                r = deep(@a, 3)
                ^^^^^^^^^^^^^^^
```

**Memory cannot leave a block if one of the two arenas that it can lie in dies there**

`make` takes one of two arenas, and the one behind `short` ends with the block.

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

struct Two {
    d1 &Door
    d2 &Door
}

fun make(two &Two, is_first Bool) &Int {
    let @a = if is_first { two.d1.room.@a } else { two.d2.room.@a }
    @a.new(1)
}

fun f() void {
    let @long = Arena()
    let long_room = Room(@long)
    let long = Door(&long_room)
    mut keep = &1
    {
        let @short = Arena()
        let short_room = Room(@short)
        let short = Door(&short_room)
        keep = make(&Two(&long, &short), false)
    }
}
```

```error
test.met:28:9: reference escaping its allocation scope (via mutation of outer variable)
            let short = Door(&short_room)
            keep = make(&Two(&long, &short), false)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:25:22: arena created here
                let @short = Arena()
                             ^^^^^^^
      test.met:25:9: stored into `@short` here
                let @short = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:26:9: stored into `short_room` here
                let short_room = Room(@short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:27:9: stored into `short` here
                let short = Door(&short_room)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:28:21: passed to `test.make` here
                keep = make(&Two(&long, &short), false)
                            ^^^^^^^^^^^^^^^^^^^
      test.met:28:16: returned from `test.make` here
                keep = make(&Two(&long, &short), false)
                       ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:28:9: escapes here
                keep = make(&Two(&long, &short), false)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**Memory cannot leave a block if the first of the two arenas that it can lie in dies there**

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

struct Two {
    d1 &Door
    d2 &Door
}

fun make(two &Two, is_first Bool) &Int {
    let @a = if is_first { two.d1.room.@a } else { two.d2.room.@a }
    @a.new(1)
}

fun f() void {
    let @long = Arena()
    let long_room = Room(@long)
    let long = Door(&long_room)
    mut keep = &1
    {
        let @short = Arena()
        let short_room = Room(@short)
        let short = Door(&short_room)
        keep = make(&Two(&short, &long), true)
    }
}
```

```error
test.met:28:9: reference escaping its allocation scope (via mutation of outer variable)
            let short = Door(&short_room)
            keep = make(&Two(&short, &long), true)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:25:22: arena created here
                let @short = Arena()
                             ^^^^^^^
      test.met:25:9: stored into `@short` here
                let @short = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:26:9: stored into `short_room` here
                let short_room = Room(@short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:27:9: stored into `short` here
                let short = Door(&short_room)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:28:21: passed to `test.make` here
                keep = make(&Two(&short, &long), true)
                            ^^^^^^^^^^^^^^^^^^^
      test.met:28:16: returned from `test.make` here
                keep = make(&Two(&short, &long), true)
                       ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:28:9: escapes here
                keep = make(&Two(&short, &long), true)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**A recursion that takes another arena each time cannot return memory if one of the arenas dies**

Each call of `make` turns the doors by one, so the memory can lie in all five arenas. Five doors are needed. With three
of them, the compiler sees all arenas in its first look at `make`, and it has nothing left to find out later.

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

struct Five {
    d1 &Door
    d2 &Door
    d3 &Door
    d4 &Door
    d5 &Door
}

fun make(five &Five, n Int) &Int {
    if n > 0 {
        let turned = Five(five.d2, five.d3, five.d4, five.d5, five.d1)
        return make(&turned, n - 1)
    }
    five.d1.room.@a.new(1)
}

fun f() void {
    let @long = Arena()
    let long_room = Room(@long)
    let long = Door(&long_room)
    mut keep = &1
    {
        let @short = Arena()
        let short_room = Room(@short)
        let short = Door(&short_room)
        keep = make(&Five(&long, &long, &long, &long, &short), 4)
    }
}
```

```error
test.met:34:9: reference escaping its allocation scope (via mutation of outer variable)
            let short = Door(&short_room)
            keep = make(&Five(&long, &long, &long, &long, &short), 4)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:31:22: arena created here
                let @short = Arena()
                             ^^^^^^^
      test.met:31:9: stored into `@short` here
                let @short = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:32:9: stored into `short_room` here
                let short_room = Room(@short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:33:9: stored into `short` here
                let short = Door(&short_room)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:34:21: passed to `test.make` here
                keep = make(&Five(&long, &long, &long, &long, &short), 4)
                            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:34:16: returned from `test.make` here
                keep = make(&Five(&long, &long, &long, &long, &short), 4)
                       ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:34:9: escapes here
                keep = make(&Five(&long, &long, &long, &long, &short), 4)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**Memory in an arena inside of another one cannot leave the block of the outermost arena**

`nest` returns a new arena that ends with `@a`. So everything in `@innermost` ends with the arena that `make` has chosen.

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

struct Two {
    d1 &Door
    d2 &Door
}

fun nest(@a Arena) Arena {
    let @sub = @a.arena()
    @sub
}

fun make(two &Two, is_first Bool) &Int {
    let @inner = nest(if is_first { two.d1.room.@a } else { two.d2.room.@a })
    let @innermost = nest(@inner)
    @innermost.new(1)
}

fun f() void {
    let @long = Arena()
    let long_room = Room(@long)
    let long = Door(&long_room)
    mut keep = &1
    {
        let @short = Arena()
        let short_room = Room(@short)
        let short = Door(&short_room)
        keep = make(&Two(&long, &short), false)
    }
}
```

```error
test.met:34:9: reference escaping its allocation scope (via mutation of outer variable)
            let short = Door(&short_room)
            keep = make(&Two(&long, &short), false)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:31:22: arena created here
                let @short = Arena()
                             ^^^^^^^
      test.met:31:9: stored into `@short` here
                let @short = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:32:9: stored into `short_room` here
                let short_room = Room(@short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:33:9: stored into `short` here
                let short = Door(&short_room)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:34:21: passed to `test.make` here
                keep = make(&Two(&long, &short), false)
                            ^^^^^^^^^^^^^^^^^^^
      test.met:34:16: returned from `test.make` here
                keep = make(&Two(&long, &short), false)
                       ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:34:9: escapes here
                keep = make(&Two(&long, &short), false)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**Memory in nested arenas cannot leave the block of the outermost arena if a recursion chooses that one**

Each call of `walk` turns the doors by one and puts one more arena into the one that it gets back. All of them end with
the arena that the last call has chosen. Five doors are needed, because the compiler finds out about them one after the
other.

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

struct Five {
    d1 &Door
    d2 &Door
    d3 &Door
    d4 &Door
    d5 &Door
}

fun nest(@a Arena) Arena {
    let @sub = @a.arena()
    @sub
}

fun walk(five &Five, n Int) Arena {
    if n > 0 {
        let turned = Five(five.d2, five.d3, five.d4, five.d5, five.d1)
        let @inner = walk(&turned, n - 1)
        return nest(@inner)
    }
    nest(five.d1.room.@a)
}

fun f() void {
    let @long = Arena()
    let long_room = Room(@long)
    let long = Door(&long_room)
    mut keep = &1
    {
        let @short = Arena()
        let short_room = Room(@short)
        let short = Door(&short_room)
        let @inner = walk(&Five(&long, &long, &long, &long, &short), 4)
        keep = @inner.new(1)
    }
}
```

```error
test.met:41:9: reference escaping its allocation scope (via mutation of outer variable)
            let @inner = walk(&Five(&long, &long, &long, &long, &short), 4)
            keep = @inner.new(1)
            ^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:37:22: arena created here
                let @short = Arena()
                             ^^^^^^^
      test.met:37:9: stored into `@short` here
                let @short = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:38:9: stored into `short_room` here
                let short_room = Room(@short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:39:9: stored into `short` here
                let short = Door(&short_room)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:40:27: passed to `test.walk` here
                let @inner = walk(&Five(&long, &long, &long, &long, &short), 4)
                                  ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:40:22: returned from `test.walk` here
                let @inner = walk(&Five(&long, &long, &long, &long, &short), 4)
                             ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:40:9: stored into `@inner` here
                let @inner = walk(&Five(&long, &long, &long, &long, &short), 4)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:41:9: escapes here
                keep = @inner.new(1)
                ^^^^^^^^^^^^^^^^^^^^
```

**A function that calls the function it is called by cannot store a reference to a local in the arena of its caller**

```metall
fun box(@a Arena, r &Int, n Int) &mut &Int {
    if n > 0 {
        walk(@a, n - 1, r)
    }
    @a.new(r)
}

fun walk(@a Arena, n Int, one &Int) void {
    mut keep = one
    {
        mut two = 2
        let first = box(@a, &two, n)
        let second = box(@a, one, n)
        keep = second.*
    }
}
```

```error
test.met:12:29: reference escaping its allocation scope (via mutation of outer variable)
            mut two = 2
            let first = box(@a, &two, n)
                                ^^^^
            let second = box(@a, one, n)
    trace:
      test.met:12:29: borrowed here
                let first = box(@a, &two, n)
                                    ^^^^
      test.met:12:29: passed to `test.box` here
                let first = box(@a, &two, n)
                                    ^^^^
      test.met:5:5: stored into an arena allocation here
            @a.new(r)
            ^^^^^^^^^
      test.met:12:21: escapes here
                let first = box(@a, &two, n)
                            ^^^^^^^^^^^^^^^^
```

**A function cannot return an arena of its own**

```metall
fun make() Arena {
    let @a = Arena()
    @a
}
```

```error
test.met:3:5: reference escaping its allocation scope (via block result)
        let @a = Arena()
        @a
        ^^
    }
    trace:
      test.met:2:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:2:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:3:5: escapes here
            @a
            ^^
```

**A function cannot return a struct that holds an arena of its own**

```metall
struct Memory {
    @a Arena
}

fun make() Memory {
    let @a = Arena()
    Memory(@a)
}
```

```error
test.met:7:5: reference escaping its allocation scope (via block result)
        let @a = Arena()
        Memory(@a)
        ^^^^^^^^^^
    }
    trace:
      test.met:6:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:6:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:7:5: escapes here
            Memory(@a)
            ^^^^^^^^^^
```

**A trace with more than eight steps leaves out the steps in the middle**

```metall
fun f() &Int {
    mut x = 1
    let a = &x
    let b = a
    let c = b
    let d = c
    let e = d
    let g = e
    let h = g
    h
}
```

```error
test.met:3:13: reference escaping its allocation scope (via block result)
        mut x = 1
        let a = &x
                ^^
        let b = a
    trace:
      test.met:3:13: borrowed here
            let a = &x
                    ^^
      test.met:3:5: stored into `a` here
            let a = &x
            ^^^^^^^^^^
      test.met:4:5: stored into `b` here
            let b = a
            ^^^^^^^^^
      test.met:5:5: stored into `c` here
            let c = b
            ^^^^^^^^^
      ... 2 more steps
      test.met:8:5: stored into `g` here
            let g = e
            ^^^^^^^^^
      test.met:9:5: stored into `h` here
            let h = g
            ^^^^^^^^^
      test.met:10:5: escapes here
            h
            ^
```

**A slice in a local arena cannot leave the function in a field of a struct in an `Option`**

`params` lies in `@local`, and that arena is gone when `leak` returns. The field `result` beside it could leave.

```metall
struct Want {
    params []&Int
    result &Int
}

fun find(place &Int, @a Arena) ?Want {
    Want(@a.slice.<&Int>(1, place), place)
}

fun leak(place &Int) []&Int {
    let @local = Arena()
    let wanted = try find(place, @local) else { return [] }
    wanted.params
}
```

```error
test.met:13:5: reference escaping its allocation scope (via block result)
        let wanted = try find(place, @local) else { return [] }
        wanted.params
        ^^^^^^^^^^^^^
    }
    trace:
      test.met:11:18: arena created here
            let @local = Arena()
                         ^^^^^^^
      test.met:11:5: stored into `@local` here
            let @local = Arena()
            ^^^^^^^^^^^^^^^^^^^^
      test.met:12:34: passed to `test.find` here
            let wanted = try find(place, @local) else { return [] }
                                         ^^^^^^
      test.met:12:22: returned from `test.find` here
            let wanted = try find(place, @local) else { return [] }
                             ^^^^^^^^^^^^^^^^^^^
      test.met:12:5: stored into `wanted` here
            let wanted = try find(place, @local) else { return [] }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:5: escapes here
            wanted.params
            ^^^^^^^^^^^^^
```

**A reference to the result of a call cannot go into a variable outside of the block**

```metall
fun two() Int {
    2
}

fun f() Int {
    let one = 1
    mut keep = &one
    {
        keep = &two()
    }
    keep.*
}
```

```error
test.met:9:16: reference escaping its allocation scope (via mutation of outer variable)
        {
            keep = &two()
                   ^^^^^^
        }
```

**The trace of an element that a `for` takes from an iterator marks the iterator and the name of the element**

The loop calls `next` on `again`, so the call has no place of its own.

```metall
struct Again {
    r &Int
}

pub fun Again.next(a &mut Again) ?&Int {
    a.r
}

fun f(one &Int) &Int {
    mut two = 2
    mut again = Again(&two)
    for r in again {
        return r
    }
    one
}
```

```error
test.met:11:23: reference escaping its allocation scope (via return)
        mut two = 2
        mut again = Again(&two)
                          ^^^^
        for r in again {
    trace:
      test.met:11:23: borrowed here
            mut again = Again(&two)
                              ^^^^
      test.met:11:5: stored into `again` here
            mut again = Again(&two)
            ^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:14: passed to `test.Again.next` here
            for r in again {
                     ^^^^^
      test.met:12:14: returned from `test.Again.next` here
            for r in again {
                     ^^^^^
      test.met:12:9: bound to `r` here
            for r in again {
                ^
      test.met:13:16: escapes here
                return r
                       ^
```

**The trace of an element that leaves a loop over a slice marks the name of the element**

The name `i` holds no reference, so it has no step.

```metall
fun f(one &Int) &Int {
    mut two = 2
    let numbers = [one, &two]
    for x, i in numbers[..] {
        if i == 1 { return x }
    }
    one
}
```

```error
test.met:3:25: reference escaping its allocation scope (via return)
        mut two = 2
        let numbers = [one, &two]
                            ^^^^
        for x, i in numbers[..] {
    trace:
      test.met:3:25: borrowed here
            let numbers = [one, &two]
                                ^^^^
      test.met:3:5: stored into `numbers` here
            let numbers = [one, &two]
            ^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:4:9: bound to `x` here
            for x, i in numbers[..] {
                ^
      test.met:5:28: escapes here
                if i == 1 { return x }
                                   ^
```

**A call in a loop is an error if it returns what a later statement of the loop has stored**

The second `get(&box)` returns `&two`.

```metall
struct Box {
    r &Int
}

fun get(box &Box) &Int {
    box.r
}

fun f(one &Int) &Int {
    mut two = 2
    mut keep = one
    mut box = Box(one)
    for _ in 0..2 {
        keep = get(&box)
        box.r = &two
    }
    keep
}
```

```error
test.met:15:17: reference escaping its allocation scope (via block result)
            keep = get(&box)
            box.r = &two
                    ^^^^
        }
    trace:
      test.met:15:17: borrowed here
                box.r = &two
                        ^^^^
      test.met:15:9: stored into `box` here
                box.r = &two
                ^^^^^^^^^^^^
      test.met:14:20: passed to `test.get` here
                keep = get(&box)
                           ^^^^
      test.met:14:16: returned from `test.get` here
                keep = get(&box)
                       ^^^^^^^^^
      test.met:14:9: stored into `keep` here
                keep = get(&box)
                ^^^^^^^^^^^^^^^^
      test.met:17:5: escapes here
            keep
            ^^^^
```

**A `grow` in a loop is an error if a later statement of the loop gives it a slice with a reference to a local**

The second `grow` copies `&two` into the arena of the caller.

```metall
fun f(one &Int, @a Arena) void {
    mut two = 2
    mut long = [one]
    mut short = [&two]
    mut from = long[..]
    for _ in 0..2 {
        let more = @a.grow(from, 2, one)
        from = short[..]
    }
}
```

```error
test.met:4:18: reference escaping its allocation scope (via arena allocation)
        mut long = [one]
        mut short = [&two]
                     ^^^^
        mut from = long[..]
    trace:
      test.met:4:18: borrowed here
            mut short = [&two]
                         ^^^^
      test.met:4:5: stored into `short` here
            mut short = [&two]
            ^^^^^^^^^^^^^^^^^^
      test.met:7:20: escapes here
                let more = @a.grow(from, 2, one)
                           ^^^^^^^^^^^^^^^^^^^^^
```

**A `new` in a loop is an error if a later statement of the loop gives it an arena that dies too early**

The second `new` allocates in `@short`.

```metall
struct Memory {
    @a Arena
}

fun f(@long Arena) &mut Int {
    let @short = Arena()
    mut memory = Memory(@long)
    mut keep = @long.new(1)
    for _ in 0..2 {
        keep = memory.@a.new(2)
        memory = Memory(@short)
    }
    keep
}
```

```error
test.met:13:5: reference escaping its allocation scope (via block result)
        }
        keep
        ^^^^
    }
    trace:
      test.met:6:18: arena created here
            let @short = Arena()
                         ^^^^^^^
      test.met:6:5: stored into `@short` here
            let @short = Arena()
            ^^^^^^^^^^^^^^^^^^^^
      test.met:11:9: stored into `memory` here
                memory = Memory(@short)
                ^^^^^^^^^^^^^^^^^^^^^^^
      test.met:10:9: stored into `keep` here
                keep = memory.@a.new(2)
                ^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:5: escapes here
            keep
            ^^^^
```

## A union that changes while a `match` reads it

**An assignment to the matched union in a loop of a guard is an error if a later `case` reads the payload**

```metall
union U = Int | Str

fun f(u &mut U) Int {
    match u {
        case Int if {
            for i in 0..1 {
                u.* = "x"
            }
            false
        }: 0
        case Int &i: i.*
        case Str: 1
    }
}
```

```error
test.met:7:17: cannot reassign a union in a guard of a by-reference match on it
                for i in 0..1 {
                    u.* = "x"
                    ^^^^^^^^^
                }
```

**An assignment to an enum is an error while a `case` has a reference to it as a part of the enum**

Behind the assignment, `q` would refer to a value that is no `AErr`.

```metall
enum AErr Err = a | b

enum BErr Err = c | d

fun f(e &mut Err) void {
    match e {
        case AErr &q: e.* = BErr.c
        else: {}
    }
}
```

```error
test.met:7:23: cannot reassign a union whose variant is borrowed by `q` in a by-reference match arm
        match e {
            case AErr &q: e.* = BErr.c
                          ^^^^^^^^^^^^
            else: {}
```

**A call is an error if a loop in the function writes the matched union through a reference that it gets later**

The second `to.* = U(false)` in `clear` writes `u`.

```metall
union U = Int | Bool

fun clear(first &mut U, second &mut U) void {
    mut to = first
    for _ in 0..2 {
        to.* = U(false)
        to = second
    }
}

fun f(other &mut U) Int {
    mut u = U(1)
    match &u {
        case Int &i:
            clear(other, &mut u)
            i.*
        case Bool: 0
    }
}
```

```error
test.met:15:13: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
            case Int &i:
                clear(other, &mut u)
                ^^^^^^^^^^^^^^^^^^^^
                i.*
```

## A union that can change

**A `case` with a copy of the payload can write the matched union**

`u = "x"` stands in front of the `case Str s`, but control never gets from one to the other.

```metall
union U = Int | Str

fun f() void {
    mut u = U(5)
    match u {
        case Int i:
            u = "x"
            let n = i
        case Str s: {}
    }
}
```

```error
```

**A guard can write the matched union if the `match` has a copy of it**

```metall
union U = Int | Str

fun f() Int {
    mut u = U(5)
    match u {
        case Int if {
            u = "x"
            false
        }: 0
        case Int i: i
        case Str: 1
    }
}
```

```error
```

**The body of a loop can write a union behind the `match` on it**

The next turn of the loop reads the variant again.

```metall
union U = Int | Str

fun f(u &mut U, c Bool) void {
    for {
        match u {
            case Int &i if c: {}
            case Int &i: {}
            case Str: {}
        }
        u.* = "x"
    }
}
```

```error
```

**A `case` with a reference into one field of a struct can write another field**

```metall
union U = Int | Str

struct T {
    a U
    b U
}

fun f(t &mut T) Int {
    match &t.a {
        case Int &i:
            t.b = "x"
            i.*
        case Str: 0
    }
}
```

```error
```

**A `case` can write its payload if the payload is a struct with another union in it**

`u` holds a `W` before and behind the assignment.

```metall
union In = Bool | Int

struct W {
    inner In
}

union U = W | Str

fun f(u &mut U) void {
    match u {
        case W &mut w: w.* = W(In(true))
        case Str: {}
    }
}
```

```error
```

**A `case` with a reference into a union can call a function that writes a new union**

`keep` and the union that `make` writes are in the same arena, but they are never the same union.

```metall
union U = Int | Str

fun make(@a Arena) &mut U {
    let u = @a.new(U(5))
    u.* = "x"
    u
}

fun f(@a Arena) void {
    mut keep = make(@a)
    for {
        match keep {
            case Int &i:
                keep = make(@a)
                let n = i.*
            case Str: {}
        }
    }
}
```

```error
```

**A guard can write an enum if a later `case` looks at the enum in the union again**

`other` can refer to the `Err` in `r`. The `case AErr &q` compares that `Err` behind the guard.

```metall
enum AErr Err = a | b

union R = Int | Err

fun f(r &mut R, other &mut Err) void {
    match r {
        case AErr if {
            other.* = AErr.b
            false
        }: {}
        case AErr &q: {}
        else: {}
    }
}
```

```error
```

## A reference that lives long enough

**A function can return a reference to a known `let`**

The compiler knows the value of `x`, so `x` lives as long as the program.

```metall
fun f() &Int {
    let x = 1
    &x
}
```

```error
```

**A reference in one variant of a union says nothing about the other variant**

`u` can only hold a `Far` if somebody has stored one. The reference to `z` is in a `Near`, so `out` never gets it.

```metall
struct Near {
    r &Int
}

struct Far {
    r &Int
}

union Either = Near | Far

fun f(one &Int) void {
    mut out = one
    {
        mut z = 5
        let u = Either(Near(&z))
        match u {
            case Near: {}
            case Far far: out = far.r
        }
    }
}
```

```error
```

**A call that takes a reference out of one variant can get a union with another variant**

`keep` stores only the reference of a `Far`. The union in the call is a `Near`, so `out` never refers to `two`.

```metall
struct Near {
    r &Int
}

struct Far {
    r &Int
}

union Either = Near | Far

fun keep(out &mut &Int, e Either) void {
    match e {
        case Near: {}
        case Far f: out.* = f.r
    }
}

fun f(one &Int) void {
    mut out = one
    {
        mut two = 2
        keep(&mut out, Near(&two))
    }
}
```

```error
```

**A function that calls itself for each element can get a slice of a local array**

`write` stores the `n` of a `Leaf` and nothing of a `Many`. So `last` never refers to `elems`, which dies with `f`.

```metall
struct Leaf {
    n &Int
}

struct Many {
    elems []Value
}

union Value = Leaf | Many

fun write(last &mut &Int, v Value) void {
    match v {
        case Leaf l: last.* = l.n
        case Many m:
            for x in m.elems {
                write(last, x)
            }
    }
}

fun f(last &mut &Int, n &Int) void {
    let elems = [Value(Leaf(n))]
    write(last, Many(elems[..]))
}
```

```error
```

**Memory of a sub-arena that a function makes in each call of itself can be read as long as the outermost arena lives**

```metall
fun deep(@a Arena, n Int) &Int {
    let @sub = @a.arena()
    if n == 0 {
        return @sub.new(7)
    }
    deep(@sub, n - 1)
}

fun f() void {
    let @a = Arena()
    let r = deep(@a, 3)
}
```

```error
```

**Memory can leave a block if both arenas that it can lie in outlive the block**

The first call of `make` gets only the long arena. The second one also gets the short one, but nothing keeps its result.

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

struct Two {
    d1 &Door
    d2 &Door
}

fun make(two &Two, is_first Bool) &Int {
    let @a = if is_first { two.d1.room.@a } else { two.d2.room.@a }
    @a.new(1)
}

fun f() void {
    let @long = Arena()
    let long_room = Room(@long)
    let long = Door(&long_room)
    mut keep = &1
    {
        let @short = Arena()
        let short_room = Room(@short)
        let short = Door(&short_room)
        keep = make(&Two(&long, &long), false)
        _ = make(&Two(&short, &long), true)
    }
}
```

```error
```

**Memory can leave a block if other memory of the same function lies in the arena that dies there**

`make` allocates once in each arena, and only the number in the arena behind `short` ends with the block.

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

struct Two {
    d1 &Door
    d2 &Door
}

struct Numbers {
    first &Int
    second &Int
}

fun make(@a Arena) &Int {
    @a.new(1)
}

fun both(two &Two) Numbers {
    Numbers(make(two.d1.room.@a), make(two.d2.room.@a))
}

fun first(two &Two) &Int {
    both(two).first
}

fun f() void {
    let @long = Arena()
    let long_room = Room(@long)
    let long = Door(&long_room)
    mut keep = &1
    {
        let @short = Arena()
        let short_room = Room(@short)
        let short = Door(&short_room)
        keep = first(&Two(&long, &short))
    }
}
```

```error
```

**A recursion that takes another arena each time can return memory if all of the arenas live on**

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

struct Five {
    d1 &Door
    d2 &Door
    d3 &Door
    d4 &Door
    d5 &Door
}

fun make(five &Five, n Int) &Int {
    if n > 0 {
        let turned = Five(five.d2, five.d3, five.d4, five.d5, five.d1)
        return make(&turned, n - 1)
    }
    five.d1.room.@a.new(1)
}

fun f() void {
    let @long = Arena()
    let long_room = Room(@long)
    let long = Door(&long_room)
    mut keep = &1
    {
        let @short = Arena()
        let short_room = Room(@short)
        let short = Door(&short_room)
        keep = make(&Five(&long, &long, &long, &long, &long), 4)
        _ = make(&Five(&short, &long, &long, &long, &long), 0)
    }
}
```

```error
```

**A function that calls the function it is called by can store a reference to a local in one allocation and read another**

`first` and `second` are in the same arena, and only `first` refers to `two`.

```metall
fun box(@a Arena, r &Int, n Int) &mut &Int {
    if n > 0 {
        walk(n - 1, r)
    }
    @a.new(r)
}

fun walk(n Int, one &Int) void {
    mut keep = one
    {
        mut two = 2
        let @a = Arena()
        let first = box(@a, &two, n)
        let second = box(@a, one, n)
        keep = second.*
    }
}
```

```error
```

**A function can return its arena parameter**

```metall
fun same(@a Arena) Arena {
    @a
}
```

```error
```

**A function can return a sub-arena of its parameter**

```metall
fun sub(@a Arena) Arena {
    let @b = @a.arena()
    @b
}
```

```error
```

**A reference to a local can go into memory of an outer arena if nothing leads to that memory after the call**

`first` drops `cell`, so nobody can read the reference to `n` after `n` is gone.

```metall
fun first(@a Arena, r &Int) Int {
    let cell = @a.new(r)
    cell.*.*
}

fun f(@a Arena) void {
    mut n = 5
    let m = first(@a, &n)
}
```

```error
```

**A reference to a local cannot go into memory of an outer arena if foreign code gets a pointer to that memory**

`keep` can remember the pointer to `cell` and read the reference to `n` after `n` is gone.

```metall module
use std.ffi

extern fun keep(p ffi.Ptr<&Int>) void

fun first(@a Arena, r &Int) void {
    let cell = @a.new(r)
    unsafe keep(ffi.ref_ptr(cell))
}

fun f(@a Arena) void {
    mut n = 5
    first(@a, &n)
}
```

```error
test.met:12:15: reference escaping its allocation scope (via mutation of outer variable)
        mut n = 5
        first(@a, &n)
                  ^^
    }
    trace:
      test.met:12:15: borrowed here
            first(@a, &n)
                      ^^
      test.met:12:15: passed to `test.first` here
            first(@a, &n)
                      ^^
      test.met:6:16: stored into an arena allocation here
            let cell = @a.new(r)
                       ^^^^^^^^^
      test.met:12:5: escapes here
            first(@a, &n)
            ^^^^^^^^^^^^^
```

**A reference to a local cannot go into memory of an outer arena if foreign code finds that memory through a struct**

`keep` gets a pointer to `request`, and `request` points at the new memory.

```metall module
use std.ffi

struct Request {
    cell &&Int
}

extern fun keep(p ffi.Ptr<Request>) void

fun first(@a Arena, r &Int) void {
    let request = Request(@a.new(r))
    unsafe keep(ffi.ref_ptr(&request))
}

fun f(@a Arena) void {
    mut n = 5
    first(@a, &n)
}
```

```error
test.met:16:15: reference escaping its allocation scope (via mutation of outer variable)
        mut n = 5
        first(@a, &n)
                  ^^
    }
    trace:
      test.met:16:15: borrowed here
            first(@a, &n)
                      ^^
      test.met:16:15: passed to `test.first` here
            first(@a, &n)
                      ^^
      test.met:10:27: stored into an arena allocation here
            let request = Request(@a.new(r))
                                  ^^^^^^^^^
      test.met:16:5: escapes here
            first(@a, &n)
            ^^^^^^^^^^^^^
```

**A reference to a local cannot go into memory of an outer arena if foreign memory gets a pointer to that memory**

Foreign code still has the memory behind `place` after `f` returns, and it can read the reference to `n` through that.

```metall module
use std.ffi

extern fun find() ffi.PtrMut<&&Int>

fun first(@a Arena, r &Int) void {
    let place = unsafe find()
    unsafe place.write(@a.new(r))
}

fun f(@a Arena) void {
    mut n = 5
    first(@a, &n)
}
```

```error
test.met:12:15: reference escaping its allocation scope (via mutation of outer variable)
        mut n = 5
        first(@a, &n)
                  ^^
    }
    trace:
      test.met:12:15: borrowed here
            first(@a, &n)
                      ^^
      test.met:12:15: passed to `test.first` here
            first(@a, &n)
                      ^^
      test.met:7:24: stored into an arena allocation here
            unsafe place.write(@a.new(r))
                               ^^^^^^^^^
      test.met:12:5: escapes here
            first(@a, &n)
            ^^^^^^^^^^^^^
```

**A reference to a local cannot go into memory of an outer arena if a foreign function value gets a pointer to that memory**

`keep` comes from foreign memory, so nobody knows what it does with the pointer.

```metall module
use std.ffi

extern fun find() ffi.Ptr<fun(&&Int) void>

fun first(@a Arena, keep fun(&&Int) void, r &Int) void {
    keep(@a.new(r))
}

fun f(@a Arena) void {
    mut n = 5
    let keep = unsafe (unsafe find()).read()
    first(@a, keep, &n)
}
```

```error
test.met:12:21: reference escaping its allocation scope (via mutation of outer variable)
        let keep = unsafe (unsafe find()).read()
        first(@a, keep, &n)
                        ^^
    }
    trace:
      test.met:12:21: borrowed here
            first(@a, keep, &n)
                            ^^
      test.met:12:21: passed to `test.first` here
            first(@a, keep, &n)
                            ^^
      test.met:6:10: stored into an arena allocation here
            keep(@a.new(r))
                 ^^^^^^^^^
      test.met:12:5: escapes here
            first(@a, keep, &n)
            ^^^^^^^^^^^^^^^^^^^
```

**A reference to a local cannot go into memory of an outer arena if the program gets the address of that memory as a number**

`first` returns the address, and the program can make a pointer of it after `f` has returned.

```metall module
use std.ffi

fun first(@a Arena, r &Int) U64 {
    ffi.ref_ptr(@a.new(r)).as_u64()
}

fun f(@a Arena) U64 {
    mut n = 5
    first(@a, &n)
}
```

```error
test.met:9:15: reference escaping its allocation scope (via mutation of outer variable)
        mut n = 5
        first(@a, &n)
                  ^^
    }
    trace:
      test.met:9:15: borrowed here
            first(@a, &n)
                      ^^
      test.met:9:15: passed to `test.first` here
            first(@a, &n)
                      ^^
      test.met:4:17: stored into an arena allocation here
            ffi.ref_ptr(@a.new(r)).as_u64()
                        ^^^^^^^^^
      test.met:9:5: escapes here
            first(@a, &n)
            ^^^^^^^^^^^^^
```

**A pointer to a local that foreign code returns can leave the function**

Nobody knows what the pointer from `find` points at. The `unsafe` at the call promises that it lives long enough.

```metall module
use std.ffi

extern fun find(p ffi.Ptr<Int>) ffi.Ptr<Int>

fun f() ffi.Ptr<Int> {
    mut n = 5
    unsafe find(ffi.ref_ptr(&n))
}
```

```error
```

**A generic function can store a reference to a local through what the function of a constraint returns**

The signature of `slot` does not say that the result points into `own`. A type decides that, and nobody calls
`read_back` with one.

```metall
shape HasSlot {
    fun HasSlot.slot(h &mut HasSlot) &mut &Int
}

fun read_back<T HasSlot>(cell T) Int {
    mut own = cell
    mut n = 5
    own.slot().* = &n
    own.slot().*.*
}
```

```error
```

**A loop can go through the nodes of a tree by all of their references**

```metall
struct Node {
    a &Node
    b &Node
    c &Node
    d &Node
}

fun f(root &Node) void {
    mut n = root
    for {
        n = n.a
        n = n.b
        n = n.c
        n = n.d
    }
}
```

```error
```

**A field of a struct in an `Option` can leave the function if only another field lies in a local arena**

`find` puts the slice `params` into the arena that it gets. `result` is the reference of the caller. `check` returns
only `result`, so nothing of the local arena leaves.

```metall
struct Want {
    params []&Int
    result &Int
}

fun find(place &Int, @a Arena) ?Want {
    Want(@a.slice.<&Int>(1, place), place)
}

fun check(place &Int) &Int {
    let @local = Arena()
    let wanted = try find(place, @local) else { return place }
    wanted.result
}
```

```error
```

## A move of a value that something still points at

**An assignment that reads the old value of a reference is an error behind the move**

`r = r.other.*` gives `r` a new value, but it reads `n` through the old one first.

```metall
nocopy struct Node {
    fd Int
}

struct Link {
    node &Node
    other &Link
}

fun close(n Node) void {}

fun f(other &Link) void {
    let n = Node(1)
    mut r = Link(&n, other)
    close(n)
    r = r.other.*
}
```

```error
test.met:15:11: `n` cannot be moved: `r` may point at it and is used afterwards
        mut r = Link(&n, other)
        close(n)
              ^
        r = r.other.*
    test.met:16:9: used here
            r = r.other.*
                ^
    trace:
      test.met:14:18: borrowed here
            mut r = Link(&n, other)
                         ^^
      test.met:14:5: stored into `r` here
            mut r = Link(&n, other)
            ^^^^^^^^^^^^^^^^^^^^^^^
```

**A `+=` to a field is an error if the value behind it moves the struct**

```metall
nocopy struct Conn {
    fd Int
}

fun take(c Conn) Int {
    c.fd
}

fun f() void {
    mut h = Conn(1)
    h.fd += take(h)
}
```

```error
test.met:11:18: `h` cannot be moved: an earlier part of the same expression may point at it
        mut h = Conn(1)
        h.fd += take(h)
                     ^
    }
    test.met:11:5: held here
            h.fd += take(h)
            ^^^^^^^^^^^^^^^
```

**A `case` with a guard that takes the payload is an error if a reference to the union is used behind the `match`**

```metall
nocopy struct Conn {
    fd Int
}

fun close(c Conn) void {}

fun show(o &Option<Conn>) void {}

fun f(o Option<Conn>) void {
    let r = &o
    match o {
        case Conn c if c.fd > 0: close(c)
        else: {}
    }
    show(r)
}
```

```error
test.met:11:11: `o` cannot be moved: `r` may point at it and is used afterwards
        let r = &o
        match o {
              ^
            case Conn c if c.fd > 0: close(c)
    test.met:15:10: used here
            show(r)
                 ^
    trace:
      test.met:10:13: borrowed here
            let r = &o
                    ^^
      test.met:10:5: stored into `r` here
            let r = &o
            ^^^^^^^^^^
```

**A reference that is wrapped into a union is an error as an argument in front of the value that it points at**

```metall
nocopy struct Conn {
    fd Int
}

union Ref = &Conn | Int

fun both(r Ref, c Conn) void {}

fun f(c Conn) void {
    both(&c, c)
}
```

```error
test.met:10:14: `c` cannot be moved: an earlier part of the same expression may point at it
    fun f(c Conn) void {
        both(&c, c)
                 ^
    }
    test.met:10:10: held here
            both(&c, c)
                 ^^
```

**A value cannot move while a pointer to it is used, also if a value holds the function that made the pointer**

```metall
use std.ffi

nocopy struct Conn {
    fd Int
}

fun close(c Conn) void {}

fun f(c Conn) Int {
    let point = ffi.ref_ptr.<Conn>
    let p = point(&c)
    close(c)
    (unsafe p.cast()).fd
}
```

```error
test.met:12:11: `c` cannot be moved: `p` may point at it and is used afterwards
        let p = point(&c)
        close(c)
              ^
        (unsafe p.cast()).fd
    test.met:13:13: used here
            (unsafe p.cast()).fd
                    ^
    trace:
      test.met:11:19: borrowed here
            let p = point(&c)
                          ^^
      test.met:11:19: passed to `std.ffi.ref_ptr<Conn>` here
            let p = point(&c)
                          ^^
      test.met:11:13: returned from `std.ffi.ref_ptr<Conn>` here
            let p = point(&c)
                    ^^^^^^^^^
      test.met:11:5: stored into `p` here
            let p = point(&c)
            ^^^^^^^^^^^^^^^^^
```

## A move although something points at the value

**A reference can be an argument in front of the move if the name has a new value before the call**

`both` gets a reference to `Conn(2)`.

```metall
nocopy struct Conn {
    fd Int
}

fun both(r &Conn, n Int) void {}

fun f() void {
    mut c = Conn(1)
    let r = &c
    both(r, {
        let d = c
        c = Conn(2)
        3
    })
}
```

```error
```

**A reference to one field can be an argument in front of another field that moves, also through a second name**

```metall
nocopy struct Conn {
    fd Int
}

struct Pair {
    left Conn
    right Conn
}

fun both(r &Conn, c Conn) void {}

fun f(pair Pair) void {
    let r = &pair
    both(&r.right, pair.left)
}
```

```error
```

**A `case` behind the move can take a reference out of a union that has a new value**

`r` gets its value from `o` behind `o = other`, so it is a reference to `other`.

```metall
nocopy struct Conn {
    fd Int
}

fun close(c Conn) void {}

fun f(other &Conn) Int {
    let c = Conn(1)
    mut o = Option<&Conn>(&c)
    close(c)
    o = other
    match o {
        case &Conn r: r.fd
        else: 0
    }
}
```

```error
```

**A field that moved can get a new value although another field of the struct points at it**

`n.conn = Conn(2)` is no use of `n.me`. Behind it, `n.me` points at a `Conn` again.

```metall
nocopy struct Conn {
    fd Int
}

struct Node {
    conn Conn
    me &Conn
}

fun close(c Conn) void {}

fun f(other &Conn) Int {
    mut n = Node(Conn(1), other)
    n.me = &n.conn
    close(n.conn)
    n.conn = Conn(2)
    n.me.fd
}
```

```error
```

## A function that is a value

**A function that calls its parameter is judged for each function that it gets**

`call` returns a reference to `n` if it gets `same`. The second call hands it `always_one`, and that returns a
reference to `one`.

```metall module
let one = 1

fun same(r &Int) &Int {
    r
}

fun always_one(r &Int) &Int {
    &one
}

fun call(get fun(&Int) &Int, r &Int) &Int {
    get(r)
}

fun f() &Int {
    mut n = 5
    let m = call(same, &n).*
    call(always_one, &n)
}
```

```error
```

**A function that calls its parameter is an error if it gets a function that stands further down and returns a local**

If `call` gets `same`, it returns a reference to its own `short`.

```metall
fun f() Int {
    call(same).*
}

fun call(get fun(&Int) &Int) &Int {
    mut short = 5
    get(&short)
}

fun same(r &Int) &Int {
    r
}
```

```error
test.met:7:9: reference escaping its allocation scope (via block result)
        mut short = 5
        get(&short)
            ^^^^^^
    }
    test.met:2:5: `test.same` is handed to `test.call` here
            call(same).*
            ^^^^^^^^^^
```

**A function that calls itself and hands its parameter on is an error if the function it gets returns a local**

The last `down` returns what `same` returns, and that is a reference to its own `n`.

```metall
fun same(r &Int) &Int {
    r
}

fun down(n Int, get fun(&Int) &Int) &Int {
    if n > 0 {
        return down(n - 1, get)
    }
    get(&n)
}

fun f() Int {
    down(3, same).*
}
```

```error
test.met:9:9: reference escaping its allocation scope (via block result)
        }
        get(&n)
            ^^
    }
    test.met:13:5: `test.same` is handed to `test.down` here
            down(3, same).*
            ^^^^^^^^^^^^^
```

**A function that calls itself and hands its parameter on can return a reference that its caller has**

`m` is a local of `f`, so it is still there when `down` returns.

```metall
fun same(r &Int) &Int {
    r
}

fun down(n Int, get fun(&Int) &Int, r &Int) &Int {
    if n > 0 {
        return down(n - 1, get, r)
    }
    get(r)
}

fun f() Int {
    mut m = 4
    down(3, same, &m).*
}
```

```error
```

**A function that is handed over inside a recursion counts for all calls in it**

The program is right, and it is refused all the same. `walk` calls itself with `other`, and `other` never returns `r`. But
`f` has handed `same` to `walk`, so the call inside of `walk` is judged as if it could run `same` too.

```metall module
let one = 1

fun same(r &Int) &Int {
    r
}

fun other(r &Int) &Int {
    &one
}

fun walk(n Int, get fun(&Int) &Int, r &Int) &Int {
    if n > 0 {
        mut short = 2
        return walk(n - 1, other, &short)
    }
    get(r)
}

fun f(far &Int) &Int {
    walk(3, same, far)
}
```

```error
test.met:14:35: reference escaping its allocation scope (via return)
            mut short = 2
            return walk(n - 1, other, &short)
                                      ^^^^^^
        }
    test.met:20:5: `test.same` is handed to `test.walk` here
            walk(3, same, far)
            ^^^^^^^^^^^^^^^^^^
    trace:
      test.met:14:35: borrowed here
                return walk(n - 1, other, &short)
                                          ^^^^^^
      test.met:14:35: passed to `test.walk` here
                return walk(n - 1, other, &short)
                                          ^^^^^^
      test.met:20:5: `test.same` is handed to `test.walk` here and counts for every call in the recursion of `test.walk`
            walk(3, same, far)
            ^^^^^^^^^^^^^^^^^^
      test.met:14:16: returned from `test.walk` here
                return walk(n - 1, other, &short)
                       ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:16: escapes here
                return walk(n - 1, other, &short)
                       ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**Two functions that call each other share the functions that are handed to them**

This program is right too, and it is refused all the same. Only `other` can get `&short`, and it never returns that. But
`same` has come into the recursion of `even` and `odd`, so it counts for the call in `odd`.

```metall module
let one = 1

fun same(r &Int) &Int {
    r
}

fun other(r &Int) &Int {
    &one
}

fun even(n Int, get fun(&Int) &Int, r &Int) &Int {
    if n == 0 {
        return get(r)
    }
    odd(n - 1, get, r)
}

fun odd(n Int, get fun(&Int) &Int, r &Int) &Int {
    if n == 1 {
        return get(r)
    }
    mut short = 2
    even(n - 1, other, &short)
}

fun f(far &Int) &Int {
    even(4, same, far)
}
```

```error
test.met:23:24: reference escaping its allocation scope (via block result)
        mut short = 2
        even(n - 1, other, &short)
                           ^^^^^^
    }
    test.met:27:5: `test.same` is handed to `test.even` here
            even(4, same, far)
            ^^^^^^^^^^^^^^^^^^
    test.met:15:5: `test.other` and `test.same` are handed to `test.odd` here
            odd(n - 1, get, r)
            ^^^^^^^^^^^^^^^^^^
    trace:
      test.met:23:24: borrowed here
            even(n - 1, other, &short)
                               ^^^^^^
      test.met:23:24: passed to `test.even` here
            even(n - 1, other, &short)
                               ^^^^^^
      test.met:27:5: `test.same` is handed to `test.even` here and counts for every call in the recursion of `test.even` and `test.odd`
            even(4, same, far)
            ^^^^^^^^^^^^^^^^^^
      test.met:23:5: returned from `test.even` here
            even(n - 1, other, &short)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:23:5: escapes here
            even(n - 1, other, &short)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**A call from outside of a recursion is judged only for the function that it hands over**

Both calls in `f` come from outside of the recursion of `down`. Only the second one gets `&short`, and `other` never
returns that.

```metall module
let one = 1

fun same(r &Int) &Int {
    r
}

fun other(r &Int) &Int {
    &one
}

fun down(n Int, get fun(&Int) &Int, r &Int) &Int {
    if n > 0 {
        return down(n - 1, get, r)
    }
    get(r)
}

fun f(far &Int) &Int {
    mut short = 2
    DebugIntern.print_int(down(3, same, far).*)
    down(3, other, &short)
}
```

```error
```

**A function that calls itself is an error if it hands itself a function that returns a local**

Nobody else calls `walk`. The note shows the call inside of `walk`, because it is the one that hands `same` over.

```metall
fun same(r &Int) &Int {
    r
}

fun walk(n Int, get fun(&Int) &Int) &Int {
    mut short = 2
    if n > 0 {
        return walk(n - 1, same)
    }
    get(&short)
}
```

```error
test.met:10:9: reference escaping its allocation scope (via block result)
        }
        get(&short)
            ^^^^^^
    }
    test.met:8:16: `test.same` is handed to `test.walk` here and counts for every call in the recursion of `test.walk`
                return walk(n - 1, same)
                       ^^^^^^^^^^^^^^^^^
```

**All memory that one function allocates for a recursion counts as one**

The program is right, and it is refused all the same. `walk` gets two boxes from the inner call, and only the second one
refers to `two`. But `make` allocates both, and inside of a recursion the compiler does not tell them apart. It would need
a storage for each call in the recursion, and that takes too long in a large program.

```metall
struct Box {
    r &Int
}

struct Two {
    a &Box
    b &Box
}

fun make(r &Int, @a Arena) &Box {
    @a.new(Box(r))
}

fun walk(n Int, long &Int, short &Int, out &mut &Int, @a Arena) Two {
    if n > 0 {
        out.* = walk(n - 1, long, short, out, @a).a.r
    }
    Two(make(long, @a), make(short, @a))
}

fun f(long &Int, out &mut &Int) void {
    let @a = Arena()
    mut two = 2
    _ = walk(1, long, &two, out, @a)
}
```

```error
test.met:24:23: reference escaping its allocation scope (via mutation of outer variable)
        mut two = 2
        _ = walk(1, long, &two, out, @a)
                          ^^^^
    }
    test.met:11:5: all memory that `test.make` allocates here counts as one for every call in the recursion of `test.walk`
            @a.new(Box(r))
            ^^^^^^^^^^^^^^
    trace:
      test.met:24:23: borrowed here
            _ = walk(1, long, &two, out, @a)
                              ^^^^
      test.met:24:23: passed to `test.walk` here
            _ = walk(1, long, &two, out, @a)
                              ^^^^
      test.met:16:35: passed to `test.walk` here
                out.* = walk(n - 1, long, short, out, @a).a.r
                                          ^^^^^
      test.met:18:30: passed to `test.make` here
            Two(make(long, @a), make(short, @a))
                                     ^^^^^
      test.met:11:5: stored into an arena allocation here
            @a.new(Box(r))
            ^^^^^^^^^^^^^^
      test.met:16:17: returned from `test.walk` here
                out.* = walk(n - 1, long, short, out, @a).a.r
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:9: stored into `out` here
                out.* = walk(n - 1, long, short, out, @a).a.r
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:24:9: escapes here
            _ = walk(1, long, &two, out, @a)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**A recursion can keep two references apart if two statements allocate the boxes**

This is the program above, but `walk` allocates both boxes itself. Only the second statement puts `two` into a box, and
`.a` never leads there.

```metall
struct Box {
    r &Int
}

struct Two {
    a &Box
    b &Box
}

fun walk(n Int, long &Int, short &Int, out &mut &Int, @a Arena) Two {
    if n > 0 {
        out.* = walk(n - 1, long, short, out, @a).a.r
    }
    Two(@a.new(Box(long)), @a.new(Box(short)))
}

fun f(long &Int, out &mut &Int) void {
    let @a = Arena()
    mut two = 2
    _ = walk(1, long, &two, out, @a)
}
```

```error
```

**A recursion cannot store a reference to a local through a box that it has allocated**

`.b.r` refers to `two`, and `out` is still there when `two` is gone.

```metall
struct Box {
    r &Int
}

struct Two {
    a &Box
    b &Box
}

fun make(r &Int, @a Arena) &Box {
    @a.new(Box(r))
}

fun walk(n Int, long &Int, short &Int, out &mut &Int, @a Arena) Two {
    if n > 0 {
        out.* = walk(n - 1, long, short, out, @a).b.r
    }
    Two(make(long, @a), make(short, @a))
}

fun f(long &Int, out &mut &Int) void {
    let @a = Arena()
    mut two = 2
    _ = walk(1, long, &two, out, @a)
}
```

```error
test.met:24:23: reference escaping its allocation scope (via mutation of outer variable)
        mut two = 2
        _ = walk(1, long, &two, out, @a)
                          ^^^^
    }
    test.met:11:5: all memory that `test.make` allocates here counts as one for every call in the recursion of `test.walk`
            @a.new(Box(r))
            ^^^^^^^^^^^^^^
    trace:
      test.met:24:23: borrowed here
            _ = walk(1, long, &two, out, @a)
                              ^^^^
      test.met:24:23: passed to `test.walk` here
            _ = walk(1, long, &two, out, @a)
                              ^^^^
      test.met:16:35: passed to `test.walk` here
                out.* = walk(n - 1, long, short, out, @a).b.r
                                          ^^^^^
      test.met:18:30: passed to `test.make` here
            Two(make(long, @a), make(short, @a))
                                     ^^^^^
      test.met:11:5: stored into an arena allocation here
            @a.new(Box(r))
            ^^^^^^^^^^^^^^
      test.met:16:17: returned from `test.walk` here
                out.* = walk(n - 1, long, short, out, @a).b.r
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:9: stored into `out` here
                out.* = walk(n - 1, long, short, out, @a).b.r
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:24:9: escapes here
            _ = walk(1, long, &two, out, @a)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**All memory that one function allocates counts as one for two functions that call each other**

This program is right too, and it is refused all the same. `first` returns the reference in the first box, and that is
`long`. But `both` and `first` call each other, so the two boxes of `make` are not told apart.

```metall
struct Box {
    r &Int
}

struct Two {
    a &Box
    b &Box
}

fun make(r &Int, @a Arena) &Box {
    @a.new(Box(r))
}

fun both(n Int, long &Int, short &Int, @a Arena) Two {
    if n > 0 {
        _ = first(n - 1, long, short, @a)
    }
    Two(make(long, @a), make(short, @a))
}

fun first(n Int, long &Int, short &Int, @a Arena) &Int {
    both(n, long, short, @a).a.r
}

fun f(long &Int) &Int {
    let @a = Arena()
    mut two = 2
    first(1, long, &two, @a)
}
```

```error
test.met:28:20: reference escaping its allocation scope (via block result)
        mut two = 2
        first(1, long, &two, @a)
                       ^^^^
    }
    test.met:11:5: all memory that `test.make` allocates here counts as one for every call in the recursion of `test.both` and `test.first`
            @a.new(Box(r))
            ^^^^^^^^^^^^^^
```

**A function that calls itself does not mix the memory that it allocates with that of its inner calls**

The inner call of `box` makes a box that refers to `two`. The box that the outer call returns is another one, and it
refers to `long`.

```metall
struct Box {
    r &Int
}

fun make(r &Int, @a Arena) &Box {
    @a.new(Box(r))
}

fun box(n Int, long &Int, short &Int, @a Arena) &Box {
    if n > 0 {
        _ = box(n - 1, short, short, @a)
    }
    make(long, @a)
}

fun f(long &Int) &Int {
    let @a = Arena()
    mut two = 2
    box(1, long, &two, @a).r
}
```

```error
```

**A function that calls itself cannot return the box of an inner call that refers to a local**

Here `box` returns the box of its inner call, and that one refers to `two`.

```metall
struct Box {
    r &Int
}

fun make(r &Int, @a Arena) &Box {
    @a.new(Box(r))
}

fun box(n Int, long &Int, short &Int, @a Arena) &Box {
    if n > 0 {
        return box(n - 1, short, short, @a)
    }
    make(long, @a)
}

fun f(long &Int) &Int {
    let @a = Arena()
    mut two = 2
    box(1, long, &two, @a).r
}
```

```error
test.met:19:18: reference escaping its allocation scope (via block result)
        mut two = 2
        box(1, long, &two, @a).r
                     ^^^^
    }
    test.met:6:5: all memory that `test.make` allocates here counts as one for every call in the recursion of `test.box`
            @a.new(Box(r))
            ^^^^^^^^^^^^^^
    trace:
      test.met:19:18: borrowed here
            box(1, long, &two, @a).r
                         ^^^^
      test.met:19:18: passed to `test.box` here
            box(1, long, &two, @a).r
                         ^^^^
      test.met:11:27: passed to `test.box` here
                return box(n - 1, short, short, @a)
                                  ^^^^^
      test.met:13:10: passed to `test.make` here
            make(long, @a)
                 ^^^^
      ... 2 more steps
      test.met:19:24: passed to `test.box` here
            box(1, long, &two, @a).r
                               ^^
      test.met:19:5: returned from `test.box` here
            box(1, long, &two, @a).r
            ^^^^^^^^^^^^^^^^^^^^^^
      test.met:19:5: escapes here
            box(1, long, &two, @a).r
            ^^^^^^^^^^^^^^^^^^^^^^^^
```

**A function in a constant is judged like a call by its name**

`table[0]` is `same`, so `f` returns a reference to its own `n`.

```metall module
fun same(r &Int) &Int {
    r
}

let table = [same]

fun f() &Int {
    mut n = 5
    table[0](&n)
}
```

```error
test.met:9:14: reference escaping its allocation scope (via block result)
        mut n = 5
        table[0](&n)
                 ^^
    }
```

**Two functions behind two references in a constant are told apart**

`o.second.run` is `always_one`. That `o.first.run` returns its argument does not matter here.

```metall module
struct Op {
    run fun(&Int) &Int
}

struct Ops {
    first &Op
    second &Op
}

let one = 1

let ops = Ops(&Op(same), &Op(always_one))

fun same(r &Int) &Int {
    r
}

fun always_one(r &Int) &Int {
    &one
}

fun call(o &Ops) &Int {
    mut n = 5
    o.second.run(&n)
}

fun f() Int {
    call(&ops).*
}
```

```error
```

**A function behind a reference in a constant is an error if it returns a local of the function that calls it**

`o.first.run` is `same`, so `call` returns a reference to its own `n`.

```metall module
struct Op {
    run fun(&Int) &Int
}

struct Ops {
    first &Op
    second &Op
}

let one = 1

let ops = Ops(&Op(same), &Op(always_one))

fun same(r &Int) &Int {
    r
}

fun always_one(r &Int) &Int {
    &one
}

fun call(o &Ops) &Int {
    mut n = 5
    o.first.run(&n)
}

fun f() Int {
    call(&ops).*
}
```

```error
test.met:24:17: reference escaping its allocation scope (via block result)
        mut n = 5
        o.first.run(&n)
                    ^^
    }
    test.met:28:5: `test.same` is handed to `test.call` here
            call(&ops).*
            ^^^^^^^^^^
```

**A function in the data of an enum is an error if it returns a local of the function that calls it**

`c.run` can only be `same`, whatever `c` is.

```metall
fun same(r &Int) &Int {
    r
}

enum Color(run fun(&Int) &Int) U8 =
    | red(same) = 1

fun f(c Color) &Int {
    mut n = 5
    c.run(&n)
}
```

```error
test.met:10:11: reference escaping its allocation scope (via block result)
        mut n = 5
        c.run(&n)
              ^^
    }
```

**A function that is the default of a parameter is judged like an argument**

`call()` is the same as `call(same)`.

```metall
fun same(r &Int) &Int {
    r
}

fun call(get fun(&Int) &Int = same) &Int {
    mut n = 5
    get(&n)
}

fun f() Int {
    call().*
}
```

```error
test.met:7:9: reference escaping its allocation scope (via block result)
        mut n = 5
        get(&n)
            ^^
    }
    test.met:11:5: `test.same` is handed to `test.call` here
            call().*
            ^^^^^^
```

**A call can only be a call of a function that has its type**

`h.ops.get` takes a `&Int` and returns one, so it is never `store`.

```metall module
struct Ops {
    get fun(&Int) &Int
    set fun(&mut &Int, &Int) void
}

struct Holder {
    ops &Ops
}

let one = 1

fun always_one(r &Int) &Int {
    &one
}

fun store(into &mut &Int, r &Int) void {
    into.* = r
}

fun call(h &Holder) &Int {
    mut n = 5
    h.ops.get(&n)
}

fun f() Int {
    let ops = Ops(always_one, store)
    call(&Holder(&ops)).*
}
```

```error
```

**The error names only the functions that are called, and not the others in the same struct**

`call` gets `same` and `always_one`, and calls only `same`.

```metall module
struct Ops {
    first fun(&Int) &Int
    second fun(&Int) &Int
}

let one = 1

fun same(r &Int) &Int {
    r
}

fun always_one(r &Int) &Int {
    &one
}

fun call(ops &Ops) &Int {
    mut n = 5
    ops.first(&n)
}

fun f() Int {
    call(&Ops(same, always_one)).*
}
```

```error
test.met:18:15: reference escaping its allocation scope (via block result)
        mut n = 5
        ops.first(&n)
                  ^^
    }
    test.met:22:5: `test.same` is handed to `test.call` here
            call(&Ops(same, always_one)).*
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**A call of a function that a later statement of the loop has stored is an error if it returns a local**

`op` holds no function in the first turn. In the second one it holds `same`.

```metall
union Op = fun(&Int) &Int | Bool

fun same(r &Int) &Int {
    r
}

fun f(one &Int) void {
    mut keep = one
    mut op = Op(false)
    for _ in 0..2 {
        mut two = 2
        match op {
            case fun(&Int) &Int known: keep = known(&two)
            case Bool: {}
        }
        op = Op(same)
    }
}
```

```error
test.met:13:53: reference escaping its allocation scope (via mutation of outer variable)
            match op {
                case fun(&Int) &Int known: keep = known(&two)
                                                        ^^^^
                case Bool: {}
```

**A function that gets a right function is an error if it hands itself one that returns a local**

`first` returns `one`. The inner call of `again` gets `second`, and that one returns `&two`.

```metall
fun first(a &Int, b &Int) &Int {
    a
}

fun second(a &Int, b &Int) &Int {
    b
}

fun again(n Int, pick fun(&Int, &Int) &Int, a &Int, b &Int) &Int {
    if n == 0 {
        return pick(a, b)
    }
    again(n - 1, second, a, b)
}

fun f(one &Int) &Int {
    mut two = 2
    again(1, first, one, &two)
}
```

```error
test.met:18:26: reference escaping its allocation scope (via block result)
        mut two = 2
        again(1, first, one, &two)
                             ^^^^
    }
    trace:
      test.met:18:26: borrowed here
            again(1, first, one, &two)
                                 ^^^^
      test.met:18:26: passed to `test.again` here
            again(1, first, one, &two)
                                 ^^^^
      test.met:13:5: `test.second` is handed to `test.again` here and counts for every call in the recursion of `test.again`
            again(n - 1, second, a, b)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:18:5: returned from `test.again` here
            again(1, first, one, &two)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:18:5: escapes here
            again(1, first, one, &two)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**The pointer from `ffi.ref_ptr` cannot leave the block of its target if a value holds the function**

```metall
use std.ffi

fun f() ffi.Ptr<Int> {
    mut n = 5
    let point = ffi.ref_ptr.<Int>
    point(&n)
}
```

```error
test.met:6:11: reference escaping its allocation scope (via block result)
        let point = ffi.ref_ptr.<Int>
        point(&n)
              ^^
    }
```

**The result of `Arena.new` cannot leave the block of the arena if a value holds the function**

```metall
fun f() &Int {
    let @a = Arena()
    let new = Arena.new.<Int>
    new(@a, 5)
}
```

```error
test.met:4:5: reference escaping its allocation scope (via block result)
        let new = Arena.new.<Int>
        new(@a, 5)
        ^^^^^^^^^^
    }
    trace:
      test.met:2:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:2:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:4:9: passed to `Arena.new<Int>` here
            new(@a, 5)
                ^^
      test.met:4:5: returned from `Arena.new<Int>` here
            new(@a, 5)
            ^^^^^^^^^^
      test.met:4:5: escapes here
            new(@a, 5)
            ^^^^^^^^^^
```

**A pointer that `PtrMut.write` stores cannot outlive its target if a value holds the function**

```metall
use std.ffi

fun f(out ffi.PtrMut<&Int>) void {
    mut n = 5
    let write = ffi.PtrMut<&Int>.write
    unsafe write(out, &n)
}
```

```error
test.met:6:23: reference escaping its allocation scope (via mutation of outer variable)
        let write = ffi.PtrMut<&Int>.write
        unsafe write(out, &n)
                          ^^
    }
    trace:
      test.met:6:23: borrowed here
            unsafe write(out, &n)
                              ^^
      test.met:6:23: passed to `std.ffi.PtrMut.write<&Int>` here
            unsafe write(out, &n)
                              ^^
      lib/std/ffi.met:122:23: bound to `p` here
        pub unsafe fun PtrMut.write(p PtrMut, v T) void {
                              ^^^^^
      test.met:6:12: escapes here
            unsafe write(out, &n)
                   ^^^^^^^^^^^^^^
```

**A method of a shape that is a value cannot return a reference to a local if the type is a reference**

`T` is a `&Box`, so `T.get` takes a `&&Box`. It calls `Box.get` with the `&Box` behind it.

```metall
shape Get {
    fun Get.get(g &Get) &Int
}

struct Box {
    n Int
}

fun Box.get(b &Box) &Int {
    &b.n
}

fun call<T Get>(t &T) &Int {
    let get = T.get
    get(t)
}

fun f() &Int {
    mut b = Box(5)
    let r = &b
    call(&r)
}
```

```error
test.met:20:13: reference escaping its allocation scope (via block result)
        mut b = Box(5)
        let r = &b
                ^^
        call(&r)
    trace:
      test.met:20:13: borrowed here
            let r = &b
                    ^^
      test.met:20:5: stored into `r` here
            let r = &b
            ^^^^^^^^^^
      test.met:21:10: passed to `test.call<&Box>` here
            call(&r)
                 ^^
      test.met:21:5: returned from `test.call<&Box>` here
            call(&r)
            ^^^^^^^^
      test.met:21:5: escapes here
            call(&r)
            ^^^^^^^^
```

## A closure and its captures

**A closure holds its captures, and also what dies in them**

`fill` lets the captures hold a reference to `n`. `keep` lets the closure itself hold it too.

```metall
fun f(n Int) Int {
    let get = fun[&n]() Int { n.* }
    get()
}
```

```facts
facts test.f
    point s0 at n#0
    join s1.n from s0
    fill s1 into captures#1
    point s2 at captures#1
    function s3 is test.f.__fun_lit_0
    join s3 from s2
    keep s3 within captures#1
    make test.f.__fun_lit_0(s2)
    put s3 into get#2
    load s4 from get#2
    call s5 = s4(s4)

facts test.f.__fun_lit_0
```

**A closure that returns a reference to a captured local is an error**

`get` returns the reference to `n`. `n` is gone when `f` returns.

```metall
fun f(n Int) &Int {
    let get = fun[&n]() &Int { n }
    get()
}
```

```error
test.met:2:19: reference escaping its allocation scope (via block result)
    fun f(n Int) &Int {
        let get = fun[&n]() &Int { n }
                      ^^
        get()
    trace:
      test.met:2:19: borrowed here
            let get = fun[&n]() &Int { n }
                          ^^
      test.met:2:15: captured by a closure here
            let get = fun[&n]() &Int { n }
                      ^^^^^^^^^^^^^^^^^^^^
      test.met:2:5: stored into `get` here
            let get = fun[&n]() &Int { n }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:5: passed to a called fun value here
            get()
            ^^^
      test.met:3:5: returned by a called fun value here
            get()
            ^^^^^
      test.met:3:5: escapes here
            get()
            ^^^^^
```

**A closure that captures a reference to a known `let` can leave its function**

`five` lives as long as the program.

```metall
fun make(@a Arena) fun() Int {
    let five = 5
    @a.closure(fun[&five]() Int { five.* })
}
```

```error
```

**A closure can call a closure that returns a reference to a local, and return something else**

`outer` only prints what `inner` returns. It returns `b`, which belongs to the caller.

```metall
fun pick(b &Int, n Int) &Int {
    let inner = fun[&n]() &Int { n }
    let outer = fun[inner, b]() &Int {
        DebugIntern.print_int(inner().*)
        b
    }
    outer()
}
```

```error
```

**A closure that is kept after the block of a captured local is an error**

`last` refers to `m`, and `m` dies with the inner block.

```metall
fun f(n Int, first fun() Int) void {
    mut last = first
    {
        let m = n + 1
        last = fun[&m]() Int { m.* }
    }
    DebugIntern.print_int(last())
}
```

```error
test.met:5:20: reference escaping its allocation scope (via mutation of outer variable)
            let m = n + 1
            last = fun[&m]() Int { m.* }
                       ^^
        }
```

**A closure can be called in the block of a captured local, and its number can be kept**

The captures of `get` live until `f` ends, and `m` does not. This is right, because nobody calls `get` behind the
block.

```metall
fun f(n Int) void {
    mut last = 0
    {
        let m = n + 1
        let get = fun[&m]() Int { m.* }
        last = get()
    }
    DebugIntern.print_int(last)
}
```

```error
```

**A closure that stores a captured reference into its argument is an error if the argument lives longer**

`last` refers to `m` after the call, and `m` dies with the inner block.

```metall
fun f(n Int, first &Int) void {
    mut last = first
    {
        let m = n + 1
        let set = fun[&m](to &mut &Int) void { to.* = m }
        set(&mut last)
    }
    DebugIntern.print_int(last.*)
}
```

```error
test.met:5:23: reference escaping its allocation scope (via mutation of outer variable)
            let m = n + 1
            let set = fun[&m](to &mut &Int) void { to.* = m }
                          ^^
            set(&mut last)
    trace:
      test.met:5:23: borrowed here
                let set = fun[&m](to &mut &Int) void { to.* = m }
                              ^^
      test.met:5:19: captured by a closure here
                let set = fun[&m](to &mut &Int) void { to.* = m }
                          ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: stored into `set` here
                let set = fun[&m](to &mut &Int) void { to.* = m }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:9: passed to a called fun value here
                set(&mut last)
                ^^^
      test.met:5:48: stored into `to` here
                let set = fun[&m](to &mut &Int) void { to.* = m }
                                                       ^^^^^^^^
      test.met:6:9: escapes here
                set(&mut last)
                ^^^^^^^^^^^^^^
```

**A closure that stores its argument into a captured variable is an error if the variable lives longer**

`last` refers to `m` after the call, and `m` dies with the inner block.

```metall
fun f(n Int, first &Int) void {
    mut last = first
    let keep = fun[&mut last](r &Int) void { last.* = r }
    {
        let m = n + 1
        keep(&m)
    }
    DebugIntern.print_int(last.*)
}
```

```error
test.met:6:14: reference escaping its allocation scope (via mutation of outer variable)
            let m = n + 1
            keep(&m)
                 ^^
        }
    trace:
      test.met:6:14: borrowed here
                keep(&m)
                     ^^
      test.met:6:14: passed to a called fun value here
                keep(&m)
                     ^^
      test.met:3:46: stored into `last` here
            let keep = fun[&mut last](r &Int) void { last.* = r }
                                                     ^^^^^^^^^^
      test.met:6:9: escapes here
                keep(&m)
                ^^^^^^^^
```

**A closure that stores one captured reference into another one is an error if nobody calls it**

A closure is judged where it is written. `last` lives longer than `m`, so the closure cannot store `&m` there.

```metall
fun f(n Int, first &Int) void {
    mut last = first
    {
        let m = n + 1
        let set = fun[&mut last, &m]() void { last.* = m }
    }
    DebugIntern.print_int(last.*)
}
```

```error
test.met:5:34: reference escaping its allocation scope (via mutation of outer variable)
            let m = n + 1
            let set = fun[&mut last, &m]() void { last.* = m }
                                     ^^
        }
```

**A closure can read an argument that dies before the closure**

`add` only adds the number behind `r` to `sum`.

```metall
fun f(n Int) void {
    mut sum = 0
    let add = fun[&mut sum](r &Int) void { sum.* += r.* }
    {
        let m = n + 1
        add(&m)
    }
    DebugIntern.print_int(sum)
}
```

```error
```

**A function that calls a closure is an error if it returns a captured reference to a local**

`call` returns what the closure returns, and that is a reference to `n`.

```metall
struct Pair {
    near &Int
    far &Int
}

fun call(get fun() &Int) &Int {
    get()
}

fun f(far &Int, n Int) &Int {
    let pair = Pair(&n, far)
    call(fun[pair]() &Int { pair.near })
}
```

```error
test.met:11:21: reference escaping its allocation scope (via block result)
    fun f(far &Int, n Int) &Int {
        let pair = Pair(&n, far)
                        ^^
        call(fun[pair]() &Int { pair.near })
    trace:
      test.met:11:21: borrowed here
            let pair = Pair(&n, far)
                            ^^
      test.met:11:5: stored into `pair` here
            let pair = Pair(&n, far)
            ^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:10: captured by a closure here
            call(fun[pair]() &Int { pair.near })
                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:10: passed to `test.call` here
            call(fun[pair]() &Int { pair.near })
                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:5: returned from `test.call` here
            call(fun[pair]() &Int { pair.near })
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:5: escapes here
            call(fun[pair]() &Int { pair.near })
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**A function that calls a closure can return a captured reference if another one refers to a local**

The closure returns `pair.far`, which belongs to the caller of `f`.

```metall
struct Pair {
    near &Int
    far &Int
}

fun call(get fun() &Int) &Int {
    get()
}

fun f(far &Int, n Int) &Int {
    let pair = Pair(&n, far)
    call(fun[pair]() &Int { pair.far })
}
```

```error
```

**Two closures in one variable can capture different things under the same name**

The first closure returns its own `r`, and that is `far`. The second one has a reference to `n` as its `r`, but it
returns `far`.

```metall
fun f(far &Int, n Int, wants_first Bool) &Int {
    let r = far
    let first = fun[r]() &Int { r }
    let second = if wants_first {
        first
    } else {
        let r = &n
        fun[r, far]() &Int {
            DebugIntern.print_int(r.*)
            far
        }
    }
    second()
}
```

```error
```

**A closure that returns what a captured closure returns is an error if that is a local**

`outer` returns what `inner` returns, and that is a reference to `n`.

```metall
fun f(n Int) &Int {
    let inner = fun[&n]() &Int { n }
    let outer = fun[inner]() &Int { inner() }
    outer()
}
```

```error
test.met:2:21: reference escaping its allocation scope (via block result)
    fun f(n Int) &Int {
        let inner = fun[&n]() &Int { n }
                        ^^
        let outer = fun[inner]() &Int { inner() }
    trace:
      test.met:2:21: borrowed here
            let inner = fun[&n]() &Int { n }
                            ^^
      test.met:2:17: captured by a closure here
            let inner = fun[&n]() &Int { n }
                        ^^^^^^^^^^^^^^^^^^^^
      test.met:2:5: stored into `inner` here
            let inner = fun[&n]() &Int { n }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:17: captured by a closure here
            let outer = fun[inner]() &Int { inner() }
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:5: stored into `outer` here
            let outer = fun[inner]() &Int { inner() }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:4:5: passed to a called fun value here
            outer()
            ^^^^^
      test.met:4:5: returned by a called fun value here
            outer()
            ^^^^^^^
      test.met:4:5: escapes here
            outer()
            ^^^^^^^
```

**A function can hand itself a closure around its own parameter**

Each call of `walk` puts one more closure around the first one.

```metall
fun walk(n Int, visit fun(Int) void) void {
    if n == 0 {
        return void
    }
    visit(n)
    walk(n - 1, fun[visit](m Int) void { visit(m * 2) })
}

fun f() void {
    mut sum = 0
    walk(5, fun[&mut sum](m Int) void { sum.* += m })
}
```

```error
```

**A closure that changes a union is an error if it is called while a `match` holds a reference into the union**

`change` makes `value` a `Str`, and `n` still refers to the number that was there.

```metall
union Value = Int | Str

fun f(first Value) void {
    mut value = first
    match &mut value {
        case Int &mut n:
            let change = fun[&mut value]() void { value.* = "gone" }
            change()
            DebugIntern.print_int(n.*)
        case Str: {}
    }
}
```

```error
test.met:8:13: cannot reassign a union whose variant is borrowed by `n` in a by-reference match arm
                let change = fun[&mut value]() void { value.* = "gone" }
                change()
                ^^^^^^^^
                DebugIntern.print_int(n.*)
```

**A closure that changes a union can be made while a `match` holds a reference into the union**

Nobody calls `change`, so `n` still refers to a number.

```metall
union Value = Int | Str

fun f(first Value) void {
    mut value = first
    match &mut value {
        case Int &mut n:
            let change = fun[&mut value]() void { value.* = "gone" }
            _ = change
            DebugIntern.print_int(n.*)
        case Str: {}
    }
}
```

```error
```

**A move of a value is an error if a closure that points at the value is used afterwards**

`fd` reads `conn` after `close` has taken it.

```metall
nocopy struct Conn {
    fd Int
}

fun close(conn Conn) void {}

fun f(conn Conn) void {
    let fd = fun[&conn]() Int { conn.fd }
    close(conn)
    DebugIntern.print_int(fd())
}
```

```error
test.met:9:11: `conn` cannot be moved: `fd` may point at it and is used afterwards
        let fd = fun[&conn]() Int { conn.fd }
        close(conn)
              ^^^^
        DebugIntern.print_int(fd())
    test.met:10:27: used here
            DebugIntern.print_int(fd())
                                  ^^
    trace:
      test.met:8:18: borrowed here
            let fd = fun[&conn]() Int { conn.fd }
                         ^^^^^
      test.met:8:14: captured by a closure here
            let fd = fun[&conn]() Int { conn.fd }
                     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:8:5: stored into `fd` here
            let fd = fun[&conn]() Int { conn.fd }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**An f-string that is kept after the block of a local that it refers to is an error**

An f-string writes its text later. `guest` is gone then.

```metall
struct Guest {
    id Int
}

pub fun Guest.fmt(g &Guest, sw &mut StrWriter) void {}

fun f(id Int) void {
    mut last = f""
    {
        let guest = Guest(id)
        last = f"{&guest}"
    }
}
```

```error
test.met:11:19: reference escaping its allocation scope (via mutation of outer variable)
            let guest = Guest(id)
            last = f"{&guest}"
                      ^^^^^^
        }
```

## What a function promises about its parameters

**A function that returns its `noescape` reference is an error**

```metall
fun same(n noescape &Int) &Int {
    n
}
```

```error
test.met:1:10: noescape parameter "n" must not escape through the return value
    fun same(n noescape &Int) &Int {
             ^^^^^^^^^^^^^^^
        n
```

**A function can return the number behind its `noescape` reference**

```metall
fun read(n noescape &Int) Int {
    n.*
}
```

```error
```

**A function that stores its `noescape` reference through another parameter is an error**

```metall
struct Box {
    number &Int
}

fun store(box &mut Box, n noescape &Int) void {
    box.number = n
}
```

```error
test.met:5:25: noescape parameter "n" must not escape through other parameters
    
    fun store(box &mut Box, n noescape &Int) void {
                            ^^^^^^^^^^^^^^^
        box.number = n
```

**A function can store another parameter through its `noescape` reference**

`box` is `noescape`, and nothing of it gets out. It only takes `n` in.

```metall
struct Box {
    number &Int
}

fun store(box noescape &mut Box, n &Int) void {
    box.number = n
}
```

```error
```

**A function that returns new memory of its `noescape` arena is an error**

The new number lives in `@a`, so a reference to it is a part of what came in through `@a`.

```metall
fun make(@a noescape Arena) &mut Int {
    @a.new(7)
}
```

```error
test.met:1:10: noescape parameter "@a" must not escape through the return value
    fun make(@a noescape Arena) &mut Int {
             ^^^^^^^^^^^^^^^^^
        @a.new(7)
```

**A function that can return new memory in the arena of its `noescape` parameter is an error**

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

fun make(is_first Bool, d1 &Door, d2 noescape &Door) &Int {
    let @a = if is_first { d1.room.@a } else { d2.room.@a }
    @a.new(1)
}
```

```error
test.met:9:35: noescape parameter "d2" must not escape through the return value
    
    fun make(is_first Bool, d1 &Door, d2 noescape &Door) &Int {
                                      ^^^^^^^^^^^^^^^^^
        let @a = if is_first { d1.room.@a } else { d2.room.@a }
```

**A function can allocate in the arena of its `noescape` parameter and return new memory of another one**

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

fun make(d1 &Door, d2 noescape &Door) &Int {
    _ = d2.room.@a.new(2)
    d1.room.@a.new(1)
}
```

```error
```

**A closure that keeps its `noescape` argument in a captured variable is an error**

`last` still has the reference `r` after the call.

```metall
fun f(n &Int) void {
    mut last = n
    let keep = fun[&mut last](r noescape &Int) void { last.* = r }
    keep(n)
}
```

```error
test.met:3:31: noescape parameter "r" must not escape through other parameters
        mut last = n
        let keep = fun[&mut last](r noescape &Int) void { last.* = r }
                                  ^^^^^^^^^^^^^^^
        keep(n)
```

**A function that stores a parameter into its `nostore` parameter is an error**

```metall
struct Box {
    number &Int
}

fun store(box nostore &mut Box, n &Int) void {
    box.number = n
}
```

```error
test.met:6:5: what came in through parameter "n" cannot be stored into nostore parameter "box"
    fun store(box nostore &mut Box, n &Int) void {
        box.number = n
        ^^^^^^^^^^^^^^
    }
```

**Two references inside of a `nostore` parameter can trade places**

Both references were in `pair` before the call. Nothing new gets in.

```metall
struct Pair {
    first &Int
    second &Int
}

fun swap(pair nostore &mut Pair) void {
    let old = pair.first
    pair.first = pair.second
    pair.second = old
}
```

```error
```

**A function that lets another one store into its `nostore` parameter is an error**

`f` stores nothing itself, but `store` does it for `f`.

```metall
struct Box {
    number &Int
}

fun store(box &mut Box, n &Int) void {
    box.number = n
}

fun f(box nostore &mut Box, n &Int) void {
    store(box, n)
}
```

```error
test.met:10:16: what came in through parameter "n" cannot be stored into nostore parameter "box"
    fun f(box nostore &mut Box, n &Int) void {
        store(box, n)
                   ^
    }
    trace:
      test.met:10:16: passed to `test.store` here
            store(box, n)
                       ^
      test.met:6:5: stored into `box` here
            box.number = n
            ^^^^^^^^^^^^^^
```

**A `nostore` parameter can grow in its own arena**

The new memory comes from `numbers.@a`, so it belongs to `numbers` already.

```metall
struct Numbers {
    all []mut Int
    @a Arena
}

fun add(numbers nostore &mut Numbers, n Int) void {
    numbers.all = numbers.@a.grow(numbers.all, numbers.all.len + 1, n)
}
```

```error
```

**A closure that stores its capture into its `nostore` parameter is an error**

```metall
struct Box {
    number &Int
}

fun f(box &mut Box, n &Int) void {
    let store = fun[n](to nostore &mut Box) void { to.number = n }
    store(box)
}
```

```error
test.met:6:52: what the closure captured cannot be stored into nostore parameter "to"
    fun f(box &mut Box, n &Int) void {
        let store = fun[n](to nostore &mut Box) void { to.number = n }
                                                       ^^^^^^^^^^^^^
        store(box)
```

**A function literal can store a reference to a constant into its `nostore` parameter**

`zero` lives as long as the program, and it came in through no parameter.

```metall
struct Box {
    number &Int
}

let zero = 0

fun f(box &mut Box) void {
    let clear = fun(to nostore &mut Box) void { to.number = &zero }
    clear(box)
}
```

```error
```

**A function that calls a parameter which stores into its `nostore` parameter is an error**

`apply` breaks its promise only because `f` hands `store` to it.

```metall
struct Box {
    number &Int
}

fun store(box &mut Box, n &Int) void {
    box.number = n
}

fun apply(set fun(&mut Box, &Int) void, box nostore &mut Box, n &Int) void {
    set(box, n)
}

fun f(box &mut Box, n &Int) void {
    apply(store, box, n)
}
```

```error
test.met:10:14: what came in through parameter "n" cannot be stored into nostore parameter "box"
    fun apply(set fun(&mut Box, &Int) void, box nostore &mut Box, n &Int) void {
        set(box, n)
                 ^
    }
    test.met:14:5: `test.store` is handed to `test.apply` here
            apply(store, box, n)
            ^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:10:14: passed to `test.store` here
            set(box, n)
                     ^
      test.met:6:5: stored into `box` here
            box.number = n
            ^^^^^^^^^^^^^^
```

**A `noescape` parameter cannot leave as a pointer from `ffi.ref_ptr` if a value holds the function**

```metall
use std.ffi

fun f(r noescape &Int) ffi.Ptr<Int> {
    let point = ffi.ref_ptr.<Int>
    point(r)
}
```

```error
test.met:3:7: noescape parameter "r" must not escape through the return value
    
    fun f(r noescape &Int) ffi.Ptr<Int> {
          ^^^^^^^^^^^^^^^
        let point = ffi.ref_ptr.<Int>
```

## A `noescape` result

**The fact of a call with a `noescape` result names the block that the result stays in**

```metall
struct Box {
    number &Int
}

fun view(box &Box) noescape &Int {
    box.number
}

fun f(box &Box) Int {
    view(box).*
}
```

```facts
facts test.view
    load s0 from box#0.*.number
    give s0

facts test.f
    load s0 from box#0
    call s1 = test.view(s0) in b0
    put s1 into temp#1
```

**A `noescape` result cannot leave the block of the call**

```metall
struct Box {
    number &Int
}

fun view(box &Box) noescape &Int {
    box.number
}

fun f(box &Box, first &Int) Int {
    mut last = first
    {
        last = view(box)
    }
    last.*
}
```

```error
test.met:12:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            last = view(box)
            ^^^^^^^^^^^^^^^^
        }
```

**The number behind a `noescape` result can leave the block of the call**

```metall
struct Box {
    number &Int
}

fun view(box &Box) noescape &Int {
    box.number
}

fun f(box &Box) Int {
    mut last = 0
    {
        let number = view(box)
        last = number.*
    }
    last
}
```

```error
```

**A function cannot return the `noescape` result of another function**

```metall
struct Box {
    number &Int
}

fun view(box &Box) noescape &Int {
    box.number
}

fun f(box &Box) &Int {
    view(box)
}
```

```error
test.met:10:5: reference escaping its allocation scope (via block result)
    fun f(box &Box) &Int {
        view(box)
        ^^^^^^^^^
    }
```

**A reference that was read through a `noescape` result cannot go into another object**

```metall
struct Pair {
    first &Int
    second &Int
}

fun view(pair &mut Pair) noescape &mut Pair {
    pair
}

fun f(pair &mut Pair, other &mut Pair) void {
    let v = view(pair)
    other.first = v.first
}
```

```error
test.met:12:5: reference escaping its allocation scope (via mutation of outer variable)
        let v = view(pair)
        other.first = v.first
        ^^^^^^^^^^^^^^^^^^^^^
    }
```

**A reference that was read through a `noescape` result cannot go into another object that the same function has made**

`make` makes both boxes, each of them in another arena.

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

struct Two {
    d1 &Door
    d2 &Door
}

struct Box {
    number &Int
}

struct Boxes {
    first &mut Box
    second &mut Box
}

fun view(box &Box) noescape &Box {
    box
}

fun make(@a Arena) &mut Box {
    @a.new(Box(&1))
}

fun both(two &Two) Boxes {
    Boxes(make(two.d1.room.@a), make(two.d2.room.@a))
}

fun f(two &Two) void {
    let boxes = both(two)
    boxes.second.number = view(boxes.first).number
}
```

```error
test.met:37:5: reference escaping its allocation scope (via mutation of outer variable)
        let boxes = both(two)
        boxes.second.number = view(boxes.first).number
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A reference that was read through a `noescape` result cannot go into another object that can lie in the same arena**

The second box lies in the arena of the first one or in another arena.

```metall
struct Room {
    @a Arena
}

struct Door {
    room &Room
}

struct Two {
    d1 &Door
    d2 &Door
}

struct Box {
    number &Int
}

struct Boxes {
    first &mut Box
    second &mut Box
}

fun view(box &Box) noescape &Box {
    box
}

fun make(@a Arena) &mut Box {
    @a.new(Box(&1))
}

fun both(two &Two, is_first Bool) Boxes {
    let @a = if is_first { two.d1.room.@a } else { two.d2.room.@a }
    Boxes(make(two.d1.room.@a), make(@a))
}

fun f(two &Two) void {
    let boxes = both(two, false)
    boxes.second.number = view(boxes.first).number
}
```

```error
test.met:38:5: reference escaping its allocation scope (via mutation of outer variable)
        let boxes = both(two, false)
        boxes.second.number = view(boxes.first).number
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A reference that was read through a `noescape` result can go back into the same object**

The object held the reference before the call, so nothing gets out of it.

```metall
struct Pair {
    first &Int
    second &Int
}

fun view(pair &mut Pair) noescape &mut Pair {
    pair
}

fun swap(pair &mut Pair) void {
    let v = view(pair)
    let old = v.first
    v.first = v.second
    v.second = old
}
```

```error
```

**A reference that was read through a `noescape` result can go back into the object although the function casts a pointer to it**

`inner` is still a part of the object behind the cast.

```metall
use std.ffi

struct Inner {
    r &Int
}

struct Outer {
    inner &mut Inner
}

fun view(o &mut Outer) noescape &mut Outer {
    o
}

fun f(o &mut Outer) void {
    let inner = o.inner
    _ = unsafe ffi.ref_ptr_mut(o).cast_ptr.<void>()
    inner.r = view(o).inner.r
}
```

```error
```

**A reference that was read through a `noescape` result can go into the next object that a loop makes**

Each new box takes the reference of the box before it. This is fine, because `number` lives as long as all of the
boxes.

```metall
struct Box {
    number &Int
}

fun view(box &Box) noescape &Box {
    box
}

fun main() void {
    let @a = Arena()
    mut number = 1
    mut last = @a.new(Box(&number))
    for _ in 0..3 {
        last = @a.new(Box(view(last).number))
    }
    DebugIntern.print_int(last.number.*)
}
```

```error
```

**A reference to a field of a `noescape` result cannot go into the object**

The object did not hold this reference before the call.

```metall
struct Node {
    id Int
    last &Int
}

fun view(node &mut Node) noescape &mut Node {
    node
}

fun f(node &mut Node) void {
    let v = view(node)
    v.last = &v.id
}
```

```error
test.met:12:14: reference escaping its allocation scope (via mutation of outer variable)
        let v = view(node)
        v.last = &v.id
                 ^^^^^
    }
    trace:
      test.met:11:5: stored into `v` here
            let v = view(node)
            ^^^^^^^^^^^^^^^^^^
      test.met:12:5: escapes here
            v.last = &v.id
            ^^^^^^^^^^^^^^
```

**The `noescape` result of a foreign function cannot leave the block of the call**

```metall module
extern fun getenv(name &U8) noescape &U8

fun first(name &U8) &U8 {
    unsafe getenv(name)
}
```

```error
test.met:4:12: reference escaping its allocation scope (via block result)
    fun first(name &U8) &U8 {
        unsafe getenv(name)
               ^^^^^^^^^^^^
    }
```

**The `noescape` in the type of a function value holds for a function without the mark**

`same` promises nothing, but `apply` knows it only by the type of `get`.

```metall
fun same(n &Int) &Int {
    n
}

fun apply(get fun(&Int) noescape &Int, n &Int) &Int {
    get(n)
}

fun f(n &Int) Int {
    apply(same, n).*
}
```

```error
test.met:6:5: reference escaping its allocation scope (via block result)
    fun apply(get fun(&Int) noescape &Int, n &Int) &Int {
        get(n)
        ^^^^^^
    }
    test.met:10:5: `test.same` is handed to `test.apply` here
            apply(same, n).*
            ^^^^^^^^^^^^^^
```

**A `noescape` result on the right side of an `and` stays in the block around the `and`**

The right side of an `and` is no block of the program, so `last` can hold the result.

```metall
struct Box {
    number &Int
}

fun view(box &Box) noescape &Int {
    box.number
}

fun set(to &mut &Int, n &Int) Bool {
    to.* = n
    true
}

fun f(box &Box, first &Int, wants_box Bool) Int {
    mut last = first
    if wants_box and set(&mut last, view(box)) {
        DebugIntern.print_int(last.*)
    }
    last.*
}
```

```error
```

**A union can change through a `noescape` result while a `match` reads another union of the same object**

```metall
struct Slots {
    first ?Int
    second ?Int
}

fun view(slots &mut Slots) noescape &mut Slots {
    slots
}

fun f(slots &mut Slots) void {
    let v = view(slots)
    match &v.first {
        case Int &n:
            v.second = None()
            DebugIntern.print_int(n.*)
        case None: {}
    }
}
```

```error
```

**A union cannot change through a `noescape` result while a `match` reads it**

```metall
struct Slots {
    first ?Int
    second ?Int
}

fun view(slots &mut Slots) noescape &mut Slots {
    slots
}

fun f(slots &mut Slots) void {
    let v = view(slots)
    match &v.first {
        case Int &n:
            v.first = None()
            DebugIntern.print_int(n.*)
        case None: {}
    }
}
```

```error
test.met:14:13: cannot reassign a union whose variant is borrowed by `n` in a by-reference match arm
            case Int &n:
                v.first = None()
                ^^^^^^^^^^^^^^^^
                DebugIntern.print_int(n.*)
```
