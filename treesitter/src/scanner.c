#include "tree_sitter/parser.h"
#include <stdlib.h>

// External scanner for Metall string literals. It counts the sigils of the
// opener: a string that opens with N `#` is closed by `"` followed by N `#`, and
// an interpolation in it opens with N `#` and `{`. A shorter run of `#` is text.
// The opener's modifiers+sigils (`fm#`) and the closing sigils (`#`) are emitted
// as their own tokens so they can be highlighted apart from the string body.
// f-strings are split into fragments and interpolations so each `{expr}` is a
// real expression node.

enum TokenType {
    STRING_PREFIX,   // modifiers+sigils of a non-f string (`b#`), opaque
    FSTRING_PREFIX,  // modifiers+sigils of an f-string (`fm#`), always present
    STRING_CONTENT,  // the `"..."` body (quotes included) of a non-f string
    STRING_SUFFIX,   // the closing sigils (`#`) of any string
    FSTRING_START,   // the opening `"` of an f-string
    STRING_FRAGMENT, // a run of literal text inside an f-string
    INTERP_START,    // `{` (no sigils) or `#...{` (sigils)
    INTERP_END,      // `}` (no sigils) or `#...}` (sigils)
    FSTRING_END,     // the closing `"` of an f-string
};

#define MAX_DEPTH 32

typedef struct {
    // sigils[i] is the number of sigils of the i-th open f-string. It decides
    // whether a `"`/`{`/`}` is a delimiter or literal text.
    unsigned char sigils[MAX_DEPTH];
    unsigned depth;
    // pending_sigils is the number of sigils in the prefix just emitted. The
    // upcoming body (fstring_start / string_content) needs it.
    unsigned char pending_sigils;
    // pending_suffix is the number of closing sigils that follow the
    // body/fstring_end just emitted.
    unsigned char pending_suffix;
} Scanner;

static void advance(TSLexer *lexer) { lexer->advance(lexer, false); }

// skip_ws discards leading whitespace. Tree-sitter invokes the scanner *before*
// skipping extras, so an opener preceded by whitespace (`= f"..."`) would
// otherwise be missed: the scanner sees the space, bails, and the internal
// lexer then claims `f` as an identifier. Only the opener and interp-end use
// this; inside a string body whitespace is significant content.
static void skip_ws(TSLexer *lexer) {
    while (lexer->lookahead == ' ' || lexer->lookahead == '\t' ||
           lexer->lookahead == '\n' || lexer->lookahead == '\r') {
        lexer->advance(lexer, true);
    }
}

// advance_sigils consumes at most `max` sigils and returns how many it consumed.
static unsigned advance_sigils(TSLexer *lexer, unsigned max) {
    unsigned n = 0;
    while (n < max && lexer->lookahead == '#') {
        advance(lexer);
        n++;
    }
    return n;
}

// scan_string_content consumes the `"..."` body of a non-f string. The opening
// quote is the current lookahead; closing sigils (if any) are left for the
// suffix token.
static bool scan_string_content(Scanner *s, TSLexer *lexer) {
    unsigned char sigils = s->pending_sigils;
    advance(lexer); // opening "
    for (;;) {
        if (lexer->eof(lexer)) {
            return false;
        }
        if (lexer->lookahead == '\\') {
            advance(lexer);
            if (!lexer->eof(lexer)) {
                advance(lexer);
            }
            continue;
        }
        if (lexer->lookahead == '"') {
            advance(lexer);
            lexer->mark_end(lexer); // the closing sigils become the suffix token
            if (advance_sigils(lexer, sigils) < sigils) {
                continue; // a `"` with too few sigils is literal
            }
            s->pending_suffix = sigils;
            lexer->result_symbol = STRING_CONTENT;
            return true;
        }
        advance(lexer);
    }
}

