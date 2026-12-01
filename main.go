package main

import (
	"fmt"
	"os"

	"github.com/Ankumeah/gosh/lexer"
)

func main() {
	lexer := lexer.Lexer{}

	tokens, err := lexer.Lex(sampleCode) // TODO: Read file
	if err != nil {
		fmt.Printf("Error parsing: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Tokens: %#v\n", tokens) // TODO: IR or some magic, idk
}
