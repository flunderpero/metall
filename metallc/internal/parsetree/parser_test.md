# Metall Parser Tests

## Examples

**A basic example of full module parsing**

```metall module
fun foo() Str { "hello" 123 } 
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Fun(name="foo")
    returnType=SimpleType(name="Str")
    block=Block()
      exprs[0]=String(value="hello")
      exprs[1]=Int(value=123)
```

## Bindings And Assign

```metall
x = 123
```

```ast
Assign()
  lhs=Ident(name="x")
  rhs=Int(value=123)
```

**A discard is its own statement, not an assignment**

`_` names nothing: `_ = expr` evaluates the value and stores it nowhere, so
there is no place on the left to parse.

```metall
_ = f()
```

```ast
Discard()
  value=Call()
    callee=Ident(name="f")
```

**Compound assign**

```metall
x += 5
```

```ast
Assign(op=+)
  lhs=Ident(name="x")
  rhs=Int(value=5)
```

**Compound assign wrapping**

```metall
x +%= 5
```

```ast
Assign(op=+%)
  lhs=Ident(name="x")
  rhs=Int(value=5)
```

**Let binding**

```metall
let x = 123
```

```ast
Var(name="x")
  expr=Int(value=123)
```

**Mut binding**

```metall
mut x = 123
```

```ast
Var(name="x",mut=true)
  expr=Int(value=123)
```

**Let binding with type annotation**

```metall
let x Str = "hello"
```

```ast
Var(name="x")
  type=SimpleType(name="Str")
  expr=String(value="hello")
```

**Namespaced let binding**

```metall
let Foo.max = 123
```

```ast
Var(owner="Foo",name="max")
  expr=Int(value=123)
```

**Namespaced let binding with keyword member name**

```metall
let Foo.match = 123
```

```ast
Var(owner="Foo",name="match")
  expr=Int(value=123)
```

**Let binding with invalid type annotation**

```metall
let x 123 = "hello"
```

```error
test.met:1:7: unexpected token: expected <type identifier> or &, got <number>
    let x 123 = "hello"
          ^^^
```

```error:self-host
test.met:1:7: expected a type, got a number
    let x 123 = "hello"
          ^^^
```

**Assignment is a statement, not an expression**

```metall
let c = (a = b)
```

```error
test.met:1:12: unexpected token: expected ), got =
    let c = (a = b)
               ^
```

```error:self-host
test.met:1:12: expected `)`, got `=`
    let c = (a = b)
               ^
```

**Assignment does not chain**

```metall
{ a = b = c }
```

```error
test.met:1:9: unexpected token: expected start of an expression, got =
    { a = b = c }
            ^
```

```error:self-host
test.met:1:9: expected an expression, got `=`
    { a = b = c }
            ^
```

**An if condition cannot contain an assignment**

```metall
if a = 2 { }
```

```error
test.met:1:6: unexpected token: expected {, got =
    if a = 2 { }
         ^
```

```error:self-host
test.met:1:6: expected `{`, got `=`
    if a = 2 { }
         ^
```

**An array literal element cannot be an assignment**

```metall
[a = b]
```

```error
test.met:1:4: unexpected token: expected one of ']', ',', got =
    [a = b]
       ^
```

```error:self-host
test.met:1:4: expected `,` or `]`, got `=`
    [a = b]
       ^
```

## Blocks

```metall
{ 0 "hello" }
```

```ast
Block()
  exprs[0]=Int(value=0)
  exprs[1]=String(value="hello")
```

**Empty block**

```metall
{ }
```

```ast
Block()
```

**Block must be closed even at EOF**

```metall
{
```

```error
test.met:1:1: unexpected end of file
    {
    ^
```

```error:self-host
test.met:1:1: expected `}`, got the end of the file
    {
    ^
```

## Comments

**Line comment**

```metall
-- comment
 123
```

```ast
Int(value=123)
```

**Multi-line comment**

```metall
--- multi
    line
    comment
---
123
```

```ast
Int(value=123)
```

## Functions

**Fun with &mut param**

```metall
fun foo(a Int, b &mut Str) Int { 123 }
```

```ast
Fun(name="foo")
  params[0]=FunParam(name="a")
    type=SimpleType(name="Int")
  params[1]=FunParam(name="b")
    type=RefType(mut=true)
      type=SimpleType(name="Str")
  returnType=SimpleType(name="Int")
  block=Block()
    exprs=Int(value=123)
```

**Fun in block**

```metall
{ fun foo() Str { "hello" 123 } }
```

```ast
Block()
  exprs=Fun(name="foo")
    returnType=SimpleType(name="Str")
    block=Block()
      exprs[0]=String(value="hello")
      exprs[1]=Int(value=123)
```

**Void fun**

```metall
fun foo() void {}
```

```ast
Fun(name="foo")
  returnType=SimpleType(name="void")
  block=Block()
```

**Fun call**

```metall
foo(123, "hello")
```

```ast
Call()
  callee=Ident(name="foo")
  args[0]=Int(value=123)
  args[1]=String(value="hello")
```

**Call no args**

```metall
foo()
```

```ast
Call()
  callee=Ident(name="foo")
```

**Chained call**

```metall
foo()()
```

```ast
Call()
  callee=Call()
    callee=Ident(name="foo")
```

**Named call args**

```metall
foo(1, b = 2, a = 3)
```

```ast
Call(args[1].name="b",args[2].name="a")
  callee=Ident(name="foo")
  args[0]=Int(value=1)
  args[1]=Int(value=2)
  args[2]=Int(value=3)
```

**Named type construction**

```metall
Foo(y = 2, x = 1)
```

```ast
TypeConstruction(args[0].name="y",args[1].name="x")
  target=Ident(name="Foo")
  args[0]=Int(value=2)
  args[1]=Int(value=1)
```

**A positional argument cannot follow a named one**

```metall
foo(a = 1, 2)
```

```error
test.met:1:12: positional argument after named argument
    foo(a = 1, 2)
               ^
```

**Fun type**

```metall
fun foo(bar fun(Str, Int) Bool) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="bar")
    type=FunType()
      paramTypes[0]=SimpleType(name="Str")
      paramTypes[1]=SimpleType(name="Int")
      returnType=SimpleType(name="Bool")
  returnType=SimpleType(name="void")
  block=Block()
```

**Fun type with void return**

```metall
fun foo(bar fun(Int) void) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="bar")
    type=FunType()
      paramTypes=SimpleType(name="Int")
      returnType=SimpleType(name="void")
  returnType=SimpleType(name="void")
  block=Block()
```

**void is written as a plain identifier**

```metall
void
```

```ast
Ident(name="void")
```

**Return**

```metall
fun foo() Int { return 123 }
```

```ast
Fun(name="foo")
  returnType=SimpleType(name="Int")
  block=Block()
    exprs=Return()
      expr=Int(value=123)
```

**Return void**

```metall
fun foo() void { return void }
```

```ast
Fun(name="foo")
  returnType=SimpleType(name="void")
  block=Block()
    exprs=Return()
      expr=Ident(name="void")
```

**Namespaced fun**

```metall
fun Foo.bar(f Foo) Int { 123 }
```

```ast
Fun(owner="Foo",name="bar")
  params=FunParam(name="f")
    type=SimpleType(name="Foo")
  returnType=SimpleType(name="Int")
  block=Block()
    exprs=Int(value=123)
```

**Namespaced fun with keyword method name**

```metall
fun Foo.match(f Foo) Int { 123 }
```

```ast
Fun(owner="Foo",name="match")
  params=FunParam(name="f")
    type=SimpleType(name="Foo")
  returnType=SimpleType(name="Int")
  block=Block()
    exprs=Int(value=123)
```

**Namespaced fun in file**

```metall module
fun Foo.bar(f Foo) Int { 123 }
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Fun(owner="Foo",name="bar")
    params=FunParam(name="f")
      type=SimpleType(name="Foo")
    returnType=SimpleType(name="Int")
    block=Block()
      exprs=Int(value=123)
```

**Call with &ref arg**

```metall
{ fun foo(a &Int) void {} let x = 123 foo(&x) }
```

```ast
Block()
  exprs[0]=Fun(name="foo")
    params=FunParam(name="a")
      type=RefType()
        type=SimpleType(name="Int")
    returnType=SimpleType(name="void")
    block=Block()
  exprs[1]=Var(name="x")
    expr=Int(value=123)
  exprs[2]=Call()
    callee=Ident(name="foo")
    args=Ref()
      target=Ident(name="x")
```

**Function literal**

```metall
let f = fun(a Int, b Int) Bool { true }
```

```ast
Var(name="f")
  expr=FunLit()
    params[0]=FunParam(name="a")
      type=SimpleType(name="Int")
    params[1]=FunParam(name="b")
      type=SimpleType(name="Int")
    returnType=SimpleType(name="Bool")
    block=Block()
      exprs=Bool(value=true)
```

**Closure with value capture**

```metall
fun[x](a Int) Int { x }
```

```ast
FunLit()
  captures=Capture(name="x")
  params=FunParam(name="a")
    type=SimpleType(name="Int")
  returnType=SimpleType(name="Int")
  block=Block()
    exprs=Ident(name="x")
```

**Closure with ref and mut ref captures**

```metall
fun[a, &b, &mut c]() void {}
```

```ast
FunLit()
  captures[0]=Capture(name="a")
  captures[1]=Capture(name="b",mode=ref)
  captures[2]=Capture(name="c",mode=mut_ref)
  returnType=SimpleType(name="void")
  block=Block()
```

**Function literal with inferred param types**

```metall
let f = fun(a, b) { true }
```

```ast
Var(name="f")
  expr=FunLit()
    params[0]=FunParam(name="a")
      type=InferredType()
    params[1]=FunParam(name="b")
      type=InferredType()
    returnType=InferredType()
    block=Block()
      exprs=Bool(value=true)
```

**Function literal with inferred return type only**

```metall
let f = fun(a Int) { a }
```

```ast
Var(name="f")
  expr=FunLit()
    params=FunParam(name="a")
      type=SimpleType(name="Int")
    returnType=InferredType()
    block=Block()
      exprs=Ident(name="a")
```

**Function literal with mixed param types (some inferred, some explicit)**

```metall
let f = fun(a, b Int) { b }
```

```ast
Var(name="f")
  expr=FunLit()
    params[0]=FunParam(name="a")
      type=InferredType()
    params[1]=FunParam(name="b")
      type=SimpleType(name="Int")
    returnType=InferredType()
    block=Block()
      exprs=Ident(name="b")
```

**Fun with default param**

```metall
fun foo(a Int, b Int = 3) void {}
```

```ast
Fun(name="foo")
  params[0]=FunParam(name="a")
    type=SimpleType(name="Int")
  params[1]=FunParam(name="b")
    type=SimpleType(name="Int")
    default=Int(value=3)
  returnType=SimpleType(name="void")
  block=Block()
```

**Default param must be last**

```metall
fun foo(a Int = 3, b Int) void {}
```

```error
test.met:1:20: parameters with default values must be last
    fun foo(a Int = 3, b Int) void {}
                       ^
```

**Function parameters must be separated by commas**

```metall
fun foo(a Int b Int) void {}
```

```error
test.met:1:15: expected ',' or ')' after parameter, got <identifier>
    fun foo(a Int b Int) void {}
                  ^
```

```error:self-host
test.met:1:15: expected `,` or `)`, got an identifier
    fun foo(a Int b Int) void {}
                  ^
```

**A function literal's parameters must be separated by commas**

```metall
let f = fun(a Int b Int) { a }
```

```error
test.met:1:19: expected ',' or ')' after parameter, got <identifier>
    let f = fun(a Int b Int) { a }
                      ^
```

```error:self-host
test.met:1:19: expected `,` or `)`, got an identifier
    let f = fun(a Int b Int) { a }
                      ^
```

## Literals

**Bool true**

```metall
true
```

```ast
Bool(value=true)
```

**Bool false**

```metall
false
```

```ast
Bool(value=false)
```

**Rune literal**

```metall
'a'
```

```ast
RuneLiteral(value='a'(97))
```

**Rune literal unicode**

```metall
'é'
```

```ast
RuneLiteral(value='é'(233))
```

**Negative integer literal**

```metall
-123
```

```ast
Int(value=-123)
```

**Float literal**

```metall
3.14
```

```ast
Float(value=3.14)
```

**Float literal with exponent**

```metall
1.5e-3
```

```ast
Float(value=0.0015)
```

**Negative float literal**

```metall
-2.5
```

```ast
Float(value=-2.5)
```

**Negative integer literal in expression**

```metall
x = -42
```

```ast
Assign()
  lhs=Ident(name="x")
  rhs=Int(value=-42)
```

**A minus in front of a method call on an integer literal negates the result**

```metall
-5.abs()
```

```ast
Unary(op=-)
  expr=Call()
    callee=FieldAccess(field=abs)
      target=Int(value=5)
```

**A minus in front of a method call on a float literal negates the result**

```metall
-1.5.abs()
```

```ast
Unary(op=-)
  expr=Call()
    callee=FieldAccess(field=abs)
      target=Float(value=1.5)
```

**A minus in front of a method call on a variable negates the result**

```metall
-x.abs()
```

