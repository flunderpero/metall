package parsetree

import (
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/flunderpero/metall/metallc/internal/base"
	"github.com/flunderpero/metall/metallc/internal/token"
)

const ParseFailed = NodeID(0)

type Parser struct {
	*Tree
	Diagnostics base.Diagnostics
	tokens      []token.Token
	pos         int
	guard       int // depth of open ()/[]/f-string interpolation, where newlines are insignificant
}

func NewParser(tokens []token.Token, a *Tree) *Parser {
	return &Parser{
		Tree:        a,
		Diagnostics: base.Diagnostics{},
		tokens:      token.StripTrivia(tokens),
		pos:         0,
		guard:       0,
	}
}

func (p *Parser) ParseModule() (NodeID, bool) {
	span := p.span()
	source := span.Source
	decls, ok := p.ParseDecls()
	if !ok {
		return ParseFailed, false
	}
	return p.NewModule(source.FileName, source.Module, source.Main, decls, span.Combine(p.span())), true
}

func (p *Parser) ParseDecls() ([]NodeID, bool) {
	decls := make([]NodeID, 0)
	result := true
	for {
		t, ok := p.mayPeek()
		if !ok || t.Kind == token.HashEnd {
			return decls, result
		}
		switch {
		case p.lookAheadDecl(token.Fun, token.Pub, token.Sync, token.Unsync, token.Unsafe):
			if fun, ok := p.ParseFun(); ok {
				decls = append(decls, fun)
			}
		case p.lookAheadTypeDecl(token.Struct):
			if struct_, ok := p.ParseStruct(); ok {
				decls = append(decls, struct_)
			}
		case p.lookAhead(token.Shape) || p.lookAhead(token.Pub, token.Shape):
			if shape, ok := p.ParseShape(); ok {
				decls = append(decls, shape)
			}
		case p.lookAheadTypeDecl(token.Union):
			if union, ok := p.ParseUnion(); ok {
				decls = append(decls, union)
			}
		case p.lookAheadTypeDecl(token.Enum):
			if enum, ok := p.ParseEnum(); ok {
				decls = append(decls, enum)
			}
		case p.lookAhead(token.Extern) || p.lookAhead(token.Pub, token.Extern):
			if decl, ok := p.ParseExternFun(); ok {
				decls = append(decls, decl)
			}
		case p.lookAhead(token.Let) || p.lookAhead(token.Pub, token.Let):
			if v, ok := p.ParseVar(); ok {
				decls = append(decls, v)
			}
		case t.Kind == token.Use || p.lookAhead(token.Pub, token.Use):
			if imp, ok := p.ParseImport(); ok {
				decls = append(decls, imp)
			}
		case t.Kind == token.Export:
			if exp, ok := p.ParseExport(); ok {
				decls = append(decls, exp)
			}
		case t.Kind == token.HashIf:
			if compIf, ok := p.parseCompIf(p.ParseDecls); ok {
				decls = append(decls, compIf)
			}
		case t.Kind == token.Ident:
			if expr, ok := p.ParseExpr(0); ok {
				decls = append(decls, expr)
			}
		default:
			p.diagnostic(t.Span, "unexpected token: %s", t.Kind)
			return decls, false
		}
	}
}

func (p *Parser) ParseExport() (NodeID, bool) {
	t, ok := p.expect(token.Export)
	if !ok {
		return ParseFailed, false
	}
	span := t.Span
	nameTok, ok := p.expect(token.Ident)
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.Eq); !ok {
		return ParseFailed, false
	}
	target, ok := p.ParseExpr(0)
	if !ok {
		return ParseFailed, false
	}
	return p.NewExport(buildName(nameTok), target, span.Combine(p.span())), true
}

func (p *Parser) ParseImport() (NodeID, bool) {
	pub := p.lookAheadConsume(token.Pub)
	t, ok := p.expect(token.Use)
	if !ok {
		return ParseFailed, false
	}
	span := t.Span
	next, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	// `use Name = path` renames; Name may be lowercase (module/value) or
	// capitalized (a type symbol).
	var alias *Name
	if next.Kind == token.Ident || next.Kind == token.TypeIdent {
		if peek1, ok := p.mayPeek1(); ok && peek1.Kind == token.Eq {
			p.next()
			p.next()
			a := buildName(next)
			alias = &a
		}
	}
	// A segment is a module name (lowercase) or, as the trailing segment, an
	// imported symbol (lowercase value or capitalized type). The resolver
	// decides which by trying the path as a module first.
	segments := []string{}
	for {
		seg, ok := p.mustPeek()
		if !ok {
			return ParseFailed, false
		}
		if seg.Kind != token.Ident && seg.Kind != token.TypeIdent {
			p.diagnostic(seg.Span, "unexpected token: expected <identifier>, got %s", seg.Kind)
			return ParseFailed, false
		}
		p.next()
		segments = append(segments, seg.Value)
		t, ok := p.mayPeek()
		if !ok || t.Kind != token.Dot {
			break
		}
		p.next()
	}
	return p.NewImport(alias, segments, pub, span.Combine(p.span())), true
}

func (p *Parser) ParseFunType() (NodeID, bool) {
	t, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	span := t.Span
	sync := p.parseSyncMode()
	if _, ok := p.expect(token.Fun); !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.LParen); !ok {
		return ParseFailed, false
	}
	params := []NodeID{}
	noescapeParams := []bool{}
	nostoreParams := []bool{}
	for {
		t, ok := p.mustPeek()
		if !ok {
			return ParseFailed, false
		}
		if t.Kind == token.RParen {
			break
		}
		if len(params) > 0 {
			if _, ok := p.expect(token.Comma); !ok {
				return ParseFailed, false
			}
		}
		noescapeParams = append(noescapeParams, p.lookAheadConsume(token.Noescape))
		nostoreParams = append(nostoreParams, p.lookAheadConsume(token.Nostore))
		param, ok := p.ParseType()
		if !ok {
			return ParseFailed, false
		}
		params = append(params, param)
	}
	if _, ok := p.expect(token.RParen); !ok {
		return ParseFailed, false
	}
	noescapeReturn := p.lookAheadConsume(token.Noescape)
	nostoreReturn := p.lookAheadConsume(token.Nostore)
	returnTyp, ok := p.ParseType()
	if !ok {
		return ParseFailed, false
	}
	return p.NewFunType(
		params, returnTyp, sync, noescapeParams, nostoreParams, noescapeReturn, nostoreReturn,
		span.Combine(p.span()),
	), ok
}

func (p *Parser) ParseFunDecl() (NodeID, bool) {
	pub := p.lookAheadConsume(token.Pub)
	decl, startSpan, ok := p.parseFunDecl(false)
	if !ok {
		return ParseFailed, false
	}
	return p.NewFunDecl(decl.Owner, decl.Name, decl.TypeParams, decl.Params, decl.ReturnType,
		pub, false, false, decl.NoescapeReturn, decl.NostoreReturn, startSpan.Combine(p.span())), true
}

func (p *Parser) ParseExternFun() (NodeID, bool) {
	pub := p.lookAheadConsume(token.Pub)
	if _, ok := p.expect(token.Extern); !ok {
		return ParseFailed, false
	}

	// Optional link name: extern("c_name") fun ...
	var externName string
	if p.lookAheadConsume(token.LParen) {
		linkTok, ok := p.expect(token.String)
		if !ok {
			return ParseFailed, false
		}
		fstr, bytes, multiline, ok := p.stringModifiers(linkTok)
		if !ok {
			return ParseFailed, false
		}
		if fstr {
			p.diagnostic(linkTok.Span, "an extern link name cannot be a format string")
			return ParseFailed, false
		}
		raw := []rune(linkTok.Value)
		if multiline {
			raw, ok = p.dedentMultiline(raw, linkTok.Span)
			if !ok {
				return ParseFailed, false
			}
		}
		value, ok := p.unescapeSegment(raw, bytes, multiline, linkTok.Span)
		if !ok {
			return ParseFailed, false
		}
		externName = value
		if _, ok := p.expect(token.RParen); !ok {
			return ParseFailed, false
		}
	}

	decl, startSpan, ok := p.parseFunDecl(true)
	if !ok {
		return ParseFailed, false
	}
	if externName == "" {
		externName = decl.Name.Name
	}
	return p.NewExternFunDecl(decl.Owner, decl.Name, externName, decl.TypeParams, decl.Params, decl.Variadic,
		decl.ReturnType, pub, decl.NoescapeReturn, decl.NostoreReturn, startSpan.Combine(p.span())), true
}

func (p *Parser) ParseFun() (NodeID, bool) {
	pub := p.lookAheadConsume(token.Pub)
	// A function is sync whenever its parameters and return type are, so
	// `unsync` is the only one of the pair a declaration can state.
	sync := SyncNone
	if p.lookAheadConsume(token.Unsync) {
		sync = SyncUnsync
	}
	unsafe := p.lookAheadConsume(token.Unsafe)
	decl, startSpan, ok := p.parseFunDecl(false)
	if !ok {
		return ParseFailed, false
	}
	block, ok := p.ParseBlock()
	if !ok {
		return ParseFailed, false
	}
	return p.NewFun(decl.Owner, decl.Name, decl.TypeParams, decl.Params, decl.ReturnType, block,
		pub, unsafe, decl.NoescapeReturn, decl.NostoreReturn, sync, startSpan.Combine(p.span())), true
}

func (p *Parser) ParseReturn() (NodeID, bool) {
	t, ok := p.expect(token.Return)
	if !ok {
		return ParseFailed, false
	}
	expr, ok := p.ParseExpr(0)
	if !ok {
		return ParseFailed, false
	}
	return p.NewReturn(expr, t.Span.Combine(p.span())), true
}

func (p *Parser) ParseStructFields(stopAt ...token.TokenKind) ([]NodeID, bool) {
	fields := []NodeID{}
	for {
		t, ok := p.mayPeek()
		if !ok {
			return fields, true
		}
		if slices.Contains(stopAt, t.Kind) {
			return fields, true
		}
		span := t.Span
		var name Name
		pub := false
		if t.Kind == token.Pub {
			// If `pub` is followed by a stop token, don't consume it --
			// the caller handles it (e.g. `pub fun` in shapes).
			if next, ok := p.mayPeek1(); ok && slices.Contains(stopAt, next.Kind) {
				return fields, true
			}
			pub = true
			p.next()
			t, ok = p.mustPeek()
			if !ok {
				return nil, false
			}
		}
		switch t.Kind { //nolint:exhaustive
		case token.Ident, token.AllocatorIdent:
			name = buildName(t)
			p.next()
		default:
			p.diagnostic(t.Span, "unexpected token: %s", t.Kind)
			return nil, false
		}
		type_, ok := p.ParseType()
		if !ok {
			return nil, false
		}
		fields = append(fields, p.NewStructField(name, type_, pub, span.Combine(p.span())))
	}
}

func (p *Parser) ParseStruct() (NodeID, bool) {
	pub := p.lookAheadConsume(token.Pub)
	nocopy := p.lookAheadConsume(token.Nocopy)
	unsafe := p.lookAheadConsume(token.Unsafe)
	sync := p.parseSyncMode()
	t, ok := p.expect(token.Struct)
	if !ok {
		return ParseFailed, false
	}
	nameToken, ok := p.expect(token.TypeIdent)
	if !ok {
		return ParseFailed, false
	}
	name := buildName(nameToken)
	typeParams, ok := p.parseTypeParams()
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.LCurly); !ok {
		return ParseFailed, false
	}
	fields, ok := p.ParseStructFields(token.RCurly)
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.RCurly); !ok {
		return ParseFailed, false
	}
	return p.NewStruct(name, typeParams, fields, pub, nocopy, sync, unsafe, t.Span.Combine(p.span())), true
}

