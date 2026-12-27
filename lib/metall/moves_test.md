# Moves Tests

## Uses after a move

**A struct can be moved again when both of its moved fields got a new value**

```metall
nocopy struct Conn {
    fd Int
}

struct Pair {
    left Conn
    right Conn
}

fun f(p Pair) Pair {
    mut q = p
    let left = q.left
    let right = q.right
    q.left = right
    q.right = left
    q
}
```

**Assigning a moved name to itself is an error**

```metall
nocopy struct Conn {
    fd Int
}

fun f() void {
    mut c = Conn(1)
    let d = c
    c = c
}
```

```error
test.met:8:9: `c` cannot be used: its value was moved
        let d = c
        c = c
            ^
    }
    test.met:7:13: moved here
            let d = c
                    ^
```

**An index that moves the struct with the array is an error**

The index runs first. Then `b` has no array any more.

```metall
nocopy struct Buf {
    xs [2]Int
}

fun take(b Buf) Int {
    b.xs[0]
}

fun f(b Buf) Int {
    b.xs[take(b)]
}
```

```error
test.met:10:5: `b` cannot be used: its value was moved
    fun f(b Buf) Int {
        b.xs[take(b)]
        ^
    }
    test.met:10:15: moved here
            b.xs[take(b)]
                      ^
```

**A move in the target of an assignment is allowed**

```metall
nocopy struct Conn {
    fd Int
}

fun take(c Conn) Int {
    c.fd
}

fun f(c Conn, xs []mut Int) void {
    xs[take(c)] = 9
}
```

## Captures

The captures of a closure are a struct. A nocopy value moves into it like into every other struct.

**Using a nocopy value after a closure captured it by value is an error**

`fun[conn]` moves `conn` into the closure. So `conn.fd` reads a name that holds nothing.

```metall
nocopy struct Conn {
    fd Int
}

fun f(conn Conn) Int {
    let read = fun[conn]() Int { conn.fd }
    read() + conn.fd
}
```

```error
test.met:7:14: `conn` cannot be used: its value was moved
        let read = fun[conn]() Int { conn.fd }
        read() + conn.fd
                 ^^^^
    }
    test.met:6:20: moved here
            let read = fun[conn]() Int { conn.fd }
                           ^^^^
```

**A closure that captured a nocopy value by value can be called twice**

The body only reads `conn`. The value stays in the captures.

```metall
nocopy struct Conn {
    fd Int
}

fun f(conn Conn) Int {
    let read = fun[conn]() Int { conn.fd }
    read() + read()
}
```

```error
```

**Moving a nocopy value out of the captures is an error**

`run` can be called again, and then `close` would get the same `conn` twice.

```metall
nocopy struct Conn {
    fd Int
}

fun close(conn Conn) void {}

fun f(conn Conn) void {
    let run = fun[conn]() void { close(conn) }
}
```

```error
test.met:8:40: cannot copy value of nocopy type test.Conn
    fun f(conn Conn) void {
        let run = fun[conn]() void { close(conn) }
                                           ^^^^
    }
```

## Moves in a loop

**A `match` in a loop cannot take the payload of a union from outside the loop**

```metall
nocopy struct Conn {
    fd Int
}

union Slot = Conn | Int

fun f(s Slot) void {
    for i in 0..2 {
        match s {
            case Conn c: {}
            case Int: {}
        }
    }
}
```

```error
test.met:9:15: `s` cannot be moved here: an earlier iteration of the loop moved its value
        for i in 0..2 {
            match s {
                  ^
                case Conn c: {}
```

**A `defer` in a loop cannot move a name from outside the loop**

```metall
nocopy struct Conn {
    fd Int
}

fun f(c Conn) void {
    for i in 0..2 {
        defer { let d = c }
    }
}
```

```error
test.met:7:25: `c` cannot be moved here: an earlier iteration of the loop moved its value
        for i in 0..2 {
            defer { let d = c }
                            ^
        }
```

**A name that was moved in front of a `break` cannot be used behind the loop**

```metall
nocopy struct Conn {
    fd Int
}

fun f(c Conn) Conn {
    for i in 0..2 {
        if i == 1 {
            let d = c
            break
        }
    }
    c
}
```

```error
test.met:12:5: `c` cannot be used: its value was moved
        }
        c
        ^
    }
    test.met:8:21: moved here
                    let d = c
                            ^
```

**A loop can move a name from outside if a `break` follows**

