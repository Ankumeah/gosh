package lexer

type TokenType uint

const (
	KeywordTokenType TokenType = iota
	AssignTokenType
	OprationTokenType
	VariableTokenType
	LitralTokenType
	NewlineTokenType
)

type Type uint

const (
	IntType Type = iota
)
