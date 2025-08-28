package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Book data - like a simple JS object, but with explicit types
	var bookTitle string = "The Go Programming Language"
	var bookAuthor string = "Donovan & Kernighan"
	var isAvailable bool = true

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Library Manager ===")
		fmt.Println("1. View book")
		fmt.Println("2. Check out book")
		fmt.Println("3. Return book")
		fmt.Println("4. Exit")
		fmt.Print("Choose option: ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			fmt.Printf("\nTitle: %s\n", bookTitle)
			fmt.Printf("Author: %s\n", bookAuthor)
			if isAvailable {
				fmt.Println("Status: Available")
			} else {
				fmt.Println("Status: Checked Out")
			}

		case "2":
			if isAvailable {
				isAvailable = false
				fmt.Println("Book checked out successfully!")
			} else {
				fmt.Println("Sorry, book is already checked out.")
			}

		case "3":
			if !isAvailable {
				isAvailable = true
				fmt.Println("Book returned successfully!")
			} else {
				fmt.Println("Book is already available.")
			}

		case "4":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid option. Please try again.")
		}
	}
}
