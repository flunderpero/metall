# Syntax Tests

## Functions

**A function has parameters, a result type and a body**

```metall
fun add(a Int, b Int = 1) Int {
    a + b
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="add")
    params[0]=Param(name="a")
      type=NamedType(name="Int")
    params[1]=Param(name="b")
      type=NamedType(name="Int")
      default=IntLit(value=1)
    result=NamedType(name="Int")
    body=Block()
      exprs[0]=Binary(op=+)
        lhs=Ident(name="a")
        rhs=Ident(name="b")
```

**The name of a method starts with its type**

```metall
fun Point.reset() void {}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(owner="Point",name="reset")
    result=NamedType(name="void")
    body=Block()
```

**A parameter and a result can be `noescape` and `nostore`**

```metall
fun f(a noescape &Int, b nostore &Int) noescape nostore &Int {}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f",result_noescape=true,result_nostore=true)
    params[0]=Param(name="a",noescape=true)
      type=RefType()
        elem=NamedType(name="Int")
    params[1]=Param(name="b",nostore=true)
      type=RefType()
        elem=NamedType(name="Int")
    result=RefType()
      elem=NamedType(name="Int")
    body=Block()
```

**The modifiers of a function are `pub`, `unsync` and `unsafe`, in this order**

```metall
pub unsync unsafe fun f() void {}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f",pub=true,unsafe=true,unsync=true)
    result=NamedType(name="void")
    body=Block()
```

**An extern function has the name of its C function and no body**

```metall
extern fun abs(n I32) I32
extern("fcntl") fun control(fd I32, ... flags I32) I32
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="abs")
    extern=Extern(symbol="abs")
    params[0]=Param(name="n")
      type=NamedType(name="I32")
    result=NamedType(name="I32")
  decls[1]=FunDecl(name="control")
    extern=Extern(symbol="fcntl",variadic=1)
    params[0]=Param(name="fd")
      type=NamedType(name="I32")
    params[1]=Param(name="flags")
      type=NamedType(name="I32")
    result=NamedType(name="I32")
```

**An empty symbol of an extern function is an error**

```metall
extern("") fun abs(n I32) I32
```

```error
test.met:1:8: the symbol of an `extern` function cannot be empty
    extern("") fun abs(n I32) I32
           ^^
```

**A symbol of an extern function with a NUL character is an error**

```metall
extern("a\0b") fun abs(n I32) I32
```

```error
test.met:1:8: the symbol of an `extern` function cannot contain a NUL character
    extern("a\0b") fun abs(n I32) I32
           ^^^^^^
```

**A bytes literal as the symbol of an extern function is an error**

```metall
extern(b"abs") fun abs(n I32) I32
```

```error
test.met:1:8: the symbol of an `extern` function cannot be a bytes literal
    extern(b"abs") fun abs(n I32) I32
           ^^^^^^
```

**A function without a body is an error**

```metall
fun f() void
```

```error
test.met:1:9: expected `{`, got the end of the file
    fun f() void
            ^^^^
```

**A parameter without a type is an error**

```metall
fun f(a) void {}
```

```error
test.met:1:8: expected a type, got `)`
    fun f(a) void {}
           ^
```

## Structs, unions, enums and shapes

**A struct has fields, and each one can be `pub`**

```metall
struct Point {
    pub x Int
    y Int
}
```

```syntax
File(name="test.met")
  decls[0]=StructDecl(name="Point")
    fields[0]=Field(name="x",pub=true)
      type=NamedType(name="Int")
    fields[1]=Field(name="y")
      type=NamedType(name="Int")
```

**A field can be an allocator**

```metall
struct Buffer { @a Arena }
```

```syntax
File(name="test.met")
  decls[0]=StructDecl(name="Buffer")
    fields[0]=Field(name="@a")
      type=NamedType(name="Arena")
```

**The modifiers of a struct are `pub`, `nocopy`, `unsafe` and `sync`, in this order**

```metall
pub nocopy unsafe sync struct Point {}
```

```syntax
File(name="test.met")
  decls[0]=StructDecl(name="Point",pub=true,nocopy=true,unsafe=true,sync=true)
```

**A union lists its variants and takes the modifiers of a struct**

```metall
pub nocopy unsafe unsync union Number =
    | Int
    | Float
```

