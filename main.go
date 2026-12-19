package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/student/assignment1/bank"
	"github.com/student/assignment1/company"
	"github.com/student/assignment1/library"
	"github.com/student/assignment1/shapes"
)

var reader = bufio.NewReader(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)
	s, _ := reader.ReadString('\n')
	return strings.TrimSpace(s)
}

func main() {
	for {
		fmt.Println("\n=== Assignment 1: Go Basics ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		switch readLine("> ") {
		case "1":
			library.Run()
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run()
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