func (p *Parser) ParseShape() (NodeID, bool) {
	pub := p.lookAheadConsume(token.Pub)
	t, ok := p.expect(token.Shape)
	if !ok {
		return ParseFailed, false
	}
	nameToken, ok := p.expect(token.TypeIdent)
	if !ok {
		return ParseFailed, false
	}
	name := buildName(nameToken)
	typeParams, ok := p.parseTypeParams()
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.LCurly); !ok {
		return ParseFailed, false
	}
	var funs []NodeID
	for {
		next, ok := p.mayPeek()
		if !ok {
			return ParseFailed, false
		}
		if next.Kind == token.RCurly {
			p.next()
			break
		}
		if p.lookAhead(token.Fun) || p.lookAhead(token.Pub, token.Fun) {
			funDecl, ok := p.ParseFunDecl()
			if !ok {
				return ParseFailed, false
			}
			funs = append(funs, funDecl)
			continue
		}
		if _, ok := p.expect(token.Fun); !ok {
			return ParseFailed, false
		}
	}
	return p.NewShape(name, typeParams, funs, pub, t.Span.Combine(p.span())), true
}

func (p *Parser) ParseUnion() (NodeID, bool) {
	pub := p.lookAheadConsume(token.Pub)
	nocopy := p.lookAheadConsume(token.Nocopy)
	unsafe := p.lookAheadConsume(token.Unsafe)
	sync := p.parseSyncMode()
	t, ok := p.expect(token.Union)
	if !ok {
		return ParseFailed, false
	}
	nameToken, ok := p.expect(token.TypeIdent)
	if !ok {
		return ParseFailed, false
	}
	name := buildName(nameToken)
	typeParams, ok := p.parseTypeParams()
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.Eq); !ok {
		return ParseFailed, false
	}
	p.lookAheadConsume(token.Pipe) // optional leading `|`
	var variants []NodeID
	for {
		variant, ok := p.ParseType()
		if !ok {
			return ParseFailed, false
		}
		variants = append(variants, variant)
		next, ok := p.mayPeek()
		if !ok || next.Kind != token.Pipe {
			break
		}
		p.next()
	}
	if len(variants) < 2 {
		p.diagnostic(p.span(), "union requires at least 2 variants")
		return ParseFailed, false
	}
	return p.NewUnion(name, typeParams, variants, pub, nocopy, sync, unsafe, t.Span.Combine(p.span())), true
}

func (p *Parser) ParseEnum() (NodeID, bool) {
	pub := p.lookAheadConsume(token.Pub)
	t, ok := p.expect(token.Enum)
	if !ok {
		return ParseFailed, false
	}
	nameToken, ok := p.expect(token.TypeIdent)
	if !ok {
		return ParseFailed, false
	}
	name := buildName(nameToken)
	if next, ok := p.mayPeek(); ok && next.Kind == token.Lt {
		p.diagnostic(next.Span, "enums cannot be generic")
		return ParseFailed, false
	}
	var schema []NodeID
	if next, ok := p.mayPeek(); ok && next.Kind == token.LParen {
		var variadic *int
		schema, variadic, ok = p.ParseFunParams()
		if !ok {
			return ParseFailed, false
		}
		if variadic != nil {
			p.diagnostic(name.Span, "the data of an enum variant cannot take `...`")
		}
	}
	// `U8` (backing int) or `AppErr` (open root). The type checker tells them apart.
	backing, ok := p.ParseType()
	if !ok {
		return ParseFailed, false
	}
	var variants []NodeID
	open := true
	if next, ok := p.mayPeek(); ok && next.Kind == token.Eq {
		p.next()
		open = false
		p.lookAheadConsume(token.Pipe) // optional leading `|`
		if next, ok := p.mayPeek(); !ok || next.Kind != token.Ident {
			p.diagnostic(p.span(), "enum %s: expected at least one variant after '='", name.Name)
			return ParseFailed, false
		}
		for {
			variant, ok := p.parseEnumVariant()
			if !ok {
				return ParseFailed, false
			}
			variants = append(variants, variant)
			next, ok := p.mayPeek()
			if !ok || next.Kind != token.Pipe {
				break
			}
			p.next()
		}
	}
	return p.NewEnum(
		name, backing, schema, variants, open, pub, t.Span.Combine(p.span()),
	), true
}

func (p *Parser) ParseArrayLiteralOrConstruction() (NodeID, bool) {
	t, ok := p.expect(token.LBracket)
	if !ok {
		return ParseFailed, false
	}
	p.guard++
	defer func() { p.guard-- }()
	span := t.Span
	first, ok := p.ParseExpr(0)
	if !ok {
		return ParseFailed, false
	}
	// `[N of v]` and `[N uninit T]` construct a fixed array. `of`/`uninit` are
	// contextual keywords (plain idents elsewhere), recognized only right after
	// the count, so they never collide with the array-literal grammar.
	if kw, ok := p.mayPeek(); ok && kw.Kind == token.Ident && (kw.Value == "of" || kw.Value == "uninit") {
		return p.parseArrayConstruction(first, span)
	}
	elems := []NodeID{first}
	for {
		t, ok := p.next()
		if !ok {
			return ParseFailed, false
		}
		if t.Kind == token.RBracket {
			break
		}
		if t.Kind != token.Comma {
			p.diagnostic(
				t.Span,
				"unexpected token: expected one of %s, got %s",
				token.PrettyPrintTokenKinds([]token.TokenKind{token.RBracket, token.Comma}),
				t.Kind,
			)
			return ParseFailed, false
		}
		if next, ok := p.mayPeek(); ok && next.Kind == token.RBracket {
			p.next()
			break
		}
		expr, ok := p.ParseExpr(0)
		if !ok {
			return ParseFailed, false
		}
		elems = append(elems, expr)
	}
	return p.NewArrayLiteral(elems, span.Combine(p.span())), true
}

func (p *Parser) ParseBlock() (NodeID, bool) {
	t, ok := p.expect(token.LCurly)
	if !ok {
		return ParseFailed, false
	}
	// A block resets the guard: a line break inside `{ ... }` separates statements
	// even when the block sits inside `(`/`[` (e.g. a closure passed as an argument).
	savedGuard := p.guard
	p.guard = 0
	defer func() { p.guard = savedGuard }()
	span := t.Span
	// parseBody reads expressions until `}` or `#end` (without consuming
	// either). It's recursive to handle nested `#if`s within blocks.
	var parseBody func() ([]NodeID, bool)
	parseBody = func() ([]NodeID, bool) {
		exprs := []NodeID{}
		for {
			t, ok := p.mayPeek()
			if !ok || t.Kind == token.RCurly || t.Kind == token.HashEnd {
				return exprs, true
			}
			var expr NodeID
			switch t.Kind { //nolint:exhaustive
			case token.HashIf:
				expr, ok = p.parseCompIf(parseBody)
			case token.Defer:
				expr, ok = p.parseDefer()
			default:
				expr, ok = p.ParseStmt()
			}
			if !ok {
				return nil, false
			}
			exprs = append(exprs, expr)
		}
	}
	exprs, ok := parseBody()
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.RCurly); !ok {
		return ParseFailed, false
	}
	return p.NewBlock(exprs, span.Combine(p.span())), true
}

var binaryOps = map[token.TokenKind]BinaryOp{ //nolint:gochecknoglobals
	token.Plus:         BinaryOpAdd,
	token.Minus:        BinaryOpSub,
	token.Star:         BinaryOpMul,
	token.Slash:        BinaryOpDiv,
	token.Percent:      BinaryOpMod,
	token.PlusPercent:  BinaryOpWrapAdd,
	token.MinusPercent: BinaryOpWrapSub,
	token.StarPercent:  BinaryOpWrapMul,

	token.EqEq: BinaryOpEq,
	token.Neq:  BinaryOpNeq,
	token.Lt:   BinaryOpLt,
	token.Lte:  BinaryOpLte,
	token.Gt:   BinaryOpGt,
	token.Gte:  BinaryOpGte,
	token.And:  BinaryOpAnd,
	token.Or:   BinaryOpOr,

	token.Amp:   BinaryOpBitAnd,
	token.Pipe:  BinaryOpBitOr,
	token.Caret: BinaryOpBitXor,
	token.LtLt:  BinaryOpShl,
	token.GtGt:  BinaryOpShr,
}

var binaryPrecedences = map[BinaryOp]int{ //nolint:gochecknoglobals
	// Bitwise & ^ | bind tighter than comparison (Rust/Zig order), not
	// looser as in C. `x & 1 == 0` is `(x & 1) == 0`.
	BinaryOpOr:      0,
	BinaryOpAnd:     1,
	BinaryOpEq:      2,
	BinaryOpNeq:     2,
	BinaryOpLt:      2,
	BinaryOpLte:     2,
	BinaryOpGt:      2,
	BinaryOpGte:     2,
	BinaryOpBitOr:   3,
	BinaryOpBitXor:  4,
	BinaryOpBitAnd:  5,
	BinaryOpShl:     6,
	BinaryOpShr:     6,
	BinaryOpAdd:     7,
	BinaryOpSub:     7,
	BinaryOpWrapAdd: 7,
	BinaryOpWrapSub: 7,
	BinaryOpMul:     8,
	BinaryOpDiv:     8,
	BinaryOpMod:     8,
	BinaryOpWrapMul: 8,
}

var compoundAssignOps = map[token.TokenKind]BinaryOp{ //nolint:gochecknoglobals
	token.PlusEq:         BinaryOpAdd,
	token.MinusEq:        BinaryOpSub,
	token.StarEq:         BinaryOpMul,
	token.SlashEq:        BinaryOpDiv,
	token.PercentEq:      BinaryOpMod,
	token.PlusPercentEq:  BinaryOpWrapAdd,
	token.MinusPercentEq: BinaryOpWrapSub,
	token.StarPercentEq:  BinaryOpWrapMul,
	token.AmpEq:          BinaryOpBitAnd,
	token.PipeEq:         BinaryOpBitOr,
	token.CaretEq:        BinaryOpBitXor,
	token.LtLtEq:         BinaryOpShl,
	token.GtGtEq:         BinaryOpShr,
}

func (p *Parser) ParseExpr(minPrecedence int) (NodeID, bool) {
	t, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	span := t.Span
	var lhs NodeID
	next, hasNext := p.mayPeek1()
	// Unary prefix operators `not`, `~`, `-` bind tighter than every binary operator
	// (operand at precedence 9, above the highest binary at 8) and feed the binary
	// loop below, so `~a | b` is `(~a) | b` and `not a == b` is `(not a) == b`
	// (matching Rust/Zig). `-<number/float literal>` is folded as a primary instead,
	// so postfix binds to it (`-5.abs()` is `(-5).abs()`), hence the literal guard.
	isMinus := t.Kind == token.Minus
	literalNext := hasNext && (next.Kind == token.Number || next.Kind == token.Float)
	unaryMinus := isMinus && !literalNext
	if t.Kind == token.Not || t.Kind == token.Tilde || unaryMinus {
		p.next()
		operand, opOk := p.ParseExpr(9)
		if !opOk {
			return ParseFailed, false
		}
		op := map[token.TokenKind]UnaryOp{
			token.Not:   UnaryOpNot,
			token.Tilde: UnaryOpBitNot,
			token.Minus: UnaryOpNeg,
		}[t.Kind]
		lhs = p.NewUnary(op, operand, span.Combine(p.span()))
	} else {
		lhs, ok = p.ParsePostfixExpr(0)
		if !ok {
			return ParseFailed, false
		}
	}
	// Assignment is a statement, not an expression (see parseAssignTail), so
	// ParseExpr only ever produces a value. A newline ends the statement, so every
	// binary operator below binds within the line (continue with a trailing
	// operator or guarded syntax, never a line-leading one).
	for {
		if p.newlineAhead() {
			return lhs, true
		}
		t, ok = p.mayPeek()
		if !ok {
			return lhs, true
		}
		op, ok := binaryOps[t.Kind]
		if !ok {
			// `..`/`..=` is the lowest-precedence operator and builds a Range value.
			// Handled only at the outermost level (minPrecedence 0) so it binds looser
			// than every binary operator; chaining `a..b..c` is rejected downstream.
			if minPrecedence == 0 && t.Kind == token.DotDot {
				return p.parseRangeRHS(&lhs)
			}
			return lhs, true
		}
		precedence := binaryPrecedences[op]
		if precedence < minPrecedence {
			return lhs, true
		}
		p.next()
		rhs, ok := p.ParseExpr(precedence + 1)
		if !ok {
			return ParseFailed, false
		}
		span = span.Combine(p.span())
		lhs = p.NewBinary(op, lhs, rhs, span)
	}
}