```syntax
File(name="test.met")
  decls[0]=UnionDecl(name="Number",pub=true,nocopy=true,unsafe=true,unsync=true)
    variants[0]=NamedType(name="Int")
    variants[1]=NamedType(name="Float")
```

**A variant of an enum can have data and a number**

```metall
enum Color(name Str) U8 =
    | red("r") = 1
    | blue("b")
```

```syntax
File(name="test.met")
  decls[0]=EnumDecl(name="Color")
    params[0]=Param(name="name")
      type=NamedType(name="Str")
    backing=NamedType(name="U8")
    variants[0]=Variant(name="red")
      args[0]=Arg()
        value=StrLit(value="r")
      value=IntLit(value=1)
    variants[1]=Variant(name="blue")
      args[0]=Arg()
        value=StrLit(value="b")
```

**An enum without variants is open**

```metall
enum Event U16
```

```syntax
File(name="test.met")
  decls[0]=EnumDecl(name="Event",open=true)
    backing=NamedType(name="U16")
```

**A shape lists functions without a body**

```metall
shape Area {
    pub fun Area.area(a Area) Int
}
```

```syntax
File(name="test.met")
  decls[0]=ShapeDecl(name="Area")
    funs[0]=FunDecl(owner="Area",name="area",pub=true)
      params[0]=Param(name="a")
        type=NamedType(name="Area")
      result=NamedType(name="Int")
```

**Two modifiers in the wrong order are an error**

```metall
unsafe pub struct Point {}
```

```error
test.met:1:8: `pub` cannot stand behind `unsafe`
    unsafe pub struct Point {}
           ^^^
```

**An `unsafe` function in a shape is an error**

```metall
shape Area {
    unsafe fun Area.area(a Area) Int
}
```

```error
test.met:2:5: `unsafe` cannot stand in front of `fun` in a shape
    shape Area {
        unsafe fun Area.area(a Area) Int
        ^^^^^^
    }
```

## Generics

**A type parameter can stand for a value, and can have a shape**

```metall
struct Table<size Int, sync K Hash, V> {}
```

```syntax
File(name="test.met")
  decls[0]=StructDecl(name="Table")
    type_params[0]=TypeParam(name="size",value=true)
      constraint=NamedType(name="Int")
    type_params[1]=TypeParam(name="K",sync=true)
      constraint=NamedType(name="Hash")
    type_params[2]=TypeParam(name="V")
```

**`unsync` in front of a type parameter is an error**

A `<T>` takes every type already.

```metall
fun send<unsync T>(x T) void {}
```

```error
test.met:1:10: expected a type parameter, got `unsync`
    fun send<unsync T>(x T) void {}
             ^^^^^^
```

**`sync` in front of a parameter that stands for a value is an error**

Two threads can always share a number.

```metall
struct Buffer<sync size Int> {}
```

```error
test.met:1:20: expected a type parameter, got an identifier
    struct Buffer<sync size Int> {}
                       ^^^^
```

**A type parameter with a default is an error**

```metall
struct Arr<T = Int> {}
```

```error
test.met:1:14: expected `,` or `>`, got `=`
    struct Arr<T = Int> {}
                 ^
```

**A type takes its arguments directly, and a function behind a `.`**

```metall
let x = List<Int>.map.<Str>()
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Call()
      callee=FieldAccess(name="map")
        subject=Ident(name="List")
          type_args[0]=NamedType(name="Int")
        type_args[0]=NamedType(name="Str")
```

**A `<` behind a lowercase name is a comparison**

```metall
let x = f(a < b, c > d)
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Call()
      callee=Ident(name="f")
      args[0]=Arg()
        value=Binary(op=<)
          lhs=Ident(name="a")
          rhs=Ident(name="b")
      args[1]=Arg()
        value=Binary(op=>)
          lhs=Ident(name="c")
          rhs=Ident(name="d")
```

**`void` as the shape of a type parameter is an error**

```metall
fun f<T void>() void {}
```

```error
test.met:1:9: expected `,` or `>`, got an identifier
    fun f<T void>() void {}
            ^^^^
```

**A `>>` closes two lists of type arguments**

```metall
let x List<List<Int>> = y
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    type=NamedType(name="List")
      args[0]=NamedType(name="List")
        args[0]=NamedType(name="Int")
    value=Ident(name="y")
```

## Constants and modules

**A constant can have a type and belong to one**

```metall
pub let Celsius.zero Float = 273.15
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(owner="Celsius",name="zero",pub=true)
    type=NamedType(name="Float")
    value=FloatLit(value=273.15)
```

