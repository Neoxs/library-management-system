package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Book struct - Go's version of a TypeScript interface with methods
type Book struct {
	Title     string
	Author    string
	Available bool
}

// Methods on Book struct - like class methods, but attached to the type
func (b *Book) CheckOut() bool {
	if b.Available {
		b.Available = false
		return true
	}
	return false
}

func (b *Book) Return() bool {
	if !b.Available {
		b.Available = true
		return true
	}
	return false
}

func (b Book) Status() string {
	if b.Available {
		return "Available"
	}
	return "Checked Out"
}

func main() {
	// Initialize books with struct literals - much cleaner!
	books := []Book{
		{Title: "The Go Programming Language", Author: "Donovan & Kernighan", Available: true},
		{Title: "Clean Code", Author: "Robert Martin", Available: true},
		{Title: "The Pragmatic Programmer", Author: "Hunt & Thomas", Available: false},
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Library Manager ===")
		fmt.Println("1. List all books")
		fmt.Println("2. Search books")
		fmt.Println("3. Check out book")
		fmt.Println("4. Return book")
		fmt.Println("5. Add new book")
		fmt.Println("6. Exit")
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
			books = addBook(books, reader)
		case "6":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option. Please try again.")
		}
	}
}

func listBooks(books []Book) {
	fmt.Println("\n=== All Books ===")
	for i, book := range books {
		fmt.Printf("%d. %s by %s - %s\n",
			i+1, book.Title, book.Author, book.Status())
	}
}

func searchBooks(books []Book, reader *bufio.Reader) {
	fmt.Print("Enter search term: ")
	searchTerm, _ := reader.ReadString('\n')
	searchTerm = strings.ToLower(strings.TrimSpace(searchTerm))

	fmt.Println("\n=== Search Results ===")
	found := false

	for i, book := range books {
		title := strings.ToLower(book.Title)
		author := strings.ToLower(book.Author)

		if strings.Contains(title, searchTerm) || strings.Contains(author, searchTerm) {
			fmt.Printf("%d. %s by %s - %s\n",
				i+1, book.Title, book.Author, book.Status())
			found = true
		}
	}

	if !found {
		fmt.Println("No books found matching your search.")
	}
}

func checkOutBook(books []Book, reader *bufio.Reader) {
	listBooks(books)
	fmt.Print("Enter book number to check out: ")

	input, _ := reader.ReadString('\n')
	var bookNum int
	fmt.Sscanf(strings.TrimSpace(input), "%d", &bookNum)

	if bookNum < 1 || bookNum > len(books) {
		fmt.Println("Invalid book number.")
		return
	}

	book := &books[bookNum-1] // Get pointer to modify original
	if book.CheckOut() {
		fmt.Printf("'%s' checked out successfully!\n", book.Title)
	} else {
		fmt.Printf("'%s' is already checked out.\n", book.Title)
	}
}

func returnBook(books []Book, reader *bufio.Reader) {
	fmt.Println("\n=== Checked Out Books ===")
	hasCheckedOut := false

	for i, book := range books {
		if !book.Available {
			fmt.Printf("%d. %s by %s\n",
				i+1, book.Title, book.Author)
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

	book := &books[bookNum-1]
	if book.Return() {
		fmt.Printf("'%s' returned successfully!\n", book.Title)
	} else {
		fmt.Printf("'%s' is already available.\n", book.Title)
	}
}

func addBook(books []Book, reader *bufio.Reader) []Book {
	fmt.Print("Enter book title: ")
	title, _ := reader.ReadString('\n')
	title = strings.TrimSpace(title)

	fmt.Print("Enter book author: ")
	author, _ := reader.ReadString('\n')
	author = strings.TrimSpace(author)

	newBook := Book{
		Title:     title,
		Author:    author,
		Available: true,
	}

	books = append(books, newBook)
	fmt.Printf("Added '%s' by %s to the library!\n", title, author)

	return books
}