func (p *Parser) ParsePostfixExpr(minPrecedence int) (NodeID, bool) { //nolint:funlen
	t, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	span := t.Span
	expr, ok := p.ParsePrimaryExpr(minPrecedence)
	if !ok {
		return ParseFailed, false
	}
	for {
		t, ok := p.mayPeek()
		if !ok {
			break
		}
		// A newline ends the postfix chain: a line-leading `[`/`(` starts a new
		// statement (array literal / parenthesized expr), not an index or call. A
		// line-leading `.` is the one exception, it continues the member chain.
		if p.newlineAhead() && t.Kind != token.Dot {
			break
		}
		switch t.Kind { //nolint:exhaustive
		case token.LParen:
			callee := expr
			args, argNames, ok := p.ParseCallArgs()
			if !ok {
				return ParseFailed, false
			}
			if p.isStructTarget(callee) {
				expr = p.NewTypeConstruction(callee, args, argNames, span.Combine(p.span()))
			} else {
				expr = p.NewCall(callee, args, argNames, false, span.Combine(p.span()))
			}
			continue
		case token.LBracket:
			result, ok := p.ParseIndexOrSubSlice(expr, span)
			if !ok {
				return ParseFailed, false
			}
			expr = result
			continue
		case token.Dot:
			p.next()
			next, ok := p.mustPeek()
			if !ok {
				return ParseFailed, false
			}
			if next.Kind == token.Star {
				p.next()
				expr = p.NewDeref(expr, span.Combine(p.span()))
				continue
			}
			if next.Kind == token.AllocatorIdent {
				p.next()
				expr = p.NewFieldAccess(expr, buildName(next), nil, span.Combine(p.span()))
				continue
			}
			if next.Kind == token.Lt {
				// `.<..>` hands explicit arguments to the name on its left:
				// `id.<Int>(x)`, `@a.slice.<U8>(n)`. The name takes them as
				// its own, so a call reads them off its callee.
				typeArgs, ok := p.parseTypeArgs()
				if !ok {
					return ParseFailed, false
				}
				n := p.Node(expr)
				switch kind := n.Kind.(type) {
				case Ident:
					if len(kind.TypeArgs) == 0 {
						kind.TypeArgs = typeArgs
						n.Kind = kind
						n.Span = n.Span.Combine(p.span())
						continue
					}
				case FieldAccess:
					if len(kind.TypeArgs) == 0 {
						kind.TypeArgs = typeArgs
						n.Kind = kind
						n.Span = n.Span.Combine(p.span())
						continue
					}
				}
				p.diagnostic(next.Span, "type arguments must directly follow a name")
				return ParseFailed, false
			}
			if next.Kind != token.Ident && next.Kind != token.TypeIdent {
				p.diagnostic(next.Span, "unexpected token: expected <identifier>, * or <, got %s", next.Kind)
				return ParseFailed, false
			}
			p.next()
			var typeArgs []NodeID
			if next.Kind == token.TypeIdent {
				// A type member takes its arguments directly, `io.List<Int>`,
				// as a type name anywhere does.
				typeArgs, ok = p.parseTypeArgs()
				if !ok {
					return ParseFailed, false
				}
			}
			expr = p.NewFieldAccess(expr, buildName(next), typeArgs, span.Combine(p.span()))
			continue
		}
		break
	}
	return expr, true
}

func (p *Parser) ParsePrimaryExpr(minPrecedence int) (NodeID, bool) { //nolint:funlen
	t, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	// A type declaration in a block takes the same modifiers as one at module
	// level, except `pub`.
	if t.Kind != token.Pub {
		switch {
		case p.lookAheadTypeDecl(token.Struct):
			return p.ParseStruct()
		case p.lookAheadTypeDecl(token.Union):
			return p.ParseUnion()
		case p.lookAheadTypeDecl(token.Enum):
			return p.ParseEnum()
		}
	}
	var expr NodeID
	switch t.Kind { //nolint:exhaustive
	case token.LParen:
		p.next()
		p.guard++
		expr, ok = p.ParseExpr(0)
		p.guard--
		if !ok {
			return ParseFailed, false
		}
		if _, ok := p.expect(token.RParen); !ok {
			return ParseFailed, false
		}
	case token.Amp:
		ref, ok := p.ParseRefExpr()
		if !ok {
			return ParseFailed, false
		}
		expr = ref
	case token.Fun:
		var fun NodeID
		var ok bool
		if next, peekOK := p.mayPeek1(); peekOK &&
			(next.Kind == token.LParen || next.Kind == token.LBracket) {
			fun, ok = p.parseFunLiteral(SyncNone)
		} else {
			fun, ok = p.ParseFun()
		}
		if !ok {
			return ParseFailed, false
		}
		expr = fun
	case token.Shape:
		shape, ok := p.ParseShape()
		if !ok {
			return ParseFailed, false
		}
		expr = shape
	case token.Match:
		match, ok := p.ParseMatch()
		if !ok {
			return ParseFailed, false
		}
		expr = match
	case token.When:
		when, ok := p.ParseWhen()
		if !ok {
			return ParseFailed, false
		}
		expr = when
	case token.Try:
		try_, ok := p.parseTry(true)
		if !ok {
			return ParseFailed, false
		}
		expr = try_
	case token.If:
		if_, ok := p.ParseIf()
		if !ok {
			return ParseFailed, false
		}
		expr = if_
	case token.For:
		for_, ok := p.ParseFor()
		if !ok {
			return ParseFailed, false
		}
		expr = for_
	case token.Break:
		p.diagnostic(t.Span, "break may only be used as a statement, not inside an expression")
		return ParseFailed, false
	case token.Continue:
		p.diagnostic(t.Span, "continue may only be used as a statement, not inside an expression")
		return ParseFailed, false
	case token.Defer:
		p.diagnostic(t.Span, "defer may only be used as a statement, not inside an expression")
		return ParseFailed, false
	case token.Return:
		p.diagnostic(t.Span, "return may only be used as a statement, not inside an expression")
		return ParseFailed, false
	case token.Ident:
		ident, ok := p.ParseIdent()
		if !ok {
			return ParseFailed, false
		}
		expr = ident
	case token.TypeIdent:
		// A type name with its arguments, `Foo` or `Foo<Int>`. What is done
		// with it is postfix: `(..)` constructs it, `.bar` reads a member.
		p.next()
		typeArgs, ok := p.parseTypeArgs()
		if !ok {
			return ParseFailed, false
		}
		expr = p.NewIdent(t.Value, typeArgs, t.Span.Combine(p.span()))
	case token.AllocatorIdent:
		p.next()
		expr = p.NewIdent(t.Value, nil, t.Span)
	case token.LBracket:
		if next, ok := p.mayPeek1(); ok && next.Kind == token.RBracket {
			p.next()
			p.next()
			expr = p.NewEmptySlice(t.Span.Combine(next.Span))
		} else {
			array, ok := p.ParseArrayLiteralOrConstruction()
			if !ok {
				return ParseFailed, false
			}
			expr = array
		}
	case token.Minus, token.Number, token.Float:
		// A number or float literal, with an optional `-` folded in. Folding here
		// (rather than at the unary-minus level) keeps `-5`/`-1.5` a primary, so
		// postfix binds to the negative literal: `-1.5.abs()` is `(-1.5).abs()`.
		isFloat := t.Kind == token.Float
		if t.Kind == token.Minus {
			next, peekOk := p.mayPeek1()
			isFloat = peekOk && next.Kind == token.Float
		}
		var lit NodeID
		var litOk bool
		if isFloat {
			lit, litOk = p.ParseFloat()
		} else {
			lit, litOk = p.ParseNumber()
		}
		if !litOk {
			return ParseFailed, false
		}
		expr = lit
	case token.True:
		p.next()
		expr = p.NewBool(true, t.Span)
	case token.False:
		p.next()
		expr = p.NewBool(false, t.Span)
	case token.String:
		p.next()
		str, ok := p.parseStringLiteral(t)
		if !ok {
			return ParseFailed, false
		}
		expr = str
	case token.FStringStart:
		p.next()
		fstr, ok := p.parseFString(t)
		if !ok {
			return ParseFailed, false
		}
		expr = fstr
	case token.Error:
		p.diagnostic(t.Span, "%s", t.Value)
		return ParseFailed, false
	case token.Rune:
		p.next()
		runes := []rune(t.Value)
		expr = p.NewRuneLiteral(uint32(runes[0]), t.Span.Combine(p.span()))
	case token.LCurly:
		block, ok := p.ParseBlock()
		if !ok {
			return ParseFailed, false
		}
		expr = block
	case token.Let, token.Mut:
		var_, ok := p.ParseVar()
		if !ok {
			return ParseFailed, false
		}
		expr = var_
	case token.Unsync:
		// `unsync fun[...]()` or `unsync fun()` -> literal; `unsync fun name(...)` -> declaration.
		if p.lookAhead(token.Unsync, token.Fun, token.LParen) ||
			p.lookAhead(token.Unsync, token.Fun, token.LBracket) {
			p.next() // consume unsync
			fun, ok := p.parseFunLiteral(SyncUnsync)
			if !ok {
				return ParseFailed, false
			}
			expr = fun
		} else {
			return p.ParseFun()
		}
	case token.Unsafe:
		if p.lookAhead(token.Unsafe, token.Fun) {
			return p.ParseFun()
		}
		p.next()
		span := t.Span
		inner, ok := p.ParseExpr(0)
		if !ok {
			return ParseFailed, false
		}
		switch kind := p.Node(inner).Kind.(type) {
		case Call:
			kind.Unsafe = true
			p.Node(inner).Kind = kind
		case ArrayConstruction:
			kind.Unsafe = true
			p.Node(inner).Kind = kind
		default:
			p.diagnostic(span, "unsafe can only be applied to function calls")
			return ParseFailed, false
		}
		return inner, true
	default:
		p.diagnostic(t.Span, "unexpected token: expected start of an expression, got %s", t.Kind)
		return ParseFailed, false
	}
	return expr, true
}

func (p *Parser) ParseRefExpr() (NodeID, bool) {
	t, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	if t.Kind != token.Amp {
		p.diagnostic(t.Span, "unexpected token: expected %s, got %s", token.Amp, t.Kind)
		return ParseFailed, false
	}
	p.next()
	span := t.Span
	mut := false
	t, ok = p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	if t.Kind == token.Mut {
		p.next()
		mut = true
	}
	target, ok := p.ParsePostfixExpr(0)
	if !ok {
		return ParseFailed, false
	}
	return p.NewRef(target, mut, span.Combine(p.span())), true
}

// ParseCallArgs parses `(arg, ...)` where each arg is positional or named
// (`name = expr`). Returns the value expressions and a parallel names slice
// (nil when no argument is named; otherwise names[i] is non-nil for a named arg).
func (p *Parser) ParseCallArgs() ([]NodeID, []*Name, bool) {
	if _, ok := p.expect(token.LParen); !ok {
		return nil, nil, false
	}
	return p.parseArgEntries(token.RParen)
}

func (p *Parser) ParseAllocatorVar(span base.Span) (NodeID, bool) {
	name, ok := p.expect(token.AllocatorIdent)
	if !ok {
		return ParseFailed, false
	}
	if _, ok = p.expect(token.Eq); !ok {
		return ParseFailed, false
	}
	expr, ok := p.ParseExpr(0)
	if !ok {
		return ParseFailed, false
	}
	return p.NewAllocatorVar(
		buildName(name),
		expr,
		span.Combine(p.span()),
	), true
}