**A `use` names a module or something in it, and can rename it**

```metall
use std.fs
pub use FilePath = std.fs.Path
```

```syntax
File(name="test.met")
  decls[0]=UseDecl(path="std.fs")
  decls[1]=UseDecl(alias="FilePath",path="std.fs.Path",pub=true)
```

**An `export` gives a function a name for other languages**

```metall
export add = math.add
```

```syntax
File(name="test.met")
  decls[0]=ExportDecl(name="add")
    value=FieldAccess(name="add")
      subject=Ident(name="math")
```

## Types

**An argument of a type is a type, a number or the name of a value parameter**

```metall
let x Grid<Int, 4, size> = y
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    type=NamedType(name="Grid")
      args[0]=NamedType(name="Int")
      args[1]=IntLit(value=4)
      args[2]=NamedType(name="size")
    value=Ident(name="y")
```

**A type can come from a module**

```metall
let x io.Writer<Int> = y
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    type=QualifiedType(module="io",name="Writer")
      args[0]=NamedType(name="Int")
    value=Ident(name="y")
```

**A type can belong to another type**

```metall
let x T.Item<Int> = y
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    type=ProjectedType(name="Item")
      base=NamedType(name="T")
      args[0]=NamedType(name="Int")
    value=Ident(name="y")
```

**A type behind the arguments of a type is an error**

```metall
let x T.Item<Int>.Key = y
```

```error
test.met:1:18: expected `=`, got `.`
    let x T.Item<Int>.Key = y
                     ^
```

**A `!` in front of a `?` is a result that holds an optional value**

```metall
let x !?Int = y
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    type=ResultType()
      elem=OptionType()
        elem=NamedType(name="Int")
    value=Ident(name="y")
```

**An array type has a length, and a slice type can be `mut`**

```metall
let x [4][]mut Int = y
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    type=ArrayType()
      len=IntLit(value=4)
      elem=SliceType(mut=true)
        elem=NamedType(name="Int")
    value=Ident(name="y")
```

**A reference type can be `mut`**

```metall
let x &mut &Int = y
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    type=RefType(mut=true)
      elem=RefType()
        elem=NamedType(name="Int")
    value=Ident(name="y")
```

**A function type has the types of its parameters without their names**

```metall
let x sync fun(noescape &Int) nostore &Int = y
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    type=FunType(sync=true,result_nostore=true)
      params[0]=FunTypeParam(noescape=true)
        type=RefType()
          elem=NamedType(name="Int")
      result=RefType()
        elem=NamedType(name="Int")
    value=Ident(name="y")
```

## Literals

**An integer is kept as its value, and a float as its text**

```metall
let a = -0xFF
let b = -1_0.5
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="a")
    value=IntLit(value=-255)
  decls[1]=LetDecl(name="b")
    value=FloatLit(value=-1_0.5)
```

**A space behind the minus of a float is not part of its text**

```metall
let x = - 1.5
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=FloatLit(value=-1.5)
```

**An integer that no type can hold is only marked as too large**

```metall
let x = 340282366920938463463374607431768211456
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=IntLit(too_large=true)
```

**A Bool and a rune are literals**

```metall
let a = true
let b = '\n'
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="a")
    value=BoolLit(value=true)
  decls[1]=LetDecl(name="b")
    value=RuneLit(value='\n')
```

**An escape in a string is the character that it names**

```metall
let x = "\x41\n\u{e9}"
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=StrLit(value="A\né")
```

**An `\x` escape in a byte string is one byte**

```metall
let x = b"\xe9"
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=StrLit(value="\xE9",bytes=true)
```

**A backslash in front of the last line of a multi-line string is an error**

```metall
let x = m"
    a\
    "
```

```error
test.met:1:9: unexpected end of escape sequence
    let x = m"
            ^
        a\
        "
        ^
```

**A rune with two characters is an error**

```metall
let x = 'ab'
```

```error
test.met:1:9: a rune literal cannot hold more than one rune
    let x = 'ab'
            ^^^^
```

## Format strings

**An interpolation can have arguments behind a `:`**

```metall
let x = f"{a:width=4}"
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=FStrLit()
      parts[0]=Interpolation()
        value=Ident(name="a")
        args[0]=Arg(name="width")
          value=IntLit(value=4)
```

