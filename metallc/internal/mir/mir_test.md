# MIR Lowering Tests

Each case parses a module, checks it against the minimal prelude, and lowers
it to MIR. The `mir` dump holds the globals and enum tables the program's own
declarations produce, then every emitted function: numbered locals, resolved
call targets, receivers injected, and defaults filled in. A case may import a
module the suite declares in a `module.<name>` fence.

The dump is in front of the reader, so the prose names what the dump shows:
`ArrayMake`, `IndexPlace`, `Switch`, `ArenaDestroy`, the `const` on a node,
the `__f0` locals lowering introduces. It names nothing that does not appear
there.

## Calls

**Defaults are filled at the call site, in parameter order**

`print_int` is declared `(n Int, fd Int = 1, new_line Bool = true)`. The
omitted `fd` becomes its default 1 at the call and the written
`new_line = false` lands last, so every function is entered with all its
arguments already supplied.

```metall module
fun main() void {
    DebugIntern.print_int(42, new_line = false)
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_int)
      args[0]=IntConst(value=42): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(): Bool
```

**A call on a callee that never arrives emits only the callee**

`boom()` leaves before it can yield a fun, so no call is made and the
argument is never reached.

```metall module
fun boom() never {
    panic("gone")
}

fun main() void {
    boom()(42)
}
```

```mir
Fun(name="test.boom",return=never)
  body=Block(scope=true)
    exprs[0]=Panic()
      message=StrConst(value="gone"): Str

Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=test.boom)
```

**A method call injects the receiver as the first argument**

```metall module
fun byte_of(x Int) U8 {
    x.to_u8_wrapping()
}
```

```mir
Fun(name="test.byte_of",return=U8)
  params[0]=Local(name="x",type=Int)
  locals[0]=Local(name="x",type=Int)
  body=Block(scope=true): U8
    exprs[0]=Call(fun=Int.to_u8_wrapping): U8
      args[0]=Load(): Int
        place=LocalPlace(): Int
          local=Local(name="x",type=Int)
```

**Calling an enum root's method on a subset value passes the value's address**

The receiver parameter `a &AppErr` is a reference, and `e` is an `IOErr`.
`e.is_fatal()` becomes `AppErr.is_fatal(&e)`: the address of an `IOErr` is
an address of an `AppErr`, because every value in the family is the same
`U32`.

```metall module
enum AppErr U32
enum IOErr AppErr = broken_pipe

fun AppErr.is_fatal(a &AppErr) Bool {
    a.* == IOErr.broken_pipe
}

fun check(e IOErr) Bool {
    e.is_fatal()
}
```

```mir
EnumTable(enum=AppErr)
  rows[0]=EnumRow(tag=0)
    fields[0]=StrConst(value="test.IOErr.broken_pipe"): Str
    fields[1]=IntConst(value=0): U32
Fun(name="test.AppErr.is_fatal",return=Bool)
  params[0]=Local(name="a",type=&AppErr)
  locals[0]=Local(name="a",type=&AppErr)
  body=Block(scope=true): Bool
    exprs[0]=Binary(op="=="): Bool
      lhs=Load(): AppErr
        place=DerefPlace(): AppErr
          ptr=Load(): &AppErr
            place=LocalPlace(): &AppErr
              local=Local(name="a",type=&AppErr)
      rhs=IntConst(value=0): IOErr

Fun(name="test.check",return=Bool)
  params[0]=Local(name="e",type=IOErr)
  locals[0]=Local(name="e",type=IOErr)
  body=Block(scope=true): Bool
    exprs[0]=Call(fun=test.AppErr.is_fatal): Bool
      args[0]=AddrOf(): &AppErr
        place=LocalPlace(): IOErr
          local=Local(name="e",type=IOErr)
```

**Named arguments still evaluate where they are written, the receiver first**

Naming arguments lets them be written in any order, and each one still
evaluates where it is written. Written order and parameter order differ here,
so every argument evaluates into a temporary first, the receiver leading
because it stands leftmost: `__f0` takes `pick(c)`, `__f1` takes `tick(1)`,
`__f2` takes `tick(2)`. The call then reads the temporaries in parameter
order, so `a` receives `__f2` and `b` receives `__f1`, and `tick(1)` still
happens before `tick(2)`.

```metall module
struct Counter { base Int }

fun Counter.add(c Counter, a Int, b Int) Int { c.base + a + b }

fun tick(n Int) Int { n }

fun pick(c Counter) Counter { c }

fun main() void {
    let c = Counter(100)
    DebugIntern.print_int(pick(c).add(b = tick(1), a = tick(2)))
}
```

```mir
Fun(name="test.Counter.add",return=Int)
  params[0]=Local(name="c",type=Counter)
  params[1]=Local(index=1,name="a",type=Int)
  params[2]=Local(index=2,name="b",type=Int)
  locals[0]=Local(name="c",type=Counter)
  locals[1]=Local(index=1,name="a",type=Int)
  locals[2]=Local(index=2,name="b",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Binary(op="+"): Int
      lhs=Binary(op="+"): Int
        lhs=Load(): Int
          place=FieldPlace(): Int
            base=LocalPlace(): Counter
              local=Local(name="c",type=Counter)
        rhs=Load(): Int
          place=LocalPlace(): Int
            local=Local(index=1,name="a",type=Int)
      rhs=Load(): Int
        place=LocalPlace(): Int
          local=Local(index=2,name="b",type=Int)

Fun(name="test.tick",return=Int)
  params[0]=Local(name="n",type=Int)
  locals[0]=Local(name="n",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Load(): Int
      place=LocalPlace(): Int
        local=Local(name="n",type=Int)

Fun(name="test.pick",return=Counter)
  params[0]=Local(name="c",type=Counter)
  locals[0]=Local(name="c",type=Counter)
  body=Block(scope=true): Counter
    exprs[0]=Load(): Counter
      place=LocalPlace(): Counter
        local=Local(name="c",type=Counter)

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="c",type=Counter)
  locals[1]=Local(index=1,name="__f0",type=Counter)
  locals[2]=Local(index=2,name="__f1",type=Int)
  locals[3]=Local(index=3,name="__f2",type=Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Counter
        local=Local(name="c",type=Counter)
      value=StructMake(): Counter
        fields[0]=IntConst(value=100): Int
    exprs[1]=Call(fun=DebugIntern.print_int)
      args[0]=Block(): Int
        exprs[0]=Store()
          place=LocalPlace(): Counter
            local=Local(index=1,name="__f0",type=Counter)
          value=Call(fun=test.pick): Counter
            args[0]=Load(): Counter
              place=LocalPlace(): Counter
                local=Local(name="c",type=Counter)
        exprs[1]=Store()
          place=LocalPlace(): Int
            local=Local(index=2,name="__f1",type=Int)
          value=Call(fun=test.tick): Int
            args[0]=IntConst(value=1): Int
        exprs[2]=Store()
          place=LocalPlace(): Int
            local=Local(index=3,name="__f2",type=Int)
          value=Call(fun=test.tick): Int
            args[0]=IntConst(value=2): Int
        exprs[3]=Call(fun=test.Counter.add): Int
          args[0]=Load(): Counter
            place=LocalPlace(): Counter
              local=Local(index=1,name="__f0",type=Counter)
          args[1]=Load(): Int
            place=LocalPlace(): Int
              local=Local(index=3,name="__f2",type=Int)
          args[2]=Load(): Int
            place=LocalPlace(): Int
              local=Local(index=2,name="__f1",type=Int)
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
```

**An argument that a call holds while a later argument moves a nocopy name gets a local of its own**

`conn.buf` is a slice, and `keep` gets it together with the value that moves
out of `conn`. The slice is stored in `__f0` and the call loads `__f0`, so the
slice has a local that can be asked what it points at.

```metall module
nocopy struct Conn { buf []U8 }

fun keep(buf []U8, c Conn) void {}

fun hand_on(conn Conn) void {
    keep(conn.buf, conn)
}
```

```mir
Fun(name="test.keep",return=void)
  params[0]=Local(name="buf",type=[]U8)
  params[1]=Local(index=1,name="c",type=Conn)
  locals[0]=Local(name="buf",type=[]U8)
  locals[1]=Local(index=1,name="c",type=Conn)
  body=Block(scope=true)

Fun(name="test.hand_on",return=void)
  params[0]=Local(name="conn",type=Conn)
  locals[0]=Local(name="conn",type=Conn)
  locals[1]=Local(index=1,name="__f0",type=[]U8)
  body=Block(scope=true)
    exprs[0]=Call(fun=test.keep)
      args[0]=Block(): []U8
        exprs[0]=Store()
          place=LocalPlace(): []U8
            local=Local(index=1,name="__f0",type=[]U8)
          value=Load(): []U8
            place=FieldPlace(): []U8
              base=LocalPlace(): Conn
                local=Local(name="conn",type=Conn)
        exprs[1]=Load(): []U8
          place=LocalPlace(): []U8
            local=Local(index=1,name="__f0",type=[]U8)
      args[1]=Load(): Conn
        place=LocalPlace(): Conn
          local=Local(name="conn",type=Conn)
```

## Constants

**A namespaced constant is inlined from its initializer**

```metall module
fun main() void {
    DebugIntern.print_int(I8.max_value.to_int())
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_int)
      args[0]=Call(fun=I8.to_int): Int
        args[0]=IntConst(value=127): I8
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
```

**A borrowed constant gets storage of its own**

A constant read as a value is inlined, and an inlined value has no address.
`&one` needs one, so `one` becomes the global `test.one` and `__const_init`
writes 1 into it once before `main` runs. `two` is only ever read as a value,
so it has no global.

```metall module
let one = 1
let two = 2

fun get() &Int { &one }

fun main() void {
    DebugIntern.print_int(get().* + two)
}
```

```mir
Global(name="test.one",type=Int)
Fun(name="test.get",return=&Int)
  body=Block(scope=true): &Int
    exprs[0]=AddrOf(): &Int
      place=GlobalPlace(): Int
        global=Global(name="test.one",type=Int)

Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_int)
      args[0]=Binary(op="+"): Int
        lhs=Load(): Int
          place=DerefPlace(): Int
            ptr=Call(fun=test.get): &Int
        rhs=IntConst(value=2): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool

Fun(name="__const_init",return=void)
  body=Block(scope=true)
    exprs[0]=Store()
      place=GlobalPlace(): Int
        global=Global(name="test.one",type=Int)
      value=IntConst(value=1): Int
```

**A borrowed constant declared as a union is stored as the union**

`None()` is wrapped into the `?Int` that `nothing` is declared as, so the
global `test.nothing` is an `Option<Int>`, the type `&nothing` points at.

```metall module
let nothing ?Int = None()

fun get() &?Int {
    &nothing
}
```

```mir
Global(name="test.nothing",type=Option<Int>)
Fun(name="test.get",return=&Option<Int>)
  body=Block(scope=true): &Option<Int>
    exprs[0]=AddrOf(): &Option<Int>
      place=GlobalPlace(): Option<Int>
        global=Global(name="test.nothing",type=Option<Int>)

Fun(name="__const_init",return=void)
  body=Block(scope=true)
    exprs[0]=Store()
      place=GlobalPlace(): Option<Int>
        global=Global(name="test.nothing",type=Option<Int>)
      value=UnionMake(tag=1): Option<Int>
        value=StructMake(): None
```

## Unions

**A variant value returned where a union is expected wraps explicitly**

`make` returns `Foo` and 42 is an `Int`, so the value is wrapped by a
`UnionMake` that carries the variant's tag. `Foo` lists `Str` before `Int`,
which is why the tag is 1.

```metall module
union Foo = Str | Int

fun make() Foo {
    42
}
```

```mir
Fun(name="test.make",return=Foo)
  body=Block(scope=true): Foo
    exprs[0]=UnionMake(tag=1): Foo
      value=IntConst(value=42): Int
```

**A shape function without parameters calls the one of the instance**

```metall module
shape Maker {
    fun new() Maker
}
struct Box<n Int> { v [n]U8 }
fun Box.new() Box<n> { Box<n>([n of 0]) }
fun make<M Maker>() M { M.new() }
fun main() void {
    _ = make.<Box<4>>()
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Call(fun=test.make<Box<4>>): Box<4>

Fun(name="test.make<Box<4>>",return=Box<4>)
  body=Block(scope=true): Box<4>
    exprs[0]=Call(fun=test.Box.new<4>): Box<4>

Fun(name="test.Box.new<4>",return=Box<4>)
  body=Block(scope=true): Box<4>
    exprs[0]=StructMake(): Box<4>
      fields[0]=ArrayFill(len=4): [4]U8
        value=IntConst(value=0): U8
```

**A rune literal stays a Rune if the union has both a Rune and an integer**

```metall module
union Foo = U8 | Rune

fun make() Foo { 'a' }
```

```mir
Fun(name="test.make",return=Foo)
  body=Block(scope=true): Foo
    exprs[0]=UnionMake(tag=1): Foo
      value=IntConst(value=97): Rune
```

**A `return` in a function literal is wrapped if the last expression is a union**

```metall module
union Foo = Str | Int

fun make() Foo { 42 }
fun run<T>(f fun() T) T { f() }

fun main() void {
    _ = run(fun() {
        if true { return 5 }
        make()
    })
}
```

```mir
Fun(name="test.make",return=Foo)
  body=Block(scope=true): Foo
    exprs[0]=UnionMake(tag=1): Foo
      value=IntConst(value=42): Int

Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Call(fun=test.run<Foo>): Foo
        args[0]=ClosureMake(fun=test.main.__fun_lit_0): sync fun() Foo
          env=StructMake(): __env_0

Fun(name="test.run<Foo>",return=Foo)
  params[0]=Local(name="f",type=fun() Foo)
  locals[0]=Local(name="f",type=fun() Foo)
  body=Block(scope=true): Foo
    exprs[0]=CallIndirect(): Foo
      callee=Load(): fun() Foo
        place=LocalPlace(): fun() Foo
          local=Local(name="f",type=fun() Foo)

Fun(name="test.main.__fun_lit_0",return=Foo,closure=true)
  params[0]=Local(name="__ctx",type=&__env_0)
  locals[0]=Local(name="__ctx",type=&__env_0)
  body=Block(scope=true): Foo
    exprs[0]=If()
      cond=BoolConst(value=true): Bool
      then=Block(scope=true)
        exprs[0]=Return()
          value=UnionMake(tag=1): Foo
            value=IntConst(value=5): Int
    exprs[1]=Call(fun=test.make): Foo
```

**The last expression of a function literal is wrapped if a `return` gives back a union**

```metall module
union Foo = Str | Int

fun make() Foo { 42 }
fun run<T>(f fun() T) T { f() }

fun main() void {
    _ = run(fun() {
        if true { return make() }
        5
    })
}
```

```mir
Fun(name="test.make",return=Foo)
  body=Block(scope=true): Foo
    exprs[0]=UnionMake(tag=1): Foo
      value=IntConst(value=42): Int

Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Call(fun=test.run<Foo>): Foo
        args[0]=ClosureMake(fun=test.main.__fun_lit_0): sync fun() Foo
          env=StructMake(): __env_0

Fun(name="test.run<Foo>",return=Foo)
  params[0]=Local(name="f",type=fun() Foo)
  locals[0]=Local(name="f",type=fun() Foo)
  body=Block(scope=true): Foo
    exprs[0]=CallIndirect(): Foo
      callee=Load(): fun() Foo
        place=LocalPlace(): fun() Foo
          local=Local(name="f",type=fun() Foo)

Fun(name="test.main.__fun_lit_0",return=Foo,closure=true)
  params[0]=Local(name="__ctx",type=&__env_0)
  locals[0]=Local(name="__ctx",type=&__env_0)
  body=Block(): Foo
    exprs[0]=UnionMake(tag=1): Foo
      value=Block(scope=true): Int
        exprs[0]=If()
          cond=BoolConst(value=true): Bool
          then=Block(scope=true)
            exprs[0]=Return()
              value=Call(fun=test.make): Foo
        exprs[1]=IntConst(value=5): Int
```

**A `try` in a function literal wraps the error if the last expression is a union**

```metall module
union Foo = Str | Int

fun make() Foo { 42 }
fun run<T>(f fun() T) T { f() }

fun main() void {
    _ = run(fun() {
        _ = try make()
        make()
    })
}
```

```mir
Fun(name="test.make",return=Foo)
  body=Block(scope=true): Foo
    exprs[0]=UnionMake(tag=1): Foo
      value=IntConst(value=42): Int

Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Call(fun=test.run<Foo>): Foo
        args[0]=ClosureMake(fun=test.main.__fun_lit_0): sync fun() Foo
          env=StructMake(): __env_0

Fun(name="test.run<Foo>",return=Foo)
  params[0]=Local(name="f",type=fun() Foo)
  locals[0]=Local(name="f",type=fun() Foo)
  body=Block(scope=true): Foo
    exprs[0]=CallIndirect(): Foo
      callee=Load(): fun() Foo
        place=LocalPlace(): fun() Foo
          local=Local(name="f",type=fun() Foo)

Fun(name="test.main.__fun_lit_0",return=Foo,closure=true)
  params[0]=Local(name="__ctx",type=&__env_0)
  locals[0]=Local(name="__ctx",type=&__env_0)
  locals[1]=Local(index=1,name="__f0",type=Foo)
  locals[2]=Local(index=2,name="__try",type=Str)
  locals[3]=Local(index=3,name="__try_e",type=Int)
  body=Block(scope=true): Foo
    exprs[0]=Block()
      exprs[0]=Block(): Str
        exprs[0]=Store()
          place=LocalPlace(): Foo
            local=Local(index=1,name="__f0",type=Foo)
          value=Call(fun=test.make): Foo
        exprs[1]=Switch(): Str
          subject=Load(): Foo
            place=LocalPlace(): Foo
              local=Local(index=1,name="__f0",type=Foo)
          cases[0]=SwitchCase(tags=[0])
            candidates[0]=SwitchCandidate()
              binding=Local(index=2,name="__try",type=Str)
              body=Block(scope=true): Str
                exprs[0]=Load(): Str
                  place=LocalPlace(): Str
                    local=Local(index=2,name="__try",type=Str)
          else=SwitchElse()
            binding=Local(index=3,name="__try_e",type=Int)
            body=Block(scope=true)
              exprs[0]=Return(propagates=true)
                value=UnionMake(tag=1): Foo
                  value=Load(): Int
                    place=LocalPlace(): Int
                      local=Local(index=3,name="__try_e",type=Int)
    exprs[1]=Call(fun=test.make): Foo
```

**A union-typed parameter wraps its argument at the call site**

`take` is entered with a `Foo` already made, so no body wraps on behalf of its
caller. `Str` is `Foo`'s first variant, so its tag is 0 and the dump leaves it
off.

```metall module
union Foo = Str | Int

fun take(f Foo) void {
}

fun main() void {
    take("hello")
}
```

```mir
Fun(name="test.take",return=void)
  params[0]=Local(name="f",type=Foo)
  locals[0]=Local(name="f",type=Foo)
  body=Block(scope=true)

Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=test.take)
      args[0]=UnionMake(): Foo
        value=StrConst(value="hello"): Str
```