func (p *Parser) ParseVar() (NodeID, bool) { //nolint:funlen
	pub := p.lookAheadConsume(token.Pub)
	t, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	mut := t.Kind == token.Mut
	if mut {
		p.next()
	} else {
		if _, ok := p.expect(token.Let); !ok {
			return ParseFailed, false
		}
	}
	span := t.Span
	// Check for allocator variable: `let @name = Arena(...)`.
	next, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	if next.Kind == token.AllocatorIdent {
		if mut {
			p.diagnostic(next.Span, "allocator variables cannot be mutable")
			return ParseFailed, false
		}
		return p.ParseAllocatorVar(span)
	}
	var owner *Name
	var name Name
	if next.Kind == token.TypeIdent {
		ns, ok := p.expect(token.TypeIdent)
		if !ok {
			return ParseFailed, false
		}
		if _, ok := p.expect(token.Dot); !ok {
			return ParseFailed, false
		}
		member, ok := p.expectIdentOrKeyword()
		if !ok {
			return ParseFailed, false
		}
		ownerName := buildName(ns)
		owner = &ownerName
		name = buildName(member)
	} else {
		nameToken, ok := p.expect(token.Ident)
		if !ok {
			return ParseFailed, false
		}
		name = buildName(nameToken)
	}
	var type_ *NodeID
	if next, ok := p.mustPeek(); ok && next.Kind != token.Eq {
		t, ok := p.ParseType()
		if !ok {
			return ParseFailed, false
		}
		type_ = &t
	}
	if _, ok := p.expect(token.Eq); !ok {
		return ParseFailed, false
	}
	init, ok := p.ParseExpr(0)
	if !ok {
		return ParseFailed, false
	}
	return p.NewVar(owner, name, type_, init, pub, mut, span.Combine(p.span())), true
}

// ParseFunParams parses a parenthesized parameter list. The second result is
// the position of a `...` in the list, nil when it has none. The caller tells
// whether its list may take one.
//
//	(fd I32, cmd I32, ... flags I32)   -- 2
//	(fd I32, cmd I32, ...)             -- 2
func (p *Parser) ParseFunParams() ([]NodeID, *int, bool) { //nolint:funlen // one case per token
	if _, ok := p.expect(token.LParen); !ok {
		return nil, nil, false
	}
	funParams := []NodeID{}
	seenDefault := false
	var ellipsis *int
	for {
		t, ok := p.mayPeek()
		if !ok {
			return funParams, ellipsis, true
		}
		switch t.Kind { //nolint:exhaustive
		case token.Ellipsis:
			p.next()
			if ellipsis != nil {
				p.diagnostic(t.Span, "a parameter list cannot take `...` twice")
			}
			at := len(funParams)
			ellipsis = &at
		case token.Ident, token.AllocatorIdent:
			nameToken, ok := p.next()
			if !ok {
				return funParams, nil, false
			}
			name := buildName(nameToken)
			noescape := p.lookAheadConsume(token.Noescape)
			nostore := p.lookAheadConsume(token.Nostore)
			type_, ok := p.ParseType()
			if !ok {
				p.diagnostic(t.Span, "expected type, got %s", t.Kind)
				return funParams, nil, false
			}
			var defaultVal *NodeID
			if next, ok := p.mayPeek(); ok && next.Kind == token.Eq {
				p.next()
				expr, ok := p.ParseExpr(0)
				if !ok {
					return funParams, nil, false
				}
				defaultVal = &expr
				seenDefault = true
			} else if seenDefault {
				p.diagnostic(name.Span, "parameters with default values must be last")
				return funParams, nil, false
			}
			param := p.NewFunParam(name, type_, defaultVal, noescape, nostore, name.Span.Combine(p.span()))
			funParams = append(funParams, param)
			// After a parameter, the next token must be a comma or closing paren.
			t, ok := p.mayPeek()
			if !ok {
				return funParams, ellipsis, true
			}
			switch t.Kind { //nolint:exhaustive
			case token.Comma:
				p.next()
			case token.RParen:
				p.next()
				return funParams, ellipsis, true
			default:
				p.diagnostic(t.Span, "expected ',' or ')' after parameter, got %s", t.Kind)
				return funParams, nil, false
			}
		case token.RParen:
			p.next()
			return funParams, ellipsis, true
		default:
			p.diagnostic(t.Span, "unexpected token: %s", t.Kind)
			return funParams, nil, false
		}
	}
}

func (p *Parser) ParseArrayOrSliceType() (NodeID, bool) {
	t, ok := p.next()
	if !ok {
		return ParseFailed, false
	}
	if t.Kind != token.LBracket {
		p.diagnostic(t.Span, "unexpected token: expected [, got %s", t.Kind)
		return ParseFailed, false
	}
	span := t.Span
	if next, ok := p.mayPeek(); ok && next.Kind == token.RBracket {
		p.next()
		mut := false
		if next, ok := p.mayPeek(); ok && next.Kind == token.Mut {
			mut = true
			p.next()
		}
		typ, ok := p.ParseType()
		if !ok {
			return ParseFailed, false
		}
		return p.NewSliceType(typ, mut, span.Combine(p.span())), true
	}
	len_, ok := p.parseTypeArg()
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.RBracket); !ok {
		return ParseFailed, false
	}
	typ, ok := p.ParseType()
	if !ok {
		return ParseFailed, false
	}
	return p.NewArrayType(typ, len_, span.Combine(p.span())), true
}

func (p *Parser) ParseType() (NodeID, bool) { //nolint:funlen
	t, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	span := t.Span
	switch t.Kind { //nolint:exhaustive
	case token.Ident:
		if t.Value == "void" || t.Value == "never" {
			p.next()
			return p.NewSimpleType(buildName(t), nil, span), true
		}
		if p.lookAheadConsume(token.Ident, token.Dot) {
			// Module-qualified type: e.g. `io.Printer`, `ffi.Ptr<Int>`
			typeIdent, ok := p.expect(token.TypeIdent)
			if !ok {
				return ParseFailed, false
			}
			typeArgs, ok := p.parseTypeArgs()
			if !ok {
				return ParseFailed, false
			}
			return p.NewQualifiedType(
				buildName(t),
				buildName(typeIdent),
				typeArgs,
				t.Span.Combine(p.span()),
			), true
		}
		p.diagnostic(span, "unexpected token: expected <type identifier> or &, got %s", t.Kind)
		return ParseFailed, false
	case token.TypeIdent:
		p.next()
		// Only continue the projection chain for an uppercase segment; a
		// `.lowercase` (e.g. an enum variant) is left for the caller.
		var segments []Name
		for p.lookAhead(token.Dot, token.TypeIdent) {
			p.next()
			next, ok := p.expect(token.TypeIdent)
			if !ok {
				return ParseFailed, false
			}
			segments = append(segments, buildName(next))
		}
		typeArgs, ok := p.parseTypeArgs()
		if !ok {
			return ParseFailed, false
		}
		if len(segments) == 0 {
			return p.NewSimpleType(buildName(t), typeArgs, span.Combine(p.span())), true
		}
		out := p.NewSimpleType(buildName(t), nil, t.Span)
		for i, segment := range segments {
			segSpan := span.Combine(segment.Span)
			var segArgs []NodeID
			if i == len(segments)-1 {
				segArgs = typeArgs
				segSpan = span.Combine(p.span())
			}
			out = p.NewTypeProjection(out, segment, segArgs, segSpan)
		}
		return out, true
	case token.LBracket:
		return p.ParseArrayOrSliceType()
	case token.Amp:
		p.next()
		mut := false
		if next, ok := p.mayPeek(); ok && next.Kind == token.Mut {
			mut = true
			p.next()
		}
		inner, ok := p.ParseType()
		if !ok {
			return ParseFailed, false
		}
		return p.NewRefType(inner, mut, span.Combine(p.span())), true
	case token.Sync, token.Unsync, token.Fun:
		return p.ParseFunType()
	case token.Question:
		p.next()
		inner, ok := p.ParseType()
		if !ok {
			return ParseFailed, false
		}
		return p.NewOptionType(inner, span.Combine(p.span())), true
	case token.Excl:
		p.next()
		inner, ok := p.ParseType()
		if !ok {
			return ParseFailed, false
		}
		return p.NewResultType(inner, span.Combine(p.span())), true
	default:
		p.diagnostic(span, "unexpected token: expected <type identifier> or &, got %s", t.Kind)
		return ParseFailed, false
	}
}

func (p *Parser) ParseFor() (NodeID, bool) { //nolint:funlen
	t, ok := p.expect(token.For)
	if !ok {
		return ParseFailed, false
	}
	span := t.Span
	t, ok = p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	// Three forms:
	//   for { ... }
	//   for <cond> { ... }
	//   for [&[mut]] x [, i] in <iterable> { ... }
	// A leading `&` could be the start of a boolean-condition loop or an
	// iterating loop.
	forIn := t.Kind == token.Amp
	if t.Kind == token.Ident {
		next, hasNext := p.mayPeek1()
		forIn = hasNext && (next.Kind == token.In || next.Kind == token.Comma)
	}
	if forIn {
		var ref, mut bool
		if t.Kind == token.Amp {
			p.next()
			ref = true
			if m, ok := p.mayPeek(); ok && m.Kind == token.Mut {
				p.next()
				mut = true
			}
		}
		bindTok, ok := p.expect(token.Ident)
		if !ok {
			return ParseFailed, false
		}
		binding := buildName(bindTok)
		var index *Name
		if comma, ok := p.mayPeek(); ok && comma.Kind == token.Comma {
			p.next()
			idx, ok := p.expect(token.Ident)
			if !ok {
				return ParseFailed, false
			}
			idxName := buildName(idx)
			index = &idxName
		}
		if _, ok := p.expect(token.In); !ok {
			return ParseFailed, false
		}
		iterable, _, ok := p.ParseRange()
		if !ok {
			return ParseFailed, false
		}
		body, ok := p.ParseBlock()
		if !ok {
			return ParseFailed, false
		}
		return p.NewFor(&binding, ref, mut, index, &iterable, body, span.Combine(p.span())), true
	}
	var cond *NodeID
	if t.Kind != token.LCurly {
		expr, ok := p.ParseExpr(0)
		if !ok {
			return ParseFailed, false
		}
		cond = &expr
	}
	body, ok := p.ParseBlock()
	if !ok {
		return ParseFailed, false
	}
	return p.NewFor(nil, false, false, nil, cond, body, span.Combine(p.span())), true
}

func (p *Parser) ParseMatch() (NodeID, bool) {
	t, ok := p.expect(token.Match)
	if !ok {
		return ParseFailed, false
	}
	expr, ok := p.ParseExpr(0)
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.LCurly); !ok {
		return ParseFailed, false
	}
	arms, else_, ok := p.parseMatchArms()
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.RCurly); !ok {
		return ParseFailed, false
	}
	if len(arms) == 0 && else_ == nil {
		p.diagnostic(t.Span, "match requires at least one arm")
		return ParseFailed, false
	}
	return p.NewMatch(expr, arms, else_, t.Span.Combine(p.span())), true
}

func (p *Parser) ParseIf() (NodeID, bool) {
	t, ok := p.expect(token.If)
	if !ok {
		return ParseFailed, false
	}
	cond, ok := p.ParseExpr(0)
	if !ok {
		return ParseFailed, false
	}
	then, ok := p.ParseBlock()
	if !ok {
		return ParseFailed, false
	}
	et, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	if et.Kind != token.Else {
		return p.NewIf(cond, then, nil, t.Span.Combine(p.span())), true
	}
	if p.isMatchElse() {
		return p.NewIf(cond, then, nil, t.Span.Combine(p.span())), true
	}
	p.next()
	else_, ok := p.ParseBlock()
	if !ok {
		return ParseFailed, false
	}
	return p.NewIf(cond, then, &else_, t.Span.Combine(p.span())), true
}

