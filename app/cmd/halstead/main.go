package main

import (
	"fmt"
	"go/scanner"
	"go/token"
	"log"
	"math"
	"os"
)

func main() {
	fmt.Printf("%10s %8s %12s %10s %14s  %s\n", "Vocabulary", "Length", "Volume", "Difficulty", "Effort", "File")
	for _, path := range os.Args[1:] {
		src, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		report(path, src)
	}
}

func report(path string, src []byte) {
	file := token.NewFileSet().AddFile(path, -1, len(src))
	var lexer scanner.Scanner
	lexer.Init(file, src, nil, 0)

	operators := make(map[token.Token]bool)
	operands := make(map[string]bool)
	length, operandCount := 0, 0
	for {
		_, tok, literal := lexer.Scan()
		if tok == token.EOF {
			break
		}
		switch tok {
		case token.SEMICOLON, token.COMMA, token.RPAREN, token.RBRACK, token.RBRACE:
			continue
		}
		length++
		if tok.IsLiteral() {
			operands[literal] = true
			operandCount++
		} else {
			operators[tok] = true
		}
	}
	if lexer.ErrorCount > 0 {
		log.Fatalf("%s: %d scanner errors", path, lexer.ErrorCount)
	}

	vocabulary := len(operators) + len(operands)
	volume := float64(length) * math.Log2(float64(vocabulary))
	difficulty := float64(len(operators)) / 2 * float64(operandCount) / float64(len(operands))
	fmt.Printf("%10d %8d %12.2f %10.2f %14.2f  %s\n", vocabulary, length, volume, difficulty, volume*difficulty, path)
}
