# Lifetime Tests

## A reference cannot outlive the block of the variable it points at

**stack ref escapes**

```metall
let x = {
    mut y = 123
    &y
}
```

```error
test.met:3:5: reference escaping its allocation scope (via block result)
        mut y = 123
        &y
        ^^
    }
```

**assign ref to outer**

```metall
{
    mut x = 123
    mut y = &x
    {
        mut z = 123
        y = &z
    }
}
```

```error
test.met:6:13: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 123
            y = &z
                ^^
        }
```

**nested block escape**

```metall
{
    mut x = 123
    mut y = &x
    {
        mut z = 123
        {
            y = &z
        }
    }
}
```

```error
test.met:7:17: reference escaping its allocation scope (via mutation of outer variable)
            {
                y = &z
                    ^^
            }
```

**valid same scope ref**

```metall
{
    mut x = 123
    mut y = &x
    mut z = 456
    y = &z
}
```

```error
```

**a ref to an outer variable may leave an inner block**

```metall
{
    mut x = 123
    let r = {
        mut y = &x
        y
    }
}
```

```error
```

**valid shadowed ref**

```metall
{
    mut x = 123
    mut y = &x
    {
        mut z = 456
        mut y = &mut z
        y.* = 789
    }
}
```

```error
```

**ref to local after reassign escapes**

```metall
{
    let x = {
        mut y = 1
        y = 2
        &y
    }
    x
}
```

```error
test.met:5:9: reference escaping its allocation scope (via block result)
            y = 2
            &y
            ^^
        }
```

**if branch ref escapes**

```metall
{
    mut x = 1
    let y = {
        mut z = 42
        if true { &z } else { &x }
    }
}
```

```error
test.met:5:19: reference escaping its allocation scope (via block result)
            mut z = 42
            if true { &z } else { &x }
                      ^^
        }
```

**when branch escapes to outer**

```metall
{
    mut x = 123
    mut y = &x
    when {
        case true:
            mut z = 456
            y = &z
        else:
    }
}
```

```error
test.met:7:17: reference escaping its allocation scope (via mutation of outer variable)
                mut z = 456
                y = &z
                    ^^
            else:
```

**when branch storing a ref to a same-scope variable is valid**

```metall
{
    mut x = 123
    mut y = &x
    mut z = 456
    when {
        case true:
            y = &z
        else:
    }
}
```

```error
```

**a ref read through another ref escapes**

```metall
{
    mut x = 0
    mut y = &x
    {
        mut z = 456
        mut w = &z
        mut v = &w
        y = v.*
    }
}
```

```error
test.met:6:17: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 456
            mut w = &z
                    ^^
            mut v = &w
    trace:
      test.met:6:17: borrowed here
                mut w = &z
                        ^^
      test.met:6:9: stored into `w` here
                mut w = &z
                ^^^^^^^^^^
      test.met:7:9: stored into `v` here
                mut v = &w
                ^^^^^^^^^^
      test.met:8:9: escapes here
                y = v.*
                ^^^^^^^
```

## A write through a reference lands in what the reference points at

**deref assign escapes**

```metall
{
    mut x = 123
    mut y = &x
    mut z = &mut y
    {
        mut w = 456
        z.* = &w
    }
}
```

```error
test.met:7:15: reference escaping its allocation scope (via deref assignment)
            mut w = 456
            z.* = &w
                  ^^
        }
```

**deref assign escapes across two nested blocks**

```metall
{
    mut x = 123
    mut y = &x
    {
        mut z = 456
        mut w = &mut y
        {
            mut v = 789
            w.* = &v
        }
    }
}
```

```error
test.met:9:19: reference escaping its allocation scope (via deref assignment)
                mut v = 789
                w.* = &v
                      ^^
            }
```

**deref assign escapes from any block below the pointer's scope**

```metall
{
    mut sink = &0
    let pp = &mut sink
    {
        mut local = 777
        { pp.* = &local }
    }
}
```

```error
test.met:6:18: reference escaping its allocation scope (via deref assignment)
            mut local = 777
            { pp.* = &local }
                     ^^^^^^
        }
```

**multi-level deref mutation escapes**

```metall
{
    struct Foo { one &Int }
    mut x = 12742
    mut y = Foo(&mut x)
    mut z = &mut y
    mut w = &mut z
    {
        mut a = 99
        mut b = Foo(&mut a)
        w.*.* = b
    }
}
```

```error
test.met:9:21: reference escaping its allocation scope (via deref assignment)
            mut a = 99
            mut b = Foo(&mut a)
                        ^^^^^^
            w.*.* = b
    trace:
      test.met:9:21: borrowed here
                mut b = Foo(&mut a)
                            ^^^^^^
      test.met:9:9: stored into `b` here
                mut b = Foo(&mut a)
                ^^^^^^^^^^^^^^^^^^^
      test.met:10:9: escapes here
                w.*.* = b
                ^^^^^^^^^
```

**deref assign through a ref held in a field escapes**

```metall
{
    struct Foo { one &mut &Int }
    mut x = 12742
    mut y = &x
    mut z = Foo(&mut y)
    {
        mut w = 99
        z.one.* = &w
    }
}
```

```error
test.met:8:19: reference escaping its allocation scope (via deref assignment)
            mut w = 99
            z.one.* = &w
                      ^^
        }
```

## A reference stored into a field or an element must outlive the variable

**field write escapes**

```metall
{
    struct Foo { one &Int }
    mut x = 123
    mut y = Foo(&x)
    {
        mut z = 456
        y.one = &z
    }
}
```

```error
test.met:7:17: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 456
            y.one = &z
                    ^^
        }
```

**valid field write**

```metall
{
    struct Foo { one &Int }
    mut x = 123
    mut y = 456
    mut z = Foo(&x)
    z.one = &y
}
```

```error
```

**writing another field afterwards does not undo the escape**

```metall
{
    struct Foo {
        one Str
        two &Int
    }
    mut x = 12742
    mut y = Foo("hello", &x)
    {
        mut z = 99
        y.two = &z
        y.one = "bye"
    }
}
```

```error
test.met:10:17: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            y.two = &z
                    ^^
            y.one = "bye"
```

**index field write escapes**

```metall
{
    struct Wrapper { one &Int }
    mut x = 123
    mut y = [Wrapper(&x)]
    {
        mut z = 456
        y[0].one = &z
    }
}
```

```error
test.met:7:20: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 456
            y[0].one = &z
                       ^^
        }
```

**valid index field write**

```metall
{
    struct Wrapper { one &Int }
    mut x = 123
    mut y = 456
    mut z = [Wrapper(&x)]
    z[0].one = &y
}
```

```error
```

**field index write escape**

```metall
{
    struct Foo { one [1]&mut Int }
    mut x = 123
    mut y = Foo([&mut x])
    {
        mut z = 456
        y.one[0] = &mut z
    }
}
```

```error
test.met:7:20: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 456
            y.one[0] = &mut z
                       ^^^^^^
        }
```

**valid field index write**

```metall
{
    struct Foo { one [1]&mut Int }
    mut x = 123
    mut y = 456
    mut z = Foo([&mut x])
    z.one[0] = &mut y
}
```

```error
```

## A function cannot return a reference to its own locals

**ref to local as the function's result**

```metall
{
    fun foo() &Int {
        mut x = 42
        &x
    }
}
```

```error
test.met:4:9: reference escaping its allocation scope (via block result)
            mut x = 42
            &x
            ^^
        }
```

**ref to local in a `return`**

```metall
{
    fun foo() &Int {
        mut x = 42
        return &x
    }
}
```

```error
test.met:4:16: reference escaping its allocation scope (via return)
            mut x = 42
            return &x
                   ^^
        }
```

**escape via return in if branch**

```metall
{
    fun foo(a &Int) &Int {
        mut x = 42
        if true { return &x }
        a
    }
}
```

```error
test.met:4:26: reference escaping its allocation scope (via return)
            mut x = 42
            if true { return &x }
                             ^^
            a
```

**return ref to reassigned local**

```metall
{
    fun foo(a &Int) &Int {
        mut x = 1
        x = a.*
        &x
    }
    let y = 42
    let r = foo(&y)
}
```

```error
test.met:5:9: reference escaping its allocation scope (via block result)
            x = a.*
            &x
            ^^
        }
```

**return ref to a local reassigned from the caller's struct**

```metall
{
    struct Foo { @myalloc Arena }
    fun foo(a &Foo) &Foo {
        let @youralloc = Arena()
        mut x = Foo(@youralloc)
        x = a.*
        &x
    }
    let @myalloc = Arena()
    let x = Foo(@myalloc)
    let r = foo(&x)
}
```

```error
test.met:7:9: reference escaping its allocation scope (via block result)
            x = a.*
            &x
            ^^
        }
```

**ref into a slice parameter does not escape**

A slice carries a pointer to its data, which the caller owns, so a reference into
a slice parameter is bounded by the caller and may be returned.

```metall
{
    fun first_ref(s []Int) &Int { &s[0] }
}
```

```error
```

**ref into an array parameter escapes**

An array parameter is passed by value, so its elements live in the callee's copy.
A reference into them cannot outlive the call.

```metall
{
    fun first_ref(a [3]Int) &Int { &a[0] }
}
```

```error
test.met:2:36: reference escaping its allocation scope (via block result)
    {
        fun first_ref(a [3]Int) &Int { &a[0] }
                                       ^^^^^
    }
```

## A reference to a field or an element points into the variable

**ref of field escapes**

```metall
{
    struct Foo { one Int }
    let y = {
        mut x = Foo(42)
        &x.one
    }
}
```

```error
test.met:5:9: reference escaping its allocation scope (via block result)
            mut x = Foo(42)
            &x.one
            ^^^^^^
        }
```

**ref of nested field escapes**

```metall
{
    struct Bar { one Int }
    struct Foo { bar Bar }
    let y = {
        mut x = Foo(Bar(1))
        &x.bar.one
    }
}
```

```error
test.met:6:9: reference escaping its allocation scope (via block result)
            mut x = Foo(Bar(1))
            &x.bar.one
            ^^^^^^^^^^
        }
```

**ref of index escapes**

```metall
{
    let y = {
        let @a = Arena()
        let x = @a.slice.<Int>(5, 0)
        &x[0]
    }
}
```

```error
test.met:5:9: reference escaping its allocation scope (via block result)
            let x = @a.slice.<Int>(5, 0)
            &x[0]
            ^^^^^
        }
    trace:
      test.met:3:18: arena created here
                let @a = Arena()
                         ^^^^^^^
      test.met:3:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:4:9: stored into `x` here
                let x = @a.slice.<Int>(5, 0)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: escapes here
                &x[0]
                ^^^^^
```

## A reference that a call hands back borrows the argument

**a ref passed through a call still points at the local**

```metall
{
    fun identity(a &Int) &Int { a }
    let x = {
        mut y = 42
        identity(&y)
    }
    x
}
```

```error
test.met:5:18: reference escaping its allocation scope (via block result)
            mut y = 42
            identity(&y)
                     ^^
        }
```

**a ref passed through two calls still points at the local**

```metall
{
    fun identity(a &Int) &Int { a }
    fun foo(a &Int) &Int { identity(a) }
    let x = {
        mut y = 42
        foo(&y)
    }
    x
}
```

```error
test.met:6:13: reference escaping its allocation scope (via block result)
            mut y = 42
            foo(&y)
                ^^
        }
```

**a struct a call builds around a ref still points at the local**

```metall
{
    struct Wrapper { one &Int }
    fun foo(a &Int) Wrapper { Wrapper(a) }
    let x = {
        mut y = 42
        foo(&y)
    }
    x
}
```

```error
test.met:6:13: reference escaping its allocation scope (via block result)
            mut y = 42
            foo(&y)
                ^^
        }
```

**a ref passed through a method call still points at the local**

```metall
{
    struct Foo { }
    fun Foo.escape(f Foo, a &Int) &Int { a }
    fun bar(t Foo) &Int {
        mut a = 42
        t.escape(&a)
    }
    let r = {
        mut f = Foo()
        bar(f)
    }
    r
}
```

```error
test.met:6:18: reference escaping its allocation scope (via block result)
            mut a = 42
            t.escape(&a)
                     ^^
        }
```

**call with mixed-scope refs escapes**

```metall
{
    fun foo(a &Int, b &Int) &Int { if true { a } else { b } }
    mut x = 42
    let y = {
        mut z = 99
        foo(&x, &z)
    }
}
```

```error
test.met:6:17: reference escaping its allocation scope (via block result)
            mut z = 99
            foo(&x, &z)
                    ^^
        }
```

**valid call with same-scope refs**

```metall
{
    fun foo(a &Int, b &Int) &Int { if true { a } else { b } }
    let x = 42
    let y = 99
    let z = foo(&x, &y)
}
```

```error
```

**a reborrow returned through a function names the whole argument**

`&r.*` points at exactly the storage `r` points at, so `reborrow(&y)` hands back
a reference to `y`, which cannot leave `leak`.

```metall
{
    fun reborrow(r &Int) &Int { &r.* }
    fun leak() &Int {
        mut y = 2
        reborrow(&y)
    }
}
```

```error
test.met:5:18: reference escaping its allocation scope (via block result)
            mut y = 2
            reborrow(&y)
                     ^^
        }
```

**a param returned only from an early return still borrows the argument**

`pick` hands back `r` only when `c` is true. That path is enough: the result of
`pick(&y, safe, true)` may borrow `y`, so returning it out of `leak` escapes.

```metall
{
    fun pick(r &Int, fb &Int, c Bool) &Int {
        if c {
            return r
        }
        fb
    }
    fun leak(safe &Int) &Int {
        mut y = 2
        pick(&y, safe, true)
    }
}
```

```error
test.met:10:14: reference escaping its allocation scope (via block result)
            mut y = 2
            pick(&y, safe, true)
                 ^^
        }
```

## A value that holds a reference lives no longer than what the reference points at

**struct construction ref escapes**

```metall
{
    struct Wrapper { one &Int }
    let x = {
        mut y = 42
        mut z = Wrapper(&y)
        z
    }
    x
}
```

```error
test.met:5:25: reference escaping its allocation scope (via block result)
            mut y = 42
            mut z = Wrapper(&y)
                            ^^
            z
    trace:
      test.met:5:25: borrowed here
                mut z = Wrapper(&y)
                                ^^
      test.met:5:9: stored into `z` here
                mut z = Wrapper(&y)
                ^^^^^^^^^^^^^^^^^^^
      test.met:6:9: escapes here
                z
                ^
```

**nested struct construction ref escapes**

```metall
{
    struct Foo { one &Int }
    struct Bar { one Foo }
    let x = {
        mut y = 42
        Bar(Foo(&y))
    }
    x
}
```

```error
test.met:6:17: reference escaping its allocation scope (via block result)
            mut y = 42
            Bar(Foo(&y))
                    ^^
        }
```

**a ref field read out of a block carries the struct's borrow with it**

```metall
{
    struct Wrapper { one &Int }
    let x = {
        mut y = 42
        mut z = Wrapper(&y)
        z.one
    }
    x
}
```

```error
test.met:5:25: reference escaping its allocation scope (via block result)
            mut y = 42
            mut z = Wrapper(&y)
                            ^^
            z.one
    trace:
      test.met:5:25: borrowed here
                mut z = Wrapper(&y)
                                ^^
      test.met:5:9: stored into `z` here
                mut z = Wrapper(&y)
                ^^^^^^^^^^^^^^^^^^^
      test.met:6:9: escapes here
                z.one
                ^^^^^
```

**a ref field read through a reference to the struct still carries the borrow**

```metall
{
    struct Wrapper { one &Int }
    let x = {
        mut y = 42
        mut z = Wrapper(&y)
        mut w = &z
        w.one
    }
    x
}
```

```error
test.met:5:25: reference escaping its allocation scope (via block result)
            mut y = 42
            mut z = Wrapper(&y)
                            ^^
            mut w = &z
    trace:
      test.met:5:25: borrowed here
                mut z = Wrapper(&y)
                                ^^
      test.met:5:9: stored into `z` here
                mut z = Wrapper(&y)
                ^^^^^^^^^^^^^^^^^^^
      test.met:6:9: stored into `w` here
                mut w = &z
                ^^^^^^^^^^
      test.met:7:9: escapes here
                w.one
                ^^^^^
```

**a ref field two structs deep still carries the borrow**

```metall
{
    struct Foo { one &Int }
    struct Bar { one Foo }
    let x = {
        mut y = 42
        mut z = Bar(Foo(&y))
        mut w = &z
        w.one.one
    }
    x
}
```

```error
test.met:6:25: reference escaping its allocation scope (via block result)
            mut y = 42
            mut z = Bar(Foo(&y))
                            ^^
            mut w = &z
    trace:
      test.met:6:25: borrowed here
                mut z = Bar(Foo(&y))
                                ^^
      test.met:6:9: stored into `z` here
                mut z = Bar(Foo(&y))
                ^^^^^^^^^^^^^^^^^^^^
      test.met:7:9: stored into `w` here
                mut w = &z
                ^^^^^^^^^^
      test.met:8:9: escapes here
                w.one.one
                ^^^^^^^^^
```

**reassigning an outer struct with a ref to a block local escapes**

```metall
{
    struct Wrapper { one &Int }
    mut x = 1
    mut y = Wrapper(&x)
    let z = {
        mut w = 42
        y = Wrapper(&w)
        y.one
    }
}
```

```error
test.met:7:21: reference escaping its allocation scope (via mutation of outer variable)
            mut w = 42
            y = Wrapper(&w)
                        ^^
            y.one
```

**array literal ref escapes**

```metall
{
    let x = {
        mut y = 42
        mut z = [&y]
        z
    }
    x
}
```

```error
test.met:4:18: reference escaping its allocation scope (via block result)
            mut y = 42
            mut z = [&y]
                     ^^
            z
    trace:
      test.met:4:18: borrowed here
                mut z = [&y]
                         ^^
      test.met:4:9: stored into `z` here
                mut z = [&y]
                ^^^^^^^^^^^^
      test.met:5:9: escapes here
                z
                ^
```

**valid array literal ref**

```metall
{
    let x = 42
    let y = [&x]
}
```

```error
```

**array fill carrying a borrow escapes**

`[N of &y]` copies the borrow into every element, so the array carries `y`'s
borrow and cannot outlive it.

```metall
let x = {
    mut y = 123
    [2 of &y]
}
```

```error
test.met:3:11: reference escaping its allocation scope (via block result)
        mut y = 123
        [2 of &y]
              ^^
    }
```

## What an arena allocates lives as long as the arena

**heap alloc escapes**

```metall
{
    struct Foo { one Str }
    let x = {
        let @myalloc = Arena()
        @myalloc.new.<Foo>(Foo("hello"))
    }
    x
}
```

```error
test.met:5:9: reference escaping its allocation scope (via block result)
            let @myalloc = Arena()
            @myalloc.new.<Foo>(Foo("hello"))
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:4:24: arena created here
                let @myalloc = Arena()
                               ^^^^^^^
      test.met:4:9: stored into `@myalloc` here
                let @myalloc = Arena()
                ^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: escapes here
                @myalloc.new.<Foo>(Foo("hello"))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**heap alloc slice escapes**

```metall
{
    let x = {
        let @myalloc = Arena()
        unsafe @myalloc.slice_uninit.<Int>(5)
    }
    x
}
```

```error
test.met:4:16: reference escaping its allocation scope (via block result)
            let @myalloc = Arena()
            unsafe @myalloc.slice_uninit.<Int>(5)
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:3:24: arena created here
                let @myalloc = Arena()
                               ^^^^^^^
      test.met:3:9: stored into `@myalloc` here
                let @myalloc = Arena()
                ^^^^^^^^^^^^^^^^^^^^^^
      test.met:4:16: escapes here
                unsafe @myalloc.slice_uninit.<Int>(5)
                       ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**heap alloc from an inner arena escapes beside an unused outer arena**

```metall
{
    struct Foo { one Str }
    let @youralloc = Arena()
    let x = {
        let @myalloc = Arena()
        @myalloc.new.<Foo>(Foo("hello"))
    }
    x
}
```

```error
test.met:6:9: reference escaping its allocation scope (via block result)
            let @myalloc = Arena()
            @myalloc.new.<Foo>(Foo("hello"))
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:5:24: arena created here
                let @myalloc = Arena()
                               ^^^^^^^
      test.met:5:9: stored into `@myalloc` here
                let @myalloc = Arena()
                ^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:9: escapes here
                @myalloc.new.<Foo>(Foo("hello"))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**valid heap alloc through param**

```metall
{
    struct Foo { one Str }
    fun foo(@a Arena) &Foo { @a.new.<Foo>(Foo("hello")) }
    let @a = Arena()
    let x = foo(@a)
}
```

```error
```

**aliased inner allocator heap alloc escapes**

`@alias` names the same arena as `@inner`, so a value allocated through it dies
with `@inner` and cannot reach the outer binding `x`.

```metall
{
    struct Foo { one Str }
    let @outer = Arena()
    let x = {
        let @inner = Arena()
        let @alias = @inner
        @alias.new.<Foo>(Foo("hello"))
    }
}
```

```error
test.met:7:9: reference escaping its allocation scope (via block result)
            let @alias = @inner
            @alias.new.<Foo>(Foo("hello"))
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:5:22: arena created here
                let @inner = Arena()
                             ^^^^^^^
      test.met:5:9: stored into `@inner` here
                let @inner = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:6:9: stored into `@alias` here
                let @alias = @inner
                ^^^^^^^^^^^^^^^^^^^
      test.met:7:9: escapes here
                @alias.new.<Foo>(Foo("hello"))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**aliased outer allocator heap alloc valid**

`@alias` names `@outer`, so the value lives as long as `@outer` and may reach
the outer binding `x`.

```metall
{
    struct Foo { one Str }
    let @outer = Arena()
    let x = {
        let @alias = @outer
        @alias.new.<Foo>(Foo("hello"))
    }
}
```

```error
```

**aliased param allocator heap alloc valid**

`@b` names the caller's arena `@a`, so a value allocated through it outlives the
call and may be returned.

```metall
{
    struct Foo { one Str }
    fun foo(@a Arena) &Foo {
        let @b = @a
        @b.new.<Foo>(Foo("hello"))
    }
    let @a = Arena()
    let x = foo(@a)
}
```

```error
```

**heap alloc escapes under another name and through a call**

```metall
{
    struct Foo { one Str }
    fun foo(@a Arena) &Foo { @a.new.<Foo>(Foo("hello")) }
    fun identity(a &Foo) &Foo { a }
    let x = {
        let @a = Arena()
        let y = foo(@a)
        let z = y
        identity(z)
    }
    x
}
```

```error
test.met:9:9: reference escaping its allocation scope (via block result)
            let z = y
            identity(z)
            ^^^^^^^^^^^
        }
    trace:
      test.met:6:18: arena created here
                let @a = Arena()
                         ^^^^^^^
      test.met:6:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:7:21: passed to `test.__stmt.foo` here
                let y = foo(@a)
                            ^^
      test.met:7:17: returned from `test.__stmt.foo` here
                let y = foo(@a)
                        ^^^^^^^
      ... 2 more steps
      test.met:9:18: passed to `test.__stmt.identity` here
                identity(z)
                         ^
      test.met:9:9: returned from `test.__stmt.identity` here
                identity(z)
                ^^^^^^^^^^^
      test.met:9:9: escapes here
                identity(z)
                ^^^^^^^^^^^
```

**heap alloc call escape**

```metall
{
    struct Foo { one Str }
    fun foo(@a Arena) &Foo { @a.new.<Foo>(Foo("hello")) }
    let x = {
        let @youralloc = Arena()
        foo(@youralloc)
    }
    x
}
```

```error
test.met:6:9: reference escaping its allocation scope (via block result)
            let @youralloc = Arena()
            foo(@youralloc)
            ^^^^^^^^^^^^^^^
        }
    trace:
      test.met:5:26: arena created here
                let @youralloc = Arena()
                                 ^^^^^^^
      test.met:5:9: stored into `@youralloc` here
                let @youralloc = Arena()
                ^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:13: passed to `test.__stmt.foo` here
                foo(@youralloc)
                    ^^^^^^^^^^
      test.met:6:9: returned from `test.__stmt.foo` here
                foo(@youralloc)
                ^^^^^^^^^^^^^^^
      test.met:6:9: escapes here
                foo(@youralloc)
                ^^^^^^^^^^^^^^^
```

**allocator field escape**

```metall
{
    struct Foo { one Str }
    struct Bar { @myalloc Arena }
    fun foo(a Bar) &Foo {
        a.@myalloc.new.<Foo>(Foo("hello"))
    }
    let x = {
        let @myalloc = Arena()
        let y = Bar(@myalloc)
        foo(y)
    }
    x
}
```

```error
test.met:10:9: reference escaping its allocation scope (via block result)
            let y = Bar(@myalloc)
            foo(y)
            ^^^^^^
        }
    trace:
      test.met:8:24: arena created here
                let @myalloc = Arena()
                               ^^^^^^^
      test.met:8:9: stored into `@myalloc` here
                let @myalloc = Arena()
                ^^^^^^^^^^^^^^^^^^^^^^
      test.met:9:9: stored into `y` here
                let y = Bar(@myalloc)
                ^^^^^^^^^^^^^^^^^^^^^
      test.met:10:13: passed to `test.__stmt.foo` here
                foo(y)
                    ^
      test.met:10:9: returned from `test.__stmt.foo` here
                foo(y)
                ^^^^^^
      test.met:10:9: escapes here
                foo(y)
                ^^^^^^
```

**valid struct allocator**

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

**nested allocator escape**

```metall
{
    struct Foo { one Str }
    struct Bar { @myalloc Arena }
    struct Baz { one Bar }
    fun foo(a Baz) &Foo {
        a.one.@myalloc.new.<Foo>(Foo("hello"))
    }
    let x = {
        let @myalloc = Arena()
        let y = Baz(Bar(@myalloc))
        foo(y)
    }
    x
}
```

```error
test.met:11:9: reference escaping its allocation scope (via block result)
            let y = Baz(Bar(@myalloc))
            foo(y)
            ^^^^^^
        }
    trace:
      test.met:9:24: arena created here
                let @myalloc = Arena()
                               ^^^^^^^
      test.met:9:9: stored into `@myalloc` here
                let @myalloc = Arena()
                ^^^^^^^^^^^^^^^^^^^^^^
      test.met:10:9: stored into `y` here
                let y = Baz(Bar(@myalloc))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:13: passed to `test.__stmt.foo` here
                foo(y)
                    ^
      test.met:11:9: returned from `test.__stmt.foo` here
                foo(y)
                ^^^^^^
      test.met:11:9: escapes here
                foo(y)
                ^^^^^^
```

**a slice allocated from `Int` arguments points only into its arena**

```metall
{
    struct W { data []Int }
    fun alloc_ints(@a Arena, n Int, default Int) []mut Int {
        @a.slice.<Int>(n, default)
    }
    fun alloc_ws(@a Arena, n Int, default W) []mut W {
        @a.slice.<W>(n, default)
    }
    fun process(items []Int) void {
        let @a = Arena()
        let buf = alloc_ws(@a, items.len, W([0][0..0]))
        for i in 0..items.len {
            buf[i] = W(alloc_ints(@a, 1, items[i]))
        }
    }
    process([1, 2, 3][..])
}
```

```error
```

## What is stored in an arena must outlive the arena

**arena slice filled with a block-local ref escapes**

```metall
{
    let @a = Arena()
    let x = {
        mut local = 123
        @a.slice.<&Int>(3, &local)
    }
}
```

```error
test.met:5:28: reference escaping its allocation scope (via arena allocation)
            mut local = 123
            @a.slice.<&Int>(3, &local)
                               ^^^^^^
        }
```

**arena slice filled with a struct holding a block-local ref escapes**

```metall
{
    struct Wrapper { one &Int }
    let @a = Arena()
    let x = {
        mut local = 123
        @a.slice.<Wrapper>(3, Wrapper(&local))
    }
}
```

```error
test.met:6:39: reference escaping its allocation scope (via arena allocation)
            mut local = 123
            @a.slice.<Wrapper>(3, Wrapper(&local))
                                          ^^^^^^
        }
```

**an argument embedded into an arena box keeps its whole borrow**

`boxed` puts `p` inside the box it hands back, so the result reaches everything
`p` reaches. Putting a value into a box is not the same as reading one out of a
box, and none of the argument's borrow may be dropped on the way in.

```metall
{
    struct Box { p &Int }
    fun boxed(p &Int, @a Arena) &Box {
        @a.new.<Box>(Box(p))
    }
    fun leak(@a Arena) void {
        let b = {
            mut y = 2
            boxed(&y, @a)
        }
    }
}
```

```error
test.met:9:19: reference escaping its allocation scope (via mutation of outer variable)
                mut y = 2
                boxed(&y, @a)
                      ^^
            }
    trace:
      test.met:9:19: borrowed here
                    boxed(&y, @a)
                          ^^
      test.met:9:19: passed to `test.__stmt.boxed` here
                    boxed(&y, @a)
                          ^^
      test.met:4:9: stored into an arena allocation here
                @a.new.<Box>(Box(p))
                ^^^^^^^^^^^^^^^^^^^^
      test.met:9:13: escapes here
                    boxed(&y, @a)
                    ^^^^^^^^^^^^^
```

**what one holder in an arena stores is not found through another holder in the same arena**

`short` is stored into the memory of `one`. The two holders share `@a`, but an
arena is not a place that a value is stored in. `two` still holds only `long`,
which outlives `keep`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell {
    data PtrMut<&Int>
    @a Arena
}

struct Holder { cell &mut Cell }

fun Holder.new(v &Int, @a Arena) Holder {
    let data = ffi.slice_ptr_mut.<&Int>(@a.slice.<&Int>(1, v))
    Holder(@a.new(Cell(data, @a)))
}

fun Holder.set(h &Holder, v &Int) void {
    unsafe h.cell.data.write(v)
}

fun Holder.get(h &Holder) &Int {
    unsafe h.cell.data.read()
}

fun main() void {
    let long = 1
    mut keep = &long
    {
        let short = 2
        let @a = Arena()
        let one = Holder.new(&long, @a)
        let two = Holder.new(&long, @a)
        one.set(&short)
        two.set(&long)
        keep = two.get()
    }
}
```

```error
```

**reading a short-lived value back from the holder that stores it is an error**

This is the same program, but `keep` gets what `one` holds. That is `short`, and
it dies with the block.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell {
    data PtrMut<&Int>
    @a Arena
}

struct Holder { cell &mut Cell }

fun Holder.new(v &Int, @a Arena) Holder {
    let data = ffi.slice_ptr_mut.<&Int>(@a.slice.<&Int>(1, v))
    Holder(@a.new(Cell(data, @a)))
}

fun Holder.set(h &Holder, v &Int) void {
    unsafe h.cell.data.write(v)
}

fun Holder.get(h &Holder) &Int {
    unsafe h.cell.data.read()
}

fun main() void {
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let @a = Arena()
        let one = Holder.new(&long, @a)
        let two = Holder.new(&long, @a)
        one.set(&short)
        two.set(&long)
        keep = one.get()
    }
}
```

```error
test.met:32:17: reference escaping its allocation scope (via mutation of outer variable)
            let two = Holder.new(&long, @a)
            one.set(&short)
                    ^^^^^^
            two.set(&long)
    trace:
      test.met:32:17: borrowed here
                one.set(&short)
                        ^^^^^^
      test.met:32:17: passed to `main.Holder.set` here
                one.set(&short)
                        ^^^^^^
      test.met:17:12: stored into `h` here
            unsafe h.cell.data.write(v)
                   ^^^^^^^^^^^^^^^^^^^^
      test.met:29:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      ... 5 more steps
      test.met:34:16: passed to `main.Holder.get` here
                keep = one.get()
                       ^^^
      test.met:34:16: returned from `main.Holder.get` here
                keep = one.get()
                       ^^^^^^^^^
      test.met:34:9: escapes here
                keep = one.get()
                ^^^^^^^^^^^^^^^^
```

## What a sub-arena allocates lives as long as the parent

`let @sub = @a.arena()` creates an arena inside `@a`. The parent `@a` frees it,
so memory allocated through `@sub` lives exactly as long as memory allocated
through `@a`. The block of the `let @sub` frees nothing.

**a reference into a sub-arena may be stored in memory of the parent**

```metall module
struct Node {
    r &Int
}

fun main() void {
    let @a = Arena()
    let one = @a.new(1)
    let node = @a.new(Node(one))
    let @sub = @a.arena()
    node.r = @sub.new(2)
}
```

```error
```

**a reference into the parent may be stored in memory of a sub-arena**

```metall module
struct Node {
    r &Int
}

fun main() void {
    let @a = Arena()
    let @sub = @a.arena()
    let node = @sub.new(Node(@a.new(1)))
}
```

```error
```

**memory of a sub-arena may leave the block that names the sub-arena**

```metall module
fun main() void {
    let @a = Arena()
    let x = {
        let @sub = @a.arena()
        @sub.new(1)
    }
}
```

```error
```

**memory of a sub-arena cannot leave the block that created the parent**

```metall module
fun main() void {
    let x = {
        let @a = Arena()
        let @sub = @a.arena()
        @sub.new(1)
    }
}
```

```error
test.met:5:9: reference escaping its allocation scope (via block result)
            let @sub = @a.arena()
            @sub.new(1)
            ^^^^^^^^^^^
        }
    trace:
      test.met:3:18: arena created here
                let @a = Arena()
                         ^^^^^^^
      test.met:3:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:4:9: stored into `@sub` here
                let @sub = @a.arena()
                ^^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: escapes here
                @sub.new(1)
                ^^^^^^^^^^^
```

**a reference to a local of an inner block cannot be stored in a sub-arena of an outer arena**

`@sub` is named in the inner block, but its memory lives as long as `@a`.

```metall module
struct Node {
    r &Int
}

fun main() void {
    let @a = Arena()
    {
        mut one = 1
        let @sub = @a.arena()
        let node = @sub.new(Node(&one))
    }
}
```

```error
test.met:10:34: reference escaping its allocation scope (via arena allocation)
            let @sub = @a.arena()
            let node = @sub.new(Node(&one))
                                     ^^^^
        }
```

**memory of a sub-arena of a parameter may be returned**

```metall module
fun make(@a Arena) &mut Int {
    let @sub = @a.arena()
    @sub.new(1)
}

fun main() void {
    let @a = Arena()
    let x = make(@a)
}
```

```error
```

**what a function allocated in a sub-arena of its parameter cannot leave the block of the arena it was handed**

```metall module
fun make(@a Arena) &mut Int {
    let @sub = @a.arena()
    @sub.new(1)
}

fun main() void {
    let x = {
        let @a = Arena()
        make(@a)
    }
}
```

```error
test.met:9:9: reference escaping its allocation scope (via block result)
            let @a = Arena()
            make(@a)
            ^^^^^^^^
        }
    trace:
      test.met:8:18: arena created here
                let @a = Arena()
                         ^^^^^^^
      test.met:8:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:9:14: passed to `main.make` here
                make(@a)
                     ^^
      test.met:9:9: returned from `main.make` here
                make(@a)
                ^^^^^^^^
      test.met:9:9: escapes here
                make(@a)
                ^^^^^^^^
```

**memory of a sub-arena that is created in a loop may leave the loop**

```metall module
fun main() void {
    let @a = Arena()
    mut last = @a.new(0)
    for i in 0..3 {
        let @sub = @a.arena()
        last = @sub.new(i)
    }
}
```

```error
```

**memory of a sub-arena cannot leave the loop that creates the parent**

```metall module
fun main() void {
    let zero = 0
    mut last = &zero
    for i in 0..3 {
        let @a = Arena()
        let @sub = @a.arena()
        last = @sub.new(i)
    }
}
```

```error
test.met:7:9: reference escaping its allocation scope (via mutation of outer variable)
            let @sub = @a.arena()
            last = @sub.new(i)
            ^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:5:18: arena created here
                let @a = Arena()
                         ^^^^^^^
      test.met:5:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:6:9: stored into `@sub` here
                let @sub = @a.arena()
                ^^^^^^^^^^^^^^^^^^^^^
      test.met:7:9: escapes here
                last = @sub.new(i)
                ^^^^^^^^^^^^^^^^^^
```

**memory of a nested sub-arena may be returned when the outermost arena is a parameter**

```metall module
fun make(@a Arena) &mut Int {
    let @sub = @a.arena()
    let @nested = @sub.arena()
    @nested.new(1)
}

fun main() void {}
```

```error
```

**memory of a nested sub-arena cannot leave the block that created the outermost arena**

```metall module
fun make() &mut Int {
    let @a = Arena()
    let @sub = @a.arena()
    let @nested = @sub.arena()
    @nested.new(1)
}

fun main() void {}
```

```error
test.met:5:5: reference escaping its allocation scope (via block result)
        let @nested = @sub.arena()
        @nested.new(1)
        ^^^^^^^^^^^^^^
    }
    trace:
      test.met:2:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:2:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:3:5: stored into `@sub` here
            let @sub = @a.arena()
            ^^^^^^^^^^^^^^^^^^^^^
      test.met:4:5: stored into `@nested` here
            let @nested = @sub.arena()
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:5: escapes here
            @nested.new(1)
            ^^^^^^^^^^^^^^
```

**a loop may replace an arena handle by a sub-arena of itself**

Every iteration nests one level deeper. All of the memory lives as long as `@a`.

```metall module
struct Holder {
    n &Int
    @a Arena
}

fun main() void {
    let @a = Arena()
    mut h = Holder(@a.new(0), @a)
    for i in 0..3 {
        let @sub = h.@a.arena()
        h.@a = @sub
        h.n = h.@a.new(i)
    }
}
```

```error
```

**a struct in the parent may keep a sub-arena and allocate through it later**

```metall module
struct Counter {
    n &mut Int
    @a Arena
}

fun Counter.new(@a Arena) &mut Counter {
    let @sub = @a.arena()
    @a.new(Counter(@sub.new(0), @sub))
}

fun Counter.replace(c &mut Counter, n Int) void {
    c.n = c.@a.new(n)
}

fun main() void {
    let @a = Arena()
    let c = Counter.new(@a)
    c.replace(1)
}
```

```error
```

**a struct that keeps a sub-arena cannot leave the block that created the parent**

```metall module
struct Holder {
    @a Arena
}

fun main() void {
    let h = {
        let @a = Arena()
        let @sub = @a.arena()
        Holder(@sub)
    }
}
```

```error
test.met:9:9: reference escaping its allocation scope (via block result)
            let @sub = @a.arena()
            Holder(@sub)
            ^^^^^^^^^^^^
        }
    trace:
      test.met:7:18: arena created here
                let @a = Arena()
                         ^^^^^^^
      test.met:7:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:8:9: stored into `@sub` here
                let @sub = @a.arena()
                ^^^^^^^^^^^^^^^^^^^^^
      test.met:9:9: escapes here
                Holder(@sub)
                ^^^^^^^^^^^^
```

## Slices of array literals

**constant array literal subslice can be returned**

```metall
fun foo() []U8 {
    [U8(1), 2, 3][..]
}
```

```error
```

**slice into a const array literal does not escape**

An array literal of constants lives as long as the program, so a slice of it
stays valid after the function returns.

```metall
fun lut() []Int {
    [10, 20, 30][..]
}
```

```error
```

**a `mut` binding of an immutable slice can be returned**

The written `[]Int` says nothing ever writes through `s`, so the array stays
the shared constant one, and the slice outlives the function like any other
slice of it. Rebinding `s` is all `mut` buys here.

```metall
fun foo() []Int {
    mut s []Int = [1, 2, 3][..]
    s
}
```

```error
```

**a `mut` binding assigned a slice of a local array cannot be returned**

What the declaration gave `s` says nothing about what is stored into it
later. The slice of `local` ends with the function, and the assignment is
where that is reported.

```metall
fun foo() []Int {
    mut s []Int = [1, 2, 3][..]
    mut local = [4, 5, 6]
    s = local[..]
    s
}
```

```error
test.met:4:9: reference escaping its allocation scope (via block result)
        mut local = [4, 5, 6]
        s = local[..]
            ^^^^^^^^^
        s
    trace:
      test.met:4:5: stored into `s` here
            s = local[..]
            ^^^^^^^^^^^^^
      test.met:5:5: escapes here
            s
            ^
```

**a `[]mut Int` slice of an array literal cannot be returned**

`[]mut Int` says writes reach the array, so it lives in `s` and ends with
the function.

```metall
fun foo() []mut Int {
    mut s []mut Int = [1, 2, 3][..]
    s
}
```

```error
test.met:2:23: reference escaping its allocation scope (via block result)
    fun foo() []mut Int {
        mut s []mut Int = [1, 2, 3][..]
                          ^^^^^^^^^^^^^
        s
    trace:
      test.met:2:5: stored into `s` here
            mut s []mut Int = [1, 2, 3][..]
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:5: escapes here
            s
            ^
```

**slice into a runtime array literal escapes**

A runtime-valued array literal is a fresh stack array, so a slice into it cannot
outlive the function.

```metall
fun mk(a Int, b Int) []Int {
    [a, b][..]
}
```

```error
test.met:2:5: reference escaping its allocation scope (via block result)
    fun mk(a Int, b Int) []Int {
        [a, b][..]
        ^^^^^^^^^^
    }
```

**slice into an array of local bindings escapes**

A local `let` is not a compile-time constant (it may hold a runtime value), so its
array is a fresh stack array.

```metall
fun span() []Int {
    let lo = 1
    let hi = 9
    [lo, hi][..]
}
```

```error
test.met:4:5: reference escaping its allocation scope (via block result)
        let hi = 9
        [lo, hi][..]
        ^^^^^^^^^^^^
    }
```

The self-hosted compiler knows the values of `lo` and `hi`, so the array is in the binary and never dies.

```error:self-host
```

**slice into an array of module constants does not escape**

`lo` and `hi` are module-level constants, so the array built from them lives as
long as the program, like one written from literals.

```metall module
let lo = 1
let hi = 9
fun span() []Int {
    [lo, hi][..]
}
```

```error
```

**array construction subslice cannot escape its scope**

A `[N of v]` array is a fresh stack value, so a slice of it cannot outlive the
block that built it. An array literal of constants is different. It lives as
long as the program.

```metall
let x = {
    [3 of Int(0)][..]
}
```

```error
test.met:2:5: reference escaping its allocation scope (via block result)
    let x = {
        [3 of Int(0)][..]
        ^^^^^^^^^^^^^^^^^
    }
```

The self-hosted compiler knows all elements of the array, so the array is in the binary and never dies.

```error:self-host
```

## A subslice lives as long as what it was cut from

**subslice escapes scope**

```metall
{
    let s = {
        mut x = [1, 2, 3, 4, 5]
        x[1..3]
    }
}
```

```error
test.met:4:9: reference escaping its allocation scope (via block result)
            mut x = [1, 2, 3, 4, 5]
            x[1..3]
            ^^^^^^^
        }
```

**valid subslice same scope**

```metall
{
    mut x = [1, 2, 3, 4, 5]
    let s = x[1..3]
    let y = s[0]
}
```

```error
```

**a subslice of an outer array may leave an inner block**

```metall
{
    let x = [1, 2, 3, 4, 5]
    let s = {
        x[1..3]
    }
}
```

```error
```

**a subslice of an outer struct's slice field may leave an inner block**

```metall
{
    struct Wrapper { data []Int }
    let x = [1, 2, 3, 4, 5]
    let w = Wrapper(x[..])
    let s = {
        w.data[1..3]
    }
}
```

```error
```

**a subslice of a byte string literal may leave the block**

```metall
{
    let s = {
        b"test"[0..3]
    }
}
```

```error
```

**a function may return a subslice of its struct argument's slice field**

```metall
{

    struct Wrapper { text []U8 }

    fun Wrapper.as_bytes(w Wrapper) []U8 { w.text }

    fun Wrapper.new(w Wrapper) Wrapper {
        let text = w.as_bytes()
        Wrapper(text[0..text.len])
    }

    let w = Wrapper([U8(1), 2, 3][..])
    let x = Wrapper.new(w)
}
```

```error
```

**ref of subslice element escapes**

```metall
{
    let y = {
        mut x = [1, 2, 3, 4, 5]
        let s = x[1..3]
        &s[0]
    }
}
```

```error
test.met:4:17: reference escaping its allocation scope (via block result)
            mut x = [1, 2, 3, 4, 5]
            let s = x[1..3]
                    ^^^^^^^
            &s[0]
    trace:
      test.met:4:9: stored into `s` here
                let s = x[1..3]
                ^^^^^^^^^^^^^^^
      test.met:5:9: escapes here
                &s[0]
                ^^^^^
```

**a ref into a subslice stored in an outer variable escapes**

```metall
{
    mut outer = 0
    mut r = &outer
    {
        mut x = [1, 2, 3]
        let s = x[0..2]
        r = &s[0]
    }
}
```

```error
test.met:6:17: reference escaping its allocation scope (via mutation of outer variable)
            mut x = [1, 2, 3]
            let s = x[0..2]
                    ^^^^^^^
            r = &s[0]
    trace:
      test.met:6:9: stored into `s` here
                let s = x[0..2]
                ^^^^^^^^^^^^^^^
      test.met:7:9: escapes here
                r = &s[0]
                ^^^^^^^^^
```

## A function that stores one argument into another stores it at the call

**a call that stores one argument into a field of another escapes at the call**

```metall
{
    struct Foo { one &Int }
    fun foo(a &mut Foo, b &Int) void {
        a.one = b
    }
    mut x = 42
    mut y = Foo(&mut x)
    {
        mut z = 99
        foo(&mut y, &z)
    }
}
```

```error
test.met:10:21: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            foo(&mut y, &z)
                        ^^
        }
    trace:
      test.met:10:21: borrowed here
                foo(&mut y, &z)
                            ^^
      test.met:10:21: passed to `test.__stmt.foo` here
                foo(&mut y, &z)
                            ^^
      test.met:4:9: stored into `a` here
                a.one = b
                ^^^^^^^^^
      test.met:10:9: escapes here
                foo(&mut y, &z)
                ^^^^^^^^^^^^^^^
```

**writing a plain value through a `&mut` param is valid**

```metall
{
    fun foo(a &mut Int) void { a.* = 321 }
    mut x = 123
    foo(&mut x)
}
```

```error
```

**a store inside a callee declared after its caller still reaches the call site**

```metall
{
    struct Foo { one &Int }
    fun foo(a &mut Foo, b &Int) void {
        bar(a, b)
    }
    fun bar(a &mut Foo, b &Int) void {
        a.one = b
    }
    mut x = 42
    mut y = Foo(&mut x)
    {
        mut z = 99
        foo(&mut y, &z)
    }
}
```

```error
test.met:13:21: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            foo(&mut y, &z)
                        ^^
        }
    trace:
      test.met:13:21: borrowed here
                foo(&mut y, &z)
                            ^^
      test.met:13:21: passed to `test.__stmt.foo` here
                foo(&mut y, &z)
                            ^^
      test.met:4:16: passed to `test.__stmt.bar` here
                bar(a, b)
                       ^
      test.met:7:9: stored into `a` here
                a.one = b
                ^^^^^^^^^
      test.met:13:9: escapes here
                foo(&mut y, &z)
                ^^^^^^^^^^^^^^^
```

**storing a stack ref into an arena-allocated struct escapes**

```metall
{
    struct Foo { one &Int }
    fun foo(a &mut Foo, b &Int) void { a.one = b }
    let @myalloc = Arena()
    mut x = 1
    let y = @myalloc.new.<Foo>(Foo(&mut x))
    {
        mut z = 99
        foo(y, &z)
    }
}
```

```error
test.met:9:16: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            foo(y, &z)
                   ^^
        }
    trace:
      test.met:9:16: borrowed here
                foo(y, &z)
                       ^^
      test.met:9:16: passed to `test.__stmt.foo` here
                foo(y, &z)
                       ^^
      test.met:3:40: stored into `a` here
            fun foo(a &mut Foo, b &Int) void { a.one = b }
                                               ^^^^^^^^^
      test.met:9:9: escapes here
                foo(y, &z)
                ^^^^^^^^^^
```

**a write through a ref a function handed back reaches the argument**

```metall
{
    struct Foo { one &Int }
    fun identity(a &mut Foo) &mut Foo { a }
    mut x = 42
    mut y = Foo(&mut x)
    {
        mut z = 99
        let w = identity(&mut y)
        w.one = &z
    }
}
```

```error
test.met:9:17: reference escaping its allocation scope (via mutation of outer variable)
            let w = identity(&mut y)
            w.one = &z
                    ^^
        }
```

**a &mut argument produced by a call still receives the store**

`identity(&mut y)` hands back a reference to `y`, so `foo` writes `&z` into `y`
exactly as if `&mut y` stood at the call.

```metall
{
    struct Foo { one &Int }
    fun identity(a &mut Foo) &mut Foo { a }
    fun foo(a &mut Foo, b &Int) void { a.one = b }

    mut x = 12742
    mut y = Foo(&mut x)
    {
        mut z = 99
        foo(identity(&mut y), &z)
    }
}
```

```error
test.met:10:31: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            foo(identity(&mut y), &z)
                                  ^^
        }
    trace:
      test.met:10:31: borrowed here
                foo(identity(&mut y), &z)
                                      ^^
      test.met:10:31: passed to `test.__stmt.foo` here
                foo(identity(&mut y), &z)
                                      ^^
      test.met:4:40: stored into `a` here
            fun foo(a &mut Foo, b &Int) void { a.one = b }
                                               ^^^^^^^^^
      test.met:10:9: escapes here
                foo(identity(&mut y), &z)
                ^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a call that hands back its argument is still the argument it was given**

`pick` returns what it is given, so `pick(&mut y)` is another way to write
`&mut y`. `through_call` and `through_deref` both store `&a` into `y` through
it and then return `y`, although `a` dies with the function.

```metall module
let g = 5

fun set(dst &mut &Int, src &Int) void { dst.* = src }

fun pick(p &mut &Int) &mut &Int { p }

fun through_call() &Int {
    mut a = 1
    mut y = &g
    set(pick(&mut y), &a)
    y
}

fun through_deref() &Int {
    mut a = 1
    mut y = &g
    pick(&mut y).* = &a
    y
}

fun main() void { DebugIntern.print_int(through_call().*) }
```

```error
test.met:10:23: reference escaping its allocation scope (via block result)
        mut y = &g
        set(pick(&mut y), &a)
                          ^^
        y
    trace:
      test.met:10:23: borrowed here
            set(pick(&mut y), &a)
                              ^^
      test.met:10:23: passed to `main.set` here
            set(pick(&mut y), &a)
                              ^^
      test.met:3:41: stored into `dst` here
        fun set(dst &mut &Int, src &Int) void { dst.* = src }
                                                ^^^^^^^^^^^
      test.met:11:5: escapes here
            y
            ^

test.met:17:22: reference escaping its allocation scope (via block result)
        mut y = &g
        pick(&mut y).* = &a
                         ^^
        y
    trace:
      test.met:17:22: borrowed here
            pick(&mut y).* = &a
                             ^^
      test.met:18:5: escapes here
            y
            ^
```

**a function that stores its slice argument cannot be given a shorter-lived slice**

`store` writes `src` into `dst.*`, so the destination ends up with the source's
borrow. Calling it with a block-local array's slice and the longer-lived `buf`
is reported at the call site.

```metall
{
    struct Buf { data []Int }
    fun store(dst &mut Buf, src []Int) void { dst.* = Buf(src) }
    fun main() void {
        mut buf = Buf([0][..])
        {
            mut arr = [111, 222, 333]
            store(&mut buf, arr[0..3])
        }
    }
}
```

```error
test.met:8:29: reference escaping its allocation scope (via mutation of outer variable)
                mut arr = [111, 222, 333]
                store(&mut buf, arr[0..3])
                                ^^^^^^^^^
            }
    trace:
      test.met:8:29: passed to `test.__stmt.store` here
                    store(&mut buf, arr[0..3])
                                    ^^^^^^^^^
      test.met:3:47: stored into `dst` here
            fun store(dst &mut Buf, src []Int) void { dst.* = Buf(src) }
                                                      ^^^^^^^^^^^^^^^^
      test.met:8:13: escapes here
                    store(&mut buf, arr[0..3])
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**slice stored through a &mut param into a same-scope place does not escape**

When the source slice and the `&mut` destination live in the same scope, the
borrow does not outlive its backing, so the side effect is not an escape.

```metall
{
    struct Buf { data []Int }
    fun store(dst &mut Buf, src []Int) void { dst.* = Buf(src) }
    fun main() void {
        mut arr = [111, 222, 333]
        mut buf = Buf([0][..])
        store(&mut buf, arr[0..3])
    }
}
```

```error
```

**a store through a local copy of the `&mut` param is the same store**

Rebinding the `&mut` param to a local and writing through the alias reaches the
same storage, so storing a shorter-lived `&local` through it is reported at the
call site exactly as the direct `dst.* = ...` form is.

```metall
{
    struct RefBox { p &Int }
    fun store(dst &mut RefBox, src &Int) void {
        let alias = dst
        alias.* = RefBox(src)
    }
    fun fill(dst &mut RefBox) void {
        mut local = 12345
        store(dst, &local)
    }
    fun main() void {
        mut sink = 0
        mut box = RefBox(&sink)
        fill(&mut box)
    }
}
```

```error
test.met:9:20: reference escaping its allocation scope (via mutation of outer variable)
            mut local = 12345
            store(dst, &local)
                       ^^^^^^
        }
    trace:
      test.met:9:20: borrowed here
                store(dst, &local)
                           ^^^^^^
      test.met:9:20: passed to `test.__stmt.store` here
                store(dst, &local)
                           ^^^^^^
      test.met:5:9: stored into `alias` here
                alias.* = RefBox(src)
                ^^^^^^^^^^^^^^^^^^^^^
      test.met:9:9: escapes here
                store(dst, &local)
                ^^^^^^^^^^^^^^^^^^
```

**a store through a local copy of the `&mut` param is valid when the reference lives long enough**

When the aliased write stores a borrow that lives as long as the destination,
there is no escape.

```metall
{
    struct RefBox { p &Int }
    fun store(dst &mut RefBox, src &Int) void {
        let alias = dst
        alias.* = RefBox(src)
    }
    fun main() void {
        mut n = 7
        mut box = RefBox(&n)
        store(&mut box, &n)
    }
}
```

```error
```

**a store through a struct field holding the `&mut` param is the same store**

The alias need not be a plain local. `h.r` holds the `&mut` param, so writing
through `h.r.*` reaches the same storage `dst` does, and the caller's `box` ends
up holding a reference to `fill`'s local.

```metall
{
    struct RefBox { p &Int }
    struct Holder { r &mut RefBox }
    fun store(dst &mut RefBox, src &Int) void {
        let h = Holder(dst)
        h.r.* = RefBox(src)
    }
    fun fill(dst &mut RefBox) void {
        mut local = 12345
        store(dst, &local)
    }
    fun main() void {
        mut sink = 0
        mut box = RefBox(&sink)
        fill(&mut box)
    }
}
```

```error
test.met:10:20: reference escaping its allocation scope (via mutation of outer variable)
            mut local = 12345
            store(dst, &local)
                       ^^^^^^
        }
    trace:
      test.met:10:20: borrowed here
                store(dst, &local)
                           ^^^^^^
      test.met:10:20: passed to `test.__stmt.store` here
                store(dst, &local)
                           ^^^^^^
      test.met:6:9: stored into `h` here
                h.r.* = RefBox(src)
                ^^^^^^^^^^^^^^^^^^^
      test.met:10:9: escapes here
                store(dst, &local)
                ^^^^^^^^^^^^^^^^^^
```

**a report through a function that makes the same store in two places names the first place**

`two(@local, x, x, out)` is an error, because `out.b` points into `@local`
afterwards. `two` stores a `Box` from `mk` into `out.b` twice. The trace
follows the first of the two stores, and it does so every time the program is
compiled. Without that the same program could print one trace on one day and
another trace on the next.

```metall
{
    struct Box { x &Int }
    struct Out { b &Box }
    fun mk(@a Arena, x &Int) &Box {
        @a.new(Box(x))
    }
    fun two(@a Arena, x &Int, y &Int, out &mut Out) void {
        out.b = mk(@a, x)
        out.b = mk(@a, y)
    }
    fun leak(out &mut Out, x &Int) void {
        let @local = Arena()
        two(@local, x, x, out)
    }
}
```

```error
test.met:13:9: reference escaping its allocation scope (via mutation of outer variable)
            let @local = Arena()
            two(@local, x, x, out)
            ^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:12:22: arena created here
                let @local = Arena()
                             ^^^^^^^
      test.met:12:9: stored into `@local` here
                let @local = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:13:13: passed to `test.__stmt.two` here
                two(@local, x, x, out)
                    ^^^^^^
      test.met:8:20: passed to `test.__stmt.mk` here
                out.b = mk(@a, x)
                           ^^
      test.met:8:17: returned from `test.__stmt.mk` here
                out.b = mk(@a, x)
                        ^^^^^^^^^
      test.met:8:9: stored into `out` here
                out.b = mk(@a, x)
                ^^^^^^^^^^^^^^^^^
      test.met:13:9: escapes here
                two(@local, x, x, out)
                ^^^^^^^^^^^^^^^^^^^^^^
```

## A function that stores within what one argument reaches stores it at the call

A function may copy a reference from one place behind an argument to another
place behind the same argument. Only the caller knows which of those places
lives longer, so the store is checked at the call.

**linking two nodes that live equally long is fine**

`link` copies what `short` holds into `long`. In `fine` both nodes and `tmp`
are locals, so nothing outlives anything.

```metall
{
    struct Node { back &Int }
    struct Pair {
        long &mut Node
        short &mut Node
    }
    struct Obj { pair &mut Pair }
    fun link(o &mut Obj) void {
        o.pair.long.back = o.pair.short.back
    }
    fun fine() Int {
        let tmp = 7
        let other = 8
        mut a = Node(&other)
        mut b = Node(&tmp)
        mut pair = Pair(&mut a, &mut b)
        mut local = Obj(&mut pair)
        link(&mut local)
        a.back.*
    }
}
```

```error
```

**a node that lives longer cannot be linked to what a shorter-lived node holds**

In `leak` the node `long` belongs to the caller, and `short` holds `&tmp`,
which dies with `leak`. After `link` the caller's node would point at `tmp`.

```metall
{
    struct Node { back &Int }
    struct Pair {
        long &mut Node
        short &mut Node
    }
    struct Obj { pair &mut Pair }
    fun link(o &mut Obj) void {
        o.pair.long.back = o.pair.short.back
    }
    fun leak(long &mut Node) void {
        mut tmp = 7
        mut short = Node(&tmp)
        mut pair = Pair(long, &mut short)
        mut local = Obj(&mut pair)
        link(&mut local)
    }
}
```

```error
test.met:13:26: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 7
            mut short = Node(&tmp)
                             ^^^^
            mut pair = Pair(long, &mut short)
    trace:
      test.met:13:26: borrowed here
                mut short = Node(&tmp)
                                 ^^^^
      test.met:13:9: stored into `short` here
                mut short = Node(&tmp)
                ^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:9: stored into `pair` here
                mut pair = Pair(long, &mut short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:9: stored into `local` here
                mut local = Obj(&mut pair)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:14: passed to `test.__stmt.link` here
                link(&mut local)
                     ^^^^^^^^^^
      test.met:9:9: stored into `o` here
                o.pair.long.back = o.pair.short.back
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:9: escapes here
                link(&mut local)
                ^^^^^^^^^^^^^^^^
```

**the same holds between two fields of a slice element**

`mix` copies field `b` of an element into its field `a`. In `leak` field `b`
holds `&tmp`, so `s[0].a` may be `&tmp` afterwards.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun mix(s []mut Pair) void {
        s[0].a = s[0].b
    }
    fun leak(long &Int) &Int {
        mut tmp = 7
        let @a = Arena()
        let s = @a.slice(1, Pair(long, &tmp))
        mix(s)
        s[0].a
    }
}
```

```error
test.met:12:40: reference escaping its allocation scope (via block result)
            let @a = Arena()
            let s = @a.slice(1, Pair(long, &tmp))
                                           ^^^^
            mix(s)
    trace:
      test.met:12:40: borrowed here
                let s = @a.slice(1, Pair(long, &tmp))
                                               ^^^^
      test.met:12:17: stored into an arena allocation here
                let s = @a.slice(1, Pair(long, &tmp))
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:12:9: stored into `s` here
                let s = @a.slice(1, Pair(long, &tmp))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:13: passed to `test.__stmt.mix` here
                mix(s)
                    ^
      test.met:7:9: stored into `s` here
                s[0].a = s[0].b
                ^^^^^^^^^^^^^^^
      test.met:14:9: escapes here
                s[0].a
                ^^^^^^
```

**without such a store the two fields stay apart**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun count(s []mut Pair) Int {
        s.len
    }
    fun fine(long &Int) &Int {
        let tmp = 7
        let @a = Arena()
        let s = @a.slice(1, Pair(long, &tmp))
        DebugIntern.print_int(count(s))
        s[0].a
    }
}
```

```error
```

**calling a function that stores an allocation of an element's arena into a longer-lived cell of that element is an error**

`fill(hs[..])` is an error. The line `hs[0].slot.r = hs[0].@a.new(777)` in
`fill` allocates in the element's arena and stores the result into the
element's cell. In `leak` the arena is `@a` and the cell is `long`, which
outlives `@a`. Without the error, `n.r` in `main` would point into `@a` after
`leak` has destroyed it.

The arena and the cell reach `fill` through the same slice element. The case
checks that the store is reported at the call then, too.

```metall module
struct Cell {
    r &Int
}

struct Holder {
    @a Arena
    slot &mut Cell
}

fun fill(hs []mut Holder) void {
    hs[0].slot.r = hs[0].@a.new(777)
}

fun leak(long &mut Cell) void {
    let @a = Arena()
    mut hs = [Holder(@a, long)]
    fill(hs[..])
}

fun main() void {
    let zero = 0
    mut n = Cell(&zero)
    leak(&mut n)
}
```

```error
test.met:17:5: reference escaping its allocation scope (via mutation of outer variable)
        mut hs = [Holder(@a, long)]
        fill(hs[..])
        ^^^^^^^^^^^^
    }
    trace:
      test.met:15:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:15:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:16:5: stored into `hs` here
            mut hs = [Holder(@a, long)]
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:17:10: passed to `main.fill` here
            fill(hs[..])
                 ^^^^^^
      test.met:11:5: stored into `hs` here
            hs[0].slot.r = hs[0].@a.new(777)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:17:5: escapes here
            fill(hs[..])
            ^^^^^^^^^^^^
```

**storing an allocation of an element's arena into a cell in the same arena is allowed**

Nothing is reported. `cell` and the `777` both live in `@a`, so the stored
reference cannot outlive what it points at. Only the lifetime of the cell
differs from the case above.

```metall module
struct Cell {
    r &Int
}

struct Holder {
    @a Arena
    slot &mut Cell
}

fun fill(hs []mut Holder) void {
    hs[0].slot.r = hs[0].@a.new(777)
}

fun main() void {
    let zero = 0
    let @a = Arena()
    let cell = @a.new(Cell(&zero))
    mut hs = [Holder(@a, cell)]
    fill(hs[..])
}
```

```error
```

## Recursive functions and types

**a `void` function that only calls itself is accepted**

```metall
{
    fun foo(a &Int) void { foo(a) }
    let x = 42
    foo(&x)
}
```

```error
```

**an `Int` function that only calls itself is accepted**

```metall
{
    fun foo(a &Int) Int { foo(a) }
    let x = 42
    foo(&x)
}
```

```error
```

**a recursive function whose only result is its own call hands nothing back**

`foo` returns what `foo` returns and nothing else, so no argument ever reaches
its result.

```metall
{
    fun foo(a &Int) &Int { foo(a) }
    let x = 42
    foo(&x)
}
```

```error
```

**a recursive function returning a ref-carrying union hands nothing back**

`foo` returns what `foo` returns, as above, and a union that can hold a borrow
changes nothing about that.

```metall
{
    struct Wrapper { one &Int }
    union Holder = Wrapper | Bool
    fun foo(h Holder) Holder { foo(h) }
    let x = {
        let y = 42
        foo(Holder(Wrapper(&y)))
    }
}
```

```error
```

**a slice that a recursive function may hand back cannot outlive its array**

`pick` returns `t` when it stops and swaps its two slices on every call, so
either argument may come back. `arr` dies with `leak`, so its slice cannot be
returned.

```metall module
let fallback = [9, 9, 9]

fun pick(s []Int, t []Int, n Int) []Int {
    if n <= 0 { t } else { pick(t, s, n - 1) }
}

fun leak() []Int {
    mut arr = [1, 2, 3]
    pick(arr[..], fallback[..], 1)
}

fun main() void { DebugIntern.print_int(leak()[0]) }
```

```error
test.met:9:10: reference escaping its allocation scope (via block result)
        mut arr = [1, 2, 3]
        pick(arr[..], fallback[..], 1)
             ^^^^^^^
    }
```

**a mutual recursion that only passes its arguments on stores nothing**

`foo` hands its arguments to `bar`, which hands them back to `foo`, and
neither ever writes through one. So `&z` never reaches `y`.

```metall
{
    struct Foo {
        one &Int
    }

    fun foo(a &mut Foo, b &Int) Int {
        _ = bar(a, b)
        42
    }

    fun bar(a &mut Foo, b &Int) Int {
        _ = foo(a, b)
        1337
    }

    mut x = 0
    mut y = Foo(&mut x)

    {
        mut z = 99
        foo(&mut y, &z)
    }

}
```

```error
```

**a mutual recursion that passes on only its own locals stores nothing**

`foo` hands `bar` its own locals, never its parameters, so nothing of `y` or
`z` can reach `y` through the pair.

```metall
{
    struct Foo {
        one &Int
    }

    fun foo(a &mut Foo, b &Int) Int {
        mut local = 0
        mut tmp = Foo(&local)
        _ = bar(&mut tmp, &local)
        42
    }

    fun bar(a &mut Foo, b &Int) Int {
        _ = foo(a, b)
        1337
    }

    mut x = 0
    mut y = Foo(&mut x)

    {
        mut z = 99
        _ = bar(&mut y, &z)
    }

}
```

```error
```

**declaration order does not change what a mutual recursion stores**

`bar` is written above `foo` here. What the two do with their arguments is the
same either way round, so what is reported is the same: `foo` hands `bar` its
own locals, and nothing of `y` or `z` reaches `y`.

```metall
{
    struct Foo {
        one &Int
    }

    fun bar(a &mut Foo, b &Int) Int {
        _ = foo(a, b)
        1337
    }

    fun foo(a &mut Foo, b &Int) Int {
        mut local = 0
        mut tmp = Foo(&local)
        _ = bar(&mut tmp, &local)
        42
    }

    mut x = 0
    mut y = Foo(&mut x)

    {
        mut z = 99
        _ = bar(&mut y, &z)
    }

}
```

```error
```

**a recursive walk down a linked list may return a reference into it**

`deep` follows `next` one node further on every call. What it hands back points
into the caller's list, which outlives the call however far the walk went.

```metall
{
    struct Node {
        next ?&Node
        v Int
    }
    fun deep(n &Node, k Int) &Int {
        if k <= 0 {
            &n.v
        } else {
            match n.next {
                case &Node m: deep(m, k - 1)
                else: &n.v
            }
        }
    }
}
```

```error
```

**a struct holding a slice of its own type**

`Node` holds `[]Node`, which is a borrow of storage elsewhere and not a `Node`
inline, so the type is finite and every value of it is analysed like any other.

```metall
{
    struct Node { kids []Node }
    fun first_kid(n Node) Node { n.kids[0] }
    fun deepest(n Node) Node {
        if n.kids.len == 0 { n } else { deepest(first_kid(n)) }
    }
}
```

```error
```

## A reference to a loop variable cannot leave the loop

**for loop ref escapes**

```metall
{
    mut x = 0
    mut y = &x
    for {
        mut z = 99
        y = &z
        break
    }
}
```

```error
test.met:6:13: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            y = &z
                ^^
            break
```

**for-in ref to binding escapes via outer assignment**

```metall
{
    mut x = 0
    mut r = &x
    for i in 0..10 {
        r = &i
    }
}
```

```error
test.met:5:13: reference escaping its allocation scope (via mutation of outer variable)
        for i in 0..10 {
            r = &i
                ^^
        }
```

**for-in ref to the element binding of an array loop escapes via outer assignment**

```metall
{
    mut x = 0
    mut r = &x
    for v in [1, 2, 3] {
        r = &v
    }
}
```

```error
test.met:5:13: reference escaping its allocation scope (via mutation of outer variable)
        for v in [1, 2, 3] {
            r = &v
                ^^
        }
```

**for-in index binding ref escapes via outer assignment**

The index counts the iterations of this loop, so it is gone once the loop
ends, exactly like the element beside it.

```metall
{
    mut x = 0
    mut r = &x
    for v, i in [1, 2, 3] {
        r = &i
    }
}
```

```error
test.met:5:13: reference escaping its allocation scope (via mutation of outer variable)
        for v, i in [1, 2, 3] {
            r = &i
                ^^
        }
```

## A `for &x` reference points into what the loop iterates

**for &x binding stored into a same-scope variable does not escape**

A `for &x` binding points into the storage the loop iterates, so it is only an
escape when it leaves that storage's scope. The array literal and `r` are both
created in this block, so `r` cannot be read after the elements are gone.

```metall
{
    mut r = &0
    for &x in [1, 2, 3] {
        r = x
    }
}
```

```error
```

**for &mut x binding stored into a same-scope variable does not escape**

`r` and the array the slice `s` covers are declared in the same block, so
storing an element reference into `r` leaves it pointing at live storage.

```metall
{
    mut arr = [1, 2, 3]
    let s = arr[..]
    mut r = &mut s[0]
    for &mut x in s {
        r = x
    }
}
```

```error
```

**for &x binding over a slice parameter can be returned**

The elements live in the caller's storage behind the slice parameter, so an
element reference outlives the call.

```metall
{
    fun first(s []Int, fb &Int) &Int {
        for &x in s {
            return x
        }
        fb
    }
}
```

```error
```

**for &x binding stored into a same-scope struct field does not escape**

`b` and the array literal die together at the end of the block, so `b.p` can
never be read after the elements it points at are gone.

```metall
{
    struct Box { p &Int }
    mut b = Box(&0)
    for &x in [1, 2, 3] {
        b.p = x
    }
}
```

```error
```

**for &x binding stored from a nested block into a same-scope variable does not escape**

A nested block around the write does not shorten the array literal's life: it
and `r` still share the enclosing block.

```metall
{
    mut r = &0
    for &x in [1, 2, 3] {
        { r = x }
    }
}
```

```error
```

**for &x binding used only inside the loop is fine**

```metall
{
    mut sum = 0
    for &x in [1, 2, 3] {
        sum = sum + x.*
    }
}
```

```error
```

**for &mut x writing through the ref inside the loop is fine**

```metall
{
    mut arr = [1, 2, 3]
    for &mut x in arr[..] {
        x.* = 9
    }
}
```

```error
```

**for &x binding deref-assigned into a same-scope variable does not escape**

`pp` points at `sink`, which shares the block with the array literal, so the
deref-assign writes a reference into storage that dies at the same moment.

```metall
{
    mut sink = &0
    let pp = &mut sink
    for &x in [1, 2, 3] {
        pp.* = x
    }
}
```

```error
```

**for &x binding deref-assigned from a nested block into a same-scope variable does not escape**

The write still lands in `sink`, which shares the block with the array literal.

```metall
{
    mut sink = &0
    let pp = &mut sink
    for &x in [1, 2, 3] {
        { pp.* = x }
    }
}
```

```error
```

**for &x ref to an element field stored into a same-scope variable does not escape**

A reference to a field of an element points into the same array literal, which
shares the block with `r`.

```metall
{
    struct P { a Int }
    mut r = &0
    for &p in [P(1), P(2)] {
        r = &p.a
    }
}
```

```error
```

**for &x ref to an element field of a slice parameter can be returned**

The field sits inside an element of the caller's array, so the reference
outlives the call just as a reference to the whole element does.

```metall
{
    struct P { a Int }
    fun first(ps []P, fb &Int) &Int {
        for &p in ps {
            return &p.a
        }
        fb
    }
}
```

```error
```

**for &mut x writing through a field of the ref is fine**

```metall
{
    struct P { a Int }
    mut ps = [P(1), P(2)]
    for &mut p in ps[..] {
        p.a = p.a + 1
    }
}
```

```error
```

**for &mut x over a mutable array stored into a same-scope variable does not escape**

`arr` and `r` are declared in the same block, so `r` can only be read while the
elements are alive.

```metall
{
    mut arr = [1, 2, 3]
    mut r = &mut arr[0]
    for &mut x in arr {
        r = x
    }
}
```

```error
```

**for &mut x over a mutable array writing through the ref is fine**

```metall
{
    mut arr = [1, 2, 3]
    for &mut x in arr {
        x.* = x.* + 1
    }
}
```

```error
```

**for &x binding stored into a variable outside the iterand's scope escapes**

The elements the binding points at die with the nested block, so storing one
into a variable the block does not own leaves a dangling reference behind.

```metall
{
    mut r = &0
    {
        for &x in [1, 2, 3] {
            r = x
        }
    }
}
```

```error
test.met:4:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            for &x in [1, 2, 3] {
            ^
                r = x
            }
            ^
        }
    trace:
      test.met:4:9: borrowed here
                for &x in [1, 2, 3] {
                ^
                    r = x
                }
                ^
      test.met:4:9: stored into `x` here
                for &x in [1, 2, 3] {
                ^
                    r = x
                }
                ^
      test.met:5:13: escapes here
                    r = x
                    ^^^^^
```

The self-hosted compiler knows all elements of the list, so the list is in the binary and never dies.

```error:self-host
```

**for &x binding over a function-local array escapes via return**

```metall
{
    fun first(fb &Int) &Int {
        mut s = [1, 2, 3]
        for &x in s[..] {
            return x
        }
        fb
    }
}
```

```error
test.met:4:19: reference escaping its allocation scope (via return)
            mut s = [1, 2, 3]
            for &x in s[..] {
                      ^^^^^
                return x
    trace:
      test.met:4:9: borrowed here
                for &x in s[..] {
                ^
                    return x
                }
                ^
      test.met:4:9: stored into `x` here
                for &x in s[..] {
                ^
                    return x
                }
                ^
      test.met:5:20: escapes here
                    return x
                           ^
```

The self-hosted compiler marks the list in the first step, because the list is what the reference points into. The
second step marks the name `x` and not the whole loop.

```error:self-host
test.met:4:19: reference escaping its allocation scope (via return)
            mut s = [1, 2, 3]
            for &x in s[..] {
                      ^^^^^
                return x
    trace:
      test.met:4:19: borrowed here
                for &x in s[..] {
                          ^^^^^
      test.met:4:14: bound to `x` here
                for &x in s[..] {
                     ^
      test.met:5:20: escapes here
                    return x
                           ^
```

**for &x binding deref-assigned into a variable outside the iterand's scope escapes**

```metall
{
    mut sink = &0
    let pp = &mut sink
    {
        for &x in [1, 2, 3] {
            pp.* = x
        }
    }
}
```

```error
test.met:5:9: reference escaping its allocation scope (via deref assignment)
        {
            for &x in [1, 2, 3] {
            ^
                pp.* = x
            }
            ^
        }
    trace:
      test.met:5:9: borrowed here
                for &x in [1, 2, 3] {
                ^
                    pp.* = x
                }
                ^
      test.met:5:9: stored into `x` here
                for &x in [1, 2, 3] {
                ^
                    pp.* = x
                }
                ^
      test.met:6:13: escapes here
                    pp.* = x
                    ^^^^^^^^
```

The self-hosted compiler knows all elements of the list, so the list is in the binary and never dies.

```error:self-host
```

## What a match arm hands back

**match arm ref escapes via result**

```metall
{
    union Foo = Int | Bool
    mut x = 1
    let y = {
        mut z = 42
        mut u = Foo(z)
        match u {
            case Int: &z
            case Bool: &x
        }
    }
}
```

```error
test.met:8:23: reference escaping its allocation scope (via block result)
            match u {
                case Int: &z
                          ^^
                case Bool: &x
    trace:
      test.met:8:23: borrowed here
                    case Int: &z
                              ^^
      test.met:7:9: escapes here
                match u {
                ^
                    case Int: &z
                    case Bool: &x
                }
                ^
```

**match with else ref escapes via result**

```metall
{
    union Foo = Int | Bool
    mut x = 1
    let y = {
        mut z = 42
        mut u = Foo(z)
        match u {
            case Int: &x
            else: &z
        }
    }
}
```

```error
test.met:9:19: reference escaping its allocation scope (via block result)
                case Int: &x
                else: &z
                      ^^
            }
    trace:
      test.met:9:19: borrowed here
                    else: &z
                          ^^
      test.met:7:9: escapes here
                match u {
                ^
                    case Int: &x
                    else: &z
                }
                ^
```

**a binding carries the borrow of a union a call built**

```metall
{
    struct Wrapper { one &Int }
    union Holder = Wrapper | Int
    fun make(r &Int) Holder { Holder(Wrapper(r)) }
    mut x = 42
    let y = {
        mut z = 99
        let h = make(&z)
        match h {
            case Wrapper w: w.one
            case Int: &x
        }
    }
}
```

```error
test.met:8:22: reference escaping its allocation scope (via block result)
            mut z = 99
            let h = make(&z)
                         ^^
            match h {
    trace:
      test.met:8:22: borrowed here
                let h = make(&z)
                             ^^
      test.met:8:22: passed to `test.__stmt.make` here
                let h = make(&z)
                             ^^
      test.met:8:17: returned from `test.__stmt.make` here
                let h = make(&z)
                        ^^^^^^^^
      test.met:8:9: stored into `h` here
                let h = make(&z)
                ^^^^^^^^^^^^^^^^
      test.met:10:29: bound to `w` here
                    case Wrapper w: w.one
                                    ^^^^^
      test.met:9:9: escapes here
                match h {
                ^
                    case Wrapper w: w.one
                    case Int: &x
                }
                ^
```

**a binding carries the borrow of a union built in place**

```metall
{
    struct Wrapper { one &Int }
    union Holder = Wrapper | Bool
    mut x = 42
    let y = {
        mut z = 99
        mut h = Holder(Wrapper(&z))
        match h {
            case Wrapper w: w.one
            case Bool: &x
        }
    }
}
```

```error
test.met:7:32: reference escaping its allocation scope (via block result)
            mut z = 99
            mut h = Holder(Wrapper(&z))
                                   ^^
            match h {
    trace:
      test.met:7:32: borrowed here
                mut h = Holder(Wrapper(&z))
                                       ^^
      test.met:7:24: wrapped into a union here
                mut h = Holder(Wrapper(&z))
                               ^^^^^^^^^^^
      test.met:7:9: stored into `h` here
                mut h = Holder(Wrapper(&z))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:9:29: bound to `w` here
                    case Wrapper w: w.one
                                    ^^^^^
      test.met:8:9: escapes here
                match h {
                ^
                    case Wrapper w: w.one
                    case Bool: &x
                }
                ^
```

**a ref to an arm's own copy of the value escapes**

```metall
{
    union Foo = Int | Bool
    let x = 1
    let y = {
        let u = Foo(42)
        match u {
            case Int n: &n
            case Bool: &x
        }
    }
}
```

```error
test.met:7:25: reference escaping its allocation scope (via block result)
            match u {
                case Int n: &n
                            ^^
                case Bool: &x
```

**match binding ref assigned to outer variable**

```metall
{
    union Foo = Int | Bool
    mut x = 0
    mut r = &x
    let u = Foo(42)
    match u {
        case Int n: r = &n
        case Bool: {}
    }
}
```

```error
test.met:7:25: reference escaping its allocation scope (via mutation of outer variable)
        match u {
            case Int n: r = &n
                            ^^
            case Bool: {}
```

**match else binding ref field escapes**

```metall
{
    struct Wrapper { one &Int }
    union Holder = Int | Wrapper
    mut x = 42
    let y = {
        mut z = 99
        mut h = Holder(Wrapper(&z))
        match h {
            case Int: &x
            else w: w.one
        }
    }
}
```

```error
test.met:7:32: reference escaping its allocation scope (via block result)
            mut z = 99
            mut h = Holder(Wrapper(&z))
                                   ^^
            match h {
    trace:
      test.met:7:32: borrowed here
                mut h = Holder(Wrapper(&z))
                                       ^^
      test.met:7:24: wrapped into a union here
                mut h = Holder(Wrapper(&z))
                               ^^^^^^^^^^^
      test.met:7:9: stored into `h` here
                mut h = Holder(Wrapper(&z))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:10:21: bound to `w` here
                    else w: w.one
                            ^^^^^
      test.met:8:9: escapes here
                match h {
                ^
                    case Int: &x
                    else w: w.one
                }
                ^
```

**match arm return ref to local**

```metall
{
    union Foo = Int | Bool
    fun bar(u Foo) &Int {
        mut local = 99
        match u {
            case Int: return &local
            case Bool: return &local
        }
    }
}
```

```error
test.met:6:30: reference escaping its allocation scope (via return)
            match u {
                case Int: return &local
                                 ^^^^^^
                case Bool: return &local
```

**match binding used safely no escape**

```metall
{
    union Foo = Int | Bool
    let u = Foo(42)
    match u {
        case Int n: let x = n
        case Bool: {}
    }
}
```

```error
```

**match ref variant binding used safely**

```metall
{
    union RefOrInt = &Int | Int
    let x = 42
    let u = RefOrInt(&x)
    match u {
        case &Int r: let y = r.*
        case Int: {}
    }
}
```

```error
```

**nested match ref escapes**

```metall
{
    union Outer = Int | Bool
    union Inner = Int | Bool
    mut x = 1
    let y = {
        mut z = 42
        mut o = Outer(z)
        match o {
            case Int n:
                let i = Inner(n)
                match i {
                    case Int: &z
                    case Bool: &x
                }
            case Bool: &x
        }
    }
}
```

```error
test.met:12:31: reference escaping its allocation scope (via block result)
                    match i {
                        case Int: &z
                                  ^^
                        case Bool: &x
    trace:
      test.met:12:31: borrowed here
                            case Int: &z
                                      ^^
      test.met:8:9: escapes here
                match o {
                ^
                    case Int n:
                        let i = Inner(n)
                        match i {
                            case Int: &z
                            case Bool: &x
                        }
                    case Bool: &x
                }
                ^
```

**match guard binding used safely**

```metall
{
    union Foo = Int | Bool
    let u = Foo(42)
    match u {
        case Int n if n > 10: let x = n
        case Int n: let y = n
        case Bool: {}
    }
}
```

```error
```

**match guard ref to binding escapes**

```metall
{
    union Foo = Int | Bool
    mut x = 0
    mut r = &x
    let u = Foo(42)
    match u {
        case Int n if n > 0:
            r = &n
        case Int: {}
        case Bool: {}
    }
}
```

```error
test.met:8:17: reference escaping its allocation scope (via mutation of outer variable)
            case Int n if n > 0:
                r = &n
                    ^^
            case Int: {}
```

**match on a union param whose variant holds a ref escapes**

```metall
{
    struct Wrapper { one &Int }
    union WOrBool = Wrapper | Bool
    fun extract(u WOrBool, fallback &Int) &Int {
        match u {
            case Wrapper w: w.one
            case Bool: fallback
        }
    }
    mut x = 42
    let y = {
        mut z = 99
        extract(WOrBool(Wrapper(&z)), &x)
    }
}
```

```error
test.met:13:33: reference escaping its allocation scope (via block result)
            mut z = 99
            extract(WOrBool(Wrapper(&z)), &x)
                                    ^^
        }
```

**a binding of a value variant carries no borrow from the union's ref variant**

```metall
{
    struct MyErr { msg Str }
    union ValOrRef = &Int | MyErr
    let x = 42
    let r = ValOrRef(&x)
    let result = match r {
        case MyErr e: e
        case &Int: MyErr("not an error")
    }
}
```

```error
```

**a binding of a ref variant carries the borrow out of the block**

```metall
{
    union IntOrRef = Int | &Int
    let result = {
        mut x = 42
        mut r = IntOrRef(&x)
        match r {
            case &Int i: i
            case Int: &x
        }
    }
}
```

```error
test.met:5:26: reference escaping its allocation scope (via block result)
            mut x = 42
            mut r = IntOrRef(&x)
                             ^^
            match r {
    trace:
      test.met:5:26: borrowed here
                mut r = IntOrRef(&x)
                                 ^^
      test.met:5:26: wrapped into a union here
                mut r = IntOrRef(&x)
                                 ^^
      test.met:5:9: stored into `r` here
                mut r = IntOrRef(&x)
                ^^^^^^^^^^^^^^^^^^^^
      test.met:7:26: bound to `i` here
                    case &Int i: i
                                 ^
      test.met:6:9: escapes here
                match r {
                ^
                    case &Int i: i
                    case Int: &x
                }
                ^
```

**an else binding whose uncovered variants hold no ref carries no borrow**

```metall
{
    struct MyErr { msg Str }
    union FileResult = &Int | MyErr
    fun handle(r FileResult) MyErr {
        match r {
            case &Int: MyErr("not an error")
            else e: e
        }
    }
    let x = 42
    _ = handle(FileResult(&x))
}
```

```error
```

**value binding of a slice variant carries the matched value's borrow**

`s` is the slice the union holds, a slice of the function-local array `[a, b]`,
so it cannot be returned.

```metall
{
    union Foo = []Int | Int
    fun mk(a Int, b Int, safe []Int) []Int {
        let f = Foo([a, b][..])
        match f {
            case Int: safe
            else s: s
        }
    }
}
```

```error
test.met:4:21: reference escaping its allocation scope (via block result)
        fun mk(a Int, b Int, safe []Int) []Int {
            let f = Foo([a, b][..])
                        ^^^^^^^^^^
            match f {
    trace:
      test.met:4:21: wrapped into a union here
                let f = Foo([a, b][..])
                            ^^^^^^^^^^
      test.met:4:9: stored into `f` here
                let f = Foo([a, b][..])
                ^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:21: bound to `s` here
                    else s: s
                            ^
      test.met:5:9: escapes here
                match f {
                ^
                    case Int: safe
                    else s: s
                }
                ^
```

## A slice of an array field points into the struct that holds the array

**a subslice of a by-value param's array field cannot be returned**

```metall
{
    struct Foo {
        bytes [4]U8
        len Int
    }
    fun Foo.as_slice(f Foo) []U8 {
        f.bytes[0..f.len]
    }
    let f = Foo([U8(65), 0, 0, 0], 1)
    f.as_slice()
}
```

```error
test.met:7:9: reference escaping its allocation scope (via block result)
        fun Foo.as_slice(f Foo) []U8 {
            f.bytes[0..f.len]
            ^^^^^^^^^^^^^^^^^
        }
```

**subslice of ref param array field does not escape**

```metall
{
    struct Foo {
        bytes [4]U8
        len Int
    }
    fun Foo.as_slice(f &Foo) []U8 {
        f.bytes[0..f.len]
    }
    mut f = Foo([U8(65), 0, 0, 0], 1)
    _ = Foo.as_slice(&f)
}
```

```error
```

**a subslice of a local receiver's array field cannot be returned**

The field is an inline array, so its data lives in the receiver's own storage. A
subslice of it borrows the local receiver and must not leave through the return.

```metall
{
    struct Buf { store [4]U8 }
    fun Buf.get(b &mut Buf) []U8 { b.store[0..2] }
    fun make() []U8 {
        mut buf = Buf([U8(0), U8(0), U8(0), U8(0)])
        buf.get()
    }
}
```

```error
test.met:6:9: reference escaping its allocation scope (via block result)
            mut buf = Buf([U8(0), U8(0), U8(0), U8(0)])
            buf.get()
            ^^^
        }
```

**intrusive slice field pointing into the receiver's own storage escapes**

`buf.view` is set to a subslice of `buf.store`, an inline array, so the slice
borrows `buf` itself. Reading `view` back out through `Buf.get` hands out a
slice into storage that dies with `make`.

```metall
{
    struct Buf {
        store [4]U8
        view []U8
    }
    fun Buf.get(b &mut Buf) []U8 { b.view }
    fun make() []U8 {
        mut buf = Buf([U8(1), U8(2), U8(3), U8(4)], b"")
        buf.view = buf.store[0..2]
        buf.get()
    }
}
```

```error
test.met:9:20: reference escaping its allocation scope (via block result)
            mut buf = Buf([U8(1), U8(2), U8(3), U8(4)], b"")
            buf.view = buf.store[0..2]
                       ^^^^^^^^^^^^^^^
            buf.get()
    trace:
      test.met:9:9: stored into `buf` here
                buf.view = buf.store[0..2]
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:10:9: passed to `test.__stmt.Buf.get` here
                buf.get()
                ^^^
      test.met:10:9: returned from `test.__stmt.Buf.get` here
                buf.get()
                ^^^^^^^^^
      test.met:10:9: escapes here
                buf.get()
                ^^^^^^^^^
```

## What `next` hands back points at what the iterator holds, not at the iterator

**value read out of a local iterator over a param does not escape**

`It.next` returns a slice of `it.data`. Here `data` is the parameter `p`, so the
result points at what `p` points at and not at the local `it`. Returning it is
fine.

```metall
{
    struct It { data []U8 }
    fun It.next(it &mut It) ?[]U8 {
        if it.data.len == 0 { None() } else { it.data[1..] }
    }
    fun base(p []U8, safe []U8) []U8 {
        mut it = It(p)
        try it.next() else { return safe }
    }
}
```

```error
```

**value read out of a local iterator over a local escapes**

The same iterator, but `data` is now a slice of a function-local array, so what
`next` returns cannot leave the function.

```metall
{
    struct It { data []U8 }
    fun It.next(it &mut It) ?[]U8 {
        if it.data.len == 0 { None() } else { it.data[1..] }
    }
    fun base(safe []U8) []U8 {
        mut arr = [U8(1), U8(2), U8(3)]
        mut it = It(arr[..])
        try it.next() else { return safe }
    }
}
```

```error
test.met:8:21: reference escaping its allocation scope (via block result)
            mut arr = [U8(1), U8(2), U8(3)]
            mut it = It(arr[..])
                        ^^^^^^^
            try it.next() else { return safe }
    trace:
      test.met:8:9: stored into `it` here
                mut it = It(arr[..])
                ^^^^^^^^^^^^^^^^^^^^
      test.met:9:13: passed to `test.__stmt.It.next` here
                try it.next() else { return safe }
                    ^^
      test.met:9:13: returned from `test.__stmt.It.next` here
                try it.next() else { return safe }
                    ^^^^^^^^^
      test.met:9:13: bound to `__try` here
                try it.next() else { return safe }
                    ^^^^^^^^^
      test.met:9:9: escapes here
                try it.next() else { return safe }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

The program has no name `__try`, so the self-hosted compiler leaves out that step.

```error:self-host
test.met:8:21: reference escaping its allocation scope (via block result)
            mut arr = [U8(1), U8(2), U8(3)]
            mut it = It(arr[..])
                        ^^^^^^^
            try it.next() else { return safe }
    trace:
      test.met:8:9: stored into `it` here
                mut it = It(arr[..])
                ^^^^^^^^^^^^^^^^^^^^
      test.met:9:13: passed to `test.__stmt.It.next` here
                try it.next() else { return safe }
                    ^^
      test.met:9:13: returned from `test.__stmt.It.next` here
                try it.next() else { return safe }
                    ^^^^^^^^^
      test.met:9:9: escapes here
                try it.next() else { return safe }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**an element that a `for` loop took from `next_slice` still points at what the iterator holds**

`Pieces` holds a slice of the function-local array `arr`. The elements are
references into that array, so the loop cannot return one of them. It does not
matter that they come out of a slice instead of out of `next`.

```metall
{
    struct Pieces { all []&Int }
    fun Pieces.next(p &mut Pieces) ?&Int { None() }
    fun Pieces.next_slice(p &mut Pieces) ?[]&Int { p.all }
    fun base(safe &Int) &Int {
        mut n = 1
        let arr = [&n]
        for x in Pieces(arr[..]) {
            return x
        }
        safe
    }
}
```

```error
test.met:7:20: reference escaping its allocation scope (via return)
            mut n = 1
            let arr = [&n]
                       ^^
            for x in Pieces(arr[..]) {
    trace:
      test.met:7:20: borrowed here
                let arr = [&n]
                           ^^
      test.met:7:9: stored into `arr` here
                let arr = [&n]
                ^^^^^^^^^^^^^^
      test.met:8:9: returned from `test.__stmt.Pieces.next_slice` here
                for x in Pieces(arr[..]) {
                ^
                    return x
                }
                ^
      test.met:8:9: bound to `__f2` here
                for x in Pieces(arr[..]) {
                ^
                    return x
                }
                ^
      test.met:8:9: stored into `x` here
                for x in Pieces(arr[..]) {
                ^
                    return x
                }
                ^
      test.met:9:20: escapes here
                    return x
                           ^
```

The program has no name `__f2`, so the self-hosted compiler leaves out that step. It
marks the value behind `in` for the call of `next_slice`, and the name `x` for the step into `x`.

```error:self-host
test.met:7:20: reference escaping its allocation scope (via return)
            mut n = 1
            let arr = [&n]
                       ^^
            for x in Pieces(arr[..]) {
    trace:
      test.met:7:20: borrowed here
                let arr = [&n]
                           ^^
      test.met:7:9: stored into `arr` here
                let arr = [&n]
                ^^^^^^^^^^^^^^
      test.met:8:18: returned from `test.__stmt.Pieces.next_slice` here
                for x in Pieces(arr[..]) {
                         ^^^^^^^^^^^^^^^
      test.met:8:13: bound to `x` here
                for x in Pieces(arr[..]) {
                    ^
      test.met:9:20: escapes here
                    return x
                           ^
```

**what `next` returns wrapped in a struct still points at what the iterator holds**

`next` wraps the slice in a `Chunk` and names it `c` before handing it back. The
`Chunk` still points at what `it.data` points at, here the parameter `p`.

```metall
{
    struct It { data []U8 }
    struct Chunk { bytes []U8 }
    fun It.next(it &mut It) ?Chunk {
        if it.data.len == 0 { None() } else {
            let c = Chunk(it.data[1..])
            c
        }
    }
    fun base(p []U8, safe []U8) Chunk {
        mut it = It(p)
        try it.next() else { return Chunk(safe) }
    }
}
```

```error
```

**an outer iterator handing on what its inner iterator returns**

`Outer.next` returns what `o.src.next()` returns, a slice of what the inner
iterator holds. That is the parameter `src`, so writing `v` into `out` is fine.

```metall
{
    struct Inner { data []U8 }
    fun Inner.next(s &mut Inner) ?[]U8 {
        if s.data.len == 0 { None() } else { s.data[0..1] }
    }
    struct Outer { src Inner }
    fun Outer.next(o &mut Outer) ?[]U8 {
        o.src.next()
    }
    fun fill(src []U8, out []mut []U8) void {
        mut it = Outer(Inner(src))
        match it.next() {
            case None:
            else v: out[0] = v
        }
    }
}
```

```error
```

**the same through a `&mut` field holding the inner iterator**

`Outer` holds the inner iterator by `&mut` here. What `next` returns is still a
slice of the parameter `src` and not of the local `inner`, so writing it into
`out` is fine.

```metall
{
    struct Inner { data []U8 }
    fun Inner.next(s &mut Inner) ?[]U8 {
        if s.data.len == 0 { None() } else { s.data[0..1] }
    }
    struct Outer { src &mut Inner }
    fun Outer.next(o &mut Outer) ?[]U8 {
        o.src.next()
    }
    fun fill(src []U8, out []mut []U8) void {
        mut inner = Inner(src)
        mut it = Outer(&mut inner)
        match it.next() {
            case None:
            else v: out[0] = v
        }
    }
}
```

```error
```

**an inner iterator over a local buffer cannot fill the caller's slice**

The inner iterator holds a slice of the local `buf` here, so what `next` returns
cannot be written into `out`.

```metall
{
    struct Inner { data []U8 }
    fun Inner.next(s &mut Inner) ?[]U8 {
        if s.data.len == 0 { None() } else { s.data[0..1] }
    }
    struct Outer { src &mut Inner }
    fun Outer.next(o &mut Outer) ?[]U8 {
        o.src.next()
    }
    fun fill(out []mut []U8) void {
        mut buf = [U8(1), U8(2), U8(3)]
        mut inner = Inner(buf[..])
        mut it = Outer(&mut inner)
        match it.next() {
            case None:
            else v: out[0] = v
        }
    }
}
```

```error
test.met:12:27: reference escaping its allocation scope (via mutation of outer variable)
            mut buf = [U8(1), U8(2), U8(3)]
            mut inner = Inner(buf[..])
                              ^^^^^^^
            mut it = Outer(&mut inner)
    trace:
      test.met:12:9: stored into `inner` here
                mut inner = Inner(buf[..])
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:9: stored into `it` here
                mut it = Outer(&mut inner)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:15: passed to `test.__stmt.Outer.next` here
                match it.next() {
                      ^^
      test.met:14:15: returned from `test.__stmt.Outer.next` here
                match it.next() {
                      ^^^^^^^^^
      test.met:16:21: bound to `v` here
                    else v: out[0] = v
                            ^^^^^^^^^^
      test.met:16:21: escapes here
                    else v: out[0] = v
                            ^^^^^^^^^^
```

**what `next` returns may be stored through `out` when the iterator holds a parameter**

`It.next` returns a slice of `it.data`, which is the parameter `p` and not
storage of `it`. So `out` receives a slice of what `p` points at, and that
outlives the call.

```metall
{
    struct It { data []U8 }
    fun It.next(it &mut It) ?[]U8 {
        if it.data.len == 0 { None() } else { it.data[1..] }
    }
    fun grab(p []U8, out &mut []U8) void {
        mut it = It(p)
        match it.next() {
            case None:
            else v: out.* = v
        }
    }
}
```

```error
```

**what `next` returns cannot be stored through `out` when the iterator holds a local array**

```metall
{
    struct It { data []U8 }
    fun It.next(it &mut It) ?[]U8 {
        if it.data.len == 0 { None() } else { it.data[1..] }
    }
    fun grab(out &mut []U8) void {
        mut arr = [U8(1), U8(2), U8(3)]
        mut it = It(arr[..])
        match it.next() {
            case None:
            else v: out.* = v
        }
    }
}
```

```error
test.met:8:21: reference escaping its allocation scope (via deref assignment)
            mut arr = [U8(1), U8(2), U8(3)]
            mut it = It(arr[..])
                        ^^^^^^^
            match it.next() {
    trace:
      test.met:8:9: stored into `it` here
                mut it = It(arr[..])
                ^^^^^^^^^^^^^^^^^^^^
      test.met:9:15: passed to `test.__stmt.It.next` here
                match it.next() {
                      ^^
      test.met:9:15: returned from `test.__stmt.It.next` here
                match it.next() {
                      ^^^^^^^^^
      test.met:11:21: bound to `v` here
                    else v: out.* = v
                            ^^^^^^^^^
      test.met:11:21: escapes here
                    else v: out.* = v
                            ^^^^^^^^^
```

## A write through a reference is seen by a later read through it

`r.data = arr[..]` stores the slice in what `r` points at, not in `r`, so
reading `r.data` back reads that slice. The borrow written in is the borrow read
out, which is why a block-local slice written through `r` cannot leave through
`r.data`.

**slice field written through a ref is seen by a later read through the ref**

```metall
{
    struct Holder { data []U8 }
    fun leak(safe []U8) []U8 {
        mut h = Holder(safe)
        let r = &mut h
        mut arr = [U8(1), U8(2)]
        r.data = arr[..]
        r.data
    }
}
```

```error
test.met:7:18: reference escaping its allocation scope (via block result)
            mut arr = [U8(1), U8(2)]
            r.data = arr[..]
                     ^^^^^^^
            r.data
    trace:
      test.met:7:9: stored into `r` here
                r.data = arr[..]
                ^^^^^^^^^^^^^^^^
      test.met:5:9: stored into `r` here
                let r = &mut h
                ^^^^^^^^^^^^^^
      test.met:8:9: escapes here
                r.data
                ^^^^^^
```

**slice element overwritten with a borrow is seen when indexed back out**

```metall
{
    fun leak(safe &mut Int) &mut Int {
        mut y = 7
        mut arr = [safe]
        mut dst = arr[..]
        dst[0] = &mut y
        dst[0]
    }
}
```

```error
test.met:6:18: reference escaping its allocation scope (via block result)
            mut dst = arr[..]
            dst[0] = &mut y
                     ^^^^^^
            dst[0]
    trace:
      test.met:6:18: borrowed here
                dst[0] = &mut y
                         ^^^^^^
      test.met:6:9: stored into `dst` here
                dst[0] = &mut y
                ^^^^^^^^^^^^^^^
      test.met:7:9: escapes here
                dst[0]
                ^^^^^^
```

**deref-assigned slice is seen by a later deref read**

```metall
{
    fun leak(safe []U8) []U8 {
        mut sl = safe
        let p = &mut sl
        mut arr = [U8(1), U8(2)]
        p.* = arr[..]
        p.*
    }
}
```

```error
test.met:6:15: reference escaping its allocation scope (via block result)
            mut arr = [U8(1), U8(2)]
            p.* = arr[..]
                  ^^^^^^^
            p.*
    trace:
      test.met:6:9: stored into `p` here
                p.* = arr[..]
                ^^^^^^^^^^^^^
      test.met:4:9: stored into `p` here
                let p = &mut sl
                ^^^^^^^^^^^^^^^
      test.met:7:9: escapes here
                p.*
                ^^^
```

**method side effect through a ref receiver is seen by a later field read**

```metall
{
    struct It { data []U8 }
    fun It.set(it &mut It, s []U8) void {
        it.data = s
    }
    fun leak(safe []U8) []U8 {
        mut it = It(safe)
        let r = &mut it
        mut arr = [U8(1), U8(2)]
        r.set(arr[..])
        r.data
    }
}
```

```error
test.met:10:15: reference escaping its allocation scope (via block result)
            mut arr = [U8(1), U8(2)]
            r.set(arr[..])
                  ^^^^^^^
            r.data
    trace:
      test.met:10:15: passed to `test.__stmt.It.set` here
                r.set(arr[..])
                      ^^^^^^^
      test.met:4:9: stored into `it` here
                it.data = s
                ^^^^^^^^^^^
      test.met:8:9: stored into `r` here
                let r = &mut it
                ^^^^^^^^^^^^^^^
      test.met:11:9: escapes here
                r.data
                ^^^^^^
```

## A function of another module

**setup lib module**

```metall
```

```module.lib
pub fun safe(a &Int) &Int { a }
pub fun leaky(a &Int) &Int {
    mut local = 42
    &local
}
```

**an escape inside an imported module is reported in that module's file**

```metall module
use lib

fun main() void {
    mut x = 42
    _ = lib.safe(&x)
    _ = lib.leaky(&x)
}
```

```error
lib/lib.met:4:5: reference escaping its allocation scope (via block result)
        mut local = 42
        &local
        ^^^^^^
    }
```

## Module Constants

**Module-level constants have static lifetime and can be referenced from functions**

```metall module
struct Foo { one Int }
let x = 42
let y = Foo(1)
let z = &x

fun take_ref(a &Int) Int { a.* }
fun take_struct_ref(a &Foo) Int { a.one }

fun main() void {
    let a = &x
    let b = &y
    _ = take_ref(a)
    _ = take_struct_ref(b)
    _ = take_ref(z)
}
```

```error
```

**Module-level constant ref does not escape (returned from function is fine)**

```metall module
let x = 42

fun get_ref() &Int { &x }

fun main() void {
    let r = get_ref()
    _ = r.*
}
```

```error
```

**keeping a module-level slice of a computed array is an error**

The `let` is an error. `[1 + 2, 40 + 2]` is built when the program starts, by
code that has returned before `main` runs, so `table` would be a slice of
memory that is gone. `main` indexes `table`, so `table` is kept in memory of
its own.

```metall module
let table = [1 + 2, 40 + 2][..]

fun main() void {
    DebugIntern.print_int(table[0])
}
```

```error
test.met:1:13: reference escaping its allocation scope (via mutation of outer variable)
    let table = [1 + 2, 40 + 2][..]
                ^^^^^^^^^^^^^^^^^^^
```

The self-hosted compiler works out both numbers, so the array is in the binary and never dies.

```error:self-host
```

## `defer`

**defer block reading local ref does not escape**

```metall
fun foo() void {
    let x = 42
    let r = &x
    defer { _ = r.* }
}
```

```error
```

**defer block writing a plain value through a `&mut` param is valid**

```metall
fun foo(out &mut Int) void {
    let x = 42
    defer { out.* = x }
}
```

```error
```

**defer block cannot store local ref in outer variable**

```metall
{
    mut y = 0
    mut r = &y
    {
        mut x = 42
        defer { r = &x }
    }
}
```

```error
test.met:6:21: reference escaping its allocation scope (via mutation of outer variable)
            mut x = 42
            defer { r = &x }
                        ^^
        }
```

**a `defer` that reads from an arena created after it is allowed**

Nothing is reported. `p = @a.new(5)` makes `p` point into `@a`, and the
`defer` written above `let @a` reads `p.*`. A block runs its `defer` bodies
before it destroys its arenas, so `@a` is still alive at that read.

```metall
fun foo() void {
    let zero = 0
    mut p = &zero
    defer { DebugIntern.print_int(p.*) }
    let @a = Arena()
    p = @a.new(5)
}
```

```error
```

## FFI

**what is stored into memory an extern returned is not checked**

The compiler knows nothing about memory an extern returns. It does not know
when that memory is freed or who else holds it. So it does not check what is
stored there. The `unsafe` at the call of `get_cell` answers for it.

```metall module
extern fun get_cell() &mut &Int

fun main() void {
    let p = unsafe get_cell()
    {
        let local = 1
        p.* = &local
    }
}
```

```error
```

**the same holds when another function fetched the memory**

`cell` only passes on what `get_cell` returned.

```metall module
extern fun get_cell() &mut &Int

fun cell() &mut &Int {
    unsafe get_cell()
}

fun main() void {
    let p = cell()
    let local = 1
    p.* = &local
}
```

```error
```

**a function may store its argument there**

```metall module
extern fun get_cell() &mut &Int

fun stash(x &Int) void {
    let p = unsafe get_cell()
    p.* = x
}

fun main() void {
    let local = 7
    stash(&local)
}
```

```error
```

**a page from `malloc` may hold the address of a local buffer**

`add_page` writes the address of the page before into the new page, and the
first page is `buf`. Pages that are linked like this can start in a buffer on
the stack.

```metall module
use std.ffi

extern fun malloc(size Int) ffi.PtrMut<U8>

struct Pages { last ffi.PtrMut<U8> }

fun add_page(p &mut Pages) void {
    let page = unsafe malloc(64)
    let link = unsafe page.cast_ptr.<ffi.PtrMut<U8>>()
    unsafe link.write(p.last)
    p.last = page
}

fun main() void {
    mut buf = [32 of U8(0)][..]
    mut p = Pages(ffi.slice_ptr_mut.<U8>(buf))
    add_page(&mut p)
}
```

```error
```

**a store through a reference that may also point at a variable is still checked**

`p` points at `cell` or at memory `get_cell` returned. `cell` outlives `local`.

```metall module
extern fun get_cell() &mut &Int

fun main() void {
    mut n = 1
    mut cell = &n
    mut p = &mut cell
    if n > 0 {
        p = unsafe get_cell()
    }
    {
        mut local = 7
        p.* = &local
    }
}
```

```error
test.met:12:15: reference escaping its allocation scope (via deref assignment)
            mut local = 7
            p.* = &local
                  ^^^^^^
        }
```

**Ptr to stack variable escapes via return**

```metall module
use std.ffi

fun leak() ffi.Ptr<Int> {
    mut x = 42
    ffi.ref_ptr.<Int>(&x)
}

fun main() void { _ = leak() }
```

```error
test.met:5:23: reference escaping its allocation scope (via block result)
        mut x = 42
        ffi.ref_ptr.<Int>(&x)
                          ^^
    }
```

**Ptr.as_slice from arena-allocated memory escapes**

```metall module
use std.ffi

fun get_slice() []Int {
    let @a = Arena()
    let data = @a.slice.<Int>(3, 0)
    let p = ffi.slice_ptr.<Int>(data)
    unsafe p.as_slice(3)
}

fun main() void { _ = get_slice() }
```

```error
test.met:7:12: reference escaping its allocation scope (via block result)
        let p = ffi.slice_ptr.<Int>(data)
        unsafe p.as_slice(3)
               ^^^^^^^^^^^^^
    }
    trace:
      test.met:4:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:4:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:5:5: stored into `data` here
            let data = @a.slice.<Int>(3, 0)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:5: stored into `p` here
            let p = ffi.slice_ptr.<Int>(data)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:12: escapes here
            unsafe p.as_slice(3)
                   ^^^^^^^^^^^^^
```

**a foreign function is not assumed to store one argument into another**

`leak` compiles. `keep` is foreign, so nothing is assumed about what it does
with its arguments. By its types it could store `src` into `dst`, and `slot`
would then point at `short` after `leak` returned. The `unsafe` at the call
answers for that. The case fails with a report at the call if a foreign
function is read like a fun value of the same type.

```metall module
extern fun keep(dst &mut &Int, src &Int) void

fun leak(long &Int) &Int {
    let short = 2
    mut slot = long
    unsafe keep(&mut slot, &short)
    slot
}

fun main() void {
    let long = 1
    _ = leak(&long)
}
```

```error
```

**calling a foreign function through a fun value is judged like the call by its name**

`leak` compiles. `f` holds the foreign `keep`. Nothing is known about what a
foreign function does with its arguments, and the `unsafe` at the call answers
for it. That is the same through `f` as by its name.

```metall module
extern fun keep(dst &mut &Int, src &Int) void

fun leak(long &Int) &Int {
    let short = 2
    mut slot = long
    let f = keep
    unsafe f(&mut slot, &short)
    slot
}

fun main() void {
    let long = 1
    _ = leak(&long)
}
```

```error
```

**calling a foreign function with a union is allowed while a match arm holds a reference into it**

The call of `reset` compiles. `x` points into the `A` inside `u`, and `reset`
is handed `&mut u`, so it could put a `B` there. A foreign function is not
assumed to do that, and the `unsafe` at the call answers for what `reset`
really writes.

```metall module
struct A { v Int }
struct B { v Int }
union U = A | B

extern fun reset(u &mut U) void

fun confuse() Int {
    mut u = U(A(1))
    match &mut u {
        case A &mut x: {
            unsafe reset(&mut u)
            x.v
        }
        case B &mut y: y.v
    }
}

fun main() void {
    _ = confuse()
}
```

```error
```

**Ptr from extern function has no lifetime (can escape)**

```metall module
use std.ffi

extern fun get_buf() ffi.Ptr<U8>

fun get_slice() []U8 {
    let p = unsafe get_buf()
    unsafe p.as_slice(10)
}

fun main() void { _ = get_slice() }
```

```error
```

**Ptr.cast_ptr keeps the receiver's borrow of the arena**

```metall module
use std.ffi

fun leak() ffi.Ptr<U8> {
    let @a = Arena()
    let data = @a.slice.<Int>(3, 0)
    let p = ffi.slice_ptr.<Int>(data)
    unsafe p.cast_ptr.<U8>()
}

fun main() void { _ = leak() }
```

```error
test.met:7:12: reference escaping its allocation scope (via block result)
        let p = ffi.slice_ptr.<Int>(data)
        unsafe p.cast_ptr.<U8>()
               ^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:4:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:4:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:5:5: stored into `data` here
            let data = @a.slice.<Int>(3, 0)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:5: stored into `p` here
            let p = ffi.slice_ptr.<Int>(data)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:12: escapes here
            unsafe p.cast_ptr.<U8>()
                   ^^^^^^^^^^^^^^^^^
```

**PtrMut.cast_ptr keeps the receiver's borrow of the arena**

```metall module
use std.ffi

fun leak() ffi.PtrMut<U8> {
    let @a = Arena()
    let data = @a.slice.<Int>(3, 0)
    let p = ffi.slice_ptr_mut.<Int>(data)
    unsafe p.cast_ptr.<U8>()
}

fun main() void { _ = leak() }
```

```error
test.met:7:12: reference escaping its allocation scope (via block result)
        let p = ffi.slice_ptr_mut.<Int>(data)
        unsafe p.cast_ptr.<U8>()
               ^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:4:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:4:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:5:5: stored into `data` here
            let data = @a.slice.<Int>(3, 0)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:5: stored into `p` here
            let p = ffi.slice_ptr_mut.<Int>(data)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:12: escapes here
            unsafe p.cast_ptr.<U8>()
                   ^^^^^^^^^^^^^^^^^
```

**ffi.Ptr inside a struct keeps its lifetime through a `try` unwrap**

An `ffi.Ptr` derived from arena memory carries that arena's lifetime even when it
sits in a struct field. Unwrapping the `!Box` with `try` must keep that borrow, so
returning the unwrapped `Box` past its arena escapes.

```metall module
use std.ffi

struct Box { p ffi.Ptr<Int> }

fun alloc(@a Arena) !Box {
    let s = unsafe @a.slice_uninit.<Int>(1)
    Box(ffi.slice_ptr_mut.<Int>(s).as_ptr())
}

fun leak() !Box {
    let @a = Arena()
    try alloc(@a)
}

fun main() void { _ = try leak() else { return void } }
```

```error
test.met:12:5: reference escaping its allocation scope (via block result)
        let @a = Arena()
        try alloc(@a)
        ^^^^^^^^^^^^^
    }
    trace:
      test.met:11:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:11:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:12:15: passed to `main.alloc` here
            try alloc(@a)
                      ^^
      test.met:12:9: returned from `main.alloc` here
            try alloc(@a)
                ^^^^^^^^^
      test.met:12:9: bound to `__try` here
            try alloc(@a)
                ^^^^^^^^^
      test.met:12:5: wrapped into a union here
            try alloc(@a)
            ^^^^^^^^^^^^^
      test.met:12:5: escapes here
            try alloc(@a)
            ^^^^^^^^^^^^^
```

The self-hosted compiler leaves out the step with `__try`, because the program has no such name.

```error:self-host
test.met:12:5: reference escaping its allocation scope (via block result)
        let @a = Arena()
        try alloc(@a)
        ^^^^^^^^^^^^^
    }
    trace:
      test.met:11:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:11:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:12:15: passed to `main.alloc` here
            try alloc(@a)
                      ^^
      test.met:12:9: returned from `main.alloc` here
            try alloc(@a)
                ^^^^^^^^^
      test.met:12:5: wrapped into a union here
            try alloc(@a)
            ^^^^^^^^^^^^^
      test.met:12:5: escapes here
            try alloc(@a)
            ^^^^^^^^^^^^^
```

## Shape

**a generic function cannot return what a shape method hands back for its local**

```metall
{
    shape Shape {
        fun Shape.escape(s Shape, a &Int) &Int
    }
    struct Foo { }
    fun Foo.escape(f Foo, a &Int) &Int { a }
    fun bar<T Shape>(t T) &Int {
        mut a = 42
        t.escape(&a)
    }
    let r = {
        mut f = Foo()
        bar.<Foo>(f)
    }
    r
}
```

```error
test.met:9:18: reference escaping its allocation scope (via block result)
            mut a = 42
            t.escape(&a)
                     ^^
        }
```

**a generic function that does not keep `t` may be given a short-lived `t`**

```metall
{
    shape HasRef { fun HasRef.get(t HasRef) &Int }
    struct Foo { one &Int }
    struct Bar { one &Int }
    fun Foo.get(t Foo) &Int { t.one }
    fun baz<T HasRef>(t T, b &mut Bar) void { b.one = b.one }
    let x = 42
    mut y = Bar(&x)
    {
        let z = 99
        baz.<Foo>(Foo(&z), &mut y)
    }
}
```

```error
```

**a generic function that stores `t.get()` into `b` cannot be given a short-lived `t`**

```metall
{
    shape HasRef { fun HasRef.get(t HasRef) &Int }
    struct Foo { one &Int }
    struct Bar { one &Int }
    fun Foo.get(t Foo) &Int { t.one }
    fun baz<T HasRef>(t T, b &mut Bar) void { b.one = t.get() }
    mut x = 42
    mut y = Bar(&x)
    {
        mut z = 99
        baz.<Foo>(Foo(&z), &mut y)
    }
}
```

```error
test.met:11:23: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            baz.<Foo>(Foo(&z), &mut y)
                          ^^
        }
    trace:
      test.met:11:23: borrowed here
                baz.<Foo>(Foo(&z), &mut y)
                              ^^
      test.met:11:19: passed to `test.baz<Foo>` here
                baz.<Foo>(Foo(&z), &mut y)
                          ^^^^^^^
      test.met:6:55: passed to `test.__stmt.Foo.get` here
            fun baz<T HasRef>(t T, b &mut Bar) void { b.one = t.get() }
                                                              ^
      test.met:6:55: returned from `test.__stmt.Foo.get` here
            fun baz<T HasRef>(t T, b &mut Bar) void { b.one = t.get() }
                                                              ^^^^^^^
      test.met:6:47: stored into `b` here
            fun baz<T HasRef>(t T, b &mut Bar) void { b.one = t.get() }
                                                      ^^^^^^^^^^^^^^^
      test.met:11:9: escapes here
                baz.<Foo>(Foo(&z), &mut y)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

The self-hosted compiler also names the block for a generic function, as it does for the method `get`.

```error:self-host
test.met:11:23: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            baz.<Foo>(Foo(&z), &mut y)
                          ^^
        }
    trace:
      test.met:11:23: borrowed here
                baz.<Foo>(Foo(&z), &mut y)
                              ^^
      test.met:11:19: passed to `test.__stmt.baz<Foo>` here
                baz.<Foo>(Foo(&z), &mut y)
                          ^^^^^^^
      test.met:6:55: passed to `test.__stmt.Foo.get` here
            fun baz<T HasRef>(t T, b &mut Bar) void { b.one = t.get() }
                                                              ^
      test.met:6:55: returned from `test.__stmt.Foo.get` here
            fun baz<T HasRef>(t T, b &mut Bar) void { b.one = t.get() }
                                                              ^^^^^^^
      test.met:6:47: stored into `b` here
            fun baz<T HasRef>(t T, b &mut Bar) void { b.one = t.get() }
                                                      ^^^^^^^^^^^^^^^
      test.met:11:9: escapes here
                baz.<Foo>(Foo(&z), &mut y)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a shape method taking `&mut self` need not store its argument into self**

`Foo.do` reads `x.len` and writes an `Int`, so the block-local slice `a[..]`
does not reach `f`. A `&mut self` parameter alone is not a store.

```metall
{
    shape S {
        fun S.do(s &mut S, x []Int) void
    }

    struct Foo { n Int }

    fun Foo.do(f &mut Foo, x []Int) void {
        f.n = x.len
    }

    fun bar<T S>(t &mut T) void {
        let a = [1, 2, 3]
        t.do(a[..])
    }

    mut f = Foo(0)
    bar.<Foo>(&mut f)
}
```

```error
```

**a shape method that does not keep its argument may be given a local reference**

```metall
{
    shape S {
        fun S.do(s &mut S, x &Int) void
    }
    struct Foo { n Int }
    fun Foo.do(f &mut Foo, x &Int) void {
        f.n = 1
    }
    fun bar<T S>(t &mut T) void {
        let a = 123
        t.do(&a)
    }
    mut f = Foo(0)
    bar.<Foo>(&mut f)
}
```

```error
```

**shape method can store ref when lifetime fits**

```metall
{
    shape Store<Item> {
        fun Store.put(s &mut Store, value Item) void
    }
    struct RefStore { one &Int }
    fun RefStore.put(s &mut RefStore, value &Int) void {
        s.one = value
    }
    fun put_value<S Store<&Int>>(s &mut S, value &Int) void {
        s.put(value)
    }
    let initial = 0
    mut store = RefStore(&initial)
    let next = 1
    put_value(&mut store, &next)
}
```

```error
```

**shape method stored ref escapes through mut self**

```metall
{
    shape S {
        fun S.do(s &mut S, x &Int) void
    }
    struct Foo { one &Int }
    fun Foo.do(f &mut Foo, x &Int) void {
        f.one = x
    }
    fun bar<T S>(t &mut T) void {
        mut a = 123
        t.do(&a)
    }
    mut z = 0
    mut f = Foo(&z)
    bar.<Foo>(&mut f)
}
```

```error
test.met:11:14: reference escaping its allocation scope (via mutation of outer variable)
            mut a = 123
            t.do(&a)
                 ^^
        }
    trace:
      test.met:11:14: borrowed here
                t.do(&a)
                     ^^
      test.met:11:14: passed to `test.__stmt.Foo.do` here
                t.do(&a)
                     ^^
      test.met:7:9: stored into `f` here
                f.one = x
                ^^^^^^^^^
      test.met:11:9: escapes here
                t.do(&a)
                ^^^^^^^^
```

## `noescape` parameters

**a `noescape` reference parameter cannot be returned**

```metall
{
    fun leak(x noescape &Int) &Int { x }
}
```

```error
test.met:2:14: noescape parameter "x" must not escape through the return value
    {
        fun leak(x noescape &Int) &Int { x }
                 ^^^^^^^^^^^^^^^
    }
```

**the value behind a `noescape` reference may be returned**

```metall
{
    fun read(x noescape &Int) Int { x.* }
}
```

```error
```

**a reference field read through a `noescape` parameter cannot be returned**

```metall
{
    struct Holder { r &Int }
    fun steal(h noescape &Holder) &Int { h.r }
}
```

```error
test.met:3:15: noescape parameter "h" must not escape through the return value
        struct Holder { r &Int }
        fun steal(h noescape &Holder) &Int { h.r }
                  ^^^^^^^^^^^^^^^^^^
    }
```

**a slice field read through a `noescape` parameter cannot be returned**

```metall
{
    struct Data { items []Int }
    fun steal(d noescape &Data) []Int { d.items }
}
```

```error
test.met:3:15: noescape parameter "d" must not escape through the return value
        struct Data { items []Int }
        fun steal(d noescape &Data) []Int { d.items }
                  ^^^^^^^^^^^^^^^^
    }
```

**a `noescape` slice parameter cannot be returned**

```metall
{
    fun steal(s noescape []Int) []Int { s }
}
```

```error
test.met:2:15: noescape parameter "s" must not escape through the return value
    {
        fun steal(s noescape []Int) []Int { s }
                  ^^^^^^^^^^^^^^^^
    }
```

**the value behind a `noescape` reference may be written through another parameter**

```metall
{
    fun store(dst &mut Int, src noescape &Int) void { dst.* = src.* }
}
```

```error
```

**a `noescape` reference cannot be stored through another parameter**

```metall
{
    struct Box { r &Int }
    fun store(dst &mut Box, src noescape &Int) void { dst.* = Box(src) }
}
```

```error
test.met:3:29: noescape parameter "src" must not escape through other parameters
        struct Box { r &Int }
        fun store(dst &mut Box, src noescape &Int) void { dst.* = Box(src) }
                                ^^^^^^^^^^^^^^^^^
    }
```

**a `noescape` slice cannot be stored through another parameter**

A slice borrows its backing storage, so storing a `noescape` slice param into a
`&mut` param leaks it through that parameter just as storing a `noescape` ref
would.

```metall
{
    struct Buf { data []U8 }
    fun store(dst &mut Buf, src noescape []U8) void { dst.* = Buf(src) }
}
```

```error
test.met:3:29: noescape parameter "src" must not escape through other parameters
        struct Buf { data []U8 }
        fun store(dst &mut Buf, src noescape []U8) void { dst.* = Buf(src) }
                                ^^^^^^^^^^^^^^^^^
    }
```

**a closure that keeps its `noescape` argument in a capture is an error twice**

The closure writes `inner` into the captured `stash`, which `main` reads after
`with_temp`'s `tmp` is gone. That is reported at `f(&mut tmp)`. The closure
also takes the `noescape` of the fun type it is passed as, and it breaks that
promise where it is written.

```metall module
fun with_temp(f fun(noescape &mut Int) void) void {
    mut tmp = 42
    f(&mut tmp)
}

fun main() void {
    mut fallback = 7
    mut stash = &mut fallback
    with_temp(fun[&mut stash](inner &mut Int) void { stash.* = inner })
    DebugIntern.print_int(stash.*)
}
```

```error
test.met:9:31: noescape parameter "inner" must not escape through other parameters
        mut stash = &mut fallback
        with_temp(fun[&mut stash](inner &mut Int) void { stash.* = inner })
                                  ^^^^^^^^^^^^^^
        DebugIntern.print_int(stash.*)

test.met:3:7: reference escaping its allocation scope (via mutation of outer variable)
        mut tmp = 42
        f(&mut tmp)
          ^^^^^^^^
    }
    test.met:9:5: a fun value is handed to `main.with_temp` here
            with_temp(fun[&mut stash](inner &mut Int) void { stash.* = inner })
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:3:7: borrowed here
            f(&mut tmp)
              ^^^^^^^^
      test.met:3:7: passed to a called fun value here
            f(&mut tmp)
              ^^^^^^^^
      test.met:9:54: stored into `stash` here
            with_temp(fun[&mut stash](inner &mut Int) void { stash.* = inner })
                                                             ^^^^^^^^^^^^^^^
      test.met:3:5: escapes here
            f(&mut tmp)
            ^^^^^^^^^^^
```

**a closure that keeps the arena of its `noescape` argument in a capture is an error**

An arena in a field is part of what must not get out. Whoever holds `kept`
could allocate in the arena of `k` later.

```metall
{
    struct Keeper { @a Arena }
    fun run(f fun(noescape &mut Keeper) void, k &mut Keeper) void { f(k) }
    fun main_() void {
        let @a = Arena()
        mut keeper = Keeper(@a)
        mut kept = Keeper(@a)
        run(fun[&mut kept](k &mut Keeper) void { kept.* = Keeper(k.@a) }, &mut keeper)
    }
}
```

```error
test.met:8:28: noescape parameter "k" must not escape through other parameters
            mut kept = Keeper(@a)
            run(fun[&mut kept](k &mut Keeper) void { kept.* = Keeper(k.@a) }, &mut keeper)
                               ^^^^^^^^^^^^^
        }
```

**storing another parameter into a `noescape` parameter is allowed**

`fill` compiles. `noescape` says that nothing of `dst` gets out. It says
nothing about what gets into `dst`, so `src` may be stored there as in any
other parameter.

```metall
{
    struct Box { r &Int }
    fun fill(dst noescape &mut Box, src &Int) void { dst.r = src }
}
```

```error
```

**calling a function that stores an argument into its `noescape` parameter is an error when the argument dies first**

`fill(&mut b, &short)` is an error. `fill` stores `src` into `dst`, so after
the call `b.r` points at `short`, and `short` dies before `b` does. Without the
report `main_` would read a dead `short` through `b.r`. The store is checked at
the call like a store into any other parameter.

```metall
{
    struct Box { r &Int }
    fun fill(dst noescape &mut Box, src &Int) void { dst.r = src }
    fun main_() void {
        mut long = 1
        mut b = Box(&long)
        {
            mut short = 2
            fill(&mut b, &short)
        }
        DebugIntern.print_int(b.r.*)
    }
}
```

```error
test.met:9:26: reference escaping its allocation scope (via mutation of outer variable)
                mut short = 2
                fill(&mut b, &short)
                             ^^^^^^
            }
    trace:
      test.met:9:26: borrowed here
                    fill(&mut b, &short)
                                 ^^^^^^
      test.met:9:26: passed to `test.__stmt.fill` here
                    fill(&mut b, &short)
                                 ^^^^^^
      test.met:3:54: stored into `dst` here
            fun fill(dst noescape &mut Box, src &Int) void { dst.r = src }
                                                             ^^^^^^^^^^^
      test.met:9:13: escapes here
                    fill(&mut b, &short)
                    ^^^^^^^^^^^^^^^^^^^^
```

**a closure may store what it captured into a `noescape` parameter**

The closure writes the captured `r` into `dst`. `noescape` says that nothing of
the argument gets out. It does not say what may be put into it. `x` lives as
long as `b`, so the store is fine.

```metall
{
    struct Box { r &Int }
    fun run(f fun(noescape &mut Box) void, b &mut Box) void { f(b) }
    fun main_() void {
        let x = 1
        let r = &x
        mut b = Box(r)
        run(fun[r](dst &mut Box) void { dst.r = r }, &mut b)
    }
}
```

```error
```

**a `noescape` parameter stored into memory an extern returned is not checked**

Nothing stored into such memory is checked, so `noescape` is not checked there
either. The `unsafe` at the call of `get_cell` answers for what `stash` keeps.

```metall module
extern fun get_cell() &mut &Int

fun stash(x noescape &Int) void {
    let p = unsafe get_cell()
    p.* = x
}

fun main() void {
    let local = 7
    stash(&local)
}
```

```error
```

**what a function allocated in a `noescape` arena cannot be returned**

What an arena allocates is part of the arena. `noescape` on the arena says that
nothing of it gets out, so the function can use the arena only for its own
work.

```metall
{
    fun make(@a noescape Arena) &mut Int {
        @a.new(0)
    }
}
```

```error
test.met:2:14: noescape parameter "@a" must not escape through the return value
    {
        fun make(@a noescape Arena) &mut Int {
                 ^^^^^^^^^^^^^^^^^
            @a.new(0)
```

**a value read from what a function allocated in a `noescape` arena may be returned**

```metall
{
    fun count(@a noescape Arena) Int {
        let n = @a.new(1)
        n.*
    }
}
```

```error
```

**a `noescape` arena cannot be returned in a struct**

```metall
{
    struct Holder { @a Arena }
    fun keep(@a noescape Arena) Holder {
        Holder(@a)
    }
}
```

```error
test.met:3:14: noescape parameter "@a" must not escape through the return value
        struct Holder { @a Arena }
        fun keep(@a noescape Arena) Holder {
                 ^^^^^^^^^^^^^^^^^
            Holder(@a)
```

## `nostore` parameters

A `nostore` parameter is a promise by the function. The function stores
nothing into what that parameter reaches, unless the parameter brought it
along itself. What came in through another parameter, what a closure captured
and memory of an arena that came in another way all count as "from outside".

**storing another parameter into a `nostore` parameter is an error**

```metall
{
    struct Box { r &Int }
    fun set(dst nostore &mut Box, src &Int) void {
        dst.r = src
    }
}
```

```error
test.met:4:9: what came in through parameter "src" cannot be stored into nostore parameter "dst"
        fun set(dst nostore &mut Box, src &Int) void {
            dst.r = src
            ^^^^^^^^^^^
        }
```

**storing the number behind another parameter into a `nostore` parameter is allowed**

A number is no reference, so nothing of `src` is in `dst` after the call.

```metall
{
    fun set(dst nostore &mut Int, src &Int) void {
        dst.* = src.*
    }
}
```

```error
```

**storing a string literal into a `nostore` parameter is allowed**

A string literal belongs to no caller.

```metall
{
    struct Named { name Str }
    fun reset(n nostore &mut Named) void {
        n.name = "none"
    }
}
```

```error
```

**two references behind a `nostore` parameter may trade places**

Both references came in with `p`.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun swap(p nostore &mut Pair) void {
        let t = p.a
        p.a = p.b
        p.b = t
    }
}
```

```error
```

**a `nostore` parameter may be stored into another parameter**

`nostore` says that nothing gets into `src`. It says nothing about what gets
out of it.

```metall
{
    struct Box { r &Int }
    fun keep(dst &mut Box, src nostore &Int) void {
        dst.r = src
    }
}
```

```error
```

**calling a function that stores another parameter into the `nostore` parameter is an error**

`relay` stores nothing itself. `set` does it for `relay`, and the report shows
both lines.

```metall
{
    struct Box { r &Int }
    fun set(dst &mut Box, src &Int) void {
        dst.r = src
    }
    fun relay(dst nostore &mut Box, src &Int) void {
        set(dst, src)
    }
}
```

```error
test.met:7:18: what came in through parameter "src" cannot be stored into nostore parameter "dst"
        fun relay(dst nostore &mut Box, src &Int) void {
            set(dst, src)
                     ^^^
        }
    trace:
      test.met:7:18: passed to `test.__stmt.set` here
                set(dst, src)
                         ^^^
      test.met:4:9: stored into `dst` here
                dst.r = src
                ^^^^^^^^^^^
```

**one value that a call stores twice into a `nostore` parameter is reported once**

`push` stores `r` into the list. The next `push` grows the list and copies `r`
into the new memory. The report shows the store that let `r` in.

```metall
{
    struct Refs {
        data []mut &Int
        @a Arena
    }
    fun push(l &mut Refs, r &Int) void {
        l.data = unsafe l.@a.grow_uninit.<&Int>(l.data, 2)
        l.data[1] = r
    }
    fun add(l nostore &mut Refs, r &Int) void {
        push(l, r)
    }
}
```

```error
test.met:11:17: what came in through parameter "r" cannot be stored into nostore parameter "l"
        fun add(l nostore &mut Refs, r &Int) void {
            push(l, r)
                    ^
        }
    trace:
      test.met:11:17: passed to `test.__stmt.push` here
                push(l, r)
                        ^
      test.met:8:9: stored into `l` here
                l.data[1] = r
                ^^^^^^^^^^^^^
```

**two values that are stored into a `nostore` parameter are two errors**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun set(dst nostore &mut Pair, one &Int, two &Int) void {
        dst.a = one
        dst.b = two
    }
}
```

```error
test.met:7:9: what came in through parameter "one" cannot be stored into nostore parameter "dst"
        fun set(dst nostore &mut Pair, one &Int, two &Int) void {
            dst.a = one
            ^^^^^^^^^^^
            dst.b = two

test.met:8:9: what came in through parameter "two" cannot be stored into nostore parameter "dst"
            dst.a = one
            dst.b = two
            ^^^^^^^^^^^
        }
```

**one value that two statements store into a `nostore` parameter is two errors**

The second store does not follow from the first. Each of them lets `r` in.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun set(dst nostore &mut Pair, r &Int) void {
        dst.a = r
        dst.b = r
    }
}
```

```error
test.met:7:9: what came in through parameter "r" cannot be stored into nostore parameter "dst"
        fun set(dst nostore &mut Pair, r &Int) void {
            dst.a = r
            ^^^^^^^^^
            dst.b = r

test.met:8:9: what came in through parameter "r" cannot be stored into nostore parameter "dst"
            dst.a = r
            dst.b = r
            ^^^^^^^^^
        }
```

**storing another parameter through a reference that a `nostore` struct value holds is an error**

`h` is a copy, and `h.box` still points at the caller's `Box`.

```metall
{
    struct Box { r &Int }
    struct Holder { box &mut Box }
    fun set(h nostore Holder, src &Int) void {
        h.box.r = src
    }
}
```

```error
test.met:5:9: what came in through parameter "src" cannot be stored into nostore parameter "h"
        fun set(h nostore Holder, src &Int) void {
            h.box.r = src
            ^^^^^^^^^^^^^
        }
```

**storing memory of an arena that is another parameter into a `nostore` parameter is an error**

```metall
{
    struct Data { bytes []U8 }
    fun fill(dst nostore &mut Data, @a Arena) void {
        dst.bytes = @a.slice(4, U8(0))
    }
}
```

```error
test.met:4:9: what came in through parameter "@a" cannot be stored into nostore parameter "dst"
        fun fill(dst nostore &mut Data, @a Arena) void {
            dst.bytes = @a.slice(4, U8(0))
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
```

**a `nostore` parameter may grow in an arena that it holds itself**

The arena came in with `w`, and so did the memory it hands out.

```metall
{
    struct Data { bytes []U8 }
    struct Writer {
        @a Arena
        d &mut Data
    }
    fun grow(w nostore &mut Writer) void {
        w.d.bytes = w.@a.slice(4, U8(0))
    }
}
```

```error
```

**storing another parameter into memory from the arena of a `nostore` parameter is an error**

The slice is memory of `l.@a`, so the slice itself may be stored. It is filled
with `r`, and `r` came in another way.

```metall
{
    struct Log {
        @a Arena
        seen []&Int
    }
    fun add(l nostore &mut Log, r &Int) void {
        l.seen = l.@a.slice(1, r)
    }
}
```

```error
test.met:7:18: what came in through parameter "r" cannot be stored into nostore parameter "l"
        fun add(l nostore &mut Log, r &Int) void {
            l.seen = l.@a.slice(1, r)
                     ^^^^^^^^^^^^^^^^
        }
```

**a generic function that stores a `T` into its `nostore` parameter is an error when `T` holds a reference**

`put` is checked with the types it is called with. `T` is `&Int` here.

```metall
{
    struct Cell<T> { v T }
    fun put<T>(dst nostore &mut Cell<T>, v T) void {
        dst.v = v
    }
    fun main_() void {
        let zero = 0
        let one = 1
        mut cell = Cell<&Int>(&zero)
        put(&mut cell, &one)
    }
}
```

```error
test.met:4:9: what came in through parameter "v" cannot be stored into nostore parameter "dst"
        fun put<T>(dst nostore &mut Cell<T>, v T) void {
            dst.v = v
            ^^^^^^^^^
        }
```

**the same function is allowed when `T` holds no reference**

```metall
{
    struct Cell<T> { v T }
    fun put<T>(dst nostore &mut Cell<T>, v T) void {
        dst.v = v
    }
    fun main_() void {
        mut cell = Cell<Int>(0)
        put(&mut cell, 1)
    }
}
```

```error
```

**a closure that stores a reference capture into its `nostore` parameter is an error**

```metall
{
    struct Box { r &Int }
    fun main_() void {
        mut zero = 0
        mut one = 1
        mut box = Box(&zero)
        mut set = fun[&one](b nostore &mut Box) void {
            b.r = one
        }
        set(&mut box)
    }
}
```

```error
test.met:8:13: what the closure captured cannot be stored into nostore parameter "b"
            mut set = fun[&one](b nostore &mut Box) void {
                b.r = one
                ^^^^^^^^^
            }
```

**a closure that stores a value capture into its `nostore` parameter is an error**

`r` is captured by value. The value is a reference, and the closure did not
get it from `b`.

```metall
{
    struct Box { r &Int }
    fun main_() void {
        mut zero = 0
        mut one = 1
        mut r = &one
        mut box = Box(&zero)
        mut set = fun[r](b nostore &mut Box) void {
            b.r = r
        }
        set(&mut box)
    }
}
```

```error
test.met:9:13: what the closure captured cannot be stored into nostore parameter "b"
            mut set = fun[r](b nostore &mut Box) void {
                b.r = r
                ^^^^^^^
            }
```

**a closure that only reads its captures may change its `nostore` parameter**

```metall
{
    struct Counter { n Int }
    fun main_() void {
        let step = 2
        mut counter = Counter(0)
        let add = fun[&step](c nostore &mut Counter) void {
            c.n += step.*
        }
        add(&mut counter)
    }
}
```

```error
```

**a closure takes `nostore` from the fun type it is passed as**

The closure does not say `nostore`. `with_box` asks for it, so the closure
makes the promise and breaks it where it is written.

```metall
{
    struct Box { r &Int }
    fun with_box(b &mut Box, f fun(nostore &mut Box) void) void {
        f(b)
    }
    fun main_() void {
        mut zero = 0
        mut one = 1
        mut box = Box(&zero)
        with_box(&mut box, fun[&one](b &mut Box) void {
            b.r = one
        })
    }
}
```

```error
test.met:11:13: what the closure captured cannot be stored into nostore parameter "b"
            with_box(&mut box, fun[&one](b &mut Box) void {
                b.r = one
                ^^^^^^^^^
            })
```

**handing a `nostore` parameter to a fun value that stores its capture there is an error**

`apply` stores nothing itself. The closure that `main_` passes does it for
`apply`, so `apply` breaks its promise for that closure.

```metall
{
    struct Box { r &Int }
    fun apply(dst nostore &mut Box, f fun(&mut Box) void) void {
        f(dst)
    }
    fun main_() void {
        mut zero = 0
        mut one = 1
        mut box = Box(&zero)
        apply(&mut box, fun[&one](b &mut Box) void {
            b.r = one
        })
    }
}
```

```error
test.met:4:9: what came in through parameter "f" cannot be stored into nostore parameter "dst"
        fun apply(dst nostore &mut Box, f fun(&mut Box) void) void {
            f(dst)
            ^
        }
    test.met:10:9: a fun value is handed to `test.__stmt.apply` here
                apply(&mut box, fun[&one](b &mut Box) void {
                ^
                    b.r = one
                })
                 ^
    trace:
      test.met:4:9: passed to a called fun value here
                f(dst)
                ^
      test.met:11:13: stored into `b` here
                    b.r = one
                    ^^^^^^^^^
```

**the same call is allowed with a fun value that stores nothing**

```metall
{
    struct Box { r &Int }
    fun apply(dst nostore &mut Box, f fun(&mut Box) void) void {
        f(dst)
    }
    fun main_() void {
        let zero = 0
        mut box = Box(&zero)
        mut seen = 0
        apply(&mut box, fun[&mut seen](b &mut Box) void {
            seen.* = b.r.*
        })
    }
}
```

```error
```

**calling a `nostore` fun value that keeps its argument in a capture is an error**

A fun value reaches what it captured. `nostore` on `f` promises that `call`
stores nothing there, and the closure stores `x` into the captured `kept`.

```metall
{
    fun call(f nostore fun(&Int) void, x &Int) void {
        f(x)
    }
    fun main_() void {
        let zero = 0
        let one = 1
        mut kept = &zero
        call(fun[&mut kept](x &Int) void {
            kept.* = x
        }, &one)
    }
}
```

```error
test.met:3:11: what came in through parameter "x" cannot be stored into nostore parameter "f"
        fun call(f nostore fun(&Int) void, x &Int) void {
            f(x)
              ^
        }
    test.met:9:9: a fun value is handed to `test.__stmt.call` here
                call(fun[&mut kept](x &Int) void {
                ^
                    kept.* = x
                }, &one)
                       ^
    trace:
      test.met:3:11: passed to a called fun value here
                f(x)
                  ^
      test.met:10:13: stored into `kept` here
                    kept.* = x
                    ^^^^^^^^^^
```

**memory an extern returned may be stored into a `nostore` parameter**

Nothing is known about memory that an extern returned, so the store is not
checked. The `unsafe` at the call of `get_cell` answers for what `fill` puts
into `dst`.

```metall module
struct Box { r &Int }

extern fun get_cell() &Int

fun fill(dst nostore &mut Box) void {
    dst.r = unsafe get_cell()
}

fun main() void {
    let zero = 0
    mut box = Box(&zero)
    fill(&mut box)
}
```

```error
```

**a value that a recursive function stores into its `nostore` parameter is reported once**

```metall module
struct Box {
    r &Int
}

fun deep(n Int, r &Int, b nostore &mut Box) void {
    if n == 0 {
        b.r = r
    } else {
        deep(n - 1, r, b)
    }
}

fun main() void {
    let long = 1
    mut box = Box(&long)
    deep(3, &long, &mut box)
}
```

```error
test.met:7:9: what came in through parameter "r" cannot be stored into nostore parameter "b"
        if n == 0 {
            b.r = r
            ^^^^^^^
        } else {
```

## `nostore` results

`nostore` on a result binds the caller, as `noescape` on a result does. The
result stays in the block of the call. There the caller stores nothing
through it that the object does not hold already. The object is what the
result points at. Its own is everything it reaches, and memory that is
allocated through the result. The function that hands the result back
promises nothing.

**a reference to a local stored through a `nostore` result is an error**

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    view(&mut h).value = &two
}
```

```error
test.met:13:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(&one)
        view(&mut h).value = &two
        ^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**the same store is allowed when the result is only `noescape`**

```metall module
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    view(&mut h).value = &two
}
```

```error
```

**a reference that the object holds may move to another field through a `nostore` result**

```metall module !self-host
struct Holder {
    value &Int
    other &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one, &two)
    view(&mut h).value = view(&mut h).other
}
```

```error
```

**a reference that the object holds may move through a `nostore` result of an outer block**

```metall module !self-host
struct Holder {
    value &Int
    other &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one, &two)
    let outer = view(&mut h)
    {
        outer.value = view(&mut h).other
    }
}
```

```error
```

**a number may be stored through a `nostore` result**

A number points at nothing, so it brings nothing into the object.

```metall module !self-host
struct Holder {
    value &Int
    n Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    mut h = Holder(&one, 0)
    view(&mut h).n = 7
}
```

```error
```

**a string literal may be stored through a `nostore` result**

```metall module !self-host
struct Holder {
    name Str
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    mut h = Holder("one")
    view(&mut h).name = "two"
}
```

```error
```

**a reference that the object already holds may be stored through a `nostore` result**

The rule looks at the object and not at the way a value took. `h` holds a
reference to `two` already, so `&two` brings nothing new.

```metall module !self-host
struct Holder {
    value &Int
    other &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one, &two)
    view(&mut h).value = &two
}
```

```error
```

**a store through a name for a `nostore` result is an error**

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    let v = view(&mut h)
    v.value = &two
}
```

```error
test.met:14:5: a value from outside the object cannot be stored through a nostore result
        let v = view(&mut h)
        v.value = &two
        ^^^^^^^^^^^^^^
    }
```

**a store into what the object points at is an error too**

`item` is a reference that the object holds. What it points at is part of
the object.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut item = Item(&one)
    mut h = Holder(&mut item)
    view(&mut h).item.r = &two
}
```

```error
test.met:18:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(&mut item)
        view(&mut h).item.r = &two
        ^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**a store into an element of a slice that the object holds is an error**

```metall module !self-host
struct Holder {
    items []mut &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    let two = 2
    mut h = Holder(@a.slice.<&Int>(2, &one))
    view(&mut h).items[0] = &two
}
```

```error
test.met:14:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(@a.slice.<&Int>(2, &one))
        view(&mut h).items[0] = &two
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**replacing the whole object through a `nostore` result with a value from outside is an error**

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    view(&mut h).* = Holder(&two)
}
```

```error
test.met:13:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(&one)
        view(&mut h).* = Holder(&two)
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**a function that stores its other argument through a `nostore` result is an error at the call**

`set` knows nothing of the mark. The caller of `set` holds the result, so the
call is where the store is refused.

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun set(h &mut Holder, r &Int) void {
    h.value = r
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    set(view(&mut h), &two)
}
```

```error
test.met:17:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(&one)
        set(view(&mut h), &two)
        ^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:17:23: borrowed here
            set(view(&mut h), &two)
                              ^^^^
      test.met:17:23: passed to `main.set` here
            set(view(&mut h), &two)
                              ^^^^
      test.met:10:5: stored into `h` here
            h.value = r
            ^^^^^^^^^^^
```

**a function that stores through a reference to a field of a `nostore` result is an error at the call**

`&mut view(&mut h).value` points into the object, so what `put` stores
there is stored through the result.

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun put(dst &mut &Int, r &Int) void {
    dst.* = r
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    put(&mut view(&mut h).value, &two)
}
```

```error
test.met:17:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(&one)
        put(&mut view(&mut h).value, &two)
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:17:34: borrowed here
            put(&mut view(&mut h).value, &two)
                                         ^^^^
      test.met:17:34: passed to `main.put` here
            put(&mut view(&mut h).value, &two)
                                         ^^^^
      test.met:10:5: stored into `dst` here
            dst.* = r
            ^^^^^^^^^
```

**a closure that stores a capture through a `nostore` result is an error at the call**

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    let put = fun[&two](dst &mut Holder) void {
        dst.value = two
    }
    put(view(&mut h))
}
```

```error
test.met:16:5: a value from outside the object cannot be stored through a nostore result
        }
        put(view(&mut h))
        ^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:13:19: borrowed here
            let put = fun[&two](dst &mut Holder) void {
                          ^^^^
      test.met:13:15: captured by a closure here
            let put = fun[&two](dst &mut Holder) void {
                      ^
                dst.value = two
            }
            ^
      test.met:13:5: stored into `put` here
            let put = fun[&two](dst &mut Holder) void {
            ^
                dst.value = two
            }
            ^
      test.met:16:5: passed to a called fun value here
            put(view(&mut h))
            ^^^
      test.met:14:9: stored into `dst` here
                dst.value = two
                ^^^^^^^^^^^^^^^
```

**a function that moves a reference within its argument may be handed a `nostore` result**

```metall module !self-host
struct Holder {
    value &Int
    other &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun copy_over(h &mut Holder) void {
    h.value = h.other
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one, &two)
    copy_over(view(&mut h))
}
```

```error
```

**a parameter stored through a `nostore` result of another parameter is an error**

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun fill(h &mut Holder, r &Int) void {
    view(h).value = r
}
```

```error
test.met:10:5: a value from outside the object cannot be stored through a nostore result
    fun fill(h &mut Holder, r &Int) void {
        view(h).value = r
        ^^^^^^^^^^^^^^^^^
    }
```

**a function may move a reference within its parameter through a `nostore` result**

```metall module !self-host
struct Holder {
    value &Int
    other &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun copy_over(h &mut Holder) void {
    view(h).value = view(h).other
}
```

```error
```

**a closure that stores one capture through a `nostore` result of another capture is an error**

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun fill(h &mut Holder, r &Int) void {
    let put = fun[h, r]() void {
        view(h).value = r
    }
    put()
}
```

```error
test.met:11:9: a value from outside the object cannot be stored through a nostore result
        let put = fun[h, r]() void {
            view(h).value = r
            ^^^^^^^^^^^^^^^^^
        }
```

**a `nostore` result that points at a part of an object takes nothing from the rest of it**

The object is what the result points at, which is the `Item` here. The
`Item` does not hold `h.other`.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    other &Int
    item &mut Item
}

fun item_of(h &mut Holder) noescape nostore &mut Item {
    h.item
}

fun main() void {
    let one = 1
    let two = 2
    mut item = Item(&one)
    mut h = Holder(&two, &mut item)
    item_of(&mut h).r = h.other
}
```

```error
test.met:19:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(&two, &mut item)
        item_of(&mut h).r = h.other
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:18:20: borrowed here
            mut h = Holder(&two, &mut item)
                           ^^^^
      test.met:18:5: stored into `h` here
            mut h = Holder(&two, &mut item)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**what was read through a `noescape` result of the same object may be stored through a `nostore` result**

```metall module !self-host
struct Holder {
    value &Int
    other &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun open(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one, &two)
    view(&mut h).value = open(&mut h).other
}
```

```error
```

**what was read through a `noescape` result of another object is an error**

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun open(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut a = Holder(&one)
    mut b = Holder(&two)
    view(&mut a).value = open(&mut b).value
}
```

```error
test.met:18:5: a value from outside the object cannot be stored through a nostore result
        mut b = Holder(&two)
        view(&mut a).value = open(&mut b).value
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**what was read through a `nostore` result of another object is an error**

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut a = Holder(&one)
    mut b = Holder(&two)
    view(&mut a).value = view(&mut b).value
}
```

```error
test.met:14:5: a value from outside the object cannot be stored through a nostore result
        mut b = Holder(&two)
        view(&mut a).value = view(&mut b).value
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**memory of an arena that the object holds may be stored through a `nostore` result**

The new `Item` is in the object's own arena and holds only a reference that
the object held before.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    value &Int
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    mut h = Holder(&one, @a.new(Item(&one)), @a)
    let v = view(&mut h)
    v.item = v.@a.new(Item(v.value))
}
```

```error
```

**a function that allocates in the arena of its argument may be handed a `nostore` result**

```metall module !self-host
struct Holder {
    items []mut Int
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun grow(h &mut Holder) void {
    h.items = h.@a.slice.<Int>(8, 0)
}

fun main() void {
    let @a = Arena()
    mut h = Holder(@a.slice.<Int>(2, 0), @a)
    grow(view(&mut h))
}
```

```error
```

**memory that the caller allocated itself in another arena is an error**

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let @other = Arena()
    let one = 1
    mut h = Holder(@a.new(Item(&one)), @a)
    view(&mut h).item = @other.new(Item(&one))
}
```

```error
test.met:19:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(@a.new(Item(&one)), @a)
        view(&mut h).item = @other.new(Item(&one))
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:16:18: arena created here
            let @other = Arena()
                         ^^^^^^^
      test.met:16:5: stored into `@other` here
            let @other = Arena()
            ^^^^^^^^^^^^^^^^^^^^
```

**memory that the caller allocated itself in the object's arena is an error**

`main` holds a handle to the arena that `h` holds too. Memory that it
allocates with its own handle is from outside, because `main` could keep a
reference to it and write there later.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    mut h = Holder(@a.new(Item(&one)), @a)
    view(&mut h).item = @a.new(Item(&one))
}
```

```error
test.met:18:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(@a.new(Item(&one)), @a)
        view(&mut h).item = @a.new(Item(&one))
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:15:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:15:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
```

**memory of a sub-arena of the object's arena may be stored through a `nostore` result**

`@sub` was created through `v`, so memory allocated through `@sub` counts like
memory allocated through `v.@a`.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    mut h = Holder(@a.new(Item(&one)), @a)
    let v = view(&mut h)
    let @sub = v.@a.arena()
    v.item = @sub.new(Item(v.item.r))
}
```

```error
```

**memory of a sub-arena that the caller created with its own handle is an error**

`main` created `@sub` with its own handle, so memory allocated through `@sub` is
from outside, like memory allocated through `@a`.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    mut h = Holder(@a.new(Item(&one)), @a)
    let @sub = @a.arena()
    view(&mut h).item = @sub.new(Item(&one))
}
```

```error
test.met:19:5: a value from outside the object cannot be stored through a nostore result
        let @sub = @a.arena()
        view(&mut h).item = @sub.new(Item(&one))
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:15:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:15:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:18:5: stored into `@sub` here
            let @sub = @a.arena()
            ^^^^^^^^^^^^^^^^^^^^^
```

**the parent of the sub-arena that an object holds cannot be stored through a `nostore` result**

The object holds `@sub` and not `@a`. A sub-arena is an arena of its own, so
the handle of its parent is from outside.

```metall module !self-host
struct Holder {
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let @sub = @a.arena()
    mut h = Holder(@sub)
    view(&mut h).@a = @a
}
```

```error
test.met:13:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(@sub)
        view(&mut h).@a = @a
        ^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:10:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:10:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
```

**another sub-arena of the same parent cannot be stored through a `nostore` result**

```metall module !self-host
struct Holder {
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let @one = @a.arena()
    let @two = @a.arena()
    mut h = Holder(@one)
    view(&mut h).@a = @two
}
```

```error
test.met:14:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(@one)
        view(&mut h).@a = @two
        ^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:10:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:10:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:12:5: stored into `@two` here
            let @two = @a.arena()
            ^^^^^^^^^^^^^^^^^^^^^
```

**the sub-arena that another object holds cannot be stored through a `nostore` result**

Both objects hold a sub-arena of `@a`, and each holds one of its own.

```metall module !self-host
struct Holder {
    @a Arena
}

fun Holder.new(@a Arena) Holder {
    let @sub = @a.arena()
    Holder(@sub)
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    mut one = Holder.new(@a)
    let two = Holder.new(@a)
    view(&mut one).@a = two.@a
}
```

```error
test.met:18:5: a value from outside the object cannot be stored through a nostore result
        let two = Holder.new(@a)
        view(&mut one).@a = two.@a
        ^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:15:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:15:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:17:26: passed to `main.Holder.new` here
            let two = Holder.new(@a)
                                 ^^
      test.met:17:15: returned from `main.Holder.new` here
            let two = Holder.new(@a)
                      ^^^^^^^^^^^^^^
      test.met:17:5: stored into `two` here
            let two = Holder.new(@a)
            ^^^^^^^^^^^^^^^^^^^^^^^^
```

**a sub-arena of a sub-arena cannot be replaced by its parent through a `nostore` result**

```metall module !self-host
struct Holder {
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let @sub = @a.arena()
    let @nested = @sub.arena()
    mut h = Holder(@nested)
    view(&mut h).@a = @sub
}
```

```error
test.met:14:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(@nested)
        view(&mut h).@a = @sub
        ^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:10:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:10:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:11:5: stored into `@sub` here
            let @sub = @a.arena()
            ^^^^^^^^^^^^^^^^^^^^^
```

**a function that is handed a `nostore` result cannot store the parent of the object's sub-arena into it**

```metall module !self-host
struct Holder {
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun set(h &mut Holder, @a Arena) void {
    h.@a = @a
}

fun main() void {
    let @a = Arena()
    let @sub = @a.arena()
    mut h = Holder(@sub)
    set(view(&mut h), @a)
}
```

```error
test.met:17:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(@sub)
        set(view(&mut h), @a)
        ^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:14:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:14:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:17:23: passed to `main.set` here
            set(view(&mut h), @a)
                              ^^
      test.met:10:5: stored into `h` here
            h.@a = @a
            ^^^^^^^^^
```

**a closure that captured the parent of the object's sub-arena cannot store it through a `nostore` result**

```metall module !self-host
struct Holder {
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let @sub = @a.arena()
    mut h = Holder(@sub)
    let set = fun[@a](v &mut Holder) void { v.@a = @a }
    set(view(&mut h))
}
```

```error
test.met:14:5: a value from outside the object cannot be stored through a nostore result
        let set = fun[@a](v &mut Holder) void { v.@a = @a }
        set(view(&mut h))
        ^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:10:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:10:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:13:15: captured by a closure here
            let set = fun[@a](v &mut Holder) void { v.@a = @a }
                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:5: stored into `set` here
            let set = fun[@a](v &mut Holder) void { v.@a = @a }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:5: passed to a called fun value here
            set(view(&mut h))
            ^^^
      test.met:13:45: stored into `v` here
            let set = fun[@a](v &mut Holder) void { v.@a = @a }
                                                    ^^^^^^^^^
```

**the caller's own arena cannot be stored into an object whose sub-arena a called function made in it**

`Holder.new` made a sub-arena in the arena it was handed. The object holds that
sub-arena and not `@a`.

```metall module !self-host
struct Holder {
    @a Arena
}

fun Holder.new(@a Arena) Holder {
    let @sub = @a.arena()
    Holder(@sub)
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    mut h = Holder.new(@a)
    view(&mut h).@a = @a
}
```

```error
test.met:17:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder.new(@a)
        view(&mut h).@a = @a
        ^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:15:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:15:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
```

**the sub-arena that an object holds may be stored back through a `nostore` result**

```metall module !self-host
struct Holder {
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let @sub = @a.arena()
    mut h = Holder(@sub)
    view(&mut h).@a = view(&mut h).@a
}
```

```error
```

**a sub-arena that is created through a `nostore` result may be stored through it**

```metall module !self-host
struct Holder {
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    mut h = Holder(@a)
    let v = view(&mut h)
    let @sub = v.@a.arena()
    v.@a = @sub
}
```

```error
```

**a reference that the caller keeps to memory allocated through the result is held to the mark as well**

`mine` points at memory that was allocated through `v`, so a store through
`mine` is a store through `v`.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    let two = 2
    mut h = Holder(@a.new(Item(&one)), @a)
    let v = view(&mut h)
    let mine = v.@a.new(Item(&one))
    v.item = mine
    mine.r = &two
}
```

```error
test.met:22:5: a value from outside the object cannot be stored through a nostore result
        v.item = mine
        mine.r = &two
        ^^^^^^^^^^^^^
    }
```

**a slice of the object that the caller grew with its own handle is held to the mark as well**

Growing may extend the slice where it lies, so `mine` may be the memory that
`h.items` points at.

```metall module !self-host
struct Holder {
    items []mut &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    let two = 2
    mut h = Holder(@a.slice.<&Int>(2, &one))
    let mine = @a.grow(view(&mut h).items, 4, &one)
    mine[0] = &two
}
```

```error
test.met:15:5: a value from outside the object cannot be stored through a nostore result
        let mine = @a.grow(view(&mut h).items, 4, &one)
        mine[0] = &two
        ^^^^^^^^^^^^^^
    }
```

**memory allocated through another `nostore` result of the same object may be stored**

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    mut h = Holder(@a.new(Item(&one)), @a)
    view(&mut h).item = view(&mut h).@a.new(Item(&one))
}
```

```error
```

**memory allocated through a result that is only `noescape` cannot be stored through a `nostore` result**

Nothing holds a store through `open(&mut h)` to the mark, so the memory that
was allocated through it is from outside.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun open(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    mut h = Holder(@a.new(Item(&one)), @a)
    view(&mut h).item = open(&mut h).@a.new(Item(&one))
}
```

```error
test.met:22:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(@a.new(Item(&one)), @a)
        view(&mut h).item = open(&mut h).@a.new(Item(&one))
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:19:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:19:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:21:5: stored into `h` here
            mut h = Holder(@a.new(Item(&one)), @a)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:22:30: passed to `main.open` here
            view(&mut h).item = open(&mut h).@a.new(Item(&one))
                                     ^^^^^^
      test.met:22:25: returned from `main.open` here
            view(&mut h).item = open(&mut h).@a.new(Item(&one))
                                ^^^^^^^^^^^^
```

**memory that another object grew in an arena that both hold is an error**

`a` and `b` hold the same arena and start with the same `Item`. The new
`Item` was allocated through a result that points at `b`, so it is `b`'s own
and not `a`'s. A later store through a result of `b` could put there what
only `b` holds.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    mut first = Item(&one)
    mut a = Holder(&mut first, @a)
    mut b = Holder(&mut first, @a)
    {
        let v = view(&mut b)
        v.item = v.@a.new(Item(&one))
    }
    view(&mut a).item = b.item
}
```

```error
test.met:24:5: a value from outside the object cannot be stored through a nostore result
        }
        view(&mut a).item = b.item
        ^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:15:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:15:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:19:5: stored into `b` here
            mut b = Holder(&mut first, @a)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:21:22: passed to `main.view` here
                let v = view(&mut b)
                             ^^^^^^
      test.met:21:17: returned from `main.view` here
                let v = view(&mut b)
                        ^^^^^^^^^^^^
      test.met:21:9: stored into `v` here
                let v = view(&mut b)
                ^^^^^^^^^^^^^^^^^^^^
      test.met:22:9: stored into `v` here
                v.item = v.@a.new(Item(&one))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a function that hands back memory from the arena of its argument may be handed a `nostore` result**

`make` reads the arena handle through its argument, which is `v` here.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    value &Int
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun make(h &mut Holder) &mut Item {
    h.@a.new(Item(h.value))
}

fun main() void {
    let @a = Arena()
    let one = 1
    mut h = Holder(&one, @a.new(Item(&one)), @a)
    let v = view(&mut h)
    v.item = make(v)
}
```

```error
```

**a function may grow its parameter through a `nostore` result in the arena that the parameter holds**

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    value &Int
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun grow(h &mut Holder) void {
    let v = view(h)
    v.item = v.@a.new(Item(v.value))
}
```

```error
```

**memory allocated with a handle that is the result's or the function's own may be stored**

`p.@a` is the arena of `h` or `@other`. The reference to the new `Item`
carries the mark of `v` either way, so which arena it lies in does not
matter.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

struct Pick {
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun either(h &mut Holder, @other Arena, pick Bool) void {
    let v = view(h)
    let p = if pick { Pick(v.@a) } else { Pick(@other) }
    v.item = p.@a.new(Item(v.item.r))
}
```

```error
```

**a reference to such memory is held to the mark as well**

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

struct Pick {
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun either(h &mut Holder, @other Arena, pick Bool, far &Int) void {
    let v = view(h)
    let p = if pick { Pick(v.@a) } else { Pick(@other) }
    let mine = p.@a.new(Item(v.item.r))
    v.item = mine
    mine.r = far
}
```

```error
test.met:23:5: a value from outside the object cannot be stored through a nostore result
        v.item = mine
        mine.r = far
        ^^^^^^^^^^^^
    }
```

**memory that a function allocated with an arena parameter of its own is an error**

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    value &Int
    item &mut Item
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun grow(h &mut Holder, @b Arena) void {
    view(h).item = @b.new(Item(h.value))
}
```

```error
test.met:15:5: a value from outside the object cannot be stored through a nostore result
    fun grow(h &mut Holder, @b Arena) void {
        view(h).item = @b.new(Item(h.value))
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**an allocation in the arena read through a `nostore` result cannot take a reference from outside**

The arena handle was read through `v`, so the allocation stores through `v`
as well. It is refused where `&two` goes into the new `Item`.

```metall module !self-host
struct Item {
    r &Int
}

struct Holder {
    item &mut Item
    @a Arena
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    let two = 2
    mut h = Holder(@a.new(Item(&one)), @a)
    let v = view(&mut h)
    v.item = v.@a.new(Item(&two))
}
```

```error
test.met:20:14: a value from outside the object cannot be stored through a nostore result
        let v = view(&mut h)
        v.item = v.@a.new(Item(&two))
                 ^^^^^^^^^^^^^^^^^^^^
    }
```

**a store through a `nostore` result into memory of a foreign function is an error**

Nothing is known about the memory that `cell` hands out, so a store into it
is not checked by itself. The mark on `view` is what refuses this one.

```metall module !self-host
struct Holder {
    value &Int
}

extern fun cell() &mut Holder

fun view() noescape nostore &mut Holder {
    unsafe cell()
}

fun main() void {
    let one = 1
    view().value = &one
}
```

```error
test.met:13:5: a value from outside the object cannot be stored through a nostore result
        let one = 1
        view().value = &one
        ^^^^^^^^^^^^^^^^^^^
    }
```

**the same store compiles when the result is only `noescape`**

```metall module
struct Holder {
    value &Int
}

extern fun cell() &mut Holder

fun view() noescape &mut Holder {
    unsafe cell()
}

fun main() void {
    let one = 1
    view().value = &one
}
```

```error
```

**a reference in memory of a foreign function may move to another field through a `nostore` result**

```metall module !self-host
struct Holder {
    value &Int
    other &Int
}

extern fun cell() &mut Holder

fun view() noescape nostore &mut Holder {
    unsafe cell()
}

fun main() void {
    view().value = view().other
}
```

```error
```

**a reference from other memory of a foreign function may be stored through a `nostore` result**

`first` and `second` may hand out two different objects. Nothing is known
about memory of a foreign function, so the two cannot be told apart, and the
store compiles. The `unsafe` in `view` and in `other` answers for it.

```metall module !self-host
struct Holder {
    value &Int
}

extern fun first() &mut Holder
extern fun second() &mut Holder

fun view() noescape nostore &mut Holder {
    unsafe first()
}

fun other() noescape &mut Holder {
    unsafe second()
}

fun main() void {
    view().value = other().value
}
```

```error
```

**a store through the `nostore` result of a foreign function is an error**

The marks on a foreign function bind its caller like the marks on any other
function.

```metall module !self-host
struct Holder {
    value &Int
}

extern fun cell() noescape nostore &mut Holder

fun main() void {
    let one = 1
    let c = unsafe cell()
    c.value = &one
}
```

```error
test.met:10:5: a value from outside the object cannot be stored through a nostore result
        let c = unsafe cell()
        c.value = &one
        ^^^^^^^^^^^^^^
    }
```

**a call through a fun value whose type has a `nostore` result binds the caller**

`open` has no mark. `f` is called at its own type, and that type says
`nostore`.

```metall module !self-host
struct Holder {
    value &Int
}

fun open(h &mut Holder) &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    let f fun(&mut Holder) noescape nostore &mut Holder = open
    f(&mut h).value = &two
}
```

```error
test.met:14:5: a value from outside the object cannot be stored through a nostore result
        let f fun(&mut Holder) noescape nostore &mut Holder = open
        f(&mut h).value = &two
        ^^^^^^^^^^^^^^^^^^^^^^
    }
```

**a function literal with a `nostore` result binds its caller**

```metall module !self-host
struct Holder {
    value &Int
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    let view = fun(x &mut Holder) noescape nostore &mut Holder {
        x
    }
    view(&mut h).value = &two
}
```

```error
test.met:12:5: a value from outside the object cannot be stored through a nostore result
        }
        view(&mut h).value = &two
        ^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**a generic function with a `nostore` result binds its caller**

```metall module !self-host
struct Holder {
    value &Int
}

fun view<T>(t &mut T) noescape nostore &mut T {
    t
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    view(&mut h).value = &two
}
```

```error
test.met:13:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(&one)
        view(&mut h).value = &two
        ^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**a store through a struct that is a `nostore` result is an error**

```metall module !self-host
struct Item {
    r &Int
}

struct Cursor {
    at &mut Item
}

fun cursor(item &mut Item) noescape nostore Cursor {
    Cursor(item)
}

fun main() void {
    let one = 1
    let two = 2
    mut item = Item(&one)
    cursor(&mut item).at.r = &two
}
```

```error
test.met:17:5: a value from outside the object cannot be stored through a nostore result
        mut item = Item(&one)
        cursor(&mut item).at.r = &two
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**a store into an element of a slice that is a `nostore` result is an error**

```metall module !self-host
struct Holder {
    items []mut &Int
}

fun items(h &mut Holder) noescape nostore []mut &Int {
    h.items
}

fun main() void {
    let @a = Arena()
    let one = 1
    let two = 2
    mut h = Holder(@a.slice.<&Int>(2, &one))
    items(&mut h)[0] = &two
}
```

```error
test.met:14:5: a value from outside the object cannot be stored through a nostore result
        mut h = Holder(@a.slice.<&Int>(2, &one))
        items(&mut h)[0] = &two
        ^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**a store through a by-reference match binding into a `nostore` result is an error**

```metall module !self-host
struct Slot {
    r &Int
}

union Maybe = Slot | Int

struct Holder {
    slot Maybe
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(Maybe(Slot(&one)))
    match &mut view(&mut h).slot {
        case Slot &mut s: s.r = &two
        case Int: {}
    }
}
```

```error
test.met:20:27: a value from outside the object cannot be stored through a nostore result
        match &mut view(&mut h).slot {
            case Slot &mut s: s.r = &two
                              ^^^^^^^^^^
            case Int: {}
```

**a store through a `for &mut` reference into a `nostore` result is an error**

```metall module !self-host
struct Holder {
    items []mut &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    let two = 2
    mut h = Holder(@a.slice.<&Int>(2, &one))
    for &mut r in view(&mut h).items {
        r.* = &two
    }
}
```

```error
test.met:15:9: a value from outside the object cannot be stored through a nostore result
        for &mut r in view(&mut h).items {
            r.* = &two
            ^^^^^^^^^^
        }
```

**a store through a `nostore` result in a `defer` is an error**

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    let v = view(&mut h)
    defer {
        v.value = &two
    }
}
```

```error
test.met:15:9: a value from outside the object cannot be stored through a nostore result
        defer {
            v.value = &two
            ^^^^^^^^^^^^^^
        }
```

**a store through a `nostore` result that went into an optional is an error**

```metall module !self-host
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one)
    let maybe ?&mut Holder = view(&mut h)
    match maybe {
        case None: {}
        else v: v.value = &two
    }
}
```

```error
test.met:16:17: a value from outside the object cannot be stored through a nostore result
            case None: {}
            else v: v.value = &two
                    ^^^^^^^^^^^^^^
        }
```

**a value read out of another object is an error also when the function that reads it is declared last**

The verdict does not depend on the order of the declarations.

```metall module !self-host
let zero = 0

struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

fun main() void {
    let one = 1
    mut a = Holder(&one)
    mut b = Holder(&zero)
    view(&mut a).value = open(&mut b).value
}

fun open(h &mut Holder) noescape &mut Holder {
    h
}
```

```error
test.met:15:5: a value from outside the object cannot be stored through a nostore result
        mut b = Holder(&zero)
        view(&mut a).value = open(&mut b).value
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**an object may grow through a function that is declared last**

`grow` allocates through the result of `view`, so the memory is the object's own.

```metall module !self-host
fun main() void {
    let @a = Arena()
    let one = 1
    mut h = Holder(&one, @a.new(Item(&one)), @a)
    let v = view(&mut h)
    v.item = grow(v)
}

fun grow(h &mut Holder) noescape nostore &mut Item {
    h.@a.new(Item(h.value))
}

fun view(h &mut Holder) noescape nostore &mut Holder {
    h
}

struct Holder {
    value &Int
    item &mut Item
    @a Arena
}

struct Item {
    r &Int
}
```

```error
```

**a store through the result of a fun value is judged for all functions the value may be**

`get` may be `get_first` or `get_second`. The object is what either of them
hands back, and one of the two holds `c.second.other`. `choose` is declared
last, and that changes nothing.

```metall module !self-host
struct Holder {
    value &Int
    other &Int
}

struct Cell {
    first &mut Holder
    second &mut Holder
}

fun get_first(c &mut Cell) noescape nostore &mut Holder {
    c.first
}

fun get_second(c &mut Cell) noescape nostore &mut Holder {
    c.second
}

fun set(get fun(&mut Cell) noescape nostore &mut Holder, c &mut Cell) void {
    get(c).value = c.second.other
}

fun main() void {
    let one = 1
    let two = 2
    mut h1 = Holder(&one, &one)
    mut h2 = Holder(&two, &two)
    mut cell = Cell(&mut h1, &mut h2)
    mut get = get_first
    get = choose()
    set(get, &mut cell)
}

fun choose() sync fun(&mut Cell) noescape nostore &mut Holder {
    get_second
}
```

```error
```

**a store through the result of a fun value is judged for all functions the value may be, in functions that call each other**

`choose` and `work` call each other, so neither is known when the other is
looked at first.

```metall module !self-host
struct Holder {
    value &Int
    other &Int
}

struct Cell {
    first &mut Holder
    second &mut Holder
}

fun get_first(c &mut Cell) noescape nostore &mut Holder {
    c.first
}

fun get_second(c &mut Cell) noescape nostore &mut Holder {
    c.second
}

fun set(get fun(&mut Cell) noescape nostore &mut Holder, c &mut Cell) void {
    get(c).value = c.second.other
}

fun choose(n Int) sync fun(&mut Cell) noescape nostore &mut Holder {
    if n > 0 {
        work(n - 1)
    }
    get_second
}

fun work(n Int) void {
    let one = 1
    let two = 2
    mut h1 = Holder(&one, &one)
    mut h2 = Holder(&two, &two)
    mut cell = Cell(&mut h1, &mut h2)
    mut get = get_first
    get = choose(n)
    set(get, &mut cell)
}

fun main() void {
    work(1)
}
```

```error
```

## `noescape` results

**a `noescape` result cannot leave the block of the call**

```metall
{
    fun a(x &Int) noescape &Int { x }
    mut outer = 0
    mut sink = &outer
    {
        sink = a(&outer)
    }
}
```

```error
test.met:6:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            sink = a(&outer)
            ^^^^^^^^^^^^^^^^
        }
```

**without `noescape` the result may leave the block of the call**

```metall
{
    fun a(x &Int) &Int { x }
    mut outer = 0
    mut sink = &outer
    {
        sink = a(&outer)
    }
}
```

```error
```

**a `noescape` result used in place is fine**

```metall
{
    fun a(x &Int) noescape &Int { x }
    mut outer = 0
    let _ = a(&outer).*
}
```

```error
```

**a ref field read through a `noescape` result cannot leave the block either**

```metall module
let g = 0
struct Holder { value &Int }
fun a(h &Holder) noescape &Holder { h }
fun main() void {
    mut h = Holder(&g)
    mut sink = &g
    {
        sink = a(&h).value
    }
}
```

```error
test.met:8:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            sink = a(&h).value
            ^^^^^^^^^^^^^^^^^^
        }
```

**without `noescape` the ref field may leave**

```metall module
let g = 0
struct Holder { value &Int }
fun a(h &Holder) &Holder { h }
fun main() void {
    mut h = Holder(&g)
    mut sink = &g
    {
        sink = a(&h).value
    }
}
```

```error
```

**a ref inside a struct returned as `noescape` cannot leave the block**

```metall module
let g = 0
struct Holder { value &Int }
fun a(h Holder) noescape Holder { h }
fun main() void {
    let h = Holder(&g)
    mut sink = &g
    {
        sink = a(h).value
    }
}
```

```error
test.met:8:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            sink = a(h).value
            ^^^^^^^^^^^^^^^^^
        }
```

**a plain function cannot return a `noescape` result**

```metall
{
    fun inner(x &Int) noescape &Int { x }
    fun bad(x &Int) &Int { inner(x) }
}
```

```error
test.met:3:28: reference escaping its allocation scope (via block result)
        fun inner(x &Int) noescape &Int { x }
        fun bad(x &Int) &Int { inner(x) }
                               ^^^^^^^^
    }
```

**a plain function cannot `return` a `noescape` result early**

```metall
{
    fun inner(x &Int) noescape &Int { x }
    fun bad(x &Int, c Bool) &Int {
        if c { return inner(x) }
        x
    }
}
```

```error
test.met:4:23: reference escaping its allocation scope (via return)
        fun bad(x &Int, c Bool) &Int {
            if c { return inner(x) }
                          ^^^^^^^^
            x
```

**a `noescape` function cannot `return` one early either**

```metall
{
    fun inner(x &Int) noescape &Int { x }
    fun good(x &Int, c Bool) noescape &Int {
        if c { return inner(x) }
        x
    }
}
```

```error
test.met:4:23: reference escaping its allocation scope (via return)
        fun good(x &Int, c Bool) noescape &Int {
            if c { return inner(x) }
                          ^^^^^^^^
            x
```

**a field read handed back without `noescape` may be returned**

```metall
{
    struct Holder { r &Int }
    fun get_ref(h &Holder) &Int { h.r }
    fun caller(h &Holder) &Int {
        get_ref(h)
    }
}
```

```error
```

**a field read handed back as a `noescape` result cannot be returned**

```metall
{
    struct Holder { r &Int }
    fun get_ref(h &Holder) noescape &Int { h.r }
    fun caller(h &Holder) &Int {
        get_ref(h)
    }
}
```

```error
test.met:5:9: reference escaping its allocation scope (via block result)
        fun caller(h &Holder) &Int {
            get_ref(h)
            ^^^^^^^^^^
        }
```

**the result of a `fun() &Int` parameter may be returned**

```metall
{
    fun use_fn(f fun() &Int) &Int {
        f()
    }
    fun main_() void {
        let x = 1
        let r = use_fn(fun[&x]() &Int { x })
        DebugIntern.print_int(r.*)
    }
}
```

```error
```

**the result of a fun value cannot be returned when the function behind it has a `noescape` result**

`f` is `get`, and what `get` hands back cannot leave the block of the call.

```metall
{
    fun get(x &Int) noescape &Int { x }
    fun use_fn(f fun(&Int) noescape &Int, x &Int) &Int {
        f(x)
    }
    fun main_() void {
        let x = 1
        let r = use_fn(get, &x)
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:4:9: reference escaping its allocation scope (via block result)
        fun use_fn(f fun(&Int) noescape &Int, x &Int) &Int {
            f(x)
            ^^^^
        }
    test.met:8:17: `test.__stmt.get` is handed to `test.__stmt.use_fn` here
                let r = use_fn(get, &x)
                        ^^^^^^^^^^^^^^^
```

**a function with a `noescape` result fits a fun type that says `noescape`**

```metall
{
    fun get(x &Int) noescape &Int { x }
    fun apply(f fun(&Int) noescape &Int) void {}
    apply(get)
}
```

```error
```

**a `noescape` function cannot return its own `noescape` result**

```metall module
let g = 0
fun deep(x &Int, n Int) noescape &Int {
    if n <= 0 { x } else { deep(x, n - 1) }
}
fun main() void {
    let _ = deep(&g, 3).*
}
```

```error
test.met:3:28: reference escaping its allocation scope (via block result)
    fun deep(x &Int, n Int) noescape &Int {
        if n <= 0 { x } else { deep(x, n - 1) }
                               ^^^^^^^^^^^^^^
    }
```

**a `noescape` function cannot return another function's `noescape` result**

```metall
{
    mut g = 0
    fun inner(x &Int) noescape &Int { x }
    fun outer(x &Int) noescape &Int { inner(x) }
    let _ = outer(&g).*
}
```

```error
test.met:4:39: reference escaping its allocation scope (via block result)
        fun inner(x &Int) noescape &Int { x }
        fun outer(x &Int) noescape &Int { inner(x) }
                                          ^^^^^^^^
        let _ = outer(&g).*
```

**two `noescape` functions cannot return each other's results**

```metall module
let g = 0
fun ping(x &Int, n Int) noescape &Int { if n <= 0 { x } else { pong(x, n - 1) } }
fun pong(x &Int, n Int) noescape &Int { if n <= 0 { x } else { ping(x, n - 1) } }
fun main() void { let _ = ping(&g, 3).* }
```

```error
test.met:2:64: reference escaping its allocation scope (via block result)
    let g = 0
    fun ping(x &Int, n Int) noescape &Int { if n <= 0 { x } else { pong(x, n - 1) } }
                                                                   ^^^^^^^^^^^^^^
    fun pong(x &Int, n Int) noescape &Int { if n <= 0 { x } else { ping(x, n - 1) } }

test.met:3:64: reference escaping its allocation scope (via block result)
    fun ping(x &Int, n Int) noescape &Int { if n <= 0 { x } else { pong(x, n - 1) } }
    fun pong(x &Int, n Int) noescape &Int { if n <= 0 { x } else { ping(x, n - 1) } }
                                                                   ^^^^^^^^^^^^^^
    fun main() void { let _ = ping(&g, 3).* }
```

**neither `ping` nor the plain `pong` may return a `noescape` result**

```metall module
let g = 0
fun src() noescape &Int { &g }
fun ping(n Int) noescape &Int { if n <= 0 { src() } else { pong(n - 1) } }
fun pong(n Int) &Int { ping(n) }
fun main() void {
    mut sink = &g
    {
        sink = pong(3)
    }
    let _ = sink.*
}
```

```error
test.met:3:45: reference escaping its allocation scope (via block result)
    fun src() noescape &Int { &g }
    fun ping(n Int) noescape &Int { if n <= 0 { src() } else { pong(n - 1) } }
                                                ^^^^^
    fun pong(n Int) &Int { ping(n) }

test.met:4:24: reference escaping its allocation scope (via block result)
    fun ping(n Int) noescape &Int { if n <= 0 { src() } else { pong(n - 1) } }
    fun pong(n Int) &Int { ping(n) }
                           ^^^^^^^
    fun main() void {
```

**a `noescape` result cannot leave the block of the call as that block's value**

```metall module
let g = 0
fun inner(x &Int) noescape &Int { x }
fun outer(x &Int) noescape &Int {
    let r = { inner(x) }
    r
}
fun main() void { let _ = outer(&g).* }
```

```error
test.met:4:15: reference escaping its allocation scope (via block result)
    fun outer(x &Int) noescape &Int {
        let r = { inner(x) }
                  ^^^^^^^^
        r
```

**a `noescape` result may be stored in the condition behind a `case`**

`k` keeps what `view` returns. The condition is no block of its own, so the
block of the call is the body of `main`, and `k` lives there.

```metall module
struct Box {
    v Int
}

fun view(b &Box) noescape &Int {
    &b.v
}

fun keep(place &mut &Int, r &Int) Bool {
    place.* = r
    true
}

fun main() void {
    let b = Box(3)
    mut k = &b.v
    let o ?Int = 1
    match o {
        case Int if keep(&mut k, view(&b)): {}
        else: {}
    }
}
```

```error
```

**a `noescape` result that is stored in the arm of a `case` cannot leave the arm**

The arm is a block, and `k` lives longer than it.

```metall module
struct Box {
    v Int
}

fun view(b &Box) noescape &Int {
    &b.v
}

fun keep(place &mut &Int, r &Int) Bool {
    place.* = r
    true
}

fun main() void {
    let b = Box(3)
    mut k = &b.v
    let o ?Int = 1
    match o {
        case Int n if n > 0: _ = keep(&mut k, view(&b))
        else: {}
    }
}
```

```error
test.met:19:34: reference escaping its allocation scope (via mutation of outer variable)
        match o {
            case Int n if n > 0: _ = keep(&mut k, view(&b))
                                     ^^^^^^^^^^^^^^^^^^^^^^
            else: {}
    trace:
      test.met:19:47: passed to `main.keep` here
                case Int n if n > 0: _ = keep(&mut k, view(&b))
                                                      ^^^^^^^^
      test.met:10:5: stored into `place` here
            place.* = r
            ^^^^^^^^^^^
      test.met:19:34: escapes here
                case Int n if n > 0: _ = keep(&mut k, view(&b))
                                         ^^^^^^^^^^^^^^^^^^^^^^
```

**a struct holding a `noescape` result cannot be returned**

```metall module
let g = 0
struct Box { p &Int }
fun source() noescape &Int { &g }
fun extract() Box {
    mut b = Box(&g)
    b.p = source()
    b
}
fun main() void { let b = extract()  let _ = b.p.* }
```

```error
test.met:7:5: reference escaping its allocation scope (via block result)
        b.p = source()
        b
        ^
    }
    trace:
      test.met:6:5: stored into `b` here
            b.p = source()
            ^^^^^^^^^^^^^^
      test.met:7:5: escapes here
            b
            ^
```

**an array holding a `noescape` result cannot be returned**

```metall module
let g = 0
fun source() noescape &Int { &g }
fun extract() [2]&Int {
    mut arr = [&g, &g]
    arr[0] = source()
    arr
}
fun main() void { let a = extract()  let _ = a[0].* }
```

```error
test.met:6:5: reference escaping its allocation scope (via block result)
        arr[0] = source()
        arr
        ^^^
    }
    trace:
      test.met:5:5: stored into `arr` here
            arr[0] = source()
            ^^^^^^^^^^^^^^^^^
      test.met:6:5: escapes here
            arr
            ^^^
```

**a closure that stays in the function may capture a `noescape` result**

```metall module
let g = 0
fun source() noescape &Int { &g }
fun mk() noescape &Int {
    let r = source()
    let f = fun[r]() &Int { r }
    &g
}
fun main() void { let _ = mk().* }
```

```error
```

**a closure that captured a `noescape` result cannot be returned**

```metall module
let g = 0
fun source() noescape &Int { &g }
fun mk() fun() &Int {
    let r = source()
    fun[r]() &Int { r }
}
fun main() void { let f = mk()  let _ = f().* }
```

```error
test.met:5:5: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
        let r = source()
        fun[r]() &Int { r }
        ^^^^^^^^^^^^^^^^^^^
    }

test.met:5:5: reference escaping its allocation scope (via block result)
        let r = source()
        fun[r]() &Int { r }
        ^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:4:5: stored into `r` here
            let r = source()
            ^^^^^^^^^^^^^^^^
      test.met:5:5: captured by a closure here
            fun[r]() &Int { r }
            ^^^^^^^^^^^^^^^^^^^
      test.met:5:5: escapes here
            fun[r]() &Int { r }
            ^^^^^^^^^^^^^^^^^^^
```

**a closure returned as `noescape` cannot leave the block of the call**

```metall module
let g = 0
fun ac() noescape fun() &Int { fun[]() &Int { &g } }
fun main() void {
    mut csink fun() &Int = fun[]() &Int { &g }
    {
        csink = ac()
    }
    let _ = csink().*
}
```

```error
test.met:6:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            csink = ac()
            ^^^^^^^^^^^^
        }
```

**memory allocated in an arena that was read through a `noescape` result cannot leave the block**

`make` is an error. The arena is the caller's and outlives `make`, so the
`Int` would not dangle. But `v` is a `noescape` result, and the handle `v.@a`
was read through it. What is allocated through that handle counts as read
through `v` too, the same way a function cannot hand back what it allocated
in an arena of a `noescape` parameter.

```metall
{
    struct Holder {
        @a Arena
        n Int
    }
    fun view(h &Holder) noescape &Holder { h }
    fun make(h &Holder) &Int {
        let v = view(h)
        v.@a.new(7)
    }
}
```

```error
test.met:9:9: reference escaping its allocation scope (via block result)
            let v = view(h)
            v.@a.new(7)
            ^^^^^^^^^^^
        }
```

**the `noescape` result of a foreign function cannot leave the block of the call**

Nothing is known about the memory that `cell` hands out. The mark still
binds the caller.

```metall module
extern fun cell() noescape &Int

fun main() void {
    let zero = 0
    mut sink = &zero
    {
        sink = unsafe cell()
    }
}
```

```error
test.met:7:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            sink = unsafe cell()
            ^^^^^^^^^^^^^^^^^^^^
        }
```

## What is read through a `noescape` result may go back into the object

A `noescape` result is a borrowed view of an object. The reference dies with
the block of the call. What is read through it may be stored back into the
object, which is everything the reference reaches, and nowhere else.

**a field read through a `noescape` result may be written to another field of the same object**

`v.a` and `v.b` are read through the result of `view` and written back into
the `Pair` they came from.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun view(p &mut Pair) noescape &mut Pair { p }
    fun swap(p &mut Pair) void {
        let v = view(p)
        let tmp = v.a
        v.a = v.b
        v.b = tmp
    }
}
```

```error
```

**it may be written into what the object points at**

`v.shared` is reached through `v`, so `v.extra` stays inside the object there.

```metall
{
    struct Shared { back &Int }
    struct Obj {
        extra &Int
        shared &mut Shared
    }
    fun view(o &mut Obj) noescape &mut Obj { o }
    fun link(o &mut Obj) void {
        let v = view(o)
        v.shared.back = v.extra
    }
}
```

```error
```

**such a write is still held to how long the parts of the object live**

`link` is fine on its own. In `f`, `local.extra` points at `tmp` and `s`
outlives `tmp`, so the write would leave `s.back` pointing at storage that is
gone.

```metall
{
    struct Shared { back &Int }
    struct Obj {
        extra &Int
        shared &mut Shared
    }
    fun view(o &mut Obj) noescape &mut Obj { o }
    fun link(o &mut Obj) void {
        let v = view(o)
        v.shared.back = v.extra
    }
    fun f(s &mut Shared) void {
        mut tmp = 7
        mut local = Obj(&tmp, s)
        link(&mut local)
    }
}
```

```error
test.met:14:25: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 7
            mut local = Obj(&tmp, s)
                            ^^^^
            link(&mut local)
    trace:
      test.met:14:25: borrowed here
                mut local = Obj(&tmp, s)
                                ^^^^
      test.met:14:9: stored into `local` here
                mut local = Obj(&tmp, s)
                ^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:14: passed to `test.__stmt.link` here
                link(&mut local)
                     ^^^^^^^^^^
      test.met:9:17: returned from `test.__stmt.view` here
                let v = view(o)
                        ^^^^^^^
      test.met:9:9: stored into `v` here
                let v = view(o)
                ^^^^^^^^^^^^^^^
      test.met:10:9: stored into `v` here
                v.shared.back = v.extra
                ^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:9: escapes here
                link(&mut local)
                ^^^^^^^^^^^^^^^^
```

**a method may allocate in the object's arena and keep the result in the object**

`write` allocates in `w.@a` and stores the slice into `w.d`. Called through
the `noescape` result `v`, both belong to the one `Writer`.

```metall
{
    struct Data { bytes []U8 }
    struct Writer {
        @a Arena
        d &mut Data
    }
    fun Writer.write(w &mut Writer) void {
        w.d.bytes = w.@a.slice(4, U8(65))
    }
    fun view(w &mut Writer) noescape &mut Writer { w }
    fun fill(w &mut Writer) void {
        let v = view(w)
        v.write()
    }
}
```

```error
```

**an element read through a `noescape` slice may be written to another element**

```metall
{
    fun view(xs []mut &Int) noescape []mut &Int { xs }
    fun swap(xs []mut &Int) void {
        let v = view(xs)
        let tmp = v[0]
        v[0] = v[1]
        v[1] = tmp
    }
}
```

```error
```

**it may not be written into another object**

`other` is not the `Pair` that `v.a` was read from.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun view(p &mut Pair) noescape &mut Pair { p }
    fun leak(p &mut Pair, other &mut Pair) void {
        let v = view(p)
        other.a = v.a
    }
}
```

```error
test.met:9:9: reference escaping its allocation scope (via mutation of outer variable)
            let v = view(p)
            other.a = v.a
            ^^^^^^^^^^^^^
        }
```

**a destination that may be another object is rejected**

`dst` is the object or `other`, depending on `flag`.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun view(p &mut Pair) noescape &mut Pair { p }
    fun leak(p &mut Pair, other &mut Pair, flag Bool) void {
        let v = view(p)
        let dst = if flag { v } else { other }
        dst.a = v.b
    }
}
```

```error
test.met:10:9: reference escaping its allocation scope (via mutation of outer variable)
            let dst = if flag { v } else { other }
            dst.a = v.b
            ^^^^^^^^^^^
        }
```

**a reference into the object itself may not be stored, not even into what the object points at**

`&v.n` is good for this block only, like `v`. `v.shared` would keep it for
longer.

```metall
{
    struct Shared { back &Int }
    struct Obj {
        n Int
        shared &mut Shared
    }
    fun view(o &mut Obj) noescape &mut Obj { o }
    fun pin(o &mut Obj) void {
        let v = view(o)
        v.shared.back = &v.n
    }
}
```

```error
test.met:10:25: reference escaping its allocation scope (via mutation of outer variable)
            let v = view(o)
            v.shared.back = &v.n
                            ^^^^
        }
    trace:
      test.met:9:9: stored into `v` here
                let v = view(o)
                ^^^^^^^^^^^^^^^
      test.met:10:9: escapes here
                v.shared.back = &v.n
                ^^^^^^^^^^^^^^^^^^^^
```

**a method that keeps a reference to its receiver cannot be called through a `noescape` result**

`pin` stores `&o.n` into `o.shared`, which is the store of the case before.

```metall
{
    struct Shared { back &Int }
    struct Obj {
        n Int
        shared &mut Shared
    }
    fun Obj.pin(o &mut Obj) void {
        o.shared.back = &o.n
    }
    fun view(o &mut Obj) noescape &mut Obj { o }
    fun f(o &mut Obj) void {
        let v = view(o)
        v.pin()
    }
}
```

```error
test.met:13:9: reference escaping its allocation scope (via mutation of outer variable)
            let v = view(o)
            v.pin()
            ^^^^^^^
        }
    trace:
      test.met:12:9: stored into `v` here
                let v = view(o)
                ^^^^^^^^^^^^^^^
      test.met:13:9: passed to `test.__stmt.Obj.pin` here
                v.pin()
                ^
      test.met:8:25: borrowed here
                o.shared.back = &o.n
                                ^^^^
      test.met:8:9: stored into `o` here
                o.shared.back = &o.n
                ^^^^^^^^^^^^^^^^^^^^
      test.met:13:9: escapes here
                v.pin()
                ^^^^^^^
```

**what is read through a `noescape` result may be stored into memory an extern returned**

`other` points at memory `get_holder` returned. Nothing stored into such memory
is checked, so `v.a` may leave `h` that way.

```metall module
struct Holder {
    a &Int
}

extern fun get_int() &Int
extern fun get_holder() &mut Holder

fun Holder.view(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let first = unsafe get_int()
    mut h = Holder(first)
    let other = unsafe get_holder()
    let v = h.view()
    other.a = v.a
}
```

```error
```

**a reference that lives as long as the object may be written through a `noescape` result**

`a` hands back the holder it was given. `fallback` lives as long as `h`, so
storing a reference to it through that result is fine.

```metall
{
    struct Holder { value &Int }
    fun a(h &mut Holder) noescape &mut Holder { h }
    fun f() void {
        mut fallback = 0
        mut h = Holder(&fallback)
        let r = a(&mut h)
        r.value = &fallback
    }
}
```

```error
```

**a block-local reference may not be written through a `noescape` result**

`local` dies with the inner block while `h` outlives it, so `h.value` would be
left pointing at storage that is gone.

```metall
{
    struct Holder { value &Int }
    fun a(h &mut Holder) noescape &mut Holder { h }
    fun f(fallback &Int) &Int {
        mut h = Holder(fallback)
        {
            mut local = 1
            a(&mut h).value = &local
        }
        h.value
    }
}
```

```error
test.met:8:31: reference escaping its allocation scope (via mutation of outer variable)
                mut local = 1
                a(&mut h).value = &local
                                  ^^^^^^
            }
```

**a value read in an inner block may go back through a `noescape` result of the outer block**

Both results point at `h`. The block that a result was made in does not
decide whether a value is back in its object.

```metall module
struct Holder {
    value &Int
    other &Int
}

fun view(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&one, &two)
    let outer = view(&mut h)
    {
        outer.value = view(&mut h).other
    }
}
```

```error
```

**a value read in a loop body may go back through a `for &mut` reference into the same object**

```metall module
struct Holder {
    other &Int
    items []mut &Int
}

fun view(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let @a = Arena()
    let one = 1
    mut h = Holder(&one, @a.slice.<&Int>(2, &one))
    for &mut r in view(&mut h).items {
        r.* = view(&mut h).other
    }
}
```

```error
```

**a value read in a match arm may go back through a by-reference binding into the same object**

```metall module
struct Slot {
    r &Int
}

union Maybe = Slot | Int

struct Holder {
    other &Int
    slot Maybe
}

fun view(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut h = Holder(&two, Maybe(Slot(&one)))
    match &mut view(&mut h).slot {
        case Slot &mut s: s.r = view(&mut h).other
        case Int: {}
    }
}
```

```error
```

**a value read from a part may go back into it through a result of the outer block that points at the whole**

`outer` points at `h` and `item_of` at the `Item` that `h` holds, so the
value stays inside `h`.

```metall module
struct Item {
    r &Int
    s &Int
}

struct Holder {
    item &mut Item
}

fun view(h &mut Holder) noescape &mut Holder {
    h
}

fun item_of(h &mut Holder) noescape &mut Item {
    h.item
}

fun main() void {
    let one = 1
    let two = 2
    mut item = Item(&one, &two)
    mut h = Holder(&mut item)
    let outer = view(&mut h)
    {
        outer.item.r = item_of(&mut h).s
    }
}
```

```error
```

**a value read from the whole may go into a part through a result of the outer block that points at the part**

```metall module
struct Item {
    r &Int
}

struct Holder {
    value &Int
    item &mut Item
}

fun view(h &mut Holder) noescape &mut Holder {
    h
}

fun item_of(h &mut Holder) noescape &mut Item {
    h.item
}

fun main() void {
    let one = 1
    let two = 2
    mut item = Item(&one)
    mut h = Holder(&two, &mut item)
    let part = item_of(&mut h)
    {
        part.r = view(&mut h).value
    }
}
```

```error
```

**a value read in an inner block cannot go into another object through a `noescape` result of the outer block**

`outer` points at `b`, and the value was read from `a`.

```metall module
struct Holder {
    value &Int
}

fun view(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let one = 1
    let two = 2
    mut a = Holder(&one)
    mut b = Holder(&two)
    let outer = view(&mut b)
    {
        outer.value = view(&mut a).value
    }
}
```

```error
test.met:16:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            outer.value = view(&mut a).value
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
```

**a value read in an inner block may go back into memory of a foreign function through a result of the outer block**

Both results point at memory that `cell` hands out. Nothing is known about
that memory, so the two are taken to be the same object.

```metall module
struct Holder {
    value &Int
    other &Int
}

extern fun cell() &mut Holder

fun view() noescape &mut Holder {
    unsafe cell()
}

fun main() void {
    let outer = view()
    {
        outer.value = view().other
    }
}
```

```error
```

**a value read from a local object in an inner block cannot go into memory of a foreign function through a result of the outer block**

`outer` points at memory that `cell` hands out, and `h` is not that memory.

```metall module
struct Holder {
    value &Int
}

extern fun cell() &mut Holder

fun far() noescape &mut Holder {
    unsafe cell()
}

fun view(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let one = 1
    mut h = Holder(&one)
    let outer = far()
    {
        outer.value = view(&mut h).value
    }
}
```

```error
test.met:20:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            outer.value = view(&mut h).value
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
```

**a value read from memory of a foreign function in an inner block cannot go into a local object through a result of the outer block**

`outer` points at `h`, and the value was read from memory that `cell` hands
out. It would stay in `h` after the inner block.

```metall module
struct Holder {
    value &Int
}

extern fun cell() &mut Holder

fun far() noescape &mut Holder {
    unsafe cell()
}

fun view(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let one = 1
    mut h = Holder(&one)
    let outer = view(&mut h)
    {
        outer.value = far().value
    }
}
```

```error
test.met:20:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            outer.value = far().value
            ^^^^^^^^^^^^^^^^^^^^^^^^^
        }
```

**the same store is an error when the foreign function itself has the `noescape` result**

```metall module
struct Holder {
    value &Int
}

extern fun cell() noescape &mut Holder

fun view(h &mut Holder) noescape &mut Holder {
    h
}

fun main() void {
    let one = 1
    mut h = Holder(&one)
    let outer = unsafe cell()
    {
        outer.value = view(&mut h).value
    }
}
```

```error
test.met:16:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            outer.value = view(&mut h).value
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
```

## Generic instantiation

A generic function is checked once for every set of type arguments it is called
with, against those concrete types. `Box<&Int>` carries a borrow that `Box<Int>`
does not, so what a body does with a `T` value depends on what `T` is, and
`noescape` on a generic return holds for every `T`.

**borrow carried through a generic type parameter escapes**

```metall module
let g = 0
struct Box<T> { value T }
fun unbox<T>(b Box<T>) T { b.value }
fun main() void {
    mut sink = &g
    {
        mut inner = 5
        sink = unbox.<&Int>(Box<&Int>(&inner))
    }
}
```

```error
test.met:8:39: reference escaping its allocation scope (via mutation of outer variable)
            mut inner = 5
            sink = unbox.<&Int>(Box<&Int>(&inner))
                                          ^^^^^^
        }
```

**generic noescape return is enforced**

```metall module
let g = 0
fun borrow<T>(x &T) noescape &T { x }
fun main() void {
    mut sink = &g
    {
        sink = borrow.<Int>(&g)
    }
}
```

```error
test.met:6:9: reference escaping its allocation scope (via mutation of outer variable)
        {
            sink = borrow.<Int>(&g)
            ^^^^^^^^^^^^^^^^^^^^^^^
        }
```

**generic noescape return used in place is fine**

```metall module
let g = 0
fun borrow<T>(x &T) noescape &T { x }
fun main() void {
    let _ = borrow.<Int>(&g).*
}
```

```error
```

**generic self-recursive noescape return escapes**

```metall module
let g = 0
fun deep<T>(x &T, n Int) noescape &T {
    if n <= 0 { x } else { deep.<T>(x, n - 1) }
}
fun main() void {
    let _ = deep.<Int>(&g, 3).*
}
```

```error
test.met:3:28: reference escaping its allocation scope (via block result)
    fun deep<T>(x &T, n Int) noescape &T {
        if n <= 0 { x } else { deep.<T>(x, n - 1) }
                               ^^^^^^^^^^^^^^^^^^
    }
```

**`noescape` may be written on a result whose type is a type parameter**

```metall module
let g = 0
fun id<T>(x &T) noescape &T { x }
fun keep<T>(x &T) noescape T { x.* }
fun main() void { let _ = id.<Int>(&g).* }
```

```error
```

## Uninstantiated generics

A generic function is checked once for every set of type arguments it is called
with. One that is never called is checked once anyway, with nothing known about
its type parameters, which is enough to see a reference to storage that dies
with the body.

**a generic function nobody calls is still checked for escapes**

```metall module
fun dangle<T>(x T) &T {
    let y = x
    &y
}

fun main() void {
    DebugIntern.print_int(1)
}
```

```error
test.met:3:5: reference escaping its allocation scope (via block result)
        let y = x
        &y
        ^^
    }
```

**a generic function that calls a shape method is checked for each type it is called with**

`peek` calls `r.read()`, and which `read` that is depends on what `T` is. So
`peek` is checked for `File` and not on its own.

```metall module
shape Reader {
    fun Reader.read(r &Reader) Int
}

struct File { fd Int }

fun File.read(f &File) Int { f.fd }

fun peek<T Reader>(r &T) Int {
    let local = r.read()
    local
}

fun main() void {
    let f = File(3)
    DebugIntern.print_int(peek.<File>(&f))
}
```

```error
```

## References To Temporaries

**ref to call result used in place is fine**

```metall
{
    fun make() Int { 1 }
    fun take(x &Int) void {}
    take(&make())
}
```

```error
```

**ref to call result cannot escape via block result**

```metall
{
    fun make() Int { 1 }
    let r = {
        &make()
    }
    r
}
```

```error
test.met:4:9: reference escaping its allocation scope (via block result)
        let r = {
            &make()
            ^^^^^^^
        }
```

**mut ref to call result cannot escape via return**

```metall
{
    fun make() Int { 1 }
    fun leak() &mut Int { &mut make() }
    leak()
}
```

```error
test.met:3:27: reference escaping its allocation scope (via block result)
        fun make() Int { 1 }
        fun leak() &mut Int { &mut make() }
                              ^^^^^^^^^^^
        leak()
```

**ref to struct literal cannot escape via return**

```metall
{
    struct Pair {
        a Int
        b Int
    }
    fun leak() &Pair { &Pair(1, 2) }
    leak()
}
```

```error
test.met:6:24: reference escaping its allocation scope (via block result)
        }
        fun leak() &Pair { &Pair(1, 2) }
                           ^^^^^^^^^^^
        leak()
```

The self-hosted compiler knows both fields of the `Pair`, so the `Pair` is in the binary and never dies.

```error:self-host
```

## Deref-assign into a field of a longer-lived struct

`let pp = &mut b.p` followed by `pp.* = <inner ref>` writes into `b.p`, so it
escapes whenever `b` outlives the reference written. That holds whether `b` is a
local value, an arena allocation, or reached through a reference.

**deref-assign into stack struct field escapes**

```metall
{
    struct Box { p &Int }
    mut seed = 0
    mut b = Box(&seed)
    {
        mut w = 99
        let pp = &mut b.p
        pp.* = &w
    }
}
```

```error
test.met:8:16: reference escaping its allocation scope (via deref assignment)
            let pp = &mut b.p
            pp.* = &w
                   ^^
        }
```

**deref-assign into heap struct field escapes**

```metall
{
    struct Box { p &Int }
    let @a = Arena()
    mut seed = 0
    let b = @a.new.<Box>(Box(&seed))
    {
        mut w = 99
        let pp = &mut b.p
        pp.* = &w
    }
}
```

```error
test.met:9:16: reference escaping its allocation scope (via deref assignment)
            let pp = &mut b.p
            pp.* = &w
                   ^^
        }
```

**deref-assign into ref-projected struct field escapes**

```metall
{
    struct Box { p &Int }
    let @a = Arena()
    let inner = @a.new.<Int>(0)
    mut holder = Box(inner)
    let b = &mut holder
    {
        mut w = 99
        let pp = &mut b.p
        pp.* = &w
    }
}
```

```error
test.met:10:16: reference escaping its allocation scope (via deref assignment)
            let pp = &mut b.p
            pp.* = &w
                   ^^
        }
```

**for &x deref-assign into a same-scope heap struct field does not escape**

The arena holding `b` and the array literal the loop iterates are both created
in this block, so `b.p` cannot be read after the elements are gone.

```metall
{
    struct Box { p &Int }
    let @a = Arena()
    mut seed = 0
    let b = @a.new.<Box>(Box(&seed))
    for &x in [1, 2, 3] {
        let pp = &mut b.p
        pp.* = x
    }
}
```

```error
```

**deref-assign into a heap field that held an arena reference escapes**

`b` lives in `@a`, and `b.p` pointed into `@a` before the write. `pp` still
names the arena field, and `&w` dies with the inner block.

```metall
{
    struct Box { p &Int }
    let @a = Arena()
    let inner = @a.new.<Int>(0)
    let b = @a.new.<Box>(Box(inner))
    {
        mut w = 99
        let pp = &mut b.p
        pp.* = &w
    }
}
```

```error
test.met:9:16: reference escaping its allocation scope (via deref assignment)
            let pp = &mut b.p
            pp.* = &w
                   ^^
        }
```

**deref-assign into same-scope heap field is fine**

```metall
{
    struct Box { p &Int }
    let @a = Arena()
    let inner = @a.new.<Int>(0)
    let b = @a.new.<Box>(Box(inner))
    mut w = 99
    let pp = &mut b.p
    pp.* = &w
}
```

```error
```

**deref-assign through conditional two-arena referent escapes**

`sel` may point at the `@outer` box or the `@inner` one, so `pp` reaches both.
`mid` outlives `@inner` but not `@outer`, and a write that escapes on either
route is reported.

```metall
{
    struct Box { p &Int }
    let @outer = Arena()
    let oi = @outer.new.<Int>(0)
    let bo = @outer.new.<Box>(Box(oi))
    {
        mut mid = 7
        {
            let @inner = Arena()
            let ii = @inner.new.<Int>(0)
            let bi = @inner.new.<Box>(Box(ii))
            let sel = if true { bo } else { bi }
            let pp = &mut sel.p
            pp.* = &mid
        }
    }
}
```

```error
test.met:14:20: reference escaping its allocation scope (via deref assignment)
                let pp = &mut sel.p
                pp.* = &mid
                       ^^^^
            }
```

## `&x` names where `x` lives, not what `x` points at

A deref-assign is checked against the storage the pointer leads to. `&mut local`
leads to `local`'s own storage even when `local` holds a reference to something
older, and a pointer that may lead into an arena is checked against the arena.

**deref-assign overwriting a same-scope ref does not escape**

`pp` leads to `local`, which shares its block with `z`, so overwriting `local`
with `&z` leaves it pointing at storage that is still alive. That `local` held
`&outer` beforehand does not make the write reach `outer`.

```metall
{
    mut outer = 0
    {
        mut local = &outer
        mut pp = &mut local
        mut z = 5
        pp.* = &z
    }
}
```

```error
```

**deref-assign through a pointer that may lead into an arena escapes**

`sel` is either `&mut sbox`, which dies with the innermost block, or `bh`, which
lives in `@outer` and outlives `mid`. Writing `&mid` through `sel.p` is reported
because on the `@outer` route the reference stays readable after `mid` is gone.

```metall
{
    struct Box { p &Int }
    let @outer = Arena()
    let oi = @outer.new.<Int>(0)
    let bh = @outer.new.<Box>(Box(oi))
    {
        mut mid = 7
        {
            mut sbox = Box(oi)
            let sel = if true { &mut sbox } else { bh }
            let pp = &mut sel.p
            pp.* = &mid
        }
    }
}
```

```error
test.met:12:20: reference escaping its allocation scope (via deref assignment)
                let pp = &mut sel.p
                pp.* = &mid
                       ^^^^
            }
```

## Every deref step leads to different storage

A write is checked against the storage the whole place names. `w.*.*` writes two
steps past `w`, which is neither `w` nor what `w` points at.

**a write two derefs deep into a longer-lived ref escapes**

`w.*.*` names `y`, declared in the outer block. `v` dies with the inner block,
so the reference stored into `y` would outlive what it points at.

```metall
{
    mut x = 0
    mut y = &x
    {
        mut z = &mut y
        mut w = &mut z
        mut v = 99
        w.*.* = &v
    }
}
```

```error
test.met:8:17: reference escaping its allocation scope (via deref assignment)
            mut v = 99
            w.*.* = &v
                    ^^
        }
```

**a write three derefs deep into a longer-lived ref escapes**

`u.*.*.*` names `y`, declared in the outer block, and `v` dies with the inner
block. Depth changes nothing about the rule.

```metall
{
    mut x = 0
    mut y = &x
    {
        mut z = &mut y
        mut w = &mut z
        mut u = &mut w
        mut v = 99
        u.*.*.* = &v
    }
}
```

```error
test.met:9:19: reference escaping its allocation scope (via deref assignment)
            mut v = 99
            u.*.*.* = &v
                      ^^
        }
```

**a write two derefs deep into a struct field escapes**

`ppb.*.*.p` names `b.p` in the outer block, and `local` dies with the inner one.

```metall
{
    struct Box { p &Int }
    mut x = 0
    mut b = Box(&x)
    {
        mut pb = &mut b
        mut ppb = &mut pb
        mut local = 99
        ppb.*.*.p = &local
    }
}
```

```error
test.met:9:21: reference escaping its allocation scope (via mutation of outer variable)
            mut local = 99
            ppb.*.*.p = &local
                        ^^^^^^
        }
```

**a write two derefs deep into a same-scope ref does not escape**

`w.*.*` names `y`, which shares its block with `v`, so the stored reference
cannot outlive what it points at.

```metall
{
    mut x = 0
    mut y = &x
    mut z = &mut y
    mut w = &mut z
    mut v = 99
    w.*.* = &v
}
```

```error
```

**a function storing a reference eleven dereferences down is still checked**

`deep` assigns through eleven dereferences, and the write lands in `p1`. `p1`
outlives the block and `inner` does not.

```metall
{
    fun deep(a &mut &mut &mut &mut &mut &mut &mut &mut &mut &mut &mut &mut Int, b &mut Int) void {
        a.*.*.*.*.*.*.*.*.*.*.* = b
    }
    fun main_() void {
        mut target = 1
        mut p1 = &mut target
        {
            mut inner = 99
            mut p2 = &mut p1
            mut p3 = &mut p2
            mut p4 = &mut p3
            mut p5 = &mut p4
            mut p6 = &mut p5
            mut p7 = &mut p6
            mut p8 = &mut p7
            mut p9 = &mut p8
            mut p10 = &mut p9
            mut p11 = &mut p10
            mut p12 = &mut p11
            deep(p12, &mut inner)
        }
    }
}
```

```error
test.met:21:23: reference escaping its allocation scope (via mutation of outer variable)
                mut p12 = &mut p11
                deep(p12, &mut inner)
                          ^^^^^^^^^^
            }
    trace:
      test.met:21:23: borrowed here
                    deep(p12, &mut inner)
                              ^^^^^^^^^^
      test.met:21:23: passed to `test.__stmt.deep` here
                    deep(p12, &mut inner)
                              ^^^^^^^^^^
      test.met:3:9: stored into `a` here
                a.*.*.*.*.*.*.*.*.*.*.* = b
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:21:13: escapes here
                    deep(p12, &mut inner)
                    ^^^^^^^^^^^^^^^^^^^^^
```

## Copying an element out of a slice does not copy the slice's backing

`shapes[i]` and `s[0]` are elements. Each reaches what that element points at,
not the storage the slice covers, so a copy of an element may outlive the slice
it came from. Storing the slice itself is the other way round: it carries the
storage it covers.

**copying a stack-backed slice into an arena drops the stack backing**

`new_sprite` copies each element of `shapes` into `copy`, which lives in `@a`.
The `points` of each shape already live in `@a` and are what the copies reach.
The array the source slice covers is not, and no copy points into it.

```metall
{
    struct Shape { points []Int }
    struct Sprite { shapes []Shape }
    fun new_sprite(shapes []Shape, @a Arena) Sprite {
        let copy = unsafe @a.slice_uninit.<Shape>(shapes.len)
        for i in 0..shapes.len {
            copy[i] = shapes[i]
        }
        Sprite(copy)
    }
    fun make_shape(@a Arena) Shape {
        let pts = @a.slice.<Int>(3, 0)
        Shape(pts)
    }
    fun build(@a Arena) Sprite {
        new_sprite([make_shape(@a)][..], @a)
    }
}
```

```error
```

**returning a slice element drops the slice's own backing**

`first` returns `s[0]`, the element, not the slice. The slice `arr` is backed by a
local arena, but the returned reference points at the caller's `target`, so it does
not dangle.

```metall
{
    fun first(s []&Int) &Int { s[0] }
    fun get(target &Int) &Int {
        let @a = Arena()
        let arr = @a.slice.<&Int>(1, target)
        first(arr)
    }
}
```

```error
```

**an element whose content is shorter-lived than the arena still escapes**

Only the storage the source slice covers is left behind. What the elements point
at is kept, so copying a shape whose `points` live in `@inner` into the
longer-lived `@a` still escapes.

```metall
{
    struct Shape { points []Int }
    struct Sprite { shapes []Shape }
    fun new_sprite(shapes []Shape, @a Arena) Sprite {
        let copy = unsafe @a.slice_uninit.<Shape>(shapes.len)
        for i in 0..shapes.len {
            copy[i] = shapes[i]
        }
        Sprite(copy)
    }
    fun make_shape(@a Arena) Shape {
        let pts = @a.slice.<Int>(3, 0)
        Shape(pts)
    }
    fun bad(@a Arena) Sprite {
        let @inner = Arena()
        let s = make_shape(@inner)
        new_sprite([s][..], @a)
    }
}
```

```error
test.met:18:9: reference escaping its allocation scope (via mutation of outer variable)
            let s = make_shape(@inner)
            new_sprite([s][..], @a)
            ^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:16:22: arena created here
                let @inner = Arena()
                             ^^^^^^^
      test.met:16:9: stored into `@inner` here
                let @inner = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:17:28: passed to `test.__stmt.make_shape` here
                let s = make_shape(@inner)
                                   ^^^^^^
      test.met:17:17: returned from `test.__stmt.make_shape` here
                let s = make_shape(@inner)
                        ^^^^^^^^^^^^^^^^^^
      test.met:17:9: stored into `s` here
                let s = make_shape(@inner)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:18:20: passed to `test.__stmt.new_sprite` here
                new_sprite([s][..], @a)
                           ^^^^^^^
      test.met:7:13: stored into `copy` here
                    copy[i] = shapes[i]
                    ^^^^^^^^^^^^^^^^^^^
      test.met:18:9: escapes here
                new_sprite([s][..], @a)
                ^^^^^^^^^^^^^^^^^^^^^^^
```

**a slice stored in an arena box keeps its backing borrow**

A bare slice is a borrow like a ref: boxing one into an arena must carry the
slice's backing, or a stack-backed slice would outlive its frame inside the box.

```metall
{
    struct Box { s []U8 }
    fun leak(@a Arena) void {
        let b = {
            mut buf = [U8(1), U8(2)]
            @a.new.<Box>(Box(buf[..]))
        }
    }
}
```

```error
test.met:6:30: reference escaping its allocation scope (via arena allocation)
                mut buf = [U8(1), U8(2)]
                @a.new.<Box>(Box(buf[..]))
                                 ^^^^^^^
            }
```

## A closure cannot outlive the frame it was written in

**closure capture by ref used locally does not escape**

```metall
fun foo() Int {
    let x = 42
    let get = fun[&x]() Int { x.* }
    get()
}
```

```error
```

**a closure may leave the block it was built in**

The captures are one struct on the frame of `foo`, and a block that runs once
never writes over them, so the closure is as good outside the block as in it.

```metall
fun foo() Int {
    let add = {
        let n = 42
        fun[n](x Int) Int { x + n }
    }
    add(8)
}
```

```error
```

**by-ref capture of a subscope local escapes even when the closure stays in the function**

Same shape with `&n`: the closure never leaves `foo`, but it borrows `n`, which
dies when the subscope ends. Staying inside the function is not enough when the
capture is by reference.

```metall
fun foo() Int {
    let g = {
        mut n = 42
        fun[&n](x Int) Int { x + n.* }
    }
    g(8)
}
```

```error
test.met:4:13: reference escaping its allocation scope (via block result)
            mut n = 42
            fun[&n](x Int) Int { x + n.* }
                ^^
        }
```

**a closure cannot be kept past a block when a function declared later hands its capture a reference into that block**

`keep = fun[r]() Int { r.* }` is an error. `r` is what `id(&c)` hands back,
and that is `&c`. `c` dies with the inner block and `keep` does not. `id` is
declared after `run` here. The report has to be the same as with `id` declared
first, so where a function is declared makes no difference.

```metall module
fun run() Int {
    mut zero = 0
    mut z = &zero
    mut keep = fun[z]() Int { z.* }
    {
        mut c = 5
        let r = id(&c)
        keep = fun[r]() Int { r.* }
    }
    keep()
}

fun main() void {
    _ = run()
}

fun id(r &Int) &Int {
    r
}
```

```error
test.met:7:20: reference escaping its allocation scope (via mutation of outer variable)
            mut c = 5
            let r = id(&c)
                       ^^
            keep = fun[r]() Int { r.* }
    trace:
      test.met:7:20: borrowed here
                let r = id(&c)
                           ^^
      test.met:7:20: passed to `main.id` here
                let r = id(&c)
                           ^^
      test.met:7:17: returned from `main.id` here
                let r = id(&c)
                        ^^^^^^
      test.met:7:9: stored into `r` here
                let r = id(&c)
                ^^^^^^^^^^^^^^
      test.met:8:16: captured by a closure here
                keep = fun[r]() Int { r.* }
                       ^^^^^^^^^^^^^^^^^^^^
      test.met:8:9: escapes here
                keep = fun[r]() Int { r.* }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**the same closure may be kept when the reference lives long enough**

`run` compiles. `id(&zero)` hands back `&zero`, and `zero` lives as long as
`keep` does. That `id` is declared later must not make the closure die with
the inner block.

```metall module
fun run() Int {
    mut zero = 0
    mut z = &zero
    mut keep = fun[z]() Int { z.* }
    {
        let r = id(&zero)
        keep = fun[r]() Int { r.* }
    }
    keep()
}

fun main() void {
    _ = run()
}

fun id(r &Int) &Int {
    r
}
```

```error
```

**a closure cannot be kept past a block when its capture is pointed into that block after the closure was stored**

`r = &c` is an error. The closure copied `r` while it still pointed at `zero`,
so this program would run fine. But the order of statements is not followed:
`r` may point at `zero` or at `c`, and so may the copy the closure holds. The
same program with `keep = r` in place of the closure is an error for the same
reason.

```metall module
fun run() Int {
    mut zero = 0
    mut z = &zero
    mut keep = fun[z]() Int { z.* }
    {
        mut c = 5
        mut r = &zero
        keep = fun[r]() Int { r.* }
        r = &c
    }
    keep()
}

fun main() void {
    _ = run()
}
```

```error
test.met:9:13: reference escaping its allocation scope (via mutation of outer variable)
            keep = fun[r]() Int { r.* }
            r = &c
                ^^
        }
    trace:
      test.met:9:13: borrowed here
                r = &c
                    ^^
      test.met:9:9: stored into `r` here
                r = &c
                ^^^^^^
      test.met:8:16: captured by a closure here
                keep = fun[r]() Int { r.* }
                       ^^^^^^^^^^^^^^^^^^^^
      test.met:8:9: escapes here
                keep = fun[r]() Int { r.* }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**keeping a closure that holds such a closure reports the first assignment only**

`keep = fun[r]() Int { r.* }` is the error, as in the first of these cases.
`outer` holds a copy of `keep`. An assignment that is an error does not
happen, so `keep` never holds `&c`, and `outer = fun[keep]() Int { keep() }`
has nothing more to report.

```metall module
fun run() Int {
    mut zero = 0
    mut z = &zero
    mut keep = fun[z]() Int { z.* }
    mut outer = fun[keep]() Int { keep() }
    {
        mut c = 5
        let r = id(&c)
        keep = fun[r]() Int { r.* }
        outer = fun[keep]() Int { keep() }
    }
    outer()
}

fun main() void {
    _ = run()
}

fun id(r &Int) &Int {
    r
}
```

```error
test.met:8:20: reference escaping its allocation scope (via mutation of outer variable)
            mut c = 5
            let r = id(&c)
                       ^^
            keep = fun[r]() Int { r.* }
    trace:
      test.met:8:20: borrowed here
                let r = id(&c)
                           ^^
      test.met:8:20: passed to `main.id` here
                let r = id(&c)
                           ^^
      test.met:8:17: returned from `main.id` here
                let r = id(&c)
                        ^^^^^^
      test.met:8:9: stored into `r` here
                let r = id(&c)
                ^^^^^^^^^^^^^^
      test.met:9:16: captured by a closure here
                keep = fun[r]() Int { r.* }
                       ^^^^^^^^^^^^^^^^^^^^
      test.met:9:9: escapes here
                keep = fun[r]() Int { r.* }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**closure capturing a value by value escapes when returned**

A closure keeps its captures on the frame of the function it is written in,
also when `x` is copied by value. So it cannot be returned.

```metall
fun foo() fun() Int {
    let x = 42
    fun[x]() Int { x }
}
```

```error
test.met:3:5: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
        let x = 42
        fun[x]() Int { x }
        ^^^^^^^^^^^^^^^^^^
    }
```

The self-hosted compiler knows the value of `x`, so the closure captures nothing and can be returned.

```error:self-host
```

**closure capturing a parameter by value escapes when returned**

```metall
fun make_adder(n Int) fun(Int) Int {
    fun[n](x Int) Int { x + n }
}
```

```error
test.met:2:5: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
    fun make_adder(n Int) fun(Int) Int {
        fun[n](x Int) Int { x + n }
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**closure capture ref by value escapes when returned**

```metall
fun foo() fun() &Int {
    mut x = 42
    mut r = &x
    fun[r]() &Int { r }
}
```

```error
test.met:4:5: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
        mut r = &x
        fun[r]() &Int { r }
        ^^^^^^^^^^^^^^^^^^^
    }

test.met:3:13: reference escaping its allocation scope (via block result)
        mut x = 42
        mut r = &x
                ^^
        fun[r]() &Int { r }
    trace:
      test.met:3:13: borrowed here
            mut r = &x
                    ^^
      test.met:3:5: stored into `r` here
            mut r = &x
            ^^^^^^^^^^
      test.met:4:5: captured by a closure here
            fun[r]() &Int { r }
            ^^^^^^^^^^^^^^^^^^^
      test.met:4:5: escapes here
            fun[r]() &Int { r }
            ^^^^^^^^^^^^^^^^^^^
```

**closure capture by ref escapes when returned**

```metall
fun foo() fun() &Int {
    mut x = 42
    fun[&x]() &Int { x }
}
```

```error
test.met:3:5: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
        mut x = 42
        fun[&x]() &Int { x }
        ^^^^^^^^^^^^^^^^^^^^
    }

test.met:3:9: reference escaping its allocation scope (via block result)
        mut x = 42
        fun[&x]() &Int { x }
            ^^
    }
```

**closure with inferred types escapes ref via return**

```metall
fun foo() fun() &Int {
    mut x = 42
    mut r = &x
    fun[r]() { r }
}
```

```error
test.met:4:5: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
        mut r = &x
        fun[r]() { r }
        ^^^^^^^^^^^^^^
    }

test.met:3:13: reference escaping its allocation scope (via block result)
        mut x = 42
        mut r = &x
                ^^
        fun[r]() { r }
    trace:
      test.met:3:13: borrowed here
            mut r = &x
                    ^^
      test.met:3:5: stored into `r` here
            mut r = &x
            ^^^^^^^^^^
      test.met:4:5: captured by a closure here
            fun[r]() { r }
            ^^^^^^^^^^^^^^
      test.met:4:5: escapes here
            fun[r]() { r }
            ^^^^^^^^^^^^^^
```

**closure captures allocator by value used locally**

```metall
fun foo() void {
    let @a = Arena()
    let alloc = fun[@a]() []Int { @a.slice.<Int>(3, 0) }
    _ = alloc()
}
```

```error
```

**closure capturing allocator escapes allocator scope**

```metall
fun foo() fun() []Int {
    let @a = Arena()
    fun[@a]() []Int { @a.slice.<Int>(3, 0) }
}
```

```error
test.met:3:5: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
        let @a = Arena()
        fun[@a]() []Int { @a.slice.<Int>(3, 0) }
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }

test.met:3:5: reference escaping its allocation scope (via block result)
        let @a = Arena()
        fun[@a]() []Int { @a.slice.<Int>(3, 0) }
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:2:14: arena created here
            let @a = Arena()
                     ^^^^^^^
      test.met:2:5: stored into `@a` here
            let @a = Arena()
            ^^^^^^^^^^^^^^^^
      test.met:3:5: captured by a closure here
            fun[@a]() []Int { @a.slice.<Int>(3, 0) }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:5: escapes here
            fun[@a]() []Int { @a.slice.<Int>(3, 0) }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**closure stored through a `&mut` param escapes**

A closure carries its captured borrow, so storing one through a `&mut` parameter
leaks that borrow the same as storing a reference would.

```metall
{
    struct Holder { f fun() Int }
    fun store(slot &mut Holder, v Holder) void { slot.* = v }
    fun build() Holder {
        mut h = Holder(fun() Int { 0 })
        mut local = 42
        store(&mut h, Holder(fun[&local]() Int { local.* }))
        h
    }
}
```

```error
test.met:8:9: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
            store(&mut h, Holder(fun[&local]() Int { local.* }))
            h
            ^
        }
    trace:
      test.met:7:30: captured by a closure here
                store(&mut h, Holder(fun[&local]() Int { local.* }))
                                     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:23: passed to `test.__stmt.store` here
                store(&mut h, Holder(fun[&local]() Int { local.* }))
                              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:50: stored into `slot` here
            fun store(slot &mut Holder, v Holder) void { slot.* = v }
                                                         ^^^^^^^^^^
      test.met:8:9: escapes here
                h
                ^

test.met:7:34: reference escaping its allocation scope (via block result)
            mut local = 42
            store(&mut h, Holder(fun[&local]() Int { local.* }))
                                     ^^^^^^
            h
    trace:
      test.met:7:34: borrowed here
                store(&mut h, Holder(fun[&local]() Int { local.* }))
                                         ^^^^^^
      test.met:7:30: captured by a closure here
                store(&mut h, Holder(fun[&local]() Int { local.* }))
                                     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:23: passed to `test.__stmt.store` here
                store(&mut h, Holder(fun[&local]() Int { local.* }))
                              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:50: stored into `slot` here
            fun store(slot &mut Holder, v Holder) void { slot.* = v }
                                                         ^^^^^^^^^^
      test.met:8:9: escapes here
                h
                ^
```

**closure unwrapped from a match value-binding escapes**

Unwrapping a closure-bearing variant with a value binding keeps the matched
value's borrow, so returning it escapes.

```metall
{
    struct Cell { f fun() Int }
    union Maybe = Cell | None
    fun unwrap(m Maybe) Cell {
        match m {
            case Cell c: c
            else: Cell(fun() Int { 0 })
        }
    }
    fun build() Cell {
        mut local = 42
        mut m = Maybe(Cell(fun[&local]() Int { local.* }))
        unwrap(m)
    }
}
```

```error
test.met:13:9: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
            mut m = Maybe(Cell(fun[&local]() Int { local.* }))
            unwrap(m)
            ^^^^^^^^^
        }
    trace:
      test.met:12:28: captured by a closure here
                mut m = Maybe(Cell(fun[&local]() Int { local.* }))
                                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:23: wrapped into a union here
                mut m = Maybe(Cell(fun[&local]() Int { local.* }))
                              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:9: stored into `m` here
                mut m = Maybe(Cell(fun[&local]() Int { local.* }))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:16: passed to `test.__stmt.unwrap` here
                unwrap(m)
                       ^
      test.met:13:9: returned from `test.__stmt.unwrap` here
                unwrap(m)
                ^^^^^^^^^
      test.met:13:9: escapes here
                unwrap(m)
                ^^^^^^^^^

test.met:12:32: reference escaping its allocation scope (via block result)
            mut local = 42
            mut m = Maybe(Cell(fun[&local]() Int { local.* }))
                                   ^^^^^^
            unwrap(m)
    trace:
      test.met:12:32: borrowed here
                mut m = Maybe(Cell(fun[&local]() Int { local.* }))
                                       ^^^^^^
      test.met:12:28: captured by a closure here
                mut m = Maybe(Cell(fun[&local]() Int { local.* }))
                                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:23: wrapped into a union here
                mut m = Maybe(Cell(fun[&local]() Int { local.* }))
                              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:9: stored into `m` here
                mut m = Maybe(Cell(fun[&local]() Int { local.* }))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:16: passed to `test.__stmt.unwrap` here
                unwrap(m)
                       ^
      test.met:13:9: returned from `test.__stmt.unwrap` here
                unwrap(m)
                ^^^^^^^^^
      test.met:13:9: escapes here
                unwrap(m)
                ^^^^^^^^^
```

**a closure that is called but not stored does not escape**

```metall
{
    fun apply(f fun(Int) Int, x Int) Int { f(x) }
    fun use_it() Int {
        let n = 10
        apply(fun[n](k Int) Int { k + n }, 5)
    }
}
```

```error
```

**a closure stored into the variable it captured cannot be returned**

The closure captures `f` and is then put into `f`, so what it captured holds the
closure itself. Its captures live on `mk`'s frame, and returning it is reported
once.

```metall
{
    fun mk() fun() Int {
        mut f = fun() Int { 1 }
        f = fun[f]() Int { f() }
        f
    }
}
```

```error
test.met:5:9: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
            f = fun[f]() Int { f() }
            f
            ^
        }
    trace:
      test.met:4:13: captured by a closure here
                f = fun[f]() Int { f() }
                    ^^^^^^^^^^^^^^^^^^^^
      test.met:4:9: stored into `f` here
                f = fun[f]() Int { f() }
                ^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: escapes here
                f
                ^
```

## `@a.closure()` moves the captures into an arena

**@a.closure boxes a by-value capture so the closure can be returned**

`@a.closure` moves the captures into the arena, so a closure capturing a plain
value by value lives as long as the arena and may be returned.

```metall
fun make(@a Arena) fun() Int {
    let n = 42
    @a.closure(fun[n]() Int { n })
}
```

```error
```

**@a.closure boxing a capture that points into the arena returns ok**

The captured `r` is a `&mut Int` into `@a`, so the boxed closure reaches only the
arena and returns freely.

```metall
fun make(@a Arena) fun() Int {
    let r = @a.new(42)
    @a.closure(fun[r]() Int { r.* })
}
```

```error
```

**@a.closure cannot extend a by-ref capture of a local**

`@a.closure` moves the captures, not what they point at, so a `fun[&n]` in the
arena still cannot outlive `n`.

```metall
fun make(@a Arena) fun() Int {
    mut n = 42
    @a.closure(fun[&n]() Int { n.* })
}
```

```error
test.met:3:20: reference escaping its allocation scope (via arena allocation)
        mut n = 42
        @a.closure(fun[&n]() Int { n.* })
                       ^^
    }
```

**@a.closure of a by-value reference to a local stays bound to the local**

Capturing `&n` by value still carries `n`'s storage, so boxing cannot extend it.

```metall
fun make(@a Arena) fun() Int {
    mut n = 42
    mut r = &n
    @a.closure(fun[r]() Int { r.* })
}
```

```error
test.met:3:13: reference escaping its allocation scope (via arena allocation)
        mut n = 42
        mut r = &n
                ^^
        @a.closure(fun[r]() Int { r.* })
    trace:
      test.met:3:13: borrowed here
            mut r = &n
                    ^^
      test.met:3:5: stored into `r` here
            mut r = &n
            ^^^^^^^^^^
      test.met:4:16: captured by a closure here
            @a.closure(fun[r]() Int { r.* })
                       ^^^^^^^^^^^^^^^^^^^^
      test.met:4:16: escapes here
            @a.closure(fun[r]() Int { r.* })
                       ^^^^^^^^^^^^^^^^^^^^
```

**@a.closure into a local arena cannot escape the arena's scope**

The arena itself lives in `make`, so the boxed closure is bound to it and cannot
be returned.

```metall
fun make() fun() Int {
    let @local = Arena()
    let cell = @local.new(0)
    @local.closure(fun[cell]() Int { cell.* })
}
```

```error
test.met:4:20: reference escaping its allocation scope (via block result)
        let cell = @local.new(0)
        @local.closure(fun[cell]() Int { cell.* })
                       ^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:2:18: arena created here
            let @local = Arena()
                         ^^^^^^^
      test.met:2:5: stored into `@local` here
            let @local = Arena()
            ^^^^^^^^^^^^^^^^^^^^
      test.met:4:20: escapes here
            @local.closure(fun[cell]() Int { cell.* })
                           ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a closure put into an arena inside a struct still has its captures on the frame**

`@a.new` copies the `Holder` into the arena. The captures of the closure stay
on `make`'s frame, so the `Holder` cannot be returned. Only `@a.closure` moves
the captures.

```metall
{
    struct Holder { f fun(Int) Int }
    fun make(n Int, @a Arena) &mut Holder {
        @a.new(Holder(fun[n](x Int) Int { x + n }))
    }
}
```

```error
test.met:4:9: the captures of a closure cannot outlive the frame they live on (via arena allocation): box the closure with Arena.closure()
        fun make(n Int, @a Arena) &mut Holder {
            @a.new(Holder(fun[n](x Int) Int { x + n }))
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
```

## A closure carries its captures wherever the closure value goes

A closure value reaches what it captured, so reading it back out of a struct
field, an arena or a call through a fun value keeps the captures. Calling one
gives back what its body returns, which may be a capture, and that result
escapes exactly as returning the captured local directly would. It may also be
a reference to where the closure keeps a capture, so what a call hands back
lives no longer than the captures do.

**captured local returned through closure call escapes**

```metall
fun bar() &Int {
    mut local = 99
    let g = fun[&local]() &Int { local }
    g()
}
```

```error
test.met:3:17: reference escaping its allocation scope (via block result)
        mut local = 99
        let g = fun[&local]() &Int { local }
                    ^^^^^^
        g()
    trace:
      test.met:3:17: borrowed here
            let g = fun[&local]() &Int { local }
                        ^^^^^^
      test.met:3:13: captured by a closure here
            let g = fun[&local]() &Int { local }
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:5: stored into `g` here
            let g = fun[&local]() &Int { local }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:4:5: passed to a called fun value here
            g()
            ^
      test.met:4:5: returned by a called fun value here
            g()
            ^^^
      test.met:4:5: escapes here
            g()
            ^^^
```

**captured local escapes through closure call bound to a let**

Binding the call result to `r` first does not shorten the capture's reach: `r`
holds a reference to `local`, and the block hands `r` back.

```metall
fun bar() &Int {
    mut local = 99
    let g = fun[&local]() &Int { local }
    let r = g()
    r
}
```

```error
test.met:3:17: reference escaping its allocation scope (via block result)
        mut local = 99
        let g = fun[&local]() &Int { local }
                    ^^^^^^
        let r = g()
    trace:
      test.met:3:17: borrowed here
            let g = fun[&local]() &Int { local }
                        ^^^^^^
      test.met:3:13: captured by a closure here
            let g = fun[&local]() &Int { local }
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:5: stored into `g` here
            let g = fun[&local]() &Int { local }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:4:13: passed to a called fun value here
            let r = g()
                    ^
      test.met:4:13: returned by a called fun value here
            let r = g()
                    ^^^
      test.met:4:5: stored into `r` here
            let r = g()
            ^^^^^^^^^^^
      test.met:5:5: escapes here
            r
            ^
```

**captured local escapes through a higher-order function**

```metall
{
    fun apply(f fun() &Int) &Int { f() }
    fun foo() &Int {
        mut local = 99
        apply(fun[&local]() &Int { local })
    }
}
```

```error
test.met:5:19: reference escaping its allocation scope (via block result)
            mut local = 99
            apply(fun[&local]() &Int { local })
                      ^^^^^^
        }
```

**captured-by-value ref returned through closure call escapes**

```metall
fun bar() &Int {
    mut local = 99
    let r = &local
    let g = fun[r]() &Int { r }
    g()
}
```

```error
test.met:3:13: reference escaping its allocation scope (via block result)
        mut local = 99
        let r = &local
                ^^^^^^
        let g = fun[r]() &Int { r }
    trace:
      test.met:3:13: borrowed here
            let r = &local
                    ^^^^^^
      test.met:3:5: stored into `r` here
            let r = &local
            ^^^^^^^^^^^^^^
      test.met:4:13: captured by a closure here
            let g = fun[r]() &Int { r }
                    ^^^^^^^^^^^^^^^^^^^
      test.met:4:5: stored into `g` here
            let g = fun[r]() &Int { r }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:5: passed to a called fun value here
            g()
            ^
      test.met:5:5: returned by a called fun value here
            g()
            ^^^
      test.met:5:5: escapes here
            g()
            ^^^
```

**a closure may hand back a reference it captured**

`g` hands back `outer`, which points at storage of `bar`'s caller. So the
result of `g()` may leave `bar`, although the captures of `g` live on `bar`'s
frame. No closure hands out a reference to its captures themselves.

```metall
fun bar(outer &Int) &Int {
    let g = fun[outer]() &Int { outer }
    g()
}
```

```error
```

**closure read out of a struct field keeps its captures**

A closure read back out of `h.f` is the same closure value, so calling it hands
back the capture of `local` just as calling the literal would.

```metall
fun bar() &Int {
    struct Holder { f fun() &Int }
    mut local = 99
    let h = Holder(fun[&local]() &Int { local })
    let fn = h.f
    fn()
}
```

```error
test.met:4:24: reference escaping its allocation scope (via block result)
        mut local = 99
        let h = Holder(fun[&local]() &Int { local })
                           ^^^^^^
        let fn = h.f
    trace:
      test.met:4:24: borrowed here
            let h = Holder(fun[&local]() &Int { local })
                               ^^^^^^
      test.met:4:20: captured by a closure here
            let h = Holder(fun[&local]() &Int { local })
                           ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:4:5: stored into `h` here
            let h = Holder(fun[&local]() &Int { local })
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:5: stored into `fn` here
            let fn = h.f
            ^^^^^^^^^^^^
      test.met:6:5: passed to a called fun value here
            fn()
            ^^
      test.met:6:5: returned by a called fun value here
            fn()
            ^^^^
      test.met:6:5: escapes here
            fn()
            ^^^^
```

**a closure that hands back one capture does not hand back the other**

The body hands back `p` and never `local`, so `g()` hands back what `p` points
at and nothing else.

```metall
fun bar(p &Int) &Int {
    mut local = 99
    let g = fun[&local, p]() &Int { p }
    g()
}
```

```error
```

**by-ref capture alongside a param capture returns the local and escapes**

The closure captures both `local` and the param `p`, and its body hands back
`local`, which dies with `bar`.

```metall
fun bar(p &Int) &Int {
    mut local = 99
    let g = fun[&local, p]() &Int { local }
    g()
}
```

```error
test.met:3:17: reference escaping its allocation scope (via block result)
        mut local = 99
        let g = fun[&local, p]() &Int { local }
                    ^^^^^^
        g()
    trace:
      test.met:3:17: borrowed here
            let g = fun[&local, p]() &Int { local }
                        ^^^^^^
      test.met:3:13: captured by a closure here
            let g = fun[&local, p]() &Int { local }
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:5: stored into `g` here
            let g = fun[&local, p]() &Int { local }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:4:5: passed to a called fun value here
            g()
            ^
      test.met:4:5: returned by a called fun value here
            g()
            ^^^
      test.met:4:5: escapes here
            g()
            ^^^
```

**a closure read back two struct levels deep keeps its capture**

The closure capturing `&local` is stored in `Outer.inner.f`. Reading it back
through `o.inner.f` gives the same closure value, so calling it hands back
`local` and the result dangles.

```metall
fun bar() &Int {
    struct Inner { f fun() &Int }
    struct Outer { inner Inner }
    mut local = 99
    let o = Outer(Inner(fun[&local]() &Int { local }))
    o.inner.f()
}
```

```error
test.met:5:29: reference escaping its allocation scope (via block result)
        mut local = 99
        let o = Outer(Inner(fun[&local]() &Int { local }))
                                ^^^^^^
        o.inner.f()
    trace:
      test.met:5:29: borrowed here
            let o = Outer(Inner(fun[&local]() &Int { local }))
                                    ^^^^^^
      test.met:5:25: captured by a closure here
            let o = Outer(Inner(fun[&local]() &Int { local }))
                                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:5: stored into `o` here
            let o = Outer(Inner(fun[&local]() &Int { local }))
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:5: passed to a called fun value here
            o.inner.f()
            ^^^^^^^^^
      test.met:6:5: returned by a called fun value here
            o.inner.f()
            ^^^^^^^^^^^
      test.met:6:5: escapes here
            o.inner.f()
            ^^^^^^^^^^^
```

**a closure that a fun value put into its result keeps its captures**

`wrap` puts `c` into the `H` it returns, so `h.f()` hands back `&x`.

```metall
{
    struct H { f fun() &Int }
    fun leak(mk fun(fun() &Int) H) &Int {
        mut x = 1
        let c = fun[&x]() &Int { x }
        let h = mk(c)
        h.f()
    }
    fun wrap(c fun() &Int) H { H(c) }
    fun main_() void {
        let r = leak(wrap)
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:5:21: reference escaping its allocation scope (via block result)
            mut x = 1
            let c = fun[&x]() &Int { x }
                        ^^
            let h = mk(c)
    test.met:11:17: `test.__stmt.wrap` is handed to `test.__stmt.leak` here
                let r = leak(wrap)
                        ^^^^^^^^^^
    trace:
      test.met:5:21: borrowed here
                let c = fun[&x]() &Int { x }
                            ^^
      test.met:5:17: captured by a closure here
                let c = fun[&x]() &Int { x }
                        ^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: stored into `c` here
                let c = fun[&x]() &Int { x }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:20: passed to `test.__stmt.wrap` here
                let h = mk(c)
                           ^
      ... 2 more steps
      test.met:7:9: passed to a called fun value here
                h.f()
                ^^^
      test.met:7:9: returned by a called fun value here
                h.f()
                ^^^^^
      test.met:7:9: escapes here
                h.f()
                ^^^^^
```

**a capture survives reading the closure's holder through a reference**

`boxit` puts `c` into an `H` in `@a` and hands back a reference to it. A
closure keeps its capture however the value holding it is reached, including
through a reference to that holder.

```metall
{
    struct H { f fun() &Int }
    fun leak(mk fun(fun() &Int, Arena) &H) &Int {
        let @a = Arena()
        mut x = 1
        let c = fun[&x]() &Int { x }
        let h = mk(c, @a)
        h.f()
    }
    fun boxit(c fun() &Int, @a Arena) &H {
        @a.new(H(c))
    }
    fun main_() void {
        let r = leak(boxit)
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:6:21: reference escaping its allocation scope (via block result)
            mut x = 1
            let c = fun[&x]() &Int { x }
                        ^^
            let h = mk(c, @a)
    test.met:14:17: `test.__stmt.boxit` is handed to `test.__stmt.leak` here
                let r = leak(boxit)
                        ^^^^^^^^^^^
    trace:
      test.met:6:21: borrowed here
                let c = fun[&x]() &Int { x }
                            ^^
      test.met:6:17: captured by a closure here
                let c = fun[&x]() &Int { x }
                        ^^^^^^^^^^^^^^^^^^^^
      test.met:6:9: stored into `c` here
                let c = fun[&x]() &Int { x }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:20: passed to `test.__stmt.boxit` here
                let h = mk(c, @a)
                           ^
      ... 5 more steps
      test.met:8:9: passed to a called fun value here
                h.f()
                ^^^
      test.met:8:9: returned by a called fun value here
                h.f()
                ^^^^^
      test.met:8:9: escapes here
                h.f()
                ^^^^^
```

**a capturing closure put into an arena inside a struct keeps its captures**

```metall
{
    struct H { f fun() &Int }
    fun boxit(c fun() &Int, @a Arena) &H {
        @a.new.<H>(H(c))
    }
    fun leak(@a Arena) &Int {
        mut x = 1
        let c = fun[&x]() &Int { x }
        let h = boxit(c, @a)
        h.f()
    }
}
```

```error
test.met:9:17: the captures of a closure cannot outlive the frame they live on (via mutation of outer variable): box the closure with Arena.closure()
            let c = fun[&x]() &Int { x }
            let h = boxit(c, @a)
                    ^^^^^^^^^^^^
            h.f()
    trace:
      test.met:8:17: captured by a closure here
                let c = fun[&x]() &Int { x }
                        ^^^^^^^^^^^^^^^^^^^^
      test.met:8:9: stored into `c` here
                let c = fun[&x]() &Int { x }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:9:23: passed to `test.__stmt.boxit` here
                let h = boxit(c, @a)
                              ^
      test.met:4:9: stored into an arena allocation here
                @a.new.<H>(H(c))
                ^^^^^^^^^^^^^^^^
      test.met:9:17: escapes here
                let h = boxit(c, @a)
                        ^^^^^^^^^^^^

test.met:8:21: reference escaping its allocation scope (via mutation of outer variable)
            mut x = 1
            let c = fun[&x]() &Int { x }
                        ^^
            let h = boxit(c, @a)
    trace:
      test.met:8:21: borrowed here
                let c = fun[&x]() &Int { x }
                            ^^
      test.met:8:17: captured by a closure here
                let c = fun[&x]() &Int { x }
                        ^^^^^^^^^^^^^^^^^^^^
      test.met:8:9: stored into `c` here
                let c = fun[&x]() &Int { x }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:9:23: passed to `test.__stmt.boxit` here
                let h = boxit(c, @a)
                              ^
      test.met:4:9: stored into an arena allocation here
                @a.new.<H>(H(c))
                ^^^^^^^^^^^^^^^^
      test.met:9:17: escapes here
                let h = boxit(c, @a)
                        ^^^^^^^^^^^^
```

**a closure read back out of a holder that a fun value built in an arena keeps its captures**

`boxit` puts `c` into an `H` in `@a` and hands that back. `h.f` is then `c`,
which returns `&x`, and passing it on to `apply` changes nothing about that.

```metall
{
    struct H { f fun() &Int }
    fun apply(f fun() &Int) &Int { f() }
    fun leak(mk fun(fun() &Int, Arena) &H) &Int {
        let @a = Arena()
        mut x = 1
        let c = fun[&x]() &Int { x }
        let h = mk(c, @a)
        apply(h.f)
    }
    fun boxit(c fun() &Int, @a Arena) &H {
        @a.new(H(c))
    }
    fun main_() void {
        let r = leak(boxit)
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:7:21: reference escaping its allocation scope (via block result)
            mut x = 1
            let c = fun[&x]() &Int { x }
                        ^^
            let h = mk(c, @a)
    test.met:15:17: `test.__stmt.boxit` is handed to `test.__stmt.leak` here
                let r = leak(boxit)
                        ^^^^^^^^^^^
    trace:
      test.met:7:21: borrowed here
                let c = fun[&x]() &Int { x }
                            ^^
      test.met:7:17: captured by a closure here
                let c = fun[&x]() &Int { x }
                        ^^^^^^^^^^^^^^^^^^^^
      test.met:7:9: stored into `c` here
                let c = fun[&x]() &Int { x }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:8:20: passed to `test.__stmt.boxit` here
                let h = mk(c, @a)
                           ^
      ... 5 more steps
      test.met:9:15: passed to `test.__stmt.apply` here
                apply(h.f)
                      ^^^
      test.met:9:9: returned from `test.__stmt.apply` here
                apply(h.f)
                ^^^^^^^^^^
      test.met:9:9: escapes here
                apply(h.f)
                ^^^^^^^^^^
```

**a fun value that builds its holder from another function does not hand the closure back**

`fresh` gets `c` and does not keep it. The `H` it hands back holds `zero`, so
`h.f()` hands back a reference to `g0` and not `&x`.

```metall module
struct H { f fun() &Int }

let g0 = 0

fun zero() &Int { &g0 }

fun fresh(c fun() &Int, @a Arena) &H {
    @a.new(H(zero))
}

fun no_leak(mk fun(fun() &Int, Arena) &H, @a Arena) &Int {
    mut x = 1
    let c = fun[&x]() &Int { x }
    let h = mk(c, @a)
    h.f()
}

fun main() void {
    let @a = Arena()
    let r = no_leak(fresh, @a)
    DebugIntern.print_int(r.*)
}
```

```error
```

**a closure keeps its captures inside a struct parameter**

`call` gets the struct by value and calls the closure in it. The struct also
holds `p`, which changes nothing: the closure still returns `&x`.

```metall
{
    struct Both {
        f fun() &Int
        p &Int
    }
    fun call(b Both) &Int { b.f() }
    fun leak(p &Int) &Int {
        mut x = 1
        let c = fun[&x]() &Int { x }
        call(Both(c, p))
    }
}
```

```error
test.met:9:21: reference escaping its allocation scope (via block result)
            mut x = 1
            let c = fun[&x]() &Int { x }
                        ^^
            call(Both(c, p))
    trace:
      test.met:9:21: borrowed here
                let c = fun[&x]() &Int { x }
                            ^^
      test.met:9:17: captured by a closure here
                let c = fun[&x]() &Int { x }
                        ^^^^^^^^^^^^^^^^^^^^
      test.met:9:9: stored into `c` here
                let c = fun[&x]() &Int { x }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:10:14: passed to `test.__stmt.call` here
                call(Both(c, p))
                     ^^^^^^^^^^
      test.met:10:9: returned from `test.__stmt.call` here
                call(Both(c, p))
                ^^^^^^^^^^^^^^^^
      test.met:10:9: escapes here
                call(Both(c, p))
                ^^^^^^^^^^^^^^^^
```

**a closure keeps its captures inside a struct passed by reference**

```metall
{
    struct H { f fun() &Int }
    fun call(h &H) &Int { h.f() }
    fun leak() &Int {
        mut x = 1
        let c = fun[&x]() &Int { x }
        let h = H(c)
        call(&h)
    }
}
```

```error
test.met:6:21: reference escaping its allocation scope (via block result)
            mut x = 1
            let c = fun[&x]() &Int { x }
                        ^^
            let h = H(c)
    trace:
      test.met:6:21: borrowed here
                let c = fun[&x]() &Int { x }
                            ^^
      test.met:6:17: captured by a closure here
                let c = fun[&x]() &Int { x }
                        ^^^^^^^^^^^^^^^^^^^^
      test.met:6:9: stored into `c` here
                let c = fun[&x]() &Int { x }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:9: stored into `h` here
                let h = H(c)
                ^^^^^^^^^^^^
      test.met:8:14: passed to `test.__stmt.call` here
                call(&h)
                     ^^
      test.met:8:9: returned from `test.__stmt.call` here
                call(&h)
                ^^^^^^^^
      test.met:8:9: escapes here
                call(&h)
                ^^^^^^^^
```

**a closure keeps its captures inside a slice**

```metall
{
    fun call(fs []fun() &Int) &Int { fs[0]() }
    fun leak() &Int {
        mut x = 1
        let c = fun[&x]() &Int { x }
        let fs = [c, c]
        call(fs[..])
    }
}
```

```error
test.met:5:21: reference escaping its allocation scope (via block result)
            mut x = 1
            let c = fun[&x]() &Int { x }
                        ^^
            let fs = [c, c]
    trace:
      test.met:5:21: borrowed here
                let c = fun[&x]() &Int { x }
                            ^^
      test.met:5:17: captured by a closure here
                let c = fun[&x]() &Int { x }
                        ^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: stored into `c` here
                let c = fun[&x]() &Int { x }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:9: stored into `fs` here
                let fs = [c, c]
                ^^^^^^^^^^^^^^^
      test.met:7:14: passed to `test.__stmt.call` here
                call(fs[..])
                     ^^^^^^
      test.met:7:9: returned from `test.__stmt.call` here
                call(fs[..])
                ^^^^^^^^^^^^
      test.met:7:9: escapes here
                call(fs[..])
                ^^^^^^^^^^^^
```

**a closure that hands back one capture through a higher-order call does not hand back the other**

The closure hands back `p`. It also holds `&scratch`, which it only reads, so
`apply` hands back nothing of `scratch`.

```metall
{
    fun apply(f fun() &Int) &Int { f() }
    fun foo(p &Int) &Int {
        mut scratch = 99
        apply(fun[&scratch, p]() &Int {
            let _ = scratch.*
            p
        })
    }
}
```

```error
```

**a closure that a fun value boxed in an arena holds what the fun value was given**

`boxed` boxes a closure that captured `p` in `@a`, so `c()` hands back what `p`
points at, and `leak` passes `&x`.

```metall
{
    fun f(p &Int, mk fun(&Int, Arena) fun() &Int, @a Arena) &Int {
        let c = mk(p, @a)
        c()
    }
    fun leak(mk fun(&Int, Arena) fun() &Int) &Int {
        let @a = Arena()
        mut x = 1
        f(&x, mk, @a)
    }
    fun boxed(p &Int, @a Arena) fun() &Int {
        @a.closure(fun[p]() &Int { p })
    }
    fun main_() void {
        let r = leak(boxed)
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:9:11: reference escaping its allocation scope (via block result)
            mut x = 1
            f(&x, mk, @a)
              ^^
        }
    test.met:15:17: `test.__stmt.boxed` is handed to `test.__stmt.leak` here
                let r = leak(boxed)
                        ^^^^^^^^^^^
```

**the same call is fine with a fun value that hands back a function which does not hold the argument**

`ignore` hands back `zero`, which knows nothing of `p`. So `c()` hands back a
reference to `g0`.

```metall module
let g0 = 0

fun f(p &Int, mk fun(&Int, Arena) fun() &Int, @a Arena) &Int {
    let c = mk(p, @a)
    c()
}

fun no_leak(mk fun(&Int, Arena) fun() &Int) &Int {
    let @a = Arena()
    mut x = 1
    f(&x, mk, @a)
}

fun zero() &Int { &g0 }

fun ignore(p &Int, @a Arena) fun() &Int { zero }

fun main() void {
    let r = no_leak(ignore)
    DebugIntern.print_int(r.*)
}
```

```error
```

**a `[]mut` argument written by a called fun value escapes**

`store` deposits `src` into `dst`, and `dst` is `holder`, which outlives the
block `z` lives in. A call through a fun value does not look at the body, so
what says the write can happen is the parameter type: a `[]mut &Int` is
somewhere a body may put an `&Int`.

```metall module
fun leak() Int {
    mut a = 1
    mut holder = [&a]
    let store = fun(dst []mut &Int, src &Int) void { dst[0] = src }
    {
        mut z = 99
        store(holder[..], &z)
    }
    holder[0].*
}
fun main() void { DebugIntern.print_int(leak()) }
```

```error
test.met:7:27: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            store(holder[..], &z)
                              ^^
        }
    trace:
      test.met:7:27: borrowed here
                store(holder[..], &z)
                                  ^^
      test.met:7:27: passed to a called fun value here
                store(holder[..], &z)
                                  ^^
      test.met:4:54: stored into `dst` here
            let store = fun(dst []mut &Int, src &Int) void { dst[0] = src }
                                                             ^^^^^^^^^^^^
      test.met:7:9: escapes here
                store(holder[..], &z)
                ^^^^^^^^^^^^^^^^^^^^^
```

**a `[]mut` argument written by a fun value that came from a capture escapes**

`outer` captures `store` and forwards to it. Calling `outer` is a call through
a fun value too, so again its `[]mut &Int` parameter is what says the `&z` may
land in `holder`.

```metall module
fun leak() Int {
    mut a = 1
    mut holder = [&a]
    let store = fun(dst []mut &Int, src &Int) void { dst[0] = src }
    let outer = fun[store](h []mut &Int, s &Int) void { store(h, s) }
    {
        mut z = 99
        outer(holder[..], &z)
    }
    holder[0].*
}
fun main() void { DebugIntern.print_int(leak()) }
```

```error
test.met:8:27: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            outer(holder[..], &z)
                              ^^
        }
    trace:
      test.met:8:27: borrowed here
                outer(holder[..], &z)
                                  ^^
      test.met:8:27: passed to a called fun value here
                outer(holder[..], &z)
                                  ^^
      test.met:5:66: passed to a called fun value here
            let outer = fun[store](h []mut &Int, s &Int) void { store(h, s) }
                                                                         ^
      test.met:4:54: stored into `dst` here
            let store = fun(dst []mut &Int, src &Int) void { dst[0] = src }
                                                             ^^^^^^^^^^^^
      test.met:8:9: escapes here
                outer(holder[..], &z)
                ^^^^^^^^^^^^^^^^^^^^^
```

**a `[]mut` argument written by a fun value passed as a parameter escapes**

`f` is `store`, which writes `src` into `dst`. So `run(store, holder[..], &z)`
leaves `&z` in `holder`, and `holder` outlives `z`.

```metall module
fun run(f fun([]mut &Int, &Int) void, holder []mut &Int, src &Int) void {
    f(holder, src)
}
fun leak() Int {
    mut a = 1
    mut holder = [&a]
    let store = fun(dst []mut &Int, src &Int) void { dst[0] = src }
    {
        mut z = 99
        run(store, holder[..], &z)
    }
    holder[0].*
}
fun main() void { DebugIntern.print_int(leak()) }
```

```error
test.met:10:32: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            run(store, holder[..], &z)
                                   ^^
        }
    trace:
      test.met:10:32: borrowed here
                run(store, holder[..], &z)
                                       ^^
      test.met:10:32: passed to `main.run` here
                run(store, holder[..], &z)
                                       ^^
      test.met:2:15: passed to a called fun value here
            f(holder, src)
                      ^^^
      test.met:7:54: stored into `dst` here
            let store = fun(dst []mut &Int, src &Int) void { dst[0] = src }
                                                             ^^^^^^^^^^^^
      test.met:10:9: escapes here
                run(store, holder[..], &z)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a `[]mut` argument written by a fun value read out of a field escapes**

The same, with the fun reached through a struct field rather than a
parameter. What is behind it is a literal here, but nothing at the call
follows a field back to it.

```metall module
struct Box {
    f fun([]mut &Int, &Int) void
}
fun leak() Int {
    mut a = 1
    mut holder = [&a]
    let b = Box(fun(dst []mut &Int, src &Int) void { dst[0] = src })
    {
        mut z = 99
        b.f(holder[..], &z)
    }
    holder[0].*
}
fun main() void { DebugIntern.print_int(leak()) }
```

```error
test.met:10:25: reference escaping its allocation scope (via mutation of outer variable)
            mut z = 99
            b.f(holder[..], &z)
                            ^^
        }
    trace:
      test.met:10:25: borrowed here
                b.f(holder[..], &z)
                                ^^
      test.met:10:25: passed to a called fun value here
                b.f(holder[..], &z)
                                ^^
      test.met:7:54: stored into `dst` here
            let b = Box(fun(dst []mut &Int, src &Int) void { dst[0] = src })
                                                             ^^^^^^^^^^^^
      test.met:10:9: escapes here
                b.f(holder[..], &z)
                ^^^^^^^^^^^^^^^^^^^
```

**a called fun value writing elements that hold no borrow is not an escape**

`write` copies `Int`s out of `s` and into `dst`. Both are `[]mut`, so both are
written through, and neither can hold a borrow of `tmp`, so the slice `out`
carries away nothing that dies with `render`.

```metall module
fun render(out []mut Int) Int {
    let write = fun(dst []mut Int, s []Int) Int {
        mut n = 0
        for v in s {
            dst[n] = v
            n += 1
        }
        n
    }
    mut tmp = [1, 2, 3]
    write(out, tmp[..])
}
fun main() void {
    mut buf = [0, 0, 0]
    DebugIntern.print_int(render(buf[..]))
}
```

```error
```

**storing what a closure captured into an argument is an error at the call when the argument outlives the capture**

`sink_it(g, &mut sink)` is an error. `g` writes the captured `local` through
its `&mut` parameter, so `sink` points at `local` after the call, and `local`
dies before `sink` does.

```metall module
let g0 = 0
fun sink_it(g fun(&mut &Int) void, out &mut &Int) void { g(out) }
fun leak() Int {
    mut sink = &g0
    {
        mut local = 5
        let g = fun[&local](out &mut &Int) void { out.* = local }
        sink_it(g, &mut sink)
    }
    sink.*
}
fun main() void { DebugIntern.print_int(leak()) }
```

```error
test.met:7:21: reference escaping its allocation scope (via mutation of outer variable)
            mut local = 5
            let g = fun[&local](out &mut &Int) void { out.* = local }
                        ^^^^^^
            sink_it(g, &mut sink)
    trace:
      test.met:7:21: borrowed here
                let g = fun[&local](out &mut &Int) void { out.* = local }
                            ^^^^^^
      test.met:7:17: captured by a closure here
                let g = fun[&local](out &mut &Int) void { out.* = local }
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:9: stored into `g` here
                let g = fun[&local](out &mut &Int) void { out.* = local }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:8:17: passed to `main.sink_it` here
                sink_it(g, &mut sink)
                        ^
      test.met:2:58: passed to a called fun value here
        fun sink_it(g fun(&mut &Int) void, out &mut &Int) void { g(out) }
                                                                 ^
      test.met:7:51: stored into `out` here
                let g = fun[&local](out &mut &Int) void { out.* = local }
                                                          ^^^^^^^^^^^^^
      test.met:8:9: escapes here
                sink_it(g, &mut sink)
                ^^^^^^^^^^^^^^^^^^^^^
```

**the same holds when the closure hands its capture to a function that stores it**

`put` stores `r` into what `out` points at. The closure calls it with its
capture and its parameter, so `sink` points at `local` after `run`.

```metall
{
    fun put(out &mut &Int, r &Int) void {
        out.* = r
    }
    fun run(f fun(&mut &Int) void, out &mut &Int) void { f(out) }
    fun main_() void {
        mut a = 1
        mut sink = &a
        {
            mut local = 5
            mut r = &local
            run(fun[r](out &mut &Int) void { put(out, r) }, &mut sink)
        }
        DebugIntern.print_int(sink.*)
    }
}
```

```error
test.met:11:21: reference escaping its allocation scope (via mutation of outer variable)
                mut local = 5
                mut r = &local
                        ^^^^^^
                run(fun[r](out &mut &Int) void { put(out, r) }, &mut sink)
    trace:
      test.met:11:21: borrowed here
                    mut r = &local
                            ^^^^^^
      test.met:11:13: stored into `r` here
                    mut r = &local
                    ^^^^^^^^^^^^^^
      test.met:12:17: captured by a closure here
                    run(fun[r](out &mut &Int) void { put(out, r) }, &mut sink)
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:17: passed to `test.__stmt.run` here
                    run(fun[r](out &mut &Int) void { put(out, r) }, &mut sink)
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:58: passed to a called fun value here
            fun run(f fun(&mut &Int) void, out &mut &Int) void { f(out) }
                                                                 ^
      test.met:12:55: passed to `test.__stmt.put` here
                    run(fun[r](out &mut &Int) void { put(out, r) }, &mut sink)
                                                              ^
      test.met:3:9: stored into `out` here
                out.* = r
                ^^^^^^^^^
      test.met:12:13: escapes here
                    run(fun[r](out &mut &Int) void { put(out, r) }, &mut sink)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**the same holds when the closure stores what a captured fun value hands back**

`get()` hands back what `get` captured, and `get` is itself a capture of the
outer closure. So `out.* = get()` makes `sink` point at `local`.

```metall
{
    fun run(f fun(&mut &Int) void, out &mut &Int) void { f(out) }
    fun main_() void {
        mut a = 1
        mut sink = &a
        {
            mut local = 5
            mut r = &local
            mut get = fun[r]() &Int { r }
            run(fun[get](out &mut &Int) void { out.* = get() }, &mut sink)
        }
        DebugIntern.print_int(sink.*)
    }
}
```

```error
test.met:8:21: reference escaping its allocation scope (via mutation of outer variable)
                mut local = 5
                mut r = &local
                        ^^^^^^
                mut get = fun[r]() &Int { r }
    trace:
      test.met:8:21: borrowed here
                    mut r = &local
                            ^^^^^^
      test.met:8:13: stored into `r` here
                    mut r = &local
                    ^^^^^^^^^^^^^^
      test.met:9:23: captured by a closure here
                    mut get = fun[r]() &Int { r }
                              ^^^^^^^^^^^^^^^^^^^
      test.met:9:13: stored into `get` here
                    mut get = fun[r]() &Int { r }
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      ... 4 more steps
      test.met:10:56: returned by a called fun value here
                    run(fun[get](out &mut &Int) void { out.* = get() }, &mut sink)
                                                               ^^^^^
      test.met:10:48: stored into `out` here
                    run(fun[get](out &mut &Int) void { out.* = get() }, &mut sink)
                                                       ^^^^^^^^^^^^^
      test.met:10:13: escapes here
                    run(fun[get](out &mut &Int) void { out.* = get() }, &mut sink)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**the same holds when the closure hands its capture and its argument to a fun value it got as an argument**

`run` calls the closure with `store`, so `put(out, r)` is `store(out, r)`. Then
`sink` points at `local`, and `main_` reads it after `local` died.

```metall
{
    fun store(out &mut &Int, x &Int) void {
        out.* = x
    }
    fun run(f fun(fun(&mut &Int, &Int) void, &mut &Int) void, out &mut &Int) void { f(store, out) }
    fun main_() void {
        mut a = 1
        mut sink = &a
        {
            mut local = 5
            mut r = &local
            run(fun[r](put fun(&mut &Int, &Int) void, out &mut &Int) void { put(out, r) }, &mut sink)
        }
        DebugIntern.print_int(sink.*)
    }
}
```

```error
test.met:11:21: reference escaping its allocation scope (via mutation of outer variable)
                mut local = 5
                mut r = &local
                        ^^^^^^
                run(fun[r](put fun(&mut &Int, &Int) void, out &mut &Int) void { put(out, r) }, &mut sink)
    trace:
      test.met:11:21: borrowed here
                    mut r = &local
                            ^^^^^^
      test.met:11:13: stored into `r` here
                    mut r = &local
                    ^^^^^^^^^^^^^^
      test.met:12:17: captured by a closure here
                    run(fun[r](put fun(&mut &Int, &Int) void, out &mut &Int) void { put(out, r) }, &mut sink)
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:17: passed to `test.__stmt.run` here
                    run(fun[r](put fun(&mut &Int, &Int) void, out &mut &Int) void { put(out, r) }, &mut sink)
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:85: passed to a called fun value here
            fun run(f fun(fun(&mut &Int, &Int) void, &mut &Int) void, out &mut &Int) void { f(store, out) }
                                                                                            ^
      test.met:12:86: passed to `test.__stmt.store` here
                    run(fun[r](put fun(&mut &Int, &Int) void, out &mut &Int) void { put(out, r) }, &mut sink)
                                                                                             ^
      test.met:3:9: stored into `out` here
                out.* = x
                ^^^^^^^^^
      test.met:12:13: escapes here
                    run(fun[r](put fun(&mut &Int, &Int) void, out &mut &Int) void { put(out, r) }, &mut sink)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**the same holds when that fun value is captured**

This is the case above with `put` captured. `put` is `store`, so the call
`put(out, r)` stores `r` into what `out` points at.

```metall
{
    fun store(out &mut &Int, x &Int) void {
        out.* = x
    }
    fun run(f fun(&mut &Int) void, out &mut &Int) void { f(out) }
    fun main_() void {
        let a = 1
        mut sink = &a
        let put = store
        {
            mut local = 5
            let r = &local
            run(fun[put, r](out &mut &Int) void { put(out, r) }, &mut sink)
        }
        DebugIntern.print_int(sink.*)
    }
}
```

```error
test.met:12:21: reference escaping its allocation scope (via mutation of outer variable)
                mut local = 5
                let r = &local
                        ^^^^^^
                run(fun[put, r](out &mut &Int) void { put(out, r) }, &mut sink)
    trace:
      test.met:12:21: borrowed here
                    let r = &local
                            ^^^^^^
      test.met:12:13: stored into `r` here
                    let r = &local
                    ^^^^^^^^^^^^^^
      test.met:13:17: captured by a closure here
                    run(fun[put, r](out &mut &Int) void { put(out, r) }, &mut sink)
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:17: passed to `test.__stmt.run` here
                    run(fun[put, r](out &mut &Int) void { put(out, r) }, &mut sink)
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:58: passed to a called fun value here
            fun run(f fun(&mut &Int) void, out &mut &Int) void { f(out) }
                                                                 ^
      test.met:13:60: passed to `test.__stmt.store` here
                    run(fun[put, r](out &mut &Int) void { put(out, r) }, &mut sink)
                                                                   ^
      test.met:3:9: stored into `out` here
                out.* = x
                ^^^^^^^^^
      test.met:13:13: escapes here
                    run(fun[put, r](out &mut &Int) void { put(out, r) }, &mut sink)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**storing what a closure allocates in a captured arena into an argument is an error when the argument outlives the arena**

What `@short.new(5)` allocates lives as long as `@short`. The closure stores
it in `out`, so `sink` points into `@short` after the block.

```metall
{
    fun run(f fun(&mut &Int) void, out &mut &Int) void { f(out) }
    fun main_() void {
        let a = 1
        mut sink = &a
        {
            let @short = Arena()
            run(fun[@short](out &mut &Int) void { out.* = @short.new(5) }, &mut sink)
        }
        DebugIntern.print_int(sink.*)
    }
}
```

```error
test.met:8:13: reference escaping its allocation scope (via mutation of outer variable)
                let @short = Arena()
                run(fun[@short](out &mut &Int) void { out.* = @short.new(5) }, &mut sink)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
            }
    trace:
      test.met:7:26: arena created here
                    let @short = Arena()
                                 ^^^^^^^
      test.met:7:13: stored into `@short` here
                    let @short = Arena()
                    ^^^^^^^^^^^^^^^^^^^^
      test.met:8:17: captured by a closure here
                    run(fun[@short](out &mut &Int) void { out.* = @short.new(5) }, &mut sink)
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:8:17: passed to `test.__stmt.run` here
                    run(fun[@short](out &mut &Int) void { out.* = @short.new(5) }, &mut sink)
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:2:58: passed to a called fun value here
            fun run(f fun(&mut &Int) void, out &mut &Int) void { f(out) }
                                                                 ^
      test.met:8:51: stored into `out` here
                    run(fun[@short](out &mut &Int) void { out.* = @short.new(5) }, &mut sink)
                                                          ^^^^^^^^^^^^^^^^^^^^^
      test.met:8:13: escapes here
                    run(fun[@short](out &mut &Int) void { out.* = @short.new(5) }, &mut sink)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a closure may put what it captured into memory it allocates in an arena argument**

The closure allocates a `Holder` in its parameter `@a` and puts the captured
`r` into it. The arena and `local` both live in `main_`, so the `Holder` does
not outlive what it points at.

```metall
{
    struct Holder { x &Int }
    fun make(f fun(Arena) &mut Holder, @a Arena) &mut Holder { f(@a) }
    fun main_() void {
        let @a = Arena()
        let local = 5
        let r = &local
        let h = make(fun[r](@a Arena) &mut Holder { @a.new(Holder(r)) }, @a)
        DebugIntern.print_int(h.x.*)
    }
}
```

```error
```

**the same call is an error when the arena outlives what the closure captured**

`make(.., @a)` is an error. The `Holder` lives as long as `@a`, and `local`
dies with the inner block.

```metall
{
    struct Holder { x &Int }
    fun make(f fun(Arena) &mut Holder, @a Arena) &mut Holder { f(@a) }
    fun main_() void {
        let @a = Arena()
        {
            mut local = 5
            mut r = &local
            let h = make(fun[r](@a Arena) &mut Holder { @a.new(Holder(r)) }, @a)
            DebugIntern.print_int(h.x.*)
        }
    }
}
```

```error
test.met:8:21: reference escaping its allocation scope (via mutation of outer variable)
                mut local = 5
                mut r = &local
                        ^^^^^^
                let h = make(fun[r](@a Arena) &mut Holder { @a.new(Holder(r)) }, @a)
    trace:
      test.met:8:21: borrowed here
                    mut r = &local
                            ^^^^^^
      test.met:8:13: stored into `r` here
                    mut r = &local
                    ^^^^^^^^^^^^^^
      test.met:9:26: captured by a closure here
                    let h = make(fun[r](@a Arena) &mut Holder { @a.new(Holder(r)) }, @a)
                                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:9:26: passed to `test.__stmt.make` here
                    let h = make(fun[r](@a Arena) &mut Holder { @a.new(Holder(r)) }, @a)
                                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:3:64: passed to a called fun value here
            fun make(f fun(Arena) &mut Holder, @a Arena) &mut Holder { f(@a) }
                                                                       ^
      test.met:9:57: stored into an arena allocation here
                    let h = make(fun[r](@a Arena) &mut Holder { @a.new(Holder(r)) }, @a)
                                                                ^^^^^^^^^^^^^^^^^
      test.met:9:21: escapes here
                    let h = make(fun[r](@a Arena) &mut Holder { @a.new(Holder(r)) }, @a)
                            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a closure that hands back a value holding what it captured is allowed**

`make_request` compiles. The closure hands back a `Request` by value that
holds the captured `c`, and `make` puts it into the arena. `c` and the arena
both belong to the caller of `make_request`.

```metall
{
    struct Config { port Int }
    struct Request {
        cfg &Config
        id Int
    }
    fun make(f fun(Int) Request, @a Arena) &mut Request {
        let r = f(7)
        @a.new(r)
    }
    fun make_request(c &Config, @a Arena) &mut Request {
        make(fun[c](id Int) Request { Request(c, id) }, @a)
    }
}
```

```error
```

**a closure that hands its argument on to a fun value it captured is allowed**

The outer closure calls the captured `inner` with its own parameter. `inner`
stores a reference to `g0` into `out`, and `g0` outlives everything. Nothing
that the two closures captured ends up in `sink`.

```metall module
let g0 = 0
fun run(f fun(&mut &Int) void, out &mut &Int) void { f(out) }
fun main() void {
    let a = 1
    mut sink = &a
    let inner = fun(out &mut &Int) void { out.* = &g0 }
    run(fun[inner](out &mut &Int) void { inner(out) }, &mut sink)
    DebugIntern.print_int(sink.*)
}
```

```error
```

**storing a captured value into an argument is fine**

`n` is copied into `out`, so nothing the closure captured can be reached through
it.

```metall
{
    fun fill(f fun(&mut Int) void, out &mut Int) void { f(out) }
    fun main_() void {
        let n = 5
        mut total = 0
        fill(fun[n](out &mut Int) void { out.* = n }, &mut total)
    }
}
```

```error
```

**what a closure captured does not have to outlive the argument the closure is called with**

`write_word` compiles. `word` lives in `@short` and `sw` outlives it. The
closure copies the bytes of `word` into `sw`, which is no reference. So `sw`
holds nothing of `@short` after the call.

```metall
{
    fun fill(f fun(&mut StrWriter) void, sw &mut StrWriter) void { f(sw) }
    fun write_word(sw &mut StrWriter) void {
        let @short = Arena()
        let word = @short.slice(4, U8(65))
        fill(fun[word](sw &mut StrWriter) void {
            unsafe sw.write_utf8_unchecked(word)
        }, sw)
    }
}
```

```error
```

**the same holds for a result built from what the closure wrote**

`build` hands back a `Str` in `@a`. It points at nothing the closure captured,
so `word` may die before it.

```metall
{
    fun build(f fun(&mut StrWriter) void, @a Arena) Str {
        let sw = StrWriter.new(32, @a)
        f(sw)
        sw.as_str()
    }
    fun build_word(@a Arena) Str {
        let @short = Arena()
        let word = @short.slice(4, U8(65))
        build(fun[word](sw &mut StrWriter) void {
            unsafe sw.write_utf8_unchecked(word)
        }, @a)
    }
}
```

```error
```

**a slice handed back by a called fun value still covers the array it was cut from**

`id` gives back the slice it was passed, and a slice is a borrow of its backing.
`arr` dies with `leak`, so handing `out` back hands out a slice over dead
storage.

```metall
{
    fun leak() []Int {
        mut arr = [1, 2, 3]
        mut id = fun(s []Int) []Int { s }
        let out = id(arr[..])
        out
    }
}
```

```error
test.met:5:22: reference escaping its allocation scope (via block result)
            mut id = fun(s []Int) []Int { s }
            let out = id(arr[..])
                         ^^^^^^^
            out
    trace:
      test.met:5:22: passed to a called fun value here
                let out = id(arr[..])
                             ^^^^^^^
      test.met:5:19: returned by a called fun value here
                let out = id(arr[..])
                          ^^^^^^^^^^^
      test.met:5:9: stored into `out` here
                let out = id(arr[..])
                ^^^^^^^^^^^^^^^^^^^^^
      test.met:6:9: escapes here
                out
                ^^^
```

**an element read out of a called fun value's slice is a copy**

The same call, with `[0]` applied to the result. An `Int` copied out of the
slice carries nothing of `arr`, so `fine` hands back a value and not a borrow.

```metall
{
    fun fine() Int {
        let arr = [1, 2, 3]
        let id = fun(s []Int) []Int { s }
        id(arr[..])[0]
    }
}
```

```error
```

**a slice passed to a fun parameter comes back out of the call**

The closure hands back the slice it was passed. So the slice over `arr`
reaches the result of `apply`, and `leak` hands that result out.

```metall
{
    fun apply(f fun([]Int) []Int, s []Int) []Int { f(s) }
    fun leak() []Int {
        mut arr = [1, 2, 3]
        let out = apply(fun(x []Int) []Int { x }, arr[..])
        out
    }
}
```

```error
test.met:5:51: reference escaping its allocation scope (via block result)
            mut arr = [1, 2, 3]
            let out = apply(fun(x []Int) []Int { x }, arr[..])
                                                      ^^^^^^^
            out
    trace:
      test.met:5:51: passed to `test.__stmt.apply` here
                let out = apply(fun(x []Int) []Int { x }, arr[..])
                                                          ^^^^^^^
      test.met:5:19: returned from `test.__stmt.apply` here
                let out = apply(fun(x []Int) []Int { x }, arr[..])
                          ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: stored into `out` here
                let out = apply(fun(x []Int) []Int { x }, arr[..])
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:9: escapes here
                out
                ^^^
```

**a caller's own slice through the same fun parameter is valid**

`target` belongs to `fine`'s caller. Whatever `apply` hands back out of it
outlives the call, so `fine` may hand it on.

```metall
{
    fun apply(f fun([]Int) []Int, s []Int) []Int { f(s) }
    fun fine(target []Int) []Int {
        apply(fun(x []Int) []Int { x }, target)
    }
}
```

```error
```

**handing back a reference to a closure's own copy of a captured value is an error when the reference outlives the closure**

A capture by value is a copy that lives with the closure, so `&v.n` points into
the captures of `g`. Those die with `bad`, and `g()` is its result.

```metall
{
    struct V { n Int }
    fun bad() &Int {
        let v = V(5)
        let g = fun[v]() &Int { &v.n }
        g()
    }
}
```

```error
test.met:6:9: the captures of a closure cannot outlive the frame they live on (via block result): box the closure with Arena.closure()
            let g = fun[v]() &Int { &v.n }
            g()
            ^^^
        }
    trace:
      test.met:5:17: captured by a closure here
                let g = fun[v]() &Int { &v.n }
                        ^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: stored into `g` here
                let g = fun[v]() &Int { &v.n }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:9: passed to a called fun value here
                g()
                ^
      test.met:6:9: returned by a called fun value here
                g()
                ^^^
      test.met:6:9: escapes here
                g()
                ^^^
```

The self-hosted compiler knows the value of `v`. So the copy of the closure is a value without a name. It is in
the binary and never dies.

```error:self-host
```

**the same reference may be read while the closure lives**

The reference `g` hands back is read before `ok` returns, and `g` lives until
then.

```metall
{
    struct V { n Int }
    fun ok() Int {
        let v = V(5)
        let g = fun[v]() &Int { &v.n }
        g().*
    }
}
```

```error
```

**a boxed closure may hand back a reference to its own copy**

`@a.closure` puts the captures in the arena, so `&v.n` points into arena
memory. That lives as long as the closure `make` hands back.

```metall
{
    struct V { n Int }
    fun make(@a Arena) fun() &Int {
        let v = V(5)
        @a.closure(fun[v]() &Int { &v.n })
    }
}
```

```error
```

**a closure may store a reference to its own copy into an argument that does not outlive it**

`give` leaves `out` pointing into its captures. `out` and `give` both live in
`main_`.

```metall
{
    struct V { n Int }
    fun main_() void {
        let v = V(5)
        let w = V(6)
        mut out = &w.n
        let give = fun[v](dst &mut &Int) void { dst.* = &v.n }
        give(&mut out)
        DebugIntern.print_int(out.*)
    }
}
```

```error
```

**keeping a reference argument in what a closure captured is an error at the call that hands it a local**

`f(&tmp)` is an error. The closure stores `inner` into `stash`, and `with_temp`
hands it a reference to its own `tmp`, which is gone when `with_temp` returns.

```metall
{
    fun with_temp(f fun(&Int) void) void {
        mut tmp = 42
        f(&tmp)
    }
    fun main_() void {
        let fallback = 7
        mut stash = &fallback
        with_temp(fun[&mut stash](inner &Int) void { stash.* = inner })
    }
}
```

```error
test.met:4:11: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 42
            f(&tmp)
              ^^^^
        }
    test.met:9:9: a fun value is handed to `test.__stmt.with_temp` here
                with_temp(fun[&mut stash](inner &Int) void { stash.* = inner })
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:4:11: borrowed here
                f(&tmp)
                  ^^^^
      test.met:4:11: passed to a called fun value here
                f(&tmp)
                  ^^^^
      test.met:9:54: stored into `stash` here
                with_temp(fun[&mut stash](inner &Int) void { stash.* = inner })
                                                             ^^^^^^^^^^^^^^^
      test.met:4:9: escapes here
                f(&tmp)
                ^^^^^^^
```

**storing a value argument into a capture is fine**

A value is copied into the capture, so nothing of the caller's storage goes
anywhere and the closure may do as it likes with its own copy.

```metall
{
    fun bump(f fun(Int) void) void {
        f(7)
    }
    fun main_() void {
        mut slot = 0
        bump(fun[&mut slot](v Int) void { slot.* = v })
    }
}
```

```error
```

**a fun pointer keeps pointing at the captures it was made from**

`ffi.fun_ptr` copies nothing, so the pointer is exactly as good as the closure
it came from. `wrap` moves its own captures into the arena, but one of them is
`f`, whose captures are still wherever its maker put them, and that is one level
the move never reaches. Only the frame that made a closure can decide where its
captures live, which is what the second case does.

```metall module
use std.ffi

fun wrap(@a Arena, f fun() void) ffi.FunPtr {
    ffi.fun_ptr(@a.closure(fun[f]() void { f() }))
}

fun leaky(@a Arena, n Int) ffi.FunPtr {
    wrap(@a, fun[n]() void { DebugIntern.print_int(n) })
}

fun main() void {
    let @a = Arena()
    let p = leaky(@a, 7)
    unsafe p.call()
}
```

```error
test.met:8:5: the captures of a closure cannot outlive the frame they live on (via mutation of outer variable): box the closure with Arena.closure()
    fun leaky(@a Arena, n Int) ffi.FunPtr {
        wrap(@a, fun[n]() void { DebugIntern.print_int(n) })
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
    trace:
      test.met:8:14: captured by a closure here
            wrap(@a, fun[n]() void { DebugIntern.print_int(n) })
                     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:8:14: passed to `main.wrap` here
            wrap(@a, fun[n]() void { DebugIntern.print_int(n) })
                     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:4:28: captured by a closure here
            ffi.fun_ptr(@a.closure(fun[f]() void { f() }))
                                   ^^^^^^^^^^^^^^^^^^^^^
      test.met:4:28: stored into an arena allocation here
            ffi.fun_ptr(@a.closure(fun[f]() void { f() }))
                                   ^^^^^^^^^^^^^^^^^^^^^
      test.met:8:5: escapes here
            wrap(@a, fun[n]() void { DebugIntern.print_int(n) })
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**boxing the inner closure too makes the fun pointer outlive the frame**

```metall module
use std.ffi

fun wrap(@a Arena, f fun() void) ffi.FunPtr {
    ffi.fun_ptr(@a.closure(fun[f]() void { f() }))
}

fun fine(@a Arena, n Int) ffi.FunPtr {
    wrap(@a, @a.closure(fun[n]() void { DebugIntern.print_int(n) }))
}

fun main() void {
    let @a = Arena()
    let p = fine(@a, 7)
    unsafe p.call()
}
```

```error
```

**calling a closure through a capture is the same as calling it directly**

`run` reaches `use_it` through its own captures, so nothing at the call says
which closure it is. It does not have to: no closure keeps what it is given, so
a reference into the shorter-lived `@inner` may be handed over freely.

```metall
{
    fun outer_fn(@outer Arena) Int {
        let use_it = fun[@outer](r &Int) Int { r.* }
        let run = fun[use_it]() Int {
            let @inner = Arena()
            let tmp = @inner.new(7)
            use_it(tmp)
        }
        run()
    }
}
```

```error
```

**a borrow inside a by-value capture escapes, whichever field holds it**

`h` is copied into the closure, but `h.r` was borrowed from `local` and still
points there. Where `r` sits in `H` makes no difference.

```metall
{
    struct H {
        n Int
        r &Int
    }
    fun bar() &Int {
        mut local = 99
        let h = H(1, &local)
        let g = fun[h]() &Int {
            h.r
        }
        g()
    }
}
```

```error
test.met:8:22: reference escaping its allocation scope (via block result)
            mut local = 99
            let h = H(1, &local)
                         ^^^^^^
            let g = fun[h]() &Int {
    trace:
      test.met:8:22: borrowed here
                let h = H(1, &local)
                             ^^^^^^
      test.met:8:9: stored into `h` here
                let h = H(1, &local)
                ^^^^^^^^^^^^^^^^^^^^
      test.met:9:17: captured by a closure here
                let g = fun[h]() &Int {
                        ^
                    h.r
                }
                ^
      test.met:9:9: stored into `g` here
                let g = fun[h]() &Int {
                ^
                    h.r
                }
                ^
      test.met:12:9: passed to a called fun value here
                g()
                ^
      test.met:12:9: returned by a called fun value here
                g()
                ^^^
      test.met:12:9: escapes here
                g()
                ^^^
```

**a closure may store one capture into a field of another**

The closure captures `box` by `&mut` and `other` by `&`, then writes the
same-scope ref `other` into the field. Nothing dangles.

```metall
fun foo() void {
    struct Box { p &Int }
    mut x = 0
    mut other = 7
    mut box = Box(&x)
    let store = fun[&mut box, &other]() void {
        box.p = other
    }
    store()
}
```

```error
```

**a closure cannot store a reference to its own local into a captured struct**

The closure captures `box` by `&mut` and writes a reference to its own local
into `box.p`. `box` outlives the closure body, so `&local` escapes.

```metall
fun foo() void {
    struct Box { p &Int }
    mut x = 0
    mut box = Box(&x)
    let store = fun[&mut box]() void {
        mut local = 99
        box.p = &local
    }
    store()
}
```

```error
test.met:7:17: reference escaping its allocation scope (via mutation of outer variable)
            mut local = 99
            box.p = &local
                    ^^^^^^
        }
```

**a closure writing one capture into another is checked at the closure**

Nothing at `g()` says what the body does, so the write is checked where the
captures are known. `cell` may come to point at `local`, which dies with the
block.

```metall
{
    fun f(outer &Int) &Int {
        mut cell = outer
        {
            mut local = 2
            mut r = &local
            let g = fun[&mut cell, r]() void {
                cell.* = r
            }
            g()
        }
        cell
    }
}
```

```error
test.met:6:21: reference escaping its allocation scope (via mutation of outer variable)
                mut local = 2
                mut r = &local
                        ^^^^^^
                let g = fun[&mut cell, r]() void {
    trace:
      test.met:6:21: borrowed here
                    mut r = &local
                            ^^^^^^
      test.met:6:13: stored into `r` here
                    mut r = &local
                    ^^^^^^^^^^^^^^
      test.met:7:21: captured by a closure here
                    let g = fun[&mut cell, r]() void {
                            ^
                        cell.* = r
                    }
                    ^
      test.met:8:17: stored into `cell` here
                        cell.* = r
                        ^^^^^^^^^^
      test.met:7:21: escapes here
                    let g = fun[&mut cell, r]() void {
                            ^
                        cell.* = r
                    }
                    ^
```

**a closure may capture an arena and a local it fills from that arena**

`bag` lives on `fill`'s frame and `@a` outlives the call, so filling `bag` with
arena memory is fine. What would not be fine is the arena coming to point at
`bag`, and the two are told apart by what a body of this shape could store.

```metall
{
    struct Bag {
        items []Int
        count Int
    }
    fun fill(@a Arena) Bag {
        mut bag = Bag(@a.slice.<Int>(1, 0), 0)
        let g = fun[@a, &mut bag]() void {
            bag.items = @a.slice.<Int>(3, 7)
        }
        g()
        bag
    }
}
```

```error
```

**a closure may not fill a returned local from an arena that dies first**

The same shape with the arena local to `leak`. `bag` is handed back and would
carry slices of `@local`, which is gone by then.

```metall
{
    struct Bag {
        items []Int
        count Int
    }
    fun leak(@outer Arena) Bag {
        let @local = Arena()
        mut bag = Bag(@outer.slice.<Int>(1, 0), 0)
        let g = fun[@local, &mut bag]() void {
            bag.items = @local.slice.<Int>(3, 7)
        }
        g()
        bag
    }
}
```

```error
test.met:13:9: reference escaping its allocation scope (via block result)
            g()
            bag
            ^^^
        }
    trace:
      test.met:7:22: arena created here
                let @local = Arena()
                             ^^^^^^^
      test.met:7:9: stored into `@local` here
                let @local = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:9:17: captured by a closure here
                let g = fun[@local, &mut bag]() void {
                        ^
                    bag.items = @local.slice.<Int>(3, 7)
                }
                ^
      test.met:10:13: stored into `bag` here
                    bag.items = @local.slice.<Int>(3, 7)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:9: escapes here
                bag
                ^^^
```

**handing a closure with a captured local out of its block is an error, also when two closures hold each other**

`f2` captures `&x` and is the result of the block that declares `x`, which is
an error. `f1` holds `f2`, and `f2` holds `f1`. The case checks that the
capture `&x` is still reported when the closures hold each other in a circle.

`f2` starts as a closure without captures, so that `f1` can capture it before
`f2` is assigned the closure that captures `f1`.

```metall
{
    mut n = 1
    let out = {
        mut f2 fun() Int = fun() Int { 0 }
        let f1 = fun[f2]() Int { f2() }
        mut x = 7
        f2 = fun[f1, &x, n]() Int { n }
        f2
    }
    DebugIntern.print_int(out())
}
```

```error
test.met:7:22: reference escaping its allocation scope (via block result)
            mut x = 7
            f2 = fun[f1, &x, n]() Int { n }
                         ^^
            f2
    trace:
      test.met:7:22: borrowed here
                f2 = fun[f1, &x, n]() Int { n }
                             ^^
      test.met:7:14: captured by a closure here
                f2 = fun[f1, &x, n]() Int { n }
                     ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:9: stored into `f2` here
                f2 = fun[f1, &x, n]() Int { n }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:18: captured by a closure here
                let f1 = fun[f2]() Int { f2() }
                         ^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: stored into `f1` here
                let f1 = fun[f2]() Int { f2() }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:8:9: escapes here
                f2
                ^^
```

The self-hosted compiler shows the shortest way of `&x` to the end of the block. That way does not go through `f1`.

```error:self-host
test.met:7:22: reference escaping its allocation scope (via block result)
            mut x = 7
            f2 = fun[f1, &x, n]() Int { n }
                         ^^
            f2
    trace:
      test.met:7:22: borrowed here
                f2 = fun[f1, &x, n]() Int { n }
                             ^^
      test.met:7:14: captured by a closure here
                f2 = fun[f1, &x, n]() Int { n }
                     ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:9: stored into `f2` here
                f2 = fun[f1, &x, n]() Int { n }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:8:9: escapes here
                f2
                ^^
```

## A call through a fun value is a call to the function that is there

The compiler sees the whole program, so it knows every function that a fun
value may be. A call through the value is a call to each of them. Each one is
judged like a call by name: what the function stores is stored at the call, and
what it hands back is handed back. The fun type says nothing about lifetimes.

A function that calls a fun value it was handed is judged once for every set of
functions that a call hands it. A report from there starts with the call that
handed the function in.

**calling a closure that keeps its argument is fine when the argument lives long enough**

`keep` stores `s` into `last`. The call hands it `&long`, and `long` lives as
long as `last`.

```metall
{
    fun main_() void {
        let long = 1
        mut last = &long
        let keep = fun[&mut last](s &Int) void { last.* = s }
        keep(&long)
        DebugIntern.print_int(last.*)
    }
}
```

```error
```

**calling the same closure with a reference to a shorter-lived variable is an error**

`keep(&short)` is an error, and `keep(&long)` in the line before is not. The
closure is the same. What differs is the call: `last` outlives `short`. The
trace ends at the line in the closure that stores.

```metall
{
    fun main_() void {
        mut long = 1
        mut last = &long
        let keep = fun[&mut last](s &Int) void { last.* = s }
        keep(&long)
        {
            mut short = 2
            keep(&short)
        }
        DebugIntern.print_int(last.*)
    }
}
```

```error
test.met:9:18: reference escaping its allocation scope (via mutation of outer variable)
                mut short = 2
                keep(&short)
                     ^^^^^^
            }
    trace:
      test.met:9:18: borrowed here
                    keep(&short)
                         ^^^^^^
      test.met:9:18: passed to a called fun value here
                    keep(&short)
                         ^^^^^^
      test.met:5:50: stored into `last` here
                let keep = fun[&mut last](s &Int) void { last.* = s }
                                                         ^^^^^^^^^^
      test.met:9:13: escapes here
                    keep(&short)
                    ^^^^^^^^^^^^
```

**the same call is an error when the closure hands its argument to a function that stores it**

`set` stores `b` into what `a` points at. The closure calls it with `last` and
`s`, so the trace goes through the closure into `set`.

```metall
{
    fun set(a &mut &Int, b &Int) void {
        a.* = b
    }
    fun main_() void {
        mut long = 1
        mut last = &long
        let keep = fun[&mut last](s &Int) void { set(last, s) }
        {
            mut short = 2
            keep(&short)
        }
        DebugIntern.print_int(last.*)
    }
}
```

```error
test.met:11:18: reference escaping its allocation scope (via mutation of outer variable)
                mut short = 2
                keep(&short)
                     ^^^^^^
            }
    trace:
      test.met:11:18: borrowed here
                    keep(&short)
                         ^^^^^^
      test.met:11:18: passed to a called fun value here
                    keep(&short)
                         ^^^^^^
      test.met:8:60: passed to `test.__stmt.set` here
                let keep = fun[&mut last](s &Int) void { set(last, s) }
                                                                   ^
      test.met:3:9: stored into `a` here
                a.* = b
                ^^^^^^^
      test.met:11:13: escapes here
                    keep(&short)
                    ^^^^^^^^^^^^
```

**the same call is an error when the closure stores through a reference that a call handed back**

`pick(last)` is `last` again, so this stores `s` into `last` as well. The place
written to has no name of its own, so the report has no line in the closure to
show.

```metall
{
    fun pick(a &mut &Int) &mut &Int {
        a
    }
    fun main_() void {
        mut long = 1
        mut last = &long
        let keep = fun[&mut last](s &Int) void { pick(last).* = s }
        {
            mut short = 2
            keep(&short)
        }
        DebugIntern.print_int(last.*)
    }
}
```

```error
test.met:11:18: reference escaping its allocation scope (via mutation of outer variable)
                mut short = 2
                keep(&short)
                     ^^^^^^
            }
```

**a closure may keep its argument in an arena it captured**

`wrap` allocates a `Holder` in `@a` and puts `s` into it. The `Holder` lives as
long as `@a`, and so does `long`.

```metall
{
    struct Holder { r &Int }
    fun main_() void {
        let @a = Arena()
        let long = 1
        let wrap = fun[@a](s &Int) &Holder { @a.new(Holder(s)) }
        DebugIntern.print_int(wrap(&long).r.*)
    }
}
```

```error
```

**calling that closure with a reference to a variable that dies before the arena is an error**

The `Holder` that `wrap(&short)` allocates lives as long as `@a`. It holds
`&short`, and `short` dies with the inner block.

```metall
{
    struct Holder { r &Int }
    fun main_() void {
        let @a = Arena()
        let wrap = fun[@a](s &Int) &Holder { @a.new(Holder(s)) }
        {
            mut short = 1
            DebugIntern.print_int(wrap(&short).r.*)
        }
    }
}
```

```error
test.met:8:40: reference escaping its allocation scope (via mutation of outer variable)
                mut short = 1
                DebugIntern.print_int(wrap(&short).r.*)
                                           ^^^^^^
            }
    trace:
      test.met:8:40: borrowed here
                    DebugIntern.print_int(wrap(&short).r.*)
                                               ^^^^^^
      test.met:8:40: passed to a called fun value here
                    DebugIntern.print_int(wrap(&short).r.*)
                                               ^^^^^^
      test.met:5:46: stored into an arena allocation here
                let wrap = fun[@a](s &Int) &Holder { @a.new(Holder(s)) }
                                                     ^^^^^^^^^^^^^^^^^
      test.met:8:35: escapes here
                    DebugIntern.print_int(wrap(&short).r.*)
                                          ^^^^^^^^^^^^
```

**a closure may put its argument into an arena that it is handed**

```metall
{
    struct Holder { r &Int }
    fun main_() void {
        let @a = Arena()
        let long = 1
        let wrap = fun(s &Int, @in Arena) &Holder { @in.new(Holder(s)) }
        DebugIntern.print_int(wrap(&long, @a).r.*)
    }
}
```

```error
```

**a closure may keep a copy of what its argument points at**

`first` copies one byte out of `s` into `@long`. Nothing of `s` itself stays
there, so the argument may live in `@short`, which dies first.

```metall
{
    fun main_() void {
        let @long = Arena()
        let first = fun[@long](s []U8) []U8 { @long.slice(1, s[0]) }
        {
            let @short = Arena()
            let one = first(@short.slice(2, U8(65)))
            DebugIntern.print_int(one.len)
        }
    }
}
```

```error
```

**a closure writing a parameter through a `&mut` capture leaves the variable usable**

`g` stores `p` into `sink`. `p` points at what the caller of `f` holds, so
`sink` can still be handed back.

```metall
{
    fun f(p &Int) &Int {
        mut sink = p
        let g = fun[&mut sink, p]() void {
            sink.* = p
        }
        g()
        sink
    }
}
```

```error
```

**a function may hand a reference to its own local to a closure that only reads it**

`with_temp` calls `f` with `&tmp`. The closure it is handed adds `tmp` to `sum`
and keeps no reference.

```metall
{
    fun with_temp(f fun(&Int) void) void {
        let tmp = 42
        f(&tmp)
    }
    fun main_() void {
        mut sum = 0
        with_temp(fun[&mut sum](r &Int) void { sum.* += r.* })
        DebugIntern.print_int(sum)
    }
}
```

```error
```

**handing the same function a closure that keeps its argument is an error**

Now the closure stores `r` into `last`, and `r` is `&tmp`. `last` outlives
`with_temp`. The error is reported at `f(&tmp)`. The report starts with the
call that handed the closure in, and the trace ends at the line in the closure
that stores.

```metall
{
    fun with_temp(f fun(&Int) void) void {
        mut tmp = 42
        f(&tmp)
    }
    fun main_() void {
        mut zero = 0
        mut last = &zero
        with_temp(fun[&mut last](r &Int) void { last.* = r })
        DebugIntern.print_int(last.*)
    }
}
```

```error
test.met:4:11: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 42
            f(&tmp)
              ^^^^
        }
    test.met:9:9: a fun value is handed to `test.__stmt.with_temp` here
                with_temp(fun[&mut last](r &Int) void { last.* = r })
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:4:11: borrowed here
                f(&tmp)
                  ^^^^
      test.met:4:11: passed to a called fun value here
                f(&tmp)
                  ^^^^
      test.met:9:49: stored into `last` here
                with_temp(fun[&mut last](r &Int) void { last.* = r })
                                                        ^^^^^^^^^^
      test.met:4:9: escapes here
                f(&tmp)
                ^^^^^^^
```

**a function that is handed no function is not judged for the call through its parameter**

Nothing calls `with_temp`, so no function arrives at `f(&tmp)`. A function that
does harm there is an error at the call that hands it in.

```metall
{
    fun with_temp(f fun(&Int) void) void {
        let tmp = 42
        f(&tmp)
    }
}
```

```error
```

**a function that is passed on through another function is reported with both calls**

`main_` hands `keep` to `pass_on`, and `pass_on` hands it to `with_temp`. The
report names both calls before the trace.

```metall
{
    fun with_temp(f fun(&mut &Int, &Int) void, dst &mut &Int) void {
        mut tmp = 42
        f(dst, &tmp)
    }
    fun keep(dst &mut &Int, r &Int) void {
        dst.* = r
    }
    fun pass_on(f fun(&mut &Int, &Int) void, dst &mut &Int) void {
        with_temp(f, dst)
    }
    fun main_() void {
        mut zero = 0
        mut last = &zero
        pass_on(keep, &mut last)
        DebugIntern.print_int(last.*)
    }
}
```

```error
test.met:4:16: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 42
            f(dst, &tmp)
                   ^^^^
        }
    test.met:15:9: `test.__stmt.keep` is handed to `test.__stmt.pass_on` here
                pass_on(keep, &mut last)
                ^^^^^^^^^^^^^^^^^^^^^^^^
    test.met:10:9: `test.__stmt.keep` is handed to `test.__stmt.with_temp` here
                with_temp(f, dst)
                ^^^^^^^^^^^^^^^^^
    trace:
      test.met:4:16: borrowed here
                f(dst, &tmp)
                       ^^^^
      test.met:4:16: passed to `test.__stmt.keep` here
                f(dst, &tmp)
                       ^^^^
      test.met:7:9: stored into `dst` here
                dst.* = r
                ^^^^^^^^^
      test.met:4:9: escapes here
                f(dst, &tmp)
                ^^^^^^^^^^^^
```

**a fun value that may be one of two functions is a call to both**

`f` is `look` or `keep`. `look` does no harm. `keep` stores `&tmp` into `last`,
so the call in `with_temp` is an error.

```metall
{
    fun with_temp(f fun(&mut &Int, &Int) void, dst &mut &Int) void {
        mut tmp = 42
        f(dst, &tmp)
    }
    fun look(dst &mut &Int, r &Int) void {
        DebugIntern.print_int(r.*)
    }
    fun keep(dst &mut &Int, r &Int) void {
        dst.* = r
    }
    fun main_(flag Bool) void {
        mut zero = 0
        mut last = &zero
        let f = if flag { look } else { keep }
        with_temp(f, &mut last)
        DebugIntern.print_int(last.*)
    }
}
```

```error
test.met:4:16: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 42
            f(dst, &tmp)
                   ^^^^
        }
    test.met:16:9: `test.__stmt.keep` and `test.__stmt.look` are handed to `test.__stmt.with_temp` here
                with_temp(f, &mut last)
                ^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:4:16: borrowed here
                f(dst, &tmp)
                       ^^^^
      test.met:4:16: passed to `test.__stmt.keep` here
                f(dst, &tmp)
                       ^^^^
      test.met:10:9: stored into `dst` here
                dst.* = r
                ^^^^^^^^^
      test.met:4:9: escapes here
                f(dst, &tmp)
                ^^^^^^^^^^^^
```

**a closure that calls a fun value it captured is judged with that fun value**

`run` captured `keep` and calls it with `&tmp`. `keep` stores that into `last`,
which outlives the body of `run`.

```metall
{
    fun main_() void {
        mut zero = 0
        mut last = &zero
        let keep = fun[&mut last](r &Int) void { last.* = r }
        let run = fun[keep]() void {
            mut tmp = 1
            keep(&tmp)
        }
        run()
        DebugIntern.print_int(last.*)
    }
}
```

```error
test.met:8:18: reference escaping its allocation scope (via mutation of outer variable)
                mut tmp = 1
                keep(&tmp)
                     ^^^^
            }
    test.met:6:19: a closure captures a fun value here
                let run = fun[keep]() void {
                          ^
                    mut tmp = 1
                    keep(&tmp)
                }
                ^
    trace:
      test.met:8:18: borrowed here
                    keep(&tmp)
                         ^^^^
      test.met:8:18: passed to a called fun value here
                    keep(&tmp)
                         ^^^^
      test.met:5:50: stored into `last` here
                let keep = fun[&mut last](r &Int) void { last.* = r }
                                                         ^^^^^^^^^^
      test.met:8:13: escapes here
                    keep(&tmp)
                    ^^^^^^^^^^
```

**a closure held in a struct is called like one passed bare**

`start` calls `job.run`, a closure that sits in a struct. `greet` builds that
struct around a closure that captured its own parameter, exactly as it could
pass the closure itself.

```metall
{
    struct Job { run fun(noescape &mut StrWriter) void }
    fun start(job Job) void {
        let @a = Arena()
        let sw = StrWriter.new(32, @a)
        job.run(sw)
    }
    fun greet(name []U8) void {
        start(Job(fun[name](sw &mut StrWriter) void {
            unsafe sw.write_utf8_unchecked(name)
        }))
    }
}
```

```error
```

**the same holds for a struct that holds more than the closure and is passed by reference**

```metall
{
    struct Job {
        label []U8
        run fun(noescape &mut StrWriter) void
    }
    fun start(job &Job) void {
        let @a = Arena()
        let sw = StrWriter.new(32, @a)
        job.run(sw)
    }
    fun greet(name []U8) void {
        let job = Job(name, fun[name](sw &mut StrWriter) void {
            unsafe sw.write_utf8_unchecked(name)
        })
        start(&job)
    }
}
```

```error
```

**calling a closure held in a struct with a reference to a local is an error when the closure keeps its argument**

The closure sits in a `Job`, and `start` is judged with it all the same.

```metall
{
    struct Job { run fun(&Int) void }
    fun start(job Job) void {
        mut tmp = 1
        job.run(&tmp)
    }
    fun main_() void {
        mut zero = 0
        mut last = &zero
        start(Job(fun[&mut last](r &Int) void { last.* = r }))
        DebugIntern.print_int(last.*)
    }
}
```

```error
test.met:5:17: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 1
            job.run(&tmp)
                    ^^^^
        }
    test.met:10:9: a fun value is handed to `test.__stmt.start` here
                start(Job(fun[&mut last](r &Int) void { last.* = r }))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:5:17: borrowed here
                job.run(&tmp)
                        ^^^^
      test.met:5:17: passed to a called fun value here
                job.run(&tmp)
                        ^^^^
      test.met:10:49: stored into `last` here
                start(Job(fun[&mut last](r &Int) void { last.* = r }))
                                                        ^^^^^^^^^^
      test.met:5:9: escapes here
                job.run(&tmp)
                ^^^^^^^^^^^^^
```

**comparing the elements of a slice through a fun value does not store them into each other**

`order` hands two elements of `s` to `less`. The closure that `sort` is handed
only compares them. So `sort` may be given a slice that was read through a
`noescape` result, also one over strings that came from outside the program.

```metall module
extern fun name() &Str

struct Names {
    items []mut Str
}

fun Names.view(n &mut Names) noescape []mut Str { n.items }

fun order(s []mut Str, less fun(Str, Str) Bool) void {
    if less(s[1], s[0]) {
        let first = s[0]
        s[0] = s[1]
        s[1] = first
    }
}

fun sort(s []mut Str, less fun(Str, Str) Bool) void {
    order(s, less)
}

fun main() void {
    let anna = unsafe name()
    let bo = unsafe name()
    mut backing = [anna.*, bo.*]
    mut names = Names(backing[..])
    sort(names.view(), fun(a Str, b Str) Bool { a == b })
}
```

```error
```

**functions that do not call each other do not affect each other**

`write_name` passes `with_writer` a closure that captured `name`, and
`with_writer` keeps nothing of it. `write_other` builds a closure of its own and
calls it right there. It has nothing to do with the other two, so `write_name`
compiles with it in the program exactly as it does without.

```metall
{
    fun with_writer(fill fun(noescape &mut StrWriter) void) void {
        let @a = Arena()
        let sw = StrWriter.new(32, @a)
        fill(sw)
    }
    fun write_name(name []U8) void {
        with_writer(fun[name](sw &mut StrWriter) void {
            unsafe sw.write_utf8_unchecked(name)
        })
    }
    fun write_other(other []U8) void {
        let fill = fun[other](sw noescape &mut StrWriter) void {
            unsafe sw.write_utf8_unchecked(other)
        }
        let @a = Arena()
        let sw = StrWriter.new(32, @a)
        fill(sw)
    }
}
```

```error
```

**the same holds for a function that takes its fun value second**

`write_into` is never called by the other two, and its `fill` is its second
parameter where `with_writer` has only one.

```metall
{
    fun with_writer(fill fun(noescape &mut StrWriter) void) void {
        let @a = Arena()
        let sw = StrWriter.new(32, @a)
        fill(sw)
    }
    fun write_name(name []U8) void {
        with_writer(fun[name](sw &mut StrWriter) void {
            unsafe sw.write_utf8_unchecked(name)
        })
    }
    fun write_into(sw &mut StrWriter, fill fun(noescape &mut StrWriter) void) void {
        fill(sw)
    }
}
```

```error
```

**returning a field is an error after a fun value pointed it at the field beside it**

`tie` points `n.next` at `n.v`. In `f` that is `node`, which dies with `f`, so
`node.next` cannot be returned.

```metall
{
    struct Node {
        next &Int
        v Int
    }
    fun f(link fun(&mut Node) void, p &Int) &Int {
        mut node = Node(p, 1)
        link(&mut node)
        node.next
    }
    fun main_() void {
        let one = 1
        let tie = fun(n &mut Node) void { n.next = &n.v }
        let r = f(tie, &one)
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:8:14: reference escaping its allocation scope (via block result)
            mut node = Node(p, 1)
            link(&mut node)
                 ^^^^^^^^^
            node.next
    test.met:14:17: a fun value is handed to `test.__stmt.f` here
                let r = f(tie, &one)
                        ^^^^^^^^^^^^
    trace:
      test.met:8:14: borrowed here
                link(&mut node)
                     ^^^^^^^^^
      test.met:8:14: passed to a called fun value here
                link(&mut node)
                     ^^^^^^^^^
      test.met:13:52: borrowed here
                let tie = fun(n &mut Node) void { n.next = &n.v }
                                                           ^^^^
      test.met:13:43: stored into `n` here
                let tie = fun(n &mut Node) void { n.next = &n.v }
                                                  ^^^^^^^^^^^^^
      test.met:9:9: escapes here
                node.next
                ^^^^^^^^^
```

**returning a slice field is an error after a fun value cut it out of the array field beside it**

`cut` leaves `b.view` pointing into `b.data`. In `f` that is `buf`, which dies
with `f`.

```metall
{
    struct Buf {
        data [4]Int
        view []Int
    }
    fun f(fill fun(&mut Buf) void, s []Int) []Int {
        mut buf = Buf([1, 2, 3, 4], s)
        fill(&mut buf)
        buf.view
    }
    fun main_() void {
        let nums = [1, 2]
        let cut = fun(b &mut Buf) void { b.view = b.data[..] }
        let view = f(cut, nums[..])
        DebugIntern.print_int(view.len)
    }
}
```

```error
test.met:8:14: reference escaping its allocation scope (via block result)
            mut buf = Buf([1, 2, 3, 4], s)
            fill(&mut buf)
                 ^^^^^^^^
            buf.view
    test.met:14:20: a fun value is handed to `test.__stmt.f` here
                let view = f(cut, nums[..])
                           ^^^^^^^^^^^^^^^^
    trace:
      test.met:8:14: borrowed here
                fill(&mut buf)
                     ^^^^^^^^
      test.met:8:14: passed to a called fun value here
                fill(&mut buf)
                     ^^^^^^^^
      test.met:13:42: stored into `b` here
                let cut = fun(b &mut Buf) void { b.view = b.data[..] }
                                                 ^^^^^^^^^^^^^^^^^^^
      test.met:9:9: escapes here
                buf.view
                ^^^^^^^^
```

**returning what a fun value hands back is an error when the function hands back its argument and that is a local**

`first` hands back `a`, and `leak` calls it with `&x`.

```metall
{
    fun leak(f fun(&Int, &Int) &Int) &Int {
        mut x = 1
        f(&x, &x)
    }
    fun first(a &Int, b &Int) &Int {
        a
    }
    fun main_() void {
        let r = leak(first)
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:4:11: reference escaping its allocation scope (via block result)
            mut x = 1
            f(&x, &x)
              ^^
        }
    test.met:10:17: `test.__stmt.first` is handed to `test.__stmt.leak` here
                let r = leak(first)
                        ^^^^^^^^^^^
```

**a `noescape` on one parameter of the fun type does not hide the same variable passed again**

`second` keeps its promise for `a` and hands back `b`. Both arguments are `&x`.

```metall
{
    fun leak(f fun(noescape &Int, &Int) &Int) &Int {
        mut x = 1
        f(&x, &x)
    }
    fun second(a noescape &Int, b &Int) &Int {
        b
    }
    fun main_() void {
        let r = leak(second)
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:4:11: reference escaping its allocation scope (via block result)
            mut x = 1
            f(&x, &x)
              ^^
        }
    test.met:10:17: `test.__stmt.second` is handed to `test.__stmt.leak` here
                let r = leak(second)
                        ^^^^^^^^^^^^
```

The self-hosted compiler marks the second `&x`, because `second` hands back its second argument.

```error:self-host
test.met:4:15: reference escaping its allocation scope (via block result)
            mut x = 1
            f(&x, &x)
                  ^^
        }
    test.met:10:17: `test.__stmt.second` is handed to `test.__stmt.leak` here
                let r = leak(second)
                        ^^^^^^^^^^^^
```

**returning what a fun value allocated is an error when it was handed an arena that dies with the function**

The closure allocates the `Int` in the arena it is handed. That is `@a`, which
dies with `short_lived`.

```metall
{
    fun short_lived(mk fun(Arena) &Int) &Int {
        let @a = Arena()
        mk(@a)
    }
    fun main_() void {
        let r = short_lived(fun(@in Arena) &Int { @in.new(7) })
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:4:9: reference escaping its allocation scope (via block result)
            let @a = Arena()
            mk(@a)
            ^^^^^^
        }
    test.met:7:17: a fun value is handed to `test.__stmt.short_lived` here
                let r = short_lived(fun(@in Arena) &Int { @in.new(7) })
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:3:18: arena created here
                let @a = Arena()
                         ^^^^^^^
      test.met:3:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:4:12: passed to a called fun value here
                mk(@a)
                   ^^
      test.met:4:9: returned by a called fun value here
                mk(@a)
                ^^^^^^
      test.met:4:9: escapes here
                mk(@a)
                ^^^^^^
```

**a fun value that stores through one of two references behind a struct makes handing it a local an error**

`p.*.a` and `p.*.b` both lead to places that the caller of `leak` holds. `put`
stores `x` through the first one, and `leak` hands it `&local`.

```metall
{
    struct Other { n Int }
    struct Pair {
        a &mut &Int
        b &mut &Other
    }
    fun leak(f fun(&mut &Int, &mut &Other, &Int) void, p &mut &mut Pair) void {
        mut local = 7
        f(p.*.a, p.*.b, &local)
    }
    fun put(a &mut &Int, b &mut &Other, x &Int) void {
        a.* = x
    }
    fun main_() void {
        mut one = 1
        mut other = Other(2)
        mut r = &one
        mut o = &other
        mut pair = Pair(&mut r, &mut o)
        mut p = &mut pair
        leak(put, &mut p)
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:9:25: reference escaping its allocation scope (via mutation of outer variable)
            mut local = 7
            f(p.*.a, p.*.b, &local)
                            ^^^^^^
        }
    test.met:21:9: `test.__stmt.put` is handed to `test.__stmt.leak` here
                leak(put, &mut p)
                ^^^^^^^^^^^^^^^^^
    trace:
      test.met:9:25: borrowed here
                f(p.*.a, p.*.b, &local)
                                ^^^^^^
      test.met:9:25: passed to `test.__stmt.put` here
                f(p.*.a, p.*.b, &local)
                                ^^^^^^
      test.met:12:9: stored into `a` here
                a.* = x
                ^^^^^^^
      test.met:9:9: escapes here
                f(p.*.a, p.*.b, &local)
                ^^^^^^^^^^^^^^^^^^^^^^^
```

**the order of the two references does not matter**

```metall
{
    struct Other { n Int }
    struct Pair {
        a &mut &Int
        b &mut &Other
    }
    fun leak(f fun(&mut &Other, &mut &Int, &Int) void, p &mut &mut Pair) void {
        mut local = 7
        f(p.*.b, p.*.a, &local)
    }
    fun put(b &mut &Other, a &mut &Int, x &Int) void {
        a.* = x
    }
    fun main_() void {
        mut one = 1
        mut other = Other(2)
        mut r = &one
        mut o = &other
        mut pair = Pair(&mut r, &mut o)
        mut p = &mut pair
        leak(put, &mut p)
        DebugIntern.print_int(r.*)
    }
}
```

```error
test.met:9:25: reference escaping its allocation scope (via mutation of outer variable)
            mut local = 7
            f(p.*.b, p.*.a, &local)
                            ^^^^^^
        }
    test.met:21:9: `test.__stmt.put` is handed to `test.__stmt.leak` here
                leak(put, &mut p)
                ^^^^^^^^^^^^^^^^^
    trace:
      test.met:9:25: borrowed here
                f(p.*.b, p.*.a, &local)
                                ^^^^^^
      test.met:9:25: passed to `test.__stmt.put` here
                f(p.*.b, p.*.a, &local)
                                ^^^^^^
      test.met:12:9: stored into `a` here
                a.* = x
                ^^^^^^^
      test.met:9:9: escapes here
                f(p.*.b, p.*.a, &local)
                ^^^^^^^^^^^^^^^^^^^^^^^
```

**handing a closure of the frame to a fun value that stores it in a longer-lived struct is an error**

`store` puts `f` into `h.keep`. In `leak` that is `g`, which holds its copy of
`n` on the frame of `leak`, and `h` outlives that.

```metall
{
    struct Holder { keep fun(&Int) Int }
    fun leak(set fun(&mut Holder, fun(noescape &Int) Int) void, h &mut Holder) void {
        let n = 7
        let g = fun[n](x noescape &Int) Int { n + x.* }
        set(h, g)
    }
    fun store(h &mut Holder, f fun(noescape &Int) Int) void {
        h.keep = f
    }
    fun main_() void {
        mut h = Holder(fun(x &Int) Int { x.* })
        leak(store, &mut h)
    }
}
```

```error
test.met:6:9: the captures of a closure cannot outlive the frame they live on (via mutation of outer variable): box the closure with Arena.closure()
            let g = fun[n](x noescape &Int) Int { n + x.* }
            set(h, g)
            ^^^^^^^^^
        }
    test.met:13:9: `test.__stmt.store` and a fun value are handed to `test.__stmt.leak` here
                leak(store, &mut h)
                ^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:5:17: captured by a closure here
                let g = fun[n](x noescape &Int) Int { n + x.* }
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:9: stored into `g` here
                let g = fun[n](x noescape &Int) Int { n + x.* }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:6:16: passed to `test.__stmt.store` here
                set(h, g)
                       ^
      test.met:9:9: stored into `h` here
                h.keep = f
                ^^^^^^^^^^
      test.met:6:9: escapes here
                set(h, g)
                ^^^^^^^^^
```

The self-hosted compiler knows the value of `n`, so the closure captures nothing and `h` can keep it.

```error:self-host
```

**two fun values that hand back memory of a foreign function are judged like the two calls by name**

`first` and `second` are both `cell`, which hands back what the foreign
`shared` handed out. Nothing is known about that memory. So `other` is not
taken to be the union that `x` points into, just as with `cell()` written
twice.

```metall module
struct A { v Int }
struct B { v Int }
union U = A | B

extern fun shared() &mut U

fun cell() &mut U {
    unsafe shared()
}

fun main() void {
    let first = cell
    let second = cell
    let u = first()
    match u {
        case A &mut x: {
            let other = second()
            other.* = U(B(2))
            x.v = 3
        }
        case B &mut y: y.v = 4
    }
}
```

```error
```

`shared` can return the same union each time. So the self-hosted compiler refuses the write to `other`, as it does if
the program calls `cell` twice by its name.

```error:self-host
test.met:18:13: cannot reassign a union whose variant is borrowed by `x` in a by-reference match arm
                let other = second()
                other.* = U(B(2))
                ^^^^^^^^^^^^^^^^^
                x.v = 3
```

## What a fun value does with a `noescape` argument

A `noescape` parameter in a fun type is a promise of every function that
arrives there: nothing of the argument gets into the result or into another
argument. A closure written for such a type makes the promise too, and it is
held to it where it is written.

What a function does inside the argument is no escape. The call replays it
like any other store, for the function that is really called.

**a fun value may store another argument into its `noescape` argument**

The closure stores `x` into `h`. `noescape` keeps what `h` reaches from getting
out, and it says nothing about what gets in. `a`, `b` and `h` die together
here, so the store is fine.

```metall
{
    struct Holder { x &Int }
    fun apply(f fun(noescape &mut Holder, &Int) void, h &mut Holder, x &Int) void {
        f(h, x)
    }
    fun main_() void {
        let a = 1
        let b = 2
        mut h = Holder(&a)
        apply(fun(h &mut Holder, x &Int) void { h.x = x }, &mut h, &b)
        DebugIntern.print_int(h.x.*)
    }
}
```

```error
```

**calling a fun value is an error when its `noescape` argument outlives another argument that it stores there**

`apply(.., &mut h, &b)` is an error. The closure stores `x` into `h.x`, so
after `f(h, x)` that field points at `b`. `b` dies before `h` does, and `main_`
reads `h.x` afterwards. Without the report that read would see a dead `b`.

```metall
{
    struct Holder { x &Int }
    fun apply(f fun(noescape &mut Holder, &Int) void, h &mut Holder, x &Int) void {
        f(h, x)
    }
    fun main_() void {
        mut a = 1
        mut h = Holder(&a)
        {
            mut b = 2
            apply(fun(h &mut Holder, x &Int) void { h.x = x }, &mut h, &b)
        }
        DebugIntern.print_int(h.x.*)
    }
}
```

```error
test.met:11:72: reference escaping its allocation scope (via mutation of outer variable)
                mut b = 2
                apply(fun(h &mut Holder, x &Int) void { h.x = x }, &mut h, &b)
                                                                           ^^
            }
    trace:
      test.met:11:72: borrowed here
                    apply(fun(h &mut Holder, x &Int) void { h.x = x }, &mut h, &b)
                                                                               ^^
      test.met:11:72: passed to `test.__stmt.apply` here
                    apply(fun(h &mut Holder, x &Int) void { h.x = x }, &mut h, &b)
                                                                               ^^
      test.met:4:14: passed to a called fun value here
                f(h, x)
                     ^
      test.met:11:53: stored into `h` here
                    apply(fun(h &mut Holder, x &Int) void { h.x = x }, &mut h, &b)
                                                            ^^^^^^^
      test.met:11:13: escapes here
                    apply(fun(h &mut Holder, x &Int) void { h.x = x }, &mut h, &b)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**the same call is an error when the store lands two references behind the `noescape` argument**

`h.inner.x` points at `b` after the call. `inner` is reached through `h` and
outlives `b`, so the store is checked there as well and not only in the struct
`h` points at.

```metall
{
    struct Inner { x &Int }
    struct Holder { inner &mut Inner }
    fun apply(f fun(noescape &mut Holder, &Int) void, h &mut Holder, x &Int) void {
        f(h, x)
    }
    fun main_() void {
        mut a = 1
        mut inner = Inner(&a)
        mut h = Holder(&mut inner)
        {
            mut b = 2
            apply(fun(h &mut Holder, x &Int) void { h.inner.x = x }, &mut h, &b)
        }
        DebugIntern.print_int(inner.x.*)
    }
}
```

```error
test.met:13:78: reference escaping its allocation scope (via mutation of outer variable)
                mut b = 2
                apply(fun(h &mut Holder, x &Int) void { h.inner.x = x }, &mut h, &b)
                                                                                 ^^
            }
    trace:
      test.met:13:78: borrowed here
                    apply(fun(h &mut Holder, x &Int) void { h.inner.x = x }, &mut h, &b)
                                                                                     ^^
      test.met:13:78: passed to `test.__stmt.apply` here
                    apply(fun(h &mut Holder, x &Int) void { h.inner.x = x }, &mut h, &b)
                                                                                     ^^
      test.met:5:14: passed to a called fun value here
                f(h, x)
                     ^
      test.met:13:53: stored into `h` here
                    apply(fun(h &mut Holder, x &Int) void { h.inner.x = x }, &mut h, &b)
                                                            ^^^^^^^^^^^^^
      test.met:13:13: escapes here
                    apply(fun(h &mut Holder, x &Int) void { h.inner.x = x }, &mut h, &b)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**the same call is an error when the store lands in a slice behind the `noescape` argument**

`r.data[0]` points at `b` after the call, and the slice `kept` outlives `b`.

```metall
{
    struct Refs { data []mut &Int }
    fun apply(f fun(noescape &mut Refs, &Int) void, r &mut Refs, x &Int) void {
        f(r, x)
    }
    fun main_() void {
        mut a = 1
        mut kept = [&a, &a]
        mut r = Refs(kept[..])
        {
            mut b = 2
            apply(fun(r &mut Refs, x &Int) void { r.data[0] = x }, &mut r, &b)
        }
        DebugIntern.print_int(kept[0].*)
    }
}
```

```error
test.met:12:76: reference escaping its allocation scope (via mutation of outer variable)
                mut b = 2
                apply(fun(r &mut Refs, x &Int) void { r.data[0] = x }, &mut r, &b)
                                                                               ^^
            }
    trace:
      test.met:12:76: borrowed here
                    apply(fun(r &mut Refs, x &Int) void { r.data[0] = x }, &mut r, &b)
                                                                                   ^^
      test.met:12:76: passed to `test.__stmt.apply` here
                    apply(fun(r &mut Refs, x &Int) void { r.data[0] = x }, &mut r, &b)
                                                                                   ^^
      test.met:4:14: passed to a called fun value here
                f(r, x)
                     ^
      test.met:12:51: stored into `r` here
                    apply(fun(r &mut Refs, x &Int) void { r.data[0] = x }, &mut r, &b)
                                                          ^^^^^^^^^^^^^
      test.met:12:13: escapes here
                    apply(fun(r &mut Refs, x &Int) void { r.data[0] = x }, &mut r, &b)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a closure that keeps its `noescape` argument behind another argument is an error**

The closure is an error. It is written for a
`fun(noescape &mut Holder, &mut Keeper) void`, so it promises that nothing of
`h` gets out, and it stores `h` into `k.h`. Another argument may go into a
`noescape` one, and never the other way round.

The call is an error as well. `main_` hands in a `Holder` that dies before the
`Keeper` does.

```metall
{
    struct Holder { x &Int }
    struct Keeper { h &mut Holder }
    fun apply(f fun(noescape &mut Holder, &mut Keeper) void, h &mut Holder, k &mut Keeper) void {
        f(h, k)
    }
    fun main_() void {
        let a = 1
        mut first = Holder(&a)
        mut k = Keeper(&mut first)
        {
            mut h = Holder(&a)
            apply(fun(h &mut Holder, k &mut Keeper) void { k.h = h }, &mut h, &mut k)
        }
        DebugIntern.print_int(k.h.x.*)
    }
}
```

```error
test.met:13:71: reference escaping its allocation scope (via mutation of outer variable)
                mut h = Holder(&a)
                apply(fun(h &mut Holder, k &mut Keeper) void { k.h = h }, &mut h, &mut k)
                                                                          ^^^^^^
            }
    trace:
      test.met:13:71: borrowed here
                    apply(fun(h &mut Holder, k &mut Keeper) void { k.h = h }, &mut h, &mut k)
                                                                              ^^^^^^
      test.met:13:71: passed to `test.__stmt.apply` here
                    apply(fun(h &mut Holder, k &mut Keeper) void { k.h = h }, &mut h, &mut k)
                                                                              ^^^^^^
      test.met:5:11: passed to a called fun value here
                f(h, k)
                  ^
      test.met:13:60: stored into `k` here
                    apply(fun(h &mut Holder, k &mut Keeper) void { k.h = h }, &mut h, &mut k)
                                                                   ^^^^^^^
      test.met:13:13: escapes here
                    apply(fun(h &mut Holder, k &mut Keeper) void { k.h = h }, &mut h, &mut k)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^

test.met:13:23: noescape parameter "h" must not escape through other parameters
                mut h = Holder(&a)
                apply(fun(h &mut Holder, k &mut Keeper) void { k.h = h }, &mut h, &mut k)
                          ^^^^^^^^^^^^^
            }
```

**a closure may grow a `noescape` argument**

`w.d.bytes` gets a slice allocated in `w.@a`. `d` and `@a` are both handed to
`grow`, so neither is known to die before the other.

```metall
{
    struct Data { bytes []U8 }
    struct Writer {
        @a Arena
        d &mut Data
    }
    fun fill(f fun(noescape &mut Writer) void, w &mut Writer) void {
        f(w)
    }
    fun grow(d &mut Data, @a Arena) void {
        mut w = Writer(@a, d)
        fill(fun(w &mut Writer) void {
            w.d.bytes = w.@a.slice(4, U8(65))
        }, &mut w)
    }
}
```

```error
```

**growing a `noescape` argument is an error at the call when its arena dies before what is grown**

The closure is the one of the case before. Here `d` holds a slice from `w.@a`
after `fill`. That arena dies with `leak` and `d` does not.

```metall
{
    struct Data { bytes []U8 }
    struct Writer {
        @a Arena
        d &mut Data
    }
    fun fill(f fun(noescape &mut Writer) void, w &mut Writer) void {
        f(w)
    }
    fun leak(d &mut Data) void {
        let @a = Arena()
        mut w = Writer(@a, d)
        fill(fun(w &mut Writer) void {
            w.d.bytes = w.@a.slice(4, U8(65))
        }, &mut w)
    }
}
```

```error
test.met:13:9: reference escaping its allocation scope (via mutation of outer variable)
            mut w = Writer(@a, d)
            fill(fun(w &mut Writer) void {
            ^
                w.d.bytes = w.@a.slice(4, U8(65))
            }, &mut w)
                     ^
        }
    trace:
      test.met:11:18: arena created here
                let @a = Arena()
                         ^^^^^^^
      test.met:11:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:12:9: stored into `w` here
                mut w = Writer(@a, d)
                ^^^^^^^^^^^^^^^^^^^^^
      test.met:15:12: passed to `test.__stmt.fill` here
                }, &mut w)
                   ^^^^^^
      test.met:8:11: passed to a called fun value here
                f(w)
                  ^
      test.met:14:13: stored into `w` here
                    w.d.bytes = w.@a.slice(4, U8(65))
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:9: escapes here
                fill(fun(w &mut Writer) void {
                ^
                    w.d.bytes = w.@a.slice(4, U8(65))
                }, &mut w)
                         ^
```

**a closure may grow a `noescape` struct value that holds its arena itself**

`b.h.x` gets an `Int` allocated in `b.@a`. The arena is a field of the struct
value here and not one reference behind it. `h` and `@a` are both handed to
`grow`, so neither is known to die before the other.

```metall
{
    struct Holder { x &Int }
    struct Both {
        @a Arena
        h &mut Holder
    }
    fun apply(f fun(noescape Both) void, b Both) void {
        f(b)
    }
    fun grow(h &mut Holder, @a Arena) void {
        let both = Both(@a, h)
        apply(fun(b Both) void {
            b.h.x = b.@a.new(7)
        }, both)
    }
}
```

```error
```

**a closure may store a reference from the argument back into the argument**

The closure stores `o.extra` into what `o.shared` points at. Both are behind
`o`, so nothing of `o` gets out. Whether that `Shared` dies before the `Int`
does, only a caller of `link` knows, and `link` passes the store on to it.

```metall
{
    struct Shared { back &Int }
    struct Obj {
        extra &Int
        shared &mut Shared
    }
    fun apply(f fun(noescape &mut Obj) void, o &mut Obj) void {
        f(o)
    }
    fun link(o &mut Obj) void {
        apply(fun(o &mut Obj) void {
            o.shared.back = o.extra
        }, o)
    }
}
```

```error
```

**a closure that stores a reference of its `noescape` argument one reference deeper makes the call an error when the deeper struct outlives the reference**

The call of `apply` in `leak` is an error. The closure is the one of the case
before, and it is fine where it is written. After `apply` the `Shared` that
`s` points at holds `&tmp`. That `Shared` belongs to the caller of `leak` and
outlives `tmp`. Without the report `s.back` would point at `tmp` after `leak`
returned.

```metall
{
    struct Shared { back &Int }
    struct Obj {
        extra &Int
        shared &mut Shared
    }
    fun apply(f fun(noescape &mut Obj) void, o &mut Obj) void {
        f(o)
    }
    fun leak(s &mut Shared) void {
        mut tmp = 7
        mut local = Obj(&tmp, s)
        apply(fun(o &mut Obj) void {
            o.shared.back = o.extra
        }, &mut local)
    }
}
```

```error
test.met:12:25: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 7
            mut local = Obj(&tmp, s)
                            ^^^^
            apply(fun(o &mut Obj) void {
    trace:
      test.met:12:25: borrowed here
                mut local = Obj(&tmp, s)
                                ^^^^
      test.met:12:9: stored into `local` here
                mut local = Obj(&tmp, s)
                ^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:12: passed to `test.__stmt.apply` here
                }, &mut local)
                   ^^^^^^^^^^
      test.met:8:11: passed to a called fun value here
                f(o)
                  ^
      test.met:14:13: stored into `o` here
                    o.shared.back = o.extra
                    ^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:9: escapes here
                apply(fun(o &mut Obj) void {
                ^
                    o.shared.back = o.extra
                }, &mut local)
                             ^
```

**storing a reference to the `noescape` argument itself into a struct behind it is an error at the call where that struct lives longer**

`pin(&mut obj)` is an error. The closure stores `&o.n` into `o.shared.back`.
That is a store inside the argument, so the closure keeps its promise. But
`&o.n` points into `obj` here, and `shared` outlives `obj`.

```metall
{
    struct Shared { back &Int }
    struct Obj {
        n Int
        shared &mut Shared
    }
    fun apply(f fun(noescape &mut Obj) void, o &mut Obj) void {
        f(o)
    }
    fun pin(o &mut Obj) void {
        apply(fun(o &mut Obj) void {
            o.shared.back = &o.n
        }, o)
    }
    fun main_() void {
        let zero = 0
        mut shared = Shared(&zero)
        {
            mut obj = Obj(1, &mut shared)
            pin(&mut obj)
        }
        DebugIntern.print_int(shared.back.*)
    }
}
```

```error
test.met:20:17: reference escaping its allocation scope (via mutation of outer variable)
                mut obj = Obj(1, &mut shared)
                pin(&mut obj)
                    ^^^^^^^^
            }
    trace:
      test.met:20:17: borrowed here
                    pin(&mut obj)
                        ^^^^^^^^
      test.met:20:17: passed to `test.__stmt.pin` here
                    pin(&mut obj)
                        ^^^^^^^^
      test.met:13:12: passed to `test.__stmt.apply` here
                }, o)
                   ^
      test.met:8:11: passed to a called fun value here
                f(o)
                  ^
      test.met:12:29: borrowed here
                    o.shared.back = &o.n
                                    ^^^^
      test.met:12:13: stored into `o` here
                    o.shared.back = &o.n
                    ^^^^^^^^^^^^^^^^^^^^
      test.met:20:13: escapes here
                    pin(&mut obj)
                    ^^^^^^^^^^^^^
```

**a reference found deeper in the argument may go into its struct**

`o.extra` comes to point at what `o.shared.back` points at, and that was behind
`o` as well.

```metall
{
    struct Shared { back &Int }
    struct Obj {
        extra &Int
        shared &mut Shared
    }
    fun apply(f fun(noescape &mut Obj) void, o &mut Obj) void {
        f(o)
    }
    fun unlink(o &mut Obj) void {
        apply(fun(o &mut Obj) void {
            o.extra = o.shared.back
        }, o)
    }
}
```

```error
```

**a closure may hand a reference from one field of the argument to another**

The struct `p` points at held both references before, so it holds nothing new.

```metall
{
    struct Inner { back &Int }
    struct Pair {
        a &mut Inner
        b &mut Inner
    }
    fun apply(f fun(noescape &mut Pair) void, p &mut Pair) void {
        f(p)
    }
    fun trade(p &mut Pair) void {
        apply(fun(p &mut Pair) void {
            p.a = p.b
        }, p)
    }
}
```

```error
```

**writing a local through a field is an error after a closure pointed the field at a struct that lives longer**

The closure is the one of the case before. After `apply` the field `p.a` is
`long`, and `long` outlives `tmp`.

```metall
{
    struct Inner { back &Int }
    struct Pair {
        a &mut Inner
        b &mut Inner
    }
    fun apply(f fun(noescape &mut Pair) void, p &mut Pair) void {
        f(p)
    }
    fun leak(long &mut Inner, zero &Int) void {
        mut scratch = Inner(zero)
        mut p = Pair(&mut scratch, long)
        apply(fun(p &mut Pair) void {
            p.a = p.b
        }, &mut p)
        mut tmp = 7
        p.a.back = &tmp
    }
}
```

```error
test.met:17:20: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 7
            p.a.back = &tmp
                       ^^^^
        }
```

**reordering the elements of a list behind a `noescape` argument is allowed in a closure**

`n.data[0] = n.data[1]` takes a `Str` out of the buffer and puts it into the
same buffer, so the buffer holds nothing it did not hold before. The buffer
sits one reference behind the struct `n` points at.

```metall
{
    struct Names { data []mut Str }
    fun apply(f fun(noescape &mut Names) void, n &mut Names) void {
        f(n)
    }
    fun reorder(n &mut Names) void {
        apply(fun(n &mut Names) void {
            let first = n.data[0]
            n.data[0] = n.data[1]
            n.data[1] = first
        }, n)
    }
}
```

```error
```

**the same holds for a reference to the argument that the closure puts into what it allocates**

`pin(&mut obj)` is an error. Allocating in `o.@a` is fine, and so is storing
the `Box` into `o.shared`. But the `Box` holds `&o.n`, which points into `obj`
here, and `obj` dies before the arena does.

```metall
{
    struct Box { n &Int }
    struct Shared { keep &Box }
    struct Obj {
        n Int
        @a Arena
        shared &mut Shared
    }
    fun apply(f fun(noescape &mut Obj) void, o &mut Obj) void {
        f(o)
    }
    fun pin(o &mut Obj) void {
        apply(fun(o &mut Obj) void {
            o.shared.keep = o.@a.new(Box(&o.n))
        }, o)
    }
    fun main_() void {
        let @a = Arena()
        let zero = 0
        let first = Box(&zero)
        mut shared = Shared(&first)
        {
            mut obj = Obj(1, @a, &mut shared)
            pin(&mut obj)
        }
        DebugIntern.print_int(shared.keep.n.*)
    }
}
```

```error
test.met:24:17: reference escaping its allocation scope (via mutation of outer variable)
                mut obj = Obj(1, @a, &mut shared)
                pin(&mut obj)
                    ^^^^^^^^
            }
    trace:
      test.met:24:17: borrowed here
                    pin(&mut obj)
                        ^^^^^^^^
      test.met:24:17: passed to `test.__stmt.pin` here
                    pin(&mut obj)
                        ^^^^^^^^
      test.met:15:12: passed to `test.__stmt.apply` here
                }, o)
                   ^
      test.met:10:11: passed to a called fun value here
                f(o)
                  ^
      test.met:14:42: borrowed here
                    o.shared.keep = o.@a.new(Box(&o.n))
                                                 ^^^^
      test.met:14:29: stored into an arena allocation here
                    o.shared.keep = o.@a.new(Box(&o.n))
                                    ^^^^^^^^^^^^^^^^^^^
      test.met:24:13: escapes here
                    pin(&mut obj)
                    ^^^^^^^^^^^^^
```

**a named function used as the fun value is judged like the closure**

`f(&mut obj)` is an error. `pin` stores a reference to the struct `o` points
at, called by name or through `apply`. Here that struct is `obj`, and `shared`
outlives it.

```metall
{
    struct Shared { back &Int }
    struct Obj {
        n Int
        shared &mut Shared
    }
    fun apply(f fun(noescape &mut Obj) void, o &mut Obj) void {
        f(o)
    }
    fun pin(o noescape &mut Obj) void {
        o.shared.back = &o.n
    }
    fun f(o &mut Obj) void {
        apply(pin, o)
    }
    fun main_() void {
        let zero = 0
        mut shared = Shared(&zero)
        {
            mut obj = Obj(1, &mut shared)
            f(&mut obj)
        }
        DebugIntern.print_int(shared.back.*)
    }
}
```

```error
test.met:21:15: reference escaping its allocation scope (via mutation of outer variable)
                mut obj = Obj(1, &mut shared)
                f(&mut obj)
                  ^^^^^^^^
            }
    trace:
      test.met:21:15: borrowed here
                    f(&mut obj)
                      ^^^^^^^^
      test.met:21:15: passed to `test.__stmt.f` here
                    f(&mut obj)
                      ^^^^^^^^
      test.met:14:20: passed to `test.__stmt.apply` here
                apply(pin, o)
                           ^
      test.met:8:11: passed to `test.__stmt.pin` here
                f(o)
                  ^
      test.met:11:25: borrowed here
                o.shared.back = &o.n
                                ^^^^
      test.met:11:9: stored into `o` here
                o.shared.back = &o.n
                ^^^^^^^^^^^^^^^^^^^^
      test.met:21:13: escapes here
                    f(&mut obj)
                    ^^^^^^^^^^^
```

**the same call is an error when the fun type does not say `noescape`**

`apply` takes a `fun(&mut Obj) void` here. What `pin` does at the call is the
same.

```metall
{
    struct Shared { back &Int }
    struct Obj {
        n Int
        shared &mut Shared
    }
    fun apply(f fun(&mut Obj) void, o &mut Obj) void {
        f(o)
    }
    fun pin(o noescape &mut Obj) void {
        o.shared.back = &o.n
    }
    fun f(o &mut Obj) void {
        apply(pin, o)
    }
    fun main_() void {
        let zero = 0
        mut shared = Shared(&zero)
        {
            mut obj = Obj(1, &mut shared)
            f(&mut obj)
        }
        DebugIntern.print_int(shared.back.*)
    }
}
```

```error
test.met:21:15: reference escaping its allocation scope (via mutation of outer variable)
                mut obj = Obj(1, &mut shared)
                f(&mut obj)
                  ^^^^^^^^
            }
    trace:
      test.met:21:15: borrowed here
                    f(&mut obj)
                      ^^^^^^^^
      test.met:21:15: passed to `test.__stmt.f` here
                    f(&mut obj)
                      ^^^^^^^^
      test.met:14:20: passed to `test.__stmt.apply` here
                apply(pin, o)
                           ^
      test.met:8:11: passed to `test.__stmt.pin` here
                f(o)
                  ^
      test.met:11:25: borrowed here
                o.shared.back = &o.n
                                ^^^^
      test.met:11:9: stored into `o` here
                o.shared.back = &o.n
                ^^^^^^^^^^^^^^^^^^^^
      test.met:21:13: escapes here
                    f(&mut obj)
                    ^^^^^^^^^^^
```

**a closure that only counts stores nothing at the call**

`count(&mut s, &g0)` in `main` compiles. The closure only adds one. So the
call of `apply` stores nothing, whatever `o.extra` and `o.shared` point at, and
`count` does nothing to `s`.

```metall module
struct Shared {
    back &Int
}

struct Obj {
    count Int
    extra &Int
    shared &mut Shared
}

let g0 = 0

fun apply(f fun(noescape &mut Obj) void, o &mut Obj) void {
    f(o)
}

fun count(s &mut Shared, long &Int) void {
    mut local = Obj(0, long, s)
    apply(fun(o &mut Obj) void {
        o.count += 1
    }, &mut local)
}

fun main() void {
    mut s = Shared(&g0)
    count(&mut s, &g0)
}
```

```error
```

**a closure that links two nodes behind its `noescape` argument makes the call an error when one node outlives what the other holds**

The call of `apply` in `leak` is an error. The closure copies what `short`
holds into `long`. Both nodes are behind `o`, so the closure is fine where it
is written. In `leak` the node `long` outlives `tmp`. Without the report
`long.back` would point at `tmp` after `leak` returned.

```metall
{
    struct Node { back &Int }
    struct Pair {
        long &mut Node
        short &mut Node
    }
    struct Obj { pair &mut Pair }
    fun apply(f fun(noescape &mut Obj) void, o &mut Obj) void {
        f(o)
    }
    fun leak(long &mut Node) void {
        mut tmp = 7
        mut short = Node(&tmp)
        mut pair = Pair(long, &mut short)
        mut local = Obj(&mut pair)
        apply(fun(o &mut Obj) void { o.pair.long.back = o.pair.short.back }, &mut local)
    }
}
```

```error
test.met:13:26: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 7
            mut short = Node(&tmp)
                             ^^^^
            mut pair = Pair(long, &mut short)
    trace:
      test.met:13:26: borrowed here
                mut short = Node(&tmp)
                                 ^^^^
      test.met:13:9: stored into `short` here
                mut short = Node(&tmp)
                ^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:9: stored into `pair` here
                mut pair = Pair(long, &mut short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:9: stored into `local` here
                mut local = Obj(&mut pair)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:78: passed to `test.__stmt.apply` here
                apply(fun(o &mut Obj) void { o.pair.long.back = o.pair.short.back }, &mut local)
                                                                                     ^^^^^^^^^^
      test.met:9:11: passed to a called fun value here
                f(o)
                  ^
      test.met:16:38: stored into `o` here
                apply(fun(o &mut Obj) void { o.pair.long.back = o.pair.short.back }, &mut local)
                                             ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:9: escapes here
                apply(fun(o &mut Obj) void { o.pair.long.back = o.pair.short.back }, &mut local)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**the same function is fine with a closure that only reads the two nodes**

`leak` builds the same `Obj` and hands `apply` a closure that adds up what the
two nodes point at. Nothing is stored, so `long` never holds `&tmp`.

```metall
{
    struct Node { back &Int }
    struct Pair {
        long &mut Node
        short &mut Node
    }
    struct Obj { pair &mut Pair }
    fun apply(f fun(noescape &mut Obj) void, o &mut Obj) void {
        f(o)
    }
    fun leak(long &mut Node) Int {
        let tmp = 7
        mut short = Node(&tmp)
        mut pair = Pair(long, &mut short)
        mut local = Obj(&mut pair)
        mut sum = 0
        apply(fun[&mut sum](o &mut Obj) void { sum.* = o.pair.long.back.* + o.pair.short.back.* }, &mut local)
        sum
    }
}
```

```error
```

**a closure that links two nodes behind two fields of its `noescape` argument makes the call an error as well**

The call of `apply` in `leak` is an error, and the closure is fine where it is
written. `long` and `short` are behind two fields of the struct `o` points at
here, and the store is replayed all the same.

```metall
{
    struct Node { back &Int }
    struct Obj {
        long &mut Node
        short &mut Node
    }
    fun apply(f fun(noescape &mut Obj) void, o &mut Obj) void {
        f(o)
    }
    fun leak(long &mut Node) void {
        mut tmp = 7
        mut short = Node(&tmp)
        mut local = Obj(long, &mut short)
        apply(fun(o &mut Obj) void { o.long.back = o.short.back }, &mut local)
    }
}
```

```error
test.met:12:26: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 7
            mut short = Node(&tmp)
                             ^^^^
            mut local = Obj(long, &mut short)
    trace:
      test.met:12:26: borrowed here
                mut short = Node(&tmp)
                                 ^^^^
      test.met:12:9: stored into `short` here
                mut short = Node(&tmp)
                ^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:9: stored into `local` here
                mut local = Obj(long, &mut short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:68: passed to `test.__stmt.apply` here
                apply(fun(o &mut Obj) void { o.long.back = o.short.back }, &mut local)
                                                                           ^^^^^^^^^^
      test.met:8:11: passed to a called fun value here
                f(o)
                  ^
      test.met:14:38: stored into `o` here
                apply(fun(o &mut Obj) void { o.long.back = o.short.back }, &mut local)
                                             ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:9: escapes here
                apply(fun(o &mut Obj) void { o.long.back = o.short.back }, &mut local)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a closure that links two structs behind an arena slice makes the call an error when one struct outlives what the other holds**

The call `mix(s)` is an error. The closure copies what `s[0].b` holds into
what `s[0].a` points at. `long` outlives `tmp`, so without the report `long.x`
would point at `tmp` after `leak` returned. The element lives in an arena
here, and `A` and `B` are two types.

```metall
{
    struct A { x &Int }
    struct B { y &Int }
    struct Pair {
        a &mut A
        b &B
    }
    fun leak(long &mut A) void {
        mut tmp = 42
        mut short = B(&tmp)
        let @arena = Arena()
        let s = @arena.slice(1, Pair(long, &short))
        let mix = fun(s noescape []mut Pair) void {
            s[0].a.x = s[0].b.y
        }
        mix(s)
    }
}
```

```error
test.met:10:23: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 42
            mut short = B(&tmp)
                          ^^^^
            let @arena = Arena()
    trace:
      test.met:10:23: borrowed here
                mut short = B(&tmp)
                              ^^^^
      test.met:10:9: stored into `short` here
                mut short = B(&tmp)
                ^^^^^^^^^^^^^^^^^^^
      test.met:12:17: stored into an arena allocation here
                let s = @arena.slice(1, Pair(long, &short))
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:9: stored into `@arena` here
                let @arena = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:12:9: stored into `s` here
                let s = @arena.slice(1, Pair(long, &short))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:13: passed to a called fun value here
                mix(s)
                    ^
      test.met:14:13: stored into `s` here
                    s[0].a.x = s[0].b.y
                    ^^^^^^^^^^^^^^^^^^^
      test.met:16:9: escapes here
                mix(s)
                ^^^^^^
```

**a closure that links two structs behind a `noescape` struct value makes the call an error when one struct outlives what the other holds**

The call `mix(two)` is an error. `t` is a struct value with two references,
and the closure copies what one `Holder` holds into the other. Both are behind
the argument, so the closure is fine where it is written. `long` outlives
`tmp`.

```metall
{
    struct Holder { x &Int }
    struct Two {
        a &mut Holder
        b &mut Holder
    }
    fun leak(long &mut Holder) void {
        mut tmp = 42
        mut short = Holder(&tmp)
        let two = Two(long, &mut short)
        let mix = fun(t noescape Two) void {
            t.a.x = t.b.x
        }
        mix(two)
    }
}
```

```error
test.met:9:28: reference escaping its allocation scope (via mutation of outer variable)
            mut tmp = 42
            mut short = Holder(&tmp)
                               ^^^^
            let two = Two(long, &mut short)
    trace:
      test.met:9:28: borrowed here
                mut short = Holder(&tmp)
                                   ^^^^
      test.met:9:9: stored into `short` here
                mut short = Holder(&tmp)
                ^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:10:9: stored into `two` here
                let two = Two(long, &mut short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:13: passed to a called fun value here
                mix(two)
                    ^^^
      test.met:12:13: stored into `t` here
                    t.a.x = t.b.x
                    ^^^^^^^^^^^^^
      test.met:14:9: escapes here
                mix(two)
                ^^^^^^^^
```

**two fields of one type behind a `noescape` argument stay apart when the closure only reads**

`count` compiles. `hot` outlives `tmp`, and `cold` holds `&tmp`. The closure
reads through `c.cold` and stores nothing, so what `cold` holds never gets
into `hot`.

```metall
{
    struct Table { first &Int }
    struct Cache {
        hot &mut Table
        cold &mut Table
    }
    fun apply(f fun(noescape &mut Cache) void, c &mut Cache) void {
        f(c)
    }
    fun count(hot &mut Table) Int {
        let tmp = 7
        mut cold = Table(&tmp)
        mut cache = Cache(hot, &mut cold)
        mut n = 0
        apply(fun[&mut n](c &mut Cache) void { n.* = c.cold.first.* }, &mut cache)
        n
    }
}
```

```error
```

## A fun value that is handed a raw pointer

A function that gets a raw pointer can cast it back and reach everything behind
it. The call follows the function that is really called through the cast, so it
knows what the function stores there and what it hands back. This is how a
receiver without a type is written: a struct holds a `PtrMut<void>` and the
functions that know what is behind it.

A foreign function is different. Nothing is known about it, and the `unsafe`
at its call answers for what it does.

**a fun value may write through a raw pointer to a local**

`add_one` casts the pointer back to a `Cell` and adds one. Nothing of `c` gets
out of the call.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell { n Int }

fun bump(touch fun(noescape PtrMut<void>) void) void {
    mut c = Cell(7)
    let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
    touch(erased)
}

fun add_one(self noescape PtrMut<void>) void {
    let typed = unsafe self.cast_ptr.<Cell>()
    let c = unsafe typed.cast()
    c.n += 1
}

fun main() void {
    bump(add_one)
}
```

```error
```

**handing back a reference to what the raw pointer points at is an error when that is a local**

`get(erased)` is an error. `number` casts `erased` back to a `PtrMut<Cell>` and
hands back `&c.n`, and `c` dies with `leak`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell { n Int }

fun leak(get fun(PtrMut<void>) &Int) &Int {
    mut c = Cell(7)
    let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
    get(erased)
}

fun number(self PtrMut<void>) &Int {
    let typed = unsafe self.cast_ptr.<Cell>()
    let c = unsafe typed.cast()
    &c.n
}

fun main() void {
    let r = leak(number)
    DebugIntern.print_int(r.*)
}
```

```error
test.met:8:41: reference escaping its allocation scope (via block result)
        mut c = Cell(7)
        let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
                                            ^^^^^^
        get(erased)
    test.met:19:13: `main.number` is handed to `main.leak` here
            let r = leak(number)
                    ^^^^^^^^^^^^
    trace:
      test.met:8:41: borrowed here
            let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
                                                ^^^^^^
      test.met:8:5: stored into `erased` here
            let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:9:9: passed to `main.number` here
            get(erased)
                ^^^^^^
      test.met:9:5: returned from `main.number` here
            get(erased)
            ^^^^^^^^^^^
      test.met:9:5: escapes here
            get(erased)
            ^^^^^^^^^^^
```

**the same function may be called with a pointer that belongs to the caller**

`pass` hands on what it was given, so the reference that `number` hands back
points at `c` in `main`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell { n Int }

fun pass(get fun(PtrMut<void>) &Int, erased PtrMut<void>) &Int {
    get(erased)
}

fun number(self PtrMut<void>) &Int {
    let typed = unsafe self.cast_ptr.<Cell>()
    let c = unsafe typed.cast()
    &c.n
}

fun main() void {
    mut c = Cell(7)
    let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
    let r = pass(number, erased)
    DebugIntern.print_int(r.*)
}
```

```error
```

**a function that hands back what its `noescape` raw pointer points at is an error where it is written**

`number` promises that nothing of `self` gets out, and `&c.n` points at what
`self` points at.

```metall module
use std.ffi.PtrMut

struct Cell { n Int }

fun number(self noescape PtrMut<void>) &Int {
    let typed = unsafe self.cast_ptr.<Cell>()
    let c = unsafe typed.cast()
    &c.n
}

fun main() void {}
```

```error
test.met:5:12: noescape parameter "self" must not escape through the return value
    
    fun number(self noescape PtrMut<void>) &Int {
               ^^^^^^^^^^^^^^^^^^^^^^^^^^
        let typed = unsafe self.cast_ptr.<Cell>()
```

**keeping an argument behind a raw pointer is an error when the argument is a local**

`put(erased, &local)` is an error. `keep` casts `erased` to a pointer to a
`Slot` and stores `x` there. What `erased` points at is `slot` in `main`, which
outlives `local`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Slot { r &Int }

fun leak(put fun(PtrMut<void>, &Int) void, erased PtrMut<void>) void {
    mut local = 7
    put(erased, &local)
}

fun keep(self PtrMut<void>, x &Int) void {
    let typed = unsafe self.cast_ptr.<Slot>()
    let slot = unsafe typed.cast()
    slot.r = x
}

fun main() void {
    mut zero = 0
    mut slot = Slot(&zero)
    let erased = unsafe ffi.ref_ptr_mut(&mut slot).cast_ptr.<void>()
    leak(keep, erased)
    DebugIntern.print_int(slot.r.*)
}
```

```error
test.met:8:17: reference escaping its allocation scope (via mutation of outer variable)
        mut local = 7
        put(erased, &local)
                    ^^^^^^
    }
    test.met:21:5: `main.keep` is handed to `main.leak` here
            leak(keep, erased)
            ^^^^^^^^^^^^^^^^^^
    trace:
      test.met:8:17: borrowed here
            put(erased, &local)
                        ^^^^^^
      test.met:8:17: passed to `main.keep` here
            put(erased, &local)
                        ^^^^^^
      test.met:14:5: stored into `slot` here
            slot.r = x
            ^^^^^^^^^^
      test.met:8:5: escapes here
            put(erased, &local)
            ^^^^^^^^^^^^^^^^^^^
```

**a function that keeps its `noescape` argument behind a raw pointer is an error where it is written**

`keep` promises that nothing of `x` gets out, and it stores `x` into the `Slot`
behind `self`.

```metall module
use std.ffi.PtrMut

struct Slot { r &Int }

fun keep(self PtrMut<void>, x noescape &Int) void {
    let typed = unsafe self.cast_ptr.<Slot>()
    let slot = unsafe typed.cast()
    slot.r = x
}

fun main() void {}
```

```error
test.met:5:29: noescape parameter "x" must not escape through other parameters
    
    fun keep(self PtrMut<void>, x noescape &Int) void {
                                ^^^^^^^^^^^^^^^
        let typed = unsafe self.cast_ptr.<Slot>()
```

**a fun value may fill a room behind a `noescape` raw pointer from another argument**

`main` compiles. The closure writes a `View` of the cell into the room. Nothing
of the room gets out, and the other argument may be stored into it. `c` lives
as long as `v`, so the store is fine.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell { n Int }
struct View { c &mut Cell }

fun fill(open fun(PtrMut<void>, noescape PtrMut<void>) void, self PtrMut<void>, room PtrMut<void>) void {
    open(self, room)
}

fun main() void {
    mut c = Cell(7)
    mut other = Cell(0)
    mut v = View(&mut other)
    let self = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
    let room = unsafe ffi.ref_ptr_mut(&mut v).cast_ptr.<void>()
    fill(fun(self PtrMut<void>, room PtrMut<void>) void {
        let typed = unsafe self.cast_ptr.<Cell>()
        let cell = unsafe typed.cast()
        let typed_room = unsafe room.cast_ptr.<View>()
        unsafe typed_room.write(View(cell))
    }, self, room)
    DebugIntern.print_int(v.c.n)
}
```

```error
```

**calling such a fun value is an error when the room outlives what the other pointer points at**

`fill(.., self, room)` is an error. After `open(self, room)` the room holds a
pointer to what `self` points at. That is `c`, which dies before `v` does, and
`main` reads `v.c` afterwards. Without the report that read would see a dead
`c`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell { n Int }
struct View { c &mut Cell }

fun fill(open fun(PtrMut<void>, noescape PtrMut<void>) void, self PtrMut<void>, room PtrMut<void>) void {
    open(self, room)
}

fun main() void {
    mut other = Cell(0)
    mut v = View(&mut other)
    let room = unsafe ffi.ref_ptr_mut(&mut v).cast_ptr.<void>()
    {
        mut c = Cell(7)
        let self = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
        fill(fun(self PtrMut<void>, room PtrMut<void>) void {
            let typed = unsafe self.cast_ptr.<Cell>()
            let cell = unsafe typed.cast()
            let typed_room = unsafe room.cast_ptr.<View>()
            unsafe typed_room.write(View(cell))
        }, self, room)
    }
    DebugIntern.print_int(v.c.n)
}
```

```error
test.met:17:43: reference escaping its allocation scope (via mutation of outer variable)
            mut c = Cell(7)
            let self = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
                                              ^^^^^^
            fill(fun(self PtrMut<void>, room PtrMut<void>) void {
    trace:
      test.met:17:43: borrowed here
                let self = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
                                                  ^^^^^^
      test.met:17:9: stored into `self` here
                let self = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:23:12: passed to `main.fill` here
                }, self, room)
                   ^^^^
      test.met:8:10: passed to a called fun value here
            open(self, room)
                 ^^^^
      test.met:19:13: stored into `typed` here
                    let typed = unsafe self.cast_ptr.<Cell>()
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:20:13: stored into `cell` here
                    let cell = unsafe typed.cast()
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:22:20: stored into `typed_room` here
                    unsafe typed_room.write(View(cell))
                           ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:18:9: escapes here
                fill(fun(self PtrMut<void>, room PtrMut<void>) void {
                ^
                    let typed = unsafe self.cast_ptr.<Cell>()
                    let cell = unsafe typed.cast()
                    let typed_room = unsafe room.cast_ptr.<View>()
                    unsafe typed_room.write(View(cell))
                }, self, room)
                             ^
```

**handing a fun value a raw pointer to a local is an error when the function stores the pointer in a struct that outlives the local**

`touch(erased)` is an error. `remember` casts `erased` back to a
`PtrMut<Cell>`, follows `c.outer` and stores the pointer in `outer.back`.
`outer` belongs to the caller of `direct`, so it outlives `c`. Without the
report the caller could read a pointer to the dead `c` out of its `Outer`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Outer { back PtrMut<void> }
struct Cell { outer &mut Outer }

fun direct(touch fun(PtrMut<void>) void, outer &mut Outer) void {
    mut c = Cell(outer)
    let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
    touch(erased)
}

fun remember(self PtrMut<void>) void {
    let typed = unsafe self.cast_ptr.<Cell>()
    let c = unsafe typed.cast()
    c.outer.back = self
}

fun main() void {
    mut outer = Outer(PtrMut<void>.null())
    direct(remember, &mut outer)
}
```

```error
test.met:9:41: reference escaping its allocation scope (via mutation of outer variable)
        mut c = Cell(outer)
        let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
                                            ^^^^^^
        touch(erased)
    test.met:21:5: `main.remember` is handed to `main.direct` here
            direct(remember, &mut outer)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:9:41: borrowed here
            let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
                                                ^^^^^^
      test.met:9:5: stored into `erased` here
            let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:10:11: passed to `main.remember` here
            touch(erased)
                  ^^^^^^
      test.met:16:5: stored into `c` here
            c.outer.back = self
            ^^^^^^^^^^^^^^^^^^^
      test.met:10:5: escapes here
            touch(erased)
            ^^^^^^^^^^^^^
```

**passing a raw pointer to a local to a foreign function is allowed**

`touch(erased)` compiles. Nothing is known about what a foreign function does
with its arguments, and the `unsafe` at the call answers for it.

```metall module
use std.ffi
use std.ffi.PtrMut

extern fun touch(p PtrMut<void>) void

struct Cell { n Int }

fun direct() void {
    mut c = Cell(7)
    let erased = unsafe ffi.ref_ptr_mut(&mut c).cast_ptr.<void>()
    unsafe touch(erased)
}

fun main() void {}
```

```error
```

**returning a field is an error after a fun value stepped to it from the field before and wrote a local there**

`two.b` cannot be returned. `write_beside` casts `erased` back to a
`PtrMut<Holder>`, steps from `h.first` to the field beside `two.a`, and writes
`&short` there. `Two` has `b` right after `a`, so that field is `two.b`, and
`short` dies with `leak`. A raw pointer does not say which field it points at,
so the store is taken to land in every field of `two`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Two {
    a Int
    b &Int
}

struct Holder {
    first &mut Int
}

fun leak(put fun(PtrMut<void>, &Int) void, long &Int) &Int {
    mut two = Two(0, long)
    mut short = 7
    mut h = Holder(&mut two.a)
    let erased = unsafe ffi.ref_ptr_mut(&mut h).cast_ptr.<void>()
    put(erased, &short)
    two.b
}

fun write_beside(erased PtrMut<void>, x &Int) void {
    let typed = unsafe erased.cast_ptr.<Holder>()
    let h = unsafe typed.cast()
    let beside = ffi.ref_ptr_mut(h.first).offset(1)
    let slot = unsafe beside.cast_ptr.<&Int>()
    unsafe slot.write(x)
}

fun main() void {
    mut long = 1
    let r = leak(write_beside, &long)
    DebugIntern.print_int(r.*)
}
```

```error
test.met:18:17: reference escaping its allocation scope (via block result)
        let erased = unsafe ffi.ref_ptr_mut(&mut h).cast_ptr.<void>()
        put(erased, &short)
                    ^^^^^^
        two.b
    test.met:32:13: `main.write_beside` is handed to `main.leak` here
            let r = leak(write_beside, &long)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:18:17: borrowed here
            put(erased, &short)
                        ^^^^^^
      test.met:18:17: passed to `main.write_beside` here
            put(erased, &short)
                        ^^^^^^
      test.met:27:12: stored into `slot` here
            unsafe slot.write(x)
                   ^^^^^^^^^^^^^
      test.met:19:5: escapes here
            two.b
            ^^^^^
```

**what a fun value allocates in an arena behind its raw pointer cannot hold a local when the arena lives longer**

`add(erased)` is an error. `add_last` casts `erased` back to a `PtrMut<Log>`
and allocates a slice in `log.@a` that holds `log.last`. That is `&short`, and
`@long` outlives `collect`. `noescape` does not rule this out, because the
arena is behind the pointer too.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Log {
    @a Arena
    last &Int
    all &mut []&Int
}

fun collect(add fun(noescape PtrMut<void>) void, @long Arena, zero &Int) []&Int {
    mut all []&Int = @long.slice(0, zero)
    let short = 7
    mut log = Log(@long, &short, &mut all)
    let erased = unsafe ffi.ref_ptr_mut(&mut log).cast_ptr.<void>()
    add(erased)
    all
}

fun add_last(erased noescape PtrMut<void>) void {
    let typed = unsafe erased.cast_ptr.<Log>()
    let log = unsafe typed.cast()
    log.all.* = log.@a.slice(1, log.last)
}

fun main() void {
    let zero = 0
    let @a = Arena()
    let all = collect(add_last, @a, &zero)
    DebugIntern.print_int(all.len)
}
```

```error
test.met:13:34: reference escaping its allocation scope (via mutation of outer variable)
        let short = 7
        mut log = Log(@long, &short, &mut all)
                                     ^^^^^^^^
        let erased = unsafe ffi.ref_ptr_mut(&mut log).cast_ptr.<void>()
    test.met:28:15: `main.add_last` is handed to `main.collect` here
            let all = collect(add_last, @a, &zero)
                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:13:34: borrowed here
            mut log = Log(@long, &short, &mut all)
                                         ^^^^^^^^
      test.met:13:5: stored into `log` here
            mut log = Log(@long, &short, &mut all)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:5: stored into `erased` here
            let erased = unsafe ffi.ref_ptr_mut(&mut log).cast_ptr.<void>()
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:9: passed to `main.add_last` here
            add(erased)
                ^^^^^^
      test.met:21:5: stored into `log` here
            let log = unsafe typed.cast()
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:22:17: stored into an arena allocation here
            log.all.* = log.@a.slice(1, log.last)
                        ^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:5: escapes here
            add(erased)
            ^^^^^^^^^^^
```

**handing a `noescape` raw pointer on to a fun value is allowed when the struct behind it dies before what it points at**

`touch(.., room)` compiles. `v` dies with the inner block and points at `long`,
which lives on. The closure writes into `long` through `v.c`, and it puts
nothing there that dies with `v`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Counter { n Int }
struct View { c &mut Counter }

fun touch(f fun(noescape PtrMut<void>) void, room PtrMut<void>) void {
    f(room)
}

fun main() void {
    mut long = Counter(0)
    {
        mut v = View(&mut long)
        let room = unsafe ffi.ref_ptr_mut(&mut v).cast_ptr.<void>()
        touch(fun(self PtrMut<void>) void {
            let typed = unsafe self.cast_ptr.<View>()
            let view = unsafe typed.cast()
            view.c.n += 1
        }, room)
    }
}
```

```error
```

**the same call is an error when the closure allocates in a shorter-lived arena behind the pointer**

`touch(.., erased)` is an error. Behind `erased` are the arena `@short` and
`sink`, and `sink` outlives the arena. The closure allocates in `@short` and
stores what it allocated in `sink.r`. So `sink.r` would point into an arena
that is gone after the block.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Sink { r &Int }
struct Log {
    @a Arena
    sink &mut Sink
}

fun touch(add fun(noescape PtrMut<void>) void, erased PtrMut<void>) void {
    add(erased)
}

fun main() void {
    let zero = 0
    mut sink = Sink(&zero)
    {
        let @short = Arena()
        mut log = Log(@short, &mut sink)
        let erased = unsafe ffi.ref_ptr_mut(&mut log).cast_ptr.<void>()
        touch(fun(self PtrMut<void>) void {
            let typed = unsafe self.cast_ptr.<Log>()
            let log = unsafe typed.cast()
            log.sink.r = log.@a.new(5)
        }, erased)
    }
}
```

```error
test.met:21:9: reference escaping its allocation scope (via mutation of outer variable)
            let erased = unsafe ffi.ref_ptr_mut(&mut log).cast_ptr.<void>()
            touch(fun(self PtrMut<void>) void {
            ^
                let typed = unsafe self.cast_ptr.<Log>()
                let log = unsafe typed.cast()
                log.sink.r = log.@a.new(5)
            }, erased)
                     ^
        }
    trace:
      test.met:18:22: arena created here
                let @short = Arena()
                             ^^^^^^^
      test.met:18:9: stored into `@short` here
                let @short = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:19:9: stored into `log` here
                mut log = Log(@short, &mut sink)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:20:9: stored into `erased` here
                let erased = unsafe ffi.ref_ptr_mut(&mut log).cast_ptr.<void>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      ... 2 more steps
      test.met:23:13: stored into `log` here
                    let log = unsafe typed.cast()
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:24:13: stored into `log` here
                    log.sink.r = log.@a.new(5)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:21:9: escapes here
                touch(fun(self PtrMut<void>) void {
                ^
                    let typed = unsafe self.cast_ptr.<Log>()
                    let log = unsafe typed.cast()
                    log.sink.r = log.@a.new(5)
                }, erased)
                         ^
```

**calling a fun value with a `noescape` raw pointer is an error when it moves a reference from a short-lived holder behind it into a longer-lived one**

`f(room)` is an error. Behind `room` are `near` and `far`. The closure moves a
reference from one into the other: `far.back` points at `short` afterwards,
and `short` dies with the block.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Mid { back &Int }
struct View {
    near &mut Mid
    far &mut Mid
}

fun main() void {
    mut zero = 0
    mut far = Mid(&zero)
    {
        mut short = 7
        mut near = Mid(&short)
        mut v = View(&mut near, &mut far)
        let room = unsafe ffi.ref_ptr_mut(&mut v).cast_ptr.<void>()
        let f fun(noescape PtrMut<void>) void = fun(self PtrMut<void>) void {
            let typed = unsafe self.cast_ptr.<View>()
            let view = unsafe typed.cast()
            view.far.back = view.near.back
        }
        f(room)
    }
}
```

```error
test.met:15:24: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 7
            mut near = Mid(&short)
                           ^^^^^^
            mut v = View(&mut near, &mut far)
    trace:
      test.met:15:24: borrowed here
                mut near = Mid(&short)
                               ^^^^^^
      test.met:15:9: stored into `near` here
                mut near = Mid(&short)
                ^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:9: stored into `v` here
                mut v = View(&mut near, &mut far)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:17:9: stored into `room` here
                let room = unsafe ffi.ref_ptr_mut(&mut v).cast_ptr.<void>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:23:11: passed to a called fun value here
                f(room)
                  ^^^^
      test.met:21:13: stored into `view` here
                    view.far.back = view.near.back
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:23:9: escapes here
                f(room)
                ^^^^^^^
```

The self-hosted compiler also names the line that makes `view`.

```error:self-host
test.met:15:24: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 7
            mut near = Mid(&short)
                           ^^^^^^
            mut v = View(&mut near, &mut far)
    trace:
      test.met:15:24: borrowed here
                mut near = Mid(&short)
                               ^^^^^^
      test.met:15:9: stored into `near` here
                mut near = Mid(&short)
                ^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:9: stored into `v` here
                mut v = View(&mut near, &mut far)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:17:9: stored into `room` here
                let room = unsafe ffi.ref_ptr_mut(&mut v).cast_ptr.<void>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:23:11: passed to a called fun value here
                f(room)
                  ^^^^
      test.met:20:13: stored into `view` here
                    let view = unsafe typed.cast()
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:21:13: stored into `view` here
                    view.far.back = view.near.back
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:23:9: escapes here
                f(room)
                ^^^^^^^
```

**the same call is an error when the struct behind the pointer points at itself**

`f(room)` is an error. `v.me` points at `v`. The closure casts `view.me` back
to a `View`, reads `me` from it and stores that in `far.back`. `far` outlives
`v`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Leaf { back &Int }
struct View {
    n Int
    me &Int
    far &mut Leaf
}

fun main() void {
    let zero = 0
    mut far = Leaf(&zero)
    {
        mut v = View(7, &zero, &mut far)
        v.me = &v.n
        let room = unsafe ffi.ref_ptr_mut(&mut v).cast_ptr.<void>()
        let f fun(noescape PtrMut<void>) void = fun(self PtrMut<void>) void {
            let typed = unsafe self.cast_ptr.<View>()
            let view = unsafe typed.cast()
            let again = unsafe ffi.ref_ptr(view.me).cast_ptr.<View>()
            let inner = unsafe again.cast()
            view.far.back = inner.me
        }
        f(room)
    }
}
```

```error
test.met:16:16: reference escaping its allocation scope (via mutation of outer variable)
            mut v = View(7, &zero, &mut far)
            v.me = &v.n
                   ^^^^
            let room = unsafe ffi.ref_ptr_mut(&mut v).cast_ptr.<void>()
    trace:
      test.met:16:16: borrowed here
                v.me = &v.n
                       ^^^^
      test.met:16:9: stored into `v` here
                v.me = &v.n
                ^^^^^^^^^^^
      test.met:17:9: stored into `room` here
                let room = unsafe ffi.ref_ptr_mut(&mut v).cast_ptr.<void>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:25:11: passed to a called fun value here
                f(room)
                  ^^^^
      test.met:21:13: stored into `again` here
                    let again = unsafe ffi.ref_ptr(view.me).cast_ptr.<View>()
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:22:13: stored into `inner` here
                    let inner = unsafe again.cast()
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:23:13: stored into `view` here
                    view.far.back = inner.me
                    ^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:25:9: escapes here
                f(room)
                ^^^^^^^
```

**storing a reference to the struct behind a `noescape` raw pointer into a struct behind it is an error at the call where that struct lives longer**

The call of `apply` is an error. `b.keep.r = &b.n` stores a reference to the
`Box` that `self` points at into `keep`, which is behind `self` too. That is a
store inside the argument, so the closure keeps its promise. In `main`, `keep`
outlives the `Box`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Keep { r &Int }
struct Box {
    n Int
    keep &mut Keep
}

fun apply(f fun(noescape PtrMut<void>) void, b PtrMut<void>) void {
    f(b)
}

fun main() void {
    let zero = 0
    mut keep = Keep(&zero)
    {
        mut b = Box(7, &mut keep)
        let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
        apply(fun(self PtrMut<void>) void {
            let typed = unsafe self.cast_ptr.<Box>()
            let b = unsafe typed.cast()
            b.keep.r = &b.n
        }, erased)
    }
}
```

```error
test.met:19:45: reference escaping its allocation scope (via mutation of outer variable)
            mut b = Box(7, &mut keep)
            let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
                                                ^^^^^^
            apply(fun(self PtrMut<void>) void {
    trace:
      test.met:19:45: borrowed here
                let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
                                                    ^^^^^^
      test.met:19:9: stored into `erased` here
                let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:24:12: passed to `main.apply` here
                }, erased)
                   ^^^^^^
      test.met:11:7: passed to a called fun value here
            f(b)
              ^
      test.met:21:13: stored into `typed` here
                    let typed = unsafe self.cast_ptr.<Box>()
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:22:13: stored into `b` here
                    let b = unsafe typed.cast()
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:23:13: stored into `b` here
                    b.keep.r = &b.n
                    ^^^^^^^^^^^^^^^
      test.met:20:9: escapes here
                apply(fun(self PtrMut<void>) void {
                ^
                    let typed = unsafe self.cast_ptr.<Box>()
                    let b = unsafe typed.cast()
                    b.keep.r = &b.n
                }, erased)
                         ^
```

**the same holds for a reference that the closure puts into what it allocates in an arena behind the pointer**

What the closure allocates in `b.@a` holds `&b.n`, and `b.keep.rr` points at
that allocation afterwards. The arena `@long` outlives the `Box`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Keep { rr &mut &Int }
struct Box {
    n Int
    @a Arena
    keep &mut Keep
}

fun apply(f fun(noescape PtrMut<void>) void, b PtrMut<void>) void {
    f(b)
}

fun main() void {
    let @long = Arena()
    let zero = 0
    mut rz = &zero
    mut keep = Keep(&mut rz)
    {
        mut b = Box(7, @long, &mut keep)
        let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
        apply(fun(self PtrMut<void>) void {
            let typed = unsafe self.cast_ptr.<Box>()
            let b = unsafe typed.cast()
            let c = b.@a.new(&b.n)
            b.keep.rr = c
        }, erased)
    }
}
```

```error
test.met:22:45: reference escaping its allocation scope (via mutation of outer variable)
            mut b = Box(7, @long, &mut keep)
            let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
                                                ^^^^^^
            apply(fun(self PtrMut<void>) void {
    trace:
      test.met:22:45: borrowed here
                let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
                                                    ^^^^^^
      test.met:22:9: stored into `erased` here
                let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:28:12: passed to `main.apply` here
                }, erased)
                   ^^^^^^
      test.met:12:7: passed to a called fun value here
            f(b)
              ^
      test.met:24:13: stored into `typed` here
                    let typed = unsafe self.cast_ptr.<Box>()
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:25:13: stored into `b` here
                    let b = unsafe typed.cast()
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:26:21: stored into an arena allocation here
                    let c = b.@a.new(&b.n)
                            ^^^^^^^^^^^^^^
      test.met:23:9: escapes here
                apply(fun(self PtrMut<void>) void {
                ^
                    let typed = unsafe self.cast_ptr.<Box>()
                    let b = unsafe typed.cast()
                    let c = b.@a.new(&b.n)
                    b.keep.rr = c
                }, erased)
                         ^
```

**a named function passed as that fun value is judged like the closure**

`apply(stash, erased)` is an error. `stash` does what the closure two cases
before does.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Keep { r &Int }
struct Box {
    n Int
    keep &mut Keep
}

fun stash(self noescape PtrMut<void>) void {
    let typed = unsafe self.cast_ptr.<Box>()
    let b = unsafe typed.cast()
    b.keep.r = &b.n
}

fun apply(f fun(noescape PtrMut<void>) void, b PtrMut<void>) void {
    f(b)
}

fun main() void {
    let zero = 0
    mut keep = Keep(&zero)
    {
        mut b = Box(7, &mut keep)
        let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
        apply(stash, erased)
    }
}
```

```error
test.met:25:45: reference escaping its allocation scope (via mutation of outer variable)
            mut b = Box(7, &mut keep)
            let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
                                                ^^^^^^
            apply(stash, erased)
    trace:
      test.met:25:45: borrowed here
                let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
                                                    ^^^^^^
      test.met:25:9: stored into `erased` here
                let erased = unsafe ffi.ref_ptr_mut(&mut b).cast_ptr.<void>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:26:22: passed to `main.apply` here
                apply(stash, erased)
                             ^^^^^^
      test.met:17:7: passed to `main.stash` here
            f(b)
              ^
      test.met:11:5: stored into `typed` here
            let typed = unsafe self.cast_ptr.<Box>()
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:5: stored into `b` here
            let b = unsafe typed.cast()
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:5: stored into `b` here
            b.keep.r = &b.n
            ^^^^^^^^^^^^^^^
      test.met:26:9: escapes here
                apply(stash, erased)
                ^^^^^^^^^^^^^^^^^^^^
```

**reordering the elements of a list behind a `noescape` raw pointer is allowed in a closure**

Behind the raw pointer is a `Names`, and the closure swaps two elements of its
buffer. Nothing behind the pointer holds a reference it did not hold before.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Names { data []mut Str }

struct Erased {
    self PtrMut<void>
    reorder fun(noescape PtrMut<void>) void
}

fun Erased.from(n &mut Names) Erased {
    Erased(
        unsafe ffi.ref_ptr_mut(n).cast_ptr.<void>(),
        fun(self noescape PtrMut<void>) void {
            let typed = unsafe self.cast_ptr.<Names>()
            let n = unsafe typed.cast()
            let first = n.data[0]
            n.data[0] = n.data[1]
            n.data[1] = first
        },
    )
}

fun main() void {
    mut backing = ["b", "a"]
    mut names = Names(backing[..])
    let e = Erased.from(&mut names)
    e.reorder(e.self)
}
```

```error
```

**passing a constructor that hides its parameter behind a `PtrMut<void>` as a fun value is allowed**

`Counter.from` puts a pointer to `c` into `self` as a `PtrMut<void>`. `build`
calls it through `make`, so the `Counter` it hands back points at the `c` of
`main`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell { n Int }

struct Counter {
    self PtrMut<void>
    get fun(noescape PtrMut<void>) Int
}

fun Counter.from(c &mut Cell) Counter {
    Counter(
        unsafe ffi.ref_ptr_mut(c).cast_ptr.<void>(),
        fun(self noescape PtrMut<void>) Int {
            let typed = unsafe self.cast_ptr.<Cell>()
            let c = unsafe typed.cast()
            c.n
        },
    )
}

fun build(make fun(&mut Cell) Counter, c &mut Cell) Counter {
    make(c)
}

fun main() void {
    mut c = Cell(7)
    _ = build(Counter.from, &mut c)
}
```

```error
```

**returning the result of a fun value is an error when it holds a raw pointer to a local that the fun value was called with**

The call of `make` in `leak` is an error. `make` is `Counter.from` of the case
before. The `Counter` it hands back holds a raw pointer to `c`, and `c` dies
with `leak`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell { n Int }

struct Counter {
    self PtrMut<void>
    get fun(noescape PtrMut<void>) Int
}

fun Counter.from(c &mut Cell) Counter {
    Counter(
        unsafe ffi.ref_ptr_mut(c).cast_ptr.<void>(),
        fun(self noescape PtrMut<void>) Int {
            let typed = unsafe self.cast_ptr.<Cell>()
            let c = unsafe typed.cast()
            c.n
        },
    )
}

fun leak(make fun(&mut Cell) Counter) Counter {
    mut c = Cell(7)
    make(&mut c)
}

fun main() void {
    _ = leak(Counter.from)
}
```

```error
test.met:24:10: reference escaping its allocation scope (via block result)
        mut c = Cell(7)
        make(&mut c)
             ^^^^^^
    }
    test.met:28:9: `main.Counter.from` is handed to `main.leak` here
            _ = leak(Counter.from)
                ^^^^^^^^^^^^^^^^^^
```

**returning a `PtrMut<U8>` that a fun value made from a reference to a local `Cell` is an error**

The call of `view` in `leak` is an error. By its type a `PtrMut<U8>` is no
pointer to a `Cell`. `bytes` casts a `PtrMut<Cell>` to it all the same, and the
call follows the cast.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell { n Int }

fun leak(view fun(&mut Cell) PtrMut<U8>) PtrMut<U8> {
    mut c = Cell(7)
    view(&mut c)
}

fun bytes(c &mut Cell) PtrMut<U8> {
    unsafe ffi.ref_ptr_mut(c).cast_ptr.<U8>()
}

fun main() void {
    _ = leak(bytes)
}
```

```error
test.met:8:10: reference escaping its allocation scope (via block result)
        mut c = Cell(7)
        view(&mut c)
             ^^^^^^
    }
    test.met:16:9: `main.bytes` is handed to `main.leak` here
            _ = leak(bytes)
                ^^^^^^^^^^^
```

**returning a raw pointer from a fun value that was called with a local is fine when the pointer is not made from the local**

`label` compiles. `none` hands back a null pointer, which has nothing to do
with `c`.

```metall module
use std.ffi.PtrMut

struct Cell { n Int }

fun label(view fun(noescape &mut Cell) PtrMut<U8>) PtrMut<U8> {
    mut c = Cell(7)
    view(&mut c)
}

fun none(c noescape &mut Cell) PtrMut<U8> {
    PtrMut<U8>.null()
}

fun main() void {
    _ = label(none)
}
```

```error
```

**calling a fun value with a local is an error when it stores a raw pointer to the local in a struct that outlives it**

The call of `set` is an error. `set` casts its second argument to a
`PtrMut<void>` and stores it in `h.self`, and `h` outlives `c`. Without the
report `h.self` would point at `c` after the block.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Cell { n Int }

struct Holder { self PtrMut<void> }

fun main() void {
    let set = fun(out &mut Holder, c &mut Cell) void {
        out.self = unsafe ffi.ref_ptr_mut(c).cast_ptr.<void>()
    }
    mut h = Holder(PtrMut<void>.null())
    {
        mut c = Cell(7)
        set(&mut h, &mut c)
    }
}
```

```error
test.met:15:21: reference escaping its allocation scope (via mutation of outer variable)
            mut c = Cell(7)
            set(&mut h, &mut c)
                        ^^^^^^
        }
    trace:
      test.met:15:21: borrowed here
                set(&mut h, &mut c)
                            ^^^^^^
      test.met:15:21: passed to a called fun value here
                set(&mut h, &mut c)
                            ^^^^^^
      test.met:10:9: stored into `out` here
                out.self = unsafe ffi.ref_ptr_mut(c).cast_ptr.<void>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:9: escapes here
                set(&mut h, &mut c)
                ^^^^^^^^^^^^^^^^^^^
```

**a function that calls a fun value with a raw pointer stores nothing when the closure does nothing**

`touch(.., erased)` compiles. Behind `erased` are a reference to the local `n`
and a reference to the module-level `g0`. The closure does nothing, so `touch`
stores nothing behind the pointer.

```metall module
use std.ffi
use std.ffi.PtrMut

let g0 = 0

struct Room {
    a &&Int
    b &Int
}

fun touch(f fun(noescape PtrMut<void>) void, erased PtrMut<void>) void {
    f(erased)
}

fun main() void {
    let n = 5
    let rn = &n
    mut room = Room(&rn, &g0)
    let erased = unsafe ffi.ref_ptr_mut(&mut room).cast_ptr.<void>()
    touch(fun(p PtrMut<void>) void {}, erased)
}
```

```error
```

**a receiver without a type may be handed a short-lived arena when the function behind it keeps nothing of it**

`use_it` hands `open_impl` its own `@local`. The closure behind `open_impl`
allocates there and hands the result back. It keeps nothing in the `Mem`, so
nothing of `@local` is left in `m` when `use_it` returns.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Mem {
    last &Int
}

struct Iface {
    self PtrMut<void>
    open_impl fun(PtrMut<void>, Arena) &Int
}

fun Iface.from(m &mut Mem) Iface {
    Iface(
        unsafe ffi.ref_ptr_mut(m).cast_ptr.<void>(),
        fun(self PtrMut<void>, @a Arena) &Int {
            @a.new(7)
        },
    )
}

fun use_it(i &Iface) Int {
    let @local = Arena()
    let n = i.open_impl(i.self, @local)
    n.*
}

fun main() void {
    let zero = 0
    mut m = Mem(&zero)
    let i = Iface.from(&mut m)
    DebugIntern.print_int(use_it(&i))
    DebugIntern.print_int(m.last.*)
}
```

```error
```

**the same call is an error when the function behind it keeps what it allocated**

`i.open_impl(i.self, @local)` is an error. The closure stores what it allocated
into `m.last`, and `m` outlives `@local`. The last line of `main` would read
freed memory.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Mem {
    last &Int
}

struct Iface {
    self PtrMut<void>
    open_impl fun(PtrMut<void>, Arena) &Int
}

fun Iface.from(m &mut Mem) Iface {
    Iface(
        unsafe ffi.ref_ptr_mut(m).cast_ptr.<void>(),
        fun(self PtrMut<void>, @a Arena) &Int {
            let typed = unsafe self.cast_ptr.<Mem>()
            let m = unsafe typed.cast()
            let made = @a.new(7)
            m.last = made
            made
        },
    )
}

fun use_it(i &Iface) Int {
    let @local = Arena()
    let n = i.open_impl(i.self, @local)
    n.*
}

fun main() void {
    let zero = 0
    mut m = Mem(&zero)
    let i = Iface.from(&mut m)
    DebugIntern.print_int(use_it(&i))
    DebugIntern.print_int(m.last.*)
}
```

```error
test.met:28:13: reference escaping its allocation scope (via mutation of outer variable)
        let @local = Arena()
        let n = i.open_impl(i.self, @local)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
        n.*
    test.met:36:27: a fun value is handed to `main.use_it` here
            DebugIntern.print_int(use_it(&i))
                                  ^^^^^^^^^^
    trace:
      test.met:27:18: arena created here
            let @local = Arena()
                         ^^^^^^^
      test.met:27:5: stored into `@local` here
            let @local = Arena()
            ^^^^^^^^^^^^^^^^^^^^
      test.met:28:33: passed to a called fun value here
            let n = i.open_impl(i.self, @local)
                                        ^^^^^^
      test.met:19:13: stored into `made` here
                    let made = @a.new(7)
                    ^^^^^^^^^^^^^^^^^^^^
      test.met:20:13: stored into `m` here
                    m.last = made
                    ^^^^^^^^^^^^^
      test.met:28:13: escapes here
            let n = i.open_impl(i.self, @local)
                    ^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

## A fun value that gives a reference another type is followed all the same

A cast through a raw pointer changes the type of a reference and not where it
points. A call through a fun value follows the function that is called, so it
knows what the result points at and what was stored, whatever type the
function gave it.

A conversion that the type checker makes is followed the same way. Nothing can
be written through a `&` or a `[]`, so one may show what it points at as less
than it is: a `&mut` as a `&`, a `[]mut` as a `[]`, a subset of an enum as its
root, and a fun value as one that promises less.

**a closure may hand its parameter back through a raw pointer of the same type**

```metall module
use std.ffi

fun first(same fun(&Int) &Int, n &Int) &Int {
    same(n)
}

fun main() void {
    let n = 7
    _ = first(fun(n &Int) &Int {
        let p = ffi.ref_ptr(n)
        unsafe p.cast()
    }, &n)
}
```

```error
```

**returning what a fun value hands back is an error when the closure made it from a reference to a local under another type**

`leak` hands `as_int` a `&U64` and gets an `&Int`. The closure made that `&Int`
from the `&U64`, so it points at `n`, which dies with `leak`.

```metall module
use std.ffi

fun leak(as_int fun(&U64) &Int) &Int {
    mut n = U64(7)
    as_int(&n)
}

fun main() void {
    _ = leak(fun(n &U64) &Int {
        let p = unsafe ffi.ref_ptr(n).cast_ptr.<Int>()
        unsafe p.cast()
    })
}
```

```error
test.met:5:12: reference escaping its allocation scope (via block result)
        mut n = U64(7)
        as_int(&n)
               ^^
    }
    test.met:9:9: a fun value is handed to `main.leak` here
            _ = leak(fun(n &U64) &Int {
                ^
                let p = unsafe ffi.ref_ptr(n).cast_ptr.<Int>()
                unsafe p.cast()
            })
             ^
```

**the same cast is fine where the result does not outlive the variable**

`as_int(&n)` hands back a reference to `n` under another type. `n` lives in
`main`, so nothing escapes.

```metall module
use std.ffi

fun as_int(n &U64) &Int {
    let p = unsafe ffi.ref_ptr(n).cast_ptr.<Int>()
    unsafe p.cast()
}

fun main() void {
    let n = U64(7)
    _ = as_int(&n)
}
```

```error
```

**passing that function by name is the same error as the closure**

`leak(as_int)` makes the call in `leak` hand back a reference to its `n`.

```metall module
use std.ffi

fun as_int(n &U64) &Int {
    let p = unsafe ffi.ref_ptr(n).cast_ptr.<Int>()
    unsafe p.cast()
}

fun leak(as_int fun(&U64) &Int) &Int {
    mut n = U64(7)
    as_int(&n)
}

fun main() void {
    _ = leak(as_int)
}
```

```error
test.met:10:12: reference escaping its allocation scope (via block result)
        mut n = U64(7)
        as_int(&n)
               ^^
    }
    test.met:14:9: `main.as_int` is handed to `main.leak` here
            _ = leak(as_int)
                ^^^^^^^^^^^^
```

**a closure that stores one parameter into another under another type makes the call with a local an error**

The closure makes an `&Int` out of `src` and stores it in `dst`. In `leak` that
is `&n`, and `cell` outlives `n`.

```metall module
use std.ffi

fun leak(put fun(&mut &Int, &U64) void, dst &mut &Int) void {
    mut n = U64(7)
    put(dst, &n)
}

fun main() void {
    mut zero = 0
    mut cell = &zero
    leak(fun(dst &mut &Int, src &U64) void {
        let p = unsafe ffi.ref_ptr(src).cast_ptr.<Int>()
        dst.* = unsafe p.cast()
    }, &mut cell)
}
```

```error
test.met:5:14: reference escaping its allocation scope (via mutation of outer variable)
        mut n = U64(7)
        put(dst, &n)
                 ^^
    }
    test.met:11:5: a fun value is handed to `main.leak` here
            leak(fun(dst &mut &Int, src &U64) void {
            ^
                let p = unsafe ffi.ref_ptr(src).cast_ptr.<Int>()
                dst.* = unsafe p.cast()
            }, &mut cell)
                        ^
    trace:
      test.met:5:14: borrowed here
            put(dst, &n)
                     ^^
      test.met:5:14: passed to a called fun value here
            put(dst, &n)
                     ^^
      test.met:12:9: stored into `p` here
                let p = unsafe ffi.ref_ptr(src).cast_ptr.<Int>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:9: stored into `dst` here
                dst.* = unsafe p.cast()
                ^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:5: escapes here
            put(dst, &n)
            ^^^^^^^^^^^^
```

**the same holds when the closure stores into a `noescape` parameter**

The closure makes an `&Int` out of `src` and stores it in `h.x`. `h` belongs to
`main` and outlives the `n` of `leak`.

```metall module
use std.ffi

struct Holder { x &Int }

fun leak(put fun(noescape &mut Holder, &U64) void, h &mut Holder) void {
    mut n = U64(7)
    put(h, &n)
}

fun main() void {
    mut zero = 0
    mut h = Holder(&zero)
    leak(fun(h &mut Holder, src &U64) void {
        let p = unsafe ffi.ref_ptr(src).cast_ptr.<Int>()
        h.x = unsafe p.cast()
    }, &mut h)
}
```

```error
test.met:7:12: reference escaping its allocation scope (via mutation of outer variable)
        mut n = U64(7)
        put(h, &n)
               ^^
    }
    test.met:13:5: a fun value is handed to `main.leak` here
            leak(fun(h &mut Holder, src &U64) void {
            ^
                let p = unsafe ffi.ref_ptr(src).cast_ptr.<Int>()
                h.x = unsafe p.cast()
            }, &mut h)
                     ^
    trace:
      test.met:7:12: borrowed here
            put(h, &n)
                   ^^
      test.met:7:12: passed to a called fun value here
            put(h, &n)
                   ^^
      test.met:14:9: stored into `p` here
                let p = unsafe ffi.ref_ptr(src).cast_ptr.<Int>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:9: stored into `h` here
                h.x = unsafe p.cast()
                ^^^^^^^^^^^^^^^^^^^^^
      test.met:7:5: escapes here
            put(h, &n)
            ^^^^^^^^^^
```

**moving a reference between two structs behind a `noescape` parameter under another type is an error at the call when the target lives longer**

The call of `mix` is an error. The closure moves a reference from one struct
behind `p` to another, and it writes it into `p.a.n`, which is a `U64`. So `a`
holds `&short` after the call, whatever its type says, and `a` outlives
`short`.

```metall module
use std.ffi

struct A { n U64 }
struct B { y &Int }
struct Pair {
    a &mut A
    b &B
}

fun mix(f fun(noescape &mut Pair) void, p &mut Pair) void {
    f(p)
}

fun main() void {
    mut a = A(U64(0))
    {
        mut short = 0
        mut b = B(&short)
        mut p = Pair(&mut a, &b)
        mix(fun(p &mut Pair) void {
            let n = unsafe ffi.ref_ptr_mut(&mut p.a.n).cast_ptr.<&Int>()
            unsafe n.write(p.b.y)
        }, &mut p)
    }
}
```

```error
test.met:18:19: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 0
            mut b = B(&short)
                      ^^^^^^
            mut p = Pair(&mut a, &b)
    trace:
      test.met:18:19: borrowed here
                mut b = B(&short)
                          ^^^^^^
      test.met:18:9: stored into `b` here
                mut b = B(&short)
                ^^^^^^^^^^^^^^^^^
      test.met:19:9: stored into `p` here
                mut p = Pair(&mut a, &b)
                ^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:23:12: passed to `main.mix` here
                }, &mut p)
                   ^^^^^^
      test.met:11:7: passed to a called fun value here
            f(p)
              ^
      test.met:22:20: stored into `n` here
                    unsafe n.write(p.b.y)
                           ^^^^^^^^^^^^^^
      test.met:20:9: escapes here
                mix(fun(p &mut Pair) void {
                ^
                    let n = unsafe ffi.ref_ptr_mut(&mut p.a.n).cast_ptr.<&Int>()
                    unsafe n.write(p.b.y)
                }, &mut p)
                         ^
```

**returning a field is an error after a closure wrote its capture beside the `Int` its parameter points at**

`two.b` cannot be returned. `put` gets a `&mut Int`, which holds no reference.
The three lines of its body step to the field beside `n` and write `r` there.
`Two` has `b` right after `a`, so the call `put(&mut two.a)` makes `two.b`
point at `short`. A store made through a raw pointer is seen like any other.

```metall module
use std.ffi

struct Two {
    a Int
    b &Int
}

fun leak(long &Int) &Int {
    mut two = Two(0, long)
    mut short = 7
    mut r = &short
    mut put = fun[r](n &mut Int) void {
        let beside = ffi.ref_ptr_mut(n).offset(1)
        let slot = unsafe beside.cast_ptr.<&Int>()
        unsafe slot.write(r)
    }
    put(&mut two.a)
    two.b
}

fun main() void {}
```

```error
test.met:11:13: reference escaping its allocation scope (via block result)
        mut short = 7
        mut r = &short
                ^^^^^^
        mut put = fun[r](n &mut Int) void {
    trace:
      test.met:11:13: borrowed here
            mut r = &short
                    ^^^^^^
      test.met:11:5: stored into `r` here
            mut r = &short
            ^^^^^^^^^^^^^^
      test.met:12:15: captured by a closure here
            mut put = fun[r](n &mut Int) void {
                      ^
                let beside = ffi.ref_ptr_mut(n).offset(1)
                let slot = unsafe beside.cast_ptr.<&Int>()
                unsafe slot.write(r)
            }
            ^
      test.met:12:5: stored into `put` here
            mut put = fun[r](n &mut Int) void {
            ^
                let beside = ffi.ref_ptr_mut(n).offset(1)
                let slot = unsafe beside.cast_ptr.<&Int>()
                unsafe slot.write(r)
            }
            ^
      test.met:17:5: passed to a called fun value here
            put(&mut two.a)
            ^^^
      test.met:15:16: stored into `slot` here
                unsafe slot.write(r)
                       ^^^^^^^^^^^^^
      test.met:18:5: escapes here
            two.b
            ^^^^^
```

**returning a field is an error after a fun value wrote what it allocated in a short-lived arena beside the `Int` its parameter points at**

`two.b` cannot be returned. `fill_impl` writes its allocation into the field
beside `n`. `Two` has `b` right after `a`, so the call
`fill(@short, &mut two.a)` makes `two.b` point into `@short`, which dies with
`leak`.

```metall module
use std.ffi

struct Two {
    a Int
    b &Int
}

fun fill_impl(@a Arena, n &mut Int) void {
    let seven &Int = @a.new(7)
    let beside = ffi.ref_ptr_mut(n).offset(1)
    let slot = unsafe beside.cast_ptr.<&Int>()
    unsafe slot.write(seven)
}

fun leak(fill fun(Arena, &mut Int) void, long &Int) &Int {
    mut two = Two(0, long)
    let @short = Arena()
    fill(@short, &mut two.a)
    two.b
}

fun main() void {
    let long = 1
    let r = leak(fill_impl, &long)
    DebugIntern.print_int(r.*)
}
```

```error
test.met:19:5: reference escaping its allocation scope (via block result)
        fill(@short, &mut two.a)
        two.b
        ^^^^^
    }
    test.met:24:13: `main.fill_impl` is handed to `main.leak` here
            let r = leak(fill_impl, &long)
                    ^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:17:18: arena created here
            let @short = Arena()
                         ^^^^^^^
      test.met:17:5: stored into `@short` here
            let @short = Arena()
            ^^^^^^^^^^^^^^^^^^^^
      test.met:18:10: passed to `main.fill_impl` here
            fill(@short, &mut two.a)
                 ^^^^^^
      test.met:9:5: stored into `seven` here
            let seven &Int = @a.new(7)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:12: stored into `slot` here
            unsafe slot.write(seven)
                   ^^^^^^^^^^^^^^^^^
      test.met:19:5: escapes here
            two.b
            ^^^^^
```

**calling a closure that writes a union beside the `Int` its parameter points at is an error while a match arm holds a reference into the union**

`bump(&mut s.n)` is an error. `S` has `u` right after `n`, so the three lines
of the closure step to `s.u` and write a `Str` into it. `i` points into the
`Int` in `s.u` when `bump` overwrites it.

```metall module
use std.ffi

union U = Int | Str

struct S {
    n Int
    u U
}

fun main() void {
    mut s = S(1, 5)
    let bump = fun(n &mut Int) void {
        let beside = ffi.ref_ptr_mut(n).offset(1)
        let u = unsafe beside.cast_ptr.<U>()
        unsafe u.write("gotcha")
    }
    match &mut s.u {
        case Int &mut i: {
            bump(&mut s.n)
            DebugIntern.print_int(i.*)
        }
        case Str: {}
    }
}
```

```error
test.met:19:13: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
            case Int &mut i: {
                bump(&mut s.n)
                ^^^^^^^^^^^^^^
                DebugIntern.print_int(i.*)
```

**calling such a function through a fun value is fine while nothing points into the union**

`bump` is `bump_impl`, which writes the union beside the `Int`. No match arm
holds a reference into `s.u` here.

```metall module
use std.ffi

union U = Int | Str

struct S {
    n Int
    u U
}

fun bump_impl(n &mut Int) void {
    let beside = ffi.ref_ptr_mut(n).offset(1)
    let u = unsafe beside.cast_ptr.<U>()
    unsafe u.write("gotcha")
}

fun main() void {
    mut s = S(1, 5)
    let bump = bump_impl
    bump(&mut s.n)
}
```

```error
```

**a closure may store a `&&mut Int` where a `&&Int` is held**

`o.*` holds a `&&Int` and `a` is a `&&mut Int`. Nothing can be written through
a `&`, so the type checker lets the `&mut Int` behind `a` be read as a `&Int`.
After the call `cell` points at `inner`, and both live in `main`.

```metall module
fun main() void {
    mut x = 7
    let inner = &mut x
    let long = 1
    let r = &long
    mut cell = &r
    let put = fun(o &mut &&Int, a &&mut Int) void { o.* = a }
    put(&mut cell, &inner)
    DebugIntern.print_int(cell.*.*)
}
```

```error
```

**calling such a fun value with a reference to a local `&mut Int` is an error**

`f(out, &inner)` is an error. The closure in `main` stores its second argument
into what the first points at. Then `cell` would point at `inner` after `leak`
has returned.

```metall module
fun leak(f fun(&mut &&Int, &&mut Int) void, out &mut &&Int) void {
    mut x = 7
    let inner = &mut x
    f(out, &inner)
}

fun main() void {
    let long = 1
    let r = &long
    mut cell = &r
    leak(fun(o &mut &&Int, a &&mut Int) void { o.* = a }, &mut cell)
    DebugIntern.print_int(cell.*.*)
}
```

```error
test.met:4:12: reference escaping its allocation scope (via mutation of outer variable)
        let inner = &mut x
        f(out, &inner)
               ^^^^^^
    }
    test.met:11:5: a fun value is handed to `main.leak` here
            leak(fun(o &mut &&Int, a &&mut Int) void { o.* = a }, &mut cell)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:4:12: borrowed here
            f(out, &inner)
                   ^^^^^^
      test.met:4:12: passed to a called fun value here
            f(out, &inner)
                   ^^^^^^
      test.met:11:48: stored into `o` here
            leak(fun(o &mut &&Int, a &&mut Int) void { o.* = a }, &mut cell)
                                                       ^^^^^^^
      test.met:4:5: escapes here
            f(out, &inner)
            ^^^^^^^^^^^^^^
```

**the same call is fine with a closure that only reads its `noescape` parameter**

`f(out, &inner)` compiles. The closure promises that nothing of its second
argument gets out, and it only reads. So `out` does not point at `inner` after
the call.

```metall module
fun show(f fun(&mut &&Int, noescape &&mut Int) void, out &mut &&Int) void {
    mut x = 7
    let inner = &mut x
    f(out, &inner)
}

fun main() void {
    let long = 1
    let r = &long
    mut cell = &r
    show(fun(o &mut &&Int, a noescape &&mut Int) void {
        DebugIntern.print_int(a.*.* + o.*.*.*)
    }, &mut cell)
}
```

```error
```

**a function that stores a `&&mut Int` where a `&&Int` is held may be called through a fun value**

`f` is `put`, so `f(&mut cell, &inner)` stores `&inner` in `cell`. Both live in
`main`.

```metall module
fun put(o &mut &&Int, a &&mut Int) void { o.* = a }

fun main() void {
    mut x = 7
    let inner = &mut x
    let long = 1
    let r = &long
    mut cell = &r
    let f = put
    f(&mut cell, &inner)
    DebugIntern.print_int(cell.*.*)
}
```

```error
```

**a closure may hand back a `&&mut Int` as a `&&Int`**

```metall module
fun main() void {
    mut x = 7
    let inner = &mut x
    let view = fun(a &&mut Int) &&Int { a }
    let got = view(&inner)
    DebugIntern.print_int(got.*.*)
}
```

```error
```

**returning what such a fun value hands back for a local `&mut Int` is an error**

`f(&inner)` as the result of `leak` is an error. The closure in `main` hands
its argument back. Then `got` would point at `inner` after `leak` has
returned.

```metall module
fun leak(f fun(&&mut Int) &&Int) &&Int {
    mut x = 7
    let inner = &mut x
    f(&inner)
}

fun main() void {
    let got = leak(fun(a &&mut Int) &&Int { a })
    DebugIntern.print_int(got.*.*)
}
```

```error
test.met:4:7: reference escaping its allocation scope (via block result)
        let inner = &mut x
        f(&inner)
          ^^^^^^
    }
    test.met:8:15: a fun value is handed to `main.leak` here
            let got = leak(fun(a &&mut Int) &&Int { a })
                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**calling a fun value is an error when it stores a slice of local `&mut Int` as a `[]&Int`**

`f(out, refs[..])` is an error. A `[]&mut Int` may be stored where a `[]&Int`
is held, so `cell` would be a slice of the array `refs` after `leak` has
returned.

```metall module
fun leak(f fun(&mut []&Int, []&mut Int) void, out &mut []&Int) void {
    mut x = 7
    mut y = 8
    let refs = [&mut x, &mut y]
    f(out, refs[..])
}

fun main() void {
    let long = 1
    let plain = [&long]
    mut cell = plain[..]
    leak(fun(o &mut []&Int, a []&mut Int) void { o.* = a }, &mut cell)
    DebugIntern.print_int(cell[1].*)
}
```

```error
test.met:5:12: reference escaping its allocation scope (via mutation of outer variable)
        let refs = [&mut x, &mut y]
        f(out, refs[..])
               ^^^^^^^^
    }
    test.met:12:5: a fun value is handed to `main.leak` here
            leak(fun(o &mut []&Int, a []&mut Int) void { o.* = a }, &mut cell)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:5:12: passed to a called fun value here
            f(out, refs[..])
                   ^^^^^^^^
      test.met:12:50: stored into `o` here
            leak(fun(o &mut []&Int, a []&mut Int) void { o.* = a }, &mut cell)
                                                         ^^^^^^^
      test.met:5:5: escapes here
            f(out, refs[..])
            ^^^^^^^^^^^^^^^^
```

**calling a fun value is an error when it stores a reference to a local `[]mut Int` as a `&[]Int`**

`f(out, &view)` is an error. A `&[]mut Int` may be stored where a `&[]Int` is
held, so `cell` would point at `view` after `leak` has returned.

```metall module
fun leak(f fun(&mut &[]Int, &[]mut Int) void, out &mut &[]Int) void {
    mut nums = [7, 8]
    let view = nums[..]
    f(out, &view)
}

fun main() void {
    let long = [1]
    let plain = long[..]
    mut cell = &plain
    leak(fun(o &mut &[]Int, a &[]mut Int) void { o.* = a }, &mut cell)
    DebugIntern.print_int(cell.*[1])
}
```

```error
test.met:4:12: reference escaping its allocation scope (via mutation of outer variable)
        let view = nums[..]
        f(out, &view)
               ^^^^^
    }
    test.met:11:5: a fun value is handed to `main.leak` here
            leak(fun(o &mut &[]Int, a &[]mut Int) void { o.* = a }, &mut cell)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:4:12: borrowed here
            f(out, &view)
                   ^^^^^
      test.met:4:12: passed to a called fun value here
            f(out, &view)
                   ^^^^^
      test.met:11:50: stored into `o` here
            leak(fun(o &mut &[]Int, a &[]mut Int) void { o.* = a }, &mut cell)
                                                         ^^^^^^^
      test.met:4:5: escapes here
            f(out, &view)
            ^^^^^^^^^^^^^
```

**calling a fun value is an error when it stores a reference to a local subset enum as one to its root**

`f(out, &s)` is an error. `Sub` is a subset of the open enum `Root`, so a
`&Sub` may be stored where a `&Root` is held. Then `cell` would point at `s`
after `leak` has returned.

```metall module
enum Root U32
enum Sub Root = a | b

fun leak(f fun(&mut &Root, &Sub) void, out &mut &Root) void {
    mut s = Sub.b
    f(out, &s)
}

fun main() void {
    mut first = Sub.a
    mut wide Root = first
    mut cell = &wide
    leak(fun(o &mut &Root, a &Sub) void { o.* = a }, &mut cell)
}
```

```error
test.met:6:12: reference escaping its allocation scope (via mutation of outer variable)
        mut s = Sub.b
        f(out, &s)
               ^^
    }
    test.met:13:5: a fun value is handed to `main.leak` here
            leak(fun(o &mut &Root, a &Sub) void { o.* = a }, &mut cell)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:6:12: borrowed here
            f(out, &s)
                   ^^
      test.met:6:12: passed to a called fun value here
            f(out, &s)
                   ^^
      test.met:13:43: stored into `o` here
            leak(fun(o &mut &Root, a &Sub) void { o.* = a }, &mut cell)
                                                  ^^^^^^^
      test.met:6:5: escapes here
            f(out, &s)
            ^^^^^^^^^^
```

**calling a fun value is an error when it stores a reference to a local fun value under a type with fewer promises**

`f(out, &strict)` is an error. A fun value that promises `noescape` may stand
where none is promised, so a `&fun(noescape &Int) Int` may be stored where a
`&fun(&Int) Int` is held. Then `cell` would point at `strict` after `leak` has
returned.

```metall module
fun twice(n noescape &Int) Int { n.* * 2 }
fun same(n &Int) Int { n.* }

fun leak(f fun(&mut &fun(&Int) Int, &fun(noescape &Int) Int) void, out &mut &fun(&Int) Int) void {
    mut strict fun(noescape &Int) Int = twice
    f(out, &strict)
}

fun main() void {
    mut loose fun(&Int) Int = same
    mut cell = &loose
    leak(fun(o &mut &fun(&Int) Int, a &fun(noescape &Int) Int) void { o.* = a }, &mut cell)
    mut n = 21
    let f = cell.*
    DebugIntern.print_int(f(&n))
}
```

```error
test.met:6:12: reference escaping its allocation scope (via mutation of outer variable)
        mut strict fun(noescape &Int) Int = twice
        f(out, &strict)
               ^^^^^^^
    }
    test.met:12:5: `main.same` and a fun value are handed to `main.leak` here
            leak(fun(o &mut &fun(&Int) Int, a &fun(noescape &Int) Int) void { o.* = a }, &mut cell)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:6:12: borrowed here
            f(out, &strict)
                   ^^^^^^^
      test.met:6:12: passed to a called fun value here
            f(out, &strict)
                   ^^^^^^^
      test.met:12:71: stored into `o` here
            leak(fun(o &mut &fun(&Int) Int, a &fun(noescape &Int) Int) void { o.* = a }, &mut cell)
                                                                              ^^^^^^^
      test.met:6:5: escapes here
            f(out, &strict)
            ^^^^^^^^^^^^^^^
```

The self-hosted compiler does not name `main.same`. That is only what `cell` points at before the call.

```error:self-host
test.met:6:12: reference escaping its allocation scope (via mutation of outer variable)
        mut strict fun(noescape &Int) Int = twice
        f(out, &strict)
               ^^^^^^^
    }
    test.met:12:5: a fun value is handed to `main.leak` here
            leak(fun(o &mut &fun(&Int) Int, a &fun(noescape &Int) Int) void { o.* = a }, &mut cell)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:6:12: borrowed here
            f(out, &strict)
                   ^^^^^^^
      test.met:6:12: passed to a called fun value here
            f(out, &strict)
                   ^^^^^^^
      test.met:12:71: stored into `o` here
            leak(fun(o &mut &fun(&Int) Int, a &fun(noescape &Int) Int) void { o.* = a }, &mut cell)
                                                                              ^^^^^^^
      test.met:6:5: escapes here
            f(out, &strict)
            ^^^^^^^^^^^^^^^
```

**calling a fun value is an error when it stores a local `&mut &mut Int` as a `&&Int`**

`f(out, &mut inner)` is an error. The type checker makes that conversion in
two steps, which are the two lines of the closure in `main`.

```metall module
fun leak(f fun(&mut &&Int, &mut &mut Int) void, out &mut &&Int) void {
    mut x = 7
    mut inner = &mut x
    f(out, &mut inner)
}

fun main() void {
    let long = 1
    let r = &long
    mut cell = &r
    leak(fun(o &mut &&Int, a &mut &mut Int) void {
        let b &&mut Int = a
        o.* = b
    }, &mut cell)
    DebugIntern.print_int(cell.*.*)
}
```

```error
test.met:4:12: reference escaping its allocation scope (via mutation of outer variable)
        mut inner = &mut x
        f(out, &mut inner)
               ^^^^^^^^^^
    }
    test.met:11:5: a fun value is handed to `main.leak` here
            leak(fun(o &mut &&Int, a &mut &mut Int) void {
            ^
                let b &&mut Int = a
                o.* = b
            }, &mut cell)
                        ^
    trace:
      test.met:4:12: borrowed here
            f(out, &mut inner)
                   ^^^^^^^^^^
      test.met:4:12: passed to a called fun value here
            f(out, &mut inner)
                   ^^^^^^^^^^
      test.met:12:9: stored into `b` here
                let b &&mut Int = a
                ^^^^^^^^^^^^^^^^^^^
      test.met:13:9: stored into `o` here
                o.* = b
                ^^^^^^^
      test.met:4:5: escapes here
            f(out, &mut inner)
            ^^^^^^^^^^^^^^^^^^
```

**calling a fun value is an error when it stores a reference to a `&mut Int` field of a local struct as a `&&Int`**

`f(out, &h)` is an error. `&h.r` is a `&&mut Int` into `h`, and it may be
stored where a `&&Int` is held. Then `cell` would point into `h` after `leak`
has returned.

```metall module
struct Holder { r &mut Int }

fun leak(f fun(&mut &&Int, &Holder) void, out &mut &&Int) void {
    mut x = 7
    let h = Holder(&mut x)
    f(out, &h)
}

fun main() void {
    let long = 1
    let r = &long
    mut cell = &r
    leak(fun(o &mut &&Int, h &Holder) void { o.* = &h.r }, &mut cell)
    DebugIntern.print_int(cell.*.*)
}
```

```error
test.met:6:12: reference escaping its allocation scope (via mutation of outer variable)
        let h = Holder(&mut x)
        f(out, &h)
               ^^
    }
    test.met:13:5: a fun value is handed to `main.leak` here
            leak(fun(o &mut &&Int, h &Holder) void { o.* = &h.r }, &mut cell)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:6:12: borrowed here
            f(out, &h)
                   ^^
      test.met:6:12: passed to a called fun value here
            f(out, &h)
                   ^^
      test.met:13:52: borrowed here
            leak(fun(o &mut &&Int, h &Holder) void { o.* = &h.r }, &mut cell)
                                                           ^^^^
      test.met:13:46: stored into `o` here
            leak(fun(o &mut &&Int, h &Holder) void { o.* = &h.r }, &mut cell)
                                                     ^^^^^^^^^^
      test.met:6:5: escapes here
            f(out, &h)
            ^^^^^^^^^^
```

**calling a fun value is an error when it stores a reference to an element of a local `[]&mut Int` as a `&&Int`**

`f(out, refs[..])` is an error. `&a[1]` is a `&&mut Int` into the array
`refs`, and it may be stored where a `&&Int` is held.

```metall module
fun leak(f fun(&mut &&Int, []&mut Int) void, out &mut &&Int) void {
    mut x = 7
    mut y = 8
    let refs = [&mut x, &mut y]
    f(out, refs[..])
}

fun main() void {
    let long = 1
    let r = &long
    mut cell = &r
    leak(fun(o &mut &&Int, a []&mut Int) void { o.* = &a[1] }, &mut cell)
    DebugIntern.print_int(cell.*.*)
}
```

```error
test.met:5:12: reference escaping its allocation scope (via mutation of outer variable)
        let refs = [&mut x, &mut y]
        f(out, refs[..])
               ^^^^^^^^
    }
    test.met:12:5: a fun value is handed to `main.leak` here
            leak(fun(o &mut &&Int, a []&mut Int) void { o.* = &a[1] }, &mut cell)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:5:12: passed to a called fun value here
            f(out, refs[..])
                   ^^^^^^^^
      test.met:12:55: borrowed here
            leak(fun(o &mut &&Int, a []&mut Int) void { o.* = &a[1] }, &mut cell)
                                                              ^^^^^
      test.met:12:49: stored into `o` here
            leak(fun(o &mut &&Int, a []&mut Int) void { o.* = &a[1] }, &mut cell)
                                                        ^^^^^^^^^^^
      test.met:5:5: escapes here
            f(out, refs[..])
            ^^^^^^^^^^^^^^^^
```

**calling a fun value is an error when it stores a slice of a local array of `&mut Int` as a `[]&Int`**

`f(out, &refs)` is an error. `a[..]` is a `[]&mut Int` cut from the array
`refs`, and it may be stored where a `[]&Int` is held.

```metall module
fun leak(f fun(&mut []&Int, &[2]&mut Int) void, out &mut []&Int) void {
    mut x = 7
    mut y = 8
    let refs = [&mut x, &mut y]
    f(out, &refs)
}

fun main() void {
    let long = 1
    let plain = [&long]
    mut cell = plain[..]
    leak(fun(o &mut []&Int, a &[2]&mut Int) void { o.* = a[..] }, &mut cell)
    DebugIntern.print_int(cell[1].*)
}
```

```error
test.met:5:12: reference escaping its allocation scope (via mutation of outer variable)
        let refs = [&mut x, &mut y]
        f(out, &refs)
               ^^^^^
    }
    test.met:12:5: a fun value is handed to `main.leak` here
            leak(fun(o &mut []&Int, a &[2]&mut Int) void { o.* = a[..] }, &mut cell)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:5:12: borrowed here
            f(out, &refs)
                   ^^^^^
      test.met:5:12: passed to a called fun value here
            f(out, &refs)
                   ^^^^^
      test.met:12:52: stored into `o` here
            leak(fun(o &mut []&Int, a &[2]&mut Int) void { o.* = a[..] }, &mut cell)
                                                           ^^^^^^^^^^^
      test.met:5:5: escapes here
            f(out, &refs)
            ^^^^^^^^^^^^^
```

**calling a fun value is an error when it stores a local `&&&mut Int` as a `&&&Int`**

`f(out, &outer)` is an error. The `&mut Int` may be read as a `&Int` however
many `&` it sits behind. Then `cell` would point at `outer` after `leak` has
returned.

```metall module
fun leak(f fun(&mut &&&Int, &&&mut Int) void, out &mut &&&Int) void {
    mut x = 7
    let inner = &mut x
    let outer = &inner
    f(out, &outer)
}

fun main() void {
    let long = 1
    let r = &long
    let rr = &r
    mut cell = &rr
    leak(fun(o &mut &&&Int, a &&&mut Int) void { o.* = a }, &mut cell)
    DebugIntern.print_int(cell.*.*.*)
}
```

```error
test.met:5:12: reference escaping its allocation scope (via mutation of outer variable)
        let outer = &inner
        f(out, &outer)
               ^^^^^^
    }
    test.met:13:5: a fun value is handed to `main.leak` here
            leak(fun(o &mut &&&Int, a &&&mut Int) void { o.* = a }, &mut cell)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:5:12: borrowed here
            f(out, &outer)
                   ^^^^^^
      test.met:5:12: passed to a called fun value here
            f(out, &outer)
                   ^^^^^^
      test.met:13:50: stored into `o` here
            leak(fun(o &mut &&&Int, a &&&mut Int) void { o.* = a }, &mut cell)
                                                         ^^^^^^^
      test.met:5:5: escapes here
            f(out, &outer)
            ^^^^^^^^^^^^^^
```

**casting a `&&Int` to a `&&mut Int` through a raw pointer is no lifetime error**

The closure makes a `&&mut Int` out of `a` and stores it in `cell`. Everything
lives in `main`, so no reference outlives what it points at.

```metall module
use std.ffi

fun main() void {
    mut x = 7
    let inner = &mut x
    mut cell = &inner
    let long = 1
    let r = &long
    let put = fun(o &mut &&mut Int, a &&Int) void {
        let p = unsafe ffi.ref_ptr(a).cast_ptr.<&mut Int>()
        o.* = unsafe p.cast()
    }
    put(&mut cell, &r)
    DebugIntern.print_int(cell.*.*)
}
```

```error
```

## `case A &x`: `x` lives only in its arm

`x` from `case A &x` or `case A &mut x` points into the matched value. It is
only good while the arm runs, so it cannot be kept anywhere that outlives the
arm.

**ref binding escapes when it borrows a local union**

```metall
{
    struct A { v Int }
    struct B { v Int }
    union U = A | B
    fun foo() &mut A {
        mut u = U(A(1))
        match &mut u {
            case A &mut x: return x
            case B &mut y: return foo()
        }
    }
}
```

```error
test.met:7:15: reference escaping its allocation scope (via return)
            mut u = U(A(1))
            match &mut u {
                  ^^^^^^
                case A &mut x: return x
    trace:
      test.met:7:15: borrowed here
                match &mut u {
                      ^^^^^^
      test.met:8:28: bound to `x` here
                    case A &mut x: return x
                                   ^^^^^^^^
      test.met:8:35: escapes here
                    case A &mut x: return x
                                          ^
```

**or-pattern ref binding escapes when it borrows a local union**

A `case A or B &mut x` binding aliases the whole matched value, so returning it
escapes the local union just as a single-variant ref binding would.

```metall
{
    struct A { v Int }
    struct B { v Int }
    struct C { v Int }
    union U = A | B | C
    fun foo() &mut U {
        mut u = U(A(1))
        match &mut u {
            case A or B &mut x: return x
            case C &mut y: return foo()
        }
    }
}
```

```error
test.met:8:15: reference escaping its allocation scope (via return)
            mut u = U(A(1))
            match &mut u {
                  ^^^^^^
                case A or B &mut x: return x
    trace:
      test.met:8:15: borrowed here
                match &mut u {
                      ^^^^^^
      test.met:9:33: bound to `x` here
                    case A or B &mut x: return x
                                        ^^^^^^^^
      test.met:9:40: escapes here
                    case A or B &mut x: return x
                                               ^
```

**returning a ref binding escapes even when the union outlives the call**

`x` points at the payload of the `A` variant, not at the whole union, so
returning it escapes even though `u` outlives the call: the caller may re-tag
`u` afterwards and the returned reference would still claim `A`. The `foo(u)`
in the other arm is not a second report: no path through `foo` writes to `u`,
and that holds however many times it calls itself.

```metall
{
    struct A { v Int }
    struct B { v Int }
    union U = A | B
    fun foo(u &mut U) &mut A {
        match u {
            case A &mut x: return x
            case B &mut y: return foo(u)
        }
    }
}
```

```error
test.met:7:35: reference escaping its allocation scope (via return)
            match u {
                case A &mut x: return x
                                      ^
                case B &mut y: return foo(u)
```

**reading through a ref binding stays local**

```metall
{
    struct A { v Int }
    struct B { v Int }
    union U = A | B
    fun sum(u &U) Int {
        match u {
            case A &x: x.v
            case B &y: y.v
        }
    }
}
```

```error
```

**reading enum associated data through a ref binding is valid**

```metall
{
    enum Coin(cents Int) U8 = penny(1) | dime(10)
    fun worth(c &Coin) Int {
        match c {
            case Coin.penny &p: p.cents
            case Coin.dime &d: d.cents
        }
    }
}
```

```error
```

**else ref binding escapes when it borrows a local union**

```metall
{
    struct A { v Int }
    struct B { v Int }
    union U = A | B
    fun foo() &A {
        mut u = U(A(1))
        match &u {
            case B &b: return foo()
            else &a: return a
        }
    }
}
```

```error
test.met:7:15: reference escaping its allocation scope (via return)
            mut u = U(A(1))
            match &u {
                  ^^
                case B &b: return foo()
    trace:
      test.met:7:15: borrowed here
                match &u {
                      ^^
      test.met:9:22: bound to `a` here
                    else &a: return a
                             ^^^^^^^^
      test.met:9:29: escapes here
                    else &a: return a
                                    ^
```

**storing a ref binding into an outer variable escapes**

```metall
{
    struct A { v Int }
    struct B { v Int }
    union U = A | B
    mut sink = A(0)
    mut keep = &mut sink
    {
        mut u = U(A(1))
        match &mut u {
            case A &mut x: keep = x
            case B &mut y: keep = &mut sink
        }
    }
}
```

```error
test.met:9:15: reference escaping its allocation scope (via mutation of outer variable)
            mut u = U(A(1))
            match &mut u {
                  ^^^^^^
                case A &mut x: keep = x
    trace:
      test.met:9:15: borrowed here
                match &mut u {
                      ^^^^^^
      test.met:10:28: bound to `x` here
                    case A &mut x: keep = x
                                   ^^^^^^^^
      test.met:10:28: escapes here
                    case A &mut x: keep = x
                                   ^^^^^^^^
```

**storing a ref binding into a same-scope variable escapes**

A by-reference binding points at the payload of the matched variant, and the
payload is only that variant for as long as the arm runs. Storing the binding
anywhere that outlives the arm lets a later reassignment re-tag the union while
the stored reference still claims the old variant's type.

```metall
{
    union U = Int | Str
    fun confuse() Int {
        let zero = 0
        mut k &Int = &zero
        mut u U = 5
        match &u {
            case Int &i: k = i
            case Str: {}
        }
        u = "gotcha"
        k.*
    }
}
```

```error
test.met:8:26: reference escaping its allocation scope (via mutation of outer variable)
            match &u {
                case Int &i: k = i
                             ^^^^^
                case Str: {}
```

**capturing a ref binding in a closure that outlives the arm escapes**

A closure carries the binding wherever the closure goes, so storing one that
captured a binding outside the arm leaks the binding just as storing the
binding itself would.

```metall
{
    union U = Int | Str
    fun confuse() Int {
        mut zero = 0
        mut u U = 5
        mut read = fun[&zero]() Int { zero.* }
        match &u {
            case Int &i: read = fun[i]() Int { i.* }
            case Str: {}
        }
        u = "gotcha"
        read()
    }
}
```

```error
test.met:8:26: reference escaping its allocation scope (via mutation of outer variable)
            match &u {
                case Int &i: read = fun[i]() Int { i.* }
                             ^^^^^^^^^^^^^^^^^^^^^^^^^^^
                case Str: {}
```

**passing a ref binding into a call is valid**

The callee runs and returns inside the arm, so a binding passed down cannot
outlive the variant it points at. Only storing it out is an escape.

```metall
{
    union U = Int | Str
    fun twice(n &Int) Int {
        n.* + n.*
    }
    fun read() Int {
        mut u U = 5
        match &u {
            case Int &i: twice(i)
            case Str: 0
        }
    }
}
```

```error
```

**storing a ref binding into arm-local storage is valid**

Storage declared inside the arm dies with the arm, so a binding stored into a
local of the arm or into a struct built there is gone before anything can
re-tag the union.

```metall
{
    union U = Int | Str
    struct Box { p &Int }
    fun read() Int {
        mut u U = 5
        match &u {
            case Int &i: {
                mut local = i
                let b = Box(i)
                local.* + b.p.*
            }
            case Str: 0
        }
    }
}
```

```error
```

**mutating in place through a ref binding is valid**

```metall
{
    struct A { v Int }
    struct B { v Int }
    union U = A | B
    fun bump(u &mut U) void {
        match u {
            case A &mut x: x.v = x.v + 1
            case B &mut y: y.v = y.v + 1
        }
    }
}
```

```error
```

## `case A &x`: the matched union cannot be reassigned while `x` is in use

`x` reads the union's bytes as an `A`. Reassigning the union inside the arm
could put another variant there, so every write that may reach the matched
union is reported, whether it is written in the arm or happens in a call.

**reassigning the matched union under a ref binding is reported**

`x` from `case A &mut x` points into the matched union. Reassigning the union
to another variant while `x` is in use would make `x` read the new variant's
bytes as an `A`.

```metall
{
    struct A { v Int }
    struct B { v Int }
    union U = A | B
    fun confuse() Int {
        mut u = U(A(1))
        match &mut u {
            case A &mut x: {
                -- x aliases u's live A payload
                u = U(B(2))   -- evil: re-tag u to a B while x still aliases it
                x.v           -- x would now view B's payload as an A: type confusion
            }
            case B &mut y: y.v
        }
    }
}
```

```error
test.met:10:17: cannot reassign a union whose variant is borrowed by `x` in a by-reference match arm
                    -- x aliases u's live A payload
                    u = U(B(2))   -- evil: re-tag u to a B while x still aliases it
                    ^^^^^^^^^^^
                    x.v           -- x would now view B's payload as an A: type confusion
```

**reassigning the matched union through a call under a ref binding is reported**

A callee taking `&mut U` can re-tag the union just like a direct write, so
passing the matched union to a `&mut` parameter while a by-reference binding is
live is reported too.

```metall
{
    struct A { v Int }
    struct B { v Int }
    union U = A | B
    fun retag(u &mut U) void {
        u.* = U(B(2))
    }
    fun confuse() Int {
        mut u = U(A(1))
        match &mut u {
            case A &mut x: {
                retag(&mut u)   -- re-tags u to a B while x still aliases it
                x.v
            }
            case B &mut y: y.v
        }
    }
}
```

```error
test.met:12:17: cannot reassign a union whose variant is borrowed by `x` in a by-reference match arm
                case A &mut x: {
                    retag(&mut u)   -- re-tags u to a B while x still aliases it
                    ^^^^^^^^^^^^^
                    x.v
```

**a discard assignment under a ref binding is accepted**

`_` names no storage, so a discard cannot re-tag the borrowed union and is not a
reassignment of it.

```metall
{
    union U = Int | Str
    fun read() Int {
        let u U = 5
        match &u {
            case Int &i: {
                _ = i.*
                i.*
            }
            case Str: 0
        }
    }
}
```

```error
```

**reassigning the matched union in an arm guard is reported**

The binding is live while its own guard runs, so re-tagging `u` there leaves
`i` claiming the old variant just as re-tagging in the body would.

```metall
{
    union U = Int | Str
    fun retag(u &mut U) Bool {
        u.* = "gotcha"
        true
    }
    fun confuse() Int {
        mut u U = 5
        match &mut u {
            case Int &mut i if retag(&mut u): i.*
            else: 0
        }
    }
}
```

```error
test.met:10:32: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
            match &mut u {
                case Int &mut i if retag(&mut u): i.*
                                   ^^^^^^^^^^^^^
                else: 0
```

**reassigning the matched union in an arm's `if` is reported even when the arm binds nothing**

When the `if` is false, the union goes on to the next arm for the same
variant, and `case Int &mut i` reads it as an `Int`. So no `if` of a
by-reference match may re-tag the union, whether or not its own arm binds
anything.

```metall
{
    union U = Int | Str
    fun confuse() Int {
        mut u U = 5
        match &mut u {
            case Int if {
                u = "gotcha"
                false
            }: 0
            case Int &mut i: i.*
            case Str: 0
        }
    }
}
```

```error
test.met:7:17: cannot reassign a union in a guard of a by-reference match on it
                case Int if {
                    u = "gotcha"
                    ^^^^^^^^^^^^
                    false
```

**reassigning the matched union through a closure capture under a ref binding is reported**

A closure that captures `&mut u` re-tags `u`'s storage with no argument
involved, so calling it while a by-reference binding is live is reported just
like the direct write.

```metall
{
    union U = Int | Str
    fun confuse() Int {
        mut u U = 5
        let retag = fun[&mut u]() void { u.* = "gotcha" }
        match &mut u {
            case Int &mut i: {
                retag()
                i.*
            }
            case Str: 0
        }
    }
}
```

```error
test.met:8:17: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
                case Int &mut i: {
                    retag()
                    ^^^^^^^
                    i.*
```

**the same holds when a function calls the closure for us, and for a union that holds no reference**

`run` calls `f`, and `f` is `retag`, which captured `&mut u`. A union of an
`Int` and a `Bool` can be reassigned like any other.

```metall
{
    union U = Int | Bool
    fun run(f fun() void) void { f() }
    fun confuse() Int {
        mut u U = 5
        let retag = fun[&mut u]() void { u.* = true }
        match &mut u {
            case Int &mut i: {
                run(retag)
                i.*
            }
            case Bool: 0
        }
    }
}
```

```error
test.met:9:17: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
                case Int &mut i: {
                    run(retag)
                    ^^^^^^^^^^
                    i.*
```

**calling a fun value that reassigns the matched union under a ref binding is reported**

`f` is `reset`, which reassigns the union. `apply` calls it with the matched
union while `i` points into it.

```metall
{
    union U = Int | Str
    fun apply(u &mut U, f fun(&mut U) void) Int {
        match u {
            case Int &mut i: {
                f(u)
                i.*
            }
            case Str: 0
        }
    }
    fun reset(u &mut U) void {
        u.* = "s"
    }
    fun main_() void {
        mut u U = 5
        let n = apply(&mut u, reset)
        DebugIntern.print_int(n)
    }
}
```

```error
test.met:6:17: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
                case Int &mut i: {
                    f(u)
                    ^^^^
                    i.*
    test.met:17:17: `test.__stmt.reset` is handed to `test.__stmt.apply` here
                let n = apply(&mut u, reset)
                        ^^^^^^^^^^^^^^^^^^^^
```

**calling a closure with unrelated captures under a ref binding is valid**

`bump` captures `counter` and nothing that leads to `u`, so calling it cannot
re-tag the union `i` borrows.

```metall
{
    union U = Int | Str
    fun fine() Int {
        mut counter = 0
        mut u U = 5
        let bump = fun[&mut counter]() void { counter.* = counter.* + 1 }
        match &mut u {
            case Int &mut i: {
                bump()
                i.*
            }
            case Str: 0
        }
    }
}
```

```error
```

**calling a closure that re-tags a union in another scope is valid**

What a closure re-tags is what it captured, not the frame its context sits
on. The captured union dies with the inner block and the matched one does
not, so the two are different storage and the call is accepted.

```metall
{
    union U = Int | Str
    fun fine() Int {
        mut u U = 5
        {
            mut v U = 7
            let retag = fun[&mut v]() void { v.* = "gotcha" }
            match &mut u {
                case Int &mut i: {
                    retag()
                    i.*
                }
                case Str: 0
            }
        }
    }
}
```

```error
```

**reassigning the enclosing struct under a ref binding is reported**

Overwriting a struct that holds the matched union by value rewrites the union's
tag, so it is reported like a reassignment of the union itself.

```metall
{
    union U = Int | Str
    struct Holder { u U }
    fun confuse() Int {
        mut h = Holder(5)
        match &mut h.u {
            case Int &mut i: {
                h = Holder("gotcha")
                i.*
            }
            case Str: 0
        }
    }
}
```

```error
test.met:8:17: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
                case Int &mut i: {
                    h = Holder("gotcha")
                    ^^^^^^^^^^^^^^^^^^^^
                    i.*
```

**writing another field of the enclosing struct under a ref binding is valid**

A field write reaches only that field's storage, so writing a field beside the
matched union leaves the tag where it is.

```metall
{
    union U = Int | Str
    struct Holder { u U  n Int }
    fun fine() Int {
        mut h = Holder(5, 1)
        match &mut h.u {
            case Int &mut i: {
                h.n = 9
                i.*
            }
            case Str: 0
        }
    }
}
```

```error
```

**reassigning the enclosing struct through a call under a ref binding is reported**

The callee writes the whole struct through its parameter, so the call reaches
the same storage as the write spelled out in the arm.

```metall
{
    union U = Int | Str
    struct Holder { u U }
    fun reset(h &mut Holder) void {
        h.* = Holder("gotcha")
    }
    fun confuse() Int {
        mut h = Holder(5)
        match &mut h.u {
            case Int &mut i: {
                reset(&mut h)
                i.*
            }
            case Str: 0
        }
    }
}
```

```error
test.met:11:17: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
                case Int &mut i: {
                    reset(&mut h)
                    ^^^^^^^^^^^^^
                    i.*
```

**reassigning through a second aliasing param under a ref binding is reported**

`&mut` is non-exclusive, so two union-reaching reference params may be two
routes to one caller storage. A whole-union write through one while the other
is matched by reference must assume they alias.

```metall
{
    union U = Int | Str
    fun bad(a &mut U, b &mut U) Int {
        match a {
            case Int &mut i: {
                b.* = "gotcha"
                i.*
            }
            case Str: 0
        }
    }
}
```

```error
test.met:6:17: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
                case Int &mut i: {
                    b.* = "gotcha"
                    ^^^^^^^^^^^^^^
                    i.*
```

**calling a fun value that captured the matched union and reassigns it is reported**

The closure captured the very union that `u` leads to, and it reassigns it.
`bad` calls it while `i` points into the union.

```metall
{
    union U = Int | Str
    fun bad(u &mut U, g fun() void) Int {
        match u {
            case Int &mut i: {
                g()
                i.*
            }
            case Str: 0
        }
    }
    fun main_() void {
        mut u U = 5
        let n = bad(&mut u, fun[&mut u]() void { u.* = "s" })
        DebugIntern.print_int(n)
    }
}
```

```error
test.met:6:17: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
                case Int &mut i: {
                    g()
                    ^^^
                    i.*
    test.met:14:17: a fun value is handed to `test.__stmt.bad` here
                let n = bad(&mut u, fun[&mut u]() void { u.* = "s" })
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**reassigning through a closure passed to a wrapper under a ref binding is reported**

`call_it` calls its `fun` parameter, and the closure handed to it captured
`&mut u`, so the call re-tags the union `i` borrows just as calling `retag`
directly would.

```metall
{
    union U = Int | Str
    fun call_it(f fun() void) void {
        f()
    }
    fun confuse() Int {
        mut u U = 5
        let retag = fun[&mut u]() void { u.* = "gotcha" }
        match &mut u {
            case Int &mut i: {
                call_it(retag)
                i.*
            }
            case Str: 0
        }
    }
}
```

```error
test.met:11:17: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
                case Int &mut i: {
                    call_it(retag)
                    ^^^^^^^^^^^^^^
                    i.*
```

**handing a struct that holds `&mut u` to a fun parameter under a ref binding is reported**

`Carrier` holds `&mut u`, and `apply` hands it to its fun parameter, which may
reassign the union through it. A call that could do that while `i` points into
the union is reported.

```metall
{
    union U = Int | Str
    struct Carrier { p &mut U }
    fun retag_via(c Carrier) void {
        c.p.* = "gotcha"
    }
    fun apply(f fun(Carrier) void, c Carrier) void {
        f(c)
    }
    fun confuse() Int {
        mut u U = 5
        let c = Carrier(&mut u)
        match &mut u {
            case Int &mut i: {
                apply(retag_via, c)
                i.*
            }
            case Str: 0
        }
    }
}
```

```error
test.met:15:17: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
                case Int &mut i: {
                    apply(retag_via, c)
                    ^^^^^^^^^^^^^^^^^^^
                    i.*
```

**a call that reassigns another union through a struct field is valid**

`set_deep` writes through `s.p`, which points at `b`, not at `s` itself and not
at the matched `u`. Which storage the write lands in is what decides this:
passing `&mut s` into a call is not by itself a reassignment of anything `i`
borrows.

```metall
{
    union U = Int | Str
    struct Slot { p &mut U }
    fun set_deep(s &mut Slot, v Int) void {
        s.p.* = U(v)
    }
    fun fine() Int {
        mut b U = "x"
        {
            mut u U = 1
            mut s = Slot(&mut b)
            match &mut u {
                case Int &mut i: {
                    set_deep(&mut s, 7)
                    i.*
                }
                case Str: 0
            }
        }
    }
}
```

```error
```

**another union may be reassigned while `x` reads `u`**

`other` is not `u`. Its variant can change while `x` reads `u`'s.

```metall
{
    union U = Int | Bool
    mut u = U(1)
    mut other = U(2)
    match &mut u {
        case Int &mut x: {
            other = U(true)
            x.* = 7
        }
        case Bool: {}
    }
}
```

```error
```

**rewriting another union field of a struct keeps a by-reference arm valid**

```metall
{
    union U = Int | Bool
    struct Two {
        u U
        v U
    }
    mut t = Two(U(1), U(2))
    match &mut t.u {
        case Int &mut i: {
            t.v = U(true)
            i.* = 3
        }
        case Bool: {}
    }
}
```

```error
```

**rewriting the matched union field of a struct does not**

```metall
{
    union U = Int | Bool
    struct Two {
        u U
        v U
    }
    mut t = Two(U(1), U(2))
    match &mut t.u {
        case Int &mut i: {
            t.u = U(true)
            i.* = 3
        }
        case Bool: {}
    }
}
```

```error
test.met:10:13: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
            case Int &mut i: {
                t.u = U(true)
                ^^^^^^^^^^^^^
                i.* = 3
```

**a function rewriting another union field of a struct keeps the arm valid**

```metall
{
    union U = Int | Bool
    struct Two {
        u U
        v U
    }
    fun set_v(t &mut Two) void { t.v = U(true) }
    mut t = Two(U(1), U(2))
    match &mut t.u {
        case Int &mut i: {
            set_v(&mut t)
            i.* = 3
        }
        case Bool: {}
    }
}
```

```error
```

**a function rewriting the matched union field of a struct does not**

```metall
{
    union U = Int | Bool
    struct Two {
        u U
        v U
    }
    fun set_u(t &mut Two) void { t.u = U(true) }
    mut t = Two(U(1), U(2))
    match &mut t.u {
        case Int &mut i: {
            set_u(&mut t)
            i.* = 3
        }
        case Bool: {}
    }
}
```

```error
test.met:11:13: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
            case Int &mut i: {
                set_u(&mut t)
                ^^^^^^^^^^^^^
                i.* = 3
```

**reassigning a union in memory from an extern is an error while a match arm holds a reference into it**

`u.* = U(B(2))` is an error, because `x` still points into the `A` that it
overwrites. How long the memory from `get_union` lives is not known. That `u`
and `x` point into the same memory is known all the same, and the report needs
nothing else.

```metall module
struct A { v Int }
struct B { v Int }
union U = A | B

extern fun get_union() &mut U

fun confuse() Int {
    let u = unsafe get_union()
    match u {
        case A &mut x: {
            u.* = U(B(2))
            x.v
        }
        case B &mut y: y.v
    }
}

fun main() void {
    _ = confuse()
}
```

```error
test.met:11:13: cannot reassign a union whose variant is borrowed by `x` in a by-reference match arm
            case A &mut x: {
                u.* = U(B(2))
                ^^^^^^^^^^^^^
                x.v
```

**calling a function that reassigns a union in memory from an extern is an error while a match arm holds a reference into it**

`retag(u)` is an error. The reassignment happens inside `retag`, and it is
reported at the call in the arm that holds `x`.

```metall module
struct A { v Int }
struct B { v Int }
union U = A | B

extern fun get_union() &mut U

fun retag(u &mut U) void {
    u.* = U(B(2))
}

fun confuse() Int {
    let u = unsafe get_union()
    match u {
        case A &mut x: {
            retag(u)
            x.v
        }
        case B &mut y: y.v
    }
}

fun main() void {
    _ = confuse()
}
```

```error
test.met:15:13: cannot reassign a union whose variant is borrowed by `x` in a by-reference match arm
            case A &mut x: {
                retag(u)
                ^^^^^^^^
                x.v
```

**reassigning memory from an extern is an error while a match arm holds a reference into a union allocated in an arena from an extern**

`other.* = U(B(2))` is an error. `u` was allocated in the arena of the
`Holder` that `holder` handed out. Nothing is known about that arena, so what
is allocated in it is memory from an extern like the `Holder` itself. `other`
is memory from an extern too and may be the same union.

```metall module
struct A { v Int }
struct B { v Int }
union U = A | B

struct Holder {
    @a Arena
    n Int
}

extern fun holder() &Holder
extern fun shared() &mut U

fun main() void {
    let h = unsafe holder()
    let u = h.@a.new(U(A(1)))
    match u {
        case A &mut x: {
            let other = unsafe shared()
            other.* = U(B(2))
            x.v = 3
        }
        case B &mut y: y.v = 4
    }
}
```

```error
test.met:19:13: cannot reassign a union whose variant is borrowed by `x` in a by-reference match arm
                let other = unsafe shared()
                other.* = U(B(2))
                ^^^^^^^^^^^^^^^^^
                x.v = 3
```

**calling a fun value with a raw pointer to a union is an error while a match arm holds a reference into it**

`reset(erased)` is an error. `reset` is `wipe`, which casts `erased` back to a
`PtrMut<U>` and writes a `Str`, while `i` still reads `u` as an `Int`.
`noescape` keeps `wipe` from keeping the pointer. It does not keep `wipe` from
writing through it.

```metall module
use std.ffi
use std.ffi.PtrMut

union U = Int | Str

fun read(reset fun(noescape PtrMut<void>) void) Int {
    mut u U = 5
    let erased = unsafe ffi.ref_ptr_mut(&mut u).cast_ptr.<void>()
    match &mut u {
        case Int &mut i: {
            reset(erased)
            i.*
        }
        case Str: 0
    }
}

fun wipe(erased noescape PtrMut<void>) void {
    let typed = unsafe erased.cast_ptr.<U>()
    unsafe typed.write("gotcha")
}

fun main() void {
    let n = read(wipe)
    DebugIntern.print_int(n)
}
```

```error
test.met:11:13: cannot reassign a union whose variant is borrowed by `i` in a by-reference match arm
            case Int &mut i: {
                reset(erased)
                ^^^^^^^^^^^^^
                i.*
    test.met:24:13: `main.wipe` is handed to `main.read` here
            let n = read(wipe)
                    ^^^^^^^^^^
```

## Format strings

An f-string is a value that keeps what it interpolates until it is printed or
built. It lives in the function that wrote it, like a closure.

**an f-string cannot be returned from the function that wrote it**

```metall module
struct N { v Int }
pub fun N.fmt(n N, sw &mut StrWriter) void {}

fun describe(n N) FStr {
    f"{n}"
}

fun main() void {}
```

```error
test.met:5:5: an f-string cannot outlive the function it is written in (via block result): build a Str from it with .build(@a)
    fun describe(n N) FStr {
        f"{n}"
        ^^^^^^
    }
```

**an f-string written in a loop cannot be kept past the iteration**

```metall module
struct N { v Int }
pub fun N.fmt(n N, sw &mut StrWriter) void {}

fun last(n N) void {
    mut kept = f""
    for i in 0..3 {
        kept = f"{n}"
    }
}

fun main() void {}
```

```error
test.met:7:9: an f-string cannot outlive the loop iteration it is written in (via mutation of outer variable): build a Str from it with .build(@a)
        for i in 0..3 {
            kept = f"{n}"
            ^^^^^^^^^^^^^
        }
```

**an f-string that interpolates nothing may go anywhere**

```metall module
fun plain() FStr {
    f""
}

fun main() void {}
```

```error
```

**an f-string that interpolates a reference cannot outlive what it points at**

```metall module
struct N { v Int }
pub fun N.fmt(n &N, sw &mut StrWriter) void {}

fun inner() void {
    mut kept = f""
    {
        mut n = N(5)
        kept = f"{&n}"
    }
}

fun main() void {}
```

```error
test.met:8:19: reference escaping its allocation scope (via mutation of outer variable)
            mut n = N(5)
            kept = f"{&n}"
                      ^^
        }
```

**a temporary an f-string points at lives as long as the block around the f-string**

`make()` hands back an `N` that has no name. `&make()` puts it into a temporary
of the block `kept` is declared in, so `kept` may be used for the rest of it.

```metall module
struct N { v Int }
pub fun N.fmt(n &N, sw &mut StrWriter) void {}
fun make() N { N(5) }

fun show(sw &mut StrWriter) void {
    let kept = f"{&make()}"
    sw.write(kept)
}

fun main() void {}
```

```error
```

**what an f-string interpolates does not have to outlive where its text goes**

`n` dies with `label`, and the `Str` that `.build(@a)` hands back lives in the
caller's arena. The text is written when it is built, and nothing of `n` stays
in it.

```metall module
struct N { v Int }
pub fun N.fmt(n &N, sw &mut StrWriter) void {}

fun label(@a Arena) Str {
    let n = N(5)
    f"{&n}".build(@a)
}

fun main() void {}
```

```error
```

## Storage created inside a loop

A loop body is checked as if it runs any number of times. Storage created in the
body, an arena or the confined result of a `noescape` call, belongs to the
iteration that created it, so only a copy may be carried out into storage that
outlives the loop.

A closure's captures belong to the iteration too. One literal has one struct of
captures, so the next time round writes over what the last closure captured, and
a closure that is to outlive the iteration has to be boxed.

**a closure kept past the iteration that made it escapes**

Every time round the loop, `fun[i]` writes `i` into the same captures, so the
closure left in `keep` would read whatever the last iteration put there.

```metall module
fun main() void {
    mut keep = fun() Int { 0 }
    mut i = 0
    for {
        if i == 3 {
            break
        }
        keep = fun[i]() Int { i }
        i += 1
    }
    DebugIntern.print_int(keep())
}
```

```error
test.met:8:9: the captures of a closure cannot outlive the iteration they live in (via mutation of outer variable): box the closure with Arena.closure()
            }
            keep = fun[i]() Int { i }
            ^^^^^^^^^^^^^^^^^^^^^^^^^
            i += 1
```

**boxing the closure gives each iteration its own captures**

`@a.closure` allocates the captures in the arena, once per time round, so the
closure left in `keep` keeps what it captured.

```metall module
fun main() void {
    let @a = Arena()
    mut keep = fun() Int { 0 }
    mut i = 0
    for {
        if i == 3 {
            break
        }
        keep = @a.closure(fun[i]() Int { i })
        i += 1
    }
    DebugIntern.print_int(keep())
}
```

```error
```

**a closure used within the iteration that made it is fine**

Nothing holds `add` past the end of the body, so writing over its captures next
time round harms nothing.

```metall module
fun main() void {
    mut total = 0
    mut i = 0
    for {
        if i == 3 {
            break
        }
        let add = fun[i](n Int) Int { n + i }
        total = add(total)
        i += 1
    }
    DebugIntern.print_int(total)
}
```

```error
```

**a value read out of a per-iteration arena may be kept**

`@inner` and the `noescape` reference `peek` hands back both die at the end of
the iteration. `sink` receives `cell.*`, the value read out of `@inner`, not a
reference into it, so nothing outlives its scope however often the body runs.

```metall module
struct Holder { value Int }

fun peek(h &Holder) noescape &Int { &h.value }

fun main() void {
    let @outer = Arena()
    let h = Holder(4)
    mut sink = @outer.new(0)
    mut i = 0
    for {
        if i == 3 {
            break
        }
        let @inner = Arena()
        let cell = @inner.new(peek(&h).*)
        sink = @outer.new(cell.*)
        i += 1
    }
    DebugIntern.print_int(sink.*)
}
```

```error
```

**a reference handed from variable to variable round a loop reaches the outer one**

`&inner` goes into `a` on the first time round, from `a` into `b` on the second,
and from `b` into `sink` on the third. So `sink`, which outlives `inner`, ends
up pointing at it.

```metall
{
    fun f(outer &Int) void {
        mut sink = outer
        {
            mut inner = 1
            mut a = outer
            mut b = outer
            mut i = 0
            for {
                if i == 3 {
                    break
                }
                sink = b
                b = a
                a = &inner
                i += 1
            }
        }
    }
}
```

```error
test.met:15:21: reference escaping its allocation scope (via mutation of outer variable)
                    b = a
                    a = &inner
                        ^^^^^^
                    i += 1
    trace:
      test.met:15:21: borrowed here
                        a = &inner
                            ^^^^^^
      test.met:15:17: stored into `a` here
                        a = &inner
                        ^^^^^^^^^^
      test.met:14:17: stored into `b` here
                        b = a
                        ^^^^^
      test.met:13:17: escapes here
                        sink = b
                        ^^^^^^^^
```

## A struct is told apart by field

What one field of a struct points at says nothing about its other fields. A
struct holding a short-lived reference in one field can still hand out a
long-lived one from another. That holds when the struct is borrowed, copied,
built by a function or passed to one.

**a long-lived field can be read out of a struct that also holds a short-lived one**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        keep = p.a
    }
}
```

```error
```

**the short-lived field of that struct cannot be read out**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        keep = p.b
    }
}
```

```error
test.met:10:29: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let p = Pair(&long, &short)
                                ^^^^^^
            keep = p.b
    trace:
      test.met:10:29: borrowed here
                let p = Pair(&long, &short)
                                    ^^^^^^
      test.met:10:9: stored into `p` here
                let p = Pair(&long, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:9: escapes here
                keep = p.b
                ^^^^^^^^^^
```

**a reference to the struct leads to each field on its own**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        let r = &p
        keep = r.a
    }
}
```

```error
```

**a short-lived field read through a reference to the struct escapes**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        let r = &p
        keep = r.b
    }
}
```

```error
test.met:10:29: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let p = Pair(&long, &short)
                                ^^^^^^
            let r = &p
    trace:
      test.met:10:29: borrowed here
                let p = Pair(&long, &short)
                                    ^^^^^^
      test.met:10:9: stored into `p` here
                let p = Pair(&long, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:9: stored into `r` here
                let r = &p
                ^^^^^^^^^^
      test.met:12:9: escapes here
                keep = r.b
                ^^^^^^^^^^
```

**a copy of a struct keeps its fields apart**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        let q = p
        keep = q.a
    }
}
```

```error
```

**a short-lived field read out of a copy escapes**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        let q = p
        keep = q.b
    }
}
```

```error
test.met:10:29: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let p = Pair(&long, &short)
                                ^^^^^^
            let q = p
    trace:
      test.met:10:29: borrowed here
                let p = Pair(&long, &short)
                                    ^^^^^^
      test.met:10:9: stored into `p` here
                let p = Pair(&long, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:9: stored into `q` here
                let q = p
                ^^^^^^^^^
      test.met:12:9: escapes here
                keep = q.b
                ^^^^^^^^^^
```

**assigning one field leaves the others as they were**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        p.b = &short
        keep = p.a
    }
}
```

```error
```

**a write through a reference to one field leaves the others as they were**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        let pb = &mut p.b
        pb.* = &short
        keep = p.a
    }
}
```

```error
```

**a write through a reference to one field is seen by a read of that field**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        let pb = &mut p.b
        pb.* = &short
        keep = p.b
    }
}
```

```error
test.met:12:16: reference escaping its allocation scope (via mutation of outer variable)
            let pb = &mut p.b
            pb.* = &short
                   ^^^^^^
            keep = p.b
    trace:
      test.met:12:16: borrowed here
                pb.* = &short
                       ^^^^^^
      test.met:12:9: stored into `pb` here
                pb.* = &short
                ^^^^^^^^^^^^^
      test.met:13:9: escapes here
                keep = p.b
                ^^^^^^^^^^
```

**a whole struct stored through a reference lands field by field**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        let r = &mut p
        r.* = Pair(&long, &short)
        keep = p.a
    }
}
```

```error
```

**a short-lived field stored with the whole struct is read back from that field**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        let r = &mut p
        r.* = Pair(&long, &short)
        keep = p.b
    }
}
```

```error
test.met:12:27: reference escaping its allocation scope (via mutation of outer variable)
            let r = &mut p
            r.* = Pair(&long, &short)
                              ^^^^^^
            keep = p.b
    trace:
      test.met:12:27: borrowed here
                r.* = Pair(&long, &short)
                                  ^^^^^^
      test.met:12:9: stored into `r` here
                r.* = Pair(&long, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:9: escapes here
                keep = p.b
                ^^^^^^^^^^
```

**the fields of a struct held by value in another are told apart too**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    struct Outer {
        x Pair
        y Pair
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let o = Outer(Pair(&long, &short), Pair(&short, &long))
        keep = o.x.a
    }
}
```

```error
```

**the same field of the other inner struct is a different field**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    struct Outer {
        x Pair
        y Pair
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let o = Outer(Pair(&long, &long), Pair(&short, &long))
        keep = o.y.a
    }
}
```

```error
test.met:14:48: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let o = Outer(Pair(&long, &long), Pair(&short, &long))
                                                   ^^^^^^
            keep = o.y.a
    trace:
      test.met:14:48: borrowed here
                let o = Outer(Pair(&long, &long), Pair(&short, &long))
                                                       ^^^^^^
      test.met:14:9: stored into `o` here
                let o = Outer(Pair(&long, &long), Pair(&short, &long))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:9: escapes here
                keep = o.y.a
                ^^^^^^^^^^^^
```

**a reference that may point at either inner struct reads the field of both**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    struct Outer {
        x Pair
        y Pair
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let o = Outer(Pair(&long, &long), Pair(&short, &long))
        let px = if long > 0 { &o.x } else { &o.y }
        keep = px.a
    }
}
```

```error
test.met:14:48: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let o = Outer(Pair(&long, &long), Pair(&short, &long))
                                                   ^^^^^^
            let px = if long > 0 { &o.x } else { &o.y }
    trace:
      test.met:14:48: borrowed here
                let o = Outer(Pair(&long, &long), Pair(&short, &long))
                                                       ^^^^^^
      test.met:14:9: stored into `o` here
                let o = Outer(Pair(&long, &long), Pair(&short, &long))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:9: stored into `px` here
                let px = if long > 0 { &o.x } else { &o.y }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:9: escapes here
                keep = px.a
                ^^^^^^^^^^^
```

**branches that agree on which field is short-lived leave the other one free**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = if long > 0 { Pair(&long, &short) } else { Pair(&long, &short) }
        keep = p.a
    }
}
```

```error
```

**a field that is short-lived in one branch is short-lived after the `if`**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = if long > 0 { Pair(&long, &long) } else { Pair(&short, &long) }
        keep = p.a
    }
}
```

```error
test.met:10:64: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let p = if long > 0 { Pair(&long, &long) } else { Pair(&short, &long) }
                                                                   ^^^^^^
            keep = p.a
    trace:
      test.met:10:64: borrowed here
                let p = if long > 0 { Pair(&long, &long) } else { Pair(&short, &long) }
                                                                       ^^^^^^
      test.met:10:9: stored into `p` here
                let p = if long > 0 { Pair(&long, &long) } else { Pair(&short, &long) }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:9: escapes here
                keep = p.a
                ^^^^^^^^^^
```

**a struct cannot leave its block while one of its fields points into it**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    let p = {
        mut short = 2
        Pair(&long, &short)
    }
}
```

```error
test.met:9:21: reference escaping its allocation scope (via block result)
            mut short = 2
            Pair(&long, &short)
                        ^^^^^^
        }
```

**a reference to a field cannot outlive the struct**

The field holds a long-lived reference, but `&p.a` points at the field itself,
which dies with `p`.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &&long
    {
        let p = Pair(&long, &long)
        keep = &p.a
    }
}
```

```error
test.met:10:16: reference escaping its allocation scope (via mutation of outer variable)
            let p = Pair(&long, &long)
            keep = &p.a
                   ^^^^
        }
```

**a function handed a struct returns only the field it reads**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun first(p Pair) &Int { p.a }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        keep = first(p)
    }
}
```

```error
```

**a function handed a struct returns the short-lived field it reads**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun second(p Pair) &Int { p.b }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        keep = second(p)
    }
}
```

```error
test.met:11:29: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let p = Pair(&long, &short)
                                ^^^^^^
            keep = second(p)
    trace:
      test.met:11:29: borrowed here
                let p = Pair(&long, &short)
                                    ^^^^^^
      test.met:11:9: stored into `p` here
                let p = Pair(&long, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:23: passed to `test.__stmt.second` here
                keep = second(p)
                              ^
      test.met:12:16: returned from `test.__stmt.second` here
                keep = second(p)
                       ^^^^^^^^^
      test.met:12:9: escapes here
                keep = second(p)
                ^^^^^^^^^^^^^^^^
```

**a function handed a reference to a struct returns only the field it reads**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun first(p &Pair) &Int { p.a }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        keep = first(&p)
    }
}
```

```error
```

**a function handed a reference to a struct returns the short-lived field it reads**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun second(p &Pair) &Int { p.b }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        keep = second(&p)
    }
}
```

```error
test.met:11:29: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let p = Pair(&long, &short)
                                ^^^^^^
            keep = second(&p)
    trace:
      test.met:11:29: borrowed here
                let p = Pair(&long, &short)
                                    ^^^^^^
      test.met:11:9: stored into `p` here
                let p = Pair(&long, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:23: passed to `test.__stmt.second` here
                keep = second(&p)
                              ^^
      test.met:12:16: returned from `test.__stmt.second` here
                keep = second(&p)
                       ^^^^^^^^^^
      test.met:12:9: escapes here
                keep = second(&p)
                ^^^^^^^^^^^^^^^^^
```

**a struct built by a function keeps the arguments in the fields they went into**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun make(a &Int, b &Int) Pair { Pair(a, b) }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = make(&long, &short)
        keep = p.a
    }
}
```

```error
```

**a short-lived argument is read back from the field it went into**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun make(a &Int, b &Int) Pair { Pair(a, b) }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = make(&long, &short)
        keep = p.b
    }
}
```

```error
test.met:11:29: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let p = make(&long, &short)
                                ^^^^^^
            keep = p.b
    trace:
      test.met:11:29: borrowed here
                let p = make(&long, &short)
                                    ^^^^^^
      test.met:11:29: passed to `test.__stmt.make` here
                let p = make(&long, &short)
                                    ^^^^^^
      test.met:11:17: returned from `test.__stmt.make` here
                let p = make(&long, &short)
                        ^^^^^^^^^^^^^^^^^^^
      test.met:11:9: stored into `p` here
                let p = make(&long, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:9: escapes here
                keep = p.b
                ^^^^^^^^^^
```

**a function writing one field through a reference leaves the others as they were**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun set_b(p &mut Pair, v &Int) void { p.b = v }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        set_b(&mut p, &short)
        keep = p.a
    }
}
```

```error
```

**the field a function wrote holds what the function was given**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun set_b(p &mut Pair, v &Int) void { p.b = v }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        set_b(&mut p, &short)
        keep = p.b
    }
}
```

```error
test.met:12:23: reference escaping its allocation scope (via mutation of outer variable)
            mut p = Pair(&long, &long)
            set_b(&mut p, &short)
                          ^^^^^^
            keep = p.b
    trace:
      test.met:12:23: borrowed here
                set_b(&mut p, &short)
                              ^^^^^^
      test.met:12:23: passed to `test.__stmt.set_b` here
                set_b(&mut p, &short)
                              ^^^^^^
      test.met:6:43: stored into `p` here
            fun set_b(p &mut Pair, v &Int) void { p.b = v }
                                                  ^^^^^^^
      test.met:13:9: escapes here
                keep = p.b
                ^^^^^^^^^^
```

**a function that swaps the fields leaves each holding what the other held**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun swap(p &mut Pair) void {
        let t = p.a
        p.a = p.b
        p.b = t
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &short)
        swap(&mut p)
        keep = p.a
    }
}
```

```error
test.met:15:29: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            mut p = Pair(&long, &short)
                                ^^^^^^
            swap(&mut p)
    trace:
      test.met:15:29: borrowed here
                mut p = Pair(&long, &short)
                                    ^^^^^^
      test.met:15:9: stored into `p` here
                mut p = Pair(&long, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:14: passed to `test.__stmt.swap` here
                swap(&mut p)
                     ^^^^^^
      test.met:8:9: stored into `p` here
                p.a = p.b
                ^^^^^^^^^
      test.met:17:9: escapes here
                keep = p.a
                ^^^^^^^^^^
```

**a function copying a struct through references copies it field by field**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun copy(dst &mut Pair, src &Pair) void { dst.* = src.* }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let src = Pair(&long, &short)
        mut dst = Pair(&long, &long)
        copy(&mut dst, &src)
        keep = dst.a
    }
}
```

```error
```

**a short-lived field copied by a function is read back from that field**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun copy(dst &mut Pair, src &Pair) void { dst.* = src.* }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let src = Pair(&long, &short)
        mut dst = Pair(&long, &long)
        copy(&mut dst, &src)
        keep = dst.b
    }
}
```

```error
test.met:11:31: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let src = Pair(&long, &short)
                                  ^^^^^^
            mut dst = Pair(&long, &long)
    trace:
      test.met:11:31: borrowed here
                let src = Pair(&long, &short)
                                      ^^^^^^
      test.met:11:9: stored into `src` here
                let src = Pair(&long, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:24: passed to `test.__stmt.copy` here
                copy(&mut dst, &src)
                               ^^^^
      test.met:6:47: stored into `dst` here
            fun copy(dst &mut Pair, src &Pair) void { dst.* = src.* }
                                                      ^^^^^^^^^^^^^
      test.met:14:9: escapes here
                keep = dst.b
                ^^^^^^^^^^^^
```

**a function that only passes the struct on returns what the inner function reads**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun first(p &Pair) &Int { p.a }
    fun outer(p &Pair) &Int { first(p) }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        keep = outer(&p)
    }
}
```

```error
```

**a reference to an inner struct names only that one's fields to a function**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    struct Outer {
        x Pair
        y Pair
    }
    fun first(p &Pair) &Int { p.a }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let o = Outer(Pair(&long, &short), Pair(&short, &long))
        keep = first(&o.x)
    }
}
```

```error
```

**a reference to the other inner struct hands the function its short-lived field**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    struct Outer {
        x Pair
        y Pair
    }
    fun first(p &Pair) &Int { p.a }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let o = Outer(Pair(&long, &long), Pair(&short, &long))
        keep = first(&o.y)
    }
}
```

```error
test.met:15:48: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let o = Outer(Pair(&long, &long), Pair(&short, &long))
                                                   ^^^^^^
            keep = first(&o.y)
    trace:
      test.met:15:48: borrowed here
                let o = Outer(Pair(&long, &long), Pair(&short, &long))
                                                       ^^^^^^
      test.met:15:9: stored into `o` here
                let o = Outer(Pair(&long, &long), Pair(&short, &long))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:22: passed to `test.__stmt.first` here
                keep = first(&o.y)
                             ^^^^
      test.met:16:16: returned from `test.__stmt.first` here
                keep = first(&o.y)
                       ^^^^^^^^^^^
      test.met:16:9: escapes here
                keep = first(&o.y)
                ^^^^^^^^^^^^^^^^^^
```

**a struct argument holding a reference to a struct is told apart on both sides**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    struct Wrap {
        p &Pair
        n Int
    }
    fun first(w Wrap) &Int { w.p.a }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        keep = first(Wrap(&p, 1))
    }
}
```

```error
```

**a function handing back the address of a field hands back the struct's own storage**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun addr(p &Pair) &&Int { &p.a }
    mut long = 1
    mut keep = &&long
    {
        let p = Pair(&long, &long)
        keep = addr(&p)
    }
}
```

```error
test.met:11:21: reference escaping its allocation scope (via mutation of outer variable)
            let p = Pair(&long, &long)
            keep = addr(&p)
                        ^^
        }
```

**a noescape reference to a struct may not leave through one of its fields**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun leak(p noescape &Pair) &Int { p.a }
}
```

```error
test.met:6:14: noescape parameter "p" must not escape through the return value
        }
        fun leak(p noescape &Pair) &Int { p.a }
                 ^^^^^^^^^^^^^^^^
    }
```

**two fields that point at the same variable are two ways to that one variable**

Fields are told apart, what they point at is not. Here `a` and `b` both point
at `cell`, so what `both` stores through `a` is what it reads through `b`.

```metall
{
    struct Two {
        a &mut &Int
        b &mut &Int
    }
    fun both(t Two, v &Int) &Int {
        t.a.* = v
        t.b.*
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut cell = &long
        let t = Two(&mut cell, &mut cell)
        keep = both(t, &short)
    }
}
```

```error
test.met:16:24: reference escaping its allocation scope (via mutation of outer variable)
            let t = Two(&mut cell, &mut cell)
            keep = both(t, &short)
                           ^^^^^^
        }
    trace:
      test.met:16:24: borrowed here
                keep = both(t, &short)
                               ^^^^^^
      test.met:16:24: passed to `test.__stmt.both` here
                keep = both(t, &short)
                               ^^^^^^
      test.met:7:9: stored into `t` here
                t.a.* = v
                ^^^^^^^^^
      test.met:15:9: stored into `t` here
                let t = Two(&mut cell, &mut cell)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:21: passed to `test.__stmt.both` here
                keep = both(t, &short)
                            ^
      test.met:16:16: returned from `test.__stmt.both` here
                keep = both(t, &short)
                       ^^^^^^^^^^^^^^^
      test.met:16:9: escapes here
                keep = both(t, &short)
                ^^^^^^^^^^^^^^^^^^^^^^
```

**with the fields pointing at two variables the function returns only what the second holds**

```metall
{
    struct Two {
        a &mut &Int
        b &mut &Int
    }
    fun both(t Two, v &Int) &Int {
        t.a.* = v
        t.b.*
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut cell = &long
        mut other = &long
        let t = Two(&mut cell, &mut other)
        keep = both(t, &short)
    }
}
```

```error
```

**two references to the same struct are two ways to that one struct**

`set_then_read` cannot tell that `x` and `y` are the same `Pair`. The call can,
so the field written through `x` is the field read through `y`.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun set_then_read(x &mut Pair, y &Pair, v &Int) &Int {
        x.a = v
        y.a
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        keep = set_then_read(&mut p, &p, &short)
    }
}
```

```error
test.met:15:42: reference escaping its allocation scope (via mutation of outer variable)
            mut p = Pair(&long, &long)
            keep = set_then_read(&mut p, &p, &short)
                                             ^^^^^^
        }
    trace:
      test.met:15:42: borrowed here
                keep = set_then_read(&mut p, &p, &short)
                                                 ^^^^^^
      test.met:15:42: passed to `test.__stmt.set_then_read` here
                keep = set_then_read(&mut p, &p, &short)
                                                 ^^^^^^
      test.met:7:9: stored into `x` here
                x.a = v
                ^^^^^^^
      test.met:15:38: passed to `test.__stmt.set_then_read` here
                keep = set_then_read(&mut p, &p, &short)
                                             ^^
      test.met:15:16: returned from `test.__stmt.set_then_read` here
                keep = set_then_read(&mut p, &p, &short)
                       ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:15:9: escapes here
                keep = set_then_read(&mut p, &p, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**the field beside the written one is untouched even then**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun set_then_read(x &mut Pair, y &Pair, v &Int) &Int {
        x.a = v
        y.b
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        keep = set_then_read(&mut p, &p, &short)
    }
}
```

```error
```

**a struct captured by reference is one piece to the closure that writes it**

The closure reaches `p` through the `&mut p` it holds in its captures. Behind
two references a struct is one piece, so the write of `r` into `p.b` counts for
`p.a` as well.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        let r = &short
        let f = fun[&mut p, r]() void { p.b = r }
        f()
        keep = p.a
    }
}
```

```error
test.met:11:17: reference escaping its allocation scope (via mutation of outer variable)
            mut p = Pair(&long, &long)
            let r = &short
                    ^^^^^^
            let f = fun[&mut p, r]() void { p.b = r }
    trace:
      test.met:11:17: borrowed here
                let r = &short
                        ^^^^^^
      test.met:11:9: stored into `r` here
                let r = &short
                ^^^^^^^^^^^^^^
      test.met:12:17: captured by a closure here
                let f = fun[&mut p, r]() void { p.b = r }
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:41: stored into `p` here
                let f = fun[&mut p, r]() void { p.b = r }
                                                ^^^^^^^
      test.met:14:9: escapes here
                keep = p.a
                ^^^^^^^^^^
```

**the field a closure wrote holds what the closure captured**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        mut p = Pair(&long, &long)
        let r = &short
        let f = fun[&mut p, r]() void { p.b = r }
        f()
        keep = p.b
    }
}
```

```error
test.met:11:17: reference escaping its allocation scope (via mutation of outer variable)
            mut p = Pair(&long, &long)
            let r = &short
                    ^^^^^^
            let f = fun[&mut p, r]() void { p.b = r }
    trace:
      test.met:11:17: borrowed here
                let r = &short
                        ^^^^^^
      test.met:11:9: stored into `r` here
                let r = &short
                ^^^^^^^^^^^^^^
      test.met:12:17: captured by a closure here
                let f = fun[&mut p, r]() void { p.b = r }
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:41: stored into `p` here
                let f = fun[&mut p, r]() void { p.b = r }
                                                ^^^^^^^
      test.met:14:9: escapes here
                keep = p.b
                ^^^^^^^^^^
```

**a call through a fun value hands back the field that its closure hands back**

`f` hands back `p.a`, which is `&long`. The short-lived `p.b` stays where it
is, so `keep` may hold the result.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        let f = fun[p]() &Int { p.a }
        keep = f()
    }
}
```

```error
```

**a struct in an arena is told apart by field too**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let @a = Arena()
        let h = @a.new.<Pair>(Pair(&long, &short))
        keep = h.a
    }
}
```

```error
```

**the short-lived field of a struct in an arena cannot be read out**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let @a = Arena()
        let h = @a.new.<Pair>(Pair(&long, &short))
        keep = h.b
    }
}
```

```error
test.met:11:43: reference escaping its allocation scope (via mutation of outer variable)
            let @a = Arena()
            let h = @a.new.<Pair>(Pair(&long, &short))
                                              ^^^^^^
            keep = h.b
    trace:
      test.met:11:43: borrowed here
                let h = @a.new.<Pair>(Pair(&long, &short))
                                                  ^^^^^^
      test.met:11:17: stored into an arena allocation here
                let h = @a.new.<Pair>(Pair(&long, &short))
                        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:10:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:11:9: stored into `h` here
                let h = @a.new.<Pair>(Pair(&long, &short))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:9: escapes here
                keep = h.b
                ^^^^^^^^^^
```

**a function moving a pointer from one field's target to another's is seen by the caller**

`f` makes what `p.a` points at hold what `p.b` points at. After the call `long`
holds `&x`.

```metall module
struct P {
    a &mut &Int
    b &&Int
}

fun f(p &mut P) void {
    p.a.* = p.b.*
}

fun main() void {
    mut zero = 0
    mut long = &zero
    {
        mut x = 5
        mut rx = &x
        mut pr = P(&mut long, &rx)
        f(&mut pr)
    }
}
```

```error
test.met:15:18: reference escaping its allocation scope (via mutation of outer variable)
            mut x = 5
            mut rx = &x
                     ^^
            mut pr = P(&mut long, &rx)
    trace:
      test.met:15:18: borrowed here
                mut rx = &x
                         ^^
      test.met:15:9: stored into `rx` here
                mut rx = &x
                ^^^^^^^^^^^
      test.met:16:9: stored into `pr` here
                mut pr = P(&mut long, &rx)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:17:11: passed to `main.f` here
                f(&mut pr)
                  ^^^^^^^
      test.met:7:5: stored into `p` here
            p.a.* = p.b.*
            ^^^^^^^^^^^^^
      test.met:17:9: escapes here
                f(&mut pr)
                ^^^^^^^^^^
```

## When a struct is one piece

**a struct behind two references is one piece to the function called**

A function tells the fields of an argument apart up to the first reference it
leads through. Behind a second one the struct is one piece, so this is
rejected although `p.a` is long-lived.

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    fun first(p &&Pair) &Int { p.*.a }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let p = Pair(&long, &short)
        let r = &p
        keep = first(&r)
    }
}
```

```error
test.met:11:29: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let p = Pair(&long, &short)
                                ^^^^^^
            let r = &p
    trace:
      test.met:11:29: borrowed here
                let p = Pair(&long, &short)
                                    ^^^^^^
      test.met:11:9: stored into `p` here
                let p = Pair(&long, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:9: stored into `r` here
                let r = &p
                ^^^^^^^^^^
      test.met:13:22: passed to `test.__stmt.first` here
                keep = first(&r)
                             ^^
      test.met:13:16: returned from `test.__stmt.first` here
                keep = first(&r)
                       ^^^^^^^^^
      test.met:13:9: escapes here
                keep = first(&r)
                ^^^^^^^^^^^^^^^^
```

**a struct inside a union is one piece**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    union U = Pair | Int
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let u = U(Pair(&long, &short))
        match u {
            case Pair q: keep = q.a
            case Int: {}
        }
    }
}
```

```error
test.met:11:31: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let u = U(Pair(&long, &short))
                                  ^^^^^^
            match u {
    trace:
      test.met:11:31: borrowed here
                let u = U(Pair(&long, &short))
                                      ^^^^^^
      test.met:11:19: wrapped into a union here
                let u = U(Pair(&long, &short))
                          ^^^^^^^^^^^^^^^^^^^
      test.met:11:9: stored into `u` here
                let u = U(Pair(&long, &short))
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:26: bound to `q` here
                    case Pair q: keep = q.a
                                 ^^^^^^^^^^
      test.met:13:26: escapes here
                    case Pair q: keep = q.a
                                 ^^^^^^^^^^
```

The self-hosted compiler tells the fields of the `Pair` apart. `q.a` refers to `long`, which lives as long as `keep`.

```error:self-host
```

**a struct inside an array is one piece**

```metall
{
    struct Pair {
        a &Int
        b &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let arr = [Pair(&long, &short)]
        keep = arr[0].a
    }
}
```

```error
test.met:10:32: reference escaping its allocation scope (via mutation of outer variable)
            mut short = 2
            let arr = [Pair(&long, &short)]
                                   ^^^^^^
            keep = arr[0].a
    trace:
      test.met:10:32: borrowed here
                let arr = [Pair(&long, &short)]
                                       ^^^^^^
      test.met:10:9: stored into `arr` here
                let arr = [Pair(&long, &short)]
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:9: escapes here
                keep = arr[0].a
                ^^^^^^^^^^^^^^^
```

The self-hosted compiler tells the fields of the `Pair` apart. The field `a` of every element refers to `long`, which
lives as long as `keep`.

```error:self-host
```

**a raw pointer made from one field can be moved to the field beside it**

A raw pointer does not say which field it points at, so the struct it was made
into is one piece.

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

fun leak(long &Int) &Int {
    mut short = 2
    let p = Pair(long, &short)
    let raw = ffi.ref_ptr.<&Int>(&p.a)
    let beside = raw.offset(1)
    unsafe beside.read()
}

fun main() void {
    mut long = 1
    _ = leak(&long)
}
```

```error
test.met:10:24: reference escaping its allocation scope (via block result)
        mut short = 2
        let p = Pair(long, &short)
                           ^^^^^^
        let raw = ffi.ref_ptr.<&Int>(&p.a)
    trace:
      test.met:10:24: borrowed here
            let p = Pair(long, &short)
                               ^^^^^^
      test.met:10:5: stored into `p` here
            let p = Pair(long, &short)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:5: stored into `raw` here
            let raw = ffi.ref_ptr.<&Int>(&p.a)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:5: stored into `beside` here
            let beside = raw.offset(1)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:13:12: escapes here
            unsafe beside.read()
                   ^^^^^^^^^^^^^
```

**a raw pointer cast to another struct reads the fields by position**

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

struct Riap {
    b &Int
    a &Int
}

fun leak(long &Int) &Int {
    mut short = 2
    let p = Pair(long, &short)
    let raw = ffi.ref_ptr.<Pair>(&p)
    let other = unsafe raw.cast_ptr.<Riap>()
    let q = unsafe other.cast()
    q.b
}

fun main() void {
    mut long = 1
    _ = leak(&long)
}
```

```error
test.met:15:24: reference escaping its allocation scope (via block result)
        mut short = 2
        let p = Pair(long, &short)
                           ^^^^^^
        let raw = ffi.ref_ptr.<Pair>(&p)
    trace:
      test.met:15:24: borrowed here
            let p = Pair(long, &short)
                               ^^^^^^
      test.met:15:5: stored into `p` here
            let p = Pair(long, &short)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:5: stored into `raw` here
            let raw = ffi.ref_ptr.<Pair>(&p)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:17:5: stored into `other` here
            let other = unsafe raw.cast_ptr.<Riap>()
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:18:5: stored into `q` here
            let q = unsafe other.cast()
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:19:5: escapes here
            q.b
            ^^^
```

**a function that moves a raw pointer over its parameter reaches every field**

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

fun walk(p &Pair) &Int {
    let raw = ffi.ref_ptr.<Pair>(p)
    let first = unsafe raw.cast_ptr.<&Int>()
    let second = first.offset(1)
    unsafe second.read()
}

fun leak(long &Int) &Int {
    mut short = 2
    let p = Pair(long, &short)
    walk(&p)
}

fun main() void {
    mut long = 1
    _ = leak(&long)
}
```

```error
test.met:17:24: reference escaping its allocation scope (via block result)
        mut short = 2
        let p = Pair(long, &short)
                           ^^^^^^
        walk(&p)
    trace:
      test.met:17:24: borrowed here
            let p = Pair(long, &short)
                               ^^^^^^
      test.met:17:5: stored into `p` here
            let p = Pair(long, &short)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:18:10: passed to `main.walk` here
            walk(&p)
                 ^^
      test.met:18:5: returned from `main.walk` here
            walk(&p)
            ^^^^^^^^
      test.met:18:5: escapes here
            walk(&p)
            ^^^^^^^^
```

**a struct a raw pointer was made into is one piece for every later read**

Nothing reads through the raw pointer here. Making it is enough, because the
analysis does not follow the order of statements.

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

fun leak(long &Int) &Int {
    let short = 2
    let p = Pair(long, &short)
    let raw = ffi.ref_ptr.<Pair>(&p)
    p.a
}

fun main() void {
    let long = 1
    _ = leak(&long)
}
```

```error
test.met:10:24: reference escaping its allocation scope (via block result)
        let short = 2
        let p = Pair(long, &short)
                           ^^^^^^
        let raw = ffi.ref_ptr.<Pair>(&p)
    trace:
      test.met:10:24: borrowed here
            let p = Pair(long, &short)
                               ^^^^^^
      test.met:10:5: stored into `p` here
            let p = Pair(long, &short)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:12:5: escapes here
            p.a
            ^^^
```

Nothing moves `raw` to another field, so the self-hosted compiler still tells `p.a` and `p.b` apart.

```error:self-host
```

**keeping what one field holds is fine after the address of a slice into that field was read**

A raw pointer into `p.a` could be moved to `p.b`, and then `keep` might hold
`&short`. `as_u64()` turns the pointer into a number right away, and a number
cannot become a pointer again. So `keep` only holds `&long`.

```metall module
use std.ffi

struct Pair {
    a [1]&Int
    b &Int
}

fun main() void {
    let long = 1
    mut keep = &long
    {
        let short = 2
        let p = Pair([&long], &short)
        _ = ffi.slice_ptr(p.a[..]).as_u64()
        keep = p.a[0]
    }
}
```

**a raw pointer to a closure does not mix up its captures**

The captures are three variables, and no program can name their order. So a raw
pointer to them is no reason to believe that `last` might get `short`.

```metall module
use std.ffi

fun remember(long &Int) void {
    mut last = long
    {
        let n = 2
        let short = &n
        let f = fun[&mut last, long, short]() void {
            _ = short
            last.* = long
        }
        _ = ffi.fun_ptr(f)
        f()
    }
}

fun main() void {
    let long = 1
    remember(&long)
}
```

```error
```

**returning what a raw pointer reads from a captured struct is an error when the field beside it points at a local**

The raw pointer is made from `p.a` and moved to `p.b`, which points at `short`.

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

fun leak(long &Int) &Int {
    mut short = 2
    let p = Pair(long, &short)
    let f = fun[p]() &Int {
        let raw = ffi.ref_ptr.<&Int>(&p.a)
        let beside = raw.offset(1)
        unsafe beside.read()
    }
    f()
}

fun main() void {
    mut long = 1
    _ = leak(&long)
}
```

```error
test.met:10:24: reference escaping its allocation scope (via block result)
        mut short = 2
        let p = Pair(long, &short)
                           ^^^^^^
        let f = fun[p]() &Int {
    trace:
      test.met:10:24: borrowed here
            let p = Pair(long, &short)
                               ^^^^^^
      test.met:10:5: stored into `p` here
            let p = Pair(long, &short)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:13: captured by a closure here
            let f = fun[p]() &Int {
                    ^
                let raw = ffi.ref_ptr.<&Int>(&p.a)
                let beside = raw.offset(1)
                unsafe beside.read()
            }
            ^
      test.met:11:5: stored into `f` here
            let f = fun[p]() &Int {
            ^
                let raw = ffi.ref_ptr.<&Int>(&p.a)
                let beside = raw.offset(1)
                unsafe beside.read()
            }
            ^
      test.met:16:5: passed to a called fun value here
            f()
            ^
      test.met:16:5: returned by a called fun value here
            f()
            ^^^
      test.met:16:5: escapes here
            f()
            ^^^
```

**a function handed a reference to one field can move a raw pointer to the field beside it**

The call hands over `p.a` only, but `beside` makes a raw pointer of it, and
that can be moved anywhere in `p`. So `p` is one piece from the call on.

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

fun beside(q &&Int) &Int {
    let raw = ffi.ref_ptr.<&Int>(q)
    let next = raw.offset(1)
    unsafe next.read()
}

fun leak(long &Int) &Int {
    mut short = 2
    let p = Pair(long, &short)
    beside(&p.a)
}

fun main() void {
    mut long = 1
    _ = leak(&long)
}
```

```error
test.met:16:24: reference escaping its allocation scope (via block result)
        mut short = 2
        let p = Pair(long, &short)
                           ^^^^^^
        beside(&p.a)
    trace:
      test.met:16:24: borrowed here
            let p = Pair(long, &short)
                               ^^^^^^
      test.met:16:5: stored into `p` here
            let p = Pair(long, &short)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:17:12: passed to `main.beside` here
            beside(&p.a)
                   ^^^^
      test.met:17:5: returned from `main.beside` here
            beside(&p.a)
            ^^^^^^^^^^^^
      test.met:17:5: escapes here
            beside(&p.a)
            ^^^^^^^^^^^^
```

**the same holds when the raw pointer is made two calls down**

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

fun beside(q &&Int) &Int {
    let raw = ffi.ref_ptr.<&Int>(q)
    let next = raw.offset(1)
    unsafe next.read()
}

fun pass_on(q &&Int) &Int { beside(q) }

fun leak(long &Int) &Int {
    mut short = 2
    let p = Pair(long, &short)
    pass_on(&p.a)
}

fun main() void {
    mut long = 1
    _ = leak(&long)
}
```

```error
test.met:18:24: reference escaping its allocation scope (via block result)
        mut short = 2
        let p = Pair(long, &short)
                           ^^^^^^
        pass_on(&p.a)
    trace:
      test.met:18:24: borrowed here
            let p = Pair(long, &short)
                               ^^^^^^
      test.met:18:5: stored into `p` here
            let p = Pair(long, &short)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:19:13: passed to `main.pass_on` here
            pass_on(&p.a)
                    ^^^^
      test.met:19:5: returned from `main.pass_on` here
            pass_on(&p.a)
            ^^^^^^^^^^^^^
      test.met:19:5: escapes here
            pass_on(&p.a)
            ^^^^^^^^^^^^^
```

**a function handing back a reference cast to another struct makes the caller's struct one piece**

`q.p.a` reads where `o.x.b` lives, which only the layout of the two structs
says.

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

struct Outer {
    x Pair
    y Pair
}

struct Other {
    n &Int
    p Pair
    m &Int
}

fun pun(o &Outer) &Other {
    let raw = ffi.ref_ptr.<Outer>(o)
    let other = unsafe raw.cast_ptr.<Other>()
    unsafe other.cast()
}

fun leak(long &Int) &Int {
    mut short = 2
    let o = Outer(Pair(long, &short), Pair(long, long))
    let q = pun(&o)
    q.p.a
}

fun main() void {
    mut long = 1
    _ = leak(&long)
}
```

```error
test.met:27:30: reference escaping its allocation scope (via block result)
        mut short = 2
        let o = Outer(Pair(long, &short), Pair(long, long))
                                 ^^^^^^
        let q = pun(&o)
    trace:
      test.met:27:30: borrowed here
            let o = Outer(Pair(long, &short), Pair(long, long))
                                     ^^^^^^
      test.met:27:5: stored into `o` here
            let o = Outer(Pair(long, &short), Pair(long, long))
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:28:17: passed to `main.pun` here
            let q = pun(&o)
                        ^^
      test.met:28:13: returned from `main.pun` here
            let q = pun(&o)
                    ^^^^^^^
      test.met:28:5: stored into `q` here
            let q = pun(&o)
            ^^^^^^^^^^^^^^^
      test.met:29:5: escapes here
            q.p.a
            ^^^^^
```

**a closure making a raw pointer into a captured struct makes it one piece where the closure is written**

`pun()` hands back the captured `o` as an `Other`, so `q.p.a` is `o.x.b`, which
is `&short`.

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

struct Outer {
    x Pair
    y Pair
}

struct Other {
    n &Int
    p Pair
    m &Int
}

fun leak(long &Int) &Int {
    mut short = 2
    let o = Outer(Pair(long, &short), Pair(long, long))
    let pun = fun[&o]() &Other {
        let raw = ffi.ref_ptr.<Outer>(o)
        let other = unsafe raw.cast_ptr.<Other>()
        unsafe other.cast()
    }
    let q = pun()
    q.p.a
}

fun main() void {
    mut long = 1
    _ = leak(&long)
}
```

```error
test.met:21:30: reference escaping its allocation scope (via block result)
        mut short = 2
        let o = Outer(Pair(long, &short), Pair(long, long))
                                 ^^^^^^
        let pun = fun[&o]() &Other {
    trace:
      test.met:21:30: borrowed here
            let o = Outer(Pair(long, &short), Pair(long, long))
                                     ^^^^^^
      test.met:21:5: stored into `o` here
            let o = Outer(Pair(long, &short), Pair(long, long))
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:22:15: captured by a closure here
            let pun = fun[&o]() &Other {
                      ^
                let raw = ffi.ref_ptr.<Outer>(o)
                let other = unsafe raw.cast_ptr.<Other>()
                unsafe other.cast()
            }
            ^
      test.met:22:5: stored into `pun` here
            let pun = fun[&o]() &Other {
            ^
                let raw = ffi.ref_ptr.<Outer>(o)
                let other = unsafe raw.cast_ptr.<Other>()
                unsafe other.cast()
            }
            ^
      test.met:27:13: passed to a called fun value here
            let q = pun()
                    ^^^
      test.met:27:13: returned by a called fun value here
            let q = pun()
                    ^^^^^
      test.met:27:5: stored into `q` here
            let q = pun()
            ^^^^^^^^^^^^^
      test.met:28:5: escapes here
            q.p.a
            ^^^^^
```

**a fun value handed a reference to one field hands back what the field beside it holds when it steps there**

`f` is `beside`, which moves a raw pointer from `p.a` to `p.b` and hands back
what it finds there. That is `&short`.

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

fun leak(long &Int, f fun(&&Int) &Int) &Int {
    mut short = 2
    let p = Pair(long, &short)
    f(&p.a)
}

fun beside(a &&Int) &Int {
    let next = ffi.ref_ptr(a).offset(1)
    let b = unsafe next.cast()
    b.*
}

fun main() void {
    mut long = 1
    let r = leak(&long, beside)
    DebugIntern.print_int(r.*)
}
```

```error
test.met:10:24: reference escaping its allocation scope (via block result)
        mut short = 2
        let p = Pair(long, &short)
                           ^^^^^^
        f(&p.a)
    test.met:22:13: `main.beside` is handed to `main.leak` here
            let r = leak(&long, beside)
                    ^^^^^^^^^^^^^^^^^^^
    trace:
      test.met:10:24: borrowed here
            let p = Pair(long, &short)
                               ^^^^^^
      test.met:10:5: stored into `p` here
            let p = Pair(long, &short)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:7: passed to `main.beside` here
            f(&p.a)
              ^^^^
      test.met:11:5: returned from `main.beside` here
            f(&p.a)
            ^^^^^^^
      test.met:11:5: escapes here
            f(&p.a)
            ^^^^^^^
```

**returning the field beside is fine after a fun value wrote into the one field it was handed**

`p.b` can be returned. `fill` is `put`, which writes `&short` into `p.a` and
nowhere else. So `p.b` still holds `long`.

```metall module
struct Pair {
    a &Int
    b &Int
}

fun put(dst &mut &Int, src &Int) void {
    dst.* = src
}

fun keep(fill fun(&mut &Int, &Int) void, long &Int) &Int {
    let short = 2
    mut p = Pair(long, long)
    fill(&mut p.a, &short)
    p.b
}

fun main() void {
    let long = 1
    let r = keep(put, &long)
    DebugIntern.print_int(r.*)
}
```

```error
```

**a raw pointer into what a field points at leaves the struct told apart**

`peek` makes its raw pointer of the `Int` that `p.a` points at, not of `p`.

```metall module
use std.ffi

struct Pair {
    a &Int
    b &Int
}

fun peek(p &Pair) Int {
    let raw = ffi.ref_ptr.<Int>(p.a)
    unsafe raw.read()
}

fun keep_long(long &Int) &Int {
    let short = 2
    let p = Pair(long, &short)
    if peek(&p) > 0 {
        return p.a
    }
    long
}

fun main() void {
    let long = 1
    _ = keep_long(&long)
}
```

```error
```

**an allocation through a handle read back from a raw pointer may outlive a variable beside the handle**

`back.@a.new(7)` may leave the block. `back` is `h` read through a raw
pointer, and `h` is one piece from then on. So `back.@a` may be anything `h`
points at: the arena `@long` or `short`. Only an arena takes an allocation, so
the `7` lives in `@long` and nowhere in `short`. A report here would say that
the allocation dies with `short`.

```metall module
use std.ffi

struct Holder {
    @a Arena
    n &Int
}

fun main() void {
    let @long = Arena()
    let p = {
        let short = 5
        let h = Holder(@long, &short)
        let erased = unsafe ffi.ref_ptr(&h).cast_ptr.<void>()
        let typed = unsafe erased.cast_ptr.<Holder>()
        let back = unsafe typed.cast()
        back.@a.new(7)
    }
    DebugIntern.print_int(p.*)
}
```

```error
```

**storing such an allocation in a struct that outlives the arena is an error**

`back.sink.r = back.@a.new(5)` is an error. The `5` lives in `@short`, which
is the only arena `log` points at. `sink` outlives `@short` and cannot point
there.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Sink { r &Int }
struct Log {
    @a Arena
    sink &mut Sink
}

fun main() void {
    let zero = 0
    mut sink = Sink(&zero)
    {
        let @short = Arena()
        mut log = Log(@short, &mut sink)
        let erased = unsafe ffi.ref_ptr_mut(&mut log).cast_ptr.<void>()
        let typed = unsafe erased.cast_ptr.<Log>()
        let back = unsafe typed.cast()
        back.sink.r = back.@a.new(5)
    }
}
```

```error
test.met:19:9: reference escaping its allocation scope (via mutation of outer variable)
            let back = unsafe typed.cast()
            back.sink.r = back.@a.new(5)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
        }
    trace:
      test.met:14:22: arena created here
                let @short = Arena()
                             ^^^^^^^
      test.met:14:9: stored into `@short` here
                let @short = Arena()
                ^^^^^^^^^^^^^^^^^^^^
      test.met:15:9: stored into `log` here
                mut log = Log(@short, &mut sink)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:16:9: stored into `erased` here
                let erased = unsafe ffi.ref_ptr_mut(&mut log).cast_ptr.<void>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:17:9: stored into `typed` here
                let typed = unsafe erased.cast_ptr.<Log>()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:18:9: stored into `back` here
                let back = unsafe typed.cast()
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:19:9: escapes here
                back.sink.r = back.@a.new(5)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**calling a function that allocates in an arena behind a raw pointer is an error when its argument dies before the arena**

`add(erased, &short)` is an error. `add` reads the handle `log.@a` behind
`erased`, allocates a `Box` there and puts `x` into it. For `main` that handle
is `@long`, and `short` dies before `@long`.

```metall module
use std.ffi
use std.ffi.PtrMut

struct Box { r &Int }
struct Keep { b &Box }
struct Log {
    @a Arena
    keep &mut Keep
}

fun add(erased PtrMut<void>, x &Int) void {
    let typed = unsafe erased.cast_ptr.<Log>()
    let log = unsafe typed.cast()
    log.keep.b = log.@a.new(Box(x))
}

fun main() void {
    let @long = Arena()
    mut zero = 0
    let first = @long.new(Box(&zero))
    mut keep = Keep(first)
    {
        mut short = 7
        mut log = Log(@long, &mut keep)
        let erased = unsafe ffi.ref_ptr_mut(&mut log).cast_ptr.<void>()
        add(erased, &short)
    }
}
```

```error
test.met:26:21: reference escaping its allocation scope (via mutation of outer variable)
            let erased = unsafe ffi.ref_ptr_mut(&mut log).cast_ptr.<void>()
            add(erased, &short)
                        ^^^^^^
        }
    trace:
      test.met:26:21: borrowed here
                add(erased, &short)
                            ^^^^^^
      test.met:26:21: passed to `main.add` here
                add(erased, &short)
                            ^^^^^^
      test.met:14:18: stored into an arena allocation here
            log.keep.b = log.@a.new(Box(x))
                         ^^^^^^^^^^^^^^^^^^
      test.met:26:9: escapes here
                add(erased, &short)
                ^^^^^^^^^^^^^^^^^^^
```

## A function handed a struct that lives in an arena

A function can move a pointer from one field of a struct to another. When the
struct lives in an arena, that writes the arena and nothing else.

**a list of `Str` on a local arena takes a `Str` parameter**

`push` may grow the list and copy `name` into new memory on `@local`. The bytes
of `name` are never written.

```metall module
struct Names {
    len Int
    data []mut Str
    @a Arena
}

fun Names.push(l &mut Names, name Str) void {
    if l.len == l.data.len {
        l.data = unsafe l.@a.grow_uninit.<Str>(l.data, l.len * 2)
    }
    l.data[l.len] = name
    l.len += 1
}

fun collect(name Str) void {
    let @local = Arena()
    let data = @local.slice.<Str>(4, "")
    let names = @local.new(Names(0, data, @local))
    names.push(name)
}

fun main() void {
    collect("ab")
}
```

```error
```

**a list of `&Str` on a local arena takes a `&Str` parameter**

The `Str` that `name` points at could hold a pointer, and `push` still never
writes it.

```metall module
struct Names {
    len Int
    data []mut &Str
    @a Arena
}

fun Names.push(l &mut Names, name &Str) void {
    if l.len == l.data.len {
        l.data = unsafe l.@a.grow_uninit.<&Str>(l.data, l.len * 2)
    }
    l.data[l.len] = name
    l.len += 1
}

fun collect(name &Str) void {
    let @local = Arena()
    let data = @local.slice.<&Str>(4, name)
    let names = @local.new(Names(0, data, @local))
    names.push(name)
}

fun main() void {
    let name = "ab"
    collect(&name)
}
```

```error
```

**a list of `Str` on the caller's arena takes a `Str` parameter**

`collect` writes only into `@a`. The bytes of `name` stay as they were in `run`.

```metall module
struct Names {
    len Int
    data []mut Str
    @a Arena
}

fun Names.push(l &mut Names, name Str) void {
    if l.len == l.data.len {
        l.data = unsafe l.@a.grow_uninit.<Str>(l.data, l.len * 2)
    }
    l.data[l.len] = name
    l.len += 1
}

fun collect(name Str, @a Arena) void {
    let data = @a.slice.<Str>(4, "")
    let names = @a.new(Names(0, data, @a))
    names.push(name)
}

fun run(name Str) void {
    let @local = Arena()
    collect(name, @local)
}

fun main() void {
    run("ab")
}
```

```error
```

**a function copying between two fields of a struct in an arena writes only that struct**

`keep_first` copies `s.items[0]` into `s.spare`. Both slices live in `@local`,
and the `Int` that `first` points at is never written.

```metall module
struct Shelf {
    items []mut &Int
    spare []mut &Int
}

fun keep_first(s &mut Shelf) void {
    s.spare[0] = s.items[0]
}

fun shelve(first &Int) void {
    let @local = Arena()
    let items = @local.slice.<&Int>(2, first)
    let spare = @local.slice.<&Int>(2, first)
    let shelf = @local.new(Shelf(items, spare))
    keep_first(shelf)
}

fun main() void {
    let n = 1
    shelve(&n)
}
```

```error
```

**an arena holding a reference to an outer `Int` can be handed to a function that fills a list in it**

`held` puts a pointer to `outer` into `@local`. `collect` writes only into
`@local`, so `outer` is never written.

```metall module
struct Names {
    len Int
    data []mut Str
    @a Arena
}

fun Names.push(l &mut Names, name Str) void {
    if l.len == l.data.len {
        l.data = unsafe l.@a.grow_uninit.<Str>(l.data, l.len * 2)
    }
    l.data[l.len] = name
    l.len += 1
}

fun collect(@a Arena) void {
    let data = @a.slice.<Str>(4, "")
    let names = @a.new(Names(0, data, @a))
    names.push("ab")
}

fun run(outer &Int) void {
    let @local = Arena()
    let held = @local.new(outer)
    collect(@local)
}

fun main() void {
    let n = 1
    run(&n)
}
```

```error
```

**the same holds for a list of values made in that arena**

`count` is made in `@a` and pushed into a list in `@a`. Every pointer `collect`
makes points into `@a`.

```metall module
struct Counts {
    len Int
    data []mut &Int
    @a Arena
}

fun Counts.push(l &mut Counts, count &Int) void {
    if l.len == l.data.len {
        l.data = unsafe l.@a.grow_uninit.<&Int>(l.data, l.len * 2)
    }
    l.data[l.len] = count
    l.len += 1
}

fun collect(@a Arena) void {
    let count = @a.new(1)
    let data = @a.slice.<&Int>(4, count)
    let counts = @a.new(Counts(0, data, @a))
    counts.push(count)
}

fun run(outer &Int) void {
    let @local = Arena()
    let held = @local.new(outer)
    collect(@local)
}

fun main() void {
    let n = 1
    run(&n)
}
```

```error
```

**a list a function made in the caller's arena takes a `Str` parameter**

`Names.new` allocates the list in `@local` and hands it back. `push` writes
only into `@local`.

```metall module
struct Names {
    len Int
    data []mut Str
    @a Arena
}

fun Names.new(@a Arena) &mut Names {
    let data = @a.slice.<Str>(4, "")
    @a.new(Names(0, data, @a))
}

fun Names.push(l &mut Names, name Str) void {
    if l.len == l.data.len {
        l.data = unsafe l.@a.grow_uninit.<Str>(l.data, l.len * 2)
    }
    l.data[l.len] = name
    l.len += 1
}

fun collect(name Str) void {
    let @local = Arena()
    let names = Names.new(@local)
    names.push(name)
}

fun main() void {
    collect("ab")
}
```

```error
```

**the same holds when a function hands on the list its callee made**

```metall module
struct Names {
    len Int
    data []mut Str
    @a Arena
}

fun Names.new(@a Arena) &mut Names {
    let data = @a.slice.<Str>(4, "")
    @a.new(Names(0, data, @a))
}

fun Names.push(l &mut Names, name Str) void {
    if l.len == l.data.len {
        l.data = unsafe l.@a.grow_uninit.<Str>(l.data, l.len * 2)
    }
    l.data[l.len] = name
    l.len += 1
}

fun make_names(@a Arena) &mut Names {
    Names.new(@a)
}

fun collect(name Str) void {
    let @local = Arena()
    let names = make_names(@local)
    names.push(name)
}

fun main() void {
    collect("ab")
}
```

```error
```

**two structs of one type in one arena are apart**

`theirs.spare` is `outer`, and `keep_first(mine)` writes only `mine.spare`, which
is in `@local`.

```metall module
struct Shelf {
    items []mut &Int
    spare []mut &Int
}

fun keep_first(s &mut Shelf) void {
    s.spare[0] = s.items[0]
}

fun shelve(outer []mut &Int) void {
    let @local = Arena()
    let one = @local.new(1)
    let items = @local.slice.<&Int>(2, one)
    let spare = @local.slice.<&Int>(2, one)
    let mine = @local.new(Shelf(items, spare))
    let theirs = @local.new(Shelf(items, outer))
    keep_first(mine)
}

fun main() void {
    let n = 1
    mut outer = [&n, &n]
    shelve(outer[..])
}
```

```error
```

**two structs one function made in one arena are apart**

Each call of `make_shelf` allocates a `Shelf` of its own.

```metall module
struct Shelf {
    items []mut &Int
    spare []mut &Int
}

fun make_shelf(items []mut &Int, spare []mut &Int, @a Arena) &mut Shelf {
    @a.new(Shelf(items, spare))
}

fun keep_first(s &mut Shelf) void {
    s.spare[0] = s.items[0]
}

fun shelve(outer []mut &Int) void {
    let @local = Arena()
    let one = @local.new(1)
    let items = @local.slice.<&Int>(2, one)
    let spare = @local.slice.<&Int>(2, one)
    let mine = make_shelf(items, spare, @local)
    let theirs = make_shelf(items, outer, @local)
    keep_first(mine)
}

fun main() void {
    let n = 1
    mut outer = [&n, &n]
    shelve(outer[..])
}
```

```error
```

## What a function allocates in an arena it was handed

**what a function allocates in the caller's arena holds what the function put there**

`make` puts `r` into a `Box` in `@a`, and `pass` hands it on. `b.r` is `&short`.

```metall module
struct Box {
    r &Int
}

fun make(@a Arena, r &Int) &mut Box {
    @a.new(Box(r))
}

fun pass(@a Arena, r &Int) &mut Box {
    make(@a, r)
}

fun main() void {
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let @a = Arena()
        let b = pass(@a, &short)
        keep = b.r
    }
}
```

```error
test.met:19:26: reference escaping its allocation scope (via mutation of outer variable)
            let @a = Arena()
            let b = pass(@a, &short)
                             ^^^^^^
            keep = b.r
    trace:
      test.met:19:26: borrowed here
                let b = pass(@a, &short)
                                 ^^^^^^
      test.met:19:26: passed to `main.pass` here
                let b = pass(@a, &short)
                                 ^^^^^^
      test.met:10:14: passed to `main.make` here
            make(@a, r)
                     ^
      test.met:6:5: stored into an arena allocation here
            @a.new(Box(r))
            ^^^^^^^^^^^^^^
      ... 2 more steps
      test.met:19:17: returned from `main.pass` here
                let b = pass(@a, &short)
                        ^^^^^^^^^^^^^^^^
      test.met:19:9: stored into `b` here
                let b = pass(@a, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:20:9: escapes here
                keep = b.r
                ^^^^^^^^^^
```

**growing a slice in place makes the new slice and the old one the same memory**

`grow` extends `s` where it lies when it is the last thing `@a` handed out, so
writing `t[0]` writes `s[0]`.

```metall module
fun swap_in(s []mut &Int, @a Arena, r &Int) &Int {
    let t = @a.grow(s, s.len + 1, r)
    t[0] = r
    s[0]
}

fun main() void {
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let @a = Arena()
        let s = @a.slice.<&Int>(1, &long)
        keep = swap_in(s, @a, &short)
    }
}
```

```error
test.met:14:31: reference escaping its allocation scope (via mutation of outer variable)
            let s = @a.slice.<&Int>(1, &long)
            keep = swap_in(s, @a, &short)
                                  ^^^^^^
        }
    trace:
      test.met:14:31: borrowed here
                keep = swap_in(s, @a, &short)
                                      ^^^^^^
      test.met:14:31: passed to `main.swap_in` here
                keep = swap_in(s, @a, &short)
                                      ^^^^^^
      test.met:3:5: stored into `t` here
            t[0] = r
            ^^^^^^^^
      test.met:12:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:13:9: stored into `s` here
                let s = @a.slice.<&Int>(1, &long)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:24: passed to `main.swap_in` here
                keep = swap_in(s, @a, &short)
                               ^
      test.met:14:16: returned from `main.swap_in` here
                keep = swap_in(s, @a, &short)
                       ^^^^^^^^^^^^^^^^^^^^^^
      test.met:14:9: escapes here
                keep = swap_in(s, @a, &short)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

The self-hosted compiler finds a shorter way. All of its steps are in the line of the error, so there is no trace.

```error:self-host
test.met:14:31: reference escaping its allocation scope (via mutation of outer variable)
            let s = @a.slice.<&Int>(1, &long)
            keep = swap_in(s, @a, &short)
                                  ^^^^^^
        }
```

**a fun value can hand back what its body allocated in a captured arena**

`mk` makes a `Box` in `@a` holding `&short`, and `b` is that `Box`.

```metall
{
    struct Box {
        r &Int
    }
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let @a = Arena()
        let mk = fun[@a, &short]() &mut Box { @a.new(Box(short)) }
        let b = mk()
        keep = b.r
    }
}
```

```error
test.met:10:26: reference escaping its allocation scope (via mutation of outer variable)
            let @a = Arena()
            let mk = fun[@a, &short]() &mut Box { @a.new(Box(short)) }
                             ^^^^^^
            let b = mk()
    trace:
      test.met:10:26: borrowed here
                let mk = fun[@a, &short]() &mut Box { @a.new(Box(short)) }
                                 ^^^^^^
      test.met:10:18: captured by a closure here
                let mk = fun[@a, &short]() &mut Box { @a.new(Box(short)) }
                         ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:10:9: stored into `mk` here
                let mk = fun[@a, &short]() &mut Box { @a.new(Box(short)) }
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:17: passed to a called fun value here
                let b = mk()
                        ^^
      ... 2 more steps
      test.met:11:17: returned by a called fun value here
                let b = mk()
                        ^^^^
      test.met:11:9: stored into `b` here
                let b = mk()
                ^^^^^^^^^^^^
      test.met:12:9: escapes here
                keep = b.r
                ^^^^^^^^^^
```

**what a function allocated is the same memory through the result and through an argument**

`make` hands its `Box` back and also puts it into `h.b`. Writing `b.r` writes
`h.b.r`, so `keep` holds `&short`.

```metall module
struct Box {
    r &Int
}

struct Holder {
    b &mut Box
}

fun make(h &mut Holder, @a Arena) &mut Box {
    let b = @a.new(Box(h.b.r))
    h.b = b
    b
}

fun main() void {
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let @a = Arena()
        mut first = Box(&long)
        mut h = Holder(&mut first)
        let b = make(&mut h, @a)
        b.r = &short
        keep = h.b.r
    }
}
```

```error
test.met:24:15: reference escaping its allocation scope (via mutation of outer variable)
            let b = make(&mut h, @a)
            b.r = &short
                  ^^^^^^
            keep = h.b.r
    trace:
      test.met:24:15: borrowed here
                b.r = &short
                      ^^^^^^
      test.met:24:9: stored into `b` here
                b.r = &short
                ^^^^^^^^^^^^
      test.met:20:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:23:30: passed to `main.make` here
                let b = make(&mut h, @a)
                                     ^^
      test.met:10:5: stored into `b` here
            let b = @a.new(Box(h.b.r))
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:11:5: stored into `h` here
            h.b = b
            ^^^^^^^
      test.met:25:9: escapes here
                keep = h.b.r
                ^^^^^^^^^^^^
```

**a function calling itself hands back what the innermost call allocated**

```metall module
struct Box {
    r &Int
}

fun deep(n Int, r &Int, @a Arena) &mut Box {
    if n == 0 {
        return @a.new(Box(r))
    }
    deep(n - 1, r, @a)
}

fun main() void {
    mut long = 1
    mut keep = &long
    {
        mut short = 2
        let @a = Arena()
        let b = deep(3, &short, @a)
        keep = b.r
    }
}
```

```error
test.met:18:25: reference escaping its allocation scope (via mutation of outer variable)
            let @a = Arena()
            let b = deep(3, &short, @a)
                            ^^^^^^
            keep = b.r
    trace:
      test.met:18:25: borrowed here
                let b = deep(3, &short, @a)
                                ^^^^^^
      test.met:18:25: passed to `main.deep` here
                let b = deep(3, &short, @a)
                                ^^^^^^
      test.met:7:16: stored into an arena allocation here
                return @a.new(Box(r))
                       ^^^^^^^^^^^^^^
      test.met:17:9: stored into `@a` here
                let @a = Arena()
                ^^^^^^^^^^^^^^^^
      test.met:18:33: passed to `main.deep` here
                let b = deep(3, &short, @a)
                                        ^^
      test.met:18:17: returned from `main.deep` here
                let b = deep(3, &short, @a)
                        ^^^^^^^^^^^^^^^^^^^
      test.met:18:9: stored into `b` here
                let b = deep(3, &short, @a)
                ^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:19:9: escapes here
                keep = b.r
                ^^^^^^^^^^
```

## A moved value and the names that point at it

Handing a `nocopy` value on by value moves it out of its name. Whoever got the
value owns it from then on. A second name that points at the first one would
still reach the value, so such a name cannot be used once the value is moved.

The error stands at the move and names the other name. A note shows where that
name is used. A trace shows the steps that made it point at the value.

**a reference that is used after its value was moved is an error**

`send(conn)` is reported. `r` points at `conn`, and `r.fd` runs after the
move.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let r = &conn
    send(conn)
    DebugIntern.print_int(r.fd)
}
```

```error
test.met:8:10: `conn` cannot be moved: `r` may point at it and is used afterwards
        let r = &conn
        send(conn)
             ^^^^
        DebugIntern.print_int(r.fd)
    test.met:9:27: used here
            DebugIntern.print_int(r.fd)
                                  ^
    trace:
      test.met:7:13: borrowed here
            let r = &conn
                    ^^^^^
      test.met:7:5: stored into `r` here
            let r = &conn
            ^^^^^^^^^^^^^
```

**a reference that is used only before the move is fine**

Nothing is reported. `r` points at `conn`, but nothing uses `r` after
`send(conn)`.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let r = &conn
    DebugIntern.print_int(r.fd)
    send(conn)
}
```

```error
```

**a struct that holds a reference to the moved value cannot be used afterwards**

`send(conn)` is reported. `reader` holds `&conn`, and `reader.conn.fd` runs
after the move.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let reader = Reader(&conn)
    send(conn)
    DebugIntern.print_int(reader.conn.fd)
}
```

```error
test.met:10:10: `conn` cannot be moved: `reader` may point at it and is used afterwards
        let reader = Reader(&conn)
        send(conn)
             ^^^^
        DebugIntern.print_int(reader.conn.fd)
    test.met:11:27: used here
            DebugIntern.print_int(reader.conn.fd)
                                  ^^^^^^
    trace:
      test.met:9:25: borrowed here
            let reader = Reader(&conn)
                                ^^^^^
      test.met:9:5: stored into `reader` here
            let reader = Reader(&conn)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**what a reader read into an arena can be used after the move**

Nothing is reported. `byte` points into the arena `@a` and not at `conn`, so
it is still good after `send(conn)`. `reader` is not used again.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

fun send(c Conn) void {}

fun Reader.read(r &Reader, @a Arena) &Int { @a.new(r.conn.fd) }

fun main() void {
    let @a = Arena()
    let conn = Conn(3)
    let reader = Reader(&conn)
    let byte = reader.read(@a)
    send(conn)
    DebugIntern.print_int(byte.*)
}
```

```error
```

**a holder that a call filled cannot be used after the move**

`send(conn)` is reported. `keep` puts its argument into the `Keeper` it
returns. So `keeper` points at `conn`, and `keeper.r.fd` runs after the move.

```metall module
nocopy struct Conn { fd Int }

struct Keeper { r &Conn }

fun send(c Conn) void {}

fun keep(r &Conn) Keeper { Keeper(r) }

fun main() void {
    let conn = Conn(3)
    let keeper = keep(&conn)
    send(conn)
    DebugIntern.print_int(keeper.r.fd)
}
```

```error
test.met:12:10: `conn` cannot be moved: `keeper` may point at it and is used afterwards
        let keeper = keep(&conn)
        send(conn)
             ^^^^
        DebugIntern.print_int(keeper.r.fd)
    test.met:13:27: used here
            DebugIntern.print_int(keeper.r.fd)
                                  ^^^^^^
    trace:
      test.met:11:23: borrowed here
            let keeper = keep(&conn)
                              ^^^^^
      test.met:11:23: passed to `main.keep` here
            let keeper = keep(&conn)
                              ^^^^^
      test.met:11:18: returned from `main.keep` here
            let keeper = keep(&conn)
                         ^^^^^^^^^^^
      test.met:11:5: stored into `keeper` here
            let keeper = keep(&conn)
            ^^^^^^^^^^^^^^^^^^^^^^^^
```

**a holder that came out of two calls cannot be used after the move**

`send(conn)` is reported. `keep_deep` hands on the `Keeper` that `keep` made,
so `keeper` points at `conn` here as well.

```metall module
nocopy struct Conn { fd Int }

struct Keeper { r &Conn }

fun send(c Conn) void {}

fun keep(r &Conn) Keeper { Keeper(r) }

fun keep_deep(r &Conn) Keeper { keep(r) }

fun main() void {
    let conn = Conn(3)
    let keeper = keep_deep(&conn)
    send(conn)
    DebugIntern.print_int(keeper.r.fd)
}
```

```error
test.met:14:10: `conn` cannot be moved: `keeper` may point at it and is used afterwards
        let keeper = keep_deep(&conn)
        send(conn)
             ^^^^
        DebugIntern.print_int(keeper.r.fd)
    test.met:15:27: used here
            DebugIntern.print_int(keeper.r.fd)
                                  ^^^^^^
    trace:
      test.met:13:28: borrowed here
            let keeper = keep_deep(&conn)
                                   ^^^^^
      test.met:13:28: passed to `main.keep_deep` here
            let keeper = keep_deep(&conn)
                                   ^^^^^
      test.met:13:18: returned from `main.keep_deep` here
            let keeper = keep_deep(&conn)
                         ^^^^^^^^^^^^^^^^
      test.met:13:5: stored into `keeper` here
            let keeper = keep_deep(&conn)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a reference to a field of the value counts like one to the whole value**

`send(conn)` is reported. `&conn.port` points into `conn`.

```metall module
nocopy struct Conn {
    fd Int
    port Int
}

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3, 80)
    let port = &conn.port
    send(conn)
    DebugIntern.print_int(port.*)
}
```

```error
test.met:11:10: `conn` cannot be moved: `port` may point at it and is used afterwards
        let port = &conn.port
        send(conn)
             ^^^^
        DebugIntern.print_int(port.*)
    test.met:12:27: used here
            DebugIntern.print_int(port.*)
                                  ^^^^
    trace:
      test.met:10:16: borrowed here
            let port = &conn.port
                       ^^^^^^^^^^
      test.met:10:5: stored into `port` here
            let port = &conn.port
            ^^^^^^^^^^^^^^^^^^^^^
```

**a reference to a field that a method handed out counts as well**

`send(conn)` is reported. `port_ref` hands out a reference to a field of the
`Conn` it was called on, so `port` points into `conn`.

```metall module
nocopy struct Conn {
    fd Int
    port Int
}

fun send(c Conn) void {}

fun Conn.port_ref(c &Conn) &Int { &c.port }

fun main() void {
    let conn = Conn(3, 80)
    let port = conn.port_ref()
    send(conn)
    DebugIntern.print_int(port.*)
}
```

```error
test.met:13:10: `conn` cannot be moved: `port` may point at it and is used afterwards
        let port = conn.port_ref()
        send(conn)
             ^^^^
        DebugIntern.print_int(port.*)
    test.met:14:27: used here
            DebugIntern.print_int(port.*)
                                  ^^^^
    trace:
      test.met:12:16: borrowed here
            let port = conn.port_ref()
                       ^^^^
      test.met:12:16: passed to `main.Conn.port_ref` here
            let port = conn.port_ref()
                       ^^^^
      test.met:12:16: returned from `main.Conn.port_ref` here
            let port = conn.port_ref()
                       ^^^^^^^^^^^^^^^
      test.met:12:5: stored into `port` here
            let port = conn.port_ref()
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a copy of a field can be used after the move**

Nothing is reported. `port` is a copy of the `Int` in `conn`. It does not
point at `conn`.

```metall module
nocopy struct Conn {
    fd Int
    port Int
}

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3, 80)
    let port = conn.port
    send(conn)
    DebugIntern.print_int(port)
}
```

```error
```

**a slice that the value holds can be used after the move**

Nothing is reported. `buf` is a copy of the slice in `conn`. It points at the
bytes in the arena and not at `conn`.

```metall module
nocopy struct Conn { buf []U8 }

fun send(c Conn) void {}

fun Conn.buffer(c &Conn) []U8 { c.buf }

fun main() void {
    let @a = Arena()
    let conn = Conn(@a.slice.<U8>(4, 0))
    let buf = conn.buffer()
    send(conn)
    DebugIntern.print_int(buf.len)
}
```

```error
```

**a slice that the value holds can go into the struct that the value moves into**

Nothing is reported. `buf` points at the bytes in the arena and not at `conn`,
so `Entry(buf, conn)` can take both.

```metall module
nocopy struct Conn { buf []U8 }

struct Entry {
    buf []U8
    conn Conn
}

fun Conn.buffer(c &Conn) []U8 { c.buf }

fun main() void {
    let @a = Arena()
    let conn = Conn(@a.slice.<U8>(4, 0))
    let buf = conn.buffer()
    let entry = Entry(buf, conn)
}
```

```error
```

**a closure that captured a reference cannot be called after the move**

`send(conn)` is reported. `fd` captured `&conn`, and `fd()` runs after the
move.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let fd = fun[&conn]() Int { conn.fd }
    send(conn)
    DebugIntern.print_int(fd())
}
```

```error
test.met:8:10: `conn` cannot be moved: `fd` may point at it and is used afterwards
        let fd = fun[&conn]() Int { conn.fd }
        send(conn)
             ^^^^
        DebugIntern.print_int(fd())
    test.met:9:27: used here
            DebugIntern.print_int(fd())
                                  ^^
    trace:
      test.met:7:18: borrowed here
            let fd = fun[&conn]() Int { conn.fd }
                         ^^^^^
      test.met:7:14: captured by a closure here
            let fd = fun[&conn]() Int { conn.fd }
                     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

The self-hosted compiler also shows that the closure is stored into `fd`.

```error:self-host
test.met:8:10: `conn` cannot be moved: `fd` may point at it and is used afterwards
        let fd = fun[&conn]() Int { conn.fd }
        send(conn)
             ^^^^
        DebugIntern.print_int(fd())
    test.met:9:27: used here
            DebugIntern.print_int(fd())
                                  ^^
    trace:
      test.met:7:18: borrowed here
            let fd = fun[&conn]() Int { conn.fd }
                         ^^^^^
      test.met:7:14: captured by a closure here
            let fd = fun[&conn]() Int { conn.fd }
                     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:7:5: stored into `fd` here
            let fd = fun[&conn]() Int { conn.fd }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a `match` binding by reference cannot be used after the value was moved**

`send(maybe)` is reported. `r` points into `maybe`, and `r.fd` runs after the
move.

```metall module
nocopy struct Conn { fd Int }

fun send(c ?Conn) void {}

fun main() void {
    let maybe ?Conn = Conn(3)
    match &maybe {
        case Conn &r: {
            send(maybe)
            DebugIntern.print_int(r.fd)
        }
        case None: {}
    }
}
```

```error
test.met:9:18: `maybe` cannot be moved: `r` may point at it and is used afterwards
            case Conn &r: {
                send(maybe)
                     ^^^^^
                DebugIntern.print_int(r.fd)
    test.met:10:35: used here
                    DebugIntern.print_int(r.fd)
                                          ^
    trace:
      test.met:7:11: borrowed here
            match &maybe {
                  ^^^^^^
      test.met:8:23: bound to `r` here
                case Conn &r: {
                              ^
                    send(maybe)
                    DebugIntern.print_int(r.fd)
                }
                ^
```

**a reference handed on by the expression that moves the value is an error**

`conn` in `both(r, conn)` is reported. The call has read `r` by the time it
moves `conn`, and it hands both on.

```metall module
nocopy struct Conn { fd Int }

fun both(r &Conn, c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let r = &conn
    both(r, conn)
}
```

```error
test.met:8:13: `conn` cannot be moved: `r` may point at it and is used earlier in the same expression
        let r = &conn
        both(r, conn)
                ^^^^
    }
    test.met:8:10: used here
            both(r, conn)
                 ^
    trace:
      test.met:7:13: borrowed here
            let r = &conn
                    ^^^^^
      test.met:7:5: stored into `r` here
            let r = &conn
            ^^^^^^^^^^^^^
```

**a closure that captured a reference cannot be called with the value**

`conn` in `add(conn)` is reported. `add` captured `&conn`, and the call moves
`conn` into it.

```metall module
nocopy struct Conn { fd Int }

fun main() void {
    let conn = Conn(3)
    let add = fun[&conn](c Conn) Int { conn.fd + c.fd }
    DebugIntern.print_int(add(conn))
}
```

```error
test.met:6:31: `conn` cannot be moved: `add` may point at it and is used earlier in the same expression
        let add = fun[&conn](c Conn) Int { conn.fd + c.fd }
        DebugIntern.print_int(add(conn))
                                  ^^^^
    }
    test.met:6:27: used here
            DebugIntern.print_int(add(conn))
                                  ^^^
    trace:
      test.met:5:19: borrowed here
            let add = fun[&conn](c Conn) Int { conn.fd + c.fd }
                          ^^^^^
      test.met:5:15: captured by a closure here
            let add = fun[&conn](c Conn) Int { conn.fd + c.fd }
                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

The self-hosted compiler also shows that the closure is stored into `add`.

```error:self-host
test.met:6:31: `conn` cannot be moved: `add` may point at it and is used earlier in the same expression
        let add = fun[&conn](c Conn) Int { conn.fd + c.fd }
        DebugIntern.print_int(add(conn))
                                  ^^^^
    }
    test.met:6:27: used here
            DebugIntern.print_int(add(conn))
                                  ^^^
    trace:
      test.met:5:19: borrowed here
            let add = fun[&conn](c Conn) Int { conn.fd + c.fd }
                          ^^^^^
      test.met:5:15: captured by a closure here
            let add = fun[&conn](c Conn) Int { conn.fd + c.fd }
                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
      test.met:5:5: stored into `add` here
            let add = fun[&conn](c Conn) Int { conn.fd + c.fd }
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**assigning the reference after the move makes it usable again**

Nothing is reported. `r = &other` gives `r` a new value after `send(conn)`, so
`r.fd` cannot reach what was moved.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(1)
    let other = Conn(2)
    mut r = &conn
    send(conn)
    r = &other
    DebugIntern.print_int(r.fd)
}
```

```error
```

**a reference that every branch assigns after the move is usable again**

Nothing is reported. Both branches of the `if` give `r` a new value after
`send(conn)`.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun pick(flip Bool) void {
    let conn = Conn(1)
    let left = Conn(2)
    let right = Conn(3)
    mut r = &conn
    send(conn)
    if flip {
        r = &left
    } else {
        r = &right
    }
    DebugIntern.print_int(r.fd)
}
```

```error
```

**a reference that only one branch assigns after the move is still an error**

`send(conn)` is reported. When `flip` is false, `r` still points at `conn`
where `r.fd` runs.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun pick(flip Bool) void {
    let conn = Conn(1)
    let left = Conn(2)
    mut r = &conn
    send(conn)
    if flip {
        r = &left
    }
    DebugIntern.print_int(r.fd)
}
```

```error
test.met:9:10: `conn` cannot be moved: `r` may point at it and is used afterwards
        mut r = &conn
        send(conn)
             ^^^^
        if flip {
    test.met:13:27: used here
            DebugIntern.print_int(r.fd)
                                  ^
    trace:
      test.met:8:13: borrowed here
            mut r = &conn
                    ^^^^^
      test.met:8:5: stored into `r` here
            mut r = &conn
            ^^^^^^^^^^^^^
```

**assigning a field of the holder does not make the holder usable**

`send(conn)` is reported, and the note shows `reader.conn = &other`. Only an
assignment to `reader` as a whole gives it a new value. An assignment to one
of its fields is a use of `reader`.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(1)
    let other = Conn(2)
    mut reader = Reader(&conn)
    send(conn)
    reader.conn = &other
    DebugIntern.print_int(reader.conn.fd)
}
```

```error
test.met:11:10: `conn` cannot be moved: `reader` may point at it and is used afterwards
        mut reader = Reader(&conn)
        send(conn)
             ^^^^
        reader.conn = &other
    test.met:12:5: used here
            reader.conn = &other
            ^^^^^^
    trace:
      test.met:10:25: borrowed here
            mut reader = Reader(&conn)
                                ^^^^^
      test.met:10:5: stored into `reader` here
            mut reader = Reader(&conn)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a reference that was assigned before the move still counts**

`send(conn)` is reported, although `r` points at `other` by then. Where a name
points is not followed from line to line. `r` pointed at `conn` once, so it
counts until it is assigned after the move. The trace shows `mut r = &conn`,
the line that makes `r` count.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(1)
    let other = Conn(2)
    mut r = &conn
    r = &other
    send(conn)
    DebugIntern.print_int(r.fd)
}
```

```error
test.met:10:10: `conn` cannot be moved: `r` may point at it and is used afterwards
        r = &other
        send(conn)
             ^^^^
        DebugIntern.print_int(r.fd)
    test.met:11:27: used here
            DebugIntern.print_int(r.fd)
                                  ^
    trace:
      test.met:8:13: borrowed here
            mut r = &conn
                    ^^^^^
      test.met:8:5: stored into `r` here
            mut r = &conn
            ^^^^^^^^^^^^^
```

**a `defer` that uses the reference runs after the move**

`send(conn)` is reported. The `defer` runs when `main` is left, which is after
`send(conn)`, and it uses `r`.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let r = &conn
    defer { DebugIntern.print_int(r.fd) }
    send(conn)
}
```

```error
test.met:9:10: `conn` cannot be moved: `r` may point at it and is used afterwards
        defer { DebugIntern.print_int(r.fd) }
        send(conn)
             ^^^^
    }
    test.met:8:35: used here
            defer { DebugIntern.print_int(r.fd) }
                                          ^
    trace:
      test.met:7:13: borrowed here
            let r = &conn
                    ^^^^^
      test.met:7:5: stored into `r` here
            let r = &conn
            ^^^^^^^^^^^^^
```

**a closure cannot capture the reference after the move**

`send(conn)` is reported, and the note shows the capture `r`. A capture uses
the name where the closure is written.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let r = &conn
    send(conn)
    let fd = fun[r]() Int { r.fd }
}
```

```error
test.met:8:10: `conn` cannot be moved: `r` may point at it and is used afterwards
        let r = &conn
        send(conn)
             ^^^^
        let fd = fun[r]() Int { r.fd }
    test.met:9:18: used here
            let fd = fun[r]() Int { r.fd }
                         ^
    trace:
      test.met:7:13: borrowed here
            let r = &conn
                    ^^^^^
      test.met:7:5: stored into `r` here
            let r = &conn
            ^^^^^^^^^^^^^
```

**a holder that lives in an arena cannot be used after the move**

`send(conn)` is reported. `reader` is a reference to the `Reader` in `@a`,
which holds `&conn`. So `reader.conn.fd` reaches `conn` after the move.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let @a = Arena()
    let reader = @a.new(Reader(&conn))
    send(conn)
    DebugIntern.print_int(reader.conn.fd)
}
```

```error
test.met:11:10: `conn` cannot be moved: `reader` may point at it and is used afterwards
        let reader = @a.new(Reader(&conn))
        send(conn)
             ^^^^
        DebugIntern.print_int(reader.conn.fd)
    test.met:12:27: used here
            DebugIntern.print_int(reader.conn.fd)
                                  ^^^^^^
    trace:
      test.met:10:32: borrowed here
            let reader = @a.new(Reader(&conn))
                                       ^^^^^
      test.met:10:18: stored into an arena allocation here
            let reader = @a.new(Reader(&conn))
                         ^^^^^^^^^^^^^^^^^^^^^
```

**an arena that holds such a holder can still be used after the move**

Nothing is reported. The `Reader` in `@a` points at `conn`, but allocating in
`@a` reads nothing that is already in it. `reader` is not used after
`send(conn)`.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let @a = Arena()
    let reader = @a.new(Reader(&conn))
    send(conn)
    let n = @a.new(1)
    DebugIntern.print_int(n.*)
}
```

```error
```

**a struct that holds the handle of the arena can be used after the move**

Nothing is reported. `pool` holds the handle of `@a` and an `Int`. The handle
allocates in `@a` and reads nothing that is already in it.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

struct Pool {
    @a Arena
    count Int
}

fun Pool.make(p &Pool, n Int) &Int { p.@a.new(n) }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let @a = Arena()
    let pool = Pool(@a, 0)
    let reader = @a.new(Reader(&conn))
    send(conn)
    DebugIntern.print_int(pool.make(1).*)
}
```

```error
```

**a struct that holds the handle of the arena can be used after the move when a fun value has seen it**

Nothing is reported. `visit` is `grow`, which allocates in the arena of the
`pool`. A `Pool` still holds only a handle and an `Int`, so nothing in `@a` is
read through `pool`.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

struct Pool {
    @a Arena
    count Int
}

fun Pool.make(p &Pool, n Int) &Int { p.@a.new(n) }

fun send(c Conn) void {}

fun run(visit fun(&Pool) void) void {
    let conn = Conn(3)
    let @a = Arena()
    let pool = Pool(@a, 0)
    let reader = @a.new(Reader(&conn))
    visit(&pool)
    send(conn)
    DebugIntern.print_int(pool.make(1).*)
}

fun grow(p &Pool) void {
    let n = p.make(2)
    DebugIntern.print_int(n.*)
}

fun main() void {
    run(grow)
}
```

```error
```

**a holder that a called fun value made in an arena cannot be used after the move**

`send(conn)` is reported. `make` is `open`, which makes a `Reader` in `@a` that
holds `&conn`.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

fun send(c Conn) void {}

fun run(make fun(Arena, &Conn) &Reader) void {
    let @a = Arena()
    let conn = Conn(3)
    let reader = make(@a, &conn)
    send(conn)
    DebugIntern.print_int(reader.conn.fd)
}

fun open(@a Arena, conn &Conn) &Reader {
    @a.new(Reader(conn))
}

fun main() void {
    run(open)
}
```

```error
test.met:11:10: `conn` cannot be moved: `reader` may point at it and is used afterwards
        let reader = make(@a, &conn)
        send(conn)
             ^^^^
        DebugIntern.print_int(reader.conn.fd)
    test.met:20:5: `main.open` is handed to `main.run` here
            run(open)
            ^^^^^^^^^
    test.met:12:27: used here
            DebugIntern.print_int(reader.conn.fd)
                                  ^^^^^^
    trace:
      test.met:10:27: borrowed here
            let reader = make(@a, &conn)
                                  ^^^^^
      test.met:10:27: passed to `main.open` here
            let reader = make(@a, &conn)
                                  ^^^^^
      test.met:16:5: stored into an arena allocation here
            @a.new(Reader(conn))
            ^^^^^^^^^^^^^^^^^^^^
```

**a reference to an `Int` that a called fun value made in an arena can be used after the move**

Nothing is reported. `count` is `one`, which hands back an `Int` that it made
in `@a`. The `Reader` in `@a` holds `&conn`, but no `Reader` is read through
an `&Int`.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

fun send(c Conn) void {}

fun run(count fun(Arena) &Int) void {
    let @a = Arena()
    let conn = Conn(3)
    let reader = @a.new(Reader(&conn))
    let total = count(@a)
    send(conn)
    DebugIntern.print_int(total.*)
}

fun one(@a Arena) &Int {
    @a.new(1)
}

fun main() void {
    run(one)
}
```

```error
```

**a loop that declares both names in every iteration is fine**

Nothing is reported. Each time round, `conn` and `r` are new, and `r.fd` runs
before `send(conn)`.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun main() void {
    for i in 0..3 {
        let conn = Conn(i)
        let r = &conn
        DebugIntern.print_int(r.fd)
        send(conn)
    }
}
```

```error
```

**a loop that assigns the value again after the move is fine**

Nothing is reported. `conn = Conn(i)` gives `conn` a new value right after
the move. So `r` points at a value that `conn` owns when the next iteration
runs `r.fd`.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun main() void {
    mut conn = Conn(0)
    let r = &conn
    for i in 0..3 {
        DebugIntern.print_int(r.fd)
        send(conn)
        conn = Conn(i)
    }
}
```

```error
```

**a reference used after a loop that moved the value is an error**

`send(conn)` is reported. The loop moves `conn` and leaves, and `r.fd` after
the loop runs after that move.

```metall module
nocopy struct Conn { fd Int }

fun send(c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let r = &conn
    for i in 0..3 {
        if i == 1 {
            send(conn)
            break
        }
    }
    DebugIntern.print_int(r.fd)
}
```

```error
test.met:10:18: `conn` cannot be moved: `r` may point at it and is used afterwards
            if i == 1 {
                send(conn)
                     ^^^^
                break
    test.met:14:27: used here
            DebugIntern.print_int(r.fd)
                                  ^
    trace:
      test.met:7:13: borrowed here
            let r = &conn
                    ^^^^^
      test.met:7:5: stored into `r` here
            let r = &conn
            ^^^^^^^^^^^^^
```

**a generic body that keeps a reference across its move is fine for a type that can be copied**

Nothing is reported. `keeps(5)` makes `T` an `Int`, so `take(x)` takes a copy
and `x` keeps its value. `r` still points at a value that `x` owns.

```metall module
fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun keeps<T>(x T) void {
    let r = &x
    take(x)
    peek(r)
}

fun main() void {
    keeps(5)
}
```

```error
```

**a generic body that keeps a reference across its move is an error for a nocopy type**

`keeps(Conn(3))` is reported. It makes `T` a `Conn`, so `take(x)` moves `x`,
and `peek(r)` uses a reference to it afterwards. The body is right for
`keeps(5)`, so the error stands at the call that passes the `Conn`, and the
lines of the body are notes.

```metall module
nocopy struct Conn { fd Int }

fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun keeps<T>(x T) void {
    let r = &x
    take(x)
    peek(r)
}

fun main() void {
    keeps(5)
    keeps(Conn(3))
}
```

```error
test.met:15:5: `main.keeps<Conn>` cannot be used with a nocopy type
        keeps(5)
        keeps(Conn(3))
        ^^^^^^^^^^^^^^
    }
    test.met:9:10: `x` cannot be moved: `r` may point at it and is used afterwards
            take(x)
                 ^
    test.met:10:10: used here
            peek(r)
                 ^
    trace:
      test.met:8:13: borrowed here
            let r = &x
                    ^^
      test.met:8:5: stored into `r` here
            let r = &x
            ^^^^^^^^^^
```

**a reference used after the move is an error in a statement outside a function**

`conn` in `let moved = conn` is reported. `r` points at `conn`, and `r.fd`
runs after the move.

```metall
{
    nocopy struct Conn { fd Int }
    let conn = Conn(3)
    let r = &conn
    let moved = conn
    r.fd + moved.fd
}
```

```error
test.met:5:17: `conn` cannot be moved: `r` may point at it and is used afterwards
        let r = &conn
        let moved = conn
                    ^^^^
        r.fd + moved.fd
    test.met:6:5: used here
            r.fd + moved.fd
            ^
    trace:
      test.met:4:13: borrowed here
            let r = &conn
                    ^^^^^
      test.met:4:5: stored into `r` here
            let r = &conn
            ^^^^^^^^^^^^^
```

## A moved value and the arguments read before it

A call, a construction and an array literal read their parts from left to
right and hand all of them on together. A method call also hands on the value
it is called on. A part that points at a name cannot go on together with the
value that moves out of that name. A part that was read out of the name and
points somewhere else can.

The error stands at the move. A note shows the part.

**an argument that may hold a reference to the value cannot go on with the value**

`conn` in `held(hold(&conn), conn)` is reported. `hold(&conn)` is a `Holder`
that points at `conn`, and `held` would get it next to the value.

```metall module
nocopy struct Conn { fd Int }

struct Holder { r &Conn }

fun hold(r &Conn) Holder { Holder(r) }

fun held(holder Holder, c Conn) void {}

fun main() void {
    let conn = Conn(3)
    held(hold(&conn), conn)
}
```

```error
test.met:11:23: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        held(hold(&conn), conn)
                          ^^^^
    }
    test.met:11:10: held here
            held(hold(&conn), conn)
                 ^^^^^^^^^^^
```

**a reference into the value that a method hands out cannot go on with the value**

`conn` in `keep(conn.fd_ref(), conn)` is reported. `conn.fd_ref()` points at
the `fd` inside `conn`.

```metall module
nocopy struct Conn { fd Int }

fun Conn.fd_ref(c &Conn) &Int { &c.fd }

fun keep(fd &Int, c Conn) void {}

fun main() void {
    let conn = Conn(3)
    keep(conn.fd_ref(), conn)
}
```

```error
test.met:9:25: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        keep(conn.fd_ref(), conn)
                            ^^^^
    }
    test.met:9:10: held here
            keep(conn.fd_ref(), conn)
                 ^^^^^^^^^^^^^
```

**a slice that a method read out of the value can go on with the value**

Nothing is reported. `conn.buffer()` is a copy of the slice in `conn`. It
points at the bytes in the arena and not at `conn`.

```metall module
nocopy struct Conn { buf []U8 }

struct Entry {
    buf []U8
    conn Conn
}

fun Conn.buffer(c &Conn) []U8 { c.buf }

fun main() void {
    let @a = Arena()
    let conn = Conn(@a.slice.<U8>(4, 0))
    let entry = Entry(conn.buffer(), conn)
}
```

```error
```

**a slice field read out of the value can go on with the value**

Nothing is reported. `conn.buf` is a copy of the slice in `conn`, and it points
at the bytes in the arena.

```metall module
nocopy struct Conn { buf []U8 }

fun keep(buf []U8, c Conn) void {}

fun main() void {
    let @a = Arena()
    let conn = Conn(@a.slice.<U8>(4, 0))
    keep(conn.buf, conn)
}
```

```error
```

**what is read out of a second name counts by what it points at, not by the second name**

Nothing is reported. `reader` points at `conn`, but `reader.line` is a slice
of bytes in the arena.

```metall module
nocopy struct Conn { fd Int }

struct Reader {
    conn &Conn
    line []U8
}

fun keep(line []U8, c Conn) void {}

fun main() void {
    let @a = Arena()
    let conn = Conn(3)
    let reader = Reader(&conn, @a.slice.<U8>(4, 0))
    keep(reader.line, conn)
}
```

```error
```

**a reference to the value that is read out of a second name cannot go on with the value**

`conn` in `keep(reader.conn, conn)` is reported. `reader.conn` is the reference
that `Reader(&conn)` stored, which the trace shows.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

fun keep(r &Conn, c Conn) void {}

fun main() void {
    let conn = Conn(3)
    let reader = Reader(&conn)
    keep(reader.conn, conn)
}
```

```error
test.met:10:23: `conn` cannot be moved: an earlier part of the same expression may point at it
        let reader = Reader(&conn)
        keep(reader.conn, conn)
                          ^^^^
    }
    test.met:10:10: held here
            keep(reader.conn, conn)
                 ^^^^^^^^^^^
    trace:
      test.met:9:25: borrowed here
            let reader = Reader(&conn)
                                ^^^^^
      test.met:9:5: stored into `reader` here
            let reader = Reader(&conn)
            ^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a method can take the value together with what it is called on, when that does not point at the value**

Nothing is reported. `View.send` takes its `View` by value. `conn.view()` holds
a copy of the slice in `conn`, which points at the bytes in the arena.

```metall module
nocopy struct Conn { buf []U8 }

struct View { buf []U8 }

fun Conn.view(c &Conn) View { View(c.buf) }

fun View.send(v View, c Conn) void {}

fun main() void {
    let @a = Arena()
    let conn = Conn(@a.slice.<U8>(4, 0))
    conn.view().send(conn)
}
```

```error
```

**a method cannot take the value together with what it is called on, when that points at the value**

`conn` in `hold(&conn).send(conn)` is reported. `Holder.send` takes its
`Holder` by value, and that `Holder` points at `conn`.

```metall module
nocopy struct Conn { fd Int }

struct Holder { r &Conn }

fun hold(r &Conn) Holder { Holder(r) }

fun Holder.send(h Holder, c Conn) void {}

fun main() void {
    let conn = Conn(3)
    hold(&conn).send(conn)
}
```

```error
test.met:11:22: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        hold(&conn).send(conn)
                         ^^^^
    }
    test.met:11:5: held here
            hold(&conn).send(conn)
            ^^^^^^^^^^^
```

**a method that borrows what it is called on can take the value, when that was only read out of the value**

Nothing is reported. `View.matches` takes a `&View`. `conn.view()` has no name,
so the method borrows a copy that nothing else reaches, and that copy points at
the bytes in the arena.

```metall module
nocopy struct Conn { buf []U8 }

struct View { buf []U8 }

fun Conn.view(c &Conn) View { View(c.buf) }

fun View.matches(v &View, c Conn) void {}

fun main() void {
    let @a = Arena()
    let conn = Conn(@a.slice.<U8>(4, 0))
    conn.view().matches(conn)
}
```

```error
```

**a method that borrows what it is called on cannot take the value, when that points at the value**

`conn` in `hold(&conn).check(conn)` is reported. `Holder.check` takes a
`&Holder`, and the `Holder` it borrows points at `conn`.

```metall module
nocopy struct Conn { fd Int }

struct Holder { r &Conn }

fun hold(r &Conn) Holder { Holder(r) }

fun Holder.check(h &Holder, c Conn) void {}

fun main() void {
    let conn = Conn(3)
    hold(&conn).check(conn)
}
```

```error
test.met:11:23: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        hold(&conn).check(conn)
                          ^^^^
    }
    test.met:11:5: held here
            hold(&conn).check(conn)
            ^^^^^^^^^^^
```

**an element of an array literal that was read out of the value can go on with the value**

Nothing is reported. `conn.buf` is a copy of the slice in `conn`, so the array
can hold it next to what `rest(conn)` hands back.

```metall module
nocopy struct Conn { buf []U8 }

fun rest(c Conn) []U8 { c.buf }

fun main() void {
    let @a = Arena()
    let conn = Conn(@a.slice.<U8>(4, 0))
    let both = [conn.buf, rest(conn)]
}
```

```error
```

**an element of an array literal that points at the value cannot go on with the value**

`conn` in `[conn.fd_ref(), other(conn, &n)]` is reported. The array holds a
reference into `conn` when the second element moves `conn`.

```metall module
nocopy struct Conn { fd Int }

fun Conn.fd_ref(c &Conn) &Int { &c.fd }

fun other(c Conn, fd &Int) &Int { fd }

fun main() void {
    let n = 1
    let conn = Conn(3)
    let both = [conn.fd_ref(), other(conn, &n)]
}
```

```error
test.met:10:38: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        let both = [conn.fd_ref(), other(conn, &n)]
                                         ^^^^
    }
    test.met:10:17: held here
            let both = [conn.fd_ref(), other(conn, &n)]
                        ^^^^^^^^^^^^^
```

**a closure that captured a reference to the value cannot go on with the value**

`conn` in `call(fun[&conn]() Int { conn.fd }, conn)` is reported. The closure
holds `&conn`.

```metall module
nocopy struct Conn { fd Int }

fun call(f fun() Int, c Conn) void {}

fun main() void {
    let conn = Conn(3)
    call(fun[&conn]() Int { conn.fd }, conn)
}
```

```error
test.met:7:40: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        call(fun[&conn]() Int { conn.fd }, conn)
                                           ^^^^
    }
    test.met:7:10: held here
            call(fun[&conn]() Int { conn.fd }, conn)
                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**an f-string holds what it interpolates, and only a reference among that may point at the value**

`conn` in `show(f"{&conn.id}", conn)` is reported. The f-string holds a
reference to the `id` inside `conn`. `copied` reports nothing: its f-string
holds a copy of the `Port`.

```metall module
struct Id { v Int }
pub fun Id.fmt(id &Id, sw &mut StrWriter) void {}

struct Port { v Int }
pub fun Port.fmt(p Port, sw &mut StrWriter) void {}

nocopy struct Conn { id Id  port Port }

fun show(message FStr, c Conn) void {}

fun copied() void {
    let conn = Conn(Id(1), Port(80))
    show(f"{conn.port}", conn)
}

fun borrowed() void {
    let conn = Conn(Id(2), Port(80))
    show(f"{&conn.id}", conn)
}

fun main() void {}
```

```error
test.met:18:25: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(Id(2), Port(80))
        show(f"{&conn.id}", conn)
                            ^^^^
    }
    test.met:18:10: held here
            show(f"{&conn.id}", conn)
                 ^^^^^^^^^^^^^
```

**a named argument that is written first is held like any other**

`conn` in `held(holder = hold(&conn), c = conn)` is reported. The arguments are
read in the order they are written, so `hold(&conn)` is held when `conn` moves.

```metall module
nocopy struct Conn { fd Int }

struct Holder { r &Conn }

fun hold(r &Conn) Holder { Holder(r) }

fun held(c Conn, holder Holder) void {}

fun main() void {
    let conn = Conn(3)
    held(holder = hold(&conn), c = conn)
}
```

```error
test.met:11:36: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        held(holder = hold(&conn), c = conn)
                                       ^^^^
    }
    test.met:11:19: held here
            held(holder = hold(&conn), c = conn)
                          ^^^^^^^^^^^
```

**a named field that is written first is held like any other**

`conn` in `Entry(holder = hold(&conn), conn = conn)` is reported. The fields
are read in the order they are written, so `hold(&conn)` is held when `conn`
moves.

```metall module
nocopy struct Conn { fd Int }

struct Holder { r &Conn }

struct Entry {
    conn Conn
    holder Holder
}

fun hold(r &Conn) Holder { Holder(r) }

fun main() void {
    let conn = Conn(3)
    let entry = Entry(holder = hold(&conn), conn = conn)
}
```

```error
test.met:14:52: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        let entry = Entry(holder = hold(&conn), conn = conn)
                                                       ^^^^
    }
    test.met:14:32: held here
            let entry = Entry(holder = hold(&conn), conn = conn)
                                       ^^^^^^^^^^^
```

**an argument of a call through a fun value is held like any other**

`conn` in `f(hold(&conn), conn)` is reported. `f` gets the `Holder` next to the
value, whatever function it stands for.

```metall module
nocopy struct Conn { fd Int }

struct Holder { r &Conn }

fun hold(r &Conn) Holder { Holder(r) }

fun apply(f fun(Holder, Conn) void) void {
    let conn = Conn(3)
    f(hold(&conn), conn)
}

fun main() void {}
```

```error
test.met:9:20: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        f(hold(&conn), conn)
                       ^^^^
    }
    test.met:9:7: held here
            f(hold(&conn), conn)
              ^^^^^^^^^^^
```

**an argument inside a closure body is held like any other**

`c` in `held(hold(&c), c)` is reported. The body of a closure is checked like
the body of a function.

```metall module
nocopy struct Conn { fd Int }

struct Holder { r &Conn }

fun hold(r &Conn) Holder { Holder(r) }

fun held(holder Holder, c Conn) void {}

fun main() void {
    let send = fun(c Conn) void { held(hold(&c), c) }
    send(Conn(3))
}
```

```error
test.met:10:50: `c` cannot be moved: an earlier part of the same expression may point at it
    fun main() void {
        let send = fun(c Conn) void { held(hold(&c), c) }
                                                     ^
        send(Conn(3))
    test.met:10:40: held here
            let send = fun(c Conn) void { held(hold(&c), c) }
                                               ^^^^^^^^
```

**an argument inside a `defer` is reported once, however many ways leave the block**

`conn` in `held(hold(&conn), conn)` is reported once. The `defer` runs at the
`return` and at the end of the block, and both run the same line.

```metall module
nocopy struct Conn { fd Int }

struct Holder { r &Conn }

fun hold(r &Conn) Holder { Holder(r) }

fun held(holder Holder, c Conn) void {}

fun leave(early Bool) void {
    let conn = Conn(3)
    defer { held(hold(&conn), conn) }
    if early {
        return void
    }
}

fun main() void {}
```

```error
test.met:11:31: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        defer { held(hold(&conn), conn) }
                                  ^^^^
        if early {
    test.met:11:18: held here
            defer { held(hold(&conn), conn) }
                         ^^^^^^^^^^^
```

**an argument inside a `defer` is fine when both arms of a `when` on a Bool panic**

Nothing is reported. One of the two arms runs, and both panic. So `serve`
never reaches its end, and nothing runs the `defer`.

```metall module
nocopy struct Conn { buf []U8 }

fun keep(buf []U8, c Conn) void {}

fun serve(flag Bool, conn Conn) void {
    defer { keep(conn.buf, conn) }
    when flag {
        case true: panic("a")
        case false: panic("b")
    }
}
```

```error
```

**an argument inside a `when` arm that never runs is fine**

Nothing is reported. `case 3` never runs, because `case 1..=3` takes 3 first.

```metall module
nocopy struct Conn { buf []U8 }

fun keep(buf []U8, c Conn) Int { 1 }

fun pick(n Int, conn Conn) Int {
    when n {
        case 1..=3: 2
        case 3: keep(conn.buf, conn)
        else: 0
    }
}
```

```error
```

**what a called fun value made in an arena cannot go on with the value**

`conn` in `both(make(@a, &conn), conn)` is reported. `make` is `reader`, which
makes a `Reader` in `@a` that holds `&conn`.

```metall module
nocopy struct Conn { fd Int }

struct Reader { conn &Conn }

fun run(make fun(Arena, &Conn) &Reader, both fun(&Reader, Conn) void) void {
    let @a = Arena()
    let conn = Conn(3)
    both(make(@a, &conn), conn)
}

fun reader(@a Arena, conn &Conn) &Reader {
    @a.new(Reader(conn))
}

fun close(r &Reader, c Conn) void {}

fun main() void {
    run(reader, close)
}
```

```error
test.met:8:27: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        both(make(@a, &conn), conn)
                              ^^^^
    }
    test.met:18:5: `main.reader` and `main.close` are handed to `main.run` here
            run(reader, close)
            ^^^^^^^^^^^^^^^^^^
    test.met:8:10: held here
            both(make(@a, &conn), conn)
                 ^^^^^^^^^^^^^^^
    trace:
      test.met:8:19: borrowed here
            both(make(@a, &conn), conn)
                          ^^^^^
      test.met:8:19: passed to `main.reader` here
            both(make(@a, &conn), conn)
                          ^^^^^
      test.met:12:5: stored into an arena allocation here
            @a.new(Reader(conn))
            ^^^^^^^^^^^^^^^^^^^^
```

**an f-string cannot interpolate a reference to the value before it moves the value**

`conn` in `take(conn)` is reported. The f-string keeps `r` to print it later,
and `r` points at the `id` inside `conn`.

```metall module
struct Id { v Int }
pub fun Id.fmt(id &Id, sw &mut StrWriter) void {}

struct Port { v Int }
pub fun Port.fmt(p Port, sw &mut StrWriter) void {}

nocopy struct Conn { id Id }

fun take(c Conn) Port { Port(80) }

fun show(message FStr) void {}

fun main() void {
    let conn = Conn(Id(3))
    let r = &conn.id
    show(f"{r}{take(conn)}")
}
```

```error
test.met:16:21: `conn` cannot be moved: `r` may point at it and is used earlier in the same expression
        let r = &conn.id
        show(f"{r}{take(conn)}")
                        ^^^^
    }
    test.met:16:13: used here
            show(f"{r}{take(conn)}")
                    ^
    trace:
      test.met:15:13: borrowed here
            let r = &conn.id
                    ^^^^^^^^
      test.met:15:5: stored into `r` here
            let r = &conn.id
            ^^^^^^^^^^^^^^^^
```

**an argument is held in a statement outside a function as well**

`conn` in `held(hold(&conn), conn)` is reported.

```metall
{
    nocopy struct Conn { fd Int }
    struct Holder { r &Conn }
    fun hold(r &Conn) Holder { Holder(r) }
    fun held(holder Holder, c Conn) void {}
    let conn = Conn(3)
    held(hold(&conn), conn)
}
```

```error
test.met:7:23: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        held(hold(&conn), conn)
                          ^^^^
    }
    test.met:7:10: held here
            held(hold(&conn), conn)
                 ^^^^^^^^^^^
```

**an argument that is wrapped into an optional still counts**

`conn` in `keep(conn.fd_ref(), conn)` is reported. `keep` takes a `?&Int`, and
the optional holds the reference into `conn`.

```metall module
nocopy struct Conn { fd Int }

fun Conn.fd_ref(c &Conn) &Int { &c.fd }

fun keep(fd ?&Int, c Conn) void {}

fun main() void {
    let conn = Conn(3)
    keep(conn.fd_ref(), conn)
}
```

```error
test.met:9:25: `conn` cannot be moved: an earlier part of the same expression may point at it
        let conn = Conn(3)
        keep(conn.fd_ref(), conn)
                            ^^^^
    }
    test.met:9:10: held here
            keep(conn.fd_ref(), conn)
                 ^^^^^^^^^^^^^
```

**a generic body that holds a reference to its `T` while it moves it is fine for a type that can be copied**

Nothing is reported. `keeps(5)` makes `T` an `Int`, so `both(same(&x), x)`
takes a copy of `x`.

```metall module
fun same<T>(r &T) &T { r }

fun both<T>(r &T, x T) void {}

fun keeps<T>(x T) void {
    both(same(&x), x)
}

fun main() void {
    keeps(5)
}
```

```error
```

**a generic body that holds a reference to its `T` while it moves it is an error for a nocopy type**

`keeps(Conn(3))` is reported. It makes `T` a `Conn`, so `both(same(&x), x)`
moves `x` while it holds a reference to it. The body is right for `keeps(5)`,
so the error stands at the call that passes the `Conn`.

```metall module
nocopy struct Conn { fd Int }

fun same<T>(r &T) &T { r }

fun both<T>(r &T, x T) void {}

fun keeps<T>(x T) void {
    both(same(&x), x)
}

fun main() void {
    keeps(5)
    keeps(Conn(3))
}
```

```error
test.met:13:5: `main.keeps<Conn>` cannot be used with a nocopy type
        keeps(5)
        keeps(Conn(3))
        ^^^^^^^^^^^^^^
    }
    test.met:8:20: `x` cannot be moved: an earlier part of the same expression may point at it
            both(same(&x), x)
                           ^
    test.met:8:10: held here
            both(same(&x), x)
                 ^^^^^^^^
```

## A moved value that points into itself

A move puts the value in a new place. A pointer inside the value still points
where it pointed before. When that is the place the value leaves, the value
would go on pointing at its old self. So a value that may point into itself
cannot be moved.

The error stands at the move. Its trace shows the steps that made the pointer.

**a value that holds a view into its own buffer cannot be moved**

`drain(reader)` is reported. `reader.rest` points at `reader.buf`. After the
move the value would have a new buffer, and `rest` would still point at the
old one. The trace shows the line that stored the view.

```metall module
nocopy struct Reader {
    buf [4]U8
    rest []U8
}

fun drain(r Reader) void {}

fun main() void {
    mut reader = Reader([1, 2, 3, 4], [])
    reader.rest = reader.buf[..]
    drain(reader)
}
```

```error
test.met:11:11: `reader` cannot be moved: it may point at itself
        reader.rest = reader.buf[..]
        drain(reader)
              ^^^^^^
    }
    trace:
      test.met:10:5: stored into `reader` here
            reader.rest = reader.buf[..]
            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
```

**a value that points into itself cannot be moved into another name**

`n` in `let m = n` is reported. `n.me` points at `n.fd`, and `m.me` would
still point there.

```metall module
nocopy struct Node {
    fd Int
    me &Int
}

fun main() void {
    let zero = 0
    mut n = Node(1, &zero)
    n.me = &n.fd
    let m = n
}
```

```error
test.met:10:13: `n` cannot be moved: it may point at itself
        n.me = &n.fd
        let m = n
                ^
    }
    trace:
      test.met:9:12: borrowed here
            n.me = &n.fd
                   ^^^^^
      test.met:9:5: stored into `n` here
            n.me = &n.fd
            ^^^^^^^^^^^^
```

**a value that a function tied to itself cannot be moved**

`take(n)` is reported. `tie` stores a reference to `n.fd` in `n.me`.

```metall module
nocopy struct Node {
    fd Int
    me &Int
}

fun take(n Node) void {}

fun tie(n &mut Node) void { n.me = &n.fd }

fun main() void {
    let zero = 0
    mut n = Node(1, &zero)
    tie(&mut n)
    take(n)
}
```

```error
test.met:14:10: `n` cannot be moved: it may point at itself
        tie(&mut n)
        take(n)
             ^
    }
    trace:
      test.met:13:9: borrowed here
            tie(&mut n)
                ^^^^^^
      test.met:13:9: passed to `main.tie` here
            tie(&mut n)
                ^^^^^^
      test.met:8:36: borrowed here
        fun tie(n &mut Node) void { n.me = &n.fd }
                                           ^^^^^
      test.met:8:29: stored into `n` here
        fun tie(n &mut Node) void { n.me = &n.fd }
                                    ^^^^^^^^^^^^
```

**two values that point at each other cannot be moved**

`take(a)` is reported. `a` points at `b`, and `b` points back at `a`. After
the move the value would still reach the place it left, through `b`.

```metall module
nocopy struct Peer {
    fd Int
    other ?&Peer
}

fun take(p Peer) void {}

fun main() void {
    mut a = Peer(1, None())
    mut b = Peer(2, None())
    a.other = &b
    b.other = &a
    take(a)
}
```

```error
test.met:13:10: `a` cannot be moved: it may point at itself
        b.other = &a
        take(a)
             ^
    }
    trace:
      test.met:12:15: borrowed here
            b.other = &a
                      ^^
      test.met:12:15: wrapped into a union here
            b.other = &a
                      ^^
      test.met:12:5: stored into `b` here
            b.other = &a
            ^^^^^^^^^^^^
```

**a value that a fun value got by `&mut` cannot be moved when the fun value tied it to itself**

`take(n)` is reported. `f` is `tie`, which stores `&n.fd` in `n.me`.

```metall module
nocopy struct Node {
    fd Int
    me &Int
}

fun take(n Node) void {}

fun run(f fun(&mut Node) void) void {
    let zero = 0
    mut n = Node(1, &zero)
    f(&mut n)
    take(n)
}

fun tie(n &mut Node) void {
    n.me = &n.fd
}

fun main() void {
    run(tie)
}
```

```error
test.met:12:10: `n` cannot be moved: it may point at itself
        f(&mut n)
        take(n)
             ^
    }
    test.met:20:5: `main.tie` is handed to `main.run` here
            run(tie)
            ^^^^^^^^
    trace:
      test.met:11:7: borrowed here
            f(&mut n)
              ^^^^^^
      test.met:11:7: passed to `main.tie` here
            f(&mut n)
              ^^^^^^
      test.met:16:12: borrowed here
            n.me = &n.fd
                   ^^^^^
      test.met:16:5: stored into `n` here
            n.me = &n.fd
            ^^^^^^^^^^^^
```

**a name that pointed into itself still counts after it got a new value**

`take(n)` is reported, although the `Node` that `n` holds by then points at
`zero`. Where a name points is not followed from line to line. `n` pointed
into itself once, so it counts. The trace shows the store from before the
assignment.

```metall module
nocopy struct Node {
    fd Int
    me &Int
}

fun take(n Node) void {}

fun main() void {
    let zero = 0
    mut n = Node(1, &zero)
    n.me = &n.fd
    n = Node(2, &zero)
    take(n)
}
```

```error
test.met:13:10: `n` cannot be moved: it may point at itself
        n = Node(2, &zero)
        take(n)
             ^
    }
    trace:
      test.met:11:12: borrowed here
            n.me = &n.fd
                   ^^^^^
      test.met:11:5: stored into `n` here
            n.me = &n.fd
            ^^^^^^^^^^^^
```

**a returned value that points into itself is reported as an escape only**

`&n.fd` is reported, once. The reference cannot leave `make` inside the
`Node`. Returning `n` is also a move of a value that points into itself, and
that is not reported a second time.

```metall module
nocopy struct Node {
    fd Int
    me &Int
}

fun make(zero &Int) Node {
    mut n = Node(1, zero)
    n.me = &n.fd
    n
}
```

```error
test.met:8:12: reference escaping its allocation scope (via block result)
        mut n = Node(1, zero)
        n.me = &n.fd
               ^^^^^
        n
    trace:
      test.met:8:12: borrowed here
            n.me = &n.fd
                   ^^^^^
      test.met:8:5: stored into `n` here
            n.me = &n.fd
            ^^^^^^^^^^^^
      test.met:9:5: escapes here
            n
            ^
```

**a value that points into itself and is returned through a call is reported as an escape only**

`&n.fd` is reported, once. `wrap(n)` moves `n`, and what `wrap` hands back
leaves `make` with the reference in it. The move is not reported a second
time.

```metall module
nocopy struct Node {
    fd Int
    me &Int
}

fun wrap(n Node) Node { n }

fun make(zero &Int) Node {
    mut n = Node(1, zero)
    n.me = &n.fd
    wrap(n)
}
```

```error
test.met:10:12: reference escaping its allocation scope (via block result)
        mut n = Node(1, zero)
        n.me = &n.fd
               ^^^^^
        wrap(n)
    trace:
      test.met:10:12: borrowed here
            n.me = &n.fd
                   ^^^^^
      test.met:10:5: stored into `n` here
            n.me = &n.fd
            ^^^^^^^^^^^^
      test.met:11:10: passed to `main.wrap` here
            wrap(n)
                 ^
      test.met:11:5: returned from `main.wrap` here
            wrap(n)
            ^^^^^^^
      test.met:11:5: escapes here
            wrap(n)
            ^^^^^^^
```

**a move of a value that points into itself is not reported while its pointer is reported as an escape**

`&n.fd` is reported, once. Its trace ends at `out.* = n.me`, where the
reference leaves `leak`. `take(n)` moves a value that points into itself, but
the pointer is reported already. Without the line `out.* = n.me`, `take(n)`
is reported.

```metall module
nocopy struct Node {
    fd Int
    me &Int
}

fun take(n Node) void {}

fun leak(out &mut &Int, zero &Int) void {
    mut n = Node(1, zero)
    n.me = &n.fd
    out.* = n.me
    take(n)
}
```

```error
test.met:10:12: reference escaping its allocation scope (via deref assignment)
        mut n = Node(1, zero)
        n.me = &n.fd
               ^^^^^
        out.* = n.me
    trace:
      test.met:10:12: borrowed here
            n.me = &n.fd
                   ^^^^^
      test.met:10:5: stored into `n` here
            n.me = &n.fd
            ^^^^^^^^^^^^
      test.met:11:5: escapes here
            out.* = n.me
            ^^^^^^^^^^^^
```

**a value that points at another local can be moved**

Nothing is reported. `reader` points at `conn` and not into itself.

```metall module
nocopy struct Conn { fd Int }

nocopy struct Reader { conn &Conn }

fun drain(r Reader) void {}

fun main() void {
    let conn = Conn(3)
    let reader = Reader(&conn)
    drain(reader)
}
```

```error
```

**a list whose nodes point at each other in an arena can be moved**

Nothing is reported. `list` points at the nodes in `@a`, and the nodes point
at each other. None of them points at `list`.

```metall module
struct Node {
    value Int
    next ?&Node
}

nocopy struct List { head ?&Node }

fun take(l List) void {}

fun main() void {
    let @a = Arena()
    let first = @a.new(Node(1, None()))
    let second = @a.new(Node(2, first))
    let list = List(second)
    take(list)
}
```

```error
```

**a value that was made from a reference to its own name can be moved**

Nothing is reported. `refresh` reads `conn.buf` and hands back a new `Conn`
with the same slice. The slice points at the bytes in `@a` and not at `conn`.

```metall module
nocopy struct Conn { buf []U8 }

fun send(c Conn) void {}

fun refresh(c &Conn) Conn { Conn(c.buf) }

fun main() void {
    let @a = Arena()
    mut conn = Conn(@a.slice.<U8>(4, 0))
    conn = refresh(&conn)
    send(conn)
}
```

```error
```

**a value that a function changed through `&mut` can be moved**

Nothing is reported. `touch` gets `&mut n` and only writes `n.fd`. It stores
no pointer.

```metall module
nocopy struct Node {
    fd Int
    me &Int
}

fun take(n Node) void {}

fun touch(n &mut Node) void { n.fd = 2 }

fun main() void {
    let zero = 0
    mut n = Node(1, &zero)
    touch(&mut n)
    take(n)
}
```

```error
```

**a value that a fun value got by `&mut` can be moved when the fun value did not tie it to itself**

Nothing is reported. `f` is `renumber`, which writes a number into `conn` and
stores no reference there.

```metall module
nocopy struct Conn {
    fd Int
    buf []U8
}

fun send(c Conn) void {}

fun run(f fun(&mut Conn) void, buf []U8) void {
    mut conn = Conn(1, buf)
    f(&mut conn)
    send(conn)
}

fun renumber(c &mut Conn) void {
    c.fd = 2
}

fun main() void {
    let bytes = [U8(1), U8(2)]
    run(renumber, bytes[..])
}
```

```error
```

**a value that holds an arena handle can be lent to a fun value and moved**

Nothing is reported. `visit` is `remember`, which puts a reference to `conn`
into the arena of `conn`. `conn` holds only the handle, and a handle reads
nothing that is in its arena.

```metall module
nocopy struct Conn {
    fd Int
    @a Arena
}

fun send(c Conn) void {}

fun run(visit fun(&Conn) void) void {
    let @a = Arena()
    let conn = Conn(3, @a)
    visit(&conn)
    send(conn)
}

fun remember(c &Conn) void {
    let kept = c.@a.new(c)
    DebugIntern.print_int(kept.*.fd)
}

fun main() void {
    run(remember)
}
```

```error
```

## A move that only a nocopy type makes in a generic function

A generic function is checked for every type it is used with. `take(x)` takes
a copy of an `Int` and moves a `Conn`. So one body can be right for an `Int`
and wrong for a `Conn`.

Such an error stands where the function is asked for with the nocopy type,
because that is the line the caller can change. Its message says that the
function cannot be used with a nocopy type, and names the function with its
type argument. The first note is the error that the body gets for that type,
at its own line.

The line to blame is the first one that gives a generic function a nocopy
type. A function that only hands its own type on to a second one is not to
blame, so the error stands at the call that passed the type first. A function
that passes a nocopy type of its own to a second one is to blame itself.

A body that moves a nocopy value whatever its type argument is gets the error
in the body, like a plain function.

**a nocopy type that is handed on to a second generic function is reported at the call that passed it first**

`hands_on(Conn(3))` is reported. It makes `T` a `Conn`, and `hands_on` gives
`x` to `keeps`, which moves it while `r` points at it. The message names
`hands_on<Conn>`, which the reported line shows. The note shows the move in
the body of `keeps`.

```metall module
nocopy struct Conn { fd Int }

fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun keeps<T>(x T) void {
    let r = &x
    take(x)
    peek(r)
}

fun hands_on<T>(x T) void {
    keeps(x)
}

fun main() void {
    hands_on(Conn(3))
}
```

```error
test.met:18:5: `main.hands_on<Conn>` cannot be used with a nocopy type
    fun main() void {
        hands_on(Conn(3))
        ^^^^^^^^^^^^^^^^^
    }
    test.met:9:10: `x` cannot be moved: `r` may point at it and is used afterwards
            take(x)
                 ^
    test.met:10:10: used here
            peek(r)
                 ^
    trace:
      test.met:8:13: borrowed here
            let r = &x
                    ^^
      test.met:8:5: stored into `r` here
            let r = &x
            ^^^^^^^^^^
```

**a generic function that passes a nocopy type of its own to a second one is reported at that call**

`keeps(Conn(1))` in `makes` is reported, and `makes(5)` is not. `makes` passes
a `Conn` whatever its own `T` is, so its caller cannot change anything.

```metall module
nocopy struct Conn { fd Int }

fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun keeps<T>(x T) void {
    let r = &x
    take(x)
    peek(r)
}

fun makes<T>(x T) void {
    keeps(Conn(1))
}

fun main() void {
    makes(5)
}
```

```error
test.met:14:5: `main.keeps<Conn>` cannot be used with a nocopy type
    fun makes<T>(x T) void {
        keeps(Conn(1))
        ^^^^^^^^^^^^^^
    }
    test.met:9:10: `x` cannot be moved: `r` may point at it and is used afterwards
            take(x)
                 ^
    test.met:10:10: used here
            peek(r)
                 ^
    trace:
      test.met:8:13: borrowed here
            let r = &x
                    ^^
      test.met:8:5: stored into `r` here
            let r = &x
            ^^^^^^^^^^
```

**a generic function that nothing calls is reported for a nocopy type that it passes to a second one**

`keeps(Conn(1))` in `makes` is reported although nothing calls `makes`. The
call passes a `Conn` for every `T`, so no call of `makes` is needed to know
that it is wrong.

```metall module
nocopy struct Conn { fd Int }

fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun keeps<T>(x T) void {
    let r = &x
    take(x)
    peek(r)
}

fun makes<T>(x T) void {
    keeps(Conn(1))
}
```

```error
test.met:14:5: `main.keeps<Conn>` cannot be used with a nocopy type
    fun makes<T>(x T) void {
        keeps(Conn(1))
        ^^^^^^^^^^^^^^
    }
    test.met:9:10: `x` cannot be moved: `r` may point at it and is used afterwards
            take(x)
                 ^
    test.met:10:10: used here
            peek(r)
                 ^
    trace:
      test.met:8:13: borrowed here
            let r = &x
                    ^^
      test.met:8:5: stored into `r` here
            let r = &x
            ^^^^^^^^^^
```

**two nocopy types that a generic function cannot take are each reported at their own call**

`keeps(Conn(3))` and `keeps(File(4))` are both reported. Each call asks for
`keeps` with a type of its own, so each message names another one.

```metall module
nocopy struct Conn { fd Int }

nocopy struct File { fd Int }

fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun keeps<T>(x T) void {
    let r = &x
    take(x)
    peek(r)
}

fun main() void {
    keeps(Conn(3))
    keeps(File(4))
}
```

```error
test.met:16:5: `main.keeps<Conn>` cannot be used with a nocopy type
    fun main() void {
        keeps(Conn(3))
        ^^^^^^^^^^^^^^
        keeps(File(4))
    test.met:11:10: `x` cannot be moved: `r` may point at it and is used afterwards
            take(x)
                 ^
    test.met:12:10: used here
            peek(r)
                 ^
    trace:
      test.met:10:13: borrowed here
            let r = &x
                    ^^
      test.met:10:5: stored into `r` here
            let r = &x
            ^^^^^^^^^^

test.met:17:5: `main.keeps<File>` cannot be used with a nocopy type
        keeps(Conn(3))
        keeps(File(4))
        ^^^^^^^^^^^^^^
    }
    test.met:11:10: `x` cannot be moved: `r` may point at it and is used afterwards
            take(x)
                 ^
    test.met:12:10: used here
            peek(r)
                 ^
    trace:
      test.met:10:13: borrowed here
            let r = &x
                    ^^
      test.met:10:5: stored into `r` here
            let r = &x
            ^^^^^^^^^^
```

**two calls that pass the same nocopy type are reported once, at the first call**

Only `keeps(Conn(3))` is reported. `keeps(Conn(4))` asks for the same `keeps`
with the same type, and that one is checked once.

```metall module
nocopy struct Conn { fd Int }

fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun keeps<T>(x T) void {
    let r = &x
    take(x)
    peek(r)
}

fun main() void {
    keeps(Conn(3))
    keeps(Conn(4))
}
```

```error
test.met:14:5: `main.keeps<Conn>` cannot be used with a nocopy type
    fun main() void {
        keeps(Conn(3))
        ^^^^^^^^^^^^^^
        keeps(Conn(4))
    test.met:9:10: `x` cannot be moved: `r` may point at it and is used afterwards
            take(x)
                 ^
    test.met:10:10: used here
            peek(r)
                 ^
    trace:
      test.met:8:13: borrowed here
            let r = &x
                    ^^
      test.met:8:5: stored into `r` here
            let r = &x
            ^^^^^^^^^^
```

**a generic body that moves a nocopy value of its own is reported in the body**

`take(conn)` is reported, and `makes(5)` is not. `conn` is a `Conn` whatever
`T` is, so no call can make this body right.

```metall module
nocopy struct Conn { fd Int }

fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun makes<T>(x T) void {
    let conn = Conn(1)
    let r = &conn
    take(conn)
    peek(r)
}

fun main() void {
    makes(5)
}
```

```error
test.met:10:10: `conn` cannot be moved: `r` may point at it and is used afterwards
        let r = &conn
        take(conn)
             ^^^^
        peek(r)
    test.met:11:10: used here
            peek(r)
                 ^
    trace:
      test.met:9:13: borrowed here
            let r = &conn
                    ^^^^^
      test.met:9:5: stored into `r` here
            let r = &conn
            ^^^^^^^^^^^^^
```

**a closure in a generic body that moves the nocopy type is reported at the call of the function**

`keeps(Conn(3))` is reported. The closure `run` takes a `T`, which is a `Conn`
here, and moves `y` while `r` points at it. The note shows the move inside the
closure.

```metall module
nocopy struct Conn { fd Int }

fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun keeps<T>(x T) void {
    let run = fun(y T) void {
        let r = &y
        take(y)
        peek(r)
    }
    run(x)
}

fun main() void {
    keeps(Conn(3))
}
```

```error
test.met:17:5: `main.keeps<Conn>` cannot be used with a nocopy type
    fun main() void {
        keeps(Conn(3))
        ^^^^^^^^^^^^^^
    }
    test.met:10:14: `y` cannot be moved: `r` may point at it and is used afterwards
                take(y)
                     ^
    test.met:11:14: used here
                peek(r)
                     ^
    trace:
      test.met:9:17: borrowed here
                let r = &y
                        ^^
      test.met:9:9: stored into `r` here
                let r = &y
                ^^^^^^^^^^
```

**a method of a generic struct that moves the nocopy type is reported at its call**

`Box(Conn(3)).forward()` is reported. A `Box<Conn>` holds a `Conn`, so it
cannot be copied, and `take(b)` moves `b` while `r` points at it. The message
names the method with the type that the struct holds.

```metall module
nocopy struct Conn { fd Int }

struct Box<T> { v T }

fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun Box.forward(b Box<T>) void {
    let r = &b
    take(b)
    peek(r)
}

fun main() void {
    Box(Conn(3)).forward()
}
```

```error
test.met:16:5: `main.Box.forward<Conn>` cannot be used with a nocopy type
    fun main() void {
        Box(Conn(3)).forward()
        ^^^^^^^^^^^^^^^^^^^^^^
    }
    test.met:11:10: `b` cannot be moved: `r` may point at it and is used afterwards
            take(b)
                 ^
    test.met:12:10: used here
            peek(r)
                 ^
    trace:
      test.met:10:13: borrowed here
            let r = &b
                    ^^
      test.met:10:5: stored into `r` here
            let r = &b
            ^^^^^^^^^^
```

**a generic function taken as a value for a nocopy type is reported where it is taken**

`keeps.<Conn>` is reported. Nothing calls `f`, but naming `keeps` with a
`Conn` already asks for it.

```metall module
nocopy struct Conn { fd Int }

fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun keeps<T>(x T) void {
    let r = &x
    take(x)
    peek(r)
}

fun main() void {
    let f = keeps.<Conn>
}
```

```error
test.met:14:13: `main.keeps<Conn>` cannot be used with a nocopy type
    fun main() void {
        let f = keeps.<Conn>
                ^^^^^^^^^^^^
    }
    test.met:9:10: `x` cannot be moved: `r` may point at it and is used afterwards
            take(x)
                 ^
    test.met:10:10: used here
            peek(r)
                 ^
    trace:
      test.met:8:13: borrowed here
            let r = &x
                    ^^
      test.met:8:5: stored into `r` here
            let r = &x
            ^^^^^^^^^^
```

**a generic body that ties a value of the nocopy type to itself is reported at the call**

`ties(Conn(2), &conn)` is reported. A `Link<Conn>` cannot be copied, so
`take(link)` moves `link` while `link.me` points at `link.v`.

```metall module
nocopy struct Conn { fd Int }

struct Link<T> {
    v T
    me &T
}

fun take<T>(x T) void {}

fun ties<T>(x T, other &T) void {
    mut link = Link(x, other)
    link.me = &link.v
    take(link)
}

fun main() void {
    let conn = Conn(1)
    ties(Conn(2), &conn)
}
```

```error
test.met:18:5: `main.ties<Conn>` cannot be used with a nocopy type
        let conn = Conn(1)
        ties(Conn(2), &conn)
        ^^^^^^^^^^^^^^^^^^^^
    }
    test.met:13:10: `link` cannot be moved: it may point at itself
            take(link)
                 ^^^^
    trace:
      test.met:12:15: borrowed here
            link.me = &link.v
                      ^^^^^^^
      test.met:12:5: stored into `link` here
            link.me = &link.v
            ^^^^^^^^^^^^^^^^^
```

**a generic function that nothing calls is not reported for a move that only a nocopy type makes**

Nothing is reported. No call makes `T` a nocopy type, and for a type that can
be copied `take(x)` takes a copy.

```metall module
fun take<T>(x T) void {}

fun peek<T>(x &T) void {}

fun keeps<T>(x T) void {
    let r = &x
    take(x)
    peek(r)
}
```

```error
```

## A moved field and what points into its struct

Handing a `nocopy` field on by value moves it out of its struct. The struct
stays where it is, without that field. A name that points at the moved field
could still reach it, so such a name cannot be used once the field is moved.
A name that points at another field of the struct is not affected.

The error stands at the move and names the moved field.

**a reference to a struct cannot be used after one of its fields was moved**

`send(pair.left)` is reported. `r` points at `pair`, and `r.left.fd` reads the
moved field after the move.

```metall module
nocopy struct Conn { fd Int }

struct Pair {
    left Conn
    right Conn
}

fun send(c Conn) void {}

fun main() void {
    let pair = Pair(Conn(1), Conn(2))
    let r = &pair
    send(pair.left)
    DebugIntern.print_int(r.left.fd)
}
```

```error
test.met:13:10: `pair.left` cannot be moved: `r` may point at it and is used afterwards
        let r = &pair
        send(pair.left)
             ^^^^^^^^^
        DebugIntern.print_int(r.left.fd)
    test.met:14:27: used here
            DebugIntern.print_int(r.left.fd)
                                  ^
    trace:
      test.met:12:13: borrowed here
            let r = &pair
                    ^^^^^
      test.met:12:5: stored into `r` here
            let r = &pair
            ^^^^^^^^^^^^^
```

**a reference to a field cannot be used after that field was moved**

`send(pair.left)` is reported. `r` points at `pair.left`, and `r.fd` runs
after the move.

```metall module
nocopy struct Conn { fd Int }

struct Pair {
    left Conn
    right Conn
}

fun send(c Conn) void {}

fun main() void {
    let pair = Pair(Conn(1), Conn(2))
    let r = &pair.left
    send(pair.left)
    DebugIntern.print_int(r.fd)
}
```

```error
test.met:13:10: `pair.left` cannot be moved: `r` may point at it and is used afterwards
        let r = &pair.left
        send(pair.left)
             ^^^^^^^^^
        DebugIntern.print_int(r.fd)
    test.met:14:27: used here
            DebugIntern.print_int(r.fd)
                                  ^
    trace:
      test.met:12:13: borrowed here
            let r = &pair.left
                    ^^^^^^^^^^
      test.met:12:5: stored into `r` here
            let r = &pair.left
            ^^^^^^^^^^^^^^^^^^
```

**a reference to one field can be used after another field was moved**

Nothing is reported. `r` points at `pair.right`, which keeps its value when
`pair.left` moves.

```metall module
nocopy struct Conn { fd Int }

struct Pair {
    left Conn
    right Conn
}

fun send(c Conn) void {}

fun main() void {
    let pair = Pair(Conn(1), Conn(2))
    let r = &pair.right
    send(pair.left)
    DebugIntern.print_int(r.fd)
}
```

```error
```

**a field that points at a moved field of its struct cannot be used afterwards**

`send(n.conn)` is reported. `n.me` points at `n.conn`, and `n.me.fd` runs
after the move.

```metall module
nocopy struct Conn { fd Int }

struct Node {
    conn Conn
    me &Conn
}

fun send(c Conn) void {}

fun main() void {
    let far = Conn(9)
    mut n = Node(Conn(1), &far)
    n.me = &n.conn
    send(n.conn)
    DebugIntern.print_int(n.me.fd)
}
```

```error
test.met:14:10: `n.conn` cannot be moved: `n` may point at it and is used afterwards
        n.me = &n.conn
        send(n.conn)
             ^^^^^^
        DebugIntern.print_int(n.me.fd)
    test.met:15:27: used here
            DebugIntern.print_int(n.me.fd)
                                  ^
    trace:
      test.met:13:12: borrowed here
            n.me = &n.conn
                   ^^^^^^^
      test.met:13:5: stored into `n` here
            n.me = &n.conn
            ^^^^^^^^^^^^^^
```

**a field that points elsewhere can be used after another field was moved**

Nothing is reported. `n.me` points at `far`, so `n.me.fd` does not reach the
moved `n.conn`.

```metall module
nocopy struct Conn { fd Int }

struct Node {
    conn Conn
    me &Conn
}

fun send(c Conn) void {}

fun main() void {
    let far = Conn(9)
    let n = Node(Conn(1), &far)
    send(n.conn)
    DebugIntern.print_int(n.me.fd)
}
```

```error
```

**a field that points at another field cannot be passed along with that field moved**

`n.conn` as the second argument is reported. `n.me` points at `n.conn`, so
`both` would get a reference to a `Conn` that it also owns.

```metall module
nocopy struct Conn { fd Int }

struct Node {
    conn Conn
    me &Conn
}

fun both(a &Conn, c Conn) void {}

fun main() void {
    let far = Conn(9)
    mut n = Node(Conn(1), &far)
    n.me = &n.conn
    both(n.me, n.conn)
}
```

```error
test.met:14:16: `n.conn` cannot be moved: an earlier part of the same expression may point at it
        n.me = &n.conn
        both(n.me, n.conn)
                   ^^^^^^
    }
    test.met:14:10: held here
            both(n.me, n.conn)
                 ^^^^
    trace:
      test.met:13:12: borrowed here
            n.me = &n.conn
                   ^^^^^^^
      test.met:13:5: stored into `n` here
            n.me = &n.conn
            ^^^^^^^^^^^^^^
```

**a field that points elsewhere can be passed along with another field moved**

Nothing is reported. `n.me` points at `far`, so `both` gets no reference to
the `Conn` that it owns.

```metall module
nocopy struct Conn { fd Int }

struct Node {
    conn Conn
    me &Conn
}

fun both(a &Conn, c Conn) void {}

fun main() void {
    let far = Conn(9)
    let n = Node(Conn(1), &far)
    both(n.me, n.conn)
}
```

```error
```

**a reference to a field that points at another field cannot be passed along with that field moved**

`n.conn` as the second argument is reported. Through `&n.me` the function
`both` could read `n.me`, which points at the `Conn` that `both` also owns.

```metall module
nocopy struct Conn { fd Int }

struct Node {
    conn Conn
    me &Conn
}

fun both(a &&Conn, c Conn) void {}

fun main() void {
    let far = Conn(9)
    mut n = Node(Conn(1), &far)
    n.me = &n.conn
    both(&n.me, n.conn)
}
```

```error
test.met:14:17: `n.conn` cannot be moved: `n` may point at it and is used earlier in the same expression
        n.me = &n.conn
        both(&n.me, n.conn)
                    ^^^^^^
    }
    test.met:14:11: used here
            both(&n.me, n.conn)
                  ^
    trace:
      test.met:13:12: borrowed here
            n.me = &n.conn
                   ^^^^^^^
      test.met:13:5: stored into `n` here
            n.me = &n.conn
            ^^^^^^^^^^^^^^
```

**a reference to a field that points elsewhere can be passed along with another field moved**

Nothing is reported. `n.me` points at `far`, so `both` reaches no `Conn`
that it owns through `&n.me`.

```metall module
nocopy struct Conn { fd Int }

struct Node {
    conn Conn
    me &Conn
}

fun both(a &&Conn, c Conn) void {}

fun main() void {
    let far = Conn(9)
    let n = Node(Conn(1), &far)
    both(&n.me, n.conn)
}
```

```error
```

**a moved field can point at another field of its struct**

Nothing is reported. The `View` points at `reader.conn`, which stays where it
is when `reader.view` moves.

```metall module
nocopy struct Conn { fd Int }

nocopy struct View { conn &Conn }

struct Reader {
    conn Conn
    view View
}

fun consume(v View) void {}

fun main() void {
    let far = Conn(9)
    mut reader = Reader(Conn(1), View(&far))
    reader.view = View(&reader.conn)
    consume(reader.view)
}
```

```error
```

**a moved field that points into itself is an error**

`drain(h.link)` is reported. `h.link.me` points at `h.link.fd`, so the `Link`
that `drain` gets would point at the place it left.

```metall module
nocopy struct Link {
    fd Int
    me &Int
}

struct Holder {
    link Link
    tag Int
}

fun drain(l Link) void {}

fun main() void {
    let far = 9
    mut h = Holder(Link(1, &far), 2)
    h.link.me = &h.link.fd
    drain(h.link)
}
```

```error
test.met:17:11: `h.link` cannot be moved: it may point at itself
        h.link.me = &h.link.fd
        drain(h.link)
              ^^^^^^
    }
    trace:
      test.met:16:17: borrowed here
            h.link.me = &h.link.fd
                        ^^^^^^^^^^
      test.met:16:5: stored into `h` here
            h.link.me = &h.link.fd
            ^^^^^^^^^^^^^^^^^^^^^^
```

**a moved field is not held to what another field points at**

Nothing is reported. `n.me` points at `n.view`, but nothing uses `n.me` after
`consume(n.view)`. The moved `View` itself points at `far`.

```metall module
nocopy struct View { n &Int }

struct Node {
    view View
    me &View
}

fun consume(v View) void {}

fun main() void {
    let far = 9
    let other = View(&far)
    mut n = Node(View(&far), &other)
    n.me = &n.view
    consume(n.view)
}
```

```error
```