func (p *Parser) ParseWhen() (NodeID, bool) { //nolint:funlen
	t, ok := p.expect(token.When)
	if !ok {
		return ParseFailed, false
	}
	// `when {` lists conditions. Anything else behind `when` is a subject.
	if !p.lookAhead(token.LCurly) {
		return p.parseValueWhen(t.Span)
	}
	if _, ok := p.expect(token.LCurly); !ok {
		return ParseFailed, false
	}
	var cases []WhenCase
	var elseBody *NodeID
	for {
		next, ok := p.mayPeek()
		if !ok || next.Kind == token.RCurly {
			break
		}
		switch next.Kind { //nolint:exhaustive
		case token.Case:
			p.next()
			cond, ok := p.ParseExpr(0)
			if !ok {
				return ParseFailed, false
			}
			if _, ok := p.expect(token.Colon); !ok {
				return ParseFailed, false
			}
			bodyExprs, ok := p.parseCaseBody()
			if !ok {
				return ParseFailed, false
			}
			bodySpan := p.span()
			if len(bodyExprs) > 0 {
				bodySpan = p.Node(bodyExprs[0]).Span.Combine(p.span())
			}
			cases = append(cases, WhenCase{Cond: cond, Body: p.NewBlock(bodyExprs, bodySpan)})
		case token.Else:
			p.next()
			if _, ok := p.expect(token.Colon); !ok {
				return ParseFailed, false
			}
			bodyExprs, ok := p.parseCaseBody()
			if !ok {
				return ParseFailed, false
			}
			bodySpan := p.span()
			if len(bodyExprs) > 0 {
				bodySpan = p.Node(bodyExprs[0]).Span.Combine(p.span())
			}
			body := p.NewBlock(bodyExprs, bodySpan)
			elseBody = &body
			goto done
		default:
			p.diagnostic(next.Span, "expected case or else, got %s", next.Kind)
			return ParseFailed, false
		}
	}

done:
	if _, ok := p.expect(token.RCurly); !ok {
		return ParseFailed, false
	}
	if len(cases) == 0 {
		p.diagnostic(t.Span, "when requires at least one case")
		return ParseFailed, false
	}
	return p.NewWhen(cases, elseBody, t.Span.Combine(p.span())), true
}

// Parse a `when` with a subject, from the subject on.
//
// start is where the `when` keyword stands. Each arm lists the values it
// takes, separated by `or`, so neither a value nor the bound of a range may
// hold an `or` of its own:
//
//	when c {
//	    case 'a'..='z' or '_': 1
//	    case '0' if strict: 2
//	    else: 0
//	}
func (p *Parser) parseValueWhen(start base.Span) (NodeID, bool) { //nolint:funlen // one construct, read front to back
	subject, ok := p.ParseExpr(0)
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.LCurly); !ok {
		return ParseFailed, false
	}
	var arms []ValueWhenArm
	var elseBody *NodeID
	for {
		next, ok := p.mayPeek()
		if !ok || next.Kind == token.RCurly {
			break
		}
		switch next.Kind { //nolint:exhaustive
		case token.Case:
			p.next()
			pattern, ok := p.parseValuePattern()
			if !ok {
				return ParseFailed, false
			}
			patterns := []NodeID{pattern}
			for p.lookAheadConsume(token.Or) {
				alt, ok := p.parseValuePattern()
				if !ok {
					return ParseFailed, false
				}
				patterns = append(patterns, alt)
			}
			var guard *NodeID
			if p.lookAheadConsume(token.If) {
				cond, ok := p.ParseExpr(0)
				if !ok {
					return ParseFailed, false
				}
				guard = &cond
			}
			if _, ok := p.expect(token.Colon); !ok {
				return ParseFailed, false
			}
			bodyExprs, ok := p.parseCaseBody()
			if !ok {
				return ParseFailed, false
			}
			bodySpan := p.span()
			if len(bodyExprs) > 0 {
				bodySpan = p.Node(bodyExprs[0]).Span.Combine(p.span())
			}
			arms = append(arms, ValueWhenArm{Patterns: patterns, Guard: guard, Body: p.NewBlock(bodyExprs, bodySpan)})
		case token.Else:
			p.next()
			if _, ok := p.expect(token.Colon); !ok {
				return ParseFailed, false
			}
			bodyExprs, ok := p.parseCaseBody()
			if !ok {
				return ParseFailed, false
			}
			bodySpan := p.span()
			if len(bodyExprs) > 0 {
				bodySpan = p.Node(bodyExprs[0]).Span.Combine(p.span())
			}
			body := p.NewBlock(bodyExprs, bodySpan)
			elseBody = &body
			goto done
		default:
			p.diagnostic(next.Span, "expected case or else, got %s", next.Kind)
			return ParseFailed, false
		}
	}

done:
	if _, ok := p.expect(token.RCurly); !ok {
		return ParseFailed, false
	}
	if len(arms) == 0 {
		p.diagnostic(start, "when requires at least one case")
		return ParseFailed, false
	}
	return p.NewValueWhen(subject, arms, elseBody, start.Combine(p.span())), true
}

// Parse one pattern of a `when` with a subject: a value, or a range of them.
//
//	case "GET":
//	case 'a'..='z':
func (p *Parser) parseValuePattern() (NodeID, bool) {
	lo, ok := p.ParseExpr(1)
	if !ok {
		return ParseFailed, false
	}
	var hi *NodeID
	inclusive := false
	if p.lookAheadConsume(token.DotDot) {
		inclusive = p.lookAheadConsume(token.Eq)
		bound, ok := p.ParseExpr(1)
		if !ok {
			return ParseFailed, false
		}
		hi = &bound
	}
	return p.NewValuePattern(lo, hi, inclusive, p.Node(lo).Span.Combine(p.span())), true
}

func (p *Parser) ParseIdent() (NodeID, bool) {
	t, ok := p.expect(token.Ident)
	if !ok {
		return ParseFailed, false
	}
	return p.NewIdent(t.Value, nil, t.Span), true
}

// ParseNumber parses an integer literal with an optional leading `-`, folding it
// into one Int node. The lexer makes `-` a Minus token, so contexts that take a
// bare integer (a negative literal, an enum tag) reassemble it here. Folding the
// sign keeps signed minimums (`I8 -128`) range-checking as the negated value.
func (p *Parser) ParseNumber() (NodeID, bool) {
	start, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	neg := start.Kind == token.Minus
	if neg {
		p.next()
	}
	n, ok := p.expectNumber()
	if !ok {
		return ParseFailed, false
	}
	if neg {
		n.Neg(n)
	}
	return p.NewInt(n, start.Span.Combine(p.span())), true
}

// ParseFloat parses a float literal with an optional leading `-`, folding the sign
// into one Float node so `-1.5` is a negative literal (like ParseNumber). That lets
// postfix bind to it and lets `let x F32 = -1.5` narrow like the positive form.
func (p *Parser) ParseFloat() (NodeID, bool) {
	start, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	neg := start.Kind == token.Minus
	if neg {
		p.next()
	}
	t, ok := p.expect(token.Float)
	if !ok {
		return ParseFailed, false
	}
	text := strings.ReplaceAll(t.Value, "_", "")
	if neg {
		text = "-" + text
	}
	f64, err := strconv.ParseFloat(text, 64)
	if err != nil {
		p.diagnostic(t.Span, "invalid float literal: %s", t.Value)
		return ParseFailed, false
	}
	// Round the source straight to F32 too; a nil pointer marks an F32 overflow, which
	// the type checker rejects once it knows the literal is F32.
	f32raw, _ := strconv.ParseFloat(text, 32)
	var f32 *float32
	if !math.IsInf(f32raw, 0) {
		f32val := float32(f32raw)
		f32 = &f32val
	}
	return p.NewFloat(&f64, f32, start.Span.Combine(p.span())), true
}

func (p *Parser) ParseIndexOrSubSlice(target NodeID, span base.Span) (NodeID, bool) {
	t, ok := p.next()
	if !ok {
		return ParseFailed, false
	}
	if t.Kind != token.LBracket {
		p.diagnostic(t.Span, "unexpected token: expected [, got %s", t.Kind)
		return ParseFailed, false
	}
	p.guard++
	defer func() { p.guard-- }()
	range_, isRange, ok := p.ParseRange()
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.RBracket); !ok {
		return ParseFailed, false
	}
	if isRange {
		return p.NewSubSlice(target, range_, span.Combine(p.span())), true
	}
	return p.NewIndex(target, range_, span.Combine(p.span())), true
}

// ParseRange parses a range (`..hi`, `lo..hi`, `lo..=hi`, `lo..`) or a plain expression.
// Returns (nodeID, isRange, ok). When isRange is false, nodeID is the parsed expression.
func (p *Parser) ParseRange() (nodeID NodeID, isRange bool, ok bool) {
	// `..hi` and `..=hi` omit lo.
	if next, ok := p.mayPeek(); ok && next.Kind == token.DotDot {
		range_, ok := p.parseRangeRHS(nil)
		return range_, true, ok
	}
	lo, ok := p.ParseExpr(0)
	if !ok {
		return ParseFailed, false, false
	}
	// ParseExpr already folds a trailing `..` into a Range value (general expression
	// position); recognize that so `s[lo..hi]` is a subslice, not an index.
	if _, isRange := p.Node(lo).Kind.(Range); isRange {
		return lo, true, true
	}
	if next, ok := p.mayPeek(); ok && next.Kind == token.DotDot {
		range_, ok := p.parseRangeRHS(&lo)
		return range_, true, ok
	}
	return lo, false, true
}

// ParseStmt parses a single statement: an assignment, a `break`/`continue`/
// `return`, or a bare expression. break, continue, return, and assignment are all
// statement-only, never nested inside a larger expression.
func (p *Parser) ParseStmt() (NodeID, bool) {
	t, ok := p.mayPeek()
	if !ok {
		return p.ParseExpr(0)
	}
	switch t.Kind { //nolint:exhaustive
	case token.Break:
		p.next()
		return p.NewBreak(t.Span), true
	case token.Continue:
		p.next()
		return p.NewContinue(t.Span), true
	case token.Return:
		return p.ParseReturn()
	default:
		// `_ = expr` discards the value. `_` is a statement-level form, so it
		// is recognized here, never inside ParseExpr.
		if t.Kind == token.Ident && t.Value == "_" {
			if next, ok := p.mayPeek1(); ok && next.Kind == token.Eq {
				p.next()
				p.next()
				value, ok := p.ParseExpr(0)
				if !ok {
					return ParseFailed, false
				}
				return p.NewDiscard(value, t.Span.Combine(p.span())), true
			}
		}
		expr, ok := p.ParseExpr(0)
		if !ok {
			return ParseFailed, false
		}
		return p.parseAssignTail(expr)
	}
}

// parseArgEntries parses a comma-separated list of positional/named (`name = expr`)
// arguments, stopping at and consuming `end`. The opening delimiter is the caller's
// to consume. Returns the value expressions and a parallel names slice (nil when no
// argument is named; otherwise names[i] is non-nil for a named arg). f-string format
// specifiers reuse this with `end` set to the interpolation closer.
func (p *Parser) parseArgEntries(end token.TokenKind) ([]NodeID, []*Name, bool) {
	p.guard++
	defer func() { p.guard-- }()
	args := []NodeID{}
	var names []*Name // lazily allocated on the first named argument
	for {
		t, ok := p.mayPeek()
		if !ok {
			return args, names, true
		}
		if t.Kind == end {
			p.next()
			return args, names, true
		}
		// A named argument is `ident = expr`. `==` is a comparison, so only a
		// single `=` separates a name from its value.
		var name *Name
		if t.Kind == token.Ident {
			if next, ok := p.mayPeek1(); ok && next.Kind == token.Eq {
				p.next()
				p.next()
				argName := buildName(t)
				name = &argName
			}
		}
		if name == nil && names != nil {
			p.diagnostic(t.Span, "positional argument after named argument")
			return args, names, false
		}
		if name != nil && names == nil {
			names = make([]*Name, len(args))
		}
		var expr NodeID
		if t, bare := p.bareAllocatorArg(end); bare {
			p.next()
			expr = p.NewIdent(t.Value, nil, t.Span)
		} else {
			expr, ok = p.ParseExpr(0)
			if !ok {
				return args, names, false
			}
		}
		args = append(args, expr)
		if names != nil {
			names = append(names, name)
		}
		t, ok = p.next()
		if !ok {
			return args, names, true
		}
		switch t.Kind { //nolint:exhaustive
		case token.Comma:
		case end:
			return args, names, true
		default:
			p.diagnostic(t.Span, "unexpected token: %s", t.Kind)
			return args, names, false
		}
	}
}

// bareAllocatorArg returns the next argument when it is an allocator written as
// the bare `@name`, the only form that names one. Anything continuing from
// there is an ordinary expression that happens to start at an allocator,
// `f(@a.closure(..))` above all, and belongs to ParseExpr.
func (p *Parser) bareAllocatorArg(end token.TokenKind) (*token.Token, bool) {
	t, ok := p.mayPeek()
	if !ok || t.Kind != token.AllocatorIdent {
		return nil, false
	}
	after, ok := p.mayPeek1()
	if !ok || (after.Kind != token.Comma && after.Kind != end) {
		return nil, false
	}
	return t, true
}

