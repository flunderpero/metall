// Tree-sitter grammar for the Metall programming language.
//
// Usage:
//   tree-sitter generate
//   tree-sitter test
//
// Compile the parser for Neovim:
//   cc -shared -fPIC -O2 -o parser/metall.so src/parser.c -I src

// Bitwise `& ^ |` bind tighter than comparison (Rust/Zig order), and unary
// `not`/`~`/`-` bind tightest, matching the real parser (parser.go).
const PREC = {
  ASSIGN: 1,
  OR: 2,
  AND: 3,
  COMPARE: 4,
  BIT_OR: 5,
  BIT_XOR: 6,
  BIT_AND: 7,
  SHIFT: 8,
  ADD: 9,
  MUL: 10,
  UNARY: 11,
  POSTFIX: 12,
};

module.exports = grammar({
  name: "metall",

  extras: ($) => [/\s/, $.line_comment, $.block_comment],

  word: ($) => $.identifier,

  // String lexing is done by the external scanner (src/scanner.c): it matches
  // sigils without counting and splits f-strings into fragments + interpolations.
  externals: ($) => [
    $.string_prefix,
    $.fstring_prefix,
    $.string_content,
    $.string_suffix,
    $.fstring_start,
    $.string_fragment,
    $.interp_start,
    $.interp_end,
    $.fstring_end,
  ],

  // Two GLR conflicts the grammar cannot resolve without unbounded lookahead:
  //
  // - `function_declaration`/`struct_declaration`/`union_declaration`: a leading
  //   `unsafe` could be the declaration's own modifier, or the start of an
  //   `unsafe_call` that happens to be followed by the declaration. The
  //   distinguishing token never arrives, but tree-sitter can't see that.
  //
  // - `simple_type`: after a bare `TypeId`, a following `.` could continue the
  //   `TypeId.TypeId` associated-type chain or stop the type and start an
  //   enum-variant pattern (`Color.red`). The casing of the next ident decides,
  //   but GLR needs to explore both interpretations.
  conflicts: ($) => [
    [$.function_declaration],
    [$.struct_declaration],
    [$.union_declaration],
    [$.simple_type],
    [$.if_expression],
    [$.try_expression],
    // `a & b >` is ambiguous: reduce `a & b` (bitwise now binds above comparison)
    // for a `>` comparison, or shift for a `>>` right-shift. GLR explores both and
    // static precedence picks the winner.
    [$.binary_expression],
  ],

  rules: {
    source_file: ($) =>
      repeat(choice($.import_declaration, $._declaration)),

    _declaration: ($) =>
      choice(
        $.function_declaration,
        $.extern_function_declaration,
        $.export_declaration,
        $.struct_declaration,
        $.shape_declaration,
        $.union_declaration,
        $.enum_declaration,
        $.let_binding,
        $.compile_if_declaration,
        $.macro_invocation,
      ),

    // A top-level macro call like `mod.macro(args)`. A dedicated rule (rather than
    // reusing call_expression) keeps declarations out of the callee position.
    macro_invocation: ($) =>
      seq(
        field("module", $.identifier),
        repeat1(seq(".", $.identifier)),
        optional(seq(".", field("type_arguments", $.type_arguments))),
        "(",
        field("arguments", optional($.argument_list)),
        ")",
      ),

    // >>> Conditional compilation

    compile_if_declaration: ($) =>
      seq(
        "#",
        token.immediate("if"),
        field("condition", $._compile_condition),
        repeat(choice($.import_declaration, $._declaration)),
        "#",
        token.immediate("end"),
      ),

    compile_if_expression: ($) =>
      seq(
        "#",
        token.immediate("if"),
        field("condition", $._compile_condition),
        repeat($._statement),
        "#",
        token.immediate("end"),
      ),

    _compile_condition: ($) =>
      choice(
        $.compile_condition_flag,
        $.compile_condition_group,
        $.compile_condition_not,
        $.compile_condition_and,
        $.compile_condition_or,
      ),

    compile_condition_group: ($) => seq("(", $._compile_condition, ")"),

    compile_condition_flag: ($) =>
      seq(field("category", $.identifier), ".", field("key", $.identifier)),

    compile_condition_not: ($) =>
      prec(PREC.UNARY, seq("not", field("operand", $._compile_condition))),

    compile_condition_and: ($) =>
      prec.left(
        PREC.AND,
        seq(
          field("left", $._compile_condition),
          "and",
          field("right", $._compile_condition),
        ),
      ),

    compile_condition_or: ($) =>
      prec.left(
        PREC.OR,
        seq(
          field("left", $._compile_condition),
          "or",
          field("right", $._compile_condition),
        ),
      ),

    // >>> Imports

    // `[pub] use a.b.c` imports a whole module or, when the trailing segment is
    // a symbol, that symbol (`pub use` re-exports it). The grammar accepts any
    // dotted path with optionally-capitalized segments; the type checker decides
    // module vs symbol and rejects re-exporting a module.
    import_declaration: ($) =>
      seq(
        optional("pub"),
        "use",
        optional(seq(field("alias", choice($.identifier, $.type_identifier)), "=")),
        field("path", $.import_path),
      ),

    import_path: ($) =>
      seq(
        choice($.identifier, $.type_identifier),
        repeat(seq(".", choice($.identifier, $.type_identifier))),
      ),

    // >>> Comments
    // Line comments: `-- ...`
    // Block comments: `--- ... ---`
    // The line comment regex requires a non-dash char after `--` to avoid
    // consuming `---` which starts a block comment.

    line_comment: (_) => token(seq("--", /[^-]/, /[^\n]*/)),

    block_comment: (_) =>
      token(seq("---", repeat(choice(/[^-]/, /-[^-]/, /--[^-]/)), "---")),

    // >>> Identifiers

    // A leading underscore covers the `_` discard target and compiler builtins
    // like `__errno`.
    identifier: (_) => /[a-z_][a-zA-Z0-9_]*/,

    type_identifier: (_) => /[A-Z][a-zA-Z0-9_]*/,

    allocator_identifier: (_) => /@[a-z][a-zA-Z0-9_]*/,

    // >>> Literals

    integer_literal: (_) =>
      token(
        choice(
          seq("0x", /[0-9a-fA-F]+(_[0-9a-fA-F]+)*/),
          seq("0o", /[0-7]+(_[0-7]+)*/),
          seq("0b", /[01]+(_[01]+)*/),
          /[0-9]+(_[0-9]+)*/,
        ),
      ),

    // Decimal floats only. A digit must follow the `.` so `1.foo` stays a field
    // access and `1..10` stays a range; the dot-less form requires an exponent so
    // a bare integer never reads as a float. Underscores group digits as in
    // integers. Longest-match lexing makes `1.5`/`1e10` win over `integer_literal`.
    float_literal: (_) =>
      token(
        prec(
          1,
          choice(
            seq(
              /[0-9]+(_[0-9]+)*/,
              ".",
              /[0-9]+(_[0-9]+)*/,
              optional(seq(/[eE]/, optional(/[+-]/), /[0-9]+(_[0-9]+)*/)),
            ),
            seq(
              /[0-9]+(_[0-9]+)*/,
              /[eE]/,
              optional(/[+-]/),
              /[0-9]+(_[0-9]+)*/,
            ),
          ),
        ),
      ),

    // A non-f string (incl. sigils) is scanned externally. Its modifiers+sigils
    // (`string_prefix`) and closing sigils (`string_suffix`) are separate tokens
    // so they can be highlighted apart from the `"..."` body.
    string_literal: ($) =>
      seq(
        optional($.string_prefix),
        $.string_content,
        optional($.string_suffix),
      ),

    // An f-string is structured so each `{expr}` interpolation is a real
    // expression node, highlighted as code rather than as part of the string. The
    // delimiters (`fstring_prefix`, `fstring_start`, `interp_start`/`interp_end`,
    // `fstring_end`, `string_suffix`) come from the external scanner.
    format_string: ($) =>
      seq(
        $.fstring_prefix,
        $.fstring_start,
        repeat(choice($.string_fragment, $.interpolation)),
        $.fstring_end,
        optional($.string_suffix),
      ),

    // `{expr}` or `{expr:precision=2, width=5}`. A `:` after the expression
    // begins a format specifier whose entries are parsed like call arguments
    // and dispatched to `.fmt_ext`.
    interpolation: ($) =>
      seq(
        $.interp_start,
        $._expression,
        optional(seq(":", field("format", $.argument_list))),
        $.interp_end,
      ),

    rune_literal: (_) => seq("'", /([^'\\]|\\.)+/, "'"),

    boolean_literal: (_) => choice("true", "false"),

    void: (_) => "void",

    // >>> Generics
    // Type parameters on declarations: fun foo<T Showable, size Int>(...) ...
    // Type arguments on types: Box<Int>, Digest<32>
    // Type arguments on expressions: Box<Int>(...), List<Int>.new(), id.<Int>(...)
    //
    // `<` is also the comparison operator. An argument list only opens where a
    // comparison cannot stand: after a type name, and after the `.` separator of
    // `id.<Int>(x)`. The editor grammar additionally requires the `<` to be glued
    // to what it follows (`Foo<Int>`, `id.<Int>`), so a spaced `a < b` is a
    // comparison without any lookahead. A nested close `Foo<Bar<T>>` is two
    // adjacent `>`, one per level.

    type_parameters: ($) =>
      seq(
        token.immediate("<"),
        $.type_parameter,
        repeat(seq(",", $.type_parameter)),
        ">",
      ),

    // A capitalized name declares a type parameter with an optional constraint
    // (`T Showable`). A lowercase name declares a value parameter, and the type
    // after it is required (`size Int`).
    type_parameter: ($) =>
      seq(
        optional(choice("sync", "unsync")),
        choice(
          seq(
            field("name", $.type_identifier),
            optional(
              field(
                "constraint",
                choice($.simple_type, $.module_qualified_type),
              ),
            ),
          ),
          seq(field("name", $.identifier), field("type", $._type)),
        ),
        optional(seq("=", field("default", $._type_argument))),
      ),

    type_arguments: ($) =>
      seq(
        token.immediate("<"),
        $._type_argument,
        repeat(seq(",", $._type_argument)),
        ">",
      ),

    // A type, or a value: an integer literal or a value parameter's name. An
    // array length takes the same two value forms.
    _type_argument: ($) => choice($._type, $.integer_literal, $.identifier),

    // >>> Types

    _type: ($) =>
      choice(
        $.simple_type,
        $.module_qualified_type,
        $.array_type,
        $.slice_type,
        $.reference_type,
        $.optional_type,
        $.result_type,
        $.function_type,
      ),

    // `?T` is `Option<T>`; `!T` is `Result<T>`.
    optional_type: ($) => seq("?", $._type),

    result_type: ($) => seq("!", $._type),

    // A `sync`/`unsync` function type only appears as a parameter type in
    // practice (`f sync fun() T`), where the parameter modifier captures it, so
    // the function type itself does not carry one.
    function_type: ($) =>
      seq(
        optional(choice("sync", "unsync")),
        "fun",
        "(",
        optional(
          seq(
            seq(optional("noescape"), optional("nostore"), $._type),
            repeat(seq(",", optional("noescape"), optional("nostore"), $._type)),
          ),
        ),
        ")",
        optional("noescape"),
        optional("nostore"),
        field("return_type", $._type),
      ),

    // An optional lowercase prefix is a module qualifier (`map.Map`). A dotted
    // chain of uppercase segments covers nested and associated types (`T.Item`).
    // A `.lowercase` (e.g. an enum variant) stops the chain for the caller.
    // A bare `TypeId` chain (associated types) optionally followed by `<Args>`.
    // A leading lowercase module qualifier lives in the separate
    // `module_qualified_type` rule, which keeps `simple_type` free of the
    // identifier-then-dot prefix that otherwise collides with field_access in
    // expression contexts.
    simple_type: ($) =>
      choice(
        seq(
          $.type_identifier,
          repeat(seq(".", $.type_identifier)),
          optional($.type_arguments),
        ),
        "void",
        "never",
      ),

    module_qualified_type: ($) => seq($.identifier, ".", $.simple_type),

    array_type: ($) =>
      seq("[", choice($.integer_literal, $.identifier), "]", $._type),

    slice_type: ($) => seq("[", "]", optional("mut"), $._type),

    reference_type: ($) => seq("&", optional("mut"), $._type),

    // >>> Function declaration

    function_declaration: ($) =>
      prec.right(
        PREC.POSTFIX + 1,
        seq(
          optional("pub"),
          optional("unsync"),
          optional("unsafe"),
          "fun",
          field("name", $.function_name),
          optional(field("type_parameters", $.type_parameters)),
          "(",
          field("parameters", optional($.parameter_list)),
          ")",
          optional("noescape"),
          optional("nostore"),
          field("return_type", $._type),
          field("body", $.block),
        ),
      ),

    extern_function_declaration: ($) =>
      seq(
        optional("pub"),
        "extern",
        optional(seq("(", field("link_name", $.string_literal), ")")),
        "fun",
        field("name", $.function_name),
        optional(field("type_parameters", $.type_parameters)),
        "(",
        field("parameters", optional($.parameter_list)),
        // `...` stands where C's declaration has it. C receives the
        // parameters after it the way it receives variadic arguments.
        optional(
          seq(
            field("variadic", $.variadic_marker),
            optional(field("variadic_parameters", $.parameter_list)),
          ),
        ),
        ")",
        optional("noescape"),
        optional("nostore"),
        field("return_type", $._type),
      ),

    variadic_marker: (_) => "...",

    // >>> Export declaration
    // `export <c_name> = <target>` exposes a Metall function under an
    // unmangled C symbol.

    export_declaration: ($) =>
      prec.right(
        seq(
          "export",
          field("name", $.identifier),
          "=",
          field("target", $._expression),
        ),
      ),

    function_name: ($) =>
      choice($.identifier, seq($.type_identifier, ".", $.identifier)),

    // The comma between parameters is optional (`a Int, b Str` or `a Int b Str`).
    parameter_list: ($) =>
      seq($.parameter, repeat(seq(optional(","), $.parameter)), optional(",")),

    parameter: ($) =>
      seq(
        field("name", choice($.identifier, $.allocator_identifier)),
        optional("noescape"),
        optional("nostore"),
        field("type", $._type),
        optional(seq("=", field("default", $._value))),
      ),

    // >>> Struct declaration

    struct_declaration: ($) =>
      seq(
        optional("pub"),
        optional("nocopy"),
        optional("unsafe"),
        optional(choice("sync", "unsync")),
        "struct",
        field("name", $.type_identifier),
        optional(field("type_parameters", $.type_parameters)),
        "{",
        repeat($.struct_field),
        "}",
      ),

    struct_field: ($) =>
      seq(
        optional("pub"),
        field("name", choice($.identifier, $.allocator_identifier)),
        field("type", $._type),
      ),

    // >>> Shape declaration

    shape_declaration: ($) =>
      seq(
        optional("pub"),
        "shape",
        field("name", $.type_identifier),
        optional(field("type_parameters", $.type_parameters)),
        "{",
        repeat($.struct_field),
        repeat($.fun_signature),
        "}",
      ),

    fun_signature: ($) =>
      seq(
        optional("pub"),
        "fun",
        field("name", $.function_name),
        optional(field("type_parameters", $.type_parameters)),
        "(",
        field("parameters", optional($.parameter_list)),
        ")",
        optional("noescape"),
        optional("nostore"),
        field("return_type", $._type),
      ),

    // >>> Union declaration

    union_declaration: ($) =>
      seq(
        optional("pub"),
        optional("nocopy"),
        optional("unsafe"),
        optional(choice("sync", "unsync")),
        "union",
        field("name", $.type_identifier),
        optional(field("type_parameters", $.type_parameters)),
        "=",
        optional("|"),
        field("variants", $.union_variants),
      ),

    union_variants: ($) => prec.left(seq($._type, repeat1(seq("|", $._type)))),

    // >>> Enum declaration
    // `enum Name (schema)? Backing (= variant (| variant)*)?`. The backing is an
    // integer type for a standalone/open enum, or an open root's name for a
    // closed subset. No body means an open root.

    enum_declaration: ($) =>
      seq(
        optional("pub"),
        "enum",
        field("name", $.type_identifier),
        optional(field("parameters", $.enum_parameters)),
        field("backing", $._type),
        optional(seq("=", optional("|"), field("variants", $.enum_variants))),
      ),

    enum_parameters: ($) => seq("(", optional($.parameter_list), ")"),

    // A local enum is an expression, and its lowercase variant names are also
    // valid expressions, so the variant list competes with bit-or and the
    // discriminant `=` with assignment. Left recursion with precedence above
    // PREC.BIT_OR / PREC.ASSIGN makes the greedy enum reading win.
    enum_variants: ($) =>
      prec.left(
        PREC.BIT_OR + 1,
        choice($.enum_variant, seq($.enum_variants, "|", $.enum_variant)),
      ),

    enum_variant: ($) =>
      prec(
        PREC.ASSIGN + 1,
        seq(
          field("name", $.identifier),
          // Immediate `(` (no space) marks associated data, mirroring how it is
          // always written and disambiguating from a following grouped expression.
          optional(seq(token.immediate("("), optional($.argument_list), ")")),
          optional(
            seq("=", optional("-"), field("discriminant", $.integer_literal)),
          ),
        ),
      ),

    // >>> Blocks

    block: ($) => seq("{", repeat($._statement), "}"),

    // >>> Statements

    _statement: ($) =>
      choice(
        $._value,
        $.let_binding,
        $.mut_binding,
        $.allocator_binding,
        $.assignment,
      ),

    // >>> Expressions

    // A range binds looser than every operator, so it is no operand. It stands
    // only where a whole value does. An index and a `case` spell their own `..`.
    _value: ($) => choice($._expression, $.range),

    _expression: ($) =>
      choice(
        // Literals and atoms.
        $.integer_literal,
        $.float_literal,
        $.string_literal,
        $.format_string,
        $.rune_literal,
        $.boolean_literal,
        $.void,
        $.identifier,
        $.allocator_identifier,
        $.grouped_expression,
        $.array_literal,
        $.array_construction,
        $.empty_slice,
        $.block,

        // Declarations (can appear inside blocks).
        $.function_declaration,
        $.struct_declaration,
        $.shape_declaration,
        $.union_declaration,
        $.enum_declaration,

        // Type-prefixed expressions.
        $.qualified_name,
        $.type_construction,
        $.instantiation,

        // Operators.
        $.binary_expression,
        $.unary_expression,

        // Postfix.
        $.call_expression,
        $.unsafe_expression,
        $.field_access,
        $.index_expression,
        $.sub_slice,
        $.reference,
        $.dereference,

        // Function literal / closure.
        $.function_literal,

        // Conditional compilation.
        $.compile_if_expression,

        // Control flow.
        $.if_expression,
        $.when_expression,
        $.for_expression,
        $.match_expression,
        $.try_expression,
        $.return_expression,
        $.break_expression,
        $.continue_expression,
        $.defer_expression,
      ),

    // >>> Type-prefixed expressions

    // TypeName.methodName or TypeName<Args>.methodName. Explicit arguments on
    // the method itself go after a `.` separator, see `instantiation`.
    qualified_name: ($) =>
      prec(
        PREC.POSTFIX,
        seq(choice($.type_identifier, $.generic_type), ".", $.identifier),
      ),

    // A type name with its arguments in expression position: `List<Int>`. It is
    // never an expression on its own: `(..)` constructs it, `.new` reads a
    // member, and as a module member it is the field of a field_access.
    generic_type: ($) => seq($.type_identifier, $.type_arguments),

    // TypeName(args...) or TypeName<Args>(args...)
    type_construction: ($) =>
      prec(
        PREC.POSTFIX,
        seq(
          field("type", choice($.type_identifier, $.generic_type)),
          "(",
          field("arguments", optional($.argument_list)),
          ")",
        ),
      ),

    // `.<Args>` hands explicit arguments to the function name on its left:
    // `id.<Int>(x)`, `p.map.<Int>(f)`, or as a value `let f = id.<Int>`. The
    // grammar takes any operand, as `.*` does; the compiler requires a name or
    // member access.
    //
    // A type name is a name too, so it may take its arguments this way:
    // `List.<Int>.new(3)`, `Box.<Int>(x)`. It is no expression on its own, which
    // is why it is named here.
    instantiation: ($) =>
      prec.left(
        PREC.POSTFIX,
        seq(
          field("function", choice($._expression, $.type_identifier)),
          ".",
          field("type_arguments", $.type_arguments),
        ),
      ),

    // >>> Bindings

    let_binding: ($) =>
      prec.right(
        PREC.ASSIGN,
        seq(
          optional("pub"),
          "let",
          field("name", choice($.identifier, $.qualified_name)),
          optional(field("type", $._type)),
          "=",
          field("value", $._value),
        ),
      ),

    mut_binding: ($) =>
      prec.right(
        PREC.ASSIGN,
        seq(
          "mut",
          field("name", $.identifier),
          optional(field("type", $._type)),
          "=",
          field("value", $._value),
        ),
      ),

    allocator_binding: ($) =>
      prec.right(
        PREC.ASSIGN,
        seq(
          "let",
          field("name", $.allocator_identifier),
          "=",
          field("value", $._expression),
        ),
      ),

    // >>> Assignment

    // A plain `=` or a compound assignment like `+=`, `<<=` (sugar for
    // `target = target op value`). The `>>=` operator is a single token: the
    // lexer's longest match keeps a bare `>>` (generic close / right-shift)
    // tokenizing as two `>` since `>>=` only matches the contiguous three chars.
    assignment: ($) =>
      prec.right(
        PREC.ASSIGN,
        seq(
          field("target", $._assignable),
          choice(
            "=",
            "+=",
            "-=",
            "*=",
            "/=",
            "%=",
            "+%=",
            "-%=",
            "*%=",
            "&=",
            "|=",
            "^=",
            "<<=",
            ">>=",
          ),
          field("value", $._value),
        ),
      ),

    _assignable: ($) =>
      choice($.identifier, $.field_access, $.index_expression, $.dereference),

    // >>> Binary expressions

    binary_expression: ($) =>
      choice(
        prec.left(PREC.OR, seq($._expression, "or", $._expression)),
        prec.left(PREC.AND, seq($._expression, "and", $._expression)),
        prec.left(PREC.BIT_OR, seq($._expression, "|", $._expression)),
        prec.left(PREC.BIT_XOR, seq($._expression, "^", $._expression)),
        prec.left(PREC.BIT_AND, seq($._expression, "&", $._expression)),
        prec.left(PREC.COMPARE, seq($._expression, "==", $._expression)),
        prec.left(PREC.COMPARE, seq($._expression, "!=", $._expression)),
        prec.left(PREC.COMPARE, seq($._expression, "<", $._expression)),
        prec.left(PREC.COMPARE, seq($._expression, "<=", $._expression)),
        prec.left(PREC.COMPARE, seq($._expression, ">", $._expression)),
        prec.left(PREC.COMPARE, seq($._expression, ">=", $._expression)),
        prec.left(PREC.SHIFT, seq($._expression, "<<", $._expression)),
        // Right-shift is two adjacent `>` rather than one token, so a nested
        // generic close like `Foo<Bar<T>>` can consume them as two `>`.
        prec.left(
          PREC.SHIFT,
          seq($._expression, ">", token.immediate(">"), $._expression),
        ),
        prec.left(PREC.ADD, seq($._expression, "+", $._expression)),
        prec.left(PREC.ADD, seq($._expression, "-", $._expression)),
        prec.left(PREC.ADD, seq($._expression, "+%", $._expression)),
        prec.left(PREC.ADD, seq($._expression, "-%", $._expression)),
        prec.left(PREC.MUL, seq($._expression, "*", $._expression)),
        prec.left(PREC.MUL, seq($._expression, "/", $._expression)),
        prec.left(PREC.MUL, seq($._expression, "%", $._expression)),
        prec.left(PREC.MUL, seq($._expression, "*%", $._expression)),
      ),

    unary_expression: ($) =>
      choice(
        prec.right(PREC.UNARY, seq("not", $._expression)),
        prec.right(PREC.UNARY, seq("~", $._expression)),
        prec.right(PREC.UNARY, seq("-", $._expression)),
      ),

    // >>> Postfix expressions

    call_expression: ($) =>
      prec(
        PREC.POSTFIX,
        seq(
          field("callee", $._expression),
          "(",
          field("arguments", optional($.argument_list)),
          ")",
        ),
      ),

    // `unsafe foo(args)` or `unsafe [N uninit T]`. A dedicated rule (rather than
    // an optional modifier) keeps `unsafe` attached to exactly one parse, so the
    // grammar stays conflict-free.
    unsafe_expression: ($) =>
      prec.right(
        PREC.UNARY,
        seq("unsafe", choice($.call_expression, $.array_construction)),
      ),

    argument_list: ($) =>
      seq($._argument, repeat(seq(",", $._argument)), optional(",")),

    _argument: ($) => choice($._value, $.named_argument),

    // A `name = value` argument. `=` cannot continue an expression here (it is
    // only assignment, a statement), so the name disambiguates the value.
    named_argument: ($) =>
      seq(field("name", $.identifier), "=", field("value", $._value)),

    field_access: ($) =>
      prec.left(
        PREC.POSTFIX,
        seq(
          field("object", $._expression),
          ".",
          // A type member takes its arguments directly, `io.Buffer<Int>`, as a
          // type name anywhere does.
          field(
            "field",
            choice(
              $.identifier,
              $.type_identifier,
              $.generic_type,
              $.allocator_identifier,
            ),
          ),
        ),
      ),

    index_expression: ($) =>
      prec(
        PREC.POSTFIX,
        seq(
          field("object", $._expression),
          token.immediate("["),
          field("index", $._expression),
          "]",
        ),
      ),

    // `a[lo..hi]`, `a[lo..]`, `a[..hi]`, `a[..]`, `a[lo..=hi]`. Bounds optional.
    sub_slice: ($) =>
      prec(
        PREC.POSTFIX,
        seq(
          field("object", $._expression),
          token.immediate("["),
          optional(field("lo", $._expression)),
          choice("..", "..="),
          optional(field("hi", $._expression)),
          "]",
        ),
      ),

    reference: ($) =>
      prec(PREC.UNARY, seq("&", optional("mut"), $._expression)),

    dereference: ($) => prec.left(PREC.POSTFIX, seq($._expression, ".", "*")),

    // >>> Control flow

    if_expression: ($) =>
      seq(
        "if",
        field("condition", $._expression),
        field("then", $.block),
        optional(seq("else", field("else", $.block))),
      ),

    // `when {` lists conditions. With a subject, each arm lists the constants
    // the subject is compared with.
    when_expression: ($) =>
      choice(
        seq("when", "{", repeat1($.when_case), optional($.when_else), "}"),
        seq(
          "when",
          field("subject", $._expression),
          "{",
          repeat1($.when_value_case),
          optional($.when_else),
          "}",
        ),
      ),

    when_case: ($) =>
      seq("case", field("condition", $._expression), ":", repeat($._statement)),

    when_value_case: ($) =>
      seq(
        "case",
        field("pattern", $.value_pattern),
        repeat(seq("or", field("pattern", $.value_pattern))),
        optional(seq("if", field("guard", $._expression))),
        ":",
        repeat($._statement),
      ),

    // A constant, or a range of them: `case 1:`, `case [1, 2]:`,
    // `case 'a'..='z':`. The precedence of `or` ends the value before one,
    // because `or` separates the patterns of an arm.
    value_pattern: ($) =>
      prec.left(
        PREC.OR,
        seq(
          field("lo", $._expression),
          optional(seq(choice("..", "..="), field("hi", $._expression))),
        ),
      ),

    when_else: ($) => seq("else", ":", repeat($._statement)),

    for_expression: ($) =>
      choice(
        // Unconditional: `for { ... }` — higher precedence so `{` is not
        // parsed as a block expression in condition position.
        prec(1, seq("for", field("body", $.block))),
        seq("for", field("condition", $._expression), field("body", $.block)),
        seq(
          "for",
          optional(seq("&", optional("mut"))),
          field("binding", $.identifier),
          optional(seq(",", field("index", $.identifier))),
          "in",
          field("iterable", $._value),
          field("body", $.block),
        ),
      ),

    // The precedence makes `return a..b` return the range.
    range: ($) =>
      prec.right(
        PREC.ASSIGN,
        seq(
          field("lo", $._expression),
          choice("..", "..="),
          field("hi", $._expression),
        ),
      ),

    // >>> Match expression

    match_expression: ($) =>
      seq(
        "match",
        field("subject", $._expression),
        "{",
        repeat($.match_arm),
        optional($.match_else),
        "}",
      ),

    match_arm: ($) =>
      seq(
        "case",
        field("pattern", $._match_pattern),
        repeat(seq("or", field("pattern", $._match_pattern))),
        // `&x` / `&mut x` binds a reference into the matched value.
        optional(seq(optional(seq("&", optional("mut"))), field("binding", $.identifier))),
        optional(seq("if", field("guard", $._expression))),
        ":",
        repeat($._statement),
      ),

    // A union variant or whole enum subset (a type), or a qualified enum variant
    // like `Color.red`.
    _match_pattern: ($) => choice($._type, $.enum_variant_pattern),

    enum_variant_pattern: ($) =>
      seq(field("type", $._type), ".", field("variant", $.identifier)),

    match_else: ($) =>
      seq(
        "else",
        // `&x` / `&mut x` binds a reference into the matched value.
        optional(seq(optional(seq("&", optional("mut"))), field("binding", $.identifier))),
        ":",
        repeat($._statement),
      ),

    // >>> Try expression

    try_expression: ($) =>
      seq(
        "try",
        field("expr", $._expression),
        optional(seq("is", field("type", $._type))),
        optional(
          seq(
            "else",
            optional(field("binding", $.identifier)),
            field("body", $.block),
          ),
        ),
      ),

    return_expression: ($) =>
      prec.right(PREC.ASSIGN, seq("return", $._value)),

    break_expression: (_) => "break",

    continue_expression: (_) => "continue",

    defer_expression: ($) => seq("defer", field("body", $.block)),

    // >>> Function literal / Closure

    function_literal: ($) =>
      seq(
        "fun",
        optional(field("captures", $.capture_list)),
        "(",
        field("parameters", optional($.function_literal_parameter_list)),
        ")",
        optional(
          seq(optional("noescape"), optional("nostore"), field("return_type", $._type)),
        ),
        field("body", $.block),
      ),

    function_literal_parameter_list: ($) =>
      seq(
        $.function_literal_parameter,
        repeat(seq(",", $.function_literal_parameter)),
      ),

    function_literal_parameter: ($) =>
      seq(
        field("name", choice($.identifier, $.allocator_identifier)),
        optional(
          seq(optional("noescape"), optional("nostore"), field("type", $._type)),
        ),
        optional(seq("=", field("default", $._value))),
      ),

    capture_list: ($) =>
      seq(
        token.immediate("["),
        optional(seq($.capture, repeat(seq(",", $.capture)))),
        "]",
      ),

    capture: ($) =>
      choice(
        field("name", choice($.identifier, $.allocator_identifier)), // by value
        seq("&", field("name", $.identifier)), // by ref
        seq("&", "mut", field("name", $.identifier)), // by mut ref
      ),

    // >>> Array literal

    array_literal: ($) =>
      seq(
        "[",
        $._value,
        repeat(seq(",", $._value)),
        optional(","),
        "]",
      ),

    empty_slice: (_) => seq("[", "]"),

    // `[N of value]` fills a fixed array; `[N uninit Type]` (under an `unsafe`
    // prefix) leaves it uninitialized. The length is an integer literal or a
    // value parameter's name. `of`/`uninit` are contextual keywords: the `word`
    // rule keeps them usable as ordinary identifiers elsewhere.
    array_construction: ($) =>
      seq(
        "[",
        field("length", choice($.integer_literal, $.identifier)),
        choice(
          seq("of", field("value", $._value)),
          seq("uninit", field("element", $._type)),
        ),
        "]",
      ),

    // >>> Grouped expression

    grouped_expression: ($) => seq("(", $._value, ")"),
  },
});
