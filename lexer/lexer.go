package lexer

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

//
// Lexer
//

// Lexer tokenizes templates
type Lexer struct {
	name  string
	input string
	index int // current index in input (0-based)
	row   int // current row in input (1-based)
	col   int // current col in input (1-based)

	open_literal                        string
	open_comment_literal                string
	open_partial_literal                string
	open_section_end_literal            string
	open_section_start_literal          string
	open_section_start_inverted_literal string
	open_var_literal                    string
	close_literal                       string
}

// New creates a new lexer for the given (possibly named) input with default
// delimiters.
func New(name, input string) *Lexer {
	return NewWithDelimiters(name, input, "{{", "}}")
}

// NewWithDelimiters creates a new lexer for the given (possibly named) input
// with custom delimiters.
func NewWithDelimiters(name, input, openDelim, closeDelim string) *Lexer {
	l := &Lexer{
		name:  name,
		input: input,
		index: 0,
		row:   1,
		col:   1,
	}

	l.open_literal = openDelim
	l.close_literal = closeDelim

	l.open_comment_literal = l.open_literal + "!"
	l.open_partial_literal = l.open_literal + ">"
	l.open_section_end_literal = l.open_literal + "/"
	l.open_section_start_literal = l.open_literal + "#"
	l.open_section_start_inverted_literal = l.open_literal + "^"
	l.open_var_literal = l.open_literal

	return l
}

func (l *Lexer) NextToken() Token {
	var tok Token
	var ok bool

	if tok, ok = l.readEOF(); ok {
		return tok
	}

	if tok, ok = l.readLiteral(CLOSE, l.close_literal); ok {
		return tok.toIllegal()
	}

	if strings.HasPrefix(l.input[l.index:], l.open_literal) { // optimization
		if tok, ok = l.readLiteral(OPEN_COMMENT, l.open_comment_literal); ok {
			l.SkipWhitespace()
			return tok
		}
		if tok, ok = l.readLiteral(OPEN_PARTIAL, l.open_partial_literal); ok {
			l.SkipWhitespace()
			return tok
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_END, l.open_section_end_literal); ok {
			l.SkipWhitespace()
			return tok
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_START, l.open_section_start_literal); ok {
			l.SkipWhitespace()
			return tok
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_START_INVERTED, l.open_section_start_inverted_literal); ok {
			l.SkipWhitespace()
			return tok
		}
		if tok, ok = l.readLiteral(OPEN_VAR, l.open_var_literal); ok {
			l.SkipWhitespace()
			return tok
		}
	}

	if tok, ok = l.readUntil2(TEXT, []string{"\n"}, []string{l.open_literal}); ok {
		return tok
	}

	tok, _ = l.readIllegal()
	return tok
}

func (l *Lexer) NextTokenInTagWithName() Token {
	var tok Token
	var ok bool

	if tok, ok = l.readLiteral(DOT, "."); ok {
		return tok
	}

	if tok, ok = l.readLiteral(CLOSE, l.close_literal); ok {
		return tok
	}

	if strings.HasPrefix(l.input[l.index:], l.open_literal) { // optimization
		if tok, ok = l.readLiteral(OPEN_COMMENT, l.open_comment_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_PARTIAL, l.open_partial_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_END, l.open_section_end_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_START, l.open_section_start_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_START_INVERTED, l.open_section_start_inverted_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_VAR, l.open_var_literal); ok {
			return tok.toIllegal()
		}
	}

	if tok, ok = l.readWhile2(NAME, name_first, name_rest); ok {
		l.SkipWhitespace()
		return tok
	}

	tok, _ = l.readIllegal()
	return tok
}

func (l *Lexer) NextTokenInTagWithText() Token {
	var tok Token
	var ok bool

	if tok, ok = l.readLiteral(CLOSE, l.close_literal); ok {
		return tok
	}

	if strings.HasPrefix(l.input[l.index:], l.open_literal) { // optimization
		if tok, ok = l.readLiteral(OPEN_COMMENT, l.open_comment_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_PARTIAL, l.open_partial_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_END, l.open_section_end_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_START, l.open_section_start_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_START_INVERTED, l.open_section_start_inverted_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_VAR, l.open_var_literal); ok {
			return tok.toIllegal()
		}
	}

	if tok, ok = l.readUntil1(TEXT, []string{l.close_literal, l.open_literal}); ok {
		// If the next token is close, trim the space from the token we just
		// found — e.g. "{{! like here }}" or "{{> like/here.txt }}"
		if strings.HasPrefix(l.input[l.index:], l.close_literal) {
			tok.Value = TrimWhitespaceRight(tok.Value)
		}
		return tok
	}

	tok, _ = l.readIllegal()
	return tok
}