**Union construction wraps the value, assigning a union copies it**

`Foo(42)` wraps the `Int` with tag 1, the same node a return or a call
produces. `x` is already a `Foo`, so `let y Foo = x` is a plain load with no
second wrap, which would otherwise nest a union inside itself.

```metall module
union Foo = Str | Int

fun main() void {
    let x Foo = Foo(42)
    let y Foo = x
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="x",type=Foo)
  locals[1]=Local(index=1,name="y",type=Foo)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Foo
        local=Local(name="x",type=Foo)
      value=UnionMake(tag=1): Foo
        value=IntConst(value=42): Int
    exprs[1]=Store()
      place=LocalPlace(): Foo
        local=Local(index=1,name="y",type=Foo)
      value=Load(): Foo
        place=LocalPlace(): Foo
          local=Local(name="x",type=Foo)
```

## Compound assignment

**`op=` binds the target's address once and reads and writes through it**

`xs[i] += 10` names one element, and which element it is is decided before the
right-hand side runs. The address of `xs[i]` is taken once into a local, so
`i` is read once, the bounds check runs once, and a right-hand side that
changes `i` or `xs` cannot move the element that is being written. The read of
the old value and the store of the sum both go through that one address.

```metall module
fun main() void {
    mut xs = [1, 2, 3]
    mut i = 0
    xs[i] += 10
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[3]Int)
  locals[1]=Local(index=1,name="i",type=Int)
  locals[2]=Local(index=2,name="__f0",type=&mut Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [3]Int
        local=Local(name="xs",type=[3]Int)
      value=ArrayMake(const=true): [3]Int
        elems[0]=IntConst(value=1): Int
        elems[1]=IntConst(value=2): Int
        elems[2]=IntConst(value=3): Int
    exprs[1]=Store()
      place=LocalPlace(): Int
        local=Local(index=1,name="i",type=Int)
      value=IntConst(value=0): Int
    exprs[2]=Block()
      exprs[0]=Store()
        place=LocalPlace(): &mut Int
          local=Local(index=2,name="__f0",type=&mut Int)
        value=AddrOf(mut=true): &mut Int
          place=IndexPlace(): Int
            base=LocalPlace(): [3]Int
              local=Local(name="xs",type=[3]Int)
            index=Load(): Int
              place=LocalPlace(): Int
                local=Local(index=1,name="i",type=Int)
      exprs[1]=Store()
        place=DerefPlace(): Int
          ptr=Load(): &mut Int
            place=LocalPlace(): &mut Int
              local=Local(index=2,name="__f0",type=&mut Int)
        value=Binary(op="+"): Int
          lhs=Load(): Int
            place=DerefPlace(): Int
              ptr=Load(): &mut Int
                place=LocalPlace(): &mut Int
                  local=Local(index=2,name="__f0",type=&mut Int)
          rhs=IntConst(value=10): Int
```

## Control flow

**A conditional loop is a plain loop with if/break by the time MIR sees it**

MIR has one loop node. `for i < n` becomes a `Loop` whose body tests the
condition first and breaks in the else, so the condition is checked before
each iteration and `count` returns the first `i` that fails it.

```metall module
fun count(n Int) Int {
    mut i = 0
    for i < n {
        i += 1
    }
    i
}

fun main() void {
    DebugIntern.print_int(count(3))
}
```

```mir
Fun(name="test.count",return=Int)
  params[0]=Local(name="n",type=Int)
  locals[0]=Local(name="n",type=Int)
  locals[1]=Local(index=1,name="i",type=Int)
  locals[2]=Local(index=2,name="__f0",type=&mut Int)
  body=Block(scope=true): Int
    exprs[0]=Store()
      place=LocalPlace(): Int
        local=Local(index=1,name="i",type=Int)
      value=IntConst(value=0): Int
    exprs[1]=Loop()
      body=Block(scope=true)
        exprs[0]=If()
          cond=Binary(op="<"): Bool
            lhs=Load(): Int
              place=LocalPlace(): Int
                local=Local(index=1,name="i",type=Int)
            rhs=Load(): Int
              place=LocalPlace(): Int
                local=Local(name="n",type=Int)
          then=Block(scope=true)
            exprs[0]=Block()
              exprs[0]=Store()
                place=LocalPlace(): &mut Int
                  local=Local(index=2,name="__f0",type=&mut Int)
                value=AddrOf(mut=true): &mut Int
                  place=LocalPlace(): Int
                    local=Local(index=1,name="i",type=Int)
              exprs[1]=Store()
                place=DerefPlace(): Int
                  ptr=Load(): &mut Int
                    place=LocalPlace(): &mut Int
                      local=Local(index=2,name="__f0",type=&mut Int)
                value=Binary(op="+"): Int
                  lhs=Load(): Int
                    place=DerefPlace(): Int
                      ptr=Load(): &mut Int
                        place=LocalPlace(): &mut Int
                          local=Local(index=2,name="__f0",type=&mut Int)
                  rhs=IntConst(value=1): Int
          else=Block(scope=true)
            exprs[0]=Break()
    exprs[2]=Load(): Int
      place=LocalPlace(): Int
        local=Local(index=1,name="i",type=Int)

Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_int)
      args[0]=Call(fun=test.count): Int
        args[0]=IntConst(value=3): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
```

## Defer

Defer does not exist in MIR: lowering duplicates each armed defer body at
every exit of its scope. Panics abort without unwinding, so no exit is
synthesized for them.

**A return duplicates every armed defer body before it, last armed first**

```metall module
fun main() void {
    defer { DebugIntern.print_int(1) }
    defer { DebugIntern.print_int(2) }
    return void
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Block()
      exprs[1]=Block(scope=true)
        exprs[0]=Call(fun=DebugIntern.print_int)
          args[0]=IntConst(value=2): Int
          args[1]=IntConst(value=1): Int
          args[2]=BoolConst(value=true): Bool
      exprs[2]=Block(scope=true)
        exprs[0]=Call(fun=DebugIntern.print_int)
          args[0]=IntConst(value=1): Int
          args[1]=IntConst(value=1): Int
          args[2]=BoolConst(value=true): Bool
      exprs[3]=Return()
        value=Block()
```

**A break duplicates only the defers armed inside the loop**

`break` leaves the loop's scope and nothing wider, so the defer armed in the
loop runs at the break and the one armed in `main` runs after the loop, where
`main`'s scope ends.

```metall module
fun main() void {
    defer { DebugIntern.print_int(1) }
    for {
        defer { DebugIntern.print_int(2) }
        break
    }
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Loop()
      body=Block(scope=true)
        exprs[0]=Block()
          exprs[0]=Block(scope=true)
            exprs[0]=Call(fun=DebugIntern.print_int)
              args[0]=IntConst(value=2): Int
              args[1]=IntConst(value=1): Int
              args[2]=BoolConst(value=true): Bool
          exprs[1]=Break()
    exprs[1]=Block(scope=true)
      exprs[0]=Call(fun=DebugIntern.print_int)
        args[0]=IntConst(value=1): Int
        args[1]=IntConst(value=1): Int
        args[2]=BoolConst(value=true): Bool
```

**A `!void` body that ends in a defer or a declaration still returns success**

`touch` keeps its success in `__f0` while the defer runs, then returns it.

```metall module
fun note() void {}

fun touch() !void {
    defer {
        note()
    }
}

fun declare() !void {
    struct Point {
        x Int
    }
}
```

```mir
Fun(name="test.note",return=void)
  body=Block(scope=true)

Fun(name="test.touch",return=Result<void>)
  locals[0]=Local(name="__f0",type=Result<void>)
  body=Block(scope=true): Result<void>
    exprs[0]=Store()
      place=LocalPlace(): Result<void>
        local=Local(name="__f0",type=Result<void>)
      value=UnionMake(): Result<void>
        value=Block()
    exprs[1]=Block(scope=true)
      exprs[0]=Call(fun=test.note)
    exprs[2]=Load(): Result<void>
      place=LocalPlace(): Result<void>
        local=Local(name="__f0",type=Result<void>)

Fun(name="test.declare",return=Result<void>)
  body=Block(scope=true): Result<void>
    exprs[0]=UnionMake(): Result<void>
      value=Block()
```

## Match

**Arms on the same variant share one case, and a false `if` tries the next arm**

`case Int n if n > 10` and `case Int` both match tag 0, so the switch holds
one case with two candidates in the order they were written. When the `if` on
the first is false the second runs, which is what makes `classify(5)` yield 0
rather than leaving the match with no arm taken. A match with an `if` switches
on `__f0`, a copy of `x`, for the reason the next case shows.

```metall module
union IntOrStr = Int | Str

fun classify(x IntOrStr) Int {
    match x {
        case Int n if n > 10: n
        case Int: 0
        case Str: -1
    }
}
```

```mir
Fun(name="test.classify",return=Int)
  params[0]=Local(name="x",type=IntOrStr)
  locals[0]=Local(name="x",type=IntOrStr)
  locals[1]=Local(index=1,name="__f0",type=IntOrStr)
  locals[2]=Local(index=2,name="n",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Block(): Int
      exprs[0]=Store()
        place=LocalPlace(): IntOrStr
          local=Local(index=1,name="__f0",type=IntOrStr)
        value=Load(): IntOrStr
          place=LocalPlace(): IntOrStr
            local=Local(name="x",type=IntOrStr)
      exprs[1]=Switch(): Int
        subject=Load(): IntOrStr
          place=LocalPlace(): IntOrStr
            local=Local(index=1,name="__f0",type=IntOrStr)
        cases[0]=SwitchCase(tags=[0])
          candidates[0]=SwitchCandidate()
            binding=Local(index=2,name="n",type=Int)
            guard=Binary(op=">"): Bool
              lhs=Load(): Int
                place=LocalPlace(): Int
                  local=Local(index=2,name="n",type=Int)
              rhs=IntConst(value=10): Int
            body=Block(scope=true): Int
              exprs[0]=Load(): Int
                place=LocalPlace(): Int
                  local=Local(index=2,name="n",type=Int)
          candidates[1]=SwitchCandidate()
            body=Block(scope=true): Int
              exprs[0]=IntConst(value=0): Int
        cases[1]=SwitchCase(tags=[1])
          candidates[0]=SwitchCandidate()
            body=Block(scope=true): Int
              exprs[0]=IntConst(value=-1): Int
```

**A match with an `if` switches on a copy of its subject**

An `if` runs after the switch reads the tag and before a later arm binds, and
it may assign the variable being matched. The subject is copied into `__f0`
first, and the switch and every binding read the copy, so `m` binds the `Int`
the match started with although the `if` assigned `y` a `Str`.

```metall module
union IntOrStr = Int | Str

fun last(x IntOrStr) Int {
    mut y = x
    match y {
        case Int n if {
            y = "seven"
            false
        }: n
        case Int m: m
        case Str: 0
    }
}
```

```mir
Fun(name="test.last",return=Int)
  params[0]=Local(name="x",type=IntOrStr)
  locals[0]=Local(name="x",type=IntOrStr)
  locals[1]=Local(index=1,name="y",type=IntOrStr)
  locals[2]=Local(index=2,name="__f0",type=IntOrStr)
  locals[3]=Local(index=3,name="n",type=Int)
  locals[4]=Local(index=4,name="m",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Store()
      place=LocalPlace(): IntOrStr
        local=Local(index=1,name="y",type=IntOrStr)
      value=Load(): IntOrStr
        place=LocalPlace(): IntOrStr
          local=Local(name="x",type=IntOrStr)
    exprs[1]=Block(): Int
      exprs[0]=Store()
        place=LocalPlace(): IntOrStr
          local=Local(index=2,name="__f0",type=IntOrStr)
        value=Load(): IntOrStr
          place=LocalPlace(): IntOrStr
            local=Local(index=1,name="y",type=IntOrStr)
      exprs[1]=Switch(): Int
        subject=Load(): IntOrStr
          place=LocalPlace(): IntOrStr
            local=Local(index=2,name="__f0",type=IntOrStr)
        cases[0]=SwitchCase(tags=[0])
          candidates[0]=SwitchCandidate()
            binding=Local(index=3,name="n",type=Int)
            guard=Block(scope=true): Bool
              exprs[0]=Store()
                place=LocalPlace(): IntOrStr
                  local=Local(index=1,name="y",type=IntOrStr)
                value=UnionMake(tag=1): IntOrStr
                  value=StrConst(value="seven"): Str
              exprs[1]=BoolConst(): Bool
            body=Block(scope=true): Int
              exprs[0]=Load(): Int
                place=LocalPlace(): Int
                  local=Local(index=3,name="n",type=Int)
          candidates[1]=SwitchCandidate()
            binding=Local(index=4,name="m",type=Int)
            body=Block(scope=true): Int
              exprs[0]=Load(): Int
                place=LocalPlace(): Int
                  local=Local(index=4,name="m",type=Int)
        cases[1]=SwitchCase(tags=[1])
          candidates[0]=SwitchCandidate()
            body=Block(scope=true): Int
              exprs[0]=IntConst(value=0): Int
```

**An or-pattern is one arm body reached from every tag it names**

`case Int or Bool` puts tags 0 and 1 on a single case, so the body is written
once and both variants reach it.

```metall module
union Tri = Int | Bool | Str

fun kind(v Tri) Int {
    match v {
        case Int or Bool: 1
        case Str: 2
    }
}
```

```mir
Fun(name="test.kind",return=Int)
  params[0]=Local(name="v",type=Tri)
  locals[0]=Local(name="v",type=Tri)
  body=Block(scope=true): Int
    exprs[0]=Switch(): Int
      subject=Load(): Tri
        place=LocalPlace(): Tri
          local=Local(name="v",type=Tri)
      cases[0]=SwitchCase(tags=[0 1])
        candidates[0]=SwitchCandidate()
          body=Block(scope=true): Int
            exprs[0]=IntConst(value=1): Int
      cases[1]=SwitchCase(tags=[2])
        candidates[0]=SwitchCandidate()
          body=Block(scope=true): Int
            exprs[0]=IntConst(value=2): Int
```

**Matching through a reference binds each payload by address**

`first` takes `&U`, so `p` is a `&Pair`, `n` is a `&Int`, and both candidates
carry `bindRef`. `p.a` reads through the reference, so matching a large
payload never copies it out of the union.

```metall module
struct Pair { a Int b Int }
union U = Pair | Int

fun first(u &U) Int {
    match u {
        case Pair &p: p.a
        case Int &n: n.*
    }
}
```

```mir
Fun(name="test.first",return=Int)
  params[0]=Local(name="u",type=&U)
  locals[0]=Local(name="u",type=&U)
  locals[1]=Local(index=1,name="p",type=&Pair)
  locals[2]=Local(index=2,name="n",type=&Int)
  body=Block(scope=true): Int
    exprs[0]=Switch(): Int
      subject=Load(): &U
        place=LocalPlace(): &U
          local=Local(name="u",type=&U)
      cases[0]=SwitchCase(tags=[0])
        candidates[0]=SwitchCandidate(bindRef=true)
          binding=Local(index=1,name="p",type=&Pair)
          body=Block(scope=true): Int
            exprs[0]=Load(): Int
              place=FieldPlace(): Int
                base=DerefPlace(): Pair
                  ptr=Load(): &Pair
                    place=LocalPlace(): &Pair
                      local=Local(index=1,name="p",type=&Pair)
      cases[1]=SwitchCase(tags=[1])
        candidates[0]=SwitchCandidate(bindRef=true)
          binding=Local(index=2,name="n",type=&Int)
          body=Block(scope=true): Int
            exprs[0]=Load(): Int
              place=DerefPlace(): Int
                ptr=Load(): &Int
                  place=LocalPlace(): &Int
                    local=Local(index=2,name="n",type=&Int)
```

**A `when` on an integer switches on the value, and a range lists every value it holds**

`'a'..'d'` is the three tags 97, 98 and 99, which share a case with the 95 of
`'_'` because one arm takes them all.

```metall module
fun kind(c U8) Int {
    when c {
        case 'a'..'d' or '_': 1
        case '0' if c > 0: 2
        else: 0
    }
}
```

```mir
Fun(name="test.kind",return=Int)
  params[0]=Local(name="c",type=U8)
  locals[0]=Local(name="c",type=U8)
  body=Block(scope=true): Int
    exprs[0]=Switch(): Int
      subject=Load(): U8
        place=LocalPlace(): U8
          local=Local(name="c",type=U8)
      cases[0]=SwitchCase(tags=[97 98 99 95])
        candidates[0]=SwitchCandidate()
          body=Block(scope=true): Int
            exprs[0]=IntConst(value=1): Int
      cases[1]=SwitchCase(tags=[48])
        candidates[0]=SwitchCandidate()
          guard=Binary(op=">"): Bool
            lhs=Load(): U8
              place=LocalPlace(): U8
                local=Local(name="c",type=U8)
            rhs=IntConst(value=0): U8
          body=Block(scope=true): Int
            exprs[0]=IntConst(value=2): Int
      else=SwitchElse()
        body=Block(scope=true): Int
          exprs[0]=IntConst(value=0): Int
```

**A value goes to its arms in source order, up to the first one without an `if`**

`2` tries `case 2 if g` and then falls to `1..=3`. `1` and `3` go to `1..=3`
alone, so they share a case. `case 3` is never reached, and nothing is emitted
for it.

```metall module
fun pick(n Int, g Bool) Int {
    when n {
        case 2 if g: 1
        case 1..=3: 2
        case 3: 3
        else: 0
    }
}
```

```mir
Fun(name="test.pick",return=Int)
  params[0]=Local(name="n",type=Int)
  params[1]=Local(index=1,name="g",type=Bool)
  locals[0]=Local(name="n",type=Int)
  locals[1]=Local(index=1,name="g",type=Bool)
  body=Block(scope=true): Int
    exprs[0]=Switch(): Int
      subject=Load(): Int
        place=LocalPlace(): Int
          local=Local(name="n",type=Int)
      cases[0]=SwitchCase(tags=[2])
        candidates[0]=SwitchCandidate()
          guard=Load(): Bool
            place=LocalPlace(): Bool
              local=Local(index=1,name="g",type=Bool)
          body=Block(scope=true): Int
            exprs[0]=IntConst(value=1): Int
        candidates[1]=SwitchCandidate()
          body=Block(scope=true): Int
            exprs[0]=IntConst(value=2): Int
      cases[1]=SwitchCase(tags=[1 3])
        candidates[0]=SwitchCandidate()
          body=Block(scope=true): Int
            exprs[0]=IntConst(value=2): Int
      else=SwitchElse()
        body=Block(scope=true): Int
          exprs[0]=IntConst(value=0): Int
```

**A `when` on a Str compares it with one arm after the other**

`s` is copied into `__f0` once, and every comparison reads that copy.
`case "GET" or "HEAD"` becomes `__f0 == "GET" or __f0 == "HEAD"`, and
`case "PUT" if strict` becomes `__f0 == "PUT" and strict`.

