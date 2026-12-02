package ast

// [WARNING]
//
// It is reccamended to have a bottle of
// bleach nearby in case you have to wash your eyes

import (
	"fmt"

	"github.com/Ankumeah/gosh/lexer"
)

func Parse(tokens []lexer.Token) (Root, error) {
	root := Root{}

	var statement Statement

	for _, token := range tokens {
		switch token.Typ {
		case lexer.NewlineTokenType:
			if statement != nil {
				root.Statements = append(root.Statements, statement)
				statement = nil
			}
			continue
		case lexer.KeywordTokenType:
			if statement != nil {
				return root, fmt.Errorf("Unexpected keyword: %s", token.Data)
			}

			switch token.Data {
			case "const":
				statement = AssignStatement{Mut: false, Init: true}
			case "var":
				statement = AssignStatement{Mut: true, Init: true}
			}
		case lexer.VariableTokenType, lexer.LitralTokenType:
			switch t := statement.(type) {
			case AssignStatement:
				if t.Var == "" {
					t.Var = token.Data
				} else {
					switch v := t.Value.(type) {
					case MathExpr:
						if v.LHS == nil {
							v.LHS = LitralExpr{Value: token.Data}
							t.Value = v
						} else if v.RHS == nil {
							v.RHS = LitralExpr{Value: token.Data}
							t.Value = v
						} else {
							return root, fmt.Errorf("Unexpected variable: %s", token.Data)
						}
					case nil:
						t.Value = LitralExpr{Value: token.Data}
					}
				}

				statement = t
			case nil:
				statement = AssignStatement{Init: false, Var: token.Data}
			}
		case lexer.OprationTokenType:
			switch token.Data {
			case "+":
				switch t := statement.(type) {
				case AssignStatement:
					switch v := t.Value.(type) {
					case LitralExpr:
						t.Value = MathExpr{
							LHS: v,
							OP:  "+",
						}
					case MathExpr:
						return root, fmt.Errorf("Unexpected oprator: %s", token.Data)
					}

					statement = t
				case nil:
					return root, fmt.Errorf("Unexpected oprator: %s", token.Data)
				}
			}
		case lexer.AssignTokenType:
			switch t := statement.(type) {
			case AssignStatement:
				if t.Var == "" {
					return root, fmt.Errorf("Unexpected assignment: %s", token.Data)
				}
			default:
				return root, fmt.Errorf("Unexpected assignment: %s", token.Data)
			}
		}
	}

	return root, nil
}