```ast
Unary(op=-)
  expr=Call()
    callee=FieldAccess(field=abs)
      target=Ident(name="x")
```

**A minus in parentheses belongs to the literal the method is called on**

```metall
(-5).abs()
```

```ast
Call()
  callee=FieldAccess(field=abs)
    target=Int(value=-5)
```

**A reference to a negated method call on a literal refers to the negated result**

```metall
&-5.abs()
```

```ast
Ref()
  target=Unary(op=-)
    expr=Call()
      callee=FieldAccess(field=abs)
        target=Int(value=5)
```

**A minus between two operands is subtraction, not a negative literal**

```metall
a - 123
```

```ast
Binary(op=-)
  lhs=Ident(name="a")
  rhs=Int(value=123)
```

**Hex literal**

```metall
0xFF
```

```ast
Int(value=255)
```

**Hex literal with underscores**

```metall
0xDEAD_BEEF
```

```ast
Int(value=3735928559)
```

**Negative hex literal**

```metall
-0xff
```

```ast
Int(value=-255)
```

**Octal literal**

```metall
0o755
```

```ast
Int(value=493)
```

**Binary literal**

```metall
0b1010_1010
```

```ast
Int(value=170)
```

**Decimal underscore literal**

```metall
1_000_000
```

```ast
Int(value=1000000)
```

## Strings

**String literal**

```metall
"hello"
```

```ast
String(value="hello")
```

**Empty string**

```metall
""
```

```ast
String(value="")
```

**String escapes**

```metall
"a\nb\tc\rd\0e"
```

```ast
String(value="a\nb\tc\rd\x00e")
```

**String escaped quote and backslash**

```metall
"q=\" p=\\"
```

```ast
String(value="q=\" p=\\")
```

**String hex and unicode escapes**

```metall
"\x41\u{20AC}\u{1F600}"
```

```ast
String(value="A€😀")
```

**String hex byte is encoded as UTF-8**

```metall
"\xc0"
```

```ast
String(value="À")
```

**String unknown escape**

```metall
"\q"
```

```error
test.met:1:1: unknown escape sequence '\q'
    "\q"
    ^^^^
```

**String invalid hex escape**

```metall
"\xZZ"
```

```error
test.met:1:1: invalid byte escape sequence
    "\xZZ"
    ^^^^^^
```

**String invalid unicode escape**

```metall
"\u{XY}"
```

```error
test.met:1:1: invalid unicode escape sequence
    "\u{XY}"
    ^^^^^^^^
```

**A unicode escape cannot be a surrogate**

```metall
"\u{D800}"
```

```error
test.met:1:1: invalid unicode escape sequence
    "\u{D800}"
    ^^^^^^^^^^
```

**A single-line string cannot span lines**

```metall
"line one
line two"
```

```error
test.met:1:1: newline in single-line string; use a multi-line string
    "line one
    ^
    line two"
            ^
```

**Unterminated string literal**

```metall
"abc
```

```error
test.met:1:1: unterminated string literal
    "abc
    ^^^^
```

**String line continuation**

```metall
"a \
  b"
```

```ast
String(value="a b")
```

**String line continuation drops the next line's indentation**

```metall
"a\
      b"
```

```ast
String(value="ab")
```

**String line continuation ignores whitespace after the backslash**

```metall
"a \   
b"
```

```ast
String(value="a b")
```

**String multiple line continuations**

```metall
"a\
b\
c"
```

```ast
String(value="abc")
```

**String line continuation at the start**

```metall
"\
  x"
```

```ast
String(value="x")
```

**A line-continuation backslash must be followed by a newline**

```metall
"a\ b"
```

```error
test.met:1:1: expected a newline after a line-continuation backslash
    "a\ b"
    ^^^^^^
```

**Bytes literal**

```metall
b"abc"
```

```ast
String(value="abc",bytes=true)
```

**Bytes literal with escapes**

```metall
b"\n\t\xFF"
```

```ast
String(value="\n\t\xff",bytes=true)
```

**Bytes literal keeps a raw hex byte**

```metall
b"\xc0"
```

```ast
String(value="\xc0",bytes=true)
```

**Bytes line continuation**

```metall
b"x\
  y"
```

```ast
String(value="xy",bytes=true)
```

**Bytes multi-line**

```metall
bm"
  AB
  "
```

```ast
String(value="AB",bytes=true)
```

**String with sigils carries bare quotes**

```metall
#"he said "hi""#
```

```ast
String(value="he said \"hi\"")
```

**String with triple sigils**

```metall
###"x"###
```

```ast
String(value="x")
```

**Bytes literal with sigils**

```metall
b###"raw"###
```

```ast
String(value="raw",bytes=true)
```

**Escapes still apply inside sigil strings**

```metall
#"a\nb"#
```

```ast
String(value="a\nb")
```

**A closing quote with too few hashes does not end a sigil string**

```metall
#"abc"
```

```error
test.met:1:1: unterminated string literal
    #"abc"
    ^^^^^^
```

**Unknown string modifier**

```metall
boo"x"
```

```error
test.met:1:1: unknown string modifier "o"
    boo"x"
    ^^^^^^
```

**Multi-line bytes (modifiers in f, b, m order)**

```metall
bm"
  AB
  "
```

```ast
String(value="AB",bytes=true)
```

**String modifiers must be written in the order f, b, m**

```metall
mb"x"
```

```error
test.met:1:1: string modifiers must be written in the order f, b, m, each at most once
    mb"x"
    ^^^^^
```

**Multi-line string is dedented**

```metall
m"
    hello
    world
    "
```

```ast
String(value="hello\nworld")
```

**Empty multi-line string**

```metall
m"
"
```

```ast
String(value="")
```

**Multi-line string with the closing quote at column 0 strips nothing**

```metall
m"
    a
    b
"
```

```ast
String(value="    a\n    b")
```

**Multi-line string errors when a line is left of the closing quote**

```metall
m"
  a
  b
      "
```

```error
test.met:1:1: multi-line string: only spaces may appear to the left of the closing quote
    m"
    ^
      a
      b
          "
          ^
```

**Multi-line string strips exactly the closing quote's indentation**

```metall
m"
    a
      b
    "
```

```ast
String(value="a\n  b")
```

**Multi-line string keeps relative indentation**

```metall
m"
    outer
        inner
    "
```

```ast
String(value="outer\n    inner")
```

**Multi-line string single line**

```metall
m"
    only
    "
```

```ast
String(value="only")
```

**Multi-line string keeps blank lines**

```metall
m"
    a

    b
    "
```

```ast
String(value="a\n\nb")
```

**Multi-line string strips the margin from a whitespace-only line**

```metall
m"
    a
      
    b
    "
```

```ast
String(value="a\n  \nb")
```

**Multi-line string keeps trailing whitespace on a line**

```metall
m"
    a   
    "
```

```ast
String(value="a   ")
```

**Multi-line string ignores whitespace after the opening quote**

```metall
m"   
    x
    "
```

```ast
String(value="x")
```

**Multi-line string errors on a tab in the indentation**

```metall
m"
		a
		b
		"
```

```error
test.met:1:1: multi-line string: only spaces may appear to the left of the closing quote
    m"
    ^
    		a
    		b
    		"
      ^
```

**Multi-line string with a line continuation**

```metall
m"
    a \
    b
    "
```

```ast
String(value="a b")
```

**Multi-line string opening quote must be followed by a newline**

```metall
m"oops
    "
```

```error
test.met:1:1: multi-line string: the opening quote must be followed by a newline
    m"oops
    ^
        "
        ^
```

**Multi-line string errors on text before the closing quote**

```metall
m"
    text"
```

```error
test.met:1:1: multi-line string: only spaces may appear to the left of the closing quote
    m"
    ^
        text"
            ^
```

## Format Strings

An f-string parses into an `FString`: its literal text and its interpolations,
in the order they are written. Whatever follows it, like `.build(@a)`, is an
ordinary method call on it.

**Simple interpolation**

```metall
f"hi {x}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=String(value="hi ")
      parts[1]=FStringExpr()
        expr=Ident(name="x")
  args=Ident(name="@a")
```

**Several interpolations and literals**

```metall
f"{a} and {b}!".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=FStringExpr()
        expr=Ident(name="a")
      parts[1]=String(value=" and ")
      parts[2]=FStringExpr()
        expr=Ident(name="b")
      parts[3]=String(value="!")
  args=Ident(name="@a")
```

**No interpolation**

```metall
f"plain".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts=String(value="plain")
  args=Ident(name="@a")
```

**Empty format string**

```metall
f"".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
  args=Ident(name="@a")
```

**An interpolation may hold any expression**

```metall
f"{a + b * 2}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts=FStringExpr()
        expr=Binary(op=+)
          lhs=Ident(name="a")
          rhs=Binary(op=*)
            lhs=Ident(name="b")
            rhs=Int(value=2)
  args=Ident(name="@a")
```

**An interpolation may hold a method call**

```metall
f"{p.dist(q)}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts=FStringExpr()
        expr=Call()
          callee=FieldAccess(field=dist)
            target=Ident(name="p")
          args=Ident(name="q")
  args=Ident(name="@a")
```

**An interpolation may hold a string literal, even one containing braces**

```metall
f"{join(parts, "}")}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts=FStringExpr()
        expr=Call()
          callee=Ident(name="join")
          args[0]=Ident(name="parts")
          args[1]=String(value="}")
  args=Ident(name="@a")
```

**An interpolation may hold an if-expression with braced branches**

```metall
f#"status: #{if ok { "up" } else { "down" }}"#.build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=String(value="status: ")
      parts[1]=FStringExpr()
        expr=If()
          cond=Ident(name="ok")
          then=Block()
            exprs=String(value="up")
          else=Block()
            exprs=String(value="down")
  args=Ident(name="@a")
```

**Sigils carry literal braces**

```metall
f#"a #{x} {b}"#.build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=String(value="a ")
      parts[1]=FStringExpr()
        expr=Ident(name="x")
      parts[2]=String(value=" {b}")
  args=Ident(name="@a")
```

**Sigils with several hashes**

```metall
f##"hi {literal braces}  ##{x}"##.build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=String(value="hi {literal braces}  ")
      parts[1]=FStringExpr()
        expr=Ident(name="x")
  args=Ident(name="@a")
```

**Bytes format string**

```metall
fb"x{n}"
```

```ast
FString(bytes=true)
  parts[0]=String(value="x")
  parts[1]=FStringExpr()
    expr=Ident(name="n")
```

**Multi-line format string**

```metall
fm"
    Hello {name}
    bye
    ".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=String(value="Hello ")
      parts[1]=FStringExpr()
        expr=Ident(name="name")
      parts[2]=String(value="\nbye")
  args=Ident(name="@a")
```

**A format string is a value on its own**

```metall
f"v={x}"
```

```ast
FString()
  parts[0]=String(value="v=")
  parts[1]=FStringExpr()
    expr=Ident(name="x")
```

**An interpolation must hold an expression**

```metall
f"{}".build(@a)
```

```error
test.met:1:3: empty interpolation in format string
    f"{}".build(@a)
      ^
```

**An interpolation left open leaves the string unterminated**

```metall
f"{x".build(@a)
```

```error
test.met:1:4: unterminated string literal
    f"{x".build(@a)
       ^^^^^^^^^^^^
```

**A `}` with no interpolation open is an error**

```metall
f"a}".build(@a)
```

```error
test.met:1:4: unmatched '}' in format string (use f#"..."# for literal braces)
    f"a}".build(@a)
       ^
```

**An interpolation's expression must be complete**

```metall
f"{a +}".build(@a)
```

```error
test.met:1:7: unexpected token: expected start of an expression, got <f-string interpolation end>
    f"{a +}".build(@a)
          ^
```

```error:self-host
test.met:1:7: expected an expression, got the end of an interpolation
    f"{a +}".build(@a)
          ^
```

**Escapes are decoded in literal text**

```metall
f"a\tb={x}\nz".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=String(value="a\tb=")
      parts[1]=FStringExpr()
        expr=Ident(name="x")
      parts[2]=String(value="\nz")
  args=Ident(name="@a")
```

**Line continuation works in literal text**

```metall
f"a \
  b {x}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=String(value="a b ")
      parts[1]=FStringExpr()
        expr=Ident(name="x")
  args=Ident(name="@a")
```

**Adjacent interpolations need no literal between them**

```metall
f"{a}{b}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=FStringExpr()
        expr=Ident(name="a")
      parts[1]=FStringExpr()
        expr=Ident(name="b")
  args=Ident(name="@a")
```

**An interpolation may span lines**

```metall
f"{
    a + b
}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts=FStringExpr()
        expr=Binary(op=+)
          lhs=Ident(name="a")
          rhs=Ident(name="b")
  args=Ident(name="@a")
```

**A lone sigil character stays literal**

```metall
f#"a # b #{x}"#.build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=String(value="a # b ")
      parts[1]=FStringExpr()
        expr=Ident(name="x")
  args=Ident(name="@a")
```

**A bytes format string keeps a raw byte in its literal**

```metall
fb"\xff{x}"
```

```ast
FString(bytes=true)
  parts[0]=String(value="\xff")
  parts[1]=FStringExpr()
    expr=Ident(name="x")
```

**A single-line format string cannot span lines**