// scan_opener handles the start of any string at expression position: it emits
// the prefix (modifiers+sigils) when present, else the body directly.
static bool scan_opener(Scanner *s, TSLexer *lexer, const bool *valid) {
    bool is_format = false;
    bool has_mods = false;
    while (lexer->lookahead == 'f' || lexer->lookahead == 'b' || lexer->lookahead == 'm') {
        if (lexer->lookahead == 'f') {
            is_format = true;
        }
        has_mods = true;
        advance(lexer);
    }
    unsigned char sigils = advance_sigils(lexer, UINT8_MAX);
    if (lexer->lookahead != '"') {
        return false;
    }
    if (is_format) {
        if (!valid[FSTRING_PREFIX]) {
            return false;
        }
        s->pending_sigils = sigils;
        lexer->mark_end(lexer); // the prefix ends before the opening quote
        lexer->result_symbol = FSTRING_PREFIX;
        return true;
    }
    if (has_mods || sigils > 0) {
        if (!valid[STRING_PREFIX]) {
            return false;
        }
        s->pending_sigils = sigils;
        lexer->mark_end(lexer);
        lexer->result_symbol = STRING_PREFIX;
        return true;
    }
    if (!valid[STRING_CONTENT]) {
        return false;
    }
    s->pending_sigils = 0;
    return scan_string_content(s, lexer);
}

static bool scan_fstring_start(Scanner *s, TSLexer *lexer) {
    if (lexer->lookahead != '"') {
        return false;
    }
    advance(lexer);
    if (s->depth < MAX_DEPTH) {
        s->sigils[s->depth] = s->pending_sigils;
    }
    s->depth++;
    lexer->mark_end(lexer);
    lexer->result_symbol = FSTRING_START;
    return true;
}

// scan_body emits the next f-string token: a content fragment, an interpolation
// opener, or the closing quote.
static bool scan_body(Scanner *s, TSLexer *lexer) {
    unsigned char sigils = s->depth > 0 && s->depth <= MAX_DEPTH ? s->sigils[s->depth - 1] : 0;
    bool has_content = false;
    for (;;) {
        if (lexer->eof(lexer)) {
            break;
        }
        int32_t c = lexer->lookahead;
        if (c == '"') {
            if (has_content) {
                break;
            }
            advance(lexer);
            lexer->mark_end(lexer); // the closing sigils become the suffix token
            if (advance_sigils(lexer, sigils) < sigils) {
                lexer->mark_end(lexer); // a `"` with too few sigils is literal
                has_content = true;
                continue;
            }
            if (sigils > 0 && lexer->lookahead == '{') {
                // `"#...{` is a literal `"` followed by an interpolation opener,
                // not the terminator. Emit the `"` as its own fragment; the
                // `#...{` is re-read as INTERP_START on the next scan.
                has_content = true;
                break;
            }
            if (s->depth > 0) {
                s->depth--;
            }
            s->pending_suffix = sigils;
            lexer->result_symbol = FSTRING_END;
            return true;
        }
        if (sigils > 0 && c == '#') {
            if (has_content) {
                break;
            }
            advance(lexer);
            lexer->mark_end(lexer);
            has_content = true;
            if (1 + advance_sigils(lexer, sigils - 1) == sigils) {
                if (lexer->lookahead == '{') {
                    advance(lexer);
                    lexer->mark_end(lexer);
                    lexer->result_symbol = INTERP_START;
                    return true;
                }
                if (lexer->lookahead == '#') {
                    // The run is longer than the opener, and its last sigils may
                    // open an interpolation. Emit only the first `#`. The next
                    // scan looks at the rest of the run.
                    break;
                }
            }
            lexer->mark_end(lexer); // `#` not opening an interpolation is literal
            continue;
        }
        if (sigils == 0 && c == '{') {
            advance(lexer);
            if (lexer->lookahead == '{') {
                advance(lexer);
                lexer->mark_end(lexer); // `{{` is a literal brace
                has_content = true;
                continue;
            }
            if (has_content) {
                break; // un-consumed: the `{` is handled by the next scan
            }
            lexer->mark_end(lexer);
            lexer->result_symbol = INTERP_START;
            return true;
        }
        if (sigils == 0 && c == '}') {
            advance(lexer);
            if (lexer->lookahead == '}') {
                advance(lexer); // `}}` is a literal brace
            }
            lexer->mark_end(lexer);
            has_content = true;
            continue;
        }
        if (c == '\\') {
            advance(lexer);
            bool is_unicode = lexer->lookahead == 'u';
            if (!lexer->eof(lexer)) {
                advance(lexer);
            }
            if (is_unicode && lexer->lookahead == '{') {
                advance(lexer); // the brace of `\u{E4}` does not open an interpolation
            }
            lexer->mark_end(lexer);
            has_content = true;
            continue;
        }
        advance(lexer);
        lexer->mark_end(lexer);
        has_content = true;
    }
    if (has_content) {
        lexer->result_symbol = STRING_FRAGMENT;
        return true;
    }
    return false;
}