**A byte format string has texts and interpolations**

```metall
let x = fb"a = {a}"
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=FStrLit(bytes=true)
      parts[0]=FStrText(value="a = ")
      parts[1]=Interpolation()
        value=Ident(name="a")
```

**A multi-line format string loses only the indentation at the start of a line**

```metall
let x = fm"
    a {b}    c
      d
    "
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=FStrLit()
      parts[0]=FStrText(value="a ")
      parts[1]=Interpolation()
        value=Ident(name="b")
      parts[2]=FStrText(value="    c\n  d")
```

**An interpolation to the left of the closing quote is an error**

```metall
let x = fm"
  {a}
    "
```

```error
test.met:1:9: multi-line string: only spaces may appear to the left of the closing quote
    let x = fm"
            ^^^
      {a}
```

## Arrays, slices and ranges

**Brackets hold the elements of an array**

```metall
let x = [1, 2]
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=ArrayLit()
      elems[0]=IntLit(value=1)
      elems[1]=IntLit(value=2)
```

**Empty brackets are an empty slice**

```metall
let x []Int = []
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    type=SliceType()
      elem=NamedType(name="Int")
    value=EmptySlice()
```

**An array can be filled with one value**

```metall
let x = [4 of 0]
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=ArrayFill()
      len=IntLit(value=4)
      value=IntLit(value=0)
```

**An array can be left uninitialized**

```metall
let x = unsafe [size uninit Int]
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=ArrayUninit(unsafe=true)
      len=NamedType(name="size")
      elem=NamedType(name="Int")
```

**An index reads one element**

```metall
let x = a[1]
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Index()
      subject=Ident(name="a")
      index=IntLit(value=1)
```

**A range as an index reads a part, and can leave out its bounds**

```metall
let x = a[1..]
let y = a[..=2]
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=SubSlice()
      subject=Ident(name="a")
      range=RangeLit()
        lo=IntLit(value=1)
  decls[1]=LetDecl(name="y")
    value=SubSlice()
      subject=Ident(name="a")
      range=RangeLit(inclusive=true)
        hi=IntLit(value=2)
```

**The bounds of a range bind before the `..`**

```metall
let x = 1..a + 1
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=RangeLit()
      lo=IntLit(value=1)
      hi=Binary(op=+)
        lhs=Ident(name="a")
        rhs=IntLit(value=1)
```

## Operators

**A `*` binds before a `+`**

```metall
let x = 1 + 2 * 3
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Binary(op=+)
      lhs=IntLit(value=1)
      rhs=Binary(op=*)
        lhs=IntLit(value=2)
        rhs=IntLit(value=3)
```

**Parentheses bind first and are not part of the tree**

```metall
let x = (1 + 2) * 3
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Binary(op=*)
      lhs=Binary(op=+)
        lhs=IntLit(value=1)
        rhs=IntLit(value=2)
      rhs=IntLit(value=3)
```

**Two operators of the same rank bind from left to right**

```metall
let x = 1 - 2 - 3
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Binary(op=-)
      lhs=Binary(op=-)
        lhs=IntLit(value=1)
        rhs=IntLit(value=2)
      rhs=IntLit(value=3)
```

**A `+` binds before a `>>`, a `>>` before a `&`, and a `&` before a `>=`**

```metall
let x = a >= b & c >> 1 + d
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Binary(op=>=)
      lhs=Ident(name="a")
      rhs=Binary(op=&)
        lhs=Ident(name="b")
        rhs=Binary(op=>>)
          lhs=Ident(name="c")
          rhs=Binary(op=+)
            lhs=IntLit(value=1)
            rhs=Ident(name="d")
```

**A `&` binds before a `^`, and a `^` before a `|`**

```metall
let x = a | b ^ c & ~d
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Binary(op=|)
      lhs=Ident(name="a")
      rhs=Binary(op=^)
        lhs=Ident(name="b")
        rhs=Binary(op=&)
          lhs=Ident(name="c")
          rhs=Unary(op=~)
            operand=Ident(name="d")
```

**A `not` binds before an `and`, and an `and` before an `or`**

```metall
let x = a or b and not c
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Binary(op=or)
      lhs=Ident(name="a")
      rhs=Binary(op=and)
        lhs=Ident(name="b")
        rhs=Unary(op=not)
          operand=Ident(name="c")
```

**A method call binds before every operator in front of it**

