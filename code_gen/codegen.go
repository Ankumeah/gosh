package codegen

import (
	"fmt"
	"strings"

	"github.com/Ankumeah/gosh/ast"
)

func CodeGen(root ast.Root) string {
	code := strings.Builder{}

	code.WriteString("package main\n\nfunc main() {\n")

	for _, statement := range root.Statements {
		code.WriteString("\t")
		switch s := statement.(type) {
		case ast.AssignStatement:
			if s.Init {
				if s.Mut {
					code.WriteString("var")
				} else {
					code.WriteString("const")
				}
			}
			code.WriteString(
				fmt.Sprintf(
					" %s = %s",
					s.Var, genExprCode(s.Value),
				),
			)
		}
		code.WriteString("\n")
	}

	code.WriteString("}\n")

	return code.String()
}

func genExprCode(expr ast.Expr) string {
	code := strings.Builder{}

	if e, ok := expr.(ast.LitralExpr); ok {
		code.WriteString(e.Value)
	} else if e, ok := expr.(ast.MathExpr); ok {
		code.WriteString(
			fmt.Sprintf(
				"%s %s %s",
				genExprCode(e.LHS), e.OP, genExprCode(e.RHS),
			),
		)
	}

	return code.String()
}
