# HIR Lowering Tests

Each case lowers surface Metall into HIR and asserts one or both dumps: `hir`
is the structural tree, `desugared` renders the HIR back as Metall source and
shows what the sugar became. A `desugared` dump is Metall that parses again
and prints the same once more. The default parses a single statement. A
`module` tag parses a whole module.

## Imports

**A `use` keeps the path it was written with**

The segments of a path are carried through as they stand. Whether the last one
names a module or a symbol inside one is settled when the modules are
resolved, so nothing here tells `std.ffi` and `std.ffi.Ptr` apart. `use Name =
path` renames the import, and `pub use` hands it on to whoever imports this
module.

```metall module
use std.ffi
pub use RawPtr = std.ffi.Ptr

fun main() void {
}
```

```hir
Module(fileName="test.met",name="test",main=true)
  decls[0]=Import(segments=["std" "ffi"])
  decls[1]=Import(alias="RawPtr",segments=["std" "ffi" "Ptr"],pub=true)
  decls[2]=Fun(name="main")
    return=NamedType(name="void")
    body=Block()
```

## Modifiers

**Every modifier prints back in the order it is written**

A declaration's modifiers have one order: `pub nocopy unsafe sync` before
`struct` or `union`, `pub unsync unsafe` before `fun`. An `extern fun` is
unsafe without writing it, and `unsafe` cannot be written on it. The `...` of a
variadic extern stays where it was written, between the parameters or after
the last one.

```metall module
pub nocopy unsafe sync struct Shared {
    count Int
}

nocopy unsync union Local = Int | Str

pub unsync unsafe fun poke() void {}

pub extern fun abs(n I32) I32

extern("labs") fun labs_(n Int) Int

extern fun fcntl(fd I32, cmd I32, ... flags I32) I32

extern("fcntl") fun fcntl_get(fd I32, cmd I32, ...) I32
```

```desugared
pub nocopy unsafe sync struct Shared {
    count Int
}

nocopy unsync union Local = Int | Str

pub unsync unsafe fun poke() void {}

pub extern fun abs(n I32) I32

extern("labs") fun labs_(n Int) Int

extern fun fcntl(fd I32, cmd I32, ... flags I32) I32

extern("fcntl") fun fcntl_get(fd I32, cmd I32, ...) I32
```

## Loops

**An infinite loop stays a plain loop**

```metall
for {
    tick()
}
```

```desugared
for {
    tick()
}
```

**A conditional loop becomes loop plus if/break**

```metall
for x > 0 {
    x -= 1
}
```

```desugared
for {
    if x > 0 {
        x -= 1
    } else {
        break
    }
}
```

**A for-in loop is carried through whole, with its `&mut` and its index name**

A `for` with a condition expands here, but `for &mut x, i in xs` cannot: how
`xs` is iterated depends on its type, which is resolved later. The loop is
carried through with `x` still `&mut` and `i` still the index, so nothing the
source wrote is lost before it expands.

```metall
for &mut x, i in xs {
    x.bump(i)
}
```

```hir
ForIn(binding="x",ref=true,mut=true,index="i")
  iter=Ident(name="xs")
  body=Block()
    exprs[0]=Call()
      callee=FieldAccess(name="bump")
        subject=Ident(name="x")
      args[0]=Arg()
        value=Ident(name="i")
```

```desugared
for &mut x, i in xs {
    x.bump(i)
}
```

## When

**when becomes ifs, each case nested in the previous else block**

Metall has no `else if`: an `else` is always followed by `{`. So the second
case goes inside the first case's else block, and the `when`'s own else block
ends up innermost. Writing the nesting out by hand means the same thing.

```metall
when {
    case a > 1: big()
    case a > 0: small()
    else: none()
}
```

```desugared
if a > 1 {
    big()
} else {
    if a > 0 {
        small()
    } else {
        none()
    }
}
```

**A when with no else leaves the last if without one**

Nothing runs when no case matches, and that is an `if` with no else at the
bottom of the nesting.

```metall
when {
    case a: one()
    case b: two()
}
```

```desugared
if a {
    one()
} else {
    if b {
        two()
    }
}
```

## If

**A local fun and its name mean the same in either branch of an if**