```metall
f"a
b {x}".build(@a)
```

```error
test.met:1:1: newline in single-line string; use a multi-line string
    f"a
    ^^
    b {x}".build(@a)
```

**A format specifier's arguments are parsed like call arguments**

A `:` after an interpolation's expression introduces a format specifier. Its
arguments are kept on the interpolation, each with its name if it has one.

```metall
f"age {age:width=20, base=16, upper=true}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=String(value="age ")
      parts[1]=FStringExpr(args[0].name="width",args[1].name="base",args[2].name="upper")
        expr=Ident(name="age")
        args[0]=Int(value=20)
        args[1]=Int(value=16)
        args[2]=Bool(value=true)
  args=Ident(name="@a")
```

**A format specifier may be positional**

```metall
f"{n:16}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts=FStringExpr()
        expr=Ident(name="n")
        args=Int(value=16)
  args=Ident(name="@a")
```

**A when inside an interpolation does not take the specifier colon**

The only other `:` in the grammar is the when/match case delimiter, and it always sits
inside the braces of its own when. The specifier is the `:` that follows the whole
interpolated expression.

```metall
f"{when { case ok: 1 else: 0 }:width=4}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts=FStringExpr(args[0].name="width")
        expr=When(cases=1)
          case[0].cond=Ident(name="ok")
          case[0].body=Block()
            exprs=Int(value=1)
          else=Block()
            exprs=Int(value=0)
        args=Int(value=4)
  args=Ident(name="@a")
```

**A colon in literal text is not a specifier**

```metall
f"t 12:30 {x}".build(@a)
```

```ast
Call()
  callee=FieldAccess(field=build)
    target=FString()
      parts[0]=String(value="t 12:30 ")
      parts[1]=FStringExpr()
        expr=Ident(name="x")
  args=Ident(name="@a")
```

**A `:` must be followed by at least one specifier argument**

```metall
f"{x:}".build(@a)
```

```error
test.met:1:5: empty format specifier
    f"{x:}".build(@a)
        ^
```

## If

**If then else**

```metall
if a { 42 } else { 123 }
```

```ast
If()
  cond=Ident(name="a")
  then=Block()
    exprs=Int(value=42)
  else=Block()
    exprs=Int(value=123)
```

**When expression**

```metall
when {
    case a: 1
    case b: 2
    else: 3
}
```

```ast
When(cases=2)
  case[0].cond=Ident(name="a")
  case[0].body=Block()
    exprs=Int(value=1)
  case[1].cond=Ident(name="b")
  case[1].body=Block()
    exprs=Int(value=2)
  else=Block()
    exprs=Int(value=3)
```

## Structs

**Struct declaration**

```metall
struct Foo { one Str pub two Int }
```

```ast
Struct(name="Foo")
  fields[0]=StructField(name="one")
    type=SimpleType(name="Str")
  fields[1]=StructField(name="two",pub=true)
    type=SimpleType(name="Int")
```

**Struct with allocator field**

```metall
struct Foo { @myalloc Arena }
```

```ast
Struct(name="Foo")
  fields=StructField(name="@myalloc")
    type=SimpleType(name="Arena")
```

**Pub struct with pub fields**

```metall module
pub struct Foo { pub one Str pub two Int three Bool }
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Struct(name="Foo",pub=true)
    fields[0]=StructField(name="one",pub=true)
      type=SimpleType(name="Str")
    fields[1]=StructField(name="two",pub=true)
      type=SimpleType(name="Int")
    fields[2]=StructField(name="three")
      type=SimpleType(name="Bool")
```

**Nocopy struct**

```metall module
pub nocopy struct Handle { id Int }
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Struct(name="Handle",pub=true,nocopy=true)
    fields=StructField(name="id")
      type=SimpleType(name="Int")
```

**Nocopy union**

```metall
nocopy union Resource = Int | Str
```

```ast
Union(name="Resource",nocopy=true)
  variants[0]=SimpleType(name="Int")
  variants[1]=SimpleType(name="Str")
```

**Unsafe sync struct**

```metall module
pub unsafe sync struct Mutex { locked Bool }
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Struct(name="Mutex",pub=true,unsafe=true,sync=true)
    fields=StructField(name="locked")
      type=SimpleType(name="Bool")
```

**A struct or union in a block takes the modifiers of one in a module**

```metall
{
    unsafe sync struct Mutex { locked Bool }
    unsync struct Cursor { at Int }
    nocopy unsync union Entry = Int | Str
}
```

```ast
Block()
  exprs[0]=Struct(name="Mutex",unsafe=true,sync=true)
    fields=StructField(name="locked")
      type=SimpleType(name="Bool")
  exprs[1]=Struct(name="Cursor",unsync=true)
    fields=StructField(name="at")
      type=SimpleType(name="Int")
  exprs[2]=Union(name="Entry",nocopy=true,unsync=true)
    variants[0]=SimpleType(name="Int")
    variants[1]=SimpleType(name="Str")
```

**A declaration in a block cannot be `pub`**

```metall
{
    pub struct Point { x Int }
}
```

```error
test.met:2:5: unexpected token: expected start of an expression, got <pub>
    {
        pub struct Point { x Int }
        ^^^
    }
```

```error:self-host
test.met:2:5: `pub` cannot stand in front of `struct` in a block
    {
        pub struct Point { x Int }
        ^^^
    }
```

**Sync type parameter**

```metall
fun foo<sync T>(x T) void {}
```

```ast
Fun(name="foo")
  typeParams=TypeParam(name="T",sync=true)
  params=FunParam(name="x")
    type=SimpleType(name="T")
  returnType=SimpleType(name="void")
  block=Block()
```

**Sync fun type**

```metall
fun foo(f sync fun() void) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="f")
    type=FunType(sync=true)
      returnType=SimpleType(name="void")
  returnType=SimpleType(name="void")
  block=Block()
```

**Unsafe is not valid in a function type**

```metall
fun foo(f unsafe fun() void) void {}
```

```error
test.met:1:11: unexpected token: expected <type identifier> or &, got <unsafe>
    fun foo(f unsafe fun() void) void {}
              ^^^^^^
test.met:1:9: expected type, got <identifier>
    fun foo(f unsafe fun() void) void {}
            ^
```

```error:self-host
test.met:1:11: expected a type, got `unsafe`
    fun foo(f unsafe fun() void) void {}
              ^^^^^^
```

**Pub fun**

```metall module
pub fun foo() void {}
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Fun(name="foo",pub=true)
    returnType=SimpleType(name="void")
    block=Block()
```

**Pub unsafe fun**

```metall module
pub unsafe fun foo() void {}
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Fun(name="foo",pub=true)
    returnType=SimpleType(name="void")
    block=Block()
```

**Pub unsync unsafe fun**

```metall module
pub unsync unsafe fun foo() void {}
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Fun(name="foo",pub=true,unsync=true)
    returnType=SimpleType(name="void")
    block=Block()
```

**A fun declaration cannot be `sync`**

A function is sync whenever its parameters and return type are, so `unsync`
is the only one of the pair a declaration states.

```metall module
pub sync fun foo() void {}
```

```error
test.met:1:5: unexpected token: expected <fun>, got <sync>
    pub sync fun foo() void {}
        ^^^^
```

```error:self-host
test.met:1:5: `sync` cannot stand in front of `fun`
    pub sync fun foo() void {}
        ^^^^
```

**Pub extern fun**

```metall module
pub extern fun abs(n I32) I32
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=FunDecl(name="abs",pub=true)
    params=FunParam(name="n")
      type=SimpleType(name="I32")
    returnType=SimpleType(name="I32")
```

**Type construction**

```metall
Foo("hello", 123)
```

```ast
TypeConstruction()
  target=Ident(name="Foo")
  args[0]=String(value="hello")
  args[1]=Int(value=123)
```

**Type constructor U8**

`U8(42)` parses as a type construction like any other. Separating a conversion
to a builtin type from a struct construction is the type checker's work.

```metall
U8(42)
```

```ast
TypeConstruction()
  target=Ident(name="U8")
  args=Int(value=42)
```

**Type constructor Int**

```metall
Int(123)
```

```ast
TypeConstruction()
  target=Ident(name="Int")
  args=Int(value=123)
```

## Field Access

**Field read**

```metall
x.one
```

```ast
FieldAccess(field=one)
  target=Ident(name="x")
```

**Field write**

```metall
x.one = "hello"
```

```ast
Assign()
  lhs=FieldAccess(field=one)
    target=Ident(name="x")
  rhs=String(value="hello")
```

**A member through a type's name is an access on that name**

`Color.red` and `Str.len` read a member of the named type. The name stands as
written, and which member it holds is settled when names resolve.

```metall
Color.red
```

```ast
FieldAccess(field=red)
  target=Ident(name="Color")
```

**Chained field access**

```metall
x.one.two
```

```ast
FieldAccess(field=two)
  target=FieldAccess(field=one)
    target=Ident(name="x")
```

**Call through field access**

```metall
x.one.two()
```

```ast
Call()
  callee=FieldAccess(field=two)
    target=FieldAccess(field=one)
      target=Ident(name="x")
```

## References And Derefs

**&ref**

```metall
&x
```

```ast
Ref()
  target=Ident(name="x")
```

**& has lower precedence than field access**

```metall
&x.one.two
```

```ast
Ref()
  target=FieldAccess(field=two)
    target=FieldAccess(field=one)
      target=Ident(name="x")
```

**&mut field access**

```metall
&mut x.one
```

```ast
Ref(mut=true)
  target=FieldAccess(field=one)
    target=Ident(name="x")
```

**& of index**

```metall
&x[1]
```

```ast
Ref()
  target=Index()
    target=Ident(name="x")
    index=Int(value=1)
```

**& of deref**

```metall
&x.*
```

```ast
Ref()
  target=Deref()
    expr=Ident(name="x")
```

**& of chained field and index**

```metall
&x.one[2].three
```

```ast
Ref()
  target=FieldAccess(field=three)
    target=Index()
      target=FieldAccess(field=one)
        target=Ident(name="x")
      index=Int(value=2)
```

**&mut ref**

```metall
&mut x
```

```ast
Ref(mut=true)
  target=Ident(name="x")
```

**Deref**

```metall
x.*
```

```ast
Deref()
  expr=Ident(name="x")
```

**Nested deref**

```metall
x.*.*
```

```ast
Deref()
  expr=Deref()
    expr=Ident(name="x")
```

**Ref type**

```metall
fun foo() &Int {}
```

```ast
Fun(name="foo")
  returnType=RefType()
    type=SimpleType(name="Int")
  block=Block()
```

**Nested ref type**

```metall
fun foo() &&Int {}
```

```ast
Fun(name="foo")
  returnType=RefType()
    type=RefType()
      type=SimpleType(name="Int")
  block=Block()
```

**Deref assign**

```metall
x.* = y
```

```ast
Assign()
  lhs=Deref()
    expr=Ident(name="x")
  rhs=Ident(name="y")
```

**Nested deref assign**

```metall
x.*.*.* = y
```

```ast
Assign()
  lhs=Deref()
    expr=Deref()
      expr=Deref()
        expr=Ident(name="x")
  rhs=Ident(name="y")
```

**Nested &ref (ref to temporary)**

```metall
{ &&x }
```

```ast
Block()
  exprs=Ref()
    target=Ref()
      target=Ident(name="x")
```

**&ref of literal (ref to temporary)**

```metall
{ &123 }
```

```ast
Block()
  exprs=Ref()
    target=Int(value=123)
```

**&ref of call (ref to temporary)**

```metall
{ &mut foo() }
```

```ast
Block()
  exprs=Ref(mut=true)
    target=Call()
      callee=Ident(name="foo")
```

## Allocators

**Allocator var**

```metall
let @myalloc = Arena()
```

```ast
AllocatorVar(name=@myalloc)
  expr=TypeConstruction()
    target=Ident(name="Arena")
```

**Allocator var from an arbitrary expression**

```metall
let @b = x.@myalloc
```

```ast
AllocatorVar(name=@b)
  expr=FieldAccess(field=@myalloc)
    target=Ident(name="x")
```

**Heap alloc**

```metall
@myalloc.new.<Foo>(Foo())
```

```ast
Call()
  callee=FieldAccess(field=new)
    target=Ident(name="@myalloc")
    typeArgs=SimpleType(name="Foo")
  args=TypeConstruction()
    target=Ident(name="Foo")
```

**Alloc fun param**

```metall
fun foo(@myalloc Arena, x Str, @youralloc Arena) void {}
```

```ast
Fun(name="foo")
  params[0]=FunParam(name="@myalloc")
    type=SimpleType(name="Arena")
  params[1]=FunParam(name="x")
    type=SimpleType(name="Str")
  params[2]=FunParam(name="@youralloc")
    type=SimpleType(name="Arena")
  returnType=SimpleType(name="void")
  block=Block()
```

**Pass alloc in call**

```metall
foo(@myalloc)
```

```ast
Call()
  callee=Ident(name="foo")
  args=Ident(name="@myalloc")
```

**Heap alloc from field**

```metall
x.@myalloc.new.<Foo>(Foo("hello"))
```