// parseStringLiteral turns a (non-f) String token into a String node. The lexer
// keeps the text between the quotes verbatim, so the modifier, the multi-line
// rules and the escapes are all resolved here. F-strings arrive as structured
// tokens and go through parseFString instead.
func (p *Parser) parseStringLiteral(t *token.Token) (NodeID, bool) {
	_, bytes, multiline, ok := p.stringModifiers(t)
	if !ok {
		return ParseFailed, false
	}
	raw := []rune(t.Value)
	if multiline {
		raw, ok = p.dedentMultiline(raw, t.Span)
		if !ok {
			return ParseFailed, false
		}
	}
	value, ok := p.unescapeSegment(raw, bytes, multiline, t.Span)
	if !ok {
		return ParseFailed, false
	}
	return p.NewString(value, bytes, t.Span), true
}

// stringModifiers reads the leading modifier letters of a string lexeme and
// returns the f/b/m flags. The modifiers must appear in the order f, b, m, each
// at most once.
func (p *Parser) stringModifiers(t *token.Token) (fstr, bytes, multiline, ok bool) {
	const order = "fbm"
	content := t.Span.Source.Content
	pos := 0
	for i := t.Span.Start; i < len(content) && unicode.IsLetter(content[i]); i++ {
		c := content[i]
		at := strings.IndexRune(order, c)
		if at < 0 {
			p.diagnostic(t.Span, "unknown string modifier %q", string(c))
			return false, false, false, false
		}
		if at < pos {
			p.diagnostic(t.Span, "string modifiers must be written in the order f, b, m, each at most once")
			return false, false, false, false
		}
		pos = at + 1
		switch c {
		case 'f':
			fstr = true
		case 'b':
			bytes = true
		case 'm':
			multiline = true
		}
	}
	return fstr, bytes, multiline, true
}

// unescapeSegment decodes escapes and line continuations in raw string text.
// raw is one stretch of literal text: the whole string for a plain literal, or a
// single between-interpolation run for an f-string.
func (p *Parser) unescapeSegment(raw []rune, bytes, multiline bool, span base.Span) (string, bool) {
	out := []byte{}
	idx := 0
	for idx < len(raw) {
		c := raw[idx]
		if c == '\\' {
			// A backslash, optional trailing horizontal whitespace, then a newline
			// continues the line, dropping the next line's leading whitespace. Any
			// other whitespace after the backslash is an error.
			ws := idx + 1
			for ws < len(raw) && (raw[ws] == ' ' || raw[ws] == '\t') {
				ws++
			}
			if ws < len(raw) && raw[ws] == '\n' {
				idx = ws + 1
				for idx < len(raw) && (raw[idx] == ' ' || raw[idx] == '\t') {
					idx++
				}
				continue
			}
			if ws > idx+1 {
				p.diagnostic(span, "expected a newline after a line-continuation backslash")
				return "", false
			}
			r, next, errMsg := token.ParseEscape(raw, idx, '"')
			if errMsg != "" {
				p.diagnostic(span, "%s", errMsg)
				return "", false
			}
			// In a bytes literal `\xNN` is a raw byte, not a utf-8 encoded rune.
			if bytes && raw[idx+1] == 'x' {
				out = append(out, byte(r))
			} else {
				out = utf8.AppendRune(out, r)
			}
			idx = next
			continue
		}
		if c == '\n' && !multiline {
			p.diagnostic(span, "newline in single-line string; use a multi-line string")
			return "", false
		}
		out = utf8.AppendRune(out, c)
		idx++
	}
	return string(out), true
}

// dedentMultiline applies the m"..." rules to the raw content: the opening quote
// must be followed by a newline and the closing quote must sit on its own line.
// Both framing newlines are dropped. The closing quote's own indentation, which
// must be spaces, sets the left margin: that many leading spaces are removed from
// every line, and any non-space character to the left of that column on any line
// is an error. raw still holds escapes verbatim, so only real newlines split lines.
func (p *Parser) dedentMultiline(raw []rune, span base.Span) ([]rune, bool) {
	open := 0
	for open < len(raw) && (raw[open] == ' ' || raw[open] == '\t') {
		open++
	}
	if open >= len(raw) || raw[open] != '\n' {
		p.diagnostic(span, "multi-line string: the opening quote must be followed by a newline")
		return nil, false
	}
	// Everything after the last newline is the closing quote's own line. It sets the
	// left margin and must be spaces only; any other character (content or a tab) is
	// a non-space to the left of the closing quote.
	end := len(raw)
	for raw[end-1] != '\n' {
		end--
	}
	margin := raw[end:]
	for _, r := range margin {
		if r != ' ' {
			p.diagnostic(span, "multi-line string: only spaces may appear to the left of the closing quote")
			return nil, false
		}
	}
	if end-1 == open {
		return []rune{}, true
	}

	var lines [][]rune
	lineStart := open + 1
	for i := open + 1; i <= end-1; i++ {
		if i == end-1 || raw[i] == '\n' {
			lines = append(lines, raw[lineStart:i])
			lineStart = i + 1
		}
	}

	out := []rune{}
	for li, line := range lines {
		if li > 0 {
			out = append(out, '\n')
		}
		strip := min(len(margin), len(line))
		for c := range strip {
			if line[c] != ' ' {
				p.diagnostic(span, "multi-line string: only spaces may appear to the left of the closing quote")
				return nil, false
			}
		}
		out = append(out, line[strip:]...)
	}
	return out, true
}

func (p *Parser) parseRangeRHS(lo *NodeID) (NodeID, bool) {
	dotDot, ok := p.expect(token.DotDot)
	if !ok {
		return ParseFailed, false
	}
	rangeSpan := dotDot.Span
	if lo != nil {
		rangeSpan = p.Node(*lo).Span.Combine(rangeSpan)
	}
	inclusive := false
	if next, ok := p.mayPeek(); ok && next.Kind == token.Eq {
		p.next()
		inclusive = true
	}
	var hi *NodeID
	if next, ok := p.mayPeek(); ok && next.Kind != token.RBracket && next.Kind != token.LCurly {
		hiExpr, ok := p.ParseExpr(0)
		if !ok {
			return ParseFailed, false
		}
		hi = &hiExpr
		rangeSpan = rangeSpan.Combine(p.Node(hiExpr).Span)
	}
	if inclusive && hi == nil {
		p.diagnostic(dotDot.Span, "inclusive range (..=) requires an upper bound")
		return ParseFailed, false
	}
	return p.NewRange(lo, hi, inclusive, rangeSpan), true
}

// parseFunLitParams parses function parameters for function literals,
// allowing parameter types to be omitted (inferred from context).
// An omitted type becomes an InferredType node.
func (p *Parser) parseFunLitParams() ([]NodeID, bool) { //nolint:funlen
	if _, ok := p.expect(token.LParen); !ok {
		return nil, false
	}
	funParams := []NodeID{}
	seenDefault := false
	for {
		t, ok := p.mayPeek()
		if !ok {
			return funParams, true
		}
		switch t.Kind { //nolint:exhaustive
		case token.Ident, token.AllocatorIdent:
			nameToken, ok := p.next()
			if !ok {
				return funParams, false
			}
			name := buildName(nameToken)
			// Check if a type follows. If the next token is ',', ')', or '=', the type is omitted.
			type_ := p.NewInferredType(name.Span)
			noescape := false
			nostore := false
			if next, ok := p.mayPeek(); ok &&
				next.Kind != token.Comma && next.Kind != token.RParen && next.Kind != token.Eq {
				noescape = p.lookAheadConsume(token.Noescape)
				nostore = p.lookAheadConsume(token.Nostore)
				parsed, ok := p.ParseType()
				if !ok {
					p.diagnostic(t.Span, "expected type, got %s", t.Kind)
					return funParams, false
				}
				type_ = parsed
			}
			var defaultVal *NodeID
			if next, ok := p.mayPeek(); ok && next.Kind == token.Eq {
				p.next()
				expr, ok := p.ParseExpr(0)
				if !ok {
					return funParams, false
				}
				defaultVal = &expr
				seenDefault = true
			} else if seenDefault {
				p.diagnostic(name.Span, "parameters with default values must be last")
				return funParams, false
			}
			param := p.NewFunParam(name, type_, defaultVal, noescape, nostore, name.Span.Combine(p.span()))
			funParams = append(funParams, param)
			// After a parameter, the next token must be a comma or closing paren.
			t, ok := p.mayPeek()
			if !ok {
				return funParams, true
			}
			switch t.Kind { //nolint:exhaustive
			case token.Comma:
				p.next()
			case token.RParen:
				p.next()
				return funParams, true
			default:
				p.diagnostic(t.Span, "expected ',' or ')' after parameter, got %s", t.Kind)
				return funParams, false
			}
		case token.RParen:
			p.next()
			return funParams, true
		default:
			p.diagnostic(t.Span, "unexpected token: %s", t.Kind)
			return funParams, false
		}
	}
}

// buildName is the Name a token spells: its text, its span, and whether it
// was written as an @-identifier.
func buildName(t *token.Token) Name {
	return Name{t.Value, t.Span, t.Kind == token.AllocatorIdent}
}

// lookAheadDecl reports whether a run of tokens from the modifier set followed
// by kw sits ahead. It only answers which declaration the run introduces; the
// declaration's own parse enforces which modifiers it takes and in what order.
func (p *Parser) lookAheadDecl(kw token.TokenKind, modifiers ...token.TokenKind) bool {
	pos := p.pos
	for {
		i := p.nth(pos, 0)
		if i >= len(p.tokens) {
			return false
		}
		if !slices.Contains(modifiers, p.tokens[i].Kind) {
			return p.tokens[i].Kind == kw
		}
		pos = i + 1
	}
}

// lookAheadTypeDecl checks if the next tokens form a type declaration with the
// given keyword (struct, union or enum): [pub] [nocopy] [unsafe] [sync|unsync] kw.
func (p *Parser) lookAheadTypeDecl(kw token.TokenKind) bool {
	return p.lookAheadDecl(kw, token.Pub, token.Nocopy, token.Unsafe, token.Sync, token.Unsync)
}

func (p *Parser) parseSyncMode() SyncMode {
	if p.lookAheadConsume(token.Sync) {
		return SyncSync
	}
	if p.lookAheadConsume(token.Unsync) {
		return SyncUnsync
	}
	return SyncNone
}

// Parse a `try`, with its `is` and `else` when withElse is set.
//
// A `try` written directly after another one only unwraps: the `is` and the
// `else` after the chain belong to the outermost `try`. Wrapped in
// parentheses, the inner `try` takes an `else` of its own.
func (p *Parser) parseTry(withElse bool) (NodeID, bool) {
	t, ok := p.expect(token.Try)
	if !ok {
		return ParseFailed, false
	}
	span := t.Span
	var expr NodeID
	if p.lookAhead(token.Try) {
		expr, ok = p.parseTry(false)
	} else {
		expr, ok = p.ParseExpr(0)
	}
	if !ok {
		return ParseFailed, false
	}
	if !withElse {
		return p.NewTry(expr, nil, nil, span.Combine(p.span())), true
	}
	var is *NodeID
	if next, ok := p.mayPeek(); ok && next.Kind == token.Is {
		p.next()
		pattern, ok := p.ParseType()
		if !ok {
			return ParseFailed, false
		}
		if p.lookAhead(token.Dot, token.Ident) {
			p.diagnostic(p.span(), "`try ... is` expects a whole enum subset, not a qualified variant")
			return ParseFailed, false
		}
		is = &pattern
	}
	// An `else [name]:` belongs to an enclosing match arm, not to the try.
	var else_ *TryElse
	if next, ok := p.mayPeek(); ok && next.Kind == token.Else && !p.isMatchElse() {
		p.next()
		var binding *Name
		if next, ok := p.mayPeek(); ok && next.Kind == token.Ident {
			p.next()
			b := buildName(next)
			binding = &b
		}
		body, ok := p.ParseBlock()
		if !ok {
			return ParseFailed, false
		}
		else_ = &TryElse{Binding: binding, Body: body}
	}
	return p.NewTry(expr, is, else_, span.Combine(p.span())), true
}

