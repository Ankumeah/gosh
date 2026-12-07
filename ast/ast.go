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
		case lexer.VariableTokenType, lexer.LitralTokenType: // TODO: I have no fucking idea ATP
			switch t := statement.(type) {
			case AssignStatement:
				if t.Var == "" {
					if token.Typ != lexer.VariableTokenType {
						return root, fmt.Errorf("Invalid var name in assign: %s", token.Data)
					}

					t.Var = token.Data
				} else {
					switch v := t.Value.(type) {
					case LitralExpr:
						return root, fmt.Errorf("Unexpected identifier after litral: %s", token.Data)
					case MathExpr:
						if v.RHS == nil {
							v.RHS = LitralExpr{Value: token.Data}
							t.Value = v
						} else {
							t.Value = writeRHS(v, token.Data).(MathExpr)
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
			switch t := statement.(type) {
			case AssignStatement:
				switch v := t.Value.(type) {
				case LitralExpr:
					t.Value = MathExpr{
						LHS: v,
						OP:  token.Data,
					}
				case MathExpr:
					t.Value = nestRHS(t.Value, token.Data)
				}

				statement = t
			default:
				return root, fmt.Errorf("Unexpected oprator: %s", token.Data)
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

func nestRHS(expr Expr, op string) Expr {
	switch e := expr.(type) {
	case LitralExpr:
		expr = MathExpr{
			LHS: e,
			OP:  op,
		}
	case MathExpr:
		e.RHS = nestRHS(e.RHS, op)
		expr = e
	}

	return expr
}

func writeRHS(expr Expr, value string) Expr {
	switch e := expr.(type) {
	case nil:
		expr = LitralExpr{Value: value}
	case LitralExpr:
		e.Value = value
		expr = e
	case MathExpr:
		e.RHS = writeRHS(e.RHS, value)
		expr = e
	}

	return expr
}