```metall
let x = &-5.abs()
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Ref()
      place=Unary(op=-)
        operand=Call()
          callee=FieldAccess(name="abs")
            subject=IntLit(value=5)
```

**A minus in front of a number is its sign, and in front of parentheses it is an operator**

```metall
let a = -5
let b = -(5)
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="a")
    value=IntLit(value=-5)
  decls[1]=LetDecl(name="b")
    value=Unary(op=-)
      operand=IntLit(value=5)
```

**A `&` takes a reference to the whole place behind it**

```metall
let x = &mut a.b
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Ref(mut=true)
      place=FieldAccess(name="b")
        subject=Ident(name="a")
```

**A `.*` reads what a reference points to**

```metall
let x = a.*.b
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=FieldAccess(name="b")
      subject=Deref()
        subject=Ident(name="a")
```

**Two `>` with a space between them are an error**

```metall
let x = a > > b
```

```error
test.met:1:13: expected an expression, got `>`
    let x = a > > b
                ^
```

## Calls

**A capitalized name in front of parentheses constructs a type**

```metall
let x = Point(1)
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Construct()
      type=Ident(name="Point")
      args[0]=Arg()
        value=IntLit(value=1)
```

**A capitalized name of a module in front of parentheses constructs a type**

```metall
let x = geometry.Point(1)
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Construct()
      type=FieldAccess(name="Point")
        subject=Ident(name="geometry")
      args[0]=Arg()
        value=IntLit(value=1)
```

**An argument can have a name**

```metall
let x = f(1, width = 2)
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Call()
      callee=Ident(name="f")
      args[0]=Arg()
        value=IntLit(value=1)
      args[1]=Arg(name="width")
        value=IntLit(value=2)
```

**A call can be `unsafe`**

```metall
let x = unsafe a.read()
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Call(unsafe=true)
      callee=FieldAccess(name="read")
        subject=Ident(name="a")
```

**An `unsafe` in front of anything but a call is an error**

```metall
let x = unsafe a
```

```error
test.met:1:9: `unsafe` cannot stand in front of an expression that is not a function call
    let x = unsafe a
            ^^^^^^
```

## Function literals

**A function literal can capture names and leave out its types**

```metall
let f = unsync fun[a, &b, &mut c](x) {}
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="f")
    value=FunLit(unsync=true)
      captures[0]=Capture(name="a")
      captures[1]=Capture(name="b",mode=&)
      captures[2]=Capture(name="c",mode=&mut)
      params[0]=Param(name="x")
        type=InferredType()
      result=InferredType()
      body=Block()
```

**A function literal can write out its types**

```metall
let f = fun(x noescape &Int) nostore &Int {}
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="f")
    value=FunLit(result_nostore=true)
      params[0]=Param(name="x",noescape=true)
        type=RefType()
          elem=NamedType(name="Int")
      result=RefType()
        elem=NamedType(name="Int")
      body=Block()
```

**An `unsafe` function literal is an error**

```metall
let f = unsafe fun() {}
```

```error
test.met:1:9: `unsafe` cannot stand in front of `fun` in a function literal
    let f = unsafe fun() {}
            ^^^^^^
```

## Statements

**A `let` or a `mut` in a function can have a type**

```metall
fun f() void {
    let a = 1
    mut b Int = 2
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=Let(name="a")
        value=IntLit(value=1)
      exprs[1]=Let(name="b",mut=true)
        type=NamedType(name="Int")
        value=IntLit(value=2)
```

**A `pub` in front of a `let` in a function is an error**

```metall
fun f() void {
    pub let a = 1
}
```

```error
test.met:2:5: `pub` cannot stand in front of `let` in a block
    fun f() void {
        pub let a = 1
        ^^^
    }
```

**A `pub` in front of a `mut` in a function is an error**

```metall
fun f() void {
    pub mut a = 1
}
```

```error
test.met:2:5: `pub` cannot stand in front of `mut` in a block
    fun f() void {
        pub mut a = 1
        ^^^
    }
```

**The name of an allocator starts with `@`**

```metall
fun f(s Sink) void {
    let @a = s.@a
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    params[0]=Param(name="s")
      type=NamedType(name="Sink")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=AllocatorLet(name="@a")
        value=FieldAccess(name="@a")
          subject=Ident(name="s")
```

**An assignment can have an operator**