func (p *Parser) parseMatchArms() ([]MatchArm, *MatchElse, bool) {
	var arms []MatchArm
	for {
		t, ok := p.mayPeek()
		if !ok || t.Kind == token.RCurly {
			return arms, nil, true
		}
		if t.Kind == token.Else {
			p.next()
			else_, ok := p.parseMatchElse()
			if !ok {
				return nil, nil, false
			}
			return arms, else_, true
		}
		if t.Kind != token.Case {
			p.diagnostic(t.Span, "expected case or else, got %s", t.Kind)
			return nil, nil, false
		}
		p.next()
		pattern, ok := p.parseMatchPattern()
		if !ok {
			return nil, nil, false
		}
		patterns := []NodeID{pattern}
		// `case A or B:` groups variants into one arm.
		for next, ok := p.mayPeek(); ok && next.Kind == token.Or; next, ok = p.mayPeek() {
			p.next()
			alt, ok := p.parseMatchPattern()
			if !ok {
				return nil, nil, false
			}
			patterns = append(patterns, alt)
		}
		binding, ref, mut, guard, body, ok := p.parseMatchArmBindingAndBody()
		if !ok {
			return nil, nil, false
		}
		if len(patterns) > 1 && guard != nil {
			p.diagnostic(p.Node(*guard).Span, "a guard cannot be combined with an or-pattern")
			return nil, nil, false
		}
		arms = append(arms, MatchArm{
			Patterns: patterns, Binding: binding, Ref: ref, Mut: mut, Guard: guard, Body: body,
		})
	}
}

func (p *Parser) parseEnumVariant() (NodeID, bool) {
	nameTok, ok := p.expect(token.Ident)
	if !ok {
		return ParseFailed, false
	}
	span := nameTok.Span
	name := buildName(nameTok)
	var args []NodeID
	var argNames []*Name
	if next, ok := p.mayPeek(); ok && next.Kind == token.LParen {
		args, argNames, ok = p.ParseCallArgs()
		if !ok {
			return ParseFailed, false
		}
	}
	var tag *NodeID
	if next, ok := p.mayPeek(); ok && next.Kind == token.Eq {
		p.next()
		// A bare int literal, not an expression: `|` would otherwise be parsed as bit-or.
		num, ok := p.ParseNumber()
		if !ok {
			return ParseFailed, false
		}
		tag = &num
	}
	return p.NewEnumVariant(name, args, argNames, tag, span.Combine(p.span())), true
}

// parseMatchPattern parses a match arm pattern: a type (union variant or whole
// enum subset) optionally followed by `.variant` for a qualified enum variant
// (`Color.red`, `ord.Color.red`).
func (p *Parser) parseMatchPattern() (NodeID, bool) {
	pattern, ok := p.ParseType()
	if !ok {
		return ParseFailed, false
	}
	if p.lookAhead(token.Dot, token.Ident) {
		_, _ = p.next()
		variant, _ := p.next()
		return p.NewVariantPattern(
			pattern, buildName(variant), p.Node(pattern).Span.Combine(variant.Span),
		), true
	}
	return pattern, true
}

func (p *Parser) parseMatchElse() (*MatchElse, bool) {
	binding, ref, mut, guard, body, ok := p.parseMatchArmBindingAndBody()
	if !ok {
		return nil, false
	}
	if guard != nil {
		p.diagnostic(p.Node(*guard).Span, "else arm cannot have a guard condition")
		return nil, false
	}
	return &MatchElse{Binding: binding, Ref: ref, Mut: mut, Body: body}, true
}

func (p *Parser) parseMatchArmBindingAndBody() (*Name, bool, bool, *NodeID, NodeID, bool) {
	var ref, mut bool
	if next, ok := p.mayPeek(); ok && next.Kind == token.Amp {
		p.next()
		ref = true
		if m, ok := p.mayPeek(); ok && m.Kind == token.Mut {
			p.next()
			mut = true
		}
	}
	var binding *Name
	if next, ok := p.mayPeek(); ok && next.Kind == token.Ident {
		p.next()
		b := buildName(next)
		binding = &b
	} else if ref {
		p.diagnostic(p.span(), "expected a binding name after `&` in match arm")
		return nil, false, false, nil, ParseFailed, false
	}
	var guard *NodeID
	if next, ok := p.mayPeek(); ok && next.Kind == token.If {
		p.next()
		guardExpr, ok := p.ParseExpr(0)
		if !ok {
			return nil, false, false, nil, ParseFailed, false
		}
		guard = &guardExpr
	}
	if _, ok := p.expect(token.Colon); !ok {
		return nil, false, false, nil, ParseFailed, false
	}
	bodyExprs, ok := p.parseCaseBody()
	if !ok {
		return nil, false, false, nil, ParseFailed, false
	}
	bodySpan := p.span()
	if len(bodyExprs) > 0 {
		bodySpan = p.Node(bodyExprs[0]).Span.Combine(p.span())
	}
	body := p.NewBlock(bodyExprs, bodySpan)
	return binding, ref, mut, guard, body, true
}

func (p *Parser) parseCaseBody() ([]NodeID, bool) {
	var exprs []NodeID
	for {
		t, ok := p.mayPeek()
		if !ok || t.Kind == token.RCurly || t.Kind == token.Case || t.Kind == token.Else {
			return exprs, true
		}
		expr, ok := p.ParseStmt()
		if !ok {
			return nil, false
		}
		exprs = append(exprs, expr)
	}
}

// parseDefer parses a `defer { ... }` block statement. defer is a statement, valid
// only as a block element: ParsePrimaryExpr rejects it in expression position, so it
// is always a direct child of a block, which is where genBlock collects defers to run
// at scope exit.
func (p *Parser) parseDefer() (NodeID, bool) {
	t, ok := p.expect(token.Defer)
	if !ok {
		return ParseFailed, false
	}
	block, ok := p.ParseBlock()
	if !ok {
		return ParseFailed, false
	}
	return p.NewDefer(block, t.Span.Combine(p.span())), true
}

// parseAssignTail turns a just-parsed expression into an assignment statement
// when an `=` or compound-assignment operator follows on the same line.
// Assignment is a statement, not an expression: it is recognized only at the
// statement level, never inside ParseExpr, so `let x = a = b` is rejected and a
// stray `=` cannot hide inside a value position.
func (p *Parser) parseAssignTail(lhs NodeID) (NodeID, bool) {
	if p.newlineAhead() {
		return lhs, true
	}
	t, ok := p.mayPeek()
	if !ok {
		return lhs, true
	}
	span := p.Node(lhs).Span
	if t.Kind == token.Eq {
		p.next()
		rhs, ok := p.ParseExpr(0)
		if !ok {
			return ParseFailed, false
		}
		return p.NewAssign(lhs, rhs, span.Combine(p.span())), true
	}
	if op, ok := compoundAssignOps[t.Kind]; ok {
		p.next()
		rhs, ok := p.ParseExpr(0)
		if !ok {
			return ParseFailed, false
		}
		return p.NewCompoundAssign(op, lhs, rhs, span.Combine(p.span())), true
	}
	return lhs, true
}

// Report whether `x(..)` builds a type rather than calling a function: a
// capitalized name, `Point(..)`, or a capitalized member of a module,
// `io.Printer(..)`.
//
// A qualified type names one module, so what the member is read off has to be
// that module's name. `d.e.E(..)` reads a member of a value and calls it,
// which is what stands written and the only reading later stages have.
func (p *Parser) isStructTarget(nodeID NodeID) bool {
	switch kind := p.Node(nodeID).Kind.(type) {
	case Ident:
		return len(kind.Name) > 0 && unicode.IsUpper(rune(kind.Name[0]))
	case FieldAccess:
		if _, namesModule := p.Node(kind.Target).Kind.(Ident); !namesModule {
			return false
		}
		name := kind.Field.Name
		return len(name) > 0 && unicode.IsUpper(rune(name[0]))
	default:
		return false
	}
}

// parseArrayConstruction parses the tail of `[N of v]` / `[N uninit T]` after the
// count expression. `of`/`uninit` are contextual keywords lexed as identifiers.
func (p *Parser) parseArrayConstruction(count NodeID, span base.Span) (NodeID, bool) {
	kw, ok := p.next()
	if !ok {
		return ParseFailed, false
	}
	if kw.Kind != token.Ident || (kw.Value != "of" && kw.Value != "uninit") {
		p.diagnostic(kw.Span, "unexpected token: expected of or uninit, got %s", kw.Kind)
		return ParseFailed, false
	}
	// The count was read as an expression, and only the two forms a length
	// takes anywhere else are one: a literal, or a value parameter's name.
	length := false
	switch kind := p.Node(count).Kind.(type) {
	case Int:
		length = true
	case Ident:
		length = len(kind.TypeArgs) == 0
	}
	if !length {
		p.diagnostic(p.Node(count).Span, "array length must be an integer literal or a value parameter")
		return ParseFailed, false
	}
	if kw.Value == "of" {
		value, ok := p.ParseExpr(0)
		if !ok {
			return ParseFailed, false
		}
		if _, ok := p.expect(token.RBracket); !ok {
			return ParseFailed, false
		}
		return p.NewArrayFill(count, value, span.Combine(p.span())), true
	}
	elem, ok := p.ParseType()
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.RBracket); !ok {
		return ParseFailed, false
	}
	return p.NewArrayUninit(count, elem, span.Combine(p.span())), true
}

// closeTypeAngle takes the `>` that closes a type-argument or type-parameter
// list off the token the parser looked at, and reports whether that token
// carried one. The lexer reads a run of `>` and a trailing `=` as a single
// token, so `Foo<Bar<T>>` closes two lists on one `>>` and `Foo<T>=` closes one
// on a `>=`. What is left of the run is written back in place, for the
// enclosing list or the expression that follows.
func (p *Parser) closeTypeAngle(t *token.Token) bool {
	var rest token.TokenKind
	switch t.Kind { //nolint:exhaustive
	case token.Gt:
		p.next()
		return true
	case token.Gte:
		rest = token.Eq
	case token.GtGt:
		rest = token.Gt
	case token.GtGtEq:
		rest = token.Gte
	default:
		return false
	}
	p.tokens[p.nth(p.pos, 0)].Kind = rest
	return true
}

func (p *Parser) parseTypeParams() ([]NodeID, bool) {
	if t, ok := p.mayPeek(); !ok || t.Kind != token.Lt {
		return nil, true
	}
	open, _ := p.next()
	params := []NodeID{}
	hasDefault := false
	for {
		t, ok := p.mustPeek()
		if !ok {
			return nil, false
		}
		if p.closeTypeAngle(t) {
			if len(params) == 0 {
				p.diagnostic(open.Span.Combine(t.Span), "empty type parameter list")
				return nil, false
			}
			return params, true
		}
		if len(params) > 0 {
			if _, ok := p.expect(token.Comma); !ok {
				return nil, false
			}
		}
		isSync := p.parseSyncMode()
		t, ok = p.next()
		if !ok {
			return nil, false
		}
		if t.Kind != token.TypeIdent && t.Kind != token.Ident {
			kinds := token.PrettyPrintTokenKinds([]token.TokenKind{token.TypeIdent, token.Ident})
			p.diagnostic(t.Span, "unexpected token: expected one of %s, got %s", kinds, t.Kind)
			return nil, false
		}
		// A lowercase name declares a value parameter, and what follows it is
		// the value's type, which is not optional the way a shape constraint
		// is: `<size Int>`.
		value := t.Kind == token.Ident
		var constraint *NodeID
		if next, ok := p.mayPeek(); value ||
			(ok && (next.Kind == token.TypeIdent || p.lookAhead(token.Ident, token.Dot))) {
			c, ok := p.ParseType()
			if !ok {
				return nil, false
			}
			constraint = &c
		}
		var defaultType *NodeID
		if next, ok := p.mayPeek(); ok && next.Kind == token.Eq {
			p.next()
			d, ok := p.parseTypeArg()
			if !ok {
				return nil, false
			}
			defaultType = &d
			hasDefault = true
		} else if hasDefault {
			p.diagnostic(t.Span, "type parameters with defaults must be last")
			return nil, false
		}
		params = append(params, p.NewTypeParam(buildName(t), constraint, defaultType, isSync, value, t.Span))
	}
}