func (l *Lexer) NextTokenInTagWithTextOrVar() Token {
	var tok Token
	var ok bool

	if tok, ok = l.readLiteral(CLOSE, l.close_literal); ok {
		return tok
	}

	if strings.HasPrefix(l.input[l.index:], l.open_literal) { // optimization
		if tok, ok = l.readLiteral(OPEN_COMMENT, l.open_comment_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_PARTIAL, l.open_partial_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_END, l.open_section_end_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_START, l.open_section_start_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_SECTION_START_INVERTED, l.open_section_start_inverted_literal); ok {
			return tok.toIllegal()
		}
		if tok, ok = l.readLiteral(OPEN_VAR, l.open_var_literal); ok {
			l.SkipWhitespace()
			return tok
		}
	}

	if tok, ok = l.readUntil1(TEXT, []string{l.close_literal, l.open_literal}); ok {
		// If the next token is close, trim the space from the token we just
		// found — e.g. "{{! like here }}" or "{{> like/here.txt }}"
		if strings.HasPrefix(l.input[l.index:], l.close_literal) {
			tok.Value = TrimWhitespaceRight(tok.Value)
		}
		return tok
	}

	tok, _ = l.readIllegal()
	return tok
}

func (l *Lexer) SkipWhitespace() {
	l.readWhile1(WHITESPACE, whitespace)
}

// ---

// func (l *Lexer) or(readers ...TokenReader) Token {
// 	for _, reader := range readers {
// 		if tok, ok := reader(); ok {
// 			return tok
// 		}
// 	}
//
// 	tok, _ := l.readIllegal() // TODO: Parameterize this.
// 	return tok
// }

// ---

func (l *Lexer) Position() Position {
	return Position{
		Name:  l.name,
		Index: l.index,
		Row:   l.row,
		Col:   l.col,
	}
}

func (l *Lexer) SetPosition(p Position) {
	if l.name != p.Name {
		panic("l.name != p.Name")
	}
	l.index = p.Index
	l.row = p.Row
	l.col = p.Col
}

// ---

func (l *Lexer) readEOF() (Token, bool) {
	if l.index >= len(l.input) {
		value, pos := l.read(l.index, l.index)
		return Token{
			TokenType: EOF,
			Value:     value,
			Position:  pos,
		}, true
	}

	return Token{}, false
}

func (l *Lexer) readIllegal() (Token, bool) {
	if l.index < len(l.input) {
		_, bytes := utf8.DecodeRuneInString(l.input[l.index:])
		if bytes > 0 {
			value, pos := l.read(l.index, l.index+bytes)
			return Token{
				TokenType: ILLEGAL,
				Value:     value,
				Position:  pos,
			}, true
		} else {
			pos := l.Position()
			value := "\uFFFD"
			return Token{
				TokenType: ILLEGAL,
				Value:     value,
				Position:  pos,
			}, true
		}
	}

	value, pos := l.read(l.index, l.index)
	return Token{
		TokenType: ILLEGAL,
		Value:     value,
		Position:  pos,
	}, true
}

func (l *Lexer) readLiteral(tokenType TokenType, literal string) (Token, bool) {
	if strings.HasPrefix(l.input[l.index:], literal) {
		value, pos := l.read(l.index, l.index+len(literal))
		return Token{
			TokenType: tokenType,
			Value:     value,
			Position:  pos,
		}, true
	}

	return Token{}, false
}

func (l *Lexer) readUntil1(tokenType TokenType, exclusiveDelimiters []string) (Token, bool) {
	start := l.index
	end := start

	for end = start; end < len(l.input); end++ {
		for _, exclusiveDelimiter := range exclusiveDelimiters {
			if strings.HasPrefix(l.input[end:], exclusiveDelimiter) {
				if end == start {
					return Token{}, false
				} else {
					value, pos := l.read(start, end)
					return Token{
						TokenType: tokenType,
						Value:     value,
						Position:  pos,
					}, true
				}
			}
		}
	}

	if end == start {
		return Token{}, false
	} else {
		value, pos := l.read(start, end)
		return Token{
			TokenType: tokenType,
			Value:     value,
			Position:  pos,
		}, true
	}
}