```metall module
fun verb(s Str, strict Bool) Int {
    when s {
        case "GET" or "HEAD": 1
        case "PUT" if strict: 2
        else: 0
    }
}
```

```mir
Fun(name="test.verb",return=Int)
  params[0]=Local(name="s",type=Str)
  params[1]=Local(index=1,name="strict",type=Bool)
  locals[0]=Local(name="s",type=Str)
  locals[1]=Local(index=1,name="strict",type=Bool)
  locals[2]=Local(index=2,name="__f0",type=Str)
  body=Block(scope=true): Int
    exprs[0]=Block(): Int
      exprs[0]=Store()
        place=LocalPlace(): Str
          local=Local(index=2,name="__f0",type=Str)
        value=Load(): Str
          place=LocalPlace(): Str
            local=Local(name="s",type=Str)
      exprs[1]=If(): Int
        cond=If(): Bool
          cond=Binary(op="=="): Bool
            lhs=Load(): Str
              place=LocalPlace(): Str
                local=Local(index=2,name="__f0",type=Str)
            rhs=StrConst(value="GET"): Str
          then=Block(): Bool
            exprs[0]=BoolConst(value=true): Bool
          else=Block(): Bool
            exprs[0]=Binary(op="=="): Bool
              lhs=Load(): Str
                place=LocalPlace(): Str
                  local=Local(index=2,name="__f0",type=Str)
              rhs=StrConst(value="HEAD"): Str
        then=Block(scope=true): Int
          exprs[0]=IntConst(value=1): Int
        else=Block(): Int
          exprs[0]=If(): Int
            cond=If(): Bool
              cond=Binary(op="=="): Bool
                lhs=Load(): Str
                  place=LocalPlace(): Str
                    local=Local(index=2,name="__f0",type=Str)
                rhs=StrConst(value="PUT"): Str
              then=Block(): Bool
                exprs[0]=Load(): Bool
                  place=LocalPlace(): Bool
                    local=Local(index=1,name="strict",type=Bool)
              else=Block(): Bool
                exprs[0]=BoolConst(): Bool
            then=Block(scope=true): Int
              exprs[0]=IntConst(value=2): Int
            else=Block(scope=true): Int
              exprs[0]=IntConst(value=0): Int
```

**A range too wide to list compares the subject with both of its ends**

`0..1000` becomes `__f0 >= 0 and __f0 < 1000`, with `__f0` holding `n`.

```metall module
fun large(n Int) Int {
    when n {
        case 0..1000: 1
        else: 0
    }
}
```

```mir
Fun(name="test.large",return=Int)
  params[0]=Local(name="n",type=Int)
  locals[0]=Local(name="n",type=Int)
  locals[1]=Local(index=1,name="__f0",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Block(): Int
      exprs[0]=Store()
        place=LocalPlace(): Int
          local=Local(index=1,name="__f0",type=Int)
        value=Load(): Int
          place=LocalPlace(): Int
            local=Local(name="n",type=Int)
      exprs[1]=If(): Int
        cond=If(): Bool
          cond=Binary(op=">="): Bool
            lhs=Load(): Int
              place=LocalPlace(): Int
                local=Local(index=1,name="__f0",type=Int)
            rhs=IntConst(value=0): Int
          then=Block(): Bool
            exprs[0]=Binary(op="<"): Bool
              lhs=Load(): Int
                place=LocalPlace(): Int
                  local=Local(index=1,name="__f0",type=Int)
              rhs=IntConst(value=1000): Int
          else=Block(): Bool
            exprs[0]=BoolConst(): Bool
        then=Block(scope=true): Int
          exprs[0]=IntConst(value=1): Int
        else=Block(scope=true): Int
          exprs[0]=IntConst(value=0): Int
```

**The largest Int is a tag like any other**

Listing a pattern's values must stop at its last one, even where no larger
Int exists to count up to.

```metall module
fun top(n Int) Int {
    when n {
        case 9223372036854775807: 1
        else: 0
    }
}
```

```mir
Fun(name="test.top",return=Int)
  params[0]=Local(name="n",type=Int)
  locals[0]=Local(name="n",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Switch(): Int
      subject=Load(): Int
        place=LocalPlace(): Int
          local=Local(name="n",type=Int)
      cases[0]=SwitchCase(tags=[9223372036854775807])
        candidates[0]=SwitchCandidate()
          body=Block(scope=true): Int
            exprs[0]=IntConst(value=1): Int
      else=SwitchElse()
        body=Block(scope=true): Int
          exprs[0]=IntConst(value=0): Int
```

**A `when` with no else does not test its last arm**

`true` and `false` exhaust the Bool, so the `when` takes no else. `1 == 1` is
no value the compiler works out, so the `when` compares, and the last arm takes
whatever the two before it left.

```metall module
fun pick(b Bool) Int {
    when b {
        case 1 == 1: 3
        case true: 1
        case false: 2
    }
}
```

```mir
Fun(name="test.pick",return=Int)
  params[0]=Local(name="b",type=Bool)
  locals[0]=Local(name="b",type=Bool)
  locals[1]=Local(index=1,name="__f0",type=Bool)
  body=Block(scope=true): Int
    exprs[0]=Block(): Int
      exprs[0]=Store()
        place=LocalPlace(): Bool
          local=Local(index=1,name="__f0",type=Bool)
        value=Load(): Bool
          place=LocalPlace(): Bool
            local=Local(name="b",type=Bool)
      exprs[1]=If(): Int
        cond=Binary(op="=="): Bool
          lhs=Load(): Bool
            place=LocalPlace(): Bool
              local=Local(index=1,name="__f0",type=Bool)
          rhs=Binary(op="=="): Bool
            lhs=IntConst(value=1): Int
            rhs=IntConst(value=1): Int
        then=Block(scope=true): Int
          exprs[0]=IntConst(value=3): Int
        else=Block(): Int
          exprs[0]=If(): Int
            cond=Binary(op="=="): Bool
              lhs=Load(): Bool
                place=LocalPlace(): Bool
                  local=Local(index=1,name="__f0",type=Bool)
              rhs=BoolConst(value=true): Bool
            then=Block(scope=true): Int
              exprs[0]=IntConst(value=1): Int
            else=Block(scope=true): Int
              exprs[0]=IntConst(value=2): Int
```

## Enums

An enum value is an integer of its backing type. Nothing about an enum
survives into MIR beyond that integer, its dispatch, and reads of the
family's constant associated-data table. That table leads the dump: one row
per variant, holding the variant's debug name, its discriminant, and one
cell per associated parameter.

**A variant reference is a constant of its assigned discriminant**

`Status.not_found` is the constant 404, and `s == Status.ok` is an ordinary
integer comparison against 200. Naming a variant and comparing two values
read nothing from the table.

```metall module
enum Status U16 = ok = 200 | not_found = 404

fun main() void {
    let s = Status.not_found
    let hit = s == Status.ok
}
```

```mir
EnumTable(enum=Status)
  rows[0]=EnumRow(tag=200)
    fields[0]=StrConst(value="ok"): Str
    fields[1]=IntConst(value=200): U16
  rows[1]=EnumRow(tag=404)
    fields[0]=StrConst(value="not_found"): Str
    fields[1]=IntConst(value=404): U16
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="s",type=Status)
  locals[1]=Local(index=1,name="hit",type=Bool)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Status
        local=Local(name="s",type=Status)
      value=IntConst(value=404): Status
    exprs[1]=Store()
      place=LocalPlace(): Bool
        local=Local(index=1,name="hit",type=Bool)
      value=Binary(op="=="): Bool
        lhs=Load(): Status
          place=LocalPlace(): Status
            local=Local(name="s",type=Status)
        rhs=IntConst(value=200): Status
```

**An enum match switches on discriminants, and an or-pattern's tags share one case**

The subject is a plain `Color` load and the cases carry discriminants, so the
match is an integer switch. `case Color.red or Color.green x` puts tags 0 and
1 on one case, and `x` binds the subject itself, since an enum variant has no
payload to bind.

```metall module
enum Color U8 = red | green | blue

fun main() void {
    let c = Color.green
    match c {
        case Color.red or Color.green x: DebugIntern.print_int(1)
        case Color.blue: DebugIntern.print_int(2)
    }
}
```

```mir
EnumTable(enum=Color)
  rows[0]=EnumRow(tag=0)
    fields[0]=StrConst(value="red"): Str
    fields[1]=IntConst(value=0): U8
  rows[1]=EnumRow(tag=1)
    fields[0]=StrConst(value="green"): Str
    fields[1]=IntConst(value=1): U8
  rows[2]=EnumRow(tag=2)
    fields[0]=StrConst(value="blue"): Str
    fields[1]=IntConst(value=2): U8
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="c",type=Color)
  locals[1]=Local(index=1,name="x",type=Color)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Color
        local=Local(name="c",type=Color)
      value=IntConst(value=1): Color
    exprs[1]=Switch()
      subject=Load(): Color
        place=LocalPlace(): Color
          local=Local(name="c",type=Color)
      cases[0]=SwitchCase(tags=[0 1])
        candidates[0]=SwitchCandidate(bindSubject=true)
          binding=Local(index=1,name="x",type=Color)
          body=Block(scope=true)
            exprs[0]=Call(fun=DebugIntern.print_int)
              args[0]=IntConst(value=1): Int
              args[1]=IntConst(value=1): Int
              args[2]=BoolConst(value=true): Bool
      cases[1]=SwitchCase(tags=[2])
        candidates[0]=SwitchCandidate()
          body=Block(scope=true)
            exprs[0]=Call(fun=DebugIntern.print_int)
              args[0]=IntConst(value=2): Int
              args[1]=IntConst(value=1): Int
              args[2]=BoolConst(value=true): Bool
```

**`debug_name` and an associated value are both reads of the variant's row**

`c.cents` and `c.debug_name` are `EnumData` reads that use the value of `c` to
pick the row: field 0 holds the name, field 1 the discriminant, and the
associated parameters follow, so `cents` is field 2. A `Coin` value carries
the discriminant and nothing else.

```metall module
enum Coin(cents Int) U8 = penny(1) | dime(10)

fun main() void {
    let c = Coin.dime
    DebugIntern.print_int(c.cents)
    DebugIntern.print_str(c.debug_name)
}
```

```mir
EnumTable(enum=Coin)
  rows[0]=EnumRow(tag=0)
    fields[0]=StrConst(value="penny"): Str
    fields[1]=IntConst(value=0): U8
    fields[2]=IntConst(value=1): Int
  rows[1]=EnumRow(tag=1)
    fields[0]=StrConst(value="dime"): Str
    fields[1]=IntConst(value=1): U8
    fields[2]=IntConst(value=10): Int
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="c",type=Coin)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Coin
        local=Local(name="c",type=Coin)
      value=IntConst(value=1): Coin
    exprs[1]=Call(fun=DebugIntern.print_int)
      args[0]=EnumData(field=2): Int
        value=Load(): Coin
          place=LocalPlace(): Coin
            local=Local(name="c",type=Coin)
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
    exprs[2]=Call(fun=DebugIntern.print_str)
      args[0]=EnumData(): Str
        value=Load(): Coin
          place=LocalPlace(): Coin
            local=Local(name="c",type=Coin)
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
```

**An associated value may be an expression, and the row holds the finished number**

An associated value may be an expression over constants. What lands in the
row is the finished number: `-(3 * 10) + 100` is 70, `1 << 3 | 1` is 9,
`100 +% 100` wraps to -56 in I8, `~U8(0)` is 255, `7 % 4` is 3, `-128 / 1` is
-128. An F32 value is rounded in single precision and not in double first,
which is what the long decimals on the two speeds are: the F32 nearest
1.5 / 240.0 and 5.0 / 240.0, each printed back as the F64 it widens to.

```metall module
enum Tower(speed F32, damage Int, mask U8, wrapped I8) U8 =
    | cannon(speed = 1.5 / 240.0, damage = -(3 * 10) + 100,
             mask = 1 << 3 | 1, wrapped = 100 +% 100)
    | laser(speed = 5.0 / 240.0, damage = 7 % 4,
            mask = ~U8(0), wrapped = -128 / 1)
```

```mir
EnumTable(enum=Tower)
  rows[0]=EnumRow(tag=0)
    fields[0]=StrConst(value="cannon"): Str
    fields[1]=IntConst(value=0): U8
    fields[2]=FloatConst(value=0.0062500000931322575): F32
    fields[3]=IntConst(value=70): Int
    fields[4]=IntConst(value=9): U8
    fields[5]=IntConst(value=-56): I8
  rows[1]=EnumRow(tag=1)
    fields[0]=StrConst(value="laser"): Str
    fields[1]=IntConst(value=1): U8
    fields[2]=FloatConst(value=0.02083333395421505): F32
    fields[3]=IntConst(value=3): Int
    fields[4]=IntConst(value=255): U8
    fields[5]=IntConst(value=-128): I8
```

**An omitted optional associated value is the option's None**

`bonus` is `?Int`, so `double` may leave it out. Every row carries the same
fields either way: `double`'s cell holds the option's None, and `single`'s
holds `2 * 3` evaluated to 6 and wrapped into the option.

```metall module
enum Shot(bonus ?Int) U8 =
    | single(2 * 3)
    | double
```

```mir
EnumTable(enum=Shot)
  rows[0]=EnumRow(tag=0)
    fields[0]=StrConst(value="single"): Str
    fields[1]=IntConst(value=0): U8
    fields[2]=UnionMake(): Option<Int>
      value=IntConst(value=6): Int
  rows[1]=EnumRow(tag=1)
    fields[0]=StrConst(value="double"): Str
    fields[1]=IntConst(value=1): U8
    fields[2]=UnionMake(tag=1): Option<Int>
```

## Enum intrinsics

`std.enums` declares two functions whose bodies only panic, and neither
survives as a call. `variants.<T>()` becomes a constant array of T's
discriminants behind a slice, and `from_tag.<T>(t)` becomes an `EnumFromTag`
carrying `tags`, the discriminants T ranges over. A closed enum and a subset
of an open family each list their own variants in declaration order. An open
root lists every subset's, sorted by discriminant.

**The std.enums module the cases below import**

```metall
```

```module.std.enums
pub fun variants<T Enum>() []T {
    panic("implemented by the compiler")
}

pub fun from_tag<T Enum>(t T.Item) ?T {
    panic("implemented by the compiler")
}
```

**A closed enum lists its variants in declaration order**

Writing the discriminants out does not reorder anything: `variants.<Color>()`
gives red, green, blue as declared, tagged 5, 2, 9, in one shared constant
array behind a slice.

```metall module
use std.enums

enum Color U8 = red = 5 | green = 2 | blue = 9

fun main() void {
    let cs = enums.variants.<Color>()
}
```

```mir
EnumTable(enum=Color)
  rows[0]=EnumRow(tag=5)
    fields[0]=StrConst(value="red"): Str
    fields[1]=IntConst(value=5): U8
  rows[1]=EnumRow(tag=2)
    fields[0]=StrConst(value="green"): Str
    fields[1]=IntConst(value=2): U8
  rows[2]=EnumRow(tag=9)
    fields[0]=StrConst(value="blue"): Str
    fields[1]=IntConst(value=9): U8
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="cs",type=[]Color)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): []Color
        local=Local(name="cs",type=[]Color)
      value=SliceMake(): []Color
        base=ArrayMake(const=true): [3]Color
          elems[0]=IntConst(value=5): Color
          elems[1]=IntConst(value=2): Color
          elems[2]=IntConst(value=9): Color
        lo=IntConst(value=0): Int
        hi=IntConst(value=3): Int
```

**A subset lists only its own variants**

`IOErr` is one subset of the open `AppErr` family. `variants.<IOErr>()` gives
file_not_found and broken_pipe, not `NetErr.timeout`, even though the family's
table above holds all three.

```metall module
use std.enums

pub enum AppErr U32
enum NetErr AppErr = timeout
enum IOErr AppErr = file_not_found | broken_pipe

fun main() void {
    let es = enums.variants.<IOErr>()
}
```

```mir
EnumTable(enum=AppErr)
  rows[0]=EnumRow(tag=0)
    fields[0]=StrConst(value="test.IOErr.file_not_found"): Str
    fields[1]=IntConst(value=0): U32
  rows[1]=EnumRow(tag=1)
    fields[0]=StrConst(value="test.IOErr.broken_pipe"): Str
    fields[1]=IntConst(value=1): U32
  rows[2]=EnumRow(tag=2)
    fields[0]=StrConst(value="test.NetErr.timeout"): Str
    fields[1]=IntConst(value=2): U32
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="es",type=[]IOErr)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): []IOErr
        local=Local(name="es",type=[]IOErr)
      value=SliceMake(): []IOErr
        base=ArrayMake(const=true): [2]IOErr
          elems[0]=IntConst(value=0): IOErr
          elems[1]=IntConst(value=1): IOErr
        lo=IntConst(value=0): Int
        hi=IntConst(value=2): Int
```

**An open root lists the whole family, sorted by discriminant**

`variants.<AppErr>()` gives every subset's variants in discriminant order.
Where a subset stands in the source does not enter into it: `NetErr` is
declared first here and its `timeout` still comes last, because discriminants
are handed out by subset name and `IOErr` sorts before `NetErr`.

```metall module
use std.enums

pub enum AppErr U32
enum NetErr AppErr = timeout
enum IOErr AppErr = file_not_found | broken_pipe

fun main() void {
    let es = enums.variants.<AppErr>()
}
```

```mir
EnumTable(enum=AppErr)
  rows[0]=EnumRow(tag=0)
    fields[0]=StrConst(value="test.IOErr.file_not_found"): Str
    fields[1]=IntConst(value=0): U32
  rows[1]=EnumRow(tag=1)
    fields[0]=StrConst(value="test.IOErr.broken_pipe"): Str
    fields[1]=IntConst(value=1): U32
  rows[2]=EnumRow(tag=2)
    fields[0]=StrConst(value="test.NetErr.timeout"): Str
    fields[1]=IntConst(value=2): U32
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="es",type=[]AppErr)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): []AppErr
        local=Local(name="es",type=[]AppErr)
      value=SliceMake(): []AppErr
        base=ArrayMake(const=true): [3]AppErr
          elems[0]=IntConst(value=0): AppErr
          elems[1]=IntConst(value=1): AppErr
          elems[2]=IntConst(value=2): AppErr
        lo=IntConst(value=0): Int
        hi=IntConst(value=3): Int
```

**`from_tag` accepts exactly the tags `variants` lists**

`from_tag.<IOErr>` carries tags [0 1], IOErr's own, so `NetErr.timeout.tag` is
not among them and the call gives None. `from_tag.<AppErr>` carries [0 1 2] and
accepts the same tag. `noneTag=1` says which tag of the `?T` union it returns
is None, so the other one carries the value.

```metall module
use std.enums

pub enum AppErr U32
enum NetErr AppErr = timeout
enum IOErr AppErr = file_not_found | broken_pipe

fun main() void {
    let a = enums.from_tag.<IOErr>(NetErr.timeout.tag)
    let b = enums.from_tag.<AppErr>(NetErr.timeout.tag)
}
```