```metall
fun f() void {
    a = 1
    a.b >>= 1
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=Assign()
        place=Ident(name="a")
        value=IntLit(value=1)
      exprs[1]=Assign(op=>>)
        place=FieldAccess(name="b")
          subject=Ident(name="a")
        value=IntLit(value=1)
```

**An assignment to `_` drops the value**

```metall
fun f() void {
    _ = a
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=Discard()
        value=Ident(name="a")
```

**A `return` has a value**

```metall
fun f() Int {
    return 1
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="Int")
    body=Block()
      exprs[0]=Return()
        value=IntLit(value=1)
```

**A `defer` holds a block**

```metall
fun f() void {
    defer {
        a
    }
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=Defer()
        body=Block()
          exprs[0]=Ident(name="a")
```

**A block can declare functions, types and constants of a type**

```metall
fun f() void {
    fun g() void {}
    struct Point {}
    let Point.zero = 0
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=LocalDecl()
        decl=FunDecl(name="g")
          result=NamedType(name="void")
          body=Block()
      exprs[1]=LocalDecl()
        decl=StructDecl(name="Point")
      exprs[2]=LocalDecl()
        decl=LetDecl(owner="Point",name="zero")
          value=IntLit(value=0)
```

**A declaration as a value is an error**

```metall
fun f() void {
    let p = struct Point {}
}
```

```error
test.met:2:13: a declaration cannot be a value
    fun f() void {
        let p = struct Point {}
                ^^^^^^
    }
```

**A `let` as a value is an error**

```metall
fun f() void {
    g(let a = 1)
}
```

```error
test.met:2:7: `let` cannot be a value
    fun f() void {
        g(let a = 1)
          ^^^
    }
```

**A `for` as a value is an error**

```metall
fun f() void {
    let x = for a {}
}
```

```error
test.met:2:13: `for` cannot be a value
    fun f() void {
        let x = for a {}
                ^^^
    }
```

**An `if` without `else` as a value is an error**

```metall
fun f() void {
    let x = if a {}
}
```

```error
test.met:2:13: `if` without `else` cannot be a value
    fun f() void {
        let x = if a {}
                ^^
    }
```

**An `if` without `else` as an argument is an error**

```metall
fun f() void {
    g(if a {})
}
```

```error
test.met:2:7: `if` without `else` cannot be a value
    fun f() void {
        g(if a {})
          ^^
    }
```

**A `when` without `else` as a value is an error**

```metall
fun f() void {
    let x = when {
        case a: 1
    }
}
```

```error
test.met:2:13: `when` without `else` cannot be a value
    fun f() void {
        let x = when {
                ^^^^
            case a: 1
```

**A call behind an `if` that starts a statement is an error**

```metall
fun f() void {
    if a { b } else { c }.d()
}
```

```error
test.met:2:26: expected an expression, got `.`
    fun f() void {
        if a { b } else { c }.d()
                             ^
    }
```

**A `_` as a value is an error**

```metall
fun f() void {
    let x = _
}
```

```error
test.met:2:13: `_` cannot be a value
    fun f() void {
        let x = _
                ^
    }
```

**A `defer` in the body of a case is an error**

```metall
fun f() void {
    when {
        case a: defer {}
    }
}
```

```error
test.met:3:17: `defer` cannot stand in the body of a case
        when {
            case a: defer {}
                    ^^^^^
        }
```

## Control flow

**An `if` can have an `else`**

```metall
let x = if a { 1 } else { 2 }
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=If()
      cond=Ident(name="a")
      then=Block()
        exprs[0]=IntLit(value=1)
      else=Block()
        exprs[0]=IntLit(value=2)
```

**A `when` without a subject has a condition in each case**

```metall
let x = when {
    case a: 1
    else: 2
}
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=When()
      cases[0]=WhenCase()
        cond=Ident(name="a")
        body=Block()
          exprs[0]=IntLit(value=1)
      else=Block()
        exprs[0]=IntLit(value=2)
```

**A `when` with a subject has values, ranges and a guard in its cases**

```metall
let x = when a {
    case 1 or 3..=5 if b: 1
    else: 2
}
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=ValueWhen()
      subject=Ident(name="a")
      cases[0]=ValueCase()
        patterns[0]=ValuePattern()
          lo=IntLit(value=1)
        patterns[1]=ValuePattern(inclusive=true)
          lo=IntLit(value=3)
          hi=IntLit(value=5)
        guard=Ident(name="b")
        body=Block()
          exprs[0]=IntLit(value=1)
      else=Block()
        exprs[0]=IntLit(value=2)
```

