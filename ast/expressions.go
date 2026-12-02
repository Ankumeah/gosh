package ast

type Expr interface{ expr() }

type MathExpr struct {
	LHS Expr
	OP  string
	RHS Expr
}

func (MathExpr) expr() {}

type LitralExpr struct {
	Value string
}

func (LitralExpr) expr() {}
