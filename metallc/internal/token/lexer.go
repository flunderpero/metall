package token

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/flunderpero/metall/metallc/internal/base"
)

type TokenKind int

const (
	AllocatorIdent TokenKind = iota + 1
	Amp
	AmpEq
	And
	Break
	Caret
	CaretEq
	Case
	Colon
	Comma
	Comment
	Continue
	Defer
	Dot
	DotDot
	Ellipsis
	Else
	Enum
	EOF
	Error
	Eq
	EqEq
	Excl
	Export
	Extern
	False
	Float
	For
	FStringStart
	FStringText
	FStringEnd
	FExprStart
	FExprEnd
	Fun
	Gt
	Gte
	GtGt
	GtGtEq
	HashEnd
	HashIf
	Ident
	If
	In
	InvalidAllocatorIdent
	Is
	LBracket
	LCurly
	Let
	LParen
	Lt
	Lte
	Match
	Minus
	MinusEq
	MinusPercent
	MinusPercentEq
	Mut
	Neq
	Newline
	Noescape
	Nostore
	Nocopy
	Not
	Number
	Or
	Percent
	PercentEq
	Pipe
	PipeEq
	Plus
	PlusEq
	PlusPercent
	PlusPercentEq
	Pub
	Question
	RBracket
	RCurly
	Return
	RParen
	Rune
	Shape
	LtLt
	LtLtEq
	Slash
	SlashEq
	Star
	StarEq
	StarPercent
	StarPercentEq
	String
	Struct
	Sync
	Tilde
	Unsync
	True
	Try
	TypeIdent
	Unsafe
	Union
	Unknown
	Use
	When
	Whitespace
)

var tokenKindNames = map[TokenKind]string{ //nolint:gochecknoglobals
	AllocatorIdent:        "<allocator identifier>",
	Amp:                   "&",
	AmpEq:                 "&=",
	And:                   "<and>",
	Break:                 "<break>",
	Caret:                 "^",
	CaretEq:               "^=",
	Case:                  "<case>",
	Colon:                 ":",
	Comma:                 ",",
	Comment:               "<comment>",
	Continue:              "<continue>",
	Defer:                 "<defer>",
	Dot:                   ".",
	DotDot:                "..",
	Ellipsis:              "...",
	Else:                  "<else>",
	Enum:                  "<enum>",
	EOF:                   "<EOF>",
	Error:                 "<error>",
	Eq:                    "=",
	EqEq:                  "==",
	Excl:                  "!",
	Export:                "<export>",
	Extern:                "<extern>",
	False:                 "false",
	Float:                 "<float>",
	For:                   "<for>",
	FStringStart:          "<f-string start>",
	FStringText:           "<f-string text>",
	FStringEnd:            "<f-string end>",
	FExprStart:            "<f-string interpolation start>",
	FExprEnd:              "<f-string interpolation end>",
	Gt:                    ">",
	Gte:                   ">=",
	GtGt:                  ">>",
	GtGtEq:                ">>=",
	Fun:                   "<fun>",
	HashEnd:               "#end",
	HashIf:                "#if",
	Ident:                 "<identifier>",
	If:                    "<if>",
	In:                    "<in>",
	InvalidAllocatorIdent: "<invalid allocation identifier>",
	Is:                    "<is>",
	LBracket:              "[",
	LCurly:                "{",
	Let:                   "<let>",
	LParen:                "(",
	Lt:                    "<",
	Lte:                   "<=",
	Match:                 "<match>",
	Minus:                 "-",
	MinusEq:               "-=",
	MinusPercent:          "-%",
	MinusPercentEq:        "-%=",
	Mut:                   "<mut>",
	Neq:                   "!=",
	Newline:               "<newline>",
	Nocopy:                "<nocopy>",
	Not:                   "<not>",
	Number:                "<number>",
	Or:                    "<or>",
	Percent:               "%",
	PercentEq:             "%=",
	Pipe:                  "|",
	PipeEq:                "|=",
	Plus:                  "+",
	PlusEq:                "+=",
	PlusPercent:           "+%",
	PlusPercentEq:         "+%=",
	Pub:                   "<pub>",
	Question:              "?",
	RBracket:              "]",
	RCurly:                "}",
	Return:                "return",
	RParen:                ")",
	Rune:                  "<rune>",
	Shape:                 "<shape>",
	LtLt:                  "<<",
	LtLtEq:                "<<=",
	Slash:                 "/",
	SlashEq:               "/=",
	Star:                  "*",
	StarEq:                "*=",
	StarPercent:           "*%",
	StarPercentEq:         "*%=",
	String:                "<string>",
	Tilde:                 "~",
	Noescape:              "<noescape>",
	Nostore:               "<nostore>",
	Struct:                "<struct>",
	Sync:                  "<sync>",
	True:                  "true",
	Unsync:                "<unsync>",
	Try:                   "<try>",
	TypeIdent:             "<type identifier>",
	Unsafe:                "<unsafe>",
	Union:                 "<union>",
	Unknown:               "<unknown>",
	Use:                   "<use>",
	When:                  "<when>",
	Whitespace:            "<whitespace>",
}

