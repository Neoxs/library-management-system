package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
	"time"
)

type Book struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	Author     string    `json:"author"`
	Available  bool      `json:"available"`
	BorrowedBy string    `json:"borrowed_by,omitempty"`
	BorrowedAt time.Time `json:"borrowed_at,omitempty"`
}

type Library struct {
	Books  []Book            `json:"books"`
	Users  map[string]string `json:"users"` // username -> full name
	NextID int               `json:"next_id"`
}

func (b *Book) CheckOut(username string) error {
	if !b.Available {
		return fmt.Errorf("book '%s' is already checked out", b.Title)
	}

	b.Available = false
	b.BorrowedBy = username
	b.BorrowedAt = time.Now()
	return nil
}

func (b *Book) Return() error {
	if b.Available {
		return fmt.Errorf("book '%s' is already available", b.Title)
	}

	b.Available = true
	b.BorrowedBy = ""
	b.BorrowedAt = time.Time{}
	return nil
}

func (b Book) Status() string {
	if b.Available {
		return "Available"
	}
	return fmt.Sprintf("Checked out by %s", b.BorrowedBy)
}

func main() {
	library, err := loadLibrary()
	if err != nil {
		fmt.Printf("Error loading library: %v\n", err)
		// Initialize empty library
		library = &Library{
			Books:  []Book{},
			Users:  make(map[string]string),
			NextID: 1,
		}
	}

	// Add some default users if none exist
	if len(library.Users) == 0 {
		library.Users["alice"] = "Alice Johnson"
		library.Users["bob"] = "Bob Smith"
		library.Users["charlie"] = "Charlie Brown"
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Library Manager ===")
		fmt.Println("1. List all books")
		fmt.Println("2. Search books")
		fmt.Println("3. Check out book")
		fmt.Println("4. Return book")
		fmt.Println("5. Add new book")
		fmt.Println("6. Add new user")
		fmt.Println("7. List users")
		fmt.Println("8. Save and exit")
		fmt.Print("Choose option: ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading input: %v\n", err)
			continue
		}

		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			library.listBooks()
		case "2":
			if err := library.searchBooks(reader); err != nil {
				fmt.Printf("Search error: %v\n", err)
			}
		case "3":
			if err := library.checkOutBook(reader); err != nil {
				fmt.Printf("Check out error: %v\n", err)
			}
		case "4":
			if err := library.returnBook(reader); err != nil {
				fmt.Printf("Return error: %v\n", err)
			}
		case "5":
			if err := library.addBook(reader); err != nil {
				fmt.Printf("Add book error: %v\n", err)
			}
		case "6":
			if err := library.addUser(reader); err != nil {
				fmt.Printf("Add user error: %v\n", err)
			}
		case "7":
			library.listUsers()
		case "8":
			if err := library.save(); err != nil {
				fmt.Printf("Error saving library: %v\n", err)
			} else {
				fmt.Println("Library saved successfully!")
			}
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option. Please try again.")
		}
	}
}

func loadLibrary() (*Library, error) {
	data, err := ioutil.ReadFile("library.json")
	if err != nil {
		return nil, err
	}

	var library Library
	err = json.Unmarshal(data, &library)
	if err != nil {
		return nil, err
	}

	return &library, nil
}

func (l *Library) save() error {
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile("library.json", data, 0644)
}

func (l *Library) listBooks() {
	if len(l.Books) == 0 {
		fmt.Println("No books in the library.")
		return
	}

	fmt.Println("\n=== All Books ===")
	for i, book := range l.Books {
		fmt.Printf("%d. %s by %s - %s\n",
			i+1, book.Title, book.Author, book.Status())
	}
}