```ast
Call()
  callee=FieldAccess(field=new)
    target=FieldAccess(field=@myalloc)
      target=Ident(name="x")
    typeArgs=SimpleType(name="Foo")
  args=TypeConstruction()
    target=Ident(name="Foo")
    args=String(value="hello")
```

**An allocator variable cannot be mut**

```metall
mut @a = Arena()
```

```error
test.met:1:5: allocator variables cannot be mutable
    mut @a = Arena()
        ^^
```

## Arrays And Slices

**Array type**

```metall
fun foo(a [5]Int) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="a")
    type=ArrayType()
      len=Int(value=5)
      type=SimpleType(name="Int")
  returnType=SimpleType(name="void")
  block=Block()
```

**Multidimensional array type**

```metall
fun foo(a [3][4]Int) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="a")
    type=ArrayType()
      len=Int(value=3)
      type=ArrayType()
        len=Int(value=4)
        type=SimpleType(name="Int")
  returnType=SimpleType(name="void")
  block=Block()
```

**Multidimensional slice type**

```metall
fun foo(a [][]Str) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="a")
    type=SliceType()
      type=SliceType()
        type=SimpleType(name="Str")
  returnType=SimpleType(name="void")
  block=Block()
```

**Mixed array slice type**

```metall
fun foo(a [3][]Int) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="a")
    type=ArrayType()
      len=Int(value=3)
      type=SliceType()
        type=SimpleType(name="Int")
  returnType=SimpleType(name="void")
  block=Block()
```

**Mut slice type**

```metall
fun foo(a []mut Int) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="a")
    type=SliceType(mut=true)
      type=SimpleType(name="Int")
  returnType=SimpleType(name="void")
  block=Block()
```

**Array literal**

```metall
[1, 2, 3]
```

```ast
ArrayLiteral(len=3)
  first=Int(value=1)
```

**Empty slice**

```metall
[]
```

```ast
EmptySlice()
```

**Index read**

```metall
x[1]
```

```ast
Index()
  target=Ident(name="x")
  index=Int(value=1)
```

**Index read on a byte-string literal**

```metall
b"ab"[0]
```

```ast
Index()
  target=String(value="ab",bytes=true)
  index=Int(value=0)
```

**Index write**

```metall
x[1] = 2
```

```ast
Assign()
  lhs=Index()
    target=Ident(name="x")
    index=Int(value=1)
  rhs=Int(value=2)
```

**Index compound write**

```metall
x[1] <<= 2
```

```ast
Assign(op=<<)
  lhs=Index()
    target=Ident(name="x")
    index=Int(value=1)
  rhs=Int(value=2)
```

**Subslice lo..hi**

```metall
x[1..3]
```

```ast
SubSlice()
  target=Ident(name="x")
  range=Range(inclusive=false)
    lo=Int(value=1)
    hi=Int(value=3)
```

**Subslice lo..=hi**

```metall
x[1..=3]
```

```ast
SubSlice()
  target=Ident(name="x")
  range=Range(inclusive=true)
    lo=Int(value=1)
    hi=Int(value=3)
```

**Subslice ..hi**

```metall
x[..3]
```

```ast
SubSlice()
  target=Ident(name="x")
  range=Range(inclusive=false)
    hi=Int(value=3)
```

**Subslice lo..**

```metall
x[1..]
```

```ast
SubSlice()
  target=Ident(name="x")
  range=Range(inclusive=false)
    lo=Int(value=1)
```

**Subslice ..=hi**

```metall
x[..=3]
```

```ast
SubSlice()
  target=Ident(name="x")
  range=Range(inclusive=true)
    hi=Int(value=3)
```

**`..=` requires an upper bound**

```metall
x[..=]
```

```error
test.met:1:3: inclusive range (..=) requires an upper bound
    x[..=]
      ^^
```

**`lo..=` requires an upper bound**

```metall
x[1..=]
```

```error
test.met:1:4: inclusive range (..=) requires an upper bound
    x[1..=]
       ^^
```

**A subslice must be closed with `]`**

```metall
x[1..2
```

```error
test.met:1:6: unexpected end of file
    x[1..2
         ^
```

```error:self-host
test.met:1:6: expected `]`, got the end of the file
    x[1..2
         ^
```

**Range expression lo..hi**

```metall
1..3
```

```ast
Range(inclusive=false)
  lo=Int(value=1)
  hi=Int(value=3)
```

**Range expression lo..=hi**

```metall
1..=3
```

```ast
Range(inclusive=true)
  lo=Int(value=1)
  hi=Int(value=3)
```

**Range expression binds looser than arithmetic**

```metall
1 + 1..2 * 3
```

```ast
Range(inclusive=false)
  lo=Binary(op=+)
    lhs=Int(value=1)
    rhs=Int(value=1)
  hi=Binary(op=*)
    lhs=Int(value=2)
    rhs=Int(value=3)
```

**Array fill construction**

```metall
[4 of U8(42)]
```

```ast
ArrayConstruction()
  len=Int(value=4)
  fill=TypeConstruction()
    target=Ident(name="U8")
    args=Int(value=42)
```

**Array uninitialized construction**

```metall
unsafe [3 uninit Int]
```

```ast
ArrayConstruction(unsafe=true)
  len=Int(value=3)
  elem=SimpleType(name="Int")
```

**An array length is an integer literal or the name of a value parameter**

The count of a construction is read as an expression first, and only a
literal or a bare lowercase name is a length. Whether the name is a value
parameter is the checker's to say.

```metall
{
    let a = [size of U8(0)]
    let b = [2 + 3 of U8(0)]
}
```

```error
test.met:3:14: array length must be an integer literal or a value parameter
        let a = [size of U8(0)]
        let b = [2 + 3 of U8(0)]
                 ^^^^^
    }
```

**of is a keyword only right after the count, an identifier elsewhere**

```metall
{ let of = 99 of + 1 }
```

```ast
Block()
  exprs[0]=Var(name="of")
    expr=Int(value=99)
  exprs[1]=Binary(op=+)
    lhs=Ident(name="of")
    rhs=Int(value=1)
```

## Operators

**int +**

```metall
1 + 2
```

```ast
Binary(op=+)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int -**

```metall
1 - 2
```

```ast
Binary(op=-)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int ***

```metall
1 * 2
```

```ast
Binary(op=*)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int /**

```metall
1 / 2
```

```ast
Binary(op=/)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int %**

```metall
1 % 2
```

```ast
Binary(op=%)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int +%**

```metall
1 +% 2
```

```ast
Binary(op=+%)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int -%**

```metall
1 -% 2
```

```ast
Binary(op=-%)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int *%**

```metall
1 *% 2
```

```ast
Binary(op=*%)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int <**

```metall
1 < 2
```

```ast
Binary(op=<)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int <=**

```metall
1 <= 2
```

```ast
Binary(op=<=)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int >**

```metall
1 > 2
```

```ast
Binary(op=>)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**int >=**

```metall
1 >= 2
```

```ast
Binary(op=>=)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**Arithmetic operator precedence**

```metall
1 + 2 * 3 + 4
```

```ast
Binary(op=+)
  lhs=Binary(op=+)
    lhs=Int(value=1)
    rhs=Binary(op=*)
      lhs=Int(value=2)
      rhs=Int(value=3)
  rhs=Int(value=4)
```

**==**

```metall
1 == 2
```

```ast
Binary(op===)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**!=**

```metall
1 != 2
```

```ast
Binary(op=!=)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**Logical and, or, not**

```metall
true and false or not true
```

```ast
Binary(op=or)
  lhs=Binary(op=and)
    lhs=Bool(value=true)
    rhs=Bool(value=false)
  rhs=Unary(op=not)
    expr=Bool(value=true)
```

**And binds tighter than or**

```metall
true or false and true
```

```ast
Binary(op=or)
  lhs=Bool(value=true)
  rhs=Binary(op=and)
    lhs=Bool(value=false)
    rhs=Bool(value=true)
```

**Bitwise and**

```metall
1 & 2
```

```ast
Binary(op=&)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**Bitwise or**

```metall
1 | 2
```

```ast
Binary(op=|)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**Bitwise xor**

```metall
1 ^ 2
```

```ast
Binary(op=^)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**Shift left**

```metall
1 << 2
```

```ast
Binary(op=<<)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**Shift right**

```metall
1 >> 2
```

```ast
Binary(op=>>)
  lhs=Int(value=1)
  rhs=Int(value=2)
```

**Bitwise not**

```metall
~1
```

```ast
Unary(op=~)
  expr=Int(value=1)
```

**Unary minus**

```metall
-x
```

```ast
Unary(op=-)
  expr=Ident(name="x")
```

**Glued minus after a value is subtraction**

```metall
a-1
```

```ast
Binary(op=-)
  lhs=Ident(name="a")
  rhs=Int(value=1)
```

**Unary minus binds tighter than binary**

```metall
-a + b
```

```ast
Binary(op=+)
  lhs=Unary(op=-)
    expr=Ident(name="a")
  rhs=Ident(name="b")
```

**Bitwise precedence**

```metall
1 | 2 ^ 3 & 4
```

```ast
Binary(op=|)
  lhs=Int(value=1)
  rhs=Binary(op=^)
    lhs=Int(value=2)
    rhs=Binary(op=&)
      lhs=Int(value=3)
      rhs=Int(value=4)
```

**Bitwise binds tighter than comparison**

```metall
a & b == c
```

```ast
Binary(op===)
  lhs=Binary(op=&)
    lhs=Ident(name="a")
    rhs=Ident(name="b")
  rhs=Ident(name="c")
```

**Tilde binds tighter than binary operators**

```metall
~a | b
```

```ast
Binary(op=|)
  lhs=Unary(op=~)
    expr=Ident(name="a")
  rhs=Ident(name="b")
```

**not binds tighter than comparison**

```metall
not a == b
```

```ast
Binary(op===)
  lhs=Unary(op=not)
    expr=Ident(name="a")
  rhs=Ident(name="b")
```

**Ampersand and minus disambiguate by position, not spacing**

`a &b` is infix bitwise-and. Inside the call, mid-line `& x` / `& mut y` are
references regardless of spacing. A line-initial `&w` or `-v` starts a new
expression instead of continuing the previous one.

```metall
{
    a &b
    f(& x, & mut y)
    &w
    -v
}
```

```ast
Block()
  exprs[0]=Binary(op=&)
    lhs=Ident(name="a")
    rhs=Ident(name="b")
  exprs[1]=Call()
    callee=Ident(name="f")
    args[0]=Ref()
      target=Ident(name="x")
    args[1]=Ref(mut=true)
      target=Ident(name="y")
  exprs[2]=Ref()
    target=Ident(name="w")
  exprs[3]=Unary(op=-)
    expr=Ident(name="v")
```

**Shift precedence vs add**

```metall
1 + 2 << 3 + 4
```

```ast
Binary(op=<<)
  lhs=Binary(op=+)
    lhs=Int(value=1)
    rhs=Int(value=2)
  rhs=Binary(op=+)
    lhs=Int(value=3)
    rhs=Int(value=4)
```

**Grouped expressions**

```metall
(1 + 2) * 3 + 4
```

```ast
Binary(op=+)
  lhs=Binary(op=*)
    lhs=Binary(op=+)
      lhs=Int(value=1)
      rhs=Int(value=2)
    rhs=Int(value=3)
  rhs=Int(value=4)
```

## Newlines

A line break ends a statement, except after an operator, after `=` or `,`, before or
after `.`, and anywhere inside `(` or `[`. These cases sit in blocks so the statement
boundaries show in the tree.

**A line-leading operand starts a new statement**

```metall
{ a
&b }
```

```ast
Block()
  exprs[0]=Ident(name="a")
  exprs[1]=Ref()
    target=Ident(name="b")
```

**An infix operator on one line is one expression**

```metall
{ a & b }
```

```ast
Block()
  exprs=Binary(op=&)
    lhs=Ident(name="a")
    rhs=Ident(name="b")
```

**A line-leading minus starts a new statement**

```metall
{ a
-b }
```

```ast
Block()
  exprs[0]=Ident(name="a")
  exprs[1]=Unary(op=-)
    expr=Ident(name="b")
```

**A trailing operator continues onto the next line**

```metall
{ a +
b }
```

```ast
Block()
  exprs=Binary(op=+)
    lhs=Ident(name="a")
    rhs=Ident(name="b")
```

**A line-leading operator cannot continue the previous statement**

```metall
{ a
+ b }
```

```error
test.met:2:1: unexpected token: expected start of an expression, got +
    { a
    + b }
    ^
```

```error:self-host
test.met:2:1: expected an expression, got `+`
    { a
    + b }
    ^
```

**A line-leading dot continues a member chain**

```metall
{ foo
.bar }
```

```ast
Block()
  exprs=FieldAccess(field=bar)
    target=Ident(name="foo")
```

**A trailing dot continues onto the next line**

```metall
{ foo.
bar }
```

```ast
Block()
  exprs=FieldAccess(field=bar)
    target=Ident(name="foo")
```

**A line-leading bracket starts a new array literal**

```metall
{ a
[1] }
```

```ast
Block()
  exprs[0]=Ident(name="a")
  exprs[1]=ArrayLiteral(len=1)
    first=Int(value=1)
```

**A bracket on one line indexes**

```metall
{ a[1] }
```