```metall
nocopy struct Conn {
    fd Int
}

fun f(c Conn) void {
    for i in 0..2 {
        if i == 1 {
            let d = c
            break
        }
    }
}
```

**Loops inside of each other can move the names that they declare**

```metall
nocopy struct Conn {
    fd Int
}

fun f() void {
    for i in 0..2 {
        let outer = Conn(i)
        for j in 0..2 {
            let inner = Conn(j)
            if j == 1 {
                continue
            }
            let a = inner
        }
        let b = outer
    }
}
```

## Values that a guard looks at

**A case with a guard cannot take a payload out of what a reference points at**

```metall
nocopy struct Conn {
    fd Int
}

union Outcome<T, E> = T | E

fun f(o &Outcome<Conn, Int>) Conn {
    match o.* {
        case Conn c if c.fd > 0: c
        else: Conn(0)
    }
}
```

```error
test.met:9:19: cannot copy value of nocopy type test.Conn
        match o.* {
            case Conn c if c.fd > 0: c
                      ^
            else: Conn(0)
```

**A case with a guard cannot take a payload out of an `Option` that a reference points at**

```metall
nocopy struct Conn {
    fd Int
}

fun f(o &Option<Conn>) Conn {
    match o.* {
        case Conn c if c.fd > 0: c
        else: Conn(0)
    }
}
```

```error
test.met:7:19: cannot copy value of nocopy type test.Conn
        match o.* {
            case Conn c if c.fd > 0: c
                      ^
            else: Conn(0)
```

**A guard cannot move its binding, also if the `match` is on a value without a name**

```metall
nocopy struct Conn {
    fd Int
}

union Slot = Conn | Int

fun take(c Conn) Int {
    c.fd
}

fun f() void {
    match Slot(Conn(1)) {
        case Conn c if take(c) > 1: {}
        case Conn: {}
        case Int: {}
    }
}
```

```error
test.met:13:29: `c` cannot be moved in a match guard: an arm after it takes the same value when the guard fails
        match Slot(Conn(1)) {
            case Conn c if take(c) > 1: {}
                                ^
            case Conn: {}
```

**A guard behind another guard cannot move its binding**

```metall
nocopy struct Conn {
    fd Int
}

fun take(c Conn) Int {
    c.fd
}

fun f(o Option<Conn>) void {
    match o {
        case Conn c if c.fd > 1: {}
        case Conn d if take(d) > 0: {}
        case Conn: {}
        case None: {}
    }
}
```

```error
test.met:12:29: `d` cannot be moved in a match guard: an arm after it takes the same value when the guard fails
            case Conn c if c.fd > 1: {}
            case Conn d if take(d) > 0: {}
                                ^
            case Conn: {}
```

**A guard cannot assign to the subject if an arm takes the payload**

The `match` began with the `Conn`, so `c` would be a value that `s` has given up.

```metall
nocopy struct Conn {
    fd Int
}

union Slot = Conn | Int

fun f() void {
    mut s = Slot(Conn(1))
    match s {
        case Conn c if { s = Slot(7) true }: {}
        case Conn: {}
        case Int: {}
    }
}
```

```error
test.met:10:26: `s` cannot be changed in a match guard: an arm after it takes the value that the match began with
        match s {
            case Conn c if { s = Slot(7) true }: {}
                             ^
            case Conn: {}
```

**A guard cannot pass a `&mut` to the subject if an arm takes the payload**

```metall
nocopy struct Conn {
    fd Int
}

fun clear(o &mut Option<Conn>) Bool {
    o.* = None()
    true
}

fun f() void {
    mut o = Option<Conn>(Conn(1))
    match o {
        case Conn c if clear(&mut o): {}
        case Conn: {}
        case None: {}
    }
}
```

```error
test.met:13:35: `o` cannot be changed in a match guard: an arm after it takes the value that the match began with
        match o {
            case Conn c if clear(&mut o): {}
                                      ^
            case Conn: {}
```

**A guard that assigns to the subject is an error, also if a `match` on the new value follows in the guard**

```metall
nocopy struct Conn {
    fd Int
}

union Slot = Conn | Int

fun f() void {
    mut s = Slot(Conn(1))
    match s {
        case Conn c if {
            s = Slot(7)
            match s {
                case Int n if n > 3: true
                else: false
            }
        }: {}
        case Conn: {}
        case Int: {}
    }
}
```

```error
test.met:11:13: `s` cannot be changed in a match guard: an arm after it takes the value that the match began with
            case Conn c if {
                s = Slot(7)
                ^
                match s {
```