func (l *Library) searchBooks(reader *bufio.Reader) error {
	fmt.Print("Enter search term: ")
	searchTerm, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	searchTerm = strings.ToLower(strings.TrimSpace(searchTerm))
	if searchTerm == "" {
		return fmt.Errorf("search term cannot be empty")
	}

	fmt.Println("\n=== Search Results ===")
	found := false

	for i, book := range l.Books {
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

	return nil
}

func (l *Library) checkOutBook(reader *bufio.Reader) error {
	if len(l.Books) == 0 {
		return fmt.Errorf("no books available in the library")
	}

	l.listBooks()
	fmt.Print("Enter book number to check out: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	var bookNum int
	if _, err := fmt.Sscanf(strings.TrimSpace(input), "%d", &bookNum); err != nil {
		return fmt.Errorf("invalid book number format")
	}

	if bookNum < 1 || bookNum > len(l.Books) {
		return fmt.Errorf("book number out of range")
	}

	fmt.Print("Enter your username: ")
	username, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	username = strings.TrimSpace(username)

	if _, exists := l.Users[username]; !exists {
		return fmt.Errorf("user '%s' not found. Please register first", username)
	}

	book := &l.Books[bookNum-1]
	if err := book.CheckOut(username); err != nil {
		return err
	}

	fmt.Printf("'%s' checked out successfully to %s!\n", book.Title, l.Users[username])
	return nil
}

func (l *Library) returnBook(reader *bufio.Reader) error {
	checkedOutBooks := []int{}

	fmt.Println("\n=== Checked Out Books ===")
	for i, book := range l.Books {
		if !book.Available {
			fmt.Printf("%d. %s by %s (borrowed by %s)\n",
				i+1, book.Title, book.Author, book.BorrowedBy)
			checkedOutBooks = append(checkedOutBooks, i)
		}
	}

	if len(checkedOutBooks) == 0 {
		return fmt.Errorf("no books are currently checked out")
	}

	fmt.Print("Enter book number to return: ")
	input, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	var bookNum int
	if _, err := fmt.Sscanf(strings.TrimSpace(input), "%d", &bookNum); err != nil {
		return fmt.Errorf("invalid book number format")
	}

	if bookNum < 1 || bookNum > len(l.Books) {
		return fmt.Errorf("book number out of range")
	}

	book := &l.Books[bookNum-1]
	if err := book.Return(); err != nil {
		return err
	}

	fmt.Printf("'%s' returned successfully!\n", book.Title)
	return nil
}

func (l *Library) addBook(reader *bufio.Reader) error {
	fmt.Print("Enter book title: ")
	title, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	title = strings.TrimSpace(title)

	if title == "" {
		return fmt.Errorf("book title cannot be empty")
	}

	fmt.Print("Enter book author: ")
	author, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	author = strings.TrimSpace(author)

	if author == "" {
		return fmt.Errorf("book author cannot be empty")
	}

	newBook := Book{
		ID:        l.NextID,
		Title:     title,
		Author:    author,
		Available: true,
	}

	l.Books = append(l.Books, newBook)
	l.NextID++

	fmt.Printf("Added '%s' by %s to the library!\n", title, author)
	return nil
}

func (l *Library) addUser(reader *bufio.Reader) error {
	fmt.Print("Enter username: ")
	username, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	username = strings.TrimSpace(username)

	if username == "" {
		return fmt.Errorf("username cannot be empty")
	}

	if _, exists := l.Users[username]; exists {
		return fmt.Errorf("user '%s' already exists", username)
	}

	fmt.Print("Enter full name: ")
	fullName, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	fullName = strings.TrimSpace(fullName)

	if fullName == "" {
		return fmt.Errorf("full name cannot be empty")
	}

	l.Users[username] = fullName
	fmt.Printf("Added user '%s' (%s) successfully!\n", username, fullName)
	return nil
}

func (l *Library) listUsers() {
	if len(l.Users) == 0 {
		fmt.Println("No users registered.")
		return
	}

	fmt.Println("\n=== Registered Users ===")
	for username, fullName := range l.Users {
		fmt.Printf("- %s (%s)\n", fullName, username)
	}
}
