package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Adidi12345/assignment1/library"
	"github.com/Adidi12345/assignment1/shapes"
)

func main() {
	lib := library.NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		choice := readLine(reader)

		switch choice {
		case "1":
			runLibraryMenu(reader, lib)
		case "2":
			runShapesMenu()
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option. Please choose 1, 2 or 0.")
		}
	}
}

func runLibraryMenu(reader *bufio.Reader, lib *library.Library) {
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")

		choice := readLine(reader)

		switch choice {
		case "1":
			addBook(reader, lib)
		case "2":
			borrowBook(reader, lib)
		case "3":
			returnBook(reader, lib)
		case "4":
			listAvailableBooks(lib)
		case "0":
			return
		default:
			fmt.Println("Invalid option. Please choose a number from 0 to 4.")
		}
	}
}

func addBook(reader *bufio.Reader, lib *library.Library) {
	fmt.Print("ID: ")
	id := readLine(reader)

	fmt.Print("Title: ")
	title := readLine(reader)

	fmt.Print("Author: ")
	author := readLine(reader)

	book := library.Book{
		ID:     id,
		Title:  title,
		Author: author,
	}

	if err := lib.AddBook(book); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Book added.")
}

func borrowBook(reader *bufio.Reader, lib *library.Library) {
	fmt.Print("ID: ")
	id := readLine(reader)

	if err := lib.BorrowBook(id); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Book borrowed.")
}

func returnBook(reader *bufio.Reader, lib *library.Library) {
	fmt.Print("ID: ")
	id := readLine(reader)

	if err := lib.ReturnBook(id); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Book returned.")
}

func listAvailableBooks(lib *library.Library) {
	books := lib.ListAvailableBooks()

	if len(books) == 0 {
		fmt.Println("No available books.")
		return
	}

	fmt.Println("\nAvailable books:")
	for _, book := range books {
		fmt.Printf("ID: %s | Title: %s | Author: %s\n",
			book.ID, book.Title, book.Author)
	}
}

func runShapesMenu() {
	fmt.Println("\n=== Shapes ===")

	var shapesList []shapes.Shape

	shapesList = append(shapesList,
		shapes.Rectangle{Width: 4, Height: 3},
		shapes.Circle{Radius: 1},
		shapes.Square{Side: 2},
		shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
	)

	for _, shape := range shapesList {
		fmt.Printf("%-11s area: %.2f   perimeter: %.2f\n",
			getShapeName(shape),
			shape.Area(),
			shape.Perimeter(),
		)
	}
}

func getShapeName(shape shapes.Shape) string {
	switch shape.(type) {
	case shapes.Rectangle:
		return "Rectangle"
	case shapes.Circle:
		return "Circle"
	case shapes.Square:
		return "Square"
	case shapes.Triangle:
		return "Triangle"
	default:
		return "Unknown"
	}
}

func readLine(reader *bufio.Reader) string {
	value, _ := reader.ReadString('\n')
	return strings.TrimSpace(value)
}
