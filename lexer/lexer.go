package lexer

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Ankumeah/gosh/utils"
)

type Lexer struct {
	tokens []Token
}

func (l *Lexer) Lex(s string) ([]Token, error) {
	for col, line := range strings.Split(s, "\n") {
		tokens, err := lexLine(col, line)
		if err != nil {
			return nil, err
		}

		l.tokens = append(l.tokens, tokens...)
		l.tokens = append(l.tokens, Token{Typ: NewlineTokenType, Data: "\n"})
	}

	return l.tokens, nil
}

func lexLine(col int, line string) ([]Token, error) {
	tokens := []Token{}

	for word := range strings.FieldsSeq(line) {
		if keyword, ok := keywords[word]; ok {
			tokens = append(tokens, keyword)
		} else if oprator, ok := oprators[word]; ok {
			tokens = append(tokens, oprator)
		} else if word == "=" {
			tokens = append(tokens, Token{Typ: AssignTokenType, Data: "="})
		} else {
			var typ TokenType

			if _, err := strconv.ParseInt(word, 10, 64); err == nil {
				typ = LitralTokenType
			} else if utils.IsValidName(word) {
				typ = VariableTokenType
			} else {
				return nil, fmt.Errorf("Invalid token at line %d: %s\n", col, word)
			}

			tokens = append(tokens, Token{Typ: typ, Data: word})
		}
	}

	return tokens, nil
}