```mir
EnumTable(enum=AppErr)
  rows[0]=EnumRow(tag=0)
    fields[0]=StrConst(value="test.IOErr.file_not_found"): Str
    fields[1]=IntConst(value=0): U32
  rows[1]=EnumRow(tag=1)
    fields[0]=StrConst(value="test.IOErr.broken_pipe"): Str
    fields[1]=IntConst(value=1): U32
  rows[2]=EnumRow(tag=2)
    fields[0]=StrConst(value="test.NetErr.timeout"): Str
    fields[1]=IntConst(value=2): U32
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="a",type=Option<IOErr>)
  locals[1]=Local(index=1,name="b",type=Option<AppErr>)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Option<IOErr>
        local=Local(name="a",type=Option<IOErr>)
      value=EnumFromTag(tags=[0 1],noneTag=1): Option<IOErr>
        value=EnumData(field=1): U32
          value=IntConst(value=2): NetErr
    exprs[1]=Store()
      place=LocalPlace(): Option<AppErr>
        local=Local(index=1,name="b",type=Option<AppErr>)
      value=EnumFromTag(tags=[0 1 2],noneTag=1): Option<AppErr>
        value=EnumData(field=1): U32
          value=IntConst(value=2): NetErr
```

**In a generic body the tag set is the instance's own**

`round` is generic over any enum, so no tag set is fixed where the call is
written. Each instance fixes one: `test.round.<Color>` carries `tags=[5 2 9]`,
Color's discriminants.

```metall module
use std.enums

enum Color U8 = red = 5 | green = 2 | blue = 9

fun round<U Enum>(x U.Item) ?U {
    enums.from_tag.<U>(x)
}

fun main() void {
    let c = round.<Color>(2)
}
```

```mir
EnumTable(enum=Color)
  rows[0]=EnumRow(tag=5)
    fields[0]=StrConst(value="red"): Str
    fields[1]=IntConst(value=5): U8
  rows[1]=EnumRow(tag=2)
    fields[0]=StrConst(value="green"): Str
    fields[1]=IntConst(value=2): U8
  rows[2]=EnumRow(tag=9)
    fields[0]=StrConst(value="blue"): Str
    fields[1]=IntConst(value=9): U8
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="c",type=Option<Color>)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Option<Color>
        local=Local(name="c",type=Option<Color>)
      value=Call(fun=test.round<Color>): Option<Color>
        args[0]=IntConst(value=2): U8

Fun(name="test.round<Color>",return=Option<Color>)
  params[0]=Local(name="x",type=U8)
  locals[0]=Local(name="x",type=U8)
  body=Block(scope=true): Option<Color>
    exprs[0]=EnumFromTag(tags=[5 2 9],noneTag=1): Option<Color>
      value=Load(): U8
        place=LocalPlace(): U8
          local=Local(name="x",type=U8)
```

**A symbol-imported intrinsic is still the intrinsic**

`use std.enums.from_tag` binds the name straight to the same declaration, so
the call still lowers to `EnumFromTag`. Were it treated as an ordinary
imported function, the dump would hold a call to the panicking body instead.

```metall module
use std.enums.from_tag

enum Color U8 = red = 5 | green = 2 | blue = 9

fun main() void {
    let c = from_tag.<Color>(9)
}
```

```mir
EnumTable(enum=Color)
  rows[0]=EnumRow(tag=5)
    fields[0]=StrConst(value="red"): Str
    fields[1]=IntConst(value=5): U8
  rows[1]=EnumRow(tag=2)
    fields[0]=StrConst(value="green"): Str
    fields[1]=IntConst(value=2): U8
  rows[2]=EnumRow(tag=9)
    fields[0]=StrConst(value="blue"): Str
    fields[1]=IntConst(value=9): U8
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="c",type=Option<Color>)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Option<Color>
        local=Local(name="c",type=Option<Color>)
      value=EnumFromTag(tags=[5 2 9],noneTag=1): Option<Color>
        value=IntConst(value=9): U8
```

## Arrays and slices

An array literal whose elements are all constants is emitted once as shared
immutable storage, which is the `const` on its `ArrayMake`. One element that
is not a constant loses the mark, and the array is then built element by
element where it is written. Binding or storing a `const` array copies it, so
a `mut` binding of one is still free to be written.

**Indexing goes through an element place that carries the bounds check**

Reading and writing an element both go through `IndexPlace`, and its bounds
check is on unless the node says `unchecked`. `xs[0] = 9` is checked for the
same reason the read of `xs[0]` is.

```metall module
fun main() void {
    mut xs = [1, 2, 3]
    xs[0] = 9
    DebugIntern.print_int(xs[0])
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[3]Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [3]Int
        local=Local(name="xs",type=[3]Int)
      value=ArrayMake(const=true): [3]Int
        elems[0]=IntConst(value=1): Int
        elems[1]=IntConst(value=2): Int
        elems[2]=IntConst(value=3): Int
    exprs[1]=Store()
      place=IndexPlace(): Int
        base=LocalPlace(): [3]Int
          local=Local(name="xs",type=[3]Int)
        index=IntConst(value=0): Int
      value=IntConst(value=9): Int
    exprs[2]=Call(fun=DebugIntern.print_int)
      args[0]=Load(): Int
        place=IndexPlace(): Int
          base=LocalPlace(): [3]Int
            local=Local(name="xs",type=[3]Int)
          index=IntConst(value=0): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
```

**A subslice carries both bounds explicitly, open ends already filled in**

`xs[1..]` leaves the upper bound out, and the `SliceMake` still holds `lo=1`
and `hi=4`. `s.len` is then a `Len` of the slice, not a second look at `xs`.

```metall module
fun main() void {
    let xs = [10, 20, 30, 40]
    let s = xs[1..]
    DebugIntern.print_int(s.len)
    DebugIntern.print_int(s[0])
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[4]Int)
  locals[1]=Local(index=1,name="s",type=[]Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [4]Int
        local=Local(name="xs",type=[4]Int)
      value=ArrayMake(const=true): [4]Int
        elems[0]=IntConst(value=10): Int
        elems[1]=IntConst(value=20): Int
        elems[2]=IntConst(value=30): Int
        elems[3]=IntConst(value=40): Int
    exprs[1]=Store()
      place=LocalPlace(): []Int
        local=Local(index=1,name="s",type=[]Int)
      value=SliceMake(): []Int
        base=Load(): [4]Int
          place=LocalPlace(): [4]Int
            local=Local(name="xs",type=[4]Int)
        lo=IntConst(value=1): Int
        hi=IntConst(value=4): Int
    exprs[2]=Call(fun=DebugIntern.print_int)
      args[0]=Len(): Int
        value=Load(): []Int
          place=LocalPlace(): []Int
            local=Local(index=1,name="s",type=[]Int)
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
    exprs[3]=Call(fun=DebugIntern.print_int)
      args[0]=Load(): Int
        place=IndexPlace(): Int
          base=LocalPlace(): []Int
            local=Local(index=1,name="s",type=[]Int)
          index=IntConst(value=0): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
```

**A subslice of a slice that leaves out its end reads the slice once**

`rows[pick()]` is read into `__f0` once. `base` and the `hi` that stands for
the left-out end both read `__f0`, so `pick` is called once.

```metall module
fun pick() Int {
    0
}

fun tail(rows [][]Int) []Int {
    rows[pick()][1..]
}
```

```mir
Fun(name="test.pick",return=Int)
  body=Block(scope=true): Int
    exprs[0]=IntConst(value=0): Int

Fun(name="test.tail",return=[]Int)
  params[0]=Local(name="rows",type=[][]Int)
  locals[0]=Local(name="rows",type=[][]Int)
  locals[1]=Local(index=1,name="__f0",type=[]Int)
  body=Block(scope=true): []Int
    exprs[0]=Block(): []Int
      exprs[0]=Store()
        place=LocalPlace(): []Int
          local=Local(index=1,name="__f0",type=[]Int)
        value=Load(): []Int
          place=IndexPlace(): []Int
            base=LocalPlace(): [][]Int
              local=Local(name="rows",type=[][]Int)
            index=Call(fun=test.pick): Int
      exprs[1]=SliceMake(): []Int
        base=Load(): []Int
          place=LocalPlace(): []Int
            local=Local(index=1,name="__f0",type=[]Int)
        lo=IntConst(value=1): Int
        hi=Len(): Int
          value=Load(): []Int
            place=LocalPlace(): []Int
              local=Local(index=1,name="__f0",type=[]Int)
```

**An addition at run time is not a constant element**

`1 + 1` is an addition wherever it is written and stays a `Binary` node, so
`xs` carries no `const` and is built element by element every time `main`
runs.

```metall module
fun main() void {
    let xs = [1, 1 + 1]
    DebugIntern.print_int(xs[1])
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[2]Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [2]Int
        local=Local(name="xs",type=[2]Int)
      value=ArrayMake(): [2]Int
        elems[0]=IntConst(value=1): Int
        elems[1]=Binary(op="+"): Int
          lhs=IntConst(value=1): Int
          rhs=IntConst(value=1): Int
    exprs[1]=Call(fun=DebugIntern.print_int)
      args[0]=Load(): Int
        place=IndexPlace(): Int
          base=LocalPlace(): [2]Int
            local=Local(name="xs",type=[2]Int)
          index=IntConst(value=1): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
```

**A struct construction from constants is a constant element**

`P(3, 4)` is a `StructMake` over constants, and reading the module-level
`unit` inlines its own construction, so both elements are constants and `ps`
keeps its `const`.

```metall module
struct P { x Int y Int }

let unit = P(1, 1)

fun main() void {
    let ps = [unit, P(3, 4)]
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="ps",type=[2]P)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [2]P
        local=Local(name="ps",type=[2]P)
      value=ArrayMake(const=true): [2]P
        elems[0]=StructMake(): P
          fields[0]=IntConst(value=1): Int
          fields[1]=IntConst(value=1): Int
        elems[1]=StructMake(): P
          fields[0]=IntConst(value=3): Int
          fields[1]=IntConst(value=4): Int
```

**An array literal of constant arrays is constant at both levels**

The outer `ArrayMake` and both inner ones carry `const`. `two` is a
module-level constant and inlines to 2 like any other constant read, so the
first inner array is as constant as the second.

```metall module
let two = 2

fun main() void {
    let rows = [[1, two], [3, 4]]
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="rows",type=[2][2]Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [2][2]Int
        local=Local(name="rows",type=[2][2]Int)
      value=ArrayMake(const=true): [2][2]Int
        elems[0]=ArrayMake(const=true): [2]Int
          elems[0]=IntConst(value=1): Int
          elems[1]=IntConst(value=2): Int
        elems[1]=ArrayMake(const=true): [2]Int
          elems[0]=IntConst(value=3): Int
          elems[1]=IntConst(value=4): Int
```

**A field read of a module constant is not a constant element**

Reading a field needs an address, so `base` becomes the global `test.base`
that `__const_init` fills, and `base.x` is a load out of it. A load is not a
constant, so `xs` is built in `main`.

```metall module
struct P { x Int y Int }

let base = P(3, 4)

fun main() void {
    let xs = [base.x]
}
```

```mir
Global(name="test.base",type=P)
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[1]Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [1]Int
        local=Local(name="xs",type=[1]Int)
      value=ArrayMake(): [1]Int
        elems[0]=Load(): Int
          place=FieldPlace(): Int
            base=GlobalPlace(): P
              global=Global(name="test.base",type=P)

Fun(name="__const_init",return=void)
  body=Block(scope=true)
    exprs[0]=Store()
      place=GlobalPlace(): P
        global=Global(name="test.base",type=P)
      value=StructMake(): P
        fields[0]=IntConst(value=3): Int
        fields[1]=IntConst(value=4): Int
```

**An element read out of a constant array is not a constant element**

Indexing is indexing wherever it is written: `table` becomes a global and
`table[1]` is a load through an `IndexPlace` into it, so `xs` is built in
`main`. `table`'s own array keeps its `const`, which is what `__const_init`
writes into the global.

```metall module
let table = [10, 20, 30]

fun main() void {
    let xs = [table[1]]
}
```

```mir
Global(name="test.table",type=[3]Int)
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[1]Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [1]Int
        local=Local(name="xs",type=[1]Int)
      value=ArrayMake(): [1]Int
        elems[0]=Load(): Int
          place=IndexPlace(): Int
            base=GlobalPlace(): [3]Int
              global=Global(name="test.table",type=[3]Int)
            index=IntConst(value=1): Int

Fun(name="__const_init",return=void)
  body=Block(scope=true)
    exprs[0]=Store()
      place=GlobalPlace(): [3]Int
        global=Global(name="test.table",type=[3]Int)
      value=ArrayMake(const=true): [3]Int
        elems[0]=IntConst(value=10): Int
        elems[1]=IntConst(value=20): Int
        elems[2]=IntConst(value=30): Int
```

**The address of a constant is not a constant element**

`&one` gives `one` the global `test.one`, but taking that global's address is
an `AddrOf` in `main`, so the array holding it is built there.

```metall module
let one = 1

fun main() void {
    let xs = [&one]
}
```

```mir
Global(name="test.one",type=Int)
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[1]&Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [1]&Int
        local=Local(name="xs",type=[1]&Int)
      value=ArrayMake(): [1]&Int
        elems[0]=AddrOf(): &Int
          place=GlobalPlace(): Int
            global=Global(name="test.one",type=Int)

Fun(name="__const_init",return=void)
  body=Block(scope=true)
    exprs[0]=Store()
      place=GlobalPlace(): Int
        global=Global(name="test.one",type=Int)
      value=IntConst(value=1): Int
```

**A filled array is not a constant element**

`[2 of 7]` is an `ArrayFill`: the value is evaluated once and copied into
every element at run time. Only the element-by-element `ArrayMake` can be
constant, so the array holding the fill is built in `main`.

```metall module
fun main() void {
    let xs = [[2 of 7]]
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[1][2]Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [1][2]Int
        local=Local(name="xs",type=[1][2]Int)
      value=ArrayMake(): [1][2]Int
        elems[0]=ArrayFill(len=2): [2]Int
          value=IntConst(value=7): Int
```

**A construction whose named arguments are out of field order is not a constant element**

`P(y = 5, x = 6)` names the fields in the other order, so the two arguments
evaluate into temporaries first and the element is a block rather than a bare
`StructMake`. Written `P(6, 5)` the same array would keep its `const`.

```metall module
struct P { x Int y Int }

fun main() void {
    let xs = [P(y = 5, x = 6)]
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[1]P)
  locals[1]=Local(index=1,name="__f0",type=Int)
  locals[2]=Local(index=2,name="__f1",type=Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [1]P
        local=Local(name="xs",type=[1]P)
      value=ArrayMake(): [1]P
        elems[0]=Block(): P
          exprs[0]=Store()
            place=LocalPlace(): Int
              local=Local(index=1,name="__f0",type=Int)
            value=IntConst(value=5): Int
          exprs[1]=Store()
            place=LocalPlace(): Int
              local=Local(index=2,name="__f1",type=Int)
            value=IntConst(value=6): Int
          exprs[2]=StructMake(): P
            fields[0]=Load(): Int
              place=LocalPlace(): Int
                local=Local(index=2,name="__f1",type=Int)
            fields[1]=Load(): Int
              place=LocalPlace(): Int
                local=Local(index=1,name="__f0",type=Int)
```

**An inclusive range is not a constant element**

A range is a `Range` struct of two fields, and `..=` is the exclusive form
with `+ 1` on the upper bound. That addition is an ordinary addition, so
`[1..=3]` is built in `main` while `[1..3]` would keep its `const`.

```metall module
fun main() void {
    let xs = [1..=3]
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[1]Range)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [1]Range
        local=Local(name="xs",type=[1]Range)
      value=ArrayMake(): [1]Range
        elems[0]=StructMake(): Range
          fields[0]=IntConst(value=1): Int
          fields[1]=Binary(op="+"): Int
            lhs=IntConst(value=3): Int
            rhs=IntConst(value=1): Int
```

**A subslice is not a constant element**

A subslice is a `SliceMake`, a `{ptr, len}` header over storage rather than a
literal or an aggregate of literals, so an array of subslices is built in
`main`. The array being sliced keeps its own `const`.

```metall module
fun main() void {
    let xs = [[1, 2][..]]
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="xs",type=[1][]Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [1][]Int
        local=Local(name="xs",type=[1][]Int)
      value=ArrayMake(): [1][]Int
        elems[0]=SliceMake(): []Int
          base=ArrayMake(const=true): [2]Int
            elems[0]=IntConst(value=1): Int
            elems[1]=IntConst(value=2): Int
          lo=IntConst(value=0): Int
          hi=IntConst(value=2): Int
```

**for-in over an array is an index loop, and the element read is unchecked**

The counter starts at -1 and increments at the top of the loop body, so
`continue` re-enters through the increment. The element read is `unchecked`
because the counter is bounded by the very length a check would test. The
written index binding `i` is that counter, not a second local. The array's
address is taken into `__f1` once, before the loop, and the length and every
element are read through it, so the iterand is evaluated once.

```metall module
fun main() void {
    for x, i in [5, 6] {
        DebugIntern.print_int(x + i)
    }
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="__f0",type=[2]Int)
  locals[1]=Local(index=1,name="__f1",type=&[2]Int)
  locals[2]=Local(index=2,name="i",type=Int)
  locals[3]=Local(index=3,name="x",type=Int)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Store()
        place=LocalPlace(): [2]Int
          local=Local(name="__f0",type=[2]Int)
        value=ArrayMake(const=true): [2]Int
          elems[0]=IntConst(value=5): Int
          elems[1]=IntConst(value=6): Int
      exprs[1]=Store()
        place=LocalPlace(): &[2]Int
          local=Local(index=1,name="__f1",type=&[2]Int)
        value=AddrOf(): &[2]Int
          place=LocalPlace(): [2]Int
            local=Local(name="__f0",type=[2]Int)
      exprs[2]=Store()
        place=LocalPlace(): Int
          local=Local(index=2,name="i",type=Int)
        value=IntConst(value=-1): Int
      exprs[3]=Loop()
        body=Block()
          exprs[0]=Store()
            place=LocalPlace(): Int
              local=Local(index=2,name="i",type=Int)
            value=Binary(op="+"): Int
              lhs=Load(): Int
                place=LocalPlace(): Int
                  local=Local(index=2,name="i",type=Int)
              rhs=IntConst(value=1): Int
          exprs[1]=If()
            cond=Binary(op="<"): Bool
              lhs=Load(): Int
                place=LocalPlace(): Int
                  local=Local(index=2,name="i",type=Int)
              rhs=Len(): Int
                value=Load(): [2]Int
                  place=DerefPlace(): [2]Int
                    ptr=Load(): &[2]Int
                      place=LocalPlace(): &[2]Int
                        local=Local(index=1,name="__f1",type=&[2]Int)
            then=Block(scope=true)
              exprs[0]=Store()
                place=LocalPlace(): Int
                  local=Local(index=3,name="x",type=Int)
                value=Load(): Int
                  place=IndexPlace(unchecked=true): Int
                    base=DerefPlace(): [2]Int
                      ptr=Load(): &[2]Int
                        place=LocalPlace(): &[2]Int
                          local=Local(index=1,name="__f1",type=&[2]Int)
                    index=Load(): Int
                      place=LocalPlace(): Int
                        local=Local(index=2,name="i",type=Int)
              exprs[1]=Call(fun=DebugIntern.print_int)
                args[0]=Binary(op="+"): Int
                  lhs=Load(): Int
                    place=LocalPlace(): Int
                      local=Local(index=3,name="x",type=Int)
                  rhs=Load(): Int
                    place=LocalPlace(): Int
                      local=Local(index=2,name="i",type=Int)
                args[1]=IntConst(value=1): Int
                args[2]=BoolConst(value=true): Bool
            else=Block()
              exprs[0]=Break()
```