**A `match` has types or variants in its cases**

```metall
let x = match a {
    case Str or Color.red: 1
    else: 2
}
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Match()
      subject=Ident(name="a")
      cases[0]=MatchCase()
        patterns[0]=MatchPattern()
          type=NamedType(name="Str")
        patterns[1]=MatchPattern(variant="red")
          type=NamedType(name="Color")
        body=Block()
          exprs[0]=IntLit(value=1)
      else=MatchElse()
        body=Block()
          exprs[0]=IntLit(value=2)
```

**A case of a `match` can bind the value and have a guard**

```metall
let x = match a {
    case Int &mut n if b: 1
}
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Match()
      subject=Ident(name="a")
      cases[0]=MatchCase()
        patterns[0]=MatchPattern()
          type=NamedType(name="Int")
        binding=Binding(name="n",mode=&mut)
        guard=Ident(name="b")
        body=Block()
          exprs[0]=IntLit(value=1)
```

**An `else` with a colon belongs to the `match` around an `if`**

```metall
let x = match a {
    case Int: if b { 1 }
    else: 2
}
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Match()
      subject=Ident(name="a")
      cases[0]=MatchCase()
        patterns[0]=MatchPattern()
          type=NamedType(name="Int")
        body=Block()
          exprs[0]=If()
            cond=Ident(name="b")
            then=Block()
              exprs[0]=IntLit(value=1)
      else=MatchElse()
        body=Block()
          exprs[0]=IntLit(value=2)
```

**An `else` with a name and a colon belongs to the `match` around a `try`**

```metall
let x = match a {
    case Int: try b
    else e: 2
}
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Match()
      subject=Ident(name="a")
      cases[0]=MatchCase()
        patterns[0]=MatchPattern()
          type=NamedType(name="Int")
        body=Block()
          exprs[0]=Try()
            value=Ident(name="b")
      else=MatchElse()
        binding=Binding(name="e")
        body=Block()
          exprs[0]=IntLit(value=2)
```

**A `try` can name the type that it wants and bind the rest**

```metall
let x = try a is Mouse else e { 1 }
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Try()
      value=Ident(name="a")
      pattern=NamedType(name="Mouse")
      else=TryElse()
        binding=Binding(name="e")
        body=Block()
          exprs[0]=IntLit(value=1)
```

**The `else` behind two `try` belongs to the first one**

```metall
let x = try try a else { 1 }
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Try()
      value=Try()
        value=Ident(name="a")
      else=TryElse()
        body=Block()
          exprs[0]=IntLit(value=1)
```

**A `for` can have a condition**

```metall
fun f() void {
    for a {
        break
    }
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=For()
        cond=Ident(name="a")
        body=Block()
          exprs[0]=Break()
```

**A `for` without a condition runs until a `break`**

```metall
fun f() void {
    for {
        continue
        break
    }
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=For()
        body=Block()
          exprs[0]=Continue()
          exprs[1]=Break()
```

**A `for` can take the elements by reference and count them**

```metall
fun f() void {
    for &mut x, i in xs {}
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=ForIn()
        elem=Binding(name="x",mode=&mut)
        index=Binding(name="i")
        iterable=Ident(name="xs")
        body=Block()
```

## Line breaks

**A line that starts with `-` is a new statement**

```metall
fun f() void {
    a
    -b
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=Ident(name="a")
      exprs[1]=Unary(op=-)
        operand=Ident(name="b")
```

**A line that starts with `[` is a new statement**

```metall
fun f() void {
    a
    [1]
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=Ident(name="a")
      exprs[1]=ArrayLit()
        elems[0]=IntLit(value=1)
```

**A line that starts with `..` in the head of a `for` is an error**

```metall
fun f() void {
    for i in 0
        ..3 {}
}
```