Both branches of an `if` are blocks, so a `fun` with a name inside one is a
declaration there and naming it afterwards is a reference to it, in the `if`
branch and the `else` branch alike.

```metall
if c {
    fun a() Int {
        1
    }
    a
} else {
    fun b() Int {
        2
    }
    b
}
```

```desugared
if c {
    fun a() Int {
        1
    }
    a
} else {
    fun b() Int {
        2
    }
    b
}
```

## Compound assignment

**A compound assignment keeps its target and its operator**

```metall
xs[next_index()] += weight(x)
```

```hir
Assign(op="+")
  place=Index()
    subject=Ident(name="xs")
    index=Call()
      callee=Ident(name="next_index")
  value=Call()
    callee=Ident(name="weight")
    args[0]=Arg()
      value=Ident(name="x")
```

```desugared
xs[next_index()] += weight(x)
```

**A nested target keeps its shape too**

```metall
m[row()][col()] <<= 1
```

```desugared
m[row()][col()] <<= 1
```

## Closures

**A fun literal is a closure that keeps each capture and its mode**

`fun[a, &b, &mut c]` captures `a` by value, `b` by `&`, and `c` by `&mut`. The
closure holds the three in the written order with the mode on each, and prints
back as the same literal, so no capture changes how it is taken.

```metall
let f = fun[a, &b, &mut c](x Int) Int {
    a + b + c + x
}
```

```hir
Let(name="f")
  value=Closure()
    fun=Fun(name="__fun_lit_0")
      params[0]=Param(name="x")
        type=NamedType(name="Int")
      return=NamedType(name="Int")
      body=Block()
        exprs[0]=Binary(op="+")
          lhs=Binary(op="+")
            lhs=Binary(op="+")
              lhs=Ident(name="a")
              rhs=Ident(name="b")
            rhs=Ident(name="c")
          rhs=Ident(name="x")
    captures[0]=Capture(name="a")
    captures[1]=Capture(name="b",mode=&)
    captures[2]=Capture(name="c",mode=&mut)
```

```desugared
let f = fun[a, &b, &mut c](x Int) Int {
    a + b + c + x
}
```

**A fun literal keeps `unsync`, `noescape` and its parameter defaults**

```metall
let pick = unsync fun(r noescape &Int, n Int = 2) noescape &Int {
    r
}
```

```desugared
let pick = unsync fun(r noescape &Int, n Int = 2) noescape &Int {
    r
}
```

**A parameter keeps `nostore` in a fun, in a fun type and in a fun literal**

```metall module
fun fill(dst noescape nostore &mut Box, f fun(nostore &mut Box) void) void {
    let g = fun(b nostore &mut Box) void {}
}
```

```hir
Module(fileName="test.met",name="test",main=true)
  decls[0]=Fun(name="fill")
    params[0]=Param(name="dst",noescape=true,nostore=true)
      type=RefType(mut=true)
        elem=NamedType(name="Box")
    params[1]=Param(name="f")
      type=FunType(nostoreParams=[true])
        params[0]=RefType(mut=true)
          elem=NamedType(name="Box")
        return=NamedType(name="void")
    return=NamedType(name="void")
    body=Block()
      exprs[0]=Let(name="g")
        value=Closure()
          fun=Fun(name="__fun_lit_0")
            params[0]=Param(name="b",nostore=true)
              type=RefType(mut=true)
                elem=NamedType(name="Box")
            return=NamedType(name="void")
            body=Block()
```

```desugared
fun fill(dst noescape nostore &mut Box, f fun(nostore &mut Box) void) void {
    let g = fun(b nostore &mut Box) void {
    }
}
```

**A result keeps `nostore` in a fun, in a fun type and in a fun literal**

```metall module
fun make(x &Int, f fun() nostore &Int) nostore &Int {
    let g = fun() nostore &Int { x }
    x
}
```

```hir
Module(fileName="test.met",name="test",main=true)
  decls[0]=Fun(name="make",nostoreReturn=true)
    params[0]=Param(name="x")
      type=RefType()
        elem=NamedType(name="Int")
    params[1]=Param(name="f")
      type=FunType(nostoreReturn=true)
        return=RefType()
          elem=NamedType(name="Int")
    return=RefType()
      elem=NamedType(name="Int")
    body=Block()
      exprs[0]=Let(name="g")
        value=Closure()
          fun=Fun(name="__fun_lit_0",nostoreReturn=true)
            return=RefType()
              elem=NamedType(name="Int")
            body=Block()
              exprs[0]=Ident(name="x")
      exprs[1]=Ident(name="x")
```

