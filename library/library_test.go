package library

import "testing"

func TestLibraryBookFlow(t *testing.T) {
	lib := NewLibrary()
	book := Book{ID: "B1", Title: "The Go Programming Language", Author: "Donovan"}

	if err := lib.AddBook(book); err != nil {
		t.Fatalf("AddBook returned an unexpected error: %v", err)
	}
	if err := lib.AddBook(book); err == nil {
		t.Fatal("AddBook should reject a duplicate ID")
	}
	if err := lib.BorrowBook("missing"); err == nil {
		t.Fatal("BorrowBook should reject an unknown ID")
	}
	if err := lib.BorrowBook("B1"); err != nil {
		t.Fatalf("BorrowBook returned an unexpected error: %v", err)
	}
	if len(lib.ListAvailableBooks()) != 0 {
		t.Fatal("borrowed book should not be listed as available")
	}
	if err := lib.BorrowBook("B1"); err == nil {
		t.Fatal("BorrowBook should reject an already borrowed book")
	}
	if err := lib.ReturnBook("B1"); err != nil {
		t.Fatalf("ReturnBook returned an unexpected error: %v", err)
	}
	if len(lib.ListAvailableBooks()) != 1 {
		t.Fatal("returned book should be listed as available")
	}
	if err := lib.ReturnBook("B1"); err == nil {
		t.Fatal("ReturnBook should reject a book that is not borrowed")
	}
}
