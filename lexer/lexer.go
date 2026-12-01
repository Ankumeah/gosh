package lexer

import (
	"fmt"
	"strings"
)

type Lexer struct {
	Tokens []Token
}

func (l *Lexer) Lex(s string) ([]Token, error) {
	for col, line := range strings.Split(s, "\n") {
		tokens, err := lexLine(col, line)
		if err != nil {
			return nil, err
		}

		l.Tokens = append(l.Tokens, tokens...)
	}

	return l.Tokens, nil
}

func lexLine(col int, line string) ([]Token, error) {
	tokens := []Token{}

	inQuote := false
	curData := []byte{}

	for word := range strings.FieldsSeq(line) {
		if inQuote {
			if word[len(word)-1] == '"' {
				inQuote = false
				curData = append(curData, []byte(word)[:len(word)-1]...)
				tokens = append(tokens, LitralToken{typ: StringType, data: string(curData)})
			} else {
				curData = append(curData, []byte(word)...)
			}
		} else if word[0] == '"' {
			inQuote = true
			curData = append(curData, []byte(word)[1:]...)
		} else if word == "const" {
			tokens = append(tokens, ConstToken{})
		} else if word == "=" {
			tokens = append(tokens, EqualToken{})
		} else {
			tokens = append(tokens, NameToken{data: word})
		}
	}

	if inQuote {
		return nil, fmt.Errorf("Unclosed quote at: %d:%d", col, len(line))
	}

	return tokens, nil
}