**A guard can assign to the subject if no arm takes the payload**

```metall
nocopy struct Conn {
    fd Int
}

union Slot = Conn | Int

fun f() void {
    mut s = Slot(Conn(1))
    match s {
        case Conn if { s = Slot(7) true }: {}
        case Conn: {}
        case Int: {}
    }
}
```

**The body of an arm can assign to the subject**

```metall
nocopy struct Conn {
    fd Int
}

fun f() void {
    mut o = Option<Conn>(Conn(1))
    match o {
        case None if true: o = Conn(2)
        case Conn c if c.fd > 1: o = None()
        case Conn c: o = None()
        case None: {}
    }
}
```

## References in the same expression

**A value cannot be moved behind a slice of an array in it**

```metall
nocopy struct Buf {
    xs [2]Int
}

fun both(xs []Int, b Buf) void {}

fun f(b Buf) void {
    both(b.xs[..], b)
}
```

```error
test.met:8:20: `b` cannot be moved: an earlier part of the same expression may point at it
    fun f(b Buf) void {
        both(b.xs[..], b)
                       ^
    }
    test.met:8:10: held here
            both(b.xs[..], b)
                 ^^^^^^^^
```

**A value can be moved behind a reference that leads away from it**

A slice in a field points at elements that are not in the struct. They stay where they are.

```metall
nocopy struct View {
    xs []Int
}

fun elem(x &Int, v View) void {}

fun part(xs []Int, v View) void {}

fun f(v View, w View) void {
    elem(&v.xs[1], v)
    part(w.xs[1..], w)
}
```

**A name can be moved behind a reference to it if it has a new value before the call**

```metall
nocopy struct Conn {
    fd Int
}

fun both(c &Conn, n Int) Int {
    c.fd + n
}

fun f() Int {
    mut c = Conn(1)
    both(&c, {
        let d = c
        c = Conn(2)
        3
    })
}
```

## Generic functions

A generic function can be right for an `Int` and wrong for a type that cannot be copied. Then the error stands at the
call that gave it such a type.

**A generic function that moves a nocopy value of its own twice is an error in the function**

`replace` makes `conn` itself. So it is wrong for every `T`, and the call in `f` changes nothing about that.

```metall
nocopy struct Conn {
    fd Int
}

fun close(conn Conn) void {}

fun replace<T>(old T) void {
    let conn = Conn(1)
    close(conn)
    close(conn)
}

fun f() void {
    replace(Conn(2))
}
```

```error
test.met:10:11: `conn` cannot be used: its value was moved
        close(conn)
        close(conn)
              ^^^^
    }
    test.met:9:11: moved here
            close(conn)
                  ^^^^
```

**A generic function that hands a nocopy type on to one that copies it is an error at the call of the outer one**

`read` copies the value, but `f` calls `read_twice`. So the error names `read_twice` and the place where it calls
`read`.

```metall
nocopy struct Conn {
    fd Int
}

fun read<T>(value &T) T {
    value.*
}

fun read_twice<U>(value &U) void {
    let first = read(value)
    let second = read(value)
}

fun f(conn Conn) void {
    read_twice(&conn)
}
```

```error
test.met:15:5: cannot copy value of nocopy type test.Conn: read_twice copies its U at test.met:10:17
    fun f(conn Conn) void {
        read_twice(&conn)
        ^^^^^^^^^^^^^^^^^
    }
```

**A method that calls a copying method of the same struct is an error at the call of the outer one**

Both methods have the `T` of the `Box`. The error names `Box.show`, because `f` calls that one.

```metall
nocopy struct Conn {
    fd Int
}

struct Box<T> {
    value T
}

fun Box.read(box &Box<T>) T {
    box.value
}

fun Box.show(box &Box<T>) void {
    let value = box.read()
}

fun f(box Box<Conn>) void {
    box.show()
}
```

```error
test.met:18:5: cannot copy value of nocopy type test.Conn: Box.show copies its T at test.met:14:17
    fun f(box Box<Conn>) void {
        box.show()
        ^^^^^^^^^^
    }
```

**A copy of a struct names the type parameter of the field that cannot be copied**

`left` is only a reference to a `Conn`, and a reference can be copied. `right` holds a `Conn`. So the error names `B`.

```metall
nocopy struct Conn {
    fd Int
}

struct Pair<A, B> {
    left &A
    right B
}

fun read<A, B>(pair &Pair<A, B>) Pair<A, B> {
    pair.*
}

fun f(pair Pair<Conn, Conn>) void {
    let other = read(&pair)
}
```