```desugared
fun make(x &Int, f fun() nostore &Int) nostore &Int {
    let g = fun() nostore &Int {
        x
    }
    x
}
```

## Format strings

**An f-string is an `FStr` around a closure that writes it**

Every interpolation becomes one capture that holds its value, so `user.name`
and `age` are evaluated where the f-string stands and the closure only writes.
`width=w` is captured the same way. The literal `3` in `base=3` stays in the
call. `$sw` and `$0` are names no source can spell.

```metall
f"hi {user.name}, {age:width=w, base=3}!"
```

```hir
Construct()
  type=NamedType(name="FStr")
  args[0]=Arg()
    value=Closure(fString=true)
      fun=Fun(name="__fun_lit_0")
        params[0]=Param(name="$sw",noescape=true)
          type=RefType(mut=true)
            elem=NamedType(name="StrWriter")
        return=NamedType(name="void")
        body=Block()
          exprs[0]=Call()
            callee=FieldAccess(name="write")
              subject=Ident(name="$sw")
            args[0]=Arg()
              value=StrLit(value="hi ")
          exprs[1]=Call()
            callee=FieldAccess(name="write")
              subject=Ident(name="$sw")
            args[0]=Arg()
              value=Ident(name="$0")
          exprs[2]=Call()
            callee=FieldAccess(name="write")
              subject=Ident(name="$sw")
            args[0]=Arg()
              value=StrLit(value=", ")
          exprs[3]=Call()
            callee=FieldAccess(name="fmt_ext")
              subject=Ident(name="$1")
            args[0]=Arg()
              value=Ident(name="$sw")
            args[1]=Arg(name="width")
              value=Ident(name="$2")
            args[2]=Arg(name="base")
              value=IntLit(value=3)
          exprs[4]=Call()
            callee=FieldAccess(name="write")
              subject=Ident(name="$sw")
            args[0]=Arg()
              value=StrLit(value="!")
      captures[0]=Capture(name="$0")
        interpolation=FieldAccess(name="name")
          subject=Ident(name="user")
      captures[1]=Capture(name="$1")
        interpolation=Ident(name="age")
      captures[2]=Capture(name="$2")
        interpolation=Ident(name="w")
```

**A bytes f-string is an `FBStr` around the same closure**

```metall
fb"\xff{n}"
```

```hir
Construct()
  type=NamedType(name="FBStr")
  args[0]=Arg()
    value=Closure(fString=true)
      fun=Fun(name="__fun_lit_0")
        params[0]=Param(name="$sw",noescape=true)
          type=RefType(mut=true)
            elem=NamedType(name="StrWriter")
        return=NamedType(name="void")
        body=Block()
          exprs[0]=Call()
            callee=FieldAccess(name="write")
              subject=Ident(name="$sw")
            args[0]=Arg()
              value=StrLit(value="\xff")
          exprs[1]=Call()
            callee=FieldAccess(name="write")
              subject=Ident(name="$sw")
            args[0]=Arg()
              value=Ident(name="$0")
      captures[0]=Capture(name="$0")
        interpolation=Ident(name="n")
```

## Local declarations

**A named fun or struct inside a body is a declaration, not a value**

`struct Point` and `fun double` are written in the body of `main` and stay
declarations there. A `fun` with a name is not a fun literal, so `double`
captures nothing and binds no variable, and both names are in scope for the
call below them.

```metall module
fun main() void {
    struct Point {
        x Int
    }
    fun double(a Int) Int {
        a + a
    }
    double(Point(1).x)
}
```

```hir
Module(fileName="test.met",name="test",main=true)
  decls[0]=Fun(name="main")
    return=NamedType(name="void")
    body=Block()
      exprs[0]=DeclStmt()
        decl=Struct(name="Point")
          fields[0]=Field(name="x")
            type=NamedType(name="Int")
      exprs[1]=DeclStmt()
        decl=Fun(name="double")
          params[0]=Param(name="a")
            type=NamedType(name="Int")
          return=NamedType(name="Int")
          body=Block()
            exprs[0]=Binary(op="+")
              lhs=Ident(name="a")
              rhs=Ident(name="a")
      exprs[2]=Call()
        callee=Ident(name="double")
        args[0]=Arg()
          value=FieldAccess(name="x")
            subject=Construct()
              type=NamedType(name="Point")
              args[0]=Arg()
                value=IntLit(value=1)
```