```ast
Block()
  exprs=Index()
    target=Ident(name="a")
    index=Int(value=1)
```

**A line break inside parens is insignificant**

```metall
(a
+ b)
```

```ast
Binary(op=+)
  lhs=Ident(name="a")
  rhs=Ident(name="b")
```

**A line break inside brackets is insignificant**

```metall
[a,
b]
```

```ast
ArrayLiteral(len=2)
  first=Ident(name="a")
```

**A block inside parens keeps its newlines significant**

```metall
(fun() void { a
&b })
```

```ast
FunLit()
  returnType=SimpleType(name="void")
  block=Block()
    exprs[0]=Ident(name="a")
    exprs[1]=Ref()
      target=Ident(name="b")
```

## Loops

**Conditional for loop**

```metall
for true { 1 }
```

```ast
For()
  cond=Bool(value=true)
  body=Block()
    exprs=Int(value=1)
```

**Unconditional for loop**

```metall
for { 1 }
```

```ast
For()
  body=Block()
    exprs=Int(value=1)
```

**Break**

```metall
for { break }
```

```ast
For()
  body=Block()
    exprs=Break()
```

**Continue**

```metall
for { continue }
```

```ast
For()
  body=Block()
    exprs=Continue()
```

**break is a statement, not an expression**

```metall
1 + break
```

```error
test.met:1:5: break may only be used as a statement, not inside an expression
    1 + break
        ^^^^^
```

```error:self-host
test.met:1:5: `break` cannot be a value
    1 + break
        ^^^^^
```

**continue is a statement, not an expression**

```metall
1 + continue
```

```error
test.met:1:5: continue may only be used as a statement, not inside an expression
    1 + continue
        ^^^^^^^^
```

```error:self-host
test.met:1:5: `continue` cannot be a value
    1 + continue
        ^^^^^^^^
```

**return is a statement, not an expression**

```metall
1 + return 0
```

```error
test.met:1:5: return may only be used as a statement, not inside an expression
    1 + return 0
        ^^^^^^
```

```error:self-host
test.met:1:5: `return` cannot be a value
    1 + return 0
        ^^^^^^
```

**For in range**

```metall
for x in 0..10 { 1 }
```

```ast
For(binding=x)
  cond=Range(inclusive=false)
    lo=Int(value=0)
    hi=Int(value=10)
  body=Block()
    exprs=Int(value=1)
```

**For in range inclusive**

```metall
for x in 0..=10 { 1 }
```

```ast
For(binding=x)
  cond=Range(inclusive=true)
    lo=Int(value=0)
    hi=Int(value=10)
  body=Block()
    exprs=Int(value=1)
```

**For in slice literal**

```metall
for x in [1, 2, 3] { 1 }
```

```ast
For(binding=x)
  cond=ArrayLiteral(len=3)
    first=Int(value=1)
  body=Block()
    exprs=Int(value=1)
```

**For in with index binding**

```metall
for x, i in xs { 1 }
```

```ast
For(binding=x,index=i)
  cond=Ident(name="xs")
  body=Block()
    exprs=Int(value=1)
```

**For in over a plain expression parses (iterability is a type error)**

```metall
for x in 0 { 1 }
```

```ast
For(binding=x)
  cond=Int(value=0)
  body=Block()
    exprs=Int(value=1)
```

**For in by reference**

```metall
for &x in xs { 1 }
```

```ast
For(binding=x,ref=true)
  cond=Ident(name="xs")
  body=Block()
    exprs=Int(value=1)
```

**For in by mutable reference with index**

```metall
for &mut x, i in xs { 1 }
```

```ast
For(binding=x,ref=true,mut=true,index=i)
  cond=Ident(name="xs")
  body=Block()
    exprs=Int(value=1)
```

**A for-in over an inclusive range requires an upper bound**

```metall
for x in 0..= { 1 }
```

```error
test.met:1:11: inclusive range (..=) requires an upper bound
    for x in 0..= { 1 }
              ^^
```

## Generics

**Generic struct**

```metall
struct Foo<T> { value T }
```

```ast
Struct(name="Foo")
  typeParams=TypeParam(name="T")
  fields=StructField(name="value")
    type=SimpleType(name="T")
```

**Generic struct two params**

```metall
struct Foo<A, B> { a A b B }
```

```ast
Struct(name="Foo")
  typeParams[0]=TypeParam(name="A")
  typeParams[1]=TypeParam(name="B")
  fields[0]=StructField(name="a")
    type=SimpleType(name="A")
  fields[1]=StructField(name="b")
    type=SimpleType(name="B")
```

**Generic fun**

```metall
fun foo<T>(x T) T { x }
```

```ast
Fun(name="foo")
  typeParams=TypeParam(name="T")
  params=FunParam(name="x")
    type=SimpleType(name="T")
  returnType=SimpleType(name="T")
  block=Block()
    exprs=Ident(name="x")
```

**Type arg in type**

```metall
fun foo(x Foo<Int>) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="x")
    type=SimpleType(name="Foo")
      typeArgs=SimpleType(name="Int")
  returnType=SimpleType(name="void")
  block=Block()
```

**Nested type args**

```metall
fun foo(x Foo<Bar<Int>, Baz<Str>>) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="x")
    type=SimpleType(name="Foo")
      typeArgs[0]=SimpleType(name="Bar")
        typeArgs=SimpleType(name="Int")
      typeArgs[1]=SimpleType(name="Baz")
        typeArgs=SimpleType(name="Str")
  returnType=SimpleType(name="void")
  block=Block()
```

**Void as type argument**

```metall
fun foo(x Result<void>) void {}
```

```ast
Fun(name="foo")
  params=FunParam(name="x")
    type=SimpleType(name="Result")
      typeArgs=Ident(name="void")
  returnType=SimpleType(name="void")
  block=Block()
```

**Void as type annotation**

```metall
let x void = void
```

```ast
Var(name="x")
  type=SimpleType(name="void")
  expr=Ident(name="void")
```

**Type construction with type args**

```metall
Foo<Int>(42)
```

```ast
TypeConstruction()
  target=Ident(name="Foo")
    typeArgs=SimpleType(name="Int")
  args=Int(value=42)
```

**Type construction nested type args**

```metall
Foo<Bar<Int>>(42)
```

```ast
TypeConstruction()
  target=Ident(name="Foo")
    typeArgs=SimpleType(name="Bar")
      typeArgs=SimpleType(name="Int")
  args=Int(value=42)
```

**Call with type args**

```metall
foo.<Int>(42)
```

```ast
Call()
  callee=Ident(name="foo")
    typeArgs=SimpleType(name="Int")
  args=Int(value=42)
```

**Call nested type args**

```metall
foo.<Bar<Int>>(42)
```

```ast
Call()
  callee=Ident(name="foo")
    typeArgs=SimpleType(name="Bar")
      typeArgs=SimpleType(name="Int")
  args=Int(value=42)
```

**A member takes its arguments after the separator too**

```metall
p.map.<Int>(f)
```

```ast
Call()
  callee=FieldAccess(field=map)
    target=Ident(name="p")
    typeArgs=SimpleType(name="Int")
  args=Ident(name="f")
```

**A type name takes its arguments directly, and a member may follow**

```metall
List<Int>.new(3)
```

```ast
Call()
  callee=FieldAccess(field=new)
    target=Ident(name="List")
      typeArgs=SimpleType(name="Int")
  args=Int(value=3)
```

**A type member of a module takes its arguments directly**

```metall
io.Buffer<Int>.new(3)
```

```ast
Call()
  callee=FieldAccess(field=new)
    target=FieldAccess(field=Buffer)
      target=Ident(name="io")
      typeArgs=SimpleType(name="Int")
  args=Int(value=3)
```

**Arguments after the separator need a name to belong to**

```metall
f().<Int>
```

```error
test.met:1:5: type arguments must directly follow a name
    f().<Int>
        ^
```

`<` after a lowercase name is a comparison, always: a function's arguments come
after the `.` separator, so nothing has to look past the `<` to know.

**A lowercase operand makes `<` a comparison**

```metall
foo < bar
```

```ast
Binary(op=<)
  lhs=Ident(name="foo")
  rhs=Ident(name="bar")
```

**Comparisons as call arguments are not generics**

```metall
f(a < b, c > d)
```

```ast
Call()
  callee=Ident(name="f")
  args[0]=Binary(op=<)
    lhs=Ident(name="a")
    rhs=Ident(name="b")
  args[1]=Binary(op=>)
    lhs=Ident(name="c")
    rhs=Ident(name="d")
```

**A static access after `<` is a comparison, not a type argument**

```metall
foo < Foo.bar
```

```ast
Binary(op=<)
  lhs=Ident(name="foo")
  rhs=FieldAccess(field=bar)
    target=Ident(name="Foo")
```

**A right shift is not a generic close**

```metall
a >> b
```

```ast
Binary(op=>>)
  lhs=Ident(name="a")
  rhs=Ident(name="b")
```

**A nested type argument list may close on a later line**

```metall
let x Foo<Bar<
    Int
>> = 1
```

```ast
Var(name="x")
  type=SimpleType(name="Foo")
    typeArgs=SimpleType(name="Bar")
      typeArgs=SimpleType(name="Int")
  expr=Int(value=1)
```

**A type argument list may close directly onto the `=`**

```metall
let x Foo<Int>= 1
```

```ast
Var(name="x")
  type=SimpleType(name="Foo")
    typeArgs=SimpleType(name="Int")
  expr=Int(value=1)
```

**A nested type argument list may close directly onto the `=`**

```metall
let x Foo<Bar<Int>>= 1
```

```ast
Var(name="x")
  type=SimpleType(name="Foo")
    typeArgs=SimpleType(name="Bar")
      typeArgs=SimpleType(name="Int")
  expr=Int(value=1)
```

**Constrained type param**

```metall
fun foo<T Showable>(t T) void { }
```

```ast
Fun(name="foo")
  typeParams=TypeParam(name="T")
    constraint=SimpleType(name="Showable")
  params=FunParam(name="t")
    type=SimpleType(name="T")
  returnType=SimpleType(name="void")
  block=Block()
```

A lowercase parameter is a value parameter, and what follows its name is the
value's type. Where a type argument goes, an integer literal or the name of a
value parameter goes too, and an array length is the same thing.

**Value param on a struct, used as an array length**

```metall
struct Digest<size Int> { data [size]U8 }
```

```ast
Struct(name="Digest")
  typeParams=TypeParam(name="size",value=true)
    constraint=SimpleType(name="Int")
  fields=StructField(name="data")
    type=ArrayType()
      len=Ident(name="size")
      type=SimpleType(name="U8")
```

**Value param on a fun, used as an array fill count**

```metall
fun zero<size Int>() [size]U8 { [size of U8(0)] }
```

```ast
Fun(name="zero")
  typeParams=TypeParam(name="size",value=true)
    constraint=SimpleType(name="Int")
  returnType=ArrayType()
    len=Ident(name="size")
    type=SimpleType(name="U8")
  block=Block()
    exprs=ArrayConstruction()
      len=Ident(name="size")
      fill=TypeConstruction()
        target=Ident(name="U8")
        args=Int(value=0)
```

**A value argument is an integer literal**

```metall
let d Digest<32> = Digest<32>(x)
```

```ast
Var(name="d")
  type=SimpleType(name="Digest")
    typeArgs=Int(value=32)
  expr=TypeConstruction()
    target=Ident(name="Digest")
      typeArgs=Int(value=32)
    args=Ident(name="x")
```

**A value argument after the separator**

```metall
zero.<32>()
```

```ast
Call()
  callee=Ident(name="zero")
    typeArgs=Int(value=32)
```

**A value param may have a default**

```metall
struct Ring<T, size Int = 16> { items [size]T }
```

```ast
Struct(name="Ring")
  typeParams[0]=TypeParam(name="T")
  typeParams[1]=TypeParam(name="size",value=true)
    constraint=SimpleType(name="Int")
    default=Int(value=16)
  fields=StructField(name="items")
    type=ArrayType()
      len=Ident(name="size")
      type=SimpleType(name="T")
```

```error:self-host
test.met:1:25: expected `,` or `>`, got `=`
    struct Ring<T, size Int = 16> { items [size]T }
                            ^
```

**A value param is written with its type**

```metall
struct Digest<size> { data [size]U8 }
```

```error
test.met:1:19: unexpected token: expected <type identifier> or &, got >
    struct Digest<size> { data [size]U8 }
                      ^
```

```error:self-host
test.met:1:19: expected a type, got `>`
    struct Digest<size> { data [size]U8 }
                      ^
```

**A negative literal is not a value argument**

```metall
let d Digest<-1> = x
```

```error
test.met:1:14: unexpected token: expected <type identifier> or &, got -
    let d Digest<-1> = x
                 ^
```

```error:self-host
test.met:1:14: expected a type, got `-`
    let d Digest<-1> = x
                 ^
```

**A lowercase name is an argument, never a type**

A value parameter's name stands where an argument or a length does. Written
where a type must be, it is what any lowercase name would be there.

```metall
fun f<size Int>(x size) void {}
```

```error
test.met:1:19: unexpected token: expected <type identifier> or &, got <identifier>
    fun f<size Int>(x size) void {}
                      ^^^^
test.met:1:17: expected type, got <identifier>
    fun f<size Int>(x size) void {}
                    ^
```

