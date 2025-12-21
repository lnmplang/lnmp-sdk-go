// Package codec - Token-based lexer for LNMP text format
package codec

import (
	"strings"
	"unicode"
)

// TokenType represents token types
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenFieldID
	TokenEquals
	TokenValue
	TokenSemicolon
	TokenOpenBrace
	TokenCloseBrace
	TokenOpenBracket
	TokenCloseBracket
	TokenComma
	TokenQuotedString
	TokenTypeHint
	TokenChecksum
	TokenError
)

// Token represents a lexical token
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

// Lexer tokenizes LNMP text format
type Lexer struct {
	input   string
	pos     int
	line    int
	column  int
	tokens  []Token
	current int
}

// NewLexer creates a new lexer
func NewLexer(input string) *Lexer {
	l := &Lexer{
		input:  input,
		pos:    0,
		line:   1,
		column: 1,
		tokens: make([]Token, 0),
	}
	l.tokenize()
	return l
}

// Next returns the next token
func (l *Lexer) Next() Token {
	if l.current >= len(l.tokens) {
		return Token{Type: TokenEOF}
	}
	t := l.tokens[l.current]
	l.current++
	return t
}

// Peek returns current token without advancing
func (l *Lexer) Peek() Token {
	if l.current >= len(l.tokens) {
		return Token{Type: TokenEOF}
	}
	return l.tokens[l.current]
}

// Reset resets the lexer to the beginning
func (l *Lexer) Reset() {
	l.current = 0
}

func (l *Lexer) tokenize() {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]

		// Skip whitespace
		if unicode.IsSpace(rune(ch)) {
			if ch == '\n' {
				l.line++
				l.column = 1
			} else {
				l.column++
			}
			l.pos++
			continue
		}

		startLine := l.line
		startCol := l.column

		switch ch {
		case '=':
			l.tokens = append(l.tokens, Token{TokenEquals, "=", startLine, startCol})
			l.pos++
			l.column++

		case ';':
			l.tokens = append(l.tokens, Token{TokenSemicolon, ";", startLine, startCol})
			l.pos++
			l.column++

		case '{':
			l.tokens = append(l.tokens, Token{TokenOpenBrace, "{", startLine, startCol})
			l.pos++
			l.column++

		case '}':
			l.tokens = append(l.tokens, Token{TokenCloseBrace, "}", startLine, startCol})
			l.pos++
			l.column++

		case '[':
			l.tokens = append(l.tokens, Token{TokenOpenBracket, "[", startLine, startCol})
			l.pos++
			l.column++

		case ']':
			l.tokens = append(l.tokens, Token{TokenCloseBracket, "]", startLine, startCol})
			l.pos++
			l.column++

		case ',':
			l.tokens = append(l.tokens, Token{TokenComma, ",", startLine, startCol})
			l.pos++
			l.column++

		case '"':
			l.readQuotedString(startLine, startCol)

		case '#':
			l.readComment()

		case 'F':
			if l.pos+1 < len(l.input) && unicode.IsDigit(rune(l.input[l.pos+1])) {
				l.readFieldID(startLine, startCol)
			} else {
				l.readValue(startLine, startCol)
			}

		default:
			if unicode.IsDigit(rune(ch)) || ch == '-' || ch == '+' {
				l.readValue(startLine, startCol)
			} else if unicode.IsLetter(rune(ch)) {
				l.readValue(startLine, startCol)
			} else {
				l.tokens = append(l.tokens, Token{TokenError, string(ch), startLine, startCol})
				l.pos++
				l.column++
			}
		}
	}
}

func (l *Lexer) readFieldID(line, col int) {
	start := l.pos
	l.pos++ // Skip 'F'
	l.column++

	for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
		l.pos++
		l.column++
	}

	l.tokens = append(l.tokens, Token{TokenFieldID, l.input[start:l.pos], line, col})
}

func (l *Lexer) readQuotedString(line, col int) {
	l.pos++ // Skip opening quote
	l.column++

	var sb strings.Builder
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == '"' {
			l.pos++
			l.column++
			break
		}
		if ch == '\\' && l.pos+1 < len(l.input) {
			l.pos++
			l.column++
			next := l.input[l.pos]
			switch next {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case '"':
				sb.WriteByte('"')
			case '\\':
				sb.WriteByte('\\')
			default:
				sb.WriteByte(next)
			}
		} else {
			sb.WriteByte(ch)
		}
		l.pos++
		l.column++
	}

	l.tokens = append(l.tokens, Token{TokenQuotedString, sb.String(), line, col})
}

func (l *Lexer) readValue(line, col int) {
	start := l.pos

	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == ';' || ch == ',' || ch == ']' || ch == '}' || unicode.IsSpace(rune(ch)) {
			break
		}
		l.pos++
		l.column++
	}

	l.tokens = append(l.tokens, Token{TokenValue, l.input[start:l.pos], line, col})
}

func (l *Lexer) readComment() {
	for l.pos < len(l.input) && l.input[l.pos] != '\n' {
		l.pos++
	}
}

// TokenCount returns number of tokens
func (l *Lexer) TokenCount() int {
	return len(l.tokens)
}

// AllTokens returns all tokens
func (l *Lexer) AllTokens() []Token {
	return l.tokens
}