var simpleTokens = map[rune]TokenKind{ //nolint:gochecknoglobals
	',': Comma,
	'{': LCurly,
	'(': LParen,
	'?': Question,
	']': RBracket,
	'}': RCurly,
	')': RParen,
	'~': Tilde,
}

// KeywordNames maps keyword token kinds back to their string names.
var KeywordNames map[TokenKind]string //nolint:gochecknoglobals

func init() { //nolint:gochecknoinits
	KeywordNames = make(map[TokenKind]string, len(keywords))
	for name, kind := range keywords {
		KeywordNames[kind] = name
	}
}

var keywords = map[string]TokenKind{ //nolint:gochecknoglobals
	"and":      And,
	"break":    Break,
	"case":     Case,
	"continue": Continue,
	"defer":    Defer,
	"else":     Else,
	"enum":     Enum,
	"export":   Export,
	"extern":   Extern,
	"false":    False,
	"for":      For,
	"fun":      Fun,
	"if":       If,
	"in":       In,
	"is":       Is,
	"let":      Let,
	"match":    Match,
	"mut":      Mut,
	"nocopy":   Nocopy,
	"noescape": Noescape,
	"nostore":  Nostore,
	"pub":      Pub,
	"not":      Not,
	"or":       Or,
	"return":   Return,
	"shape":    Shape,
	"struct":   Struct,
	"sync":     Sync,
	"true":     True,
	"unsync":   Unsync,
	"try":      Try,
	"unsafe":   Unsafe,
	"union":    Union,
	"use":      Use,
	"when":     When,
}

func (k TokenKind) String() string {
	s, ok := tokenKindNames[k]
	if !ok {
		panic(base.Errorf("unknown token kind: %d", k))
	}
	return s
}

func PrettyPrintTokenKinds(kinds []TokenKind) string {
	var sb strings.Builder
	for i, kind := range kinds {
		if i > 0 {
			sb.WriteString(", ")
		}
		s := kind.String()
		if s[0] != '<' {
			sb.WriteString("'")
			sb.WriteString(s)
			sb.WriteString("'")
		} else {
			sb.WriteString(s)
		}
	}
	return sb.String()
}

type Token struct {
	Kind  TokenKind
	Value string
	Span  base.Span
}

func (t Token) String() string {
	if t.Kind == Error {
		return fmt.Sprintf("%s: %s: %s", t.Span, t.Kind, t.Value)
	}
	return fmt.Sprintf("%s: %s", t.Span, t.Kind)
}

func isDecDigit(c rune) bool {
	return c >= '0' && c <= '9'
}

func isHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isOctDigit(c rune) bool {
	return c >= '0' && c <= '7'
}

func isBinDigit(c rune) bool {
	return c == '0' || c == '1'
}

func peek(source *base.Source, idx int, r rune) bool {
	return idx < len(source.Content) && source.Content[idx] == r
}

// lexNumber reads a number literal starting at the leading digit. Supported
// forms: decimal, hex (0x), octal (0o), binary (0b), and decimal floats
// (`3.14`, `1e10`, `1.5e-3`). Underscores are allowed between digits as
// separators. A leading `-` is the Minus operator, never part of a literal; the
// parser folds `-<number>` into a negative value. Float literals yield a Float
// token, integers a Number.
// scanDigits consumes a run of digitOk-or-'_' characters at *idx and returns it.
func scanDigits(source *base.Source, idx *int, digitOk func(rune) bool) []rune {
	begin := *idx
	for *idx < len(source.Content) && (digitOk(source.Content[*idx]) || source.Content[*idx] == '_') {
		*idx++
	}
	return source.Content[begin:*idx]
}