```error:self-host
test.met:1:19: expected a type, got an identifier
    fun f<size Int>(x size) void {}
                      ^^^^
```

**A struct's type parameter cannot take type parameters of its own**

```metall
struct Foo<T<A>> {}
```

```error
test.met:1:13: unexpected token: expected ,, got <
    struct Foo<T<A>> {}
                ^
```

```error:self-host
test.met:1:13: expected `,` or `>`, got `<`
    struct Foo<T<A>> {}
                ^
```

**A fun's type parameter cannot take type parameters of its own**

```metall
fun foo<T<A>>() void {}
```

```error
test.met:1:10: unexpected token: expected ,, got <
    fun foo<T<A>>() void {}
             ^
```

```error:self-host
test.met:1:10: expected `,` or `>`, got `<`
    fun foo<T<A>>() void {}
             ^
```

**A struct's type parameter list cannot be empty**

```metall
struct Foo<> {}
```

```error
test.met:1:11: empty type parameter list
    struct Foo<> {}
              ^^
```

**A fun's type parameter list cannot be empty**

```metall
fun foo<>() void {}
```

```error
test.met:1:8: empty type parameter list
    fun foo<>() void {}
           ^^
```

**A construction's type argument list cannot be empty**

```metall
{ struct Foo<T> { value T } Foo<>(42) }
```

```error
test.met:1:32: empty type argument list
    { struct Foo<T> { value T } Foo<>(42) }
                                   ^^
```

**A field type's argument list cannot be empty**

```metall
struct Foo<T> { value Foo<> }
```

```error
test.met:1:26: empty type argument list
    struct Foo<T> { value Foo<> }
                             ^^
```

**Default type param**

```metall
struct Foo<T = Int> { value T }
```

```ast
Struct(name="Foo")
  typeParams=TypeParam(name="T")
    default=SimpleType(name="Int")
  fields=StructField(name="value")
    type=SimpleType(name="T")
```

```error:self-host
test.met:1:14: expected `,` or `>`, got `=`
    struct Foo<T = Int> { value T }
                 ^
```

**Default type param with constraint**

```metall
fun foo<T Showable = Str>(t T) void { }
```

```ast
Fun(name="foo")
  typeParams=TypeParam(name="T")
    constraint=SimpleType(name="Showable")
    default=SimpleType(name="Str")
  params=FunParam(name="t")
    type=SimpleType(name="T")
  returnType=SimpleType(name="void")
  block=Block()
```

```error:self-host
test.met:1:20: expected `,` or `>`, got `=`
    fun foo<T Showable = Str>(t T) void { }
                       ^
```

**Constrained type param with path**

```metall
fun foo<T lib.Showable>(t T) void { }
```

```ast
Fun(name="foo")
  typeParams=TypeParam(name="T")
    constraint=QualifiedType(module="lib",name="Showable")
  params=FunParam(name="t")
    type=SimpleType(name="T")
  returnType=SimpleType(name="void")
  block=Block()
```

**An associated type projects off the type that fixes it**

`T.Item` in a signature reads the associated type the constraint on `T`
declares, and a chain projects one segment at a time.

```metall
fun first<T Source>(s T) T.Item { s.get() }
```

```ast
Fun(name="first")
  typeParams=TypeParam(name="T")
    constraint=SimpleType(name="Source")
  params=FunParam(name="s")
    type=SimpleType(name="T")
  returnType=TypeProjection(name="Item")
    base=SimpleType(name="T")
  block=Block()
    exprs=Call()
      callee=FieldAccess(field=get)
        target=Ident(name="s")
```

**Multiple type params with partial defaults**

```metall
struct Pair<A, B = Int> { a A b B }
```

```ast
Struct(name="Pair")
  typeParams[0]=TypeParam(name="A")
  typeParams[1]=TypeParam(name="B")
    default=SimpleType(name="Int")
  fields[0]=StructField(name="a")
    type=SimpleType(name="A")
  fields[1]=StructField(name="b")
    type=SimpleType(name="B")
```

```error:self-host
test.met:1:18: expected `,` or `>`, got `=`
    struct Pair<A, B = Int> { a A b B }
                     ^
```

**Type parameters with defaults must come last**

```metall
struct Foo<T = Int, U> { a T b U }
```

```error
test.met:1:21: type parameters with defaults must be last
    struct Foo<T = Int, U> { a T b U }
                        ^
```

```error:self-host
test.met:1:14: expected `,` or `>`, got `=`
    struct Foo<T = Int, U> { a T b U }
                 ^
```

**Option and Result type sugar**

```metall
fun foo(a ?Int, b !Int, c ?&Int, d !&mut Int, e ?[]Int, f !?Int) void { 1 }
```

```ast
Fun(name="foo")
  params[0]=FunParam(name="a")
    type=OptionType()
      elem=SimpleType(name="Int")
  params[1]=FunParam(name="b")
    type=ResultType()
      elem=SimpleType(name="Int")
  params[2]=FunParam(name="c")
    type=OptionType()
      elem=RefType()
        type=SimpleType(name="Int")
  params[3]=FunParam(name="d")
    type=ResultType()
      elem=RefType(mut=true)
        type=SimpleType(name="Int")
  params[4]=FunParam(name="e")
    type=OptionType()
      elem=SliceType()
        type=SimpleType(name="Int")
  params[5]=FunParam(name="f")
    type=ResultType()
      elem=OptionType()
        elem=SimpleType(name="Int")
  returnType=SimpleType(name="void")
  block=Block()
    exprs=Int(value=1)
```

## Shapes

**A shape declares funs, not fields**

```metall
shape Foo { name Str }
```

```error
test.met:1:13: unexpected token: expected <fun>, got <identifier>
    shape Foo { name Str }
                ^^^^
```

```error:self-host
test.met:1:13: expected `fun` or `}`, got an identifier
    shape Foo { name Str }
                ^^^^
```

**Shape with fun**

```metall
shape Foo { fun Foo.bar(f Foo) Str }
```

```ast
Shape(name="Foo")
  funs=FunDecl(owner="Foo",name="bar")
    params=FunParam(name="f")
      type=SimpleType(name="Foo")
    returnType=SimpleType(name="Str")
```

**Pub shape with pub fun**

```metall module
pub shape Foo { fun Foo.bar(f Foo) Str pub fun Foo.baz(f Foo) Int }
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Shape(name="Foo",pub=true)
    funs[0]=FunDecl(owner="Foo",name="bar")
      params=FunParam(name="f")
        type=SimpleType(name="Foo")
      returnType=SimpleType(name="Str")
    funs[1]=FunDecl(owner="Foo",name="baz",pub=true)
      params=FunParam(name="f")
        type=SimpleType(name="Foo")
      returnType=SimpleType(name="Int")
```

**Pub union**

```metall module
pub union Foo = Str | Int
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Union(name="Foo",pub=true)
    variants[0]=SimpleType(name="Str")
    variants[1]=SimpleType(name="Int")
```

## Unions

**Union**

```metall
union Foo = Str | Int
```

```ast
Union(name="Foo")
  variants[0]=SimpleType(name="Str")
  variants[1]=SimpleType(name="Int")
```

**Union three variants**

```metall
union Foo = Str | Int | Bool
```

```ast
Union(name="Foo")
  variants[0]=SimpleType(name="Str")
  variants[1]=SimpleType(name="Int")
  variants[2]=SimpleType(name="Bool")
```

**Union with a leading pipe**

A leading `|` is optional, so multi-line variant lists read cleanly.

```metall
union Foo =
    | Str
    | Int
    | Bool
```

```ast
Union(name="Foo")
  variants[0]=SimpleType(name="Str")
  variants[1]=SimpleType(name="Int")
  variants[2]=SimpleType(name="Bool")
```

**Generic union**

```metall
union Maybe<T> = T | None
```

```ast
Union(name="Maybe")
  typeParams=TypeParam(name="T")
  variants[0]=SimpleType(name="T")
  variants[1]=SimpleType(name="None")
```

**Generic union with type args**

```metall
union Foo<T> = Str | Bar<T> | Int
```

```ast
Union(name="Foo")
  typeParams=TypeParam(name="T")
  variants[0]=SimpleType(name="Str")
  variants[1]=SimpleType(name="Bar")
    typeArgs=SimpleType(name="T")
  variants[2]=SimpleType(name="Int")
```

**Union with ref variant**

```metall
union Foo = &Str | Int
```

```ast
Union(name="Foo")
  variants[0]=RefType()
    type=SimpleType(name="Str")
  variants[1]=SimpleType(name="Int")
```

**Union with slice variant**

```metall
union Foo = []Int | Str
```

```ast
Union(name="Foo")
  variants[0]=SliceType()
    type=SimpleType(name="Int")
  variants[1]=SimpleType(name="Str")
```

**A union needs at least two variants**

```metall
union Foo = Str
```

```error
test.met:1:13: union requires at least 2 variants
    union Foo = Str
                ^^^
```

## Enums

**Closed enum, tags left implicit**

```metall
enum Ordering U8 = less | equal | greater
```

```ast
Enum(name="Ordering")
  backing=SimpleType(name="U8")
  variants[0]=EnumVariant(name="less")
  variants[1]=EnumVariant(name="equal")
  variants[2]=EnumVariant(name="greater")
```

**Closed enum with a leading pipe**

```metall
enum Ordering U8 =
    | less
    | equal
    | greater
```

```ast
Enum(name="Ordering")
  backing=SimpleType(name="U8")
  variants[0]=EnumVariant(name="less")
  variants[1]=EnumVariant(name="equal")
  variants[2]=EnumVariant(name="greater")
```

**An `=` on an enum must be followed by at least one variant**

```metall
enum Empty U8 =
```

```error
test.met:1:15: enum Empty: expected at least one variant after '='
    enum Empty U8 =
                  ^
```

**Closed enum, explicit and negative tags**

```metall
enum Temp I8 = cold = -1 | mild = 0 | hot = 1
```

```ast
Enum(name="Temp")
  backing=SimpleType(name="I8")
  variants[0]=EnumVariant(name="cold")
    tag=Int(value=-1)
  variants[1]=EnumVariant(name="mild")
    tag=Int(value=0)
  variants[2]=EnumVariant(name="hot")
    tag=Int(value=1)
```

**Open root, no body**

```metall
enum AppErr U32
```

```ast
Enum(name="AppErr",open=true)
  backing=SimpleType(name="U32")
```

**Open root with associated-data schema**

```metall
enum AppErr(posix_code ?I32) U32
```

```ast
Enum(name="AppErr",open=true)
  backing=SimpleType(name="U32")
  params=FunParam(name="posix_code")
    type=OptionType()
      elem=SimpleType(name="I32")
```

**Closed subset of an open root**

```metall
enum IOErr AppErr = file_not_found(2) | broken_pipe(32)
```

```ast
Enum(name="IOErr")
  backing=SimpleType(name="AppErr")
  variants[0]=EnumVariant(name="file_not_found")
    args=Int(value=2)
  variants[1]=EnumVariant(name="broken_pipe")
    args=Int(value=32)
```

**Associated data with tag**

```metall
enum Color(name Str, rgb U32) U8 = red("Red", 0xff0000) = 1 | green("Green", 0x00ff00) = 2
```

```ast
Enum(name="Color")
  backing=SimpleType(name="U8")
  params[0]=FunParam(name="name")
    type=SimpleType(name="Str")
  params[1]=FunParam(name="rgb")
    type=SimpleType(name="U32")
  variants[0]=EnumVariant(name="red")
    args[0]=String(value="Red")
    args[1]=Int(value=16711680)
    tag=Int(value=1)
  variants[1]=EnumVariant(name="green")
    args[0]=String(value="Green")
    args[1]=Int(value=65280)
    tag=Int(value=2)
```

**Associated data with named values**

```metall
enum Color(name Str, rgb U32) U8 = red(rgb = 0xff0000, name = "Red")
```

```ast
Enum(name="Color")
  backing=SimpleType(name="U8")
  params[0]=FunParam(name="name")
    type=SimpleType(name="Str")
  params[1]=FunParam(name="rgb")
    type=SimpleType(name="U32")
  variants=EnumVariant(name="red",args[0].name="rgb",args[1].name="name")
    args[0]=Int(value=16711680)
    args[1]=String(value="Red")
```

**An enum cannot be generic**

```metall module
enum Bad<T> U8 = a | b
```

```error
test.met:1:9: enums cannot be generic
    enum Bad<T> U8 = a | b
            ^
test.met:1:9: unexpected token: <
    enum Bad<T> U8 = a | b
            ^
```

**Only `pub` may precede an enum**

```metall module
sync enum E U8 = a | b
```

```error
test.met:1:1: unexpected token: expected <enum>, got <sync>
    sync enum E U8 = a | b
    ^^^^
```

```error:self-host
test.met:1:1: `sync` cannot stand in front of `enum`
    sync enum E U8 = a | b
    ^^^^
```

## Match

**Match with else**

```metall
match x { case Int: 1 else: 2 }
```

```ast
Match(arms=1,arm[0].pattern=n2:SimpleType)
  expr=Ident(name="x")
  arm[0].body=Block()
    exprs=Int(value=1)
  else.body=Block()
    exprs=Int(value=2)
```

