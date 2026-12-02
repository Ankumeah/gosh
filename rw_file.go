package main

import (
	"fmt"
	"io"
	"os"
)

func ReadFile(file string) string {
	f, err := os.Open(file)
	if err != nil {
		fmt.Printf("Error opening %s: %v\n", file, err)
		os.Exit(1)
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		fmt.Printf("Error reading %s: %v\n", file, err)
		os.Exit(1)
	}

	return string(content)
}

func WriteFile(content string) {
	f, err := os.OpenFile(
		outputFile,
		os.O_CREATE|os.O_RDWR,
		0o644,
	)
	if err != nil {
		fmt.Printf("Error opening/creating %s: %v\n", outputFile, err)
		os.Exit(1)
	}
	defer f.Close()

	if _, err = f.Write([]byte(content)); err != nil {
		fmt.Printf("Error writing %s: %v\n", outputFile, err)
		os.Exit(1)
	}
}