func lexNumber(source *base.Source, start int) Token {
	idx := start
	digitOk := isDecDigit
	baseName := "decimal"
	if idx+1 < len(source.Content) && source.Content[idx] == '0' {
		switch source.Content[idx+1] {
		case 'x':
			digitOk, baseName = isHexDigit, "hex"
		case 'o':
			digitOk, baseName = isOctDigit, "octal"
		case 'b':
			digitOk, baseName = isBinDigit, "binary"
		}
		if baseName != "decimal" {
			idx += 2
		}
	}
	intDigits := scanDigits(source, &idx, digitOk)

	// Decimal floats only. A fractional part needs a digit right after the `.` so
	// `1.foo` stays a field access and `1..10` stays a range; the dot-less form
	// needs an exponent so a bare integer never reads as a float.
	isFloat := false
	var fracDigits, expDigits []rune
	if baseName == "decimal" {
		if idx+1 < len(source.Content) && source.Content[idx] == '.' && isDecDigit(source.Content[idx+1]) {
			isFloat = true
			idx++ // the '.'
			fracDigits = scanDigits(source, &idx, isDecDigit)
		}
		if idx < len(source.Content) && (source.Content[idx] == 'e' || source.Content[idx] == 'E') {
			signLen := 0
			if idx+1 < len(source.Content) && (source.Content[idx+1] == '+' || source.Content[idx+1] == '-') {
				signLen = 1
			}
			if idx+1+signLen < len(source.Content) && isDecDigit(source.Content[idx+1+signLen]) {
				isFloat = true
				idx += 1 + signLen // the 'e' and optional sign
				expDigits = scanDigits(source, &idx, isDecDigit)
			}
		}
	}

	value := string(source.Content[start:idx])
	span := base.NewSpan(source, start, idx-1)
	if len(intDigits) == 0 {
		return Token{Error, fmt.Sprintf("expected %s digit after '0%c'", baseName, source.Content[start+1]), span}
	}
	// A digit the base does not have stops the scan, so `0b12` would otherwise
	// lex as `0b1` followed by a second number. Take the whole run and report it.
	if idx < len(source.Content) && isDecDigit(source.Content[idx]) {
		scanDigits(source, &idx, isDecDigit)
		value = string(source.Content[start:idx])
		return Token{Error, fmt.Sprintf("invalid %s literal: %s", baseName, value), base.NewSpan(source, start, idx-1)}
	}
	// Underscores must be flanked by digits: no leading, trailing, or doubled.
	for _, run := range [][]rune{intDigits, fracDigits, expDigits} {
		s := string(run)
		if strings.HasPrefix(s, "_") || strings.HasSuffix(s, "_") || strings.Contains(s, "__") {
			return Token{Error, fmt.Sprintf("invalid %s literal: %s", baseName, value), span}
		}
	}
	if isFloat {
		return Token{Float, value, span}
	}
	return Token{Number, value, span}
}

