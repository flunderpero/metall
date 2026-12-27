# Load Tests

## Imports

**A program without imports has one module**

```metall
let x = 1
```

```syntax
Program()
  modules[0]=Module(name="test")
    file=File(name="test.met")
      decls[0]=LetDecl(name="x")
        value=IntLit(value=1)
```

**An import has the last part of its path as its name**

```metall
use geometry.shapes
```

```module.geometry.shapes
```

```syntax
Program()
  modules[0]=Module(name="geometry.shapes")
    file=File(name="lib/geometry/shapes.met")
  modules[1]=Module(name="test")
    imports[0]=Import(name="shapes",module="geometry.shapes")
    file=File(name="test.met")
```

**Modules with the same last name can be imported under an alias**

```metall
use a.shapes
use other = b.shapes
```

```module.a.shapes
```

```module.b.shapes
```

```syntax
Program()
  modules[0]=Module(name="a.shapes")
    file=File(name="lib/a/shapes.met")
  modules[1]=Module(name="b.shapes")
    file=File(name="lib/b/shapes.met")
  modules[2]=Module(name="test")
    imports[0]=Import(name="shapes",module="a.shapes")
    imports[1]=Import(name="other",module="b.shapes")
    file=File(name="test.met")
```

**An import can name a type of a module**

```metall
use shapes.Point
```

```module.shapes
pub struct Point {}
```

```syntax
Program()
  modules[0]=Module(name="shapes")
    file=File(name="lib/shapes.met")
      decls[0]=StructDecl(name="Point",pub=true)
  modules[1]=Module(name="test")
    imports[0]=Import(name="Point",module="shapes",symbol="Point")
    file=File(name="test.met")
```

**A `pub use` makes the imported name public**

```metall
pub use shapes.Point
```

```module.shapes
pub struct Point {}
```

```syntax
Program()
  modules[0]=Module(name="shapes")
    file=File(name="lib/shapes.met")
      decls[0]=StructDecl(name="Point",pub=true)
  modules[1]=Module(name="test")
    imports[0]=Import(name="Point",module="shapes",symbol="Point",pub=true)
    file=File(name="test.met")
```

**A second import of the same module is an error**

```metall
use shapes
use other = shapes
```

```module.shapes
```

```error
test.met:2:1: duplicate import: shapes
    use shapes
    use other = shapes
    ^^^^^^^^^^^^^^^^^^
```

**Two imports with the same name are an error**

```metall
use a.shapes
use b.shapes
```

```module.a.shapes
```

```module.b.shapes
```

```error
test.met:2:1: import name `shapes` already used
    use a.shapes
    use b.shapes
    ^^^^^^^^^^^^
```

## Files

**A `local` module lies beside the file of the program**

```metall
use local.shapes
```

```module.local.shapes
```

```syntax
Program()
  modules[0]=Module(name="shapes")
    file=File(name="shapes.met")
  modules[1]=Module(name="test")
    imports[0]=Import(name="shapes",module="shapes")
    file=File(name="test.met")
```

**A module can lie in a folder that has no module of its own**

`shop/cart/item.met` is the module `local.shop.cart.item`. Neither `shop.met` nor
`shop/cart.met` has to be there.

```metall
use local.shop.cart.item
```

```module.local.shop.cart.item
```

```syntax
Program()
  modules[0]=Module(name="shop.cart.item")
    file=File(name="shop/cart/item.met")
  modules[1]=Module(name="test")
    imports[0]=Import(name="item",module="shop.cart.item")
    file=File(name="test.met")
```

**A module that two others import is loaded once, and in front of them**

```metall
use a
use b
```

```module.a
use shared
```

```module.b
use shared
```

```module.shared
```

```syntax
Program()
  modules[0]=Module(name="shared")
    file=File(name="lib/shared.met")
  modules[1]=Module(name="a")
    imports[0]=Import(name="shared",module="shared")
    file=File(name="lib/a.met")
  modules[2]=Module(name="b")
    imports[0]=Import(name="shared",module="shared")
    file=File(name="lib/b.met")
  modules[3]=Module(name="test")
    imports[0]=Import(name="a",module="a")
    imports[1]=Import(name="b",module="b")
    file=File(name="test.met")
```