## For-in over iterators

**An instance can leave next() fewer variants than the declaration wrote**

`Res<T>` is written with two variants, and at `T = Str` they are one type, so
`Res<Str>` has one. Which variant carries an element is therefore settled per
instance, off the concrete `next()`.

```metall module
union Res<T> = Str | T

struct It<T> {
    v T
}

fun It.next(it &mut It) Res<T> {
    it.v
}

fun go<T>(it It<T>) void {
    mut i = it
    for v in i {
    }
}

fun main() void {
    go(It<Str>("x"))
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=test.go<Str>)
      args[0]=StructMake(): It<Str>
        fields[0]=StrConst(value="x"): Str

Fun(name="test.go<Str>",return=void)
  params[0]=Local(name="it",type=It<Str>)
  locals[0]=Local(name="it",type=It<Str>)
  locals[1]=Local(index=1,name="i",type=It<Str>)
  locals[2]=Local(index=2,name="v",type=Str)
  locals[3]=Local(index=3,name="__f0",type=Res<Str>)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): It<Str>
        local=Local(index=1,name="i",type=It<Str>)
      value=Load(): It<Str>
        place=LocalPlace(): It<Str>
          local=Local(name="it",type=It<Str>)
    exprs[1]=Loop()
      body=Block()
        exprs[0]=Store()
          place=LocalPlace(): Res<Str>
            local=Local(index=3,name="__f0",type=Res<Str>)
          value=Call(fun=test.It.next<Str>): Res<Str>
            args[0]=AddrOf(mut=true): &mut It<Str>
              place=LocalPlace(): It<Str>
                local=Local(index=1,name="i",type=It<Str>)
        exprs[1]=Switch()
          subject=Load(): Res<Str>
            place=LocalPlace(): Res<Str>
              local=Local(index=3,name="__f0",type=Res<Str>)
          cases[0]=SwitchCase(tags=[0])
            candidates[0]=SwitchCandidate()
              binding=Local(index=2,name="v",type=Str)
              body=Block(scope=true)
          else=SwitchElse()
            body=Block()
              exprs[0]=Break()

Fun(name="test.It.next<Str>",return=Res<Str>)
  params[0]=Local(name="it",type=&mut It<Str>)
  locals[0]=Local(name="it",type=&mut It<Str>)
  body=Block(scope=true): Res<Str>
    exprs[0]=UnionMake(): Res<Str>
      value=Load(): Str
        place=FieldPlace(): Str
          base=DerefPlace(): It<Str>
            ptr=Load(): &mut It<Str>
              place=LocalPlace(): &mut It<Str>
                local=Local(name="it",type=&mut It<Str>)
```

**for-in over a range is a next() loop by the time MIR sees it**

The iterand is copied into the private local `__f0`, so `next()` advances only
the copy. Every iteration calls `Range.next` on that local's address and
switches on the `?Int` it returns, over the option union's own tags: the tag
carrying a value binds `x` and runs the body, anything else breaks.
`Range.next` comes from the prelude and is emitted like any other function the
program calls.

```metall module
fun main() void {
    for x in 2..4 {
        DebugIntern.print_int(x)
    }
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="__f0",type=Range)
  locals[1]=Local(index=1,name="x",type=Int)
  locals[2]=Local(index=2,name="__f1",type=Option<Int>)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Store()
        place=LocalPlace(): Range
          local=Local(name="__f0",type=Range)
        value=StructMake(): Range
          fields[0]=IntConst(value=2): Int
          fields[1]=IntConst(value=4): Int
      exprs[1]=Loop()
        body=Block()
          exprs[0]=Store()
            place=LocalPlace(): Option<Int>
              local=Local(index=2,name="__f1",type=Option<Int>)
            value=Call(fun=prelude.Range.next): Option<Int>
              args[0]=AddrOf(mut=true): &mut Range
                place=LocalPlace(): Range
                  local=Local(name="__f0",type=Range)
          exprs[1]=Switch()
            subject=Load(): Option<Int>
              place=LocalPlace(): Option<Int>
                local=Local(index=2,name="__f1",type=Option<Int>)
            cases[0]=SwitchCase(tags=[0])
              candidates[0]=SwitchCandidate()
                binding=Local(index=1,name="x",type=Int)
                body=Block(scope=true)
                  exprs[0]=Call(fun=DebugIntern.print_int)
                    args[0]=Load(): Int
                      place=LocalPlace(): Int
                        local=Local(index=1,name="x",type=Int)
                    args[1]=IntConst(value=1): Int
                    args[2]=BoolConst(value=true): Bool
            else=SwitchElse()
              body=Block()
                exprs[0]=Break()

Fun(name="prelude.Range.next",return=Option<Int>)
  params[0]=Local(name="r",type=&mut Range)
  locals[0]=Local(name="r",type=&mut Range)
  locals[1]=Local(index=1,name="ret",type=Int)
  locals[2]=Local(index=2,name="__f0",type=&mut Int)
  body=Block(scope=true): Option<Int>
    exprs[0]=If()
      cond=Binary(op=">="): Bool
        lhs=Load(): Int
          place=FieldPlace(): Int
            base=DerefPlace(): Range
              ptr=Load(): &mut Range
                place=LocalPlace(): &mut Range
                  local=Local(name="r",type=&mut Range)
        rhs=Load(): Int
          place=FieldPlace(field=1): Int
            base=DerefPlace(): Range
              ptr=Load(): &mut Range
                place=LocalPlace(): &mut Range
                  local=Local(name="r",type=&mut Range)
      then=Block(scope=true)
        exprs[0]=Return()
          value=UnionMake(tag=1): Option<Int>
            value=StructMake(): None
    exprs[1]=Store()
      place=LocalPlace(): Int
        local=Local(index=1,name="ret",type=Int)
      value=Load(): Int
        place=FieldPlace(): Int
          base=DerefPlace(): Range
            ptr=Load(): &mut Range
              place=LocalPlace(): &mut Range
                local=Local(name="r",type=&mut Range)
    exprs[2]=Block()
      exprs[0]=Store()
        place=LocalPlace(): &mut Int
          local=Local(index=2,name="__f0",type=&mut Int)
        value=AddrOf(mut=true): &mut Int
          place=FieldPlace(): Int
            base=DerefPlace(): Range
              ptr=Load(): &mut Range
                place=LocalPlace(): &mut Range
                  local=Local(name="r",type=&mut Range)
      exprs[1]=Store()
        place=DerefPlace(): Int
          ptr=Load(): &mut Int
            place=LocalPlace(): &mut Int
              local=Local(index=2,name="__f0",type=&mut Int)
        value=Binary(op="+"): Int
          lhs=Load(): Int
            place=DerefPlace(): Int
              ptr=Load(): &mut Int
                place=LocalPlace(): &mut Int
                  local=Local(index=2,name="__f0",type=&mut Int)
          rhs=IntConst(value=1): Int
    exprs[3]=UnionMake(): Option<Int>
      value=Load(): Int
        place=LocalPlace(): Int
          local=Local(index=1,name="ret",type=Int)
```

**A loop over a variable advances the variable itself**

Every call of `next()` gets the address of `c`. So the loop goes on with the new
counter after the body assigns one to `c`.

```metall module
struct Counter { n Int }

fun Counter.next(c &mut Counter) ?Int {
    None()
}

fun main() void {
    mut c = Counter(0)
    for x in c {
        c = Counter(9)
    }
}
```

```mir
Fun(name="test.Counter.next",return=Option<Int>)
  params[0]=Local(name="c",type=&mut Counter)
  locals[0]=Local(name="c",type=&mut Counter)
  body=Block(scope=true): Option<Int>
    exprs[0]=UnionMake(tag=1): Option<Int>
      value=StructMake(): None

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="c",type=Counter)
  locals[1]=Local(index=1,name="x",type=Int)
  locals[2]=Local(index=2,name="__f0",type=Option<Int>)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Counter
        local=Local(name="c",type=Counter)
      value=StructMake(): Counter
        fields[0]=IntConst(value=0): Int
    exprs[1]=Loop()
      body=Block()
        exprs[0]=Store()
          place=LocalPlace(): Option<Int>
            local=Local(index=2,name="__f0",type=Option<Int>)
          value=Call(fun=test.Counter.next): Option<Int>
            args[0]=AddrOf(mut=true): &mut Counter
              place=LocalPlace(): Counter
                local=Local(name="c",type=Counter)
        exprs[1]=Switch()
          subject=Load(): Option<Int>
            place=LocalPlace(): Option<Int>
              local=Local(index=2,name="__f0",type=Option<Int>)
          cases[0]=SwitchCase(tags=[0])
            candidates[0]=SwitchCandidate()
              binding=Local(index=1,name="x",type=Int)
              body=Block(scope=true)
                exprs[0]=Store()
                  place=LocalPlace(): Counter
                    local=Local(name="c",type=Counter)
                  value=StructMake(): Counter
                    fields[0]=IntConst(value=9): Int
          else=SwitchElse()
            body=Block()
              exprs[0]=Break()
```

**A next() that takes its iterator by value is called with a copy**

`Stuck.next` takes its receiver by value instead of by `&mut`. The loop then
loads `__f0` for every call instead of passing its address, so each call works
on a fresh copy and no call can advance the iterator.

```metall module
struct Stuck { n Int }

fun Stuck.next(s Stuck) ?Int {
    None()
}

fun main() void {
    for x in Stuck(0) {
        DebugIntern.print_int(x)
    }
}
```

```mir
Fun(name="test.Stuck.next",return=Option<Int>)
  params[0]=Local(name="s",type=Stuck)
  locals[0]=Local(name="s",type=Stuck)
  body=Block(scope=true): Option<Int>
    exprs[0]=UnionMake(tag=1): Option<Int>
      value=StructMake(): None

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="__f0",type=Stuck)
  locals[1]=Local(index=1,name="x",type=Int)
  locals[2]=Local(index=2,name="__f1",type=Option<Int>)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Store()
        place=LocalPlace(): Stuck
          local=Local(name="__f0",type=Stuck)
        value=StructMake(): Stuck
          fields[0]=IntConst(value=0): Int
      exprs[1]=Loop()
        body=Block()
          exprs[0]=Store()
            place=LocalPlace(): Option<Int>
              local=Local(index=2,name="__f1",type=Option<Int>)
            value=Call(fun=test.Stuck.next): Option<Int>
              args[0]=Load(): Stuck
                place=LocalPlace(): Stuck
                  local=Local(name="__f0",type=Stuck)
          exprs[1]=Switch()
            subject=Load(): Option<Int>
              place=LocalPlace(): Option<Int>
                local=Local(index=2,name="__f1",type=Option<Int>)
            cases[0]=SwitchCase(tags=[0])
              candidates[0]=SwitchCandidate()
                binding=Local(index=1,name="x",type=Int)
                body=Block(scope=true)
                  exprs[0]=Call(fun=DebugIntern.print_int)
                    args[0]=Load(): Int
                      place=LocalPlace(): Int
                        local=Local(index=1,name="x",type=Int)
                    args[1]=IntConst(value=1): Int
                    args[2]=BoolConst(value=true): Bool
            else=SwitchElse()
              body=Block()
                exprs[0]=Break()
```

**A loop over an element of an array evaluates the index once**

The address of `cs[pick()]` is stored in `__f0` before the loop.

```metall module
struct Counter { n Int }

fun Counter.next(c &mut Counter) ?Int { None() }

fun pick() Int { 0 }

fun main() void {
    mut cs = [Counter(0)]
    for x in cs[pick()] { }
}
```

```mir
Fun(name="test.Counter.next",return=Option<Int>)
  params[0]=Local(name="c",type=&mut Counter)
  locals[0]=Local(name="c",type=&mut Counter)
  body=Block(scope=true): Option<Int>
    exprs[0]=UnionMake(tag=1): Option<Int>
      value=StructMake(): None

Fun(name="test.pick",return=Int)
  body=Block(scope=true): Int
    exprs[0]=IntConst(value=0): Int

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="cs",type=[1]Counter)
  locals[1]=Local(index=1,name="__f0",type=&mut Counter)
  locals[2]=Local(index=2,name="x",type=Int)
  locals[3]=Local(index=3,name="__f1",type=Option<Int>)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): [1]Counter
        local=Local(name="cs",type=[1]Counter)
      value=ArrayMake(const=true): [1]Counter
        elems[0]=StructMake(): Counter
          fields[0]=IntConst(value=0): Int
    exprs[1]=Block()
      exprs[0]=Store()
        place=LocalPlace(): &mut Counter
          local=Local(index=1,name="__f0",type=&mut Counter)
        value=AddrOf(mut=true): &mut Counter
          place=IndexPlace(): Counter
            base=LocalPlace(): [1]Counter
              local=Local(name="cs",type=[1]Counter)
            index=Call(fun=test.pick): Int
      exprs[1]=Loop()
        body=Block()
          exprs[0]=Store()
            place=LocalPlace(): Option<Int>
              local=Local(index=3,name="__f1",type=Option<Int>)
            value=Call(fun=test.Counter.next): Option<Int>
              args[0]=AddrOf(mut=true): &mut Counter
                place=DerefPlace(): Counter
                  ptr=Load(): &mut Counter
                    place=LocalPlace(): &mut Counter
                      local=Local(index=1,name="__f0",type=&mut Counter)
          exprs[1]=Switch()
            subject=Load(): Option<Int>
              place=LocalPlace(): Option<Int>
                local=Local(index=3,name="__f1",type=Option<Int>)
            cases[0]=SwitchCase(tags=[0])
              candidates[0]=SwitchCandidate()
                binding=Local(index=2,name="x",type=Int)
                body=Block(scope=true)
            else=SwitchElse()
              body=Block()
                exprs[0]=Break()
```

**A loop over a type parameter that is a reference advances the iterator behind the reference**

`i` is a `&mut Counter` in `walk.<&mut Counter>`, and `Counter.next` gets exactly
that reference.

```metall module
shape Count {
    fun Count.next(c &mut Count) ?Int
}

struct Counter { n Int }

fun Counter.next(c &mut Counter) ?Int { None() }

fun walk<C Count>(c C) void {
    mut i = c
    for x in i { }
}

fun main() void {
    mut c = Counter(0)
    walk(&mut c)
}
```

```mir
Fun(name="test.Counter.next",return=Option<Int>)
  params[0]=Local(name="c",type=&mut Counter)
  locals[0]=Local(name="c",type=&mut Counter)
  body=Block(scope=true): Option<Int>
    exprs[0]=UnionMake(tag=1): Option<Int>
      value=StructMake(): None

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="c",type=Counter)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Counter
        local=Local(name="c",type=Counter)
      value=StructMake(): Counter
        fields[0]=IntConst(value=0): Int
    exprs[1]=Call(fun=test.walk<&mut Counter>)
      args[0]=AddrOf(mut=true): &mut Counter
        place=LocalPlace(): Counter
          local=Local(name="c",type=Counter)

Fun(name="test.walk<&mut Counter>",return=void)
  params[0]=Local(name="c",type=&mut Counter)
  locals[0]=Local(name="c",type=&mut Counter)
  locals[1]=Local(index=1,name="i",type=&mut Counter)
  locals[2]=Local(index=2,name="x",type=Int)
  locals[3]=Local(index=3,name="__f0",type=Option<Int>)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): &mut Counter
        local=Local(index=1,name="i",type=&mut Counter)
      value=Load(): &mut Counter
        place=LocalPlace(): &mut Counter
          local=Local(name="c",type=&mut Counter)
    exprs[1]=Loop()
      body=Block()
        exprs[0]=Store()
          place=LocalPlace(): Option<Int>
            local=Local(index=3,name="__f0",type=Option<Int>)
          value=Call(fun=test.Counter.next): Option<Int>
            args[0]=AddrOf(mut=true): &mut Counter
              place=DerefPlace(): Counter
                ptr=Load(): &mut Counter
                  place=LocalPlace(): &mut Counter
                    local=Local(index=1,name="i",type=&mut Counter)
        exprs[1]=Switch()
          subject=Load(): Option<Int>
            place=LocalPlace(): Option<Int>
              local=Local(index=3,name="__f0",type=Option<Int>)
          cases[0]=SwitchCase(tags=[0])
            candidates[0]=SwitchCandidate()
              binding=Local(index=2,name="x",type=Int)
              body=Block(scope=true)
          else=SwitchElse()
            body=Block()
              exprs[0]=Break()
```

**A loop over a variable does not call next_slice()**

The program can go on with `p` after a `break`. `next_slice()` would have taken
elements out of `p` that the body never got.

```metall module
struct Pieces { rest []Int }

fun Pieces.next(p &mut Pieces) ?Int { None() }

fun Pieces.next_slice(p &mut Pieces) ?[]Int { None() }

fun main() void {
    mut p = Pieces([1, 2][..])
    for x in p {
        break
    }
}
```

```mir
Fun(name="test.Pieces.next",return=Option<Int>)
  params[0]=Local(name="p",type=&mut Pieces)
  locals[0]=Local(name="p",type=&mut Pieces)
  body=Block(scope=true): Option<Int>
    exprs[0]=UnionMake(tag=1): Option<Int>
      value=StructMake(): None

Fun(name="test.Pieces.next_slice",return=Option<[]Int>)
  params[0]=Local(name="p",type=&mut Pieces)
  locals[0]=Local(name="p",type=&mut Pieces)
  body=Block(scope=true): Option<[]Int>
    exprs[0]=UnionMake(tag=1): Option<[]Int>
      value=StructMake(): None

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="p",type=Pieces)
  locals[1]=Local(index=1,name="x",type=Int)
  locals[2]=Local(index=2,name="__f0",type=Option<Int>)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Pieces
        local=Local(name="p",type=Pieces)
      value=StructMake(): Pieces
        fields[0]=SliceMake(): []Int
          base=ArrayMake(const=true): [2]Int
            elems[0]=IntConst(value=1): Int
            elems[1]=IntConst(value=2): Int
          lo=IntConst(value=0): Int
          hi=IntConst(value=2): Int
    exprs[1]=Loop()
      body=Block()
        exprs[0]=Store()
          place=LocalPlace(): Option<Int>
            local=Local(index=2,name="__f0",type=Option<Int>)
          value=Call(fun=test.Pieces.next): Option<Int>
            args[0]=AddrOf(mut=true): &mut Pieces
              place=LocalPlace(): Pieces
                local=Local(name="p",type=Pieces)
        exprs[1]=Switch()
          subject=Load(): Option<Int>
            place=LocalPlace(): Option<Int>
              local=Local(index=2,name="__f0",type=Option<Int>)
          cases[0]=SwitchCase(tags=[0])
            candidates[0]=SwitchCandidate()
              binding=Local(index=1,name="x",type=Int)
              body=Block(scope=true)
                exprs[0]=Break()
          else=SwitchElse()
            body=Block()
              exprs[0]=Break()
```

