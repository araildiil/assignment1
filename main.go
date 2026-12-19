package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/arailymamangeldi/assignment1/bank"
	"github.com/arailymamangeldi/assignment1/company"
	"github.com/arailymamangeldi/assignment1/library"
	"github.com/arailymamangeldi/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println()
		fmt.Println("=== Assignment 1 ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")

		line, err := reader.ReadString('\n')
		choice := strings.TrimSpace(line)
		if err != nil && choice == "" {
			fmt.Println()
			return
		}

		switch choice {
		case "1":
			library.Run(reader)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run(reader)
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown option, choose 0-4")
		}
	}
}