```desugared
fun main() void {
    struct Point {
        x Int
    }
    fun double(a Int) Int {
        a + a
    }
    double(Point(1).x)
}
```

**A block that declares a fun and yields it stays a block**

A two-statement block holding a fun declaration and its name is not a fun
literal in disguise: it lowers as written, the declaration inside a block and
the name a reference to it.

```metall
let g = {
    fun f(n Int) Int {
        if n <= 1 { 1 } else { n * f(n - 1) }
    }
    f
}
```

```hir
Let(name="g")
  value=Block()
    exprs[0]=DeclStmt()
      decl=Fun(name="f")
        params[0]=Param(name="n")
          type=NamedType(name="Int")
        return=NamedType(name="Int")
        body=Block()
          exprs[0]=If()
            cond=Binary(op="<=")
              lhs=Ident(name="n")
              rhs=IntLit(value=1)
            then=Block()
              exprs[0]=IntLit(value=1)
            else=Block()
              exprs[0]=Binary(op="*")
                lhs=Ident(name="n")
                rhs=Call()
                  callee=Ident(name="f")
                  args[0]=Arg()
                    value=Binary(op="-")
                      lhs=Ident(name="n")
                      rhs=IntLit(value=1)
    exprs[1]=Ident(name="f")
```

```desugared
let g = {
    fun f(n Int) Int {
        if n <= 1 {
            1
        } else {
            n * f(n - 1)
        }
    }
    f
}
```

**An array sliced into a `mut` binding is marked mutable**

`xs` holds the array itself, so writing `xs[0]` writes the array. `ys` and
`zs` do not: `ys` is handed a copy of the array, and the slice `zs` holds is
taken after the array already landed somewhere else. A written slice type
says which it is: `ws` can be pointed at another slice but never written
through, so its array is untouched, while `vs` is written through like `xs`.

```metall module
fun main() void {
    mut xs = [1, 2, 3][..]
    mut ys = [4, 5, 6]
    let zs = [7, 8, 9][..]
    mut ws []Int = [7, 7, 7][..]
    mut vs []mut Int = [8, 8, 8][..]
    xs[0] = 0
}
```

```hir
Module(fileName="test.met",name="test",main=true)
  decls[0]=Fun(name="main")
    return=NamedType(name="void")
    body=Block()
      exprs[0]=Let(name="xs",mut=true)
        value=SubSlice()
          subject=ArrayLit(mut=true)
            elems[0]=IntLit(value=1)
            elems[1]=IntLit(value=2)
            elems[2]=IntLit(value=3)
          range=RangeLit()
      exprs[1]=Let(name="ys",mut=true)
        value=ArrayLit()
          elems[0]=IntLit(value=4)
          elems[1]=IntLit(value=5)
          elems[2]=IntLit(value=6)
      exprs[2]=Let(name="zs")
        value=SubSlice()
          subject=ArrayLit()
            elems[0]=IntLit(value=7)
            elems[1]=IntLit(value=8)
            elems[2]=IntLit(value=9)
          range=RangeLit()
      exprs[3]=Let(name="ws",mut=true)
        type=SliceType()
          elem=NamedType(name="Int")
        value=SubSlice()
          subject=ArrayLit()
            elems[0]=IntLit(value=7)
            elems[1]=IntLit(value=7)
            elems[2]=IntLit(value=7)
          range=RangeLit()
      exprs[4]=Let(name="vs",mut=true)
        type=SliceType(mut=true)
          elem=NamedType(name="Int")
        value=SubSlice()
          subject=ArrayLit(mut=true)
            elems[0]=IntLit(value=8)
            elems[1]=IntLit(value=8)
            elems[2]=IntLit(value=8)
          range=RangeLit()
      exprs[5]=Assign()
        place=Index()
          subject=Ident(name="xs")
          index=IntLit(value=0)
        value=IntLit(value=0)
```