```error
test.met:15:17: cannot copy value of nocopy type test.Conn: read copies its B at test.met:11:5
    fun f(pair Pair<Conn, Conn>) void {
        let other = read(&pair)
                    ^^^^^^^^^^^
    }
```

**A generic function that gives a nocopy type of its own to one that copies it is an error in the function**

`connect` puts a `Conn` into `pair`, whatever `T` is. So `read(&pair)` is wrong, and `connect(5)` is not.

```metall
nocopy struct Conn {
    fd Int
}

struct Pair<A, B> {
    left A
    right B
}

fun read<T>(value &T) T {
    value.*
}

fun connect<T>(value T) void {
    let pair = Pair(Conn(1), value)
    let other = read(&pair)
}

fun f() void {
    connect(5)
}
```

```error
test.met:16:17: cannot copy value of nocopy type test.Pair<test.Conn, Int>: read copies its T at test.met:11:5
        let pair = Pair(Conn(1), value)
        let other = read(&pair)
                    ^^^^^^^^^^^
    }
```

**A function literal that copies a nocopy type is an error at the call of the generic function around it**

The literal is a part of `each`. So the error names `each`, and the place is the copy in the literal.

```metall
nocopy struct Conn {
    fd Int
}

fun each<T>(values []T) void {
    let first = fun(all []T) T { all[0] }
    let value = first(values)
}

fun f(conns []Conn) void {
    each(conns)
}
```

```error
test.met:11:5: cannot copy value of nocopy type test.Conn: each copies its T at test.met:6:34
    fun f(conns []Conn) void {
        each(conns)
        ^^^^^^^^^^^
    }
```

**A known `let` that a generic function hands on by value is an error at the call with a nocopy type**

`none` is a constant of `no_value`. To hand a constant on by value is a copy.

```metall
nocopy struct Conn {
    fd Int
}

fun no_value<T>() ?T {
    let none ?T = None()
    none
}

fun f() ?Conn {
    no_value.<Conn>()
}
```

```error
test.met:11:5: cannot copy value of nocopy type test.Conn: no_value copies its T at test.met:7:5
    fun f() ?Conn {
        no_value.<Conn>()
        ^^^^^^^^^^^^^^^^^
    }
```

**A known `let` that a generic function uses twice in another known `let` is no copy of a nocopy type**

The compiler calculates `nones`. Nothing is copied when the program runs.

```metall
nocopy struct Conn {
    fd Int
}

fun count<T>(value &T) Int {
    let none ?T = None()
    let nones = [none, none]
    nones.len
}

fun f(conn &Conn) Int {
    count(conn)
}
```

```error
```

## Fills

**A union can fill an array if what it holds can be copied**

The union in `numbers` holds a number. The one in `conns` holds a `Conn`, which would get three owners.

```metall
nocopy struct Conn {
    fd Int
}

union Slot = Conn | Int

fun f() void {
    let numbers = [3 of Slot(7)]
    let conns = [3 of Slot(Conn(1))]
}
```

```error
test.met:9:17: cannot fill an array with nocopy type test.Conn; use unsafe [N uninit T] and set each element
        let numbers = [3 of Slot(7)]
        let conns = [3 of Slot(Conn(1))]
                    ^^^^^^^^^^^^^^^^^^^^
    }
```

**A `None` can fill an array of an `Option` whose other variant cannot be copied**

```metall
nocopy struct Conn {
    fd Int
}

fun f() void {
    let empty = [3 of Option<Conn>(None())]
    let full = [3 of Option<Conn>(Conn(1))]
}
```

```error
test.met:7:16: cannot fill an array with nocopy type test.Conn; use unsafe [N uninit T] and set each element
        let empty = [3 of Option<Conn>(None())]
        let full = [3 of Option<Conn>(Conn(1))]
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A `None` can fill a new slice, but it cannot fill the new elements of one that grows**

`grow` copies the old elements too, and these can hold a `Conn`.

```metall
nocopy struct Conn {
    fd Int
}

fun f(@a Arena, len Int) void {
    let xs = @a.slice.<Option<Conn>>(len, None())
    let ys = @a.grow(xs, len + 1, None())
}
```

```error
test.met:7:14: cannot fill a slice with nocopy type Option<test.Conn>: use unsafe `Arena.grow_uninit` and set each element
        let xs = @a.slice.<Option<Conn>>(len, None())
        let ys = @a.grow(xs, len + 1, None())
                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```
