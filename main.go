package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Slice of books - similar to JS array, but with important differences
	books := []map[string]interface{}{
		{"title": "The Go Programming Language", "author": "Donovan & Kernighan", "available": true},
		{"title": "Clean Code", "author": "Robert Martin", "available": true},
		{"title": "The Pragmatic Programmer", "author": "Hunt & Thomas", "available": false},
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Library Manager ===")
		fmt.Println("1. List all books")
		fmt.Println("2. Search books")
		fmt.Println("3. Check out book")
		fmt.Println("4. Return book")
		fmt.Println("5. Exit")
		fmt.Print("Choose option: ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			listBooks(books)
		case "2":
			searchBooks(books, reader)
		case "3":
			checkOutBook(books, reader)
		case "4":
			returnBook(books, reader)
		case "5":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option. Please try again.")
		}
	}
}

func listBooks(books []map[string]interface{}) {
	fmt.Println("\n=== All Books ===")
	for i, book := range books {
		status := "Available"
		if !book["available"].(bool) {
			status = "Checked Out"
		}
		fmt.Printf("%d. %s by %s - %s\n",
			i+1, book["title"], book["author"], status)
	}
}

func searchBooks(books []map[string]interface{}, reader *bufio.Reader) {
	fmt.Print("Enter search term: ")
	searchTerm, _ := reader.ReadString('\n')
	searchTerm = strings.ToLower(strings.TrimSpace(searchTerm))

	fmt.Println("\n=== Search Results ===")
	found := false

	for i, book := range books {
		title := strings.ToLower(book["title"].(string))
		author := strings.ToLower(book["author"].(string))

		if strings.Contains(title, searchTerm) || strings.Contains(author, searchTerm) {
			status := "Available"
			if !book["available"].(bool) {
				status = "Checked Out"
			}
			fmt.Printf("%d. %s by %s - %s\n",
				i+1, book["title"], book["author"], status)
			found = true
		}
	}

	if !found {
		fmt.Println("No books found matching your search.")
	}
}

func checkOutBook(books []map[string]interface{}, reader *bufio.Reader) {
	listBooks(books)
	fmt.Print("Enter book number to check out: ")

	input, _ := reader.ReadString('\n')
	var bookNum int
	fmt.Sscanf(strings.TrimSpace(input), "%d", &bookNum)

	if bookNum < 1 || bookNum > len(books) {
		fmt.Println("Invalid book number.")
		return
	}

	book := books[bookNum-1]
	if book["available"].(bool) {
		book["available"] = false
		fmt.Printf("'%s' checked out successfully!\n", book["title"])
	} else {
		fmt.Printf("'%s' is already checked out.\n", book["title"])
	}
}

func returnBook(books []map[string]interface{}, reader *bufio.Reader) {
	fmt.Println("\n=== Checked Out Books ===")
	hasCheckedOut := false

	for i, book := range books {
		if !book["available"].(bool) {
			fmt.Printf("%d. %s by %s\n",
				i+1, book["title"], book["author"])
			hasCheckedOut = true
		}
	}

	if !hasCheckedOut {
		fmt.Println("No books are currently checked out.")
		return
	}

	fmt.Print("Enter book number to return: ")
	input, _ := reader.ReadString('\n')
	var bookNum int
	fmt.Sscanf(strings.TrimSpace(input), "%d", &bookNum)

	if bookNum < 1 || bookNum > len(books) {
		fmt.Println("Invalid book number.")
		return
	}

	book := books[bookNum-1]
	if !book["available"].(bool) {
		book["available"] = true
		fmt.Printf("'%s' returned successfully!\n", book["title"])
	} else {
		fmt.Printf("'%s' is already available.\n", book["title"])
	}
}