**A module that does not exist is an error**

```metall
use std.missing
```

```error
test.met:1:1: module not found: std.missing
    use std.missing
    ^^^^^^^^^^^^^^^
```

**A module name with an upper case letter is an error**

```metall
use local.Shapes
```

```module.local.Shapes
```

```error
test.met:1:1: a module name cannot have an upper case letter: local.Shapes
    use local.Shapes
    ^^^^^^^^^^^^^^^^
```

**A file with an upper case letter in its name is not found under the name without it**

```metall
use local.shapes
```

```module.local.Shapes
```

```error
test.met:1:1: module not found: local.shapes
    use local.shapes
    ^^^^^^^^^^^^^^^^
```

**Two modules that import each other are an error**

```metall
use a
```

```module.a
use b
```

```module.b
use a
```

```error
lib/b.met:1:1: circular import: a
    use a
    ^^^^^
```

**Two files with the same module name are an error**

```metall
use local.shapes
use other = shapes
```

```module.local.shapes
```

```module.shapes
```

```error
test.met:2:1: ambiguous module name "shapes": shapes.met and lib/shapes.met resolve to it from different roots
    use local.shapes
    use other = shapes
    ^^^^^^^^^^^^^^^^^^
```

**A public function with the name of a module below its own module is an error**

`use local.shop.cart` could mean the function `cart` or the file `shop/cart.met`. The function is
wrong even if nobody writes that line.

```metall
use local.shop
```

```module.local.shop
pub fun cart() Int {
    9
}
```

```module.local.shop.cart
```

```error
shop.met:1:9: `cart` cannot shadow the module local.shop.cart
    pub fun cart() Int {
            ^^^^
        9
```

**A public `let` with the name of a module below its own module is an error**

```metall
use local.shop
```

```module.local.shop
pub let cart = 9
```

```module.local.shop.cart
```

```error
shop.met:1:9: `cart` cannot shadow the module local.shop.cart
    pub let cart = 9
            ^^^^
```

**A private function with the name of a module below its own module is allowed**

No other file can import a private function. So `use local.shop.cart` can only mean the file
`shop/cart.met`.

```metall
use local.shop
```

```module.local.shop
fun cart() Int {
    9
}
```

```module.local.shop.cart
```

```error
```

**A public function that shadows a module is an error in every file along the path of an import**

The import names only `shop/cart/item.met`. Its path goes through `shop.met`, so that file is
checked too.

```metall
use local.shop.cart.item
```

```module.local.shop
pub fun cart() Int {
    9
}
```

```module.local.shop.cart
```

```module.local.shop.cart.item
```

```error
shop.met:1:9: `cart` cannot shadow the module local.shop.cart
    pub fun cart() Int {
            ^^^^
        9
```

**A syntax error in a file along the path of an import is an error**

```metall
use local.shop.cart.item
```

```module.local.shop
struct
```

```module.local.shop.cart.item
```

```error
shop.met:1:1: expected a type name, got the end of the file
    struct
    ^^^^^^
```

**A public function with the name of a folder is allowed**

There is a folder `shop/cart` and no file `shop/cart.met`. A folder is no module, so
`use local.shop.cart` can only mean the function.

```metall
use local.shop
```

```module.local.shop
pub fun cart() Int {
    9
}
```

```module.local.shop.cart.item
```

```error
```

**A syntax error in an imported file is an error in that file**

```metall
use shapes
```

```module.shapes
struct
```

```error
lib/shapes.met:1:1: expected a type name, got the end of the file
    struct
    ^^^^^^
```

**An import of the prelude is an error**

```metall
use prelude.prelude
```

```error
test.met:1:1: cannot import the prelude
    use prelude.prelude
    ^^^^^^^^^^^^^^^^^^^
```

**An import in the prelude is an error**

```metall
let x = 1
```

```module.prelude.prelude_min
use shapes
```

```error
lib/prelude/prelude_min.met:1:1: the prelude cannot import a module
    use shapes
    ^^^^^^^^^^
```
