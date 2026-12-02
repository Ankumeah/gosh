package main

import (
	"flag"
	"fmt"
	"os"
)

var outputFile string

func ParseArgs() string {
	if len(os.Args) <= 0 {
		fmt.Println("Potato detected. Exiting (argc <= 0)")
		os.Exit(1)
	}

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Dumb esolang written in go, transcompiled to go\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %v [-f <path>] <file>\n\n", os.Args[0])
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "  --help -h")
		fmt.Fprintln(os.Stderr, "\tPrint this text")
	}

	out := flag.String("o", "out.go", "File to write the transcompiled go file to. Default out.go")
	if out == nil {
		out = new("out.go")
	}

	if len(os.Args) == 1 {
		flag.Usage()
		os.Exit(1)
	}

	flag.Parse()

	outputFile = *out

	return flag.Arg(0)
}
