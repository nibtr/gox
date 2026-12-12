package lexer

import "fmt"

type Token struct {
	TokenType TokenType
	Lexeme    string
	Literal   any
	Line      uint32
}

// NewToken returns a new token instance
func NewToken(tokenType TokenType, lexeme string, literal any, line uint32) Token {
	return Token{
		TokenType: tokenType,
		Lexeme:    lexeme,
		Literal:   literal,
		Line:      line,
	}
}

func (t Token) String() string {
	return fmt.Sprintf("%s %s %v", tokenName[t.TokenType], t.Lexeme, t.Literal)
}

// TokenType enum
type TokenType int

const (
	// single character
	LEFT_PAREN TokenType = iota
	RIGHT_PAREN
	LEFT_BRACE
	RIGHT_BRACE
	COMMA
	DOT
	MINUS
	PLUS
	COLON
	SEMICOLON
	SLASH
	STAR
	QUESTION

	// 1 or 2 character
	BANG
	BANG_EQUAL
	EQUAL
	EQUAL_EQUAL
	GREATER
	GREATER_EQUAL
	LESS
	LESS_EQUAL

	// literals
	IDENTIFIER
	STRING
	NUMBER

	// keywords
	AND
	CLASS
	STATIC
	ELSE
	FALSE
	FUNC
	FOR
	IF
	NIL
	OR
	PRINT
	RETURN
	SUPER
	THIS
	TRUE
	VAR
	WHILE
	BREAK
	CONTINUE

	EOF
)

var tokenName = map[TokenType]string{
	LEFT_PAREN:  "LEFT_PAREN",
	RIGHT_PAREN: "RIGHT_PAREN",
	LEFT_BRACE:  "LEFT_BRACE",
	RIGHT_BRACE: "RIGHT_BRACE",
	COMMA:       "COMMA",
	DOT:         "DOT",
	MINUS:       "MINUS",
	PLUS:        "PLUS",
	COLON:       "COLON",
	SEMICOLON:   "SEMICOLON",
	SLASH:       "SLASH",
	STAR:        "STAR",
	QUESTION:    "QUESTION",

	BANG:          "BANG",
	BANG_EQUAL:    "BANG_EQUAL",
	EQUAL:         "EQUAL",
	EQUAL_EQUAL:   "EQUAL_EQUAL",
	LESS:          "LESS",
	LESS_EQUAL:    "LESS_EQUAL",
	GREATER:       "GREATER",
	GREATER_EQUAL: "GREATER_EQUAL",

	NUMBER:     "NUMBER",
	IDENTIFIER: "IDENTIFER",
	STRING:     "STRING",

	AND:      "AND",
	CLASS:    "CLASS",
	STATIC:   "STATIC",
	ELSE:     "ELSE",
	FALSE:    "FALSE",
	FUNC:     "FUNC",
	FOR:      "FOR",
	IF:       "IF",
	NIL:      "NIL",
	OR:       "OR",
	PRINT:    "PRINT",
	RETURN:   "RETURN",
	SUPER:    "SUPER",
	THIS:     "THIS",
	TRUE:     "TRUE",
	VAR:      "VAR",
	WHILE:    "WHILE",
	BREAK:    "BREAK",
	CONTINUE: "CONTINUE",

	EOF: "EOF",
}

var keywords = map[string]TokenType{
	"and":      AND,
	"class":    CLASS,
	"static":   STATIC,
	"else":     ELSE,
	"false":    FALSE,
	"func":     FUNC,
	"for":      FOR,
	"if":       IF,
	"nil":      NIL,
	"or":       OR,
	"print":    PRINT,
	"return":   RETURN,
	"super":    SUPER,
	"this":     THIS,
	"true":     TRUE,
	"var":      VAR,
	"while":    WHILE,
	"break":    BREAK,
	"continue": CONTINUE,
}
