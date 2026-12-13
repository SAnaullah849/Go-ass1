package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{Books: make(map[string]Book)}
}

func (library *Library) AddBook(book Book) error {
	if _, exists := library.Books[book.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", book.ID)
	}
	library.Books[book.ID] = book
	return nil
}

func (library *Library) BorrowBook(id string) error {
	book, exists := library.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}

	book.IsBorrowed = true
	library.Books[id] = book
	return nil
}

func (library *Library) ReturnBook(id string) error {
	book, exists := library.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}

	book.IsBorrowed = false
	library.Books[id] = book
	return nil
}

func (library *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0)
	for _, book := range library.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}