**A loop does not call next_slice() if the type parameter is a reference to an iterator**

`{ p }` copies only the reference in `walk.<&mut Pieces>`. The caller can go on
with its iterator after the loop.

```metall module
shape Chunked {
    fun Chunked.next(c &mut Chunked) ?Int
    fun Chunked.next_slice(c &mut Chunked) ?[]Int
}

struct Pieces { rest []Int }

fun Pieces.next(p &mut Pieces) ?Int { None() }

fun Pieces.next_slice(p &mut Pieces) ?[]Int { None() }

fun walk<C Chunked>(p C) void {
    for x in { p } {
        break
    }
}

fun main() void {
    mut p = Pieces([1, 2][..])
    walk(&mut p)
}
```

```mir
Fun(name="test.Pieces.next",return=Option<Int>)
  params[0]=Local(name="p",type=&mut Pieces)
  locals[0]=Local(name="p",type=&mut Pieces)
  body=Block(scope=true): Option<Int>
    exprs[0]=UnionMake(tag=1): Option<Int>
      value=StructMake(): None

Fun(name="test.Pieces.next_slice",return=Option<[]Int>)
  params[0]=Local(name="p",type=&mut Pieces)
  locals[0]=Local(name="p",type=&mut Pieces)
  body=Block(scope=true): Option<[]Int>
    exprs[0]=UnionMake(tag=1): Option<[]Int>
      value=StructMake(): None

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="p",type=Pieces)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Pieces
        local=Local(name="p",type=Pieces)
      value=StructMake(): Pieces
        fields[0]=SliceMake(): []Int
          base=ArrayMake(const=true): [2]Int
            elems[0]=IntConst(value=1): Int
            elems[1]=IntConst(value=2): Int
          lo=IntConst(value=0): Int
          hi=IntConst(value=2): Int
    exprs[1]=Call(fun=test.walk<&mut Pieces>)
      args[0]=AddrOf(mut=true): &mut Pieces
        place=LocalPlace(): Pieces
          local=Local(name="p",type=Pieces)

Fun(name="test.walk<&mut Pieces>",return=void)
  params[0]=Local(name="p",type=&mut Pieces)
  locals[0]=Local(name="p",type=&mut Pieces)
  locals[1]=Local(index=1,name="__f0",type=&mut Pieces)
  locals[2]=Local(index=2,name="x",type=Int)
  locals[3]=Local(index=3,name="__f1",type=Option<Int>)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Store()
        place=LocalPlace(): &mut Pieces
          local=Local(index=1,name="__f0",type=&mut Pieces)
        value=Block(scope=true): &mut Pieces
          exprs[0]=Load(): &mut Pieces
            place=LocalPlace(): &mut Pieces
              local=Local(name="p",type=&mut Pieces)
      exprs[1]=Loop()
        body=Block()
          exprs[0]=Store()
            place=LocalPlace(): Option<Int>
              local=Local(index=3,name="__f1",type=Option<Int>)
            value=Call(fun=test.Pieces.next): Option<Int>
              args[0]=AddrOf(mut=true): &mut Pieces
                place=DerefPlace(): Pieces
                  ptr=Load(): &mut Pieces
                    place=LocalPlace(): &mut Pieces
                      local=Local(index=1,name="__f0",type=&mut Pieces)
          exprs[1]=Switch()
            subject=Load(): Option<Int>
              place=LocalPlace(): Option<Int>
                local=Local(index=3,name="__f1",type=Option<Int>)
            cases[0]=SwitchCase(tags=[0])
              candidates[0]=SwitchCandidate()
                binding=Local(index=2,name="x",type=Int)
                body=Block(scope=true)
                  exprs[0]=Break()
            else=SwitchElse()
              body=Block()
                exprs[0]=Break()
```

**An iterator with a next_slice() gets a loop over slices and one over the elements**

`Pieces.next_slice` returns the elements in pieces, so the loop never calls
`next()`. The inner loop counts `__f3` through the slice `__f2`. A `break` in the
body leaves the inner loop while `__f3` is still inside of the slice. The check
after the inner loop finds that out and leaves the outer loop too.

```metall module
struct Pieces { rest []Int }

fun Pieces.next(p &mut Pieces) ?Int { None() }

fun Pieces.next_slice(p &mut Pieces) ?[]Int { None() }

fun main() void {
    for x, i in Pieces([1, 2][..]) {
        break
    }
}
```

```mir
Fun(name="test.Pieces.next",return=Option<Int>)
  params[0]=Local(name="p",type=&mut Pieces)
  locals[0]=Local(name="p",type=&mut Pieces)
  body=Block(scope=true): Option<Int>
    exprs[0]=UnionMake(tag=1): Option<Int>
      value=StructMake(): None

Fun(name="test.Pieces.next_slice",return=Option<[]Int>)
  params[0]=Local(name="p",type=&mut Pieces)
  locals[0]=Local(name="p",type=&mut Pieces)
  body=Block(scope=true): Option<[]Int>
    exprs[0]=UnionMake(tag=1): Option<[]Int>
      value=StructMake(): None

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="__f0",type=Pieces)
  locals[1]=Local(index=1,name="i",type=Int)
  locals[2]=Local(index=2,name="x",type=Int)
  locals[3]=Local(index=3,name="__f1",type=Option<[]Int>)
  locals[4]=Local(index=4,name="__f2",type=[]Int)
  locals[5]=Local(index=5,name="__f3",type=Int)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Store()
        place=LocalPlace(): Pieces
          local=Local(name="__f0",type=Pieces)
        value=StructMake(): Pieces
          fields[0]=SliceMake(): []Int
            base=ArrayMake(const=true): [2]Int
              elems[0]=IntConst(value=1): Int
              elems[1]=IntConst(value=2): Int
            lo=IntConst(value=0): Int
            hi=IntConst(value=2): Int
      exprs[1]=Store()
        place=LocalPlace(): Int
          local=Local(index=1,name="i",type=Int)
        value=IntConst(value=-1): Int
      exprs[2]=Loop()
        body=Block()
          exprs[0]=Store()
            place=LocalPlace(): Option<[]Int>
              local=Local(index=3,name="__f1",type=Option<[]Int>)
            value=Call(fun=test.Pieces.next_slice): Option<[]Int>
              args[0]=AddrOf(mut=true): &mut Pieces
                place=LocalPlace(): Pieces
                  local=Local(name="__f0",type=Pieces)
          exprs[1]=Switch()
            subject=Load(): Option<[]Int>
              place=LocalPlace(): Option<[]Int>
                local=Local(index=3,name="__f1",type=Option<[]Int>)
            cases[0]=SwitchCase(tags=[0])
              candidates[0]=SwitchCandidate()
                binding=Local(index=4,name="__f2",type=[]Int)
                body=Block()
                  exprs[0]=Store()
                    place=LocalPlace(): Int
                      local=Local(index=5,name="__f3",type=Int)
                    value=IntConst(value=-1): Int
                  exprs[1]=Loop()
                    body=Block()
                      exprs[0]=Store()
                        place=LocalPlace(): Int
                          local=Local(index=5,name="__f3",type=Int)
                        value=Binary(op="+"): Int
                          lhs=Load(): Int
                            place=LocalPlace(): Int
                              local=Local(index=5,name="__f3",type=Int)
                          rhs=IntConst(value=1): Int
                      exprs[1]=If()
                        cond=Binary(op="<"): Bool
                          lhs=Load(): Int
                            place=LocalPlace(): Int
                              local=Local(index=5,name="__f3",type=Int)
                          rhs=Len(): Int
                            value=Load(): []Int
                              place=LocalPlace(): []Int
                                local=Local(index=4,name="__f2",type=[]Int)
                        then=Block(scope=true)
                          exprs[0]=Store()
                            place=LocalPlace(): Int
                              local=Local(index=1,name="i",type=Int)
                            value=Binary(op="+"): Int
                              lhs=Load(): Int
                                place=LocalPlace(): Int
                                  local=Local(index=1,name="i",type=Int)
                              rhs=IntConst(value=1): Int
                          exprs[1]=Store()
                            place=LocalPlace(): Int
                              local=Local(index=2,name="x",type=Int)
                            value=Load(): Int
                              place=IndexPlace(unchecked=true): Int
                                base=LocalPlace(): []Int
                                  local=Local(index=4,name="__f2",type=[]Int)
                                index=Load(): Int
                                  place=LocalPlace(): Int
                                    local=Local(index=5,name="__f3",type=Int)
                          exprs[2]=Break()
                        else=Block()
                          exprs[0]=Break()
                  exprs[2]=If()
                    cond=Binary(op="<"): Bool
                      lhs=Load(): Int
                        place=LocalPlace(): Int
                          local=Local(index=5,name="__f3",type=Int)
                      rhs=Len(): Int
                        value=Load(): []Int
                          place=LocalPlace(): []Int
                            local=Local(index=4,name="__f2",type=[]Int)
                    then=Block()
                      exprs[0]=Break()
                    else=Block()
            else=SwitchElse()
              body=Block()
                exprs[0]=Break()
```

**A next_slice() with another signature is a method like any other**

`Words.next_slice` returns slices, but `next` does not return the elements of
these slices. The loop calls `next()`.

```metall module
struct Words { n Int }

fun Words.next(w &mut Words) ?Bool { None() }

fun Words.next_slice(w &mut Words) ?[]Int { None() }

fun main() void {
    for x in Words(1) {
    }
}
```

```mir
Fun(name="test.Words.next",return=Option<Bool>)
  params[0]=Local(name="w",type=&mut Words)
  locals[0]=Local(name="w",type=&mut Words)
  body=Block(scope=true): Option<Bool>
    exprs[0]=UnionMake(tag=1): Option<Bool>
      value=StructMake(): None

Fun(name="test.Words.next_slice",return=Option<[]Int>)
  params[0]=Local(name="w",type=&mut Words)
  locals[0]=Local(name="w",type=&mut Words)
  body=Block(scope=true): Option<[]Int>
    exprs[0]=UnionMake(tag=1): Option<[]Int>
      value=StructMake(): None

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="__f0",type=Words)
  locals[1]=Local(index=1,name="x",type=Bool)
  locals[2]=Local(index=2,name="__f1",type=Option<Bool>)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Store()
        place=LocalPlace(): Words
          local=Local(name="__f0",type=Words)
        value=StructMake(): Words
          fields[0]=IntConst(value=1): Int
      exprs[1]=Loop()
        body=Block()
          exprs[0]=Store()
            place=LocalPlace(): Option<Bool>
              local=Local(index=2,name="__f1",type=Option<Bool>)
            value=Call(fun=test.Words.next): Option<Bool>
              args[0]=AddrOf(mut=true): &mut Words
                place=LocalPlace(): Words
                  local=Local(name="__f0",type=Words)
          exprs[1]=Switch()
            subject=Load(): Option<Bool>
              place=LocalPlace(): Option<Bool>
                local=Local(index=2,name="__f1",type=Option<Bool>)
            cases[0]=SwitchCase(tags=[0])
              candidates[0]=SwitchCandidate()
                binding=Local(index=1,name="x",type=Bool)
                body=Block(scope=true)
            else=SwitchElse()
              body=Block()
                exprs[0]=Break()
```

**A generic iterand's loop calls that instance's next()**

`next` is declared once on the generic struct `Bin` and emitted per instance.
The loop calls the instance its iterand names, `test.Bin.next.<Int>`, and `x`
is the `Int` that instance's `?T` carries.

```metall module
struct Bin<T> {
    item T
    taken Bool
}

fun Bin.next(b &mut Bin) ?T {
    if b.taken {
        return None()
    }
    b.taken = true
    b.item
}

fun main() void {
    for x in Bin<Int>(7, false) {
        DebugIntern.print_int(x)
    }
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="__f0",type=Bin<Int>)
  locals[1]=Local(index=1,name="x",type=Int)
  locals[2]=Local(index=2,name="__f1",type=Option<Int>)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Store()
        place=LocalPlace(): Bin<Int>
          local=Local(name="__f0",type=Bin<Int>)
        value=StructMake(): Bin<Int>
          fields[0]=IntConst(value=7): Int
          fields[1]=BoolConst(): Bool
      exprs[1]=Loop()
        body=Block()
          exprs[0]=Store()
            place=LocalPlace(): Option<Int>
              local=Local(index=2,name="__f1",type=Option<Int>)
            value=Call(fun=test.Bin.next<Int>): Option<Int>
              args[0]=AddrOf(mut=true): &mut Bin<Int>
                place=LocalPlace(): Bin<Int>
                  local=Local(name="__f0",type=Bin<Int>)
          exprs[1]=Switch()
            subject=Load(): Option<Int>
              place=LocalPlace(): Option<Int>
                local=Local(index=2,name="__f1",type=Option<Int>)
            cases[0]=SwitchCase(tags=[0])
              candidates[0]=SwitchCandidate()
                binding=Local(index=1,name="x",type=Int)
                body=Block(scope=true)
                  exprs[0]=Call(fun=DebugIntern.print_int)
                    args[0]=Load(): Int
                      place=LocalPlace(): Int
                        local=Local(index=1,name="x",type=Int)
                    args[1]=IntConst(value=1): Int
                    args[2]=BoolConst(value=true): Bool
            else=SwitchElse()
              body=Block()
                exprs[0]=Break()

Fun(name="test.Bin.next<Int>",return=Option<Int>)
  params[0]=Local(name="b",type=&mut Bin<Int>)
  locals[0]=Local(name="b",type=&mut Bin<Int>)
  body=Block(scope=true): Option<Int>
    exprs[0]=If()
      cond=Load(): Bool
        place=FieldPlace(field=1): Bool
          base=DerefPlace(): Bin<Int>
            ptr=Load(): &mut Bin<Int>
              place=LocalPlace(): &mut Bin<Int>
                local=Local(name="b",type=&mut Bin<Int>)
      then=Block(scope=true)
        exprs[0]=Return()
          value=UnionMake(tag=1): Option<Int>
            value=StructMake(): None
    exprs[1]=Store()
      place=FieldPlace(field=1): Bool
        base=DerefPlace(): Bin<Int>
          ptr=Load(): &mut Bin<Int>
            place=LocalPlace(): &mut Bin<Int>
              local=Local(name="b",type=&mut Bin<Int>)
      value=BoolConst(value=true): Bool
    exprs[2]=UnionMake(): Option<Int>
      value=Load(): Int
        place=FieldPlace(): Int
          base=DerefPlace(): Bin<Int>
            ptr=Load(): &mut Bin<Int>
              place=LocalPlace(): &mut Bin<Int>
                local=Local(name="b",type=&mut Bin<Int>)
```

## Generics

**A generic function that instantiates itself wider every time is cut off**

`f` asks for an `f` of a bigger type than the one it is, so the demands never
run out. The chain is cut at a depth no real program reaches, and reported
from the call the program made, where the type arguments are still small
enough to show what is growing.

```metall module
struct Nest<T> {
    v T
}

fun f<T>(x T) void {
    f(Nest(Nest(x)))
}

fun main() void {
    f(1)
}
```

```error
test.met:6:5: generic instantiation of f nests deeper than 64 levels; likely unbounded recursion
  instantiated in test.f<Int>
  instantiated in test.f<Nest<Nest<Int>>>
  instantiated in test.f<Nest<Nest<Nest<Nest<Int>>>>>
  instantiated in test.f<Nest<Nest<Nest<Nest<Nest<Nest<Int>>>>>>>
  instantiated in test.f<Nest<Nest<Nest<Nest<Nest<Nest<Nest<Nest<Int>>>>>>>>>
  instantiated in test.f<Nest<Nest<Nest<Nest<Nest<Nest<Nest<Nest<Nest<Nest<Int>>>>>>>>>>>
  ... 58 more, each wider than the last
    fun f<T>(x T) void {
        f(Nest(Nest(x)))
        ^^^^^^^^^^^^^^^^
    }
```

**A generic function is emitted once per type argument it is called with**

The declaration `id` is not emitted at all. `id.<Int>(1)` and `id("s")` each
name one instance, `test.id.<Int>` and `test.id.<Str>`, and an inferred type
argument reaches the same instance a written one would.

```metall module
fun id<T>(x T) T { x }

fun main() void {
    DebugIntern.print_int(id.<Int>(1))
    DebugIntern.print_str(id("s"))
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_int)
      args[0]=Call(fun=test.id<Int>): Int
        args[0]=IntConst(value=1): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
    exprs[1]=Call(fun=DebugIntern.print_str)
      args[0]=Call(fun=test.id<Str>): Str
        args[0]=StrConst(value="s"): Str
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool

Fun(name="test.id<Int>",return=Int)
  params[0]=Local(name="x",type=Int)
  locals[0]=Local(name="x",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Load(): Int
      place=LocalPlace(): Int
        local=Local(name="x",type=Int)

Fun(name="test.id<Str>",return=Str)
  params[0]=Local(name="x",type=Str)
  locals[0]=Local(name="x",type=Str)
  body=Block(scope=true): Str
    exprs[0]=Load(): Str
      place=LocalPlace(): Str
        local=Local(name="x",type=Str)
```

**A generic union instantiates into an ordinary union**

`let m Maybe<Int> = 1` wraps with `UnionMake` at tag 0, and the match switches
on tags 0 and 1. Those are the nodes a union written without a type parameter
produces, so nothing of `Maybe`'s `T` is left.

```metall module
union Maybe<T> = T | Bool

fun main() void {
    let m Maybe<Int> = 1
    match m {
        case Int n: DebugIntern.print_int(n)
        case Bool: DebugIntern.print_str("none")
    }
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="m",type=Maybe<Int>)
  locals[1]=Local(index=1,name="n",type=Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Maybe<Int>
        local=Local(name="m",type=Maybe<Int>)
      value=UnionMake(): Maybe<Int>
        value=IntConst(value=1): Int
    exprs[1]=Switch()
      subject=Load(): Maybe<Int>
        place=LocalPlace(): Maybe<Int>
          local=Local(name="m",type=Maybe<Int>)
      cases[0]=SwitchCase(tags=[0])
        candidates[0]=SwitchCandidate()
          binding=Local(index=1,name="n",type=Int)
          body=Block(scope=true)
            exprs[0]=Call(fun=DebugIntern.print_int)
              args[0]=Load(): Int
                place=LocalPlace(): Int
                  local=Local(index=1,name="n",type=Int)
              args[1]=IntConst(value=1): Int
              args[2]=BoolConst(value=true): Bool
      cases[1]=SwitchCase(tags=[1])
        candidates[0]=SwitchCandidate()
          body=Block(scope=true)
            exprs[0]=Call(fun=DebugIntern.print_str)
              args[0]=StrConst(value="none"): Str
              args[1]=IntConst(value=1): Int
              args[2]=BoolConst(value=true): Bool
```