**Match with binding**

```metall
match x { case Int n: n case Str s: s }
```

```ast
Match(arms=2,arm[0].pattern=n2:SimpleType,arm[0].binding=n,arm[1].pattern=n5:SimpleType,arm[1].binding=s)
  expr=Ident(name="x")
  arm[0].body=Block()
    exprs=Ident(name="n")
  arm[1].body=Block()
    exprs=Ident(name="s")
```

**Match with guard**

```metall
match x { case Int n if n > 0: n case Int: 0 }
```

```ast
Match(arms=2,arm[0].pattern=n2:SimpleType,arm[0].binding=n,arm[1].pattern=n8:SimpleType)
  expr=Ident(name="x")
  arm[0].guard=Binary(op=>)
    lhs=Ident(name="n")
    rhs=Int(value=0)
  arm[0].body=Block()
    exprs=Ident(name="n")
  arm[1].body=Block()
    exprs=Int(value=0)
```

**Match with enum variant and subset patterns**

```metall
match e { case Color.red: 1 case IOErr io: 2 else: 3 }
```

```ast
Match(arms=2,arm[0].pattern=n3:VariantPattern,arm[1].pattern=n6:SimpleType,arm[1].binding=io)
  expr=Ident(name="e")
  arm[0].body=Block()
    exprs=Int(value=1)
  arm[1].body=Block()
    exprs=Int(value=2)
  else.body=Block()
    exprs=Int(value=3)
```

**Match or-pattern**

```metall
match c {
    case Color.red or Color.green: 1
    case Color.blue: 2
}
```

```ast
Match(arms=2,arm[0].pattern=n3:VariantPattern,arm[0].pattern.or[0]=n5:VariantPattern,arm[1].pattern=n9:VariantPattern)
  expr=Ident(name="c")
  arm[0].body=Block()
    exprs=Int(value=1)
  arm[1].body=Block()
    exprs=Int(value=2)
```

**Match guard cannot combine with an or-pattern**

```metall
match c {
    case Color.red or Color.green if true: 1
    else: 2
}
```

```error
test.met:2:38: a guard cannot be combined with an or-pattern
    match c {
        case Color.red or Color.green if true: 1
                                         ^^^^
        else: 2
```

**A match else arm cannot have a guard**

```metall
match x { case Int: 1 else if true: 2 }
```

```error
test.met:1:31: else arm cannot have a guard condition
    match x { case Int: 1 else if true: 2 }
                                  ^^^^
```

## When With A Subject

**The token behind `when` says which form it is**

`{` opens the list of conditions. Anything else is a subject, and each arm
lists the values it takes.

```metall
when x { case 1: 1 case "a" or "b": 2 case -1: 3 else: 4 }
```

```ast
ValueWhen(arms=3)
  subject=Ident(name="x")
  arm[0].pattern=ValuePattern()
    lo=Int(value=1)
  arm[0].body=Block()
    exprs=Int(value=1)
  arm[1].pattern=ValuePattern()
    lo=String(value="a")
  arm[1].pattern.or[0]=ValuePattern()
    lo=String(value="b")
  arm[1].body=Block()
    exprs=Int(value=2)
  arm[2].pattern=ValuePattern()
    lo=Int(value=-1)
  arm[2].body=Block()
    exprs=Int(value=3)
  else=Block()
    exprs=Int(value=4)
```

**A pattern may be a range**

`or` separates the patterns, so each range ends before it.

```metall
when c {
    case 'a'..='z' or '0'..'9': 1
    else: 2
}
```

```ast
ValueWhen(arms=1)
  subject=Ident(name="c")
  arm[0].pattern=ValuePattern(inclusive=true)
    lo=RuneLiteral(value='a'(97))
    hi=RuneLiteral(value='z'(122))
  arm[0].pattern.or[0]=ValuePattern(inclusive=false)
    lo=RuneLiteral(value='0'(48))
    hi=RuneLiteral(value='9'(57))
  arm[0].body=Block()
    exprs=Int(value=1)
  else=Block()
    exprs=Int(value=2)
```

**A pattern is an expression like any other**

No arm binds a name, so `&` is the operator here and brackets are an array.

```metall
when x { case 1 << 4: 1 case Limits.max & mask: 2 case [1, 2] or [3][..]: 3 else: 4 }
```

```ast
ValueWhen(arms=3)
  subject=Ident(name="x")
  arm[0].pattern=ValuePattern()
    lo=Binary(op=<<)
      lhs=Int(value=1)
      rhs=Int(value=4)
  arm[0].body=Block()
    exprs=Int(value=1)
  arm[1].pattern=ValuePattern()
    lo=Binary(op=&)
      lhs=FieldAccess(field=max)
        target=Ident(name="Limits")
      rhs=Ident(name="mask")
  arm[1].body=Block()
    exprs=Int(value=2)
  arm[2].pattern=ValuePattern()
    lo=ArrayLiteral(len=2)
      first=Int(value=1)
  arm[2].pattern.or[0]=ValuePattern()
    lo=SubSlice()
      target=ArrayLiteral(len=1)
        first=Int(value=3)
      range=Range(inclusive=false)
  arm[2].body=Block()
    exprs=Int(value=3)
  else=Block()
    exprs=Int(value=4)
```

**An arm may have a guard**

```metall
when n { case 3 if n > 100: 1 case 3: 2 else: 0 }
```

```ast
ValueWhen(arms=2)
  subject=Ident(name="n")
  arm[0].pattern=ValuePattern()
    lo=Int(value=3)
  arm[0].guard=Binary(op=>)
    lhs=Ident(name="n")
    rhs=Int(value=100)
  arm[0].body=Block()
    exprs=Int(value=1)
  arm[1].pattern=ValuePattern()
    lo=Int(value=3)
  arm[1].body=Block()
    exprs=Int(value=2)
  else=Block()
    exprs=Int(value=0)
```

**A `when` with a subject needs a case**

```metall
when x { else: 1 }
```

```error
test.met:1:1: when requires at least one case
    when x { else: 1 }
    ^^^^
```

**An arm of a `when` binds no name**

```metall
when x { case 1 one: 1 else: 2 }
```

```error
test.met:1:17: unexpected token: expected :, got <identifier>
    when x { case 1 one: 1 else: 2 }
                    ^^^
```

```error:self-host
test.met:1:17: expected `:`, got an identifier
    when x { case 1 one: 1 else: 2 }
                    ^^^
```

## Imports And Paths

**Use simple path**

```metall module
use foo.bar
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Import(path=foo::bar)
```

**Use deep path**

```metall module
use foo.bar.baz
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Import(path=foo::bar::baz)
```

**Use with alias**

```metall module
use b = foo.bar
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Import(alias="b",path=foo::bar)
```

**Use local import**

```metall module
use local.foo.bar
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Import(path=local::foo::bar)
```

**Use local import with alias**

```metall module
use b = local.foo.bar
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Import(alias="b",path=local::foo::bar)
```

**Use symbol import**

```metall module
use foo.bar.Baz
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Import(path=foo::bar::Baz)
```

**Use symbol import with rename**

```metall module
use Vec = foo.bar.List
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Import(alias="Vec",path=foo::bar::List)
```

**Pub re-export**

```metall module
pub use foo.bar.Baz
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=Import(pub=true,path=foo::bar::Baz)
```

**A `use` path cannot carry type arguments**

```metall module
use foo.bar.List<Int>
```

```error
test.met:1:17: unexpected token: <
    use foo.bar.List<Int>
                    ^
```

```error:self-host
test.met:1:17: expected a declaration, got `<`
    use foo.bar.List<Int>
                    ^
```

**Dot expression (module member)**

```metall
math.pow
```

```ast
FieldAccess(field=pow)
  target=Ident(name="math")
```

**Dot expression call**

```metall
math.pow(2, 5)
```

```ast
Call()
  callee=FieldAccess(field=pow)
    target=Ident(name="math")
  args[0]=Int(value=2)
  args[1]=Int(value=5)
```

**Dot expression with type ident**

```metall
lib.Point(1, 2)
```

```ast
TypeConstruction()
  target=FieldAccess(field=Point)
    target=Ident(name="lib")
  args[0]=Int(value=1)
  args[1]=Int(value=2)
```

**Dot type construction with type args**

```metall
lib.Foo<Int>(42)
```

```ast
TypeConstruction()
  target=FieldAccess(field=Foo)
    target=Ident(name="lib")
    typeArgs=SimpleType(name="Int")
  args=Int(value=42)
```

**Dot type construction nested type args**

```metall
lib.Foo<Bar<Int>>(42)
```

```ast
TypeConstruction()
  target=FieldAccess(field=Foo)
    target=Ident(name="lib")
    typeArgs=SimpleType(name="Bar")
      typeArgs=SimpleType(name="Int")
  args=Int(value=42)
```

**Dot call with type args**

```metall
lib.foo.<Int>(42)
```

```ast
Call()
  callee=FieldAccess(field=foo)
    target=Ident(name="lib")
    typeArgs=SimpleType(name="Int")
  args=Int(value=42)
```

**Dot expression in let binding**

```metall
let x = math.pow
```

```ast
Var(name="x")
  expr=FieldAccess(field=pow)
    target=Ident(name="math")
```

**`use` is a module declaration, not an expression**

```metall
use foo.bar
```

```error
test.met:1:1: unexpected token: expected start of an expression, got <use>
    use foo.bar
    ^^^
```

```error:self-host
test.met:1:1: expected an expression, got `use`
    use foo.bar
    ^^^
```

**An `else:` after an if inside an arm belongs to the match**

```metall
match x { case Int: if cond { 1 } else: 2 }
```

```ast
Match(arms=1,arm[0].pattern=n2:SimpleType)
  expr=Ident(name="x")
  arm[0].body=Block()
    exprs=If()
      cond=Ident(name="cond")
      then=Block()
        exprs=Int(value=1)
  else.body=Block()
    exprs=Int(value=2)
```

**An `else v:` after an if inside an arm binds the match's else**

```metall
match x { case Int: if cond { 1 } else v: 2 }
```

```ast
Match(arms=1,arm[0].pattern=n2:SimpleType,else.binding=v)
  expr=Ident(name="x")
  arm[0].body=Block()
    exprs=If()
      cond=Ident(name="cond")
      then=Block()
        exprs=Int(value=1)
  else.body=Block()
    exprs=Int(value=2)
```

## Try

**A bare try holds just its expression**

```metall
try foo()
```

```ast
Try()
  expr=Call()
    callee=Ident(name="foo")
```

**`try ... is` keeps its pattern**

```metall
try foo() is Int
```

```ast
Try()
  expr=Call()
    callee=Ident(name="foo")
  is=SimpleType(name="Int")
```

**`try ... is` takes a whole enum subset, not one variant**

```metall
try foo() is Color.red
```

```error
test.met:1:14: `try ... is` expects a whole enum subset, not a qualified variant
    try foo() is Color.red
                 ^^^^^
```

**A try keeps its else arm and binding**

```metall
try foo() else e { return e }
```

```ast
Try(else.binding=e)
  expr=Call()
    callee=Ident(name="foo")
  else.body=Block()
    exprs=Return()
      expr=Ident(name="e")
```

**A try keeps pattern, else arm, and binding together**

```metall
try foo() is Ok else e { return e }
```

```ast
Try(else.binding=e)
  expr=Call()
    callee=Ident(name="foo")
  is=SimpleType(name="Ok")
  else.body=Block()
    exprs=Return()
      expr=Ident(name="e")
```

**The is and else after `try try` belong to the outer try**

The inner `try` only unwraps. Parentheses give the else to the inner one, as
the next case shows.

```metall
try try lock() is Int else { return false }
```

```ast
Try()
  expr=Try()
    expr=Call()
      callee=Ident(name="lock")
  is=SimpleType(name="Int")
  else.body=Block()
    exprs=Return()
      expr=Bool(value=false)
```

**A parenthesized inner try keeps its own else**

```metall
try (try lock() else { return false })
```

```ast
Try()
  expr=Try()
    expr=Call()
      callee=Ident(name="lock")
    else.body=Block()
      exprs=Return()
        expr=Bool(value=false)
```

**Try inside match arm without else leaves else for match**

```metall
match x { case Int: try foo() else: 0 }
```

```ast
Match(arms=1,arm[0].pattern=n2:SimpleType)
  expr=Ident(name="x")
  arm[0].body=Block()
    exprs=Try()
      expr=Call()
        callee=Ident(name="foo")
  else.body=Block()
    exprs=Int(value=0)
```

**Try inside match arm with else block**

```metall
match x { case Int: try foo() else { 0 } else: 0 }
```

```ast
Match(arms=1,arm[0].pattern=n2:SimpleType)
  expr=Ident(name="x")
  arm[0].body=Block()
    exprs=Try()
      expr=Call()
        callee=Ident(name="foo")
      else.body=Block()
        exprs=Int(value=0)
  else.body=Block()
    exprs=Int(value=0)
```

**Try inside match arm with else binding and block**

```metall
match x { case Int: try foo() else e { e } else: 0 }
```

