package token

type TokenType string

const (
	// Identifiers & Literals
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	IDENT  = "IDENT"  // add, foobar, x, y, ...
	INT    = "INT"    // 1343456
	STRING = "STRING" // "foobar"

	// Arithmetic Operators
	PLUS     = "+"
	MINUS    = "-"
	ASTERISK = "*"
	SLASH    = "/"
	PERCENT  = "%"

	// Assignment Operators
	ASSIGN   = "="
	PLUS_ASSIGN     = "+="
	MINUS_ASSIGN    = "-="
	ASTERISK_ASSIGN = "*="
	SLASH_ASSIGN    = "/="
	PERCENT_ASSIGN  = "%="
	LEFT_SHIFT_ASSIGN  = "<<="
	RIGHT_SHIFT_ASSIGN = ">>="
	AND_ASSIGN      = "&="
	XOR_ASSIGN      = "^="
	OR_ASSIGN       = "|="

	// Comparison Operators
	EQ     = "=="
	NOT_EQ = "!="
	LT     = "<"
	GT     = ">"
	LTE    = "<="
	GTE    = ">="

	// Logical Operators
	AND     = "&&"
	OR      = "||"
	NOT     = "!"

	// Bitwise Operators
	AND_BITWISE  = "&"
	OR_BITWISE   = "|"
	XOR_BITWISE  = "^"
	COMPLEMENT   = "~"
	LEFT_SHIFT   = "<<"
	RIGHT_SHIFT  = ">>"

	// Other Operators
	INCREMENT = "++"
	DECREMENT = "--"

	// Delimiters
	COMMA     = ","
	SEMICOLON = ";"
	COLON     = ":"
	DOT       = "."
	ARROW     = "->"

	LPAREN   = "("
	RPAREN   = ")"
	LBRACE   = "{"
	RBRACE   = "}"
	LBRACKET = "["
	RBRACKET = "]"

	// Keywords - C Language

	// Data types
	INT      = "INT"
	FLOAT    = "FLOAT"
	DOUBLE   = "DOUBLE"
	CHAR     = "CHAR"
	SHORT    = "SHORT"
	LONG     = "LONG"
	VOID     = "VOID"
	SIGNED   = "SIGNED"
	UNSIGNED = "UNSIGNED"

	// Operator & Utility
	RETURN  = "RETURN"
	SIZEOF  = "SIZEOF"
	GOTO    = "GOTO"
	TYPEDEF = "TYPEDEF"

	// Control Flow
	IF       = "IF"
	ELSE     = "ELSE"
	SWITCH   = "SWITCH"
	CASE     = "CASE"
	DEFAULT  = "DEFAULT"
	FOR      = "FOR"
	WHILE    = "WHILE"
	DO       = "DO"
	BREAK    = "BREAK"
	CONTINUE = "CONTINUE"

	// Storage Class
	AUTO     = "AUTO"
	REGISTER = "REGISTER"
	STATIC   = "STATIC"
	EXTERN   = "EXTERN"

	// Type Qualifiers
	CONST    = "CONST"
	VOLATILE = "VOLATILE"

	// User Defined Types
	STRUCT = "STRUCT"
	UNION  = "UNION"
	ENUM   = "ENUM"
)

type Token struct{
	Type TokenType
	Literal string
}

var keywords = map[string]TokenType{
	// Data type keywords
	"int": INT,
	"float": FLOAT,
	"double": DOUBLE,
	"char": CHAR,
	"short": SHORT,
	"long": LONG,
	"void": VOID,
	"signed": SIGNED,
	"unsigned": UNSIGNED,
	// Operator & Utility Keywords
	"return": RETURN,
	"sizeof": SIZEOF,
	"goto": GOTO,
	"typedef": TYPEDEF,
	// Control Flow Keywords
	"if": IF,
	"else": ELSE,
	"switch": SWITCH,
	"case": CASE,
	"default": DEFAULT,
	"for": FOR,
	"while": WHILE,
	"do": DO,
	"break": BREAK,
	"continue": CONTINUE,
	// Storage Class Keywords
	"auto": AUTO,
	"register": REGISTER,
	"static": STATIC,
	"extern": EXTERN,
	// Type Qualifiers
	"const": CONST,
	"volatile": VOLATILE,
	// User Defined Types
	"struct": STRUCT,
	"union": UNION,
	"enum": ENUM,
	// Others (constants)
	"NULL": NULL,
	"TRUE": TRUE,
	"FALSE": FALSE,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}