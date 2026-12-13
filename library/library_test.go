package library

import "testing"

func TestAddBorrowAndReturnBook(t *testing.T) {
	librarySystem := NewLibrary()
	book := Book{ID: "B1", Title: "Go", Author: "Author"}

	if err := librarySystem.AddBook(book); err != nil {
		t.Fatalf("AddBook returned an error: %v", err)
	}
	if err := librarySystem.AddBook(book); err == nil {
		t.Fatal("duplicate AddBook should return an error")
	}
	if err := librarySystem.BorrowBook("B1"); err != nil {
		t.Fatalf("BorrowBook returned an error: %v", err)
	}
	if err := librarySystem.BorrowBook("B1"); err == nil {
		t.Fatal("borrowing twice should return an error")
	}
	if err := librarySystem.ReturnBook("B1"); err != nil {
		t.Fatalf("ReturnBook returned an error: %v", err)
	}
	if len(librarySystem.ListAvailableBooks()) != 1 {
		t.Fatal("returned book should be available")
	}
}
