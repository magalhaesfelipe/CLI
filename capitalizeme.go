package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide an argument")
		return
	}

	input := os.Args[1]
	fmt.Println(strings.ToUpper(input))
}

// INSTRUCTIONS:
// 1. go build -o capitalizeme.exe capitalizeme.go
// 2. capitalizeme lowercasestring
// 3. LOWERCASESTRING (output)