func hexDigit(c rune) (rune, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// parseHexEscape parses \xNN byte escapes. idx points to the first hex digit after \x.
func parseHexEscape(content []rune, idx int) (rune, int, bool) {
	if idx+2 > len(content) {
		return 0, idx, false
	}
	val := rune(0)
	for i := range 2 {
		d, ok := hexDigit(content[idx+i])
		if !ok {
			return 0, idx, false
		}
		val = val*16 + d
	}
	return val, idx + 2, true
}

// parseUnicodeEscape parses \u{NNNNNN} unicode escapes. idx points to the '{' after \u.
// The surrogates U+D800 to U+DFFF are refused, because UTF-8 cannot encode them.
func parseUnicodeEscape(content []rune, idx int) (rune, int, bool) {
	if idx >= len(content) || content[idx] != '{' {
		return 0, idx, false
	}
	idx++ // skip {
	val := rune(0)
	digits := 0
	for idx < len(content) && content[idx] != '}' {
		d, ok := hexDigit(content[idx])
		if !ok {
			return 0, idx, false
		}
		digits++
		if digits > 6 {
			return 0, idx, false
		}
		val = val*16 + d
		idx++
	}
	if idx >= len(content) || digits == 0 || !utf8.ValidRune(val) {
		return 0, idx, false
	}
	idx++ // skip }
	return val, idx, true
}

// ParseEscape decodes the escape sequence at content[idx] (which must be the
// backslash). quote is the enclosing quote so `\'` and `\"` only unescape inside
// their own literal. It returns the decoded rune, the index past the escape, and
// an error message that is empty on success.
func ParseEscape(content []rune, idx int, quote rune) (rune, int, string) {
	if idx+1 >= len(content) {
		return 0, idx, "unexpected end of escape sequence"
	}
	escapeChar := content[idx+1]
	switch escapeChar {
	case 'n':
		return '\n', idx + 2, ""
	case 't':
		return '\t', idx + 2, ""
	case '0':
		return '\000', idx + 2, ""
	case 'r':
		return '\r', idx + 2, ""
	case '\\':
		return '\\', idx + 2, ""
	case '\'':
		if quote == '\'' {
			return '\'', idx + 2, ""
		}
	case '"':
		if quote == '"' {
			return '"', idx + 2, ""
		}
	case 'x':
		if r, newIdx, ok := parseHexEscape(content, idx+2); ok {
			return r, newIdx, ""
		}
		return 0, idx, "invalid byte escape sequence"
	case 'u':
		if r, newIdx, ok := parseUnicodeEscape(content, idx+2); ok {
			return r, newIdx, ""
		}
		return 0, idx, "invalid unicode escape sequence"
	}
	return 0, idx, fmt.Sprintf(`unknown escape sequence '\%c'`, escapeChar)
}

// skipToClosingQuote advances idx past the closing quote character, skipping escaped characters.
// Returns the index of the closing quote, or len(source.Content) if not found.
func skipToClosingQuote(source *base.Source, idx int, quote rune) int {
	for idx < len(source.Content) {
		if source.Content[idx] == quote {
			return idx
		}
		if source.Content[idx] == '\\' {
			idx++ // skip the escaped character
		}
		idx++
	}
	return idx
}

// stringPrefix reports whether a string literal begins at start and, if so,
// returns the length of the modifier (the leading run of letters) and the number
// of sigil `#`s before the opening quote. The lexed form is [letter]*[#]*".
func stringPrefix(source *base.Source, start int) (modLen, sigils int, ok bool) {
	content := source.Content
	i := start
	for i < len(content) && unicode.IsLetter(content[i]) {
		i++
	}
	modLen = i - start
	for i < len(content) && content[i] == '#' {
		i++
	}
	sigils = i - start - modLen
	return modLen, sigils, i < len(content) && content[i] == '"'
}

func matchSigils(content []rune, idx, n int) bool {
	if idx+n > len(content) {
		return false
	}
	for i := range n {
		if content[idx+i] != '#' {
			return false
		}
	}
	return true
}

// lexString lexes a non-f string ([letter]*[#]*"..."[#]*) into one String token
// holding the raw text between the quotes. The terminator is a `"` followed by the
// matching sigil run; a backslash escapes the next char. The parser decodes the
// escapes and applies the multi-line rules.
func lexString(source *base.Source, start, modLen, sigils int) Token {
	content := source.Content
	bodyStart := start + modLen + sigils + 1
	for idx := bodyStart; idx < len(content); {
		switch {
		case content[idx] == '\\':
			idx += 2
		case content[idx] == '"' && matchSigils(content, idx+1, sigils):
			return Token{String, string(content[bodyStart:idx]), base.NewSpan(source, start, idx+sigils)}
		default:
			idx++
		}
	}
	return Token{Error, "unterminated string literal", base.NewSpan(source, start, len(content)-1)}
}

// lexChunk lexes the next unit: an f-string expands into several tokens, anything
// else into one. The top loop and interpolation lexing both call it, so a nested
// f-string inside an interpolation just works.
func lexChunk(tokens []Token, source *base.Source, idx int) []Token {
	if modLen, sigils, ok := stringPrefix(source, idx); ok {
		for i := idx; i < idx+modLen; i++ {
			if source.Content[i] == 'f' {
				return append(tokens, lexFString(source, idx, modLen, sigils)...)
			}
		}
	}
	return append(tokens, lexToken(source, idx))
}

// lexFString lexes an f-string into structured tokens: FStringStart, alternating
// FStringText fragments and interpolations (FExprStart, the expression's own
// tokens, FExprEnd), and FStringEnd. Sigils mark the opener (`#`*N`{`) and the
// terminator (`"`*N) and make bare braces literal; the interpolation closer is
// always `}`.
func lexFString(source *base.Source, start, modLen, sigils int) []Token { //nolint:funlen
	content := source.Content
	bodyStart := start + modLen + sigils + 1
	toks := []Token{{FStringStart, string(content[start:bodyStart]), base.NewSpan(source, start, bodyStart-1)}}

	idx := bodyStart
	fragStart := idx
	var frag []rune
	flush := func(end int) {
		if len(frag) > 0 {
			toks = append(toks, Token{FStringText, string(frag), base.NewSpan(source, fragStart, end-1)})
		}
		frag = nil
	}
	for idx < len(content) {
		c := content[idx]
		// Terminator, unless it is the `"`+sigils+`{` literal-quote-then-opener.
		if c == '"' && matchSigils(content, idx+1, sigils) {
			if sigils > 0 && idx+1+sigils < len(content) && content[idx+1+sigils] == '{' {
				frag = append(frag, '"')
				idx++
				continue
			}
			flush(idx)
			end := idx + sigils
			toks = append(toks, Token{FStringEnd, string(content[idx : end+1]), base.NewSpan(source, idx, end)})
			return toks
		}
		// Interpolation opener: `{` (plain) or `#`*N`{` (sigil).
		openLen := 0
		if sigils == 0 {
			if c == '{' {
				openLen = 1
			}
		} else if matchSigils(content, idx, sigils) && idx+sigils < len(content) && content[idx+sigils] == '{' {
			openLen = sigils + 1
		}
		if openLen > 0 {
			flush(idx)
			open := base.NewSpan(source, idx, idx+openLen-1)
			toks = append(toks, Token{FExprStart, string(content[idx : idx+openLen]), open})
			idx += openLen
			// Interpolation body: ordinary tokens until the `}` that closes it,
			// balancing braces from blocks or struct literals in the expression.
			depth := 0
			for idx < len(content) && (content[idx] != '}' || depth != 0) {
				first := len(toks)
				toks = lexChunk(toks, source, idx)
				for i := first; i < len(toks); i++ {
					switch toks[i].Kind { //nolint:exhaustive
					case LCurly:
						depth++
					case RCurly:
						depth--
					}
				}
				idx = toks[len(toks)-1].Span.End + 1
			}
			if idx >= len(content) {
				break
			}
			toks = append(toks, Token{FExprEnd, "}", base.NewSpan(source, idx, idx)})
			idx++
			fragStart = idx
			continue
		}
		// Literal text. In a plain f-string a `{` always opens an interpolation, so a
		// bare `}` is unmatched and errors (literal braces need the f#"..."# form). An
		// escape is copied raw so a `\u{...}` brace is not read as an opener.
		switch {
		case sigils == 0 && c == '}':
			// Emit an error at the stray `}` but keep scanning, so the f-string still
			// terminates and the lexer recovers cleanly after it.
			flush(idx)
			msg := `unmatched '}' in format string (use f#"..."# for literal braces)`
			toks = append(toks, Token{Error, msg, base.NewSpan(source, idx, idx)})
			idx++
			fragStart = idx
		case c == '\\':
			frag = append(frag, c)
			idx++
			if idx+1 < len(content) && content[idx] == 'u' && content[idx+1] == '{' {
				for idx < len(content) && content[idx] != '}' {
					frag = append(frag, content[idx])
					idx++
				}
			}
			if idx < len(content) {
				frag = append(frag, content[idx])
				idx++
			}
		default:
			frag = append(frag, c)
			idx++
		}
	}
	flush(len(content))
	toks = append(toks, Token{Error, "unterminated string literal", base.NewSpan(source, start, len(content)-1)})
	return toks
}

func lexToken(source *base.Source, idx int) Token { //nolint:funlen
	start := idx
	c := source.Content[idx]
	span := base.NewSpan(source, start, idx)
	idx += 1
	if kind, ok := simpleTokens[c]; ok {
		return Token{Kind: kind, Value: "", Span: span}
	}
	if modLen, sigils, ok := stringPrefix(source, start); ok {
		return lexString(source, start, modLen, sigils)
	}
	switch {
	case c == '\'':
		if idx < len(source.Content) && source.Content[idx] != '\'' {
			if source.Content[idx] == '\\' {
				r, newIdx, errMsg := ParseEscape(source.Content, idx, '\'')
				if errMsg != "" {
					span.End = skipToClosingQuote(source, idx+1, '\'')
					return Token{Error, errMsg, span}
				}
				if peek(source, newIdx, '\'') {
					span.End = newIdx
					return Token{Rune, string([]rune{r}), span}
				}
			} else {
				value := source.Content[idx]
				idx += 1
				if peek(source, idx, '\'') {
					span.End = idx
					return Token{Rune, string([]rune{value}), span}
				}
			}
		}
		return Token{Unknown, string(c), span}
	case c == '=':
		kind := Eq
		if peek(source, idx, '=') {
			kind = EqEq
			span = base.NewSpan(source, start, idx)
		}
		return Token{Kind: kind, Value: "", Span: span}
	case c == '<':
		if peek(source, idx, '=') {
			return Token{Kind: Lte, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		if peek(source, idx, '<') {
			if peek(source, idx+1, '=') {
				return Token{Kind: LtLtEq, Value: "", Span: base.NewSpan(source, start, idx+1)}
			}
			return Token{Kind: LtLt, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Lt, Value: "", Span: span}
	case c == '>':
		if peek(source, idx, '=') {
			return Token{Kind: Gte, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		if peek(source, idx, '>') {
			if peek(source, idx+1, '=') {
				return Token{Kind: GtGtEq, Value: "", Span: base.NewSpan(source, start, idx+1)}
			}
			return Token{Kind: GtGt, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Gt, Value: "", Span: span}
	case c == '/':
		if peek(source, idx, '=') {
			return Token{Kind: SlashEq, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Slash, Value: "", Span: span}
	case c == '%':
		if peek(source, idx, '=') {
			return Token{Kind: PercentEq, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Percent, Value: "", Span: span}
	case c == '|':
		if peek(source, idx, '=') {
			return Token{Kind: PipeEq, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Pipe, Value: "", Span: span}
	case c == '^':
		if peek(source, idx, '=') {
			return Token{Kind: CaretEq, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Caret, Value: "", Span: span}
	case c == '+':
		if peek(source, idx, '%') {
			if peek(source, idx+1, '=') {
				return Token{Kind: PlusPercentEq, Value: "", Span: base.NewSpan(source, start, idx+1)}
			}
			return Token{Kind: PlusPercent, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		if peek(source, idx, '=') {
			return Token{Kind: PlusEq, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Plus, Value: "", Span: span}
	case c == '*':
		if peek(source, idx, '%') {
			if peek(source, idx+1, '=') {
				return Token{Kind: StarPercentEq, Value: "", Span: base.NewSpan(source, start, idx+1)}
			}
			return Token{Kind: StarPercent, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		if peek(source, idx, '=') {
			return Token{Kind: StarEq, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Star, Value: "", Span: span}
	case c == '-':
		if peek(source, idx, '%') {
			if peek(source, idx+1, '=') {
				return Token{Kind: MinusPercentEq, Value: "", Span: base.NewSpan(source, start, idx+1)}
			}
			return Token{Kind: MinusPercent, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		if peek(source, idx, '=') {
			return Token{Kind: MinusEq, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		if !peek(source, idx, '-') {
			return Token{Kind: Minus, Value: "", Span: span}
		}
		value := "--"
		end := "\n"
		idx += 1
		// Exactly three dashes open a block comment (closed by the next `---`). A run
		// of four or more is a divider: keep it a line comment so it cannot chop into
		// `---` pieces, the last of which would otherwise open a comment that swallows
		// code down to the next `---`.
		if peek(source, idx, '-') && !peek(source, idx+1, '-') {
			idx += 1
			value = "---"
			end = "---"
		}
		for idx < len(source.Content) {
			if len(value) != len(end) && strings.HasSuffix(value, end) {
				break
			}
			value += string(source.Content[idx])
			idx += 1
		}
		span.End = idx - 1
		return Token{Kind: Comment, Value: value, Span: span}
	case c == '.':
		if peek(source, idx, '.') && peek(source, idx+1, '.') {
			return Token{Kind: Ellipsis, Value: "", Span: base.NewSpan(source, start, idx+1)}
		}
		if peek(source, idx, '.') {
			return Token{Kind: DotDot, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Dot, Value: "", Span: span}
	case c == ':':
		return Token{Kind: Colon, Value: "", Span: span}
	case c == '!':
		if peek(source, idx, '=') {
			return Token{Kind: Neq, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Excl, Value: "", Span: span}
	case c == '&':
		if peek(source, idx, '=') {
			return Token{Kind: AmpEq, Value: "", Span: base.NewSpan(source, start, idx)}
		}
		return Token{Kind: Amp, Value: "", Span: span}
	case c == '[':
		return Token{Kind: LBracket, Value: "", Span: span}
	case unicode.IsSpace(c):
		value := []rune{c}
		for idx < len(source.Content) {
			c = source.Content[idx]
			if !unicode.IsSpace(c) {
				break
			}
			idx += 1
			value = append(value, c)
		}
		span.End = idx - 1
		return Token{Kind: Whitespace, Value: string(value), Span: span}
	case c == '#':
		value := []rune{}
		for idx < len(source.Content) {
			c := source.Content[idx]
			if !unicode.IsLetter(c) {
				break
			}
			idx += 1
			value = append(value, c)
		}
		span.End = idx - 1
		word := string(value)
		switch word {
		case "if":
			return Token{Kind: HashIf, Value: "", Span: span}
		case "end":
			return Token{Kind: HashEnd, Value: "", Span: span}
		default:
			return Token{Kind: Error, Value: fmt.Sprintf("unknown directive: #%s", word), Span: span}
		}
	case unicode.IsLetter(c), c == '@', c == '_':
		value := []rune{c}
		for idx < len(source.Content) {
			c := source.Content[idx]
			if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '_' {
				break
			}
			idx += 1
			value = append(value, c)
		}
		span.End = idx - 1
		if kind, ok := keywords[string(value)]; ok {
			return Token{Kind: kind, Value: "", Span: span}
		}
		kind := TypeIdent
		if c == '@' {
			kind = AllocatorIdent
			if len(value) < 2 || !unicode.IsLower(value[1]) {
				kind = InvalidAllocatorIdent
			}
		} else if unicode.IsLower(c) || c == '_' {
			kind = Ident
		}
		return Token{kind, string(value), span}
	// Only ASCII digits spell a number. Any other Unicode digit would leave the
	// number scan with nothing to consume, so it falls through to Unknown.
	case isDecDigit(c):
		return lexNumber(source, start)
	default:
		return Token{Unknown, string(c), span}
	}
}

// StripTrivia drops whitespace and comments and collapses each gap that holds a
// line break into a single Newline token.
func StripTrivia(tokens []Token) []Token {
	out := make([]Token, 0, len(tokens))
	gapNewline := false
	var span base.Span
	for _, t := range tokens {
		if t.Kind == Whitespace || t.Kind == Comment {
			if strings.ContainsRune(t.Value, '\n') {
				gapNewline = true
				span = t.Span
			}
			continue
		}
		// A line break only matters between two tokens; a leading one (before the
		// first real token) is meaningless, so it is dropped.
		if gapNewline && len(out) > 0 {
			out = append(out, Token{Newline, "", span})
		}
		gapNewline = false
		out = append(out, t)
	}
	return out
}

func Lex(source *base.Source) []Token {
	tokens := []Token{}
	idx := 0
	for idx < len(source.Content) {
		tokens = lexChunk(tokens, source, idx)
		idx = tokens[len(tokens)-1].Span.End + 1
	}
	end := len(source.Content)
	if end > 0 {
		end--
	}
	tokens = append(tokens, Token{EOF, "", base.NewSpan(source, end, end)})
	return tokens
}