func (l *Lexer) readUntil2(tokenType TokenType, inclusiveDelimiters, exclusiveDelimiters []string) (Token, bool) {
	start := l.index
	end := start

	for end = start; end < len(l.input); end++ {
		for _, inclusiveDelimiter := range inclusiveDelimiters {
			if strings.HasPrefix(l.input[end:], inclusiveDelimiter) {
				value, pos := l.read(start, end+len(inclusiveDelimiter))
				return Token{
					TokenType: tokenType,
					Value:     value,
					Position:  pos,
				}, true
			}
		}
		for _, exclusiveDelimiter := range exclusiveDelimiters {
			if strings.HasPrefix(l.input[end:], exclusiveDelimiter) {
				if end == start {
					return Token{}, false
				} else {
					value, pos := l.read(start, end)
					return Token{
						TokenType: tokenType,
						Value:     value,
						Position:  pos,
					}, true
				}
			}
		}
	}

	if end == start {
		return Token{}, false
	} else {
		value, pos := l.read(start, end)
		return Token{
			TokenType: tokenType,
			Value:     value,
			Position:  pos,
		}, true
	}
}

func (l *Lexer) readWhile1(tokenType TokenType, bytes string) (Token, bool) {
	start := l.index
	end := start

	for end = start; end < len(l.input); end++ {
		ch := l.input[end]
		if end == start {
			if strings.IndexByte(bytes, ch) == -1 {
				return Token{}, false
			}
		} else {
			if strings.IndexByte(bytes, ch) == -1 {
				value, pos := l.read(start, end)
				return Token{
					TokenType: tokenType,
					Value:     value,
					Position:  pos,
				}, true
			}
		}
	}

	if end == start {
		return Token{}, false
	} else {
		value, pos := l.read(start, end)
		return Token{
			TokenType: tokenType,
			Value:     value,
			Position:  pos,
		}, true
	}
}

func (l *Lexer) readWhile2(tokenType TokenType, bytesFirst, bytesRest string) (Token, bool) {
	start := l.index
	end := start

	for end = start; end < len(l.input); end++ {
		ch := l.input[end]
		if end == start {
			if strings.IndexByte(bytesFirst, ch) == -1 {
				return Token{}, false
			}
		} else {
			if strings.IndexByte(bytesRest, ch) == -1 {
				value, pos := l.read(start, end)
				return Token{
					TokenType: tokenType,
					Value:     value,
					Position:  pos,
				}, true
			}
		}
	}

	if end == start {
		return Token{}, false
	} else {
		value, pos := l.read(start, end)
		return Token{
			TokenType: tokenType,
			Value:     value,
			Position:  pos,
		}, true
	}
}

// ---

func (l *Lexer) read(start, end int) (string, Position) {
	// * start is inclusive
	// * end is exclusive
	// * e.g., read(0, 1) on "x" returns "x"
	if end > len(l.input) {
		panic("read: end > len(l.input)")
	}

	if start > end {
		panic("read: start > end")
	}

	// Three jobs:

	// 1. return value of l.input[start:end]
	value := l.input[start:end]

	// 2. return position of l.input[start] (adjusting it if necessary)
	pos := l.Position()
	if start > 0 && l.input[start-1] == '\n' {
		pos.Row++
		pos.Col = 1
	}

	// 3. increment l.row, l.col, l.index
	for i := start; i < end; i++ {
		if i > 0 && l.input[i-1] == '\n' {
			l.row++
			l.col = 1
		} else {
			l.col++
		}
	}
	l.index = end

	return value, pos
}

//
// TokenType
//

// TokenType represents the type of a token
type TokenType int

const (
	ILLEGAL TokenType = iota // Make ILLEGAL the zero value

	CLOSE // "}}"

	DOT // "."

	NAME

	NEWLINE // "\n"

	OPEN_COMMENT                // "{{!"
	OPEN_PARTIAL                // "{{>"
	OPEN_SECTION_END            // "{{/"
	OPEN_SECTION_START          // "{{#"
	OPEN_SECTION_START_INVERTED // "{{^"
	OPEN_VAR                    // "{{"

	TEXT

	WHITESPACE

	EOF // Make EOF the max value
)