**A generic call inside a generic body takes the outer instance's type arguments**

`outer` calls `inner.<T>` with its own `T`, which is `Int` in this instance, so
`test.outer.<Int>` calls `test.inner.<Int>` and no generic body is left to
emit.

```metall module
fun inner<T>(x T) T { x }

fun outer<T>(x T) T { inner.<T>(x) }

fun main() void {
    DebugIntern.print_int(outer.<Int>(7))
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_int)
      args[0]=Call(fun=test.outer<Int>): Int
        args[0]=IntConst(value=7): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool

Fun(name="test.outer<Int>",return=Int)
  params[0]=Local(name="x",type=Int)
  locals[0]=Local(name="x",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Call(fun=test.inner<Int>): Int
      args[0]=Load(): Int
        place=LocalPlace(): Int
          local=Local(name="x",type=Int)

Fun(name="test.inner<Int>",return=Int)
  params[0]=Local(name="x",type=Int)
  locals[0]=Local(name="x",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Load(): Int
      place=LocalPlace(): Int
        local=Local(name="x",type=Int)
```

**A declaration local to a generic body belongs to one instance**

A generic function may declare types and functions inside its body. Every
instance gets its own copy of them, even of a `struct Tally` and a `fun bump`
whose declared types name no type parameter at all: the dump holds
`test.describe.<Int>.bump` and `test.describe.<Str>.bump`, not one shared
`bump`.

```metall module
fun describe<T>(x T) Int {
    struct Tally { n Int }
    fun bump(t Tally) Tally { Tally(t.n + 1) }
    bump(Tally(40)).n
}

fun main() void {
    DebugIntern.print_int(describe.<Int>(1))
    DebugIntern.print_int(describe.<Str>("s"))
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_int)
      args[0]=Call(fun=test.describe<Int>): Int
        args[0]=IntConst(value=1): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
    exprs[1]=Call(fun=DebugIntern.print_int)
      args[0]=Call(fun=test.describe<Str>): Int
        args[0]=StrConst(value="s"): Str
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool

Fun(name="test.describe<Int>",return=Int)
  params[0]=Local(name="x",type=Int)
  locals[0]=Local(name="x",type=Int)
  locals[1]=Local(index=1,name="__f0",type=Tally)
  body=Block(scope=true): Int
    exprs[0]=Block(): Int
      exprs[0]=Store()
        place=LocalPlace(): Tally
          local=Local(index=1,name="__f0",type=Tally)
        value=Call(fun=test.describe<Int>.bump): Tally
          args[0]=StructMake(): Tally
            fields[0]=IntConst(value=40): Int
      exprs[1]=Load(): Int
        place=FieldPlace(): Int
          base=LocalPlace(): Tally
            local=Local(index=1,name="__f0",type=Tally)

Fun(name="test.describe<Str>",return=Int)
  params[0]=Local(name="x",type=Str)
  locals[0]=Local(name="x",type=Str)
  locals[1]=Local(index=1,name="__f0",type=Tally)
  body=Block(scope=true): Int
    exprs[0]=Block(): Int
      exprs[0]=Store()
        place=LocalPlace(): Tally
          local=Local(index=1,name="__f0",type=Tally)
        value=Call(fun=test.describe<Str>.bump): Tally
          args[0]=StructMake(): Tally
            fields[0]=IntConst(value=40): Int
      exprs[1]=Load(): Int
        place=FieldPlace(): Int
          base=LocalPlace(): Tally
            local=Local(index=1,name="__f0",type=Tally)

Fun(name="test.describe<Int>.bump",return=Tally)
  params[0]=Local(name="t",type=Tally)
  locals[0]=Local(name="t",type=Tally)
  body=Block(scope=true): Tally
    exprs[0]=StructMake(): Tally
      fields[0]=Binary(op="+"): Int
        lhs=Load(): Int
          place=FieldPlace(): Int
            base=LocalPlace(): Tally
              local=Local(name="t",type=Tally)
        rhs=IntConst(value=1): Int

Fun(name="test.describe<Str>.bump",return=Tally)
  params[0]=Local(name="t",type=Tally)
  locals[0]=Local(name="t",type=Tally)
  body=Block(scope=true): Tally
    exprs[0]=StructMake(): Tally
      fields[0]=Binary(op="+"): Int
        lhs=Load(): Int
          place=FieldPlace(): Int
            base=LocalPlace(): Tally
              local=Local(name="t",type=Tally)
        rhs=IntConst(value=1): Int
```

**A local declaration's body resolves the enclosing type parameter**

A function declared inside a generic body may name the enclosing type
parameter. `size` is emitted once per instance, so `T.base()` inside it
resolves per instance too: `test.describe.<P>.size` calls `test.P.base` and
`test.describe.<Q>.size` calls `test.Q.base`.

```metall module
shape HasBase {
    fun HasBase.base() Int
}

struct P { x Int }
fun P.base() Int { 8 }

struct Q { y Int }
fun Q.base() Int { 16 }

fun describe<T HasBase>() Int {
    fun size() Int { T.base() }
    size()
}

fun main() void {
    DebugIntern.print_int(describe.<P>())
    DebugIntern.print_int(describe.<Q>())
}
```

```mir
Fun(name="test.P.base",return=Int)
  body=Block(scope=true): Int
    exprs[0]=IntConst(value=8): Int

Fun(name="test.Q.base",return=Int)
  body=Block(scope=true): Int
    exprs[0]=IntConst(value=16): Int

Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_int)
      args[0]=Call(fun=test.describe<P>): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
    exprs[1]=Call(fun=DebugIntern.print_int)
      args[0]=Call(fun=test.describe<Q>): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool

Fun(name="test.describe<P>",return=Int)
  body=Block(scope=true): Int
    exprs[0]=Call(fun=test.describe<P>.size): Int

Fun(name="test.describe<Q>",return=Int)
  body=Block(scope=true): Int
    exprs[0]=Call(fun=test.describe<Q>.size): Int

Fun(name="test.describe<P>.size",return=Int)
  body=Block(scope=true): Int
    exprs[0]=Call(fun=test.P.base): Int

Fun(name="test.describe<Q>.size",return=Int)
  body=Block(scope=true): Int
    exprs[0]=Call(fun=test.Q.base): Int
```

**A value parameter lowers to the instance's constant**

`zero` gets its value written out, `bytes` infers it from the `[4]U8` it is
handed, and both come out as instances at 4: `test.zero<4>` and
`test.bytes<4>`. Inside each body `size` is the constant 4, not a parameter
passed at run time, and `[size of U8(0)]` is a fill of length 4 by the time
MIR sees it.

```metall module
fun zero<size Int>() [size]U8 { [size of U8(0)] }

fun bytes<size Int>(a [size]U8) Int { size + a.len }

fun main() void {
    DebugIntern.print_int(bytes(zero.<4>()))
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_int)
      args[0]=Call(fun=test.bytes<4>): Int
        args[0]=Call(fun=test.zero<4>): [4]U8
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool

Fun(name="test.bytes<4>",return=Int)
  params[0]=Local(name="a",type=[4]U8)
  locals[0]=Local(name="a",type=[4]U8)
  body=Block(scope=true): Int
    exprs[0]=Binary(op="+"): Int
      lhs=IntConst(value=4): Int
      rhs=Len(): Int
        value=Load(): [4]U8
          place=LocalPlace(): [4]U8
            local=Local(name="a",type=[4]U8)

Fun(name="test.zero<4>",return=[4]U8)
  body=Block(scope=true): [4]U8
    exprs[0]=ArrayFill(len=4): [4]U8
      value=IntConst(value=0): U8
```

## Shapes

**A call on a type parameter resolves to each instance's own method**

Inside `zero_of`, `T.zero()` names only the fun the `HasZero` shape declares.
`test.zero_of.<P>` calls `test.P.zero` and `test.zero_of.<Q>` calls
`test.Q.zero`, so the two instances call different functions and no shape
survives into MIR.

```metall module
shape HasZero {
    fun HasZero.zero() HasZero
}

struct P { x Int }
fun P.zero() P { P(7) }

struct Q { y Int }
fun Q.zero() Q { Q(9) }

fun zero_of<T HasZero>() T {
    T.zero()
}

fun main() void {
    DebugIntern.print_int(zero_of.<P>().x)
    DebugIntern.print_int(zero_of.<Q>().y)
}
```

```mir
Fun(name="test.P.zero",return=P)
  body=Block(scope=true): P
    exprs[0]=StructMake(): P
      fields[0]=IntConst(value=7): Int

Fun(name="test.Q.zero",return=Q)
  body=Block(scope=true): Q
    exprs[0]=StructMake(): Q
      fields[0]=IntConst(value=9): Int

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="__f0",type=P)
  locals[1]=Local(index=1,name="__f1",type=Q)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_int)
      args[0]=Block(): Int
        exprs[0]=Store()
          place=LocalPlace(): P
            local=Local(name="__f0",type=P)
          value=Call(fun=test.zero_of<P>): P
        exprs[1]=Load(): Int
          place=FieldPlace(): Int
            base=LocalPlace(): P
              local=Local(name="__f0",type=P)
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
    exprs[1]=Call(fun=DebugIntern.print_int)
      args[0]=Block(): Int
        exprs[0]=Store()
          place=LocalPlace(): Q
            local=Local(index=1,name="__f1",type=Q)
          value=Call(fun=test.zero_of<Q>): Q
        exprs[1]=Load(): Int
          place=FieldPlace(): Int
            base=LocalPlace(): Q
              local=Local(index=1,name="__f1",type=Q)
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool

Fun(name="test.zero_of<P>",return=P)
  body=Block(scope=true): P
    exprs[0]=Call(fun=test.P.zero): P

Fun(name="test.zero_of<Q>",return=Q)
  body=Block(scope=true): Q
    exprs[0]=Call(fun=test.Q.zero): Q
```

**A shape call instantiated at an enum subset passes the value's address too**

`report` calls `e.is_fatal()` through the `Severity` shape. In
`report.<IOErr>` that call is `AppErr.is_fatal(&e)`: the same method and the
same address-of as the direct call above.

```metall module
shape Severity {
    fun Severity.is_fatal(s &Severity) Bool
}

enum AppErr U32
enum IOErr AppErr = broken_pipe

fun AppErr.is_fatal(a &AppErr) Bool {
    a.* == IOErr.broken_pipe
}

fun report<T Severity>(e T) Bool {
    e.is_fatal()
}

fun main() void {
    DebugIntern.print_bool(report(IOErr.broken_pipe))
}
```

```mir
EnumTable(enum=AppErr)
  rows[0]=EnumRow(tag=0)
    fields[0]=StrConst(value="test.IOErr.broken_pipe"): Str
    fields[1]=IntConst(value=0): U32
Fun(name="test.AppErr.is_fatal",return=Bool)
  params[0]=Local(name="a",type=&AppErr)
  locals[0]=Local(name="a",type=&AppErr)
  body=Block(scope=true): Bool
    exprs[0]=Binary(op="=="): Bool
      lhs=Load(): AppErr
        place=DerefPlace(): AppErr
          ptr=Load(): &AppErr
            place=LocalPlace(): &AppErr
              local=Local(name="a",type=&AppErr)
      rhs=IntConst(value=0): IOErr

Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Call(fun=DebugIntern.print_bool)
      args[0]=Call(fun=test.report<IOErr>): Bool
        args[0]=IntConst(value=0): IOErr
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool

Fun(name="test.report<IOErr>",return=Bool)
  params[0]=Local(name="e",type=IOErr)
  locals[0]=Local(name="e",type=IOErr)
  body=Block(scope=true): Bool
    exprs[0]=Call(fun=test.AppErr.is_fatal): Bool
      args[0]=AddrOf(): &AppErr
        place=LocalPlace(): IOErr
          local=Local(name="e",type=IOErr)
```

**A shape call instantiated at a reference passes that reference and not its address**

`r` is a `&T` in `call_show`, and in `call_show.<&Foo>` that makes it a `&&Foo`.
`Foo.show` takes a `&Foo`, so the call loads the `&Foo` that `r` points at.

```metall module
shape Show {
    fun Show.show(s &Show) Int
}

struct Foo { x Int }

fun Foo.show(f &Foo) Int { f.x }

fun call_show<T Show>(r &T) Int { r.show() }

fun main() void {
    let foo = Foo(7)
    let r = &foo
    DebugIntern.print_int(call_show(&r))
}
```

```mir
Fun(name="test.Foo.show",return=Int)
  params[0]=Local(name="f",type=&Foo)
  locals[0]=Local(name="f",type=&Foo)
  body=Block(scope=true): Int
    exprs[0]=Load(): Int
      place=FieldPlace(): Int
        base=DerefPlace(): Foo
          ptr=Load(): &Foo
            place=LocalPlace(): &Foo
              local=Local(name="f",type=&Foo)

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="foo",type=Foo)
  locals[1]=Local(index=1,name="r",type=&Foo)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Foo
        local=Local(name="foo",type=Foo)
      value=StructMake(): Foo
        fields[0]=IntConst(value=7): Int
    exprs[1]=Store()
      place=LocalPlace(): &Foo
        local=Local(index=1,name="r",type=&Foo)
      value=AddrOf(): &Foo
        place=LocalPlace(): Foo
          local=Local(name="foo",type=Foo)
    exprs[2]=Call(fun=DebugIntern.print_int)
      args[0]=Call(fun=test.call_show<&Foo>): Int
        args[0]=AddrOf(): &&Foo
          place=LocalPlace(): &Foo
            local=Local(index=1,name="r",type=&Foo)
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool

Fun(name="test.call_show<&Foo>",return=Int)
  params[0]=Local(name="r",type=&&Foo)
  locals[0]=Local(name="r",type=&&Foo)
  body=Block(scope=true): Int
    exprs[0]=Call(fun=test.Foo.show): Int
      args[0]=Load(): &Foo
        place=DerefPlace(): &Foo
          ptr=Load(): &&Foo
            place=LocalPlace(): &&Foo
              local=Local(name="r",type=&&Foo)
```

**A shape call instantiated at a reference to a generic type finds the type arguments of the method**

`r` is a `&&Box<Int>` in `call_show.<&Box<Int>>`. `Box.show` takes a `&Box<T>`, and
its `T` is the `Int` of the inner reference.

```metall module
shape Show {
    fun Show.show(s &Show) Int
}

struct Box<T> { x T }

fun Box.show(b &Box) Int { 1 }

fun call_show<T Show>(r &T) Int { r.show() }

fun main() void {
    let box = Box<Int>(7)
    let r = &box
    _ = call_show(&r)
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="box",type=Box<Int>)
  locals[1]=Local(index=1,name="r",type=&Box<Int>)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Box<Int>
        local=Local(name="box",type=Box<Int>)
      value=StructMake(): Box<Int>
        fields[0]=IntConst(value=7): Int
    exprs[1]=Store()
      place=LocalPlace(): &Box<Int>
        local=Local(index=1,name="r",type=&Box<Int>)
      value=AddrOf(): &Box<Int>
        place=LocalPlace(): Box<Int>
          local=Local(name="box",type=Box<Int>)
    exprs[2]=Block()
      exprs[0]=Call(fun=test.call_show<&Box<Int>>): Int
        args[0]=AddrOf(): &&Box<Int>
          place=LocalPlace(): &Box<Int>
            local=Local(index=1,name="r",type=&Box<Int>)

Fun(name="test.call_show<&Box<Int>>",return=Int)
  params[0]=Local(name="r",type=&&Box<Int>)
  locals[0]=Local(name="r",type=&&Box<Int>)
  body=Block(scope=true): Int
    exprs[0]=Call(fun=test.Box.show<Int>): Int
      args[0]=Load(): &Box<Int>
        place=DerefPlace(): &Box<Int>
          ptr=Load(): &&Box<Int>
            place=LocalPlace(): &&Box<Int>
              local=Local(name="r",type=&&Box<Int>)

Fun(name="test.Box.show<Int>",return=Int)
  params[0]=Local(name="b",type=&Box<Int>)
  locals[0]=Local(name="b",type=&Box<Int>)
  body=Block(scope=true): Int
    exprs[0]=IntConst(value=1): Int
```

**A shape method used as a value passes the inner reference on when the type argument is a reference**

`show` is called with a `&&Foo` in `call_show.<&Foo>`, and `Foo.show` takes a
`&Foo`. So the value is not `Foo.show` itself but a function that loads the
`&Foo` and calls `Foo.show`.

```metall module
shape Show {
    fun Show.show(s &Show) Int
}

struct Foo { x Int }

fun Foo.show(f &Foo) Int { 1 }

fun call_show<T Show>(r &T) Int {
    let show = T.show
    show(r)
}

fun main() void {
    let foo = Foo(7)
    let r = &foo
    _ = call_show(&r)
}
```

```mir
Fun(name="test.Foo.show",return=Int)
  params[0]=Local(name="f",type=&Foo)
  locals[0]=Local(name="f",type=&Foo)
  body=Block(scope=true): Int
    exprs[0]=IntConst(value=1): Int

Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="foo",type=Foo)
  locals[1]=Local(index=1,name="r",type=&Foo)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Foo
        local=Local(name="foo",type=Foo)
      value=StructMake(): Foo
        fields[0]=IntConst(value=7): Int
    exprs[1]=Store()
      place=LocalPlace(): &Foo
        local=Local(index=1,name="r",type=&Foo)
      value=AddrOf(): &Foo
        place=LocalPlace(): Foo
          local=Local(name="foo",type=Foo)
    exprs[2]=Block()
      exprs[0]=Call(fun=test.call_show<&Foo>): Int
        args[0]=AddrOf(): &&Foo
          place=LocalPlace(): &Foo
            local=Local(index=1,name="r",type=&Foo)

Fun(name="test.call_show<&Foo>",return=Int)
  params[0]=Local(name="r",type=&&Foo)
  locals[0]=Local(name="r",type=&&Foo)
  locals[1]=Local(index=1,name="show",type=fun(&&Foo) Int)
  body=Block(scope=true): Int
    exprs[0]=Store()
      place=LocalPlace(): fun(&&Foo) Int
        local=Local(index=1,name="show",type=fun(&&Foo) Int)
      value=FunValue(fun=test.Foo.show as Show.show): fun(&&Foo) Int
    exprs[1]=CallIndirect(): Int
      callee=Load(): fun(&&Foo) Int
        place=LocalPlace(): fun(&&Foo) Int
          local=Local(index=1,name="show",type=fun(&&Foo) Int)
      args[0]=Load(): &&Foo
        place=LocalPlace(): &&Foo
          local=Local(name="r",type=&&Foo)

Fun(name="test.Foo.show as Show.show",return=Int)
  params[0]=Local(name="f",type=&&Foo)
  locals[0]=Local(name="f",type=&&Foo)
  body=Block(scope=true): Int
    exprs[0]=Call(fun=test.Foo.show): Int
      args[0]=Load(): &Foo
        place=DerefPlace(): &Foo
          ptr=Load(): &&Foo
            place=LocalPlace(): &&Foo
              local=Local(name="f",type=&&Foo)
```

