package ast

import (
	"github.com/Ankumeah/gosh/lexer"
)

type Statement interface{ statement() }

type AssignStatement struct {
	Mut   bool
	Init  bool
	Var   string
	Type  lexer.Type
	Value Expr
}

func (AssignStatement) statement() {}
