package main

import (
	"fmt"
	"os"

	"github.com/Ankumeah/gosh/ast"
	"github.com/Ankumeah/gosh/lexer"
)

func main() {
	lexer := lexer.Lexer{}

	tokens, err := lexer.Lex(sampleCode) // TODO: Read file
	if err != nil {
		fmt.Printf("Error lexing: %v\n", err)
		os.Exit(1)
	}

	root, err := ast.Parse(tokens)
	if err != nil {
		fmt.Printf("Error paresing: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("AST: %#v\n", root) // TODO: Code gen
}
