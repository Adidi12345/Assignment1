package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Adidi12345/assignment1/bank"
	"github.com/Adidi12345/assignment1/company"
	"github.com/Adidi12345/assignment1/library"
	"github.com/Adidi12345/assignment1/shapes"
)

func main() {
	lib := library.NewLibrary()
	comp := company.NewCompany()
	reader := bufio.NewReader(os.Stdin)

	var bankAccount *bank.BankAccount

	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		choice := readLine(reader)

		switch choice {
		case "1":
			runLibraryMenu(reader, lib)
		case "2":
			runShapesMenu()
		case "3":
			runCompanyMenu(reader, comp)
		case "4":
			if bankAccount == nil {
				bankAccount = createBankAccount(reader)
			}
			bank.Run(reader, bankAccount)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option. Please choose 1, 2, 3, 4 or 0.")
		}
	}
}

func createBankAccount(reader *bufio.Reader) *bank.BankAccount {
	fmt.Println("\n=== Create Bank Account ===")

	fmt.Print("Account number: ")
	accountNumber := readLine(reader)

	fmt.Print("Holder name: ")
	holderName := readLine(reader)

	return bank.NewBankAccount(accountNumber, holderName)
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

func runCompanyMenu(reader *bufio.Reader, comp *company.Company) {
	for {
		fmt.Println("\n=== Company ===")
		fmt.Println("1. Add full-time employee")
		fmt.Println("2. Add part-time employee")
		fmt.Println("3. List employees")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")

		choice := readLine(reader)

		switch choice {
		case "1":
			addFullTimeEmployee(reader, comp)
		case "2":
			addPartTimeEmployee(reader, comp)
		case "3":
			comp.ListEmployees()
		case "0":
			return
		default:
			fmt.Println("Invalid option. Please choose 0, 1, 2 or 3.")
		}
	}
}

func addFullTimeEmployee(reader *bufio.Reader, comp *company.Company) {
	id := readEmployeeID(reader)

	fmt.Print("Name: ")
	name := readLine(reader)

	fmt.Print("Monthly Salary: ")
	salary := readFloat(reader)

	employee := company.FullTimeEmployee{
		ID:            id,
		Name:          name,
		MonthlySalary: salary,
	}

	if err := comp.AddEmployee(id, employee); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Employee added.")
}

func addPartTimeEmployee(reader *bufio.Reader, comp *company.Company) {
	id := readEmployeeID(reader)

	fmt.Print("Name: ")
	name := readLine(reader)

	fmt.Print("Hourly Rate: ")
	rate := readFloat(reader)

	fmt.Print("Hours Worked: ")
	hours := readFloat(reader)

	employee := company.PartTimeEmployee{
		ID:          id,
		Name:        name,
		HourlyRate:  rate,
		HoursWorked: hours,
	}

	if err := comp.AddEmployee(id, employee); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Employee added.")
}

func readEmployeeID(reader *bufio.Reader) uint64 {
	for {
		fmt.Print("Employee ID: ")
		value := readLine(reader)

		id, err := strconv.ParseUint(value, 10, 64)
		if err == nil {
			return id
		}

		fmt.Println("Invalid ID. Please enter a positive integer.")
	}
}

func readFloat(reader *bufio.Reader) float64 {
	for {
		value := readLine(reader)

		number, err := strconv.ParseFloat(value, 64)
		if err == nil {
			return number
		}

		fmt.Print("Invalid number. Try again: ")
	}
}

func readLine(reader *bufio.Reader) string {
	value, _ := reader.ReadString('\n')
	return strings.TrimSpace(value)
}