## Value positions

**An if in value position keeps its block form**

```metall
let x = if c {
    1
} else {
    2
}
```

```desugared
let x = if c {
    1
} else {
    2
}
```

**An unsafe call or array inside a larger expression keeps its parentheses**

`unsafe` applies to everything to its right. Without them,
`(unsafe raw()).twice()` would be `unsafe raw().twice()`, an unsafe call of
`twice`.

```metall module
fun main() void {
    let a = (unsafe raw()).twice()
    let b = (unsafe raw()).n + 1
    mut buf = (unsafe [4 uninit U64])[..]
}
```

```desugared
fun main() void {
    let a = (unsafe raw()).twice()
    let b = (unsafe raw()).n + 1
    mut buf = (unsafe [4 uninit U64])[..]
}
```

## Match

**Or-patterns, bindings, and guards round-trip**

```metall module
fun classify(x Shape) Int {
    match x {
        case Circle or Dot c: 1
        case Rect r if r.wide(): 2
        else: 0
    }
}
```

```desugared
fun classify(x Shape) Int {
    match x {
        case Circle or Dot c:
            1
        case Rect r if r.wide():
            2
        else:
            0
    }
}
```

**A `when` with a subject survives as written**

A `when` without one is an `if` chain by now. With a subject it is carried
through whole: which arm takes a value, and whether the arms cover them all,
is settled once the subject's type is known.

```metall module
fun classify(c U8) Int {
    when c {
        case 'a'..='z' or '_': 1
        case '0'..'9' if c > 0: 2
        case 1 << 4 or limit - 1: 3
        else: 0
    }
}
```

```desugared
fun classify(c U8) Int {
    when c {
        case 'a'..='z' or '_':
            1
        case '0'..'9' if c > 0:
            2
        case 1 << 4 or limit - 1:
            3
        else:
            0
    }
}
```

## Try

**`try` survives as written**

Like a for-in loop, a `try` cannot expand here: which variant is its success
case depends on the type of `open`'s result, which is resolved later. It is
carried through whole, the `else` arm with its binding included.

```metall module
fun read(p Path) !Str {
    let content = try open(p) else e {
        return e
    }
    content.to_str()
}
```

```desugared
fun read(p Path) !Str {
    let content = try open(p) else e {
        return e
    }
    content.to_str()
}
```

**A `try` without else holds just its subject**

`forwards` has no `else`, so an error out of `open` leaves through the `try`
and is only passed along; nothing of that failure path exists yet, because it
expands only once types are known. `fresh` raises its error through a plain
`return` of a local, however that local is spelled.

```metall module
fun forwards(p Path) !Str {
    try open(p)
}

fun fresh(e Err) !Str {
    let __try_e = e
    return __try_e
}
```

```hir
Module(fileName="test.met",name="test",main=true)
  decls[0]=Fun(name="forwards")
    params[0]=Param(name="p")
      type=NamedType(name="Path")
    return=NamedType(name="Result")
      typeArgs[0]=NamedType(name="Str")
    body=Block()
      exprs[0]=Try()
        subject=Call()
          callee=Ident(name="open")
          args[0]=Arg()
            value=Ident(name="p")
  decls[1]=Fun(name="fresh")
    params[0]=Param(name="e")
      type=NamedType(name="Err")
    return=NamedType(name="Result")
      typeArgs[0]=NamedType(name="Str")
    body=Block()
      exprs[0]=Let(name="__try_e")
        value=Ident(name="e")
      exprs[1]=Return()
        value=Ident(name="__try_e")
```

**A try inside a larger expression keeps its parentheses**

A `try` takes everything to its right as its subject. Without them,
`(try parse()).small()` would be `try parse().small()`, and the `else` after
`(try parse())` would belong to the inner `try`.

```metall module
fun first() !Int {
    try (try parse()).small() else {
        return Bad.bad
    }
}

fun second() !Int {
    try (try parse()) else {
        return Bad.bad
    }
}

fun third() !Int {
    (try parse()) + 1
}
```

```desugared
fun first() !Int {
    try (try parse()).small() else {
        return Bad.bad
    }
}

fun second() !Int {
    try (try parse()) else {
        return Bad.bad
    }
}

fun third() !Int {
    (try parse()) + 1
}
```