const (
	lower      = "abcdefghijklmnopqrstuvwxyz"
	upper      = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	underscore = "_"
	digits     = "0123456789"

	name_first = lower + upper + underscore
	name_rest  = lower + upper + underscore + digits

	whitespace = " \n\r\t"
)

func (t TokenType) String() string {
	switch t {
	case ILLEGAL:
		return "ILLEGAL"

	case CLOSE:
		return "CLOSE"

	case DOT:
		return "DOT"

	case NAME:
		return "NAME"

	case NEWLINE:
		return "NEWLINE"

	case OPEN_COMMENT:
		return "OPEN_COMMENT"
	case OPEN_PARTIAL:
		return "OPEN_PARTIAL"
	case OPEN_SECTION_END:
		return "OPEN_SECTION_END"
	case OPEN_SECTION_START:
		return "OPEN_SECTION_START"
	case OPEN_SECTION_START_INVERTED:
		return "OPEN_SECTION_START_INVERTED"
	case OPEN_VAR:
		return "OPEN_VAR"

	case TEXT:
		return "TEXT"

	case WHITESPACE:
		return "WHITESPACE"

	case EOF:
		return "EOF"

	default:
		return fmt.Sprintf("TokenType(%d)", int(t))
	}
}

//
// Token
//

// Token represents a single Token
type Token struct {
	TokenType TokenType
	Value     string
	Position  Position
}

func (t Token) String() string {
	switch t.TokenType {
	case ILLEGAL:
		if t.Value != "" {
			return fmt.Sprintf("%s(%q) at %s", t.TokenType, t.Value, t.Position)
		} else {
			return fmt.Sprintf("%s(%s) at %s", t.TokenType, "EOF", t.Position)
		}

	case CLOSE:
		return fmt.Sprintf("%s at %s", t.TokenType, t.Position)

	case DOT:
		return fmt.Sprintf("%s(%q) at %s", t.TokenType, t.Value, t.Position)

	case NAME:
		return fmt.Sprintf("%s(%q) at %s", t.TokenType, t.Value, t.Position)

	case NEWLINE:
		return fmt.Sprintf("%s at %s", t.TokenType, t.Position)

	case OPEN_COMMENT:
		return fmt.Sprintf("%s at %s", t.TokenType, t.Position)
	case OPEN_PARTIAL:
		return fmt.Sprintf("%s at %s", t.TokenType, t.Position)
	case OPEN_SECTION_END:
		return fmt.Sprintf("%s at %s", t.TokenType, t.Position)
	case OPEN_SECTION_START:
		return fmt.Sprintf("%s at %s", t.TokenType, t.Position)
	case OPEN_SECTION_START_INVERTED:
		return fmt.Sprintf("%s at %s", t.TokenType, t.Position)
	case OPEN_VAR:
		return fmt.Sprintf("%s at %s", t.TokenType, t.Position)

	case TEXT:
		return fmt.Sprintf("%s(%q) at %s", t.TokenType, t.Value, t.Position)

	case WHITESPACE:
		return fmt.Sprintf("%s(%q) at %s", t.TokenType, t.Value, t.Position)

	case EOF:
		return fmt.Sprintf("%s at %s", t.TokenType, t.Position)

	default:
		return fmt.Sprintf("%s(%q) at %s", t.TokenType, t.Value, t.Position)
	}
}

func (t Token) toIllegal() Token {
	return Token{
		TokenType: ILLEGAL,
		Value:     t.Value,
		Position:  t.Position,
	}
}

//
// TokenReader
//

// type tokenReader func() (token, bool)

//
// Position
//

// Position tracks the location of a token in the input
type Position struct {
	Name  string // File or template name
	Index int
	Row   int
	Col   int
}

func (p Position) String() string {
	if p.Name != "" {
		return fmt.Sprintf("%s:%d:%d", p.Name, p.Row, p.Col)
	}
	return fmt.Sprintf("%d:%d", p.Row, p.Col)
}

//
// Helpers
//

func IsWhitespace(s string) bool {
	// Empty string counts as whitespace?
	for i := 0; i < len(s); i++ {
		if strings.IndexByte(whitespace, s[i]) == -1 {
			return false
		}
	}
	return true
}

func TrimWhitespace(s string) string {
	return strings.Trim(s, whitespace)
}

func TrimWhitespaceLeft(s string) string {
	return strings.TrimLeft(s, whitespace)
}

func TrimWhitespaceRight(s string) string {
	return strings.TrimRight(s, whitespace)
}