```error
test.met:3:9: expected `{`, got `..`
        for i in 0
            ..3 {}
            ^^
    }
```

**A line that starts with `.` continues the line above**

```metall
fun f() void {
    a
        .b()
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=Call()
        callee=FieldAccess(name="b")
          subject=Ident(name="a")
```

**A line break between parentheses does not end the expression**

```metall
let x = (a
    - b)
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Binary(op=-)
      lhs=Ident(name="a")
      rhs=Ident(name="b")
```

**A line break in an interpolation does not end the expression**

```metall
let x = f"{a
    + 1}"
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=FStrLit()
      parts[0]=Interpolation()
        value=Binary(op=+)
          lhs=Ident(name="a")
          rhs=IntLit(value=1)
```

**A line break in a block between parentheses ends the statement**

```metall
let x = f({
    a
    -b
})
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Call()
      callee=Ident(name="f")
      args[0]=Arg()
        value=Block()
          exprs[0]=Ident(name="a")
          exprs[1]=Unary(op=-)
            operand=Ident(name="b")
```

**A line break in the body of a case between parentheses ends the statement**

```metall
let x = f(when {
    case a:
        b
        -c
    else: d
})
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="x")
    value=Call()
      callee=Ident(name="f")
      args[0]=Arg()
        value=When()
          cases[0]=WhenCase()
            cond=Ident(name="a")
            body=Block()
              exprs[0]=Ident(name="b")
              exprs[1]=Unary(op=-)
                operand=Ident(name="c")
          else=Block()
            exprs[0]=Ident(name="d")
```

## Conditional compilation

Every program of this section is compiled for Linux.

**Only the declarations in a true `#if` stay**

```metall
#if os.linux
use std.fs
#end
#if os.darwin
use std.io
#end
```

```syntax
File(name="test.met")
  decls[0]=UseDecl(path="std.fs")
```

**A true `#if` in a false one is left out**

```metall
#if os.darwin
#if os.linux
let a = 1
#end
#end
```

```syntax
File(name="test.met")
```

**The statements of a true `#if` stand in the body, and the ones of a false one are gone**

```metall
fun f() void {
    #if os.linux
    let a = 1
    #if os.darwin
    let b = 2
    #end
    #end
    let c = 3
}
```

```syntax
File(name="test.met")
  decls[0]=FunDecl(name="f")
    result=NamedType(name="void")
    body=Block()
      exprs[0]=Let(name="a")
        value=IntLit(value=1)
      exprs[1]=Let(name="c")
        value=IntLit(value=3)
```

**A condition can use `and`, `or` and `not`**

```metall
#if os.linux and os.darwin
let a = 1
#end
#if os.linux or os.darwin
let b = 2
#end
#if not os.darwin
let c = 3
#end
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="b")
    value=IntLit(value=2)
  decls[1]=LetDecl(name="c")
    value=IntLit(value=3)
```

**In a condition a `not` binds before an `and`, and an `and` before an `or`**

```metall
#if not os.linux and os.darwin
let a = 1
#end
#if os.linux or os.linux and os.darwin
let b = 2
#end
```

```syntax
File(name="test.met")
  decls[0]=LetDecl(name="b")
    value=IntLit(value=2)
```

**A `not` in front of parentheses negates the whole condition in them**

```metall
#if not (os.darwin or os.linux)
let a = 1
#end
```

```syntax
File(name="test.met")
```

**An unknown group in a condition is an error**

```metall
#if system.linux
#end
```

```error
test.met:1:5: unknown compile-time category: "system" (available: arch, endian, flags, os, tag)
    #if system.linux
        ^^^^^^^^^^^^
    #end
```

**An unknown name in a condition is an error, also in a false `#if`**

```metall
#if os.darwin
#if os.linus
#end
#end
```

```error
test.met:2:8: unknown key "linus" in category "os" (available: darwin, linux, wasm, windows)
    #if os.darwin
    #if os.linus
           ^^^^^
    #end
```

**An unknown name in a condition in a function is an error, also in a false `#if`**

```metall
fun f() void {
    #if os.darwin
    #if os.linus
    #end
    #end
}
```

```error
test.met:3:12: unknown key "linus" in category "os" (available: darwin, linux, wasm, windows)
        #if os.darwin
        #if os.linus
               ^^^^^
        #end
```

**A syntax error in a false `#if` is an error**

```metall
#if os.darwin
let = 5
#end
```

```error
test.met:2:5: expected an identifier, got `=`
    #if os.darwin
    let = 5
        ^
    #end
```

**An `#end` without an `#if` is an error**

```metall
#end
```

```error
test.met:1:1: expected a declaration, got `#end`
    #end
    ^^^^
```

**A condition that is no flag is an error**

```metall
#if 1
#end
```

```error
test.met:1:5: expected a condition like `os.linux`, got a number
    #if 1
        ^
    #end
```
