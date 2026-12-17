package library

import (
	"errors"
	"fmt"
	"strings"
)

// Book represents one book in the library.
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library stores books by their unique ID.
type Library struct {
	books map[string]Book
}

// NewLibrary creates an empty library.
func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

// AddBook adds a book unless its ID is empty or already used.
func (l *Library) AddBook(book Book) error {
	book.ID = strings.TrimSpace(book.ID)
	book.Title = strings.TrimSpace(book.Title)
	book.Author = strings.TrimSpace(book.Author)

	if book.ID == "" {
		return errors.New("book ID cannot be empty")
	}
	if book.Title == "" {
		return errors.New("book title cannot be empty")
	}
	if book.Author == "" {
		return errors.New("book author cannot be empty")
	}
	if _, exists := l.books[book.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", book.ID)
	}

	book.IsBorrowed = false
	l.books[book.ID] = book
	return nil
}

// BorrowBook marks a book as borrowed.
func (l *Library) BorrowBook(id string) error {
	id = strings.TrimSpace(id)

	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}

	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

// ReturnBook marks a borrowed book as available.
func (l *Library) ReturnBook(id string) error {
	id = strings.TrimSpace(id)

	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}

	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

// ListAvailableBooks returns all books that are not currently borrowed.
func (l *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0)

	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}

	return available
}
