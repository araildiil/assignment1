package library

import (
	"bufio"
	"fmt"
	"strings"
)


func Run(reader *bufio.Reader) {
	lib := NewLibrary()

	for {
		fmt.Println()
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		choice, ok := readLine(reader, "> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			id, _ := readLine(reader, "ID: ")
			title, _ := readLine(reader, "Title: ")
			author, _ := readLine(reader, "Author: ")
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
			id, _ := readLine(reader, "ID: ")
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			id, _ := readLine(reader, "ID: ")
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


func readLine(reader *bufio.Reader, prompt string) (string, bool) {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	text := strings.TrimSpace(line)
	if err != nil && text == "" {
		return "", false
	}
	return text, true
}
