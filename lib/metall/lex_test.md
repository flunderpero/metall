# Lexer Tests

## Words and symbols

**A function becomes one token per word, symbol and line break**

```metall
fun main() void {
    DebugIntern.print_str("hello")
}
```

```tokens
1:1 kw_fun "fun"
1:5 ident "main"
1:9 lparen "("
1:10 rparen ")"
1:12 ident "void"
1:17 lcurly "{"
1:18 newline "\n    "
2:5 type_ident "DebugIntern"
2:16 dot "."
2:17 ident "print_str"
2:26 lparen "("
2:27 string "hello"
2:34 rparen ")"
2:35 newline "\n"
3:1 rcurly "}"
3:2 eof ""
```

**A name, a type name and an allocator name are different tokens**

```metall
point Point @point
```

```tokens
1:1 ident "point"
1:7 type_ident "Point"
1:13 allocator_ident "@point"
1:19 eof ""
```

**An allocator name with a capital letter behind the `@` is an error**

```metall
@Point
```

```error
test.met:1:1: the name of an allocator must start with `@` and a lowercase letter
    @Point
    ^^^^^^
```

**A `#` with another word than `if` or `end` is an error**

```metall
#else
```

```error
test.met:1:1: unknown directive: #else
    #else
    ^^^^^
```

**A character that starts no token is an error**

```metall
$
```

```error
test.met:1:1: unexpected character: $
    $
    ^
```

**A name with a letter outside of ASCII is an error**

```metall
größe
```

```error
test.met:1:3: a name cannot contain `ö`
    größe
      ^
```

## Numbers

**A `0x` without a digit behind it is an error**

```metall
0x
```

```error
test.met:1:1: expected hex digits after `0x`
    0x
    ^^
```

**A `_` at the end of a number is an error**

```metall
1_000_
```

```error
test.met:1:1: invalid decimal literal: 1_000_
    1_000_
    ^^^^^^
```

**A digit that is too large for the base of its number is an error**

```metall
0b102
```

```error
test.met:1:1: invalid binary literal: 0b102
    0b102
    ^^^^^
```

## Strings and runes

**An escaped quote does not end a string**

```metall
"a\"b"
```

```tokens
1:1 string "a\\\"b"
1:7 eof ""
```

**A string with `#` around its quotes can contain quotes**

```metall
#"a"b"#
```

```tokens
1:1 string "a\"b"
1:8 eof ""
```

**The modifier of a string is not part of its text**

```metall
b"hello"
```

```tokens
1:1 string "hello"
1:9 eof ""
```

**An escaped `'` does not end a rune**

```metall
'\''
```

```tokens
1:1 rune "\\'"
1:5 eof ""
```

**A rune without a character is an error**

```metall
''
```

```error
test.met:1:1: a rune literal cannot be empty
    ''
    ^^
```

**A rune without a closing quote is an error**

```metall
'a
```

```error
test.met:1:1: unterminated rune literal
    'a
    ^^
```

## Format strings

**A format string is split into its texts and its interpolations**

```metall
f"hello {name}"
```

```tokens
1:1 fstring_start "f\""
1:3 fstring_text "hello "
1:9 fexpr_start "{"
1:10 ident "name"
1:14 fexpr_end "}"
1:15 fstring_end "\""
1:16 eof ""
```

**Only `#{` starts an interpolation in a format string with `#`**

```metall
f#"{a} #{b}"#
```

```tokens
1:1 fstring_start "f#\""
1:4 fstring_text "{a} "
1:8 fexpr_start "#{"
1:10 ident "b"
1:11 fexpr_end "}"
1:12 fstring_end "\"#"
1:14 eof ""
```

**A string in an interpolation does not end the format string**

```metall
f"{"a"}"
```

```tokens
1:1 fstring_start "f\""
1:3 fexpr_start "{"
1:4 string "a"
1:7 fexpr_end "}"
1:8 fstring_end "\""
1:9 eof ""
```

**A `}` that closes a block in an interpolation does not end the interpolation**

```metall
f"{ {a} }"
```

```tokens
1:1 fstring_start "f\""
1:3 fexpr_start "{"
1:5 lcurly "{"
1:6 ident "a"
1:7 rcurly "}"
1:9 fexpr_end "}"
1:10 fstring_end "\""
1:11 eof ""
```

**The brace of a `\u{...}` escape does not start an interpolation**

```metall
f"\u{41}"
```

```tokens
1:1 fstring_start "f\""
1:3 fstring_text "\\u{41}"
1:9 fstring_end "\""
1:10 eof ""
```

**A format string without a closing quote is an error**

```metall
f"hello {name}
```

```error
test.met:1:1: unterminated string literal
    f"hello {name}
    ^^^^^^^^^^^^^^
```

**An interpolation without a closing brace is an error**

```metall
f"hello {name
```

```error
test.met:1:1: unterminated string literal
    f"hello {name
    ^^^^^^^^^^^^^
```

## Comments and line breaks

**Line breaks and the comments between them are one token**

```metall
a -- one line

--- two
    lines ---
b
```

```tokens
1:1 ident "a"
1:2 newline " -- one line\n\n--- two\n    lines ---\n"
5:1 ident "b"
5:2 eof ""
```

**Four dashes start a comment that ends with the line**

```metall
a
----
b
```

```tokens
1:1 ident "a"
1:2 newline "\n----\n"
3:1 ident "b"
3:2 eof ""
```