// Parse a `<...>` argument list, or nothing when no `<` is ahead.
//
// `<` is also the comparison operator, so a list is only ever opened where a
// comparison cannot stand: after a type name, in type position, and after the
// `.` separator of `id.<Int>(x)`. Nothing has to look past the list to know
// what it is.
func (p *Parser) parseTypeArgs() ([]NodeID, bool) {
	if t, ok := p.mayPeek(); !ok || t.Kind != token.Lt {
		return nil, true
	}
	open, _ := p.next()
	args := []NodeID{}
	for {
		t, ok := p.mustPeek()
		if !ok {
			return nil, false
		}
		if p.closeTypeAngle(t) {
			if len(args) == 0 {
				p.diagnostic(open.Span.Combine(t.Span), "empty type argument list")
				return nil, false
			}
			return args, true
		}
		if len(args) > 0 {
			if _, ok := p.expect(token.Comma); !ok {
				return nil, false
			}
		}
		arg, ok := p.parseTypeArg()
		if !ok {
			return nil, false
		}
		args = append(args, arg)
	}
}

// Parse one argument of a `<...>` list, which is also what an array length is.
//
// It is a type, or a value: an integer literal or the lowercase name of a
// value parameter.
func (p *Parser) parseTypeArg() (NodeID, bool) {
	t, ok := p.mustPeek()
	if !ok {
		return ParseFailed, false
	}
	switch t.Kind { //nolint:exhaustive
	case token.Number:
		return p.ParseNumber()
	case token.Ident:
		if !p.lookAhead(token.Ident, token.Dot) {
			p.next()
			return p.NewIdent(t.Value, nil, t.Span), true
		}
	}
	return p.ParseType()
}

func (p *Parser) parseFunDecl(extern bool) (FunDecl, base.Span, bool) {
	t, ok := p.expect(token.Fun)
	if !ok {
		return FunDecl{}, base.Span{}, false
	}
	var owner *Name
	var name Name
	peek, ok := p.mustPeek()
	if !ok {
		return FunDecl{}, base.Span{}, false
	}
	if peek.Kind == token.TypeIdent {
		ns, ok := p.expect(token.TypeIdent)
		if !ok {
			return FunDecl{}, base.Span{}, false
		}
		if _, ok := p.expect(token.Dot); !ok {
			return FunDecl{}, base.Span{}, false
		}
		method, ok := p.expectIdentOrKeyword()
		if !ok {
			return FunDecl{}, base.Span{}, false
		}
		ownerName := buildName(ns)
		owner = &ownerName
		name = buildName(method)
	} else {
		ident, ok := p.expect(token.Ident)
		if !ok {
			return FunDecl{}, base.Span{}, false
		}
		name = buildName(ident)
	}
	typeParams, ok := p.parseTypeParams()
	if !ok {
		return FunDecl{}, base.Span{}, false
	}
	params, variadic, ok := p.ParseFunParams()
	if !ok {
		return FunDecl{}, base.Span{}, false
	}
	if variadic != nil && !extern {
		p.diagnostic(name.Span, "a function that is not extern cannot take `...`")
		variadic = nil
	}
	noescapeReturn := p.lookAheadConsume(token.Noescape)
	nostoreReturn := p.lookAheadConsume(token.Nostore)
	returnType, ok := p.ParseType()
	if !ok {
		return FunDecl{}, base.Span{}, false
	}
	return FunDecl{
		Owner: owner, Name: name, ExternName: "", TypeParams: typeParams, Params: params, Variadic: variadic,
		ReturnType: returnType, Pub: false, Builtin: false, Extern: false, Unsafe: false, Sync: SyncNone,
		NoescapeReturn: noescapeReturn, NostoreReturn: nostoreReturn,
	}, t.Span, true
}

func (p *Parser) parseFunLiteral(sync SyncMode) (NodeID, bool) { //nolint:funlen
	t, ok := p.expect(token.Fun)
	if !ok {
		return ParseFailed, false
	}
	// Parse optional capture list: fun[a, &b, &mut c](params) ...
	var captures []NodeID
	if peek, peekOK := p.mayPeek(); peekOK && peek.Kind == token.LBracket {
		p.next()
		for {
			if peek, peekOK := p.mayPeek(); peekOK && peek.Kind == token.RBracket {
				p.next()
				break
			}
			if len(captures) > 0 {
				if _, ok := p.expect(token.Comma); !ok {
					return ParseFailed, false
				}
			}
			mode := CaptureByValue
			var amp *token.Token
			if peek, peekOK := p.mayPeek(); peekOK && peek.Kind == token.Amp {
				p.next()
				amp = peek
				if peek2, peekOK2 := p.mayPeek(); peekOK2 && peek2.Kind == token.Mut {
					p.next()
					mode = CaptureByMutRef
				} else {
					mode = CaptureByRef
				}
			}
			var name Name
			if peek, peekOK := p.mayPeek(); peekOK && peek.Kind == token.AllocatorIdent {
				p.next()
				name = buildName(peek)
			} else {
				ident, ok := p.expect(token.Ident)
				if !ok {
					return ParseFailed, false
				}
				name = buildName(ident)
			}
			capSpan := name.Span
			if amp != nil {
				capSpan = amp.Span.Combine(name.Span)
			}
			captures = append(captures, p.NewCapture(name, mode, capSpan))
		}
	}
	params, ok := p.parseFunLitParams()
	if !ok {
		return ParseFailed, false
	}
	// Return type is optional for function literals. If the next token starts
	// a block, the return type will be inferred from context.
	returnType := p.NewInferredType(p.span())
	noescapeReturn := false
	nostoreReturn := false
	if peek, peekOK := p.mayPeek(); peekOK && peek.Kind != token.LCurly {
		noescapeReturn = p.lookAheadConsume(token.Noescape)
		nostoreReturn = p.lookAheadConsume(token.Nostore)
		parsed, ok := p.ParseType()
		if !ok {
			return ParseFailed, false
		}
		returnType = parsed
	}
	body, ok := p.ParseBlock()
	if !ok {
		return ParseFailed, false
	}
	span := t.Span.Combine(p.span())
	return p.NewFunLit(captures, params, returnType, body, sync, noescapeReturn, nostoreReturn, span), true
}

func (p *Parser) parseCompIf(parseBody func() ([]NodeID, bool)) (NodeID, bool) {
	t, ok := p.expect(token.HashIf)
	if !ok {
		return ParseFailed, false
	}
	span := t.Span
	cond, ok := p.ParseExpr(0)
	if !ok {
		return ParseFailed, false
	}
	body, ok := parseBody()
	if !ok {
		return ParseFailed, false
	}
	if _, ok := p.expect(token.HashEnd); !ok {
		return ParseFailed, false
	}
	return p.NewCompIf(cond, body, span.Combine(p.span())), true
}

func (p *Parser) diagnostic(span base.Span, msg string, msgArgs ...any) {
	p.Diagnostics = append(p.Diagnostics, *base.NewDiagnostic(span, msg, msgArgs...))
}

// nth returns the index of the n-th (0-based) non-Newline token at or after the
// given index, or len(tokens) if there are fewer than n+1 of them. Every token
// accessor goes through it, so newlines are invisible to all but newlineAhead.
func (p *Parser) nth(from, n int) int {
	for from < len(p.tokens) {
		if p.tokens[from].Kind != token.Newline {
			if n == 0 {
				return from
			}
			n--
		}
		from++
	}
	return from
}

// newlineAhead reports whether a line break sits before the next token. Only the
// two expression-continuation loops consult it, to end a statement. The guard
// depth makes it false inside `(`/`[`/an f-string interpolation, where line
// breaks are insignificant.
func (p *Parser) newlineAhead() bool {
	return p.guard == 0 && p.pos < len(p.tokens) && p.tokens[p.pos].Kind == token.Newline
}

func (p *Parser) next() (*token.Token, bool) {
	i := p.nth(p.pos, 0)
	if i >= len(p.tokens) || p.tokens[i].Kind == token.EOF {
		p.diagnostic(p.span(), "unexpected end of file")
		return nil, false
	}
	p.pos = i + 1
	return &p.tokens[i], true
}

func (p *Parser) mayPeek() (*token.Token, bool) {
	i := p.nth(p.pos, 0)
	if i >= len(p.tokens) || p.tokens[i].Kind == token.EOF {
		return nil, false
	}
	return &p.tokens[i], true
}

func (p *Parser) isMatchElse() bool {
	after, ok := p.mayPeek1()
	if !ok {
		return false
	}
	if after.Kind == token.Colon {
		return true
	}
	if after.Kind == token.Ident {
		i := p.nth(p.pos, 2)
		return i < len(p.tokens) && p.tokens[i].Kind == token.Colon
	}
	return false
}

// mayPeek1 peeks at the token after the current one (2-token lookahead).
// The grammar is LL(1)-equivalent (can be left-factored), but a bounded
// 2-token lookahead is sometimes more practical.
func (p *Parser) mayPeek1() (*token.Token, bool) {
	i := p.nth(p.pos, 1)
	if i >= len(p.tokens) || p.tokens[i].Kind == token.EOF {
		return nil, false
	}
	return &p.tokens[i], true
}

// lookAhead checks whether the next tokens match the given kinds.
func (p *Parser) lookAhead(kinds ...token.TokenKind) bool {
	pos := p.pos
	for _, kind := range kinds {
		pos = p.nth(pos, 0)
		if pos >= len(p.tokens) || p.tokens[pos].Kind == token.EOF || p.tokens[pos].Kind != kind {
			return false
		}
		pos++
	}
	return true
}

// lookAheadConsume checks whether the next tokens match the given kinds
// and consumes them if they do.
func (p *Parser) lookAheadConsume(kinds ...token.TokenKind) bool {
	pos := p.pos
	for _, kind := range kinds {
		pos = p.nth(pos, 0)
		if pos >= len(p.tokens) || p.tokens[pos].Kind != kind {
			return false
		}
		pos++
	}
	p.pos = pos
	return true
}

// Same as `peek()` but adds a diagnostic if there are no more tokens.
func (p *Parser) mustPeek() (*token.Token, bool) {
	t, ok := p.mayPeek()
	if !ok {
		p.diagnostic(p.span(), "unexpected end of file")
		return nil, false
	}
	return t, ok
}

func (p *Parser) expect(kind token.TokenKind) (*token.Token, bool) {
	t, ok := p.next()
	if !ok {
		// `next()` already emitted the EOF diagnostic; don't duplicate it.
		return nil, false
	}
	if t.Kind != kind {
		p.diagnostic(p.span(), "unexpected token: expected %s, got %s", kind, t.Kind)
		return nil, false
	}
	return t, true
}

// expectIdentOrKeyword consumes the next token if it is an identifier or a keyword,
// returning it as an Ident token with the keyword's name as its value.
func (p *Parser) expectIdentOrKeyword() (*token.Token, bool) {
	t, ok := p.next()
	if !ok {
		return nil, false
	}
	if t.Kind == token.Ident {
		return t, true
	}
	if name, ok := token.KeywordNames[t.Kind]; ok {
		t.Value = name
		return t, true
	}
	p.diagnostic(p.span(), "unexpected token: expected %s, got %s", token.Ident, t.Kind)
	return nil, false
}

func (p *Parser) expectNumber() (*big.Int, bool) {
	t, ok := p.expect(token.Number)
	if !ok {
		return nil, false
	}
	s := t.Value
	intBase := 10
	switch {
	case strings.HasPrefix(s, "0x"):
		s = s[2:]
		intBase = 16
	case strings.HasPrefix(s, "0o"):
		s = s[2:]
		intBase = 8
	case strings.HasPrefix(s, "0b"):
		s = s[2:]
		intBase = 2
	}
	s = strings.ReplaceAll(s, "_", "")
	n, valid := new(big.Int).SetString(s, intBase)
	if !valid {
		p.diagnostic(t.Span, "invalid number: %s", t.Value)
		return nil, false
	}
	return n, true
}

func (p *Parser) span() base.Span {
	i := min(max(p.pos-1, 0), len(p.tokens)-1)
	for i > 0 && p.tokens[i].Kind == token.Newline {
		i--
	}
	return p.tokens[i].Span
}
