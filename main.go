package main

import (
	"fmt"
	"os"

	"github.com/Ankumeah/gosh/ast"
	codegen "github.com/Ankumeah/gosh/code_gen"
	"github.com/Ankumeah/gosh/lexer"
)

func main() {
	content := ReadFile(ParseArgs())

	tokens, err := (&lexer.Lexer{}).Lex(content)
	if err != nil {
		fmt.Printf("Error lexing: %v\n", err)
		os.Exit(1)
	}

	root, err := ast.Parse(tokens)
	if err != nil {
		fmt.Printf("Error paresing: %v\n", err)
		os.Exit(1)
	}

	WriteFile(codegen.CodeGen(root))
}