**A shape method of a generic type used as a value is the instance for the type argument**

```metall module
shape Show {
    fun Show.show(s Show) Int
}

struct Box<T> { x T }

fun Box.show(b Box) Int { 1 }

fun call_show<T Show>(t T) Int {
    let show = T.show
    show(t)
}

fun main() void {
    _ = call_show(Box<Int>(7))
}
```

```mir
Fun(name="test.main",return=void,main=true)
  body=Block(scope=true)
    exprs[0]=Block()
      exprs[0]=Call(fun=test.call_show<Box<Int>>): Int
        args[0]=StructMake(): Box<Int>
          fields[0]=IntConst(value=7): Int

Fun(name="test.call_show<Box<Int>>",return=Int)
  params[0]=Local(name="t",type=Box<Int>)
  locals[0]=Local(name="t",type=Box<Int>)
  locals[1]=Local(index=1,name="show",type=fun(Box<Int>) Int)
  body=Block(scope=true): Int
    exprs[0]=Store()
      place=LocalPlace(): fun(Box<Int>) Int
        local=Local(index=1,name="show",type=fun(Box<Int>) Int)
      value=FunValue(fun=test.Box.show<Int>): fun(Box<Int>) Int
    exprs[1]=CallIndirect(): Int
      callee=Load(): fun(Box<Int>) Int
        place=LocalPlace(): fun(Box<Int>) Int
          local=Local(index=1,name="show",type=fun(Box<Int>) Int)
      args[0]=Load(): Box<Int>
        place=LocalPlace(): Box<Int>
          local=Local(name="t",type=Box<Int>)

Fun(name="test.Box.show<Int>",return=Int)
  params[0]=Local(name="b",type=Box<Int>)
  locals[0]=Local(name="b",type=Box<Int>)
  body=Block(scope=true): Int
    exprs[0]=IntConst(value=1): Int
```

## Arenas

`let @a = Arena()` is an `ArenaCreate` into a local, and its destroy is armed
like a defer: `ArenaDestroy` appears at every exit of the scope the arena was
created in, and only there. The arena operations are nodes of their own,
never calls.

**An arena is created into a local and destroyed where its scope ends**

`ArenaCreate` writes into `__f0` and `@a` binds a copy of it. The destroy at
the end of `main` reads `__f0`, the arena created here.

```metall module
fun main() void {
    let @a = Arena()
    DebugIntern.print_int(1)
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="@a",type=Allocator)
  locals[1]=Local(index=1,name="__f0",type=Allocator)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Allocator
        local=Local(name="@a",type=Allocator)
      value=Block(): Allocator
        exprs[0]=Store()
          place=LocalPlace(): Allocator
            local=Local(index=1,name="__f0",type=Allocator)
          value=ArenaCreate(): Allocator
        exprs[1]=Load(): Allocator
          place=LocalPlace(): Allocator
            local=Local(index=1,name="__f0",type=Allocator)
    exprs[1]=Call(fun=DebugIntern.print_int)
      args[0]=IntConst(value=1): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
    exprs[2]=ArenaDestroy()
      arena=Load(): Allocator
        place=LocalPlace(): Allocator
          local=Local(index=1,name="__f0",type=Allocator)
```

**An early return duplicates the destroy like a defer**

```metall module
fun pick(c Bool) Int {
    let @a = Arena()
    if c {
        return 1
    }
    2
}
```

```mir
Fun(name="test.pick",return=Int)
  params[0]=Local(name="c",type=Bool)
  locals[0]=Local(name="c",type=Bool)
  locals[1]=Local(index=1,name="@a",type=Allocator)
  locals[2]=Local(index=2,name="__f0",type=Allocator)
  locals[3]=Local(index=3,name="__f1",type=Int)
  locals[4]=Local(index=4,name="__f2",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Store()
      place=LocalPlace(): Allocator
        local=Local(index=1,name="@a",type=Allocator)
      value=Block(): Allocator
        exprs[0]=Store()
          place=LocalPlace(): Allocator
            local=Local(index=2,name="__f0",type=Allocator)
          value=ArenaCreate(): Allocator
        exprs[1]=Load(): Allocator
          place=LocalPlace(): Allocator
            local=Local(index=2,name="__f0",type=Allocator)
    exprs[1]=If()
      cond=Load(): Bool
        place=LocalPlace(): Bool
          local=Local(name="c",type=Bool)
      then=Block(scope=true)
        exprs[0]=Block()
          exprs[0]=Store()
            place=LocalPlace(): Int
              local=Local(index=3,name="__f1",type=Int)
            value=IntConst(value=1): Int
          exprs[1]=ArenaDestroy()
            arena=Load(): Allocator
              place=LocalPlace(): Allocator
                local=Local(index=2,name="__f0",type=Allocator)
          exprs[2]=Return()
            value=Load(): Int
              place=LocalPlace(): Int
                local=Local(index=3,name="__f1",type=Int)
    exprs[2]=Store()
      place=LocalPlace(): Int
        local=Local(index=4,name="__f2",type=Int)
      value=IntConst(value=2): Int
    exprs[3]=ArenaDestroy()
      arena=Load(): Allocator
        place=LocalPlace(): Allocator
          local=Local(index=2,name="__f0",type=Allocator)
    exprs[4]=Load(): Int
      place=LocalPlace(): Int
        local=Local(index=4,name="__f2",type=Int)
```

**An arena written between two defers is destroyed after both**

The cleanup of `f` is `exprs[1]` to `exprs[3]`: the `defer` that prints 2, the
`defer` that prints 1, and then the `ArenaDestroy`. The first `defer` was
written before `let @a`, and it still runs before the destroy.

```metall module
fun f() void {
    defer { DebugIntern.print_int(1) }
    let @a = Arena()
    defer { DebugIntern.print_int(2) }
}
```

```mir
Fun(name="test.f",return=void)
  locals[0]=Local(name="@a",type=Allocator)
  locals[1]=Local(index=1,name="__f0",type=Allocator)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Allocator
        local=Local(name="@a",type=Allocator)
      value=Block(): Allocator
        exprs[0]=Store()
          place=LocalPlace(): Allocator
            local=Local(index=1,name="__f0",type=Allocator)
          value=ArenaCreate(): Allocator
        exprs[1]=Load(): Allocator
          place=LocalPlace(): Allocator
            local=Local(index=1,name="__f0",type=Allocator)
    exprs[1]=Block(scope=true)
      exprs[0]=Call(fun=DebugIntern.print_int)
        args[0]=IntConst(value=2): Int
        args[1]=IntConst(value=1): Int
        args[2]=BoolConst(value=true): Bool
    exprs[2]=Block(scope=true)
      exprs[0]=Call(fun=DebugIntern.print_int)
        args[0]=IntConst(value=1): Int
        args[1]=IntConst(value=1): Int
        args[2]=BoolConst(value=true): Bool
    exprs[3]=ArenaDestroy()
      arena=Load(): Allocator
        place=LocalPlace(): Allocator
          local=Local(index=1,name="__f0",type=Allocator)
```

**A sub-arena is created in its parent and has no destroy of its own**

`@a.arena()` is an `ArenaSub` naming the parent. The only `ArenaDestroy` reads
`__f0`, the arena that `Arena()` created.

```metall module
fun f() void {
    let @a = Arena()
    let @sub = @a.arena()
}
```

```mir
Fun(name="test.f",return=void)
  locals[0]=Local(name="@a",type=Allocator)
  locals[1]=Local(index=1,name="__f0",type=Allocator)
  locals[2]=Local(index=2,name="@sub",type=Allocator)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Allocator
        local=Local(name="@a",type=Allocator)
      value=Block(): Allocator
        exprs[0]=Store()
          place=LocalPlace(): Allocator
            local=Local(index=1,name="__f0",type=Allocator)
          value=ArenaCreate(): Allocator
        exprs[1]=Load(): Allocator
          place=LocalPlace(): Allocator
            local=Local(index=1,name="__f0",type=Allocator)
    exprs[1]=Store()
      place=LocalPlace(): Allocator
        local=Local(index=2,name="@sub",type=Allocator)
      value=ArenaSub(): Allocator
        arena=Load(): Allocator
          place=LocalPlace(): Allocator
            local=Local(name="@a",type=Allocator)
    exprs[2]=ArenaDestroy()
      arena=Load(): Allocator
        place=LocalPlace(): Allocator
          local=Local(index=1,name="__f0",type=Allocator)
```

**`@a.new` is an allocation node whose value is the reference it yields**

`@a.new(42)` is an `ArenaAlloc` naming the arena it allocates from and the
value written there, and `x` holds the `&mut Int` it yields. Reading `x.*` is
an ordinary deref of that reference.

```metall module
fun main() void {
    let @a = Arena()
    let x = @a.new(42)
    DebugIntern.print_int(x.*)
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="@a",type=Allocator)
  locals[1]=Local(index=1,name="__f0",type=Allocator)
  locals[2]=Local(index=2,name="x",type=&mut Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Allocator
        local=Local(name="@a",type=Allocator)
      value=Block(): Allocator
        exprs[0]=Store()
          place=LocalPlace(): Allocator
            local=Local(index=1,name="__f0",type=Allocator)
          value=ArenaCreate(): Allocator
        exprs[1]=Load(): Allocator
          place=LocalPlace(): Allocator
            local=Local(index=1,name="__f0",type=Allocator)
    exprs[1]=Store()
      place=LocalPlace(): &mut Int
        local=Local(index=2,name="x",type=&mut Int)
      value=ArenaAlloc(): &mut Int
        arena=Load(): Allocator
          place=LocalPlace(): Allocator
            local=Local(name="@a",type=Allocator)
        value=IntConst(value=42): Int
    exprs[2]=Call(fun=DebugIntern.print_int)
      args[0]=Load(): Int
        place=DerefPlace(): Int
          ptr=Load(): &mut Int
            place=LocalPlace(): &mut Int
              local=Local(index=2,name="x",type=&mut Int)
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool
    exprs[3]=ArenaDestroy()
      arena=Load(): Allocator
        place=LocalPlace(): Allocator
          local=Local(index=1,name="__f0",type=Allocator)
```

## Closures

A closure literal becomes a top-level fun of its own plus a `ClosureMake`
where the literal is written. The captures live in a synthesized struct
`__env_N`, one field per capture in written order: the value for a by-value
capture, the captured local's address for a `&` or `&mut` capture. The body
fun takes a pointer to that struct as its first parameter, `__ctx`, and
reaches each capture as an ordinary field through it.

**By-value and by-ref captures become env-struct fields**

`[a, &mut b]` gives `__env_0` two fields: a copy of `a`, taken where the
closure is written, and the address of `b`. The body reads its own copy for
`a` and derefs the address for `b`.

```metall module
fun main() void {
    let a = 1
    mut b = 2
    let f = fun[a, &mut b](x Int) Int { a + b.* + x }
    DebugIntern.print_int(f(3))
}
```

```mir
Fun(name="test.main",return=void,main=true)
  locals[0]=Local(name="a",type=Int)
  locals[1]=Local(index=1,name="b",type=Int)
  locals[2]=Local(index=2,name="f",type=fun(Int) Int)
  body=Block(scope=true)
    exprs[0]=Store()
      place=LocalPlace(): Int
        local=Local(name="a",type=Int)
      value=IntConst(value=1): Int
    exprs[1]=Store()
      place=LocalPlace(): Int
        local=Local(index=1,name="b",type=Int)
      value=IntConst(value=2): Int
    exprs[2]=Store()
      place=LocalPlace(): fun(Int) Int
        local=Local(index=2,name="f",type=fun(Int) Int)
      value=ClosureMake(fun=test.main.__fun_lit_0): fun(Int) Int
        env=StructMake(): __env_0
          fields[0]=Load(): Int
            place=LocalPlace(): Int
              local=Local(name="a",type=Int)
          fields[1]=AddrOf(mut=true): &mut Int
            place=LocalPlace(): Int
              local=Local(index=1,name="b",type=Int)
    exprs[3]=Call(fun=DebugIntern.print_int)
      args[0]=CallIndirect(): Int
        callee=Load(): fun(Int) Int
          place=LocalPlace(): fun(Int) Int
            local=Local(index=2,name="f",type=fun(Int) Int)
        args[0]=IntConst(value=3): Int
      args[1]=IntConst(value=1): Int
      args[2]=BoolConst(value=true): Bool

Fun(name="test.main.__fun_lit_0",return=Int,closure=true)
  params[0]=Local(name="__ctx",type=&__env_0)
  params[1]=Local(index=1,name="x",type=Int)
  locals[0]=Local(name="__ctx",type=&__env_0)
  locals[1]=Local(index=1,name="x",type=Int)
  body=Block(scope=true): Int
    exprs[0]=Binary(op="+"): Int
      lhs=Binary(op="+"): Int
        lhs=Load(): Int
          place=FieldPlace(): Int
            base=DerefPlace(): __env_0
              ptr=Load(): &__env_0
                place=LocalPlace(): &__env_0
                  local=Local(name="__ctx",type=&__env_0)
        rhs=Load(): Int
          place=DerefPlace(): Int
            ptr=Load(): &mut Int
              place=FieldPlace(field=1): &mut Int
                base=DerefPlace(): __env_0
                  ptr=Load(): &__env_0
                    place=LocalPlace(): &__env_0
                      local=Local(name="__ctx",type=&__env_0)
      rhs=Load(): Int
        place=LocalPlace(): Int
          local=Local(index=1,name="x",type=Int)
```

**`@a.closure` puts the env in the arena where the closure is made**

The `ClosureMake` carries the arena as well as the env, so `__env_0` is
allocated there rather than in `make`'s frame. `cell` is an arena allocation
of its own, so nothing the returned closure reaches lives in the frame that
made it.

```metall module
fun make(@a Arena) fun() Int {
    let cell = @a.new(7)
    @a.closure(fun[cell]() Int { cell.* })
}
```

```mir
Fun(name="test.make",return=fun() Int)
  params[0]=Local(name="@a",type=Allocator)
  locals[0]=Local(name="@a",type=Allocator)
  locals[1]=Local(index=1,name="cell",type=&mut Int)
  body=Block(scope=true): fun() Int
    exprs[0]=Store()
      place=LocalPlace(): &mut Int
        local=Local(index=1,name="cell",type=&mut Int)
      value=ArenaAlloc(): &mut Int
        arena=Load(): Allocator
          place=LocalPlace(): Allocator
            local=Local(name="@a",type=Allocator)
        value=IntConst(value=7): Int
    exprs[1]=ClosureMake(fun=test.make.__fun_lit_0): fun() Int
      env=StructMake(): __env_0
        fields[0]=Load(): &mut Int
          place=LocalPlace(): &mut Int
            local=Local(index=1,name="cell",type=&mut Int)
      arena=Load(): Allocator
        place=LocalPlace(): Allocator
          local=Local(name="@a",type=Allocator)

Fun(name="test.make.__fun_lit_0",return=Int,closure=true)
  params[0]=Local(name="__ctx",type=&__env_0)
  locals[0]=Local(name="__ctx",type=&__env_0)
  body=Block(scope=true): Int
    exprs[0]=Load(): Int
      place=DerefPlace(): Int
        ptr=Load(): &mut Int
          place=FieldPlace(): &mut Int
            base=DerefPlace(): __env_0
              ptr=Load(): &__env_0
                place=LocalPlace(): &__env_0
                  local=Local(name="__ctx",type=&__env_0)
```

## Inline Assembly

```metall
```

```module.std.asm
pub enum Reg U8 = x9 | x10

pub unsafe fun asm<n Int>(code Str, inout [n]U64, scratch_regs []Reg) [n]U64 {
    panic("implemented by the compiler")
}
```

**The code and the scratch registers can be module-level constants**

```metall module
use std.asm

let code = "add {0}, {0}, 1"
let regs = [asm.Reg.x10, asm.Reg.x9][..]

fun next(a U64) U64 {
    let out = unsafe asm.asm(code, [a], regs)
    out[0]
}
```

```mir
Fun(name="test.next",return=U64)
  params[0]=Local(name="a",type=U64)
  locals[0]=Local(name="a",type=U64)
  locals[1]=Local(index=1,name="out",type=[1]U64)
  body=Block(scope=true): U64
    exprs[0]=Store()
      place=LocalPlace(): [1]U64
        local=Local(index=1,name="out",type=[1]U64)
      value=Asm(code="add {0}, {0}, 1",scratch=["x10" "x9"]): [1]U64
        values=ArrayMake(): [1]U64
          elems[0]=Load(): U64
            place=LocalPlace(): U64
              local=Local(name="a",type=U64)
    exprs[1]=Load(): U64
      place=IndexPlace(): U64
        base=LocalPlace(): [1]U64
          local=Local(index=1,name="out",type=[1]U64)
        index=IntConst(value=0): Int
```

**Code that is not known at compile time is refused**

LLVM assembles the code while it compiles the program.

```metall module
use std.asm

fun run(code Str) void {
    _ = unsafe asm.asm(code, [0 of U64(0)], [])
}
```

```error
test.met:4:16: the code and the scratch registers of `asm` must be literals or module-level constants
    fun run(code Str) void {
        _ = unsafe asm.asm(code, [0 of U64(0)], [])
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**Scratch registers that are not known at compile time are refused**

```metall module
use std.asm

fun slice(regs []asm.Reg) void {
    _ = unsafe asm.asm("nop", [0 of U64(0)], regs)
}

fun element(reg asm.Reg) void {
    _ = unsafe asm.asm("nop", [0 of U64(0)], [reg][..])
}
```

```error
test.met:4:16: the code and the scratch registers of `asm` must be literals or module-level constants
    fun slice(regs []asm.Reg) void {
        _ = unsafe asm.asm("nop", [0 of U64(0)], regs)
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }

test.met:8:16: the code and the scratch registers of `asm` must be literals or module-level constants
    fun element(reg asm.Reg) void {
        _ = unsafe asm.asm("nop", [0 of U64(0)], [reg][..])
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```

**A `;` outside of a comment is refused**

On aarch64, `;` separates instructions on Linux but starts a comment on macOS.
The same code would do different things.

```metall module
use std.asm

fun commented(a U64) void {
    _ = unsafe asm.asm("nop // One; two", [a], [])
}

fun separated(a U64) void {
    _ = unsafe asm.asm("nop; nop // One", [a], [])
}
```

```error
test.met:8:16: assembly code cannot contain `;` outside of a comment, write one instruction per line
    fun separated(a U64) void {
        _ = unsafe asm.asm("nop; nop // One", [a], [])
                   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    }
```