```ast
Match(arms=1,arm[0].pattern=n2:SimpleType)
  expr=Ident(name="x")
  arm[0].body=Block()
    exprs=Try(else.binding=e)
      expr=Call()
        callee=Ident(name="foo")
      else.body=Block()
        exprs=Ident(name="e")
  else.body=Block()
    exprs=Int(value=0)
```

**Try inside match arm with else binding leaves match else binding**

```metall
match x { case Int: try foo() else y: y }
```

```ast
Match(arms=1,arm[0].pattern=n2:SimpleType,else.binding=y)
  expr=Ident(name="x")
  arm[0].body=Block()
    exprs=Try()
      expr=Call()
        callee=Ident(name="foo")
  else.body=Block()
    exprs=Ident(name="y")
```

**Defer block**

defer is a statement, valid only as a block element, not in expression position.

```metall
{ defer { 1 } }
```

```ast
Block()
  exprs=Defer()
    block=Block()
      exprs=Int(value=1)
```

**defer cannot appear in expression position**

```metall
defer { 1 }
```

```error
test.met:1:1: defer may only be used as a statement, not inside an expression
    defer { 1 }
    ^^^^^
```

```error:self-host
test.met:1:1: `defer` cannot be a value
    defer { 1 }
    ^^^^^
```

## Extern Functions

**Extern function declaration**

```metall module
extern fun foo(x Int) Int
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=FunDecl(name="foo")
    params=FunParam(name="x")
      type=SimpleType(name="Int")
    returnType=SimpleType(name="Int")
```

**Extern function with link name**

```metall module
extern("chdir") fun my_chdir(path Int) Int
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=FunDecl(name="my_chdir",externName="chdir")
    params=FunParam(name="path")
      type=SimpleType(name="Int")
    returnType=SimpleType(name="Int")
```

**`...` in an extern stands where C's declaration has it**

C declares `int fcntl(int fd, int cmd, ...)`. The parameters after `...` are
the ones this declaration passes in C's variadic part, and a declaration with
nothing after `...` passes none there. Where the `...` stands is all the parser
keeps of it.

```metall module
extern fun fcntl(fd I32, cmd I32, ... flags I32) I32
extern("fcntl") fun fcntl_get(fd I32, cmd I32, ...) I32
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls[0]=FunDecl(name="fcntl",variadic=2)
    params[0]=FunParam(name="fd")
      type=SimpleType(name="I32")
    params[1]=FunParam(name="cmd")
      type=SimpleType(name="I32")
    params[2]=FunParam(name="flags")
      type=SimpleType(name="I32")
    returnType=SimpleType(name="I32")
  decls[1]=FunDecl(name="fcntl_get",externName="fcntl",variadic=2)
    params[0]=FunParam(name="fd")
      type=SimpleType(name="I32")
    params[1]=FunParam(name="cmd")
      type=SimpleType(name="I32")
    returnType=SimpleType(name="I32")
```

**A function that is not extern cannot take `...`**

`...` says how C receives the parameters after it. A Metall function is not
called by C's rules, so there is nothing for it to say there.

```metall module
fun sum(first Int, ...) Int { first }
```

```error
test.met:1:5: a function that is not extern cannot take `...`
    fun sum(first Int, ...) Int { first }
        ^^^
```

**The data of an enum variant cannot take `...`**

The list after an enum's name looks like a parameter list, but it names the
fields each variant holds. A field needs a name and a type, so `...` is not
one, and the message speaks of the enum.

```metall module
enum Color(name Str, ...) U8 = red("Red")
```

```error
test.met:1:6: the data of an enum variant cannot take `...`
    enum Color(name Str, ...) U8 = red("Red")
         ^^^^^
```

**A parameter list cannot take `...` twice**

```metall module
extern fun printf(format I32, ... a I32, ... b I32) I32
```

```error
test.met:1:42: a parameter list cannot take `...` twice
    extern fun printf(format I32, ... a I32, ... b I32) I32
                                             ^^^
```

**`...` is not followed by a comma**

The parameters C passes in its variadic part follow `...` directly.

```metall module
extern fun fcntl(fd I32, cmd I32, ..., flags I32) I32
```

```error
test.met:1:38: unexpected token: ,
    extern fun fcntl(fd I32, cmd I32, ..., flags I32) I32
                                         ^
test.met:1:38: unexpected token: ,
    extern fun fcntl(fd I32, cmd I32, ..., flags I32) I32
                                         ^
```

```error:self-host
test.met:1:38: expected the name of a parameter or `)`, got `,`
    extern fun fcntl(fd I32, cmd I32, ..., flags I32) I32
                                         ^
```

## Error Recovery

**A statement cannot start with `=`**

```metall
=
```

```error
test.met:1:1: unexpected token: expected start of an expression, got =
    =
    ^
```

```error:self-host
test.met:1:1: expected an expression, got `=`
    =
    ^
```

**return must be followed by an expression**

```metall
{ return }
```

```error
test.met:1:10: unexpected token: expected start of an expression, got }
    { return }
             ^
```

```error:self-host
test.met:1:10: expected an expression, got `}`
    { return }
             ^
```

**A method declaration needs a name after the dot**

```metall
fun Foo.() void {}
```

```error
test.met:1:9: unexpected token: expected <identifier>, got (
    fun Foo.() void {}
            ^
```

```error:self-host
test.met:1:9: expected an identifier, got `(`
    fun Foo.() void {}
            ^
```

## Module Constants

**Module-level let bindings**

```metall module
struct Foo { one Int two Str }
let a = 42
let b = Foo(1, "hello")
let c = [1, 2, 3]
fun main() void {}
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls[0]=Struct(name="Foo")
    fields[0]=StructField(name="one")
      type=SimpleType(name="Int")
    fields[1]=StructField(name="two")
      type=SimpleType(name="Str")
  decls[1]=Var(name="a")
    expr=Int(value=42)
  decls[2]=Var(name="b")
    expr=TypeConstruction()
      target=Ident(name="Foo")
      args[0]=Int(value=1)
      args[1]=String(value="hello")
  decls[3]=Var(name="c")
    expr=ArrayLiteral(len=3)
      first=Int(value=1)
  decls[4]=Fun(name="main")
    returnType=SimpleType(name="void")
    block=Block()
```

**A module-level binding cannot be mut**

```metall module
mut x = 123
```

```error
test.met:1:1: unexpected token: <mut>
    mut x = 123
    ^^^
```

```error:self-host
test.met:1:1: expected a declaration, got `mut`
    mut x = 123
    ^^^
```

**noescape parameter**

```metall
fun foo(x noescape &Int) Int { x.* }
```

```ast
Fun(name="foo")
  params=FunParam(name="x",noescape=true)
    type=RefType()
      type=SimpleType(name="Int")
  returnType=SimpleType(name="Int")
  block=Block()
    exprs=Deref()
      expr=Ident(name="x")
```

**noescape in function type**

```metall
fun apply(f fun(noescape &Int) void) void {}
```

```ast
Fun(name="apply")
  params=FunParam(name="f")
    type=FunType(noescape=[true])
      paramTypes=RefType()
        type=SimpleType(name="Int")
      returnType=SimpleType(name="void")
  returnType=SimpleType(name="void")
  block=Block()
```

**noescape return**

```metall
fun foo(x &Int) noescape &Int { x }
```

```ast
Fun(name="foo",noescapeReturn=true)
  params=FunParam(name="x")
    type=RefType()
      type=SimpleType(name="Int")
  returnType=RefType()
    type=SimpleType(name="Int")
  block=Block()
    exprs=Ident(name="x")
```

**noescape return in function type**

```metall
fun apply(f fun() noescape &Int) void {}
```

```ast
Fun(name="apply")
  params=FunParam(name="f")
    type=FunType(noescapeReturn=true)
      returnType=RefType()
        type=SimpleType(name="Int")
  returnType=SimpleType(name="void")
  block=Block()
```

**A parameter may be `nostore`**

```metall
fun fill(dst nostore &mut Box) void {}
```

```ast
Fun(name="fill")
  params=FunParam(name="dst",nostore=true)
    type=RefType(mut=true)
      type=SimpleType(name="Box")
  returnType=SimpleType(name="void")
  block=Block()
```

**A parameter of a fun type may be `nostore`**

Each mark is kept per parameter, so the second parameter stays unmarked.

```metall
fun apply(f fun(nostore &mut Box, &Int) void) void {}
```

```ast
Fun(name="apply")
  params=FunParam(name="f")
    type=FunType(nostore=[true false])
      paramTypes[0]=RefType(mut=true)
        type=SimpleType(name="Box")
      paramTypes[1]=RefType()
        type=SimpleType(name="Int")
      returnType=SimpleType(name="void")
  returnType=SimpleType(name="void")
  block=Block()
```

**A parameter may be `noescape` and `nostore`**

```metall
fun fill(dst noescape nostore &mut Box) void {}
```

```ast
Fun(name="fill")
  params=FunParam(name="dst",noescape=true,nostore=true)
    type=RefType(mut=true)
      type=SimpleType(name="Box")
  returnType=SimpleType(name="void")
  block=Block()
```

**A parameter of a function literal may be `nostore`**

```metall
let f = fun(dst nostore &mut Box) void {}
```

```ast
Var(name="f")
  expr=FunLit()
    params=FunParam(name="dst",nostore=true)
      type=RefType(mut=true)
        type=SimpleType(name="Box")
    returnType=SimpleType(name="void")
    block=Block()
```

**`nostore` cannot be written before `noescape`**

The two marks have one order, `noescape nostore`.

```metall
fun fill(dst nostore noescape &mut Box) void {}
```

```error
test.met:1:22: unexpected token: expected <type identifier> or &, got <noescape>
    fun fill(dst nostore noescape &mut Box) void {}
                         ^^^^^^^^
test.met:1:10: expected type, got <identifier>
    fun fill(dst nostore noescape &mut Box) void {}
             ^^^
```

```error:self-host
test.met:1:22: `noescape` cannot stand behind `nostore`
    fun fill(dst nostore noescape &mut Box) void {}
                         ^^^^^^^^
```

**A result may be `nostore`**

```metall
fun make(x &Int) nostore &Int { x }
```

```ast
Fun(name="make",nostoreReturn=true)
  params=FunParam(name="x")
    type=RefType()
      type=SimpleType(name="Int")
  returnType=RefType()
    type=SimpleType(name="Int")
  block=Block()
    exprs=Ident(name="x")
```

**A result of a fun type may be `nostore`**

```metall
fun build(f fun() nostore &Int) void {}
```

```ast
Fun(name="build")
  params=FunParam(name="f")
    type=FunType(nostoreReturn=true)
      returnType=RefType()
        type=SimpleType(name="Int")
  returnType=SimpleType(name="void")
  block=Block()
```

**A result may be `noescape` and `nostore`**

```metall
fun make(x &Int) noescape nostore &Int { x }
```

```ast
Fun(name="make",noescapeReturn=true,nostoreReturn=true)
  params=FunParam(name="x")
    type=RefType()
      type=SimpleType(name="Int")
  returnType=RefType()
    type=SimpleType(name="Int")
  block=Block()
    exprs=Ident(name="x")
```

**A result of a function literal may be `nostore`**

```metall
let f = fun(x &Int) nostore &Int { x }
```

```ast
Var(name="f")
  expr=FunLit(nostoreReturn=true)
    params=FunParam(name="x")
      type=RefType()
        type=SimpleType(name="Int")
    returnType=RefType()
      type=SimpleType(name="Int")
    block=Block()
      exprs=Ident(name="x")
```

## Conditional Compilation

**simple compile-if at module level**

```metall module
#if os.darwin
fun foo() void {}
#end
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=CompIf()
    cond=FieldAccess(field=darwin)
      target=Ident(name="os")
    body=Fun(name="foo")
      returnType=SimpleType(name="void")
      block=Block()
```

**compile-if with boolean logic**

```metall module
#if os.darwin and not arch.x86_64
let x = 1
#end
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=CompIf()
    cond=Binary(op=and)
      lhs=FieldAccess(field=darwin)
        target=Ident(name="os")
      rhs=Unary(op=not)
        expr=FieldAccess(field=x86_64)
          target=Ident(name="arch")
    body=Var(name="x")
      expr=Int(value=1)
```

**compile-if with or**

```metall module
#if os.darwin or os.linux
let x = 1
#end
```

```ast
Module(fileName="test.met",name="test",main=true)
  decls=CompIf()
    cond=Binary(op=or)
      lhs=FieldAccess(field=darwin)
        target=Ident(name="os")
      rhs=FieldAccess(field=linux)
        target=Ident(name="os")
    body=Var(name="x")
      expr=Int(value=1)
```

**compile-if in block**

```metall
{
  let a = 1
  #if tag.debug
  let b = 2
  #end
  a
}
```

```ast
Block()
  exprs[0]=Var(name="a")
    expr=Int(value=1)
  exprs[1]=CompIf()
    cond=FieldAccess(field=debug)
      target=Ident(name="tag")
    body=Var(name="b")
      expr=Int(value=2)
  exprs[2]=Ident(name="a")
```

**compile-if missing #end**

```metall module
#if os.darwin
let x = 1
```

```error
test.met:2:9: unexpected end of file
    #if os.darwin
    let x = 1
            ^
```

```error:self-host
test.met:2:9: expected `#end`, got the end of the file
    #if os.darwin
    let x = 1
            ^
```
