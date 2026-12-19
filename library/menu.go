package library

import (
	"bufio"
	"fmt"
	"strings"
)

// Run starts the library console menu (L7).
// It returns when the user chooses 0 (Back).
func Run(in *bufio.Reader) {
	lib := NewLibrary()

	for {
		fmt.Println()
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		choice, ok := readLine(in, "> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			id, _ := readLine(in, "ID: ")
			title, _ := readLine(in, "Title: ")
			author, _ := readLine(in, "Author: ")
			if id == "" {
				fmt.Println("Error: ID must not be empty")
				continue
			}
			err := lib.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			id, _ := readLine(in, "ID: ")
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			id, _ := readLine(in, "ID: ")
			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

// readLine prints a prompt and reads one trimmed line.
// ok is false when the input has ended.
func readLine(in *bufio.Reader, prompt string) (string, bool) {
	fmt.Print(prompt)
	line, err := in.ReadString('\n')
	text := strings.TrimSpace(line)
	if err != nil && text == "" {
		return "", false
	}
	return text, true
}