// scan_interp_end closes an interpolation at `}` for both plain and sigil
// f-strings (sigils only mark the opener). Braces belonging to blocks or struct
// literals inside the expression are balanced by the grammar, so the parser only
// asks for INTERP_END once the expression is complete.
static bool scan_interp_end(TSLexer *lexer) {
    if (lexer->lookahead != '}') {
        return false;
    }
    advance(lexer);
    lexer->result_symbol = INTERP_END;
    return true;
}

static bool scan_suffix(Scanner *s, TSLexer *lexer) {
    advance_sigils(lexer, s->pending_suffix);
    s->pending_suffix = 0;
    lexer->result_symbol = STRING_SUFFIX;
    return true;
}

bool tree_sitter_metall_external_scanner_scan(void *payload, TSLexer *lexer, const bool *valid_symbols) {
    Scanner *s = (Scanner *)payload;
    // The suffix goes first. After a string at the end of an interpolation,
    // INTERP_END is valid too.
    if (valid_symbols[STRING_SUFFIX] && s->pending_suffix && lexer->lookahead == '#') {
        return scan_suffix(s, lexer);
    }
    if (valid_symbols[INTERP_END] && !valid_symbols[STRING_FRAGMENT]) {
        skip_ws(lexer);
        return scan_interp_end(lexer);
    }
    if (valid_symbols[STRING_FRAGMENT] || valid_symbols[INTERP_START] || valid_symbols[FSTRING_END]) {
        return scan_body(s, lexer);
    }
    if (valid_symbols[STRING_SUFFIX]) {
        s->pending_suffix = 0;
        return false;
    }
    if (valid_symbols[FSTRING_START]) {
        return scan_fstring_start(s, lexer);
    }
    if (valid_symbols[STRING_CONTENT] && !valid_symbols[STRING_PREFIX] && !valid_symbols[FSTRING_PREFIX]) {
        return scan_string_content(s, lexer); // after a string_prefix
    }
    if (valid_symbols[STRING_PREFIX] || valid_symbols[FSTRING_PREFIX] || valid_symbols[STRING_CONTENT]) {
        skip_ws(lexer);
        return scan_opener(s, lexer, valid_symbols);
    }
    return false;
}

void *tree_sitter_metall_external_scanner_create(void) {
    return calloc(1, sizeof(Scanner));
}

void tree_sitter_metall_external_scanner_destroy(void *payload) { free(payload); }

unsigned tree_sitter_metall_external_scanner_serialize(void *payload, char *buffer) {
    Scanner *s = (Scanner *)payload;
    unsigned n = 0;
    unsigned depth = s->depth <= MAX_DEPTH ? s->depth : MAX_DEPTH;
    buffer[n++] = (char)s->depth;
    buffer[n++] = (char)s->pending_sigils;
    buffer[n++] = (char)s->pending_suffix;
    for (unsigned i = 0; i < depth; i++) {
        buffer[n++] = (char)s->sigils[i];
    }
    return n;
}

void tree_sitter_metall_external_scanner_deserialize(void *payload, const char *buffer, unsigned length) {
    Scanner *s = (Scanner *)payload;
    s->depth = 0;
    s->pending_sigils = 0;
    s->pending_suffix = 0;
    if (length == 0) {
        return;
    }
    unsigned n = 0;
    s->depth = (unsigned char)buffer[n++];
    s->pending_sigils = (unsigned char)buffer[n++];
    s->pending_suffix = (unsigned char)buffer[n++];
    unsigned depth = s->depth <= MAX_DEPTH ? s->depth : MAX_DEPTH;
    for (unsigned i = 0; i < depth && n < length; i++) {
        s->sigils[i] = (unsigned char)buffer[n++];
    }
}
