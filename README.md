# Assignment 1 — Go Basics

**Student:** Ibrokhimov Sultonbek  
**Group:** SE-2501  
**Course:** Advanced Programming 1  
**Module:** `github.com/Adidi12345/assignment1`

## Project Overview

This project is a console application developed in Go. It combines four exercises into one program with a main menu:

1. **Library** — book management.
2. **Shapes** — calculating areas and perimeters using interfaces.
3. **Company** — managing different types of employees.
4. **Bank** — managing bank accounts and transactions.

The project demonstrates basic Go concepts, including structs, methods, interfaces, maps, slices, pointers, packages, error handling, and modular program structure.

## Project Structure

```text
Assignment1/
│
├── main.go
├── go.mod
├── README.md
├── DECISIONS.md
├── AI_USAGE.md
│
├── library/
│   ├── library.go
│   └── library_test.go
│
├── shapes/
│   └── shapes.go
│
├── company/
│   └── company.go
│
└── bank/
    └── bank.go
```

## Requirements

- Go 1.17 or newer
- Terminal or an IDE with Go support

## How to Run

Open the project directory in your terminal:

```bash
cd Assignment1
```

Run the application:

```bash
go run .
```

The main menu provides access to all four exercises.

## Exercises

### 1. Library Management

The Library exercise allows users to:

- Add books with an ID, title, and author.
- Borrow available books.
- Return borrowed books.
- Display all available books.
- Prevent duplicate book IDs.
- Handle invalid operations using errors.

The library stores books in a map, using the book ID as the key.

**Sample session:**

```text
=== Library ===
1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back

Choose an option: 1
Enter book ID: B1
Enter title: Clean Code
Enter author: Robert Martin
Book added successfully.

Choose an option: 2
Enter book ID: B1
Book borrowed successfully.

Choose an option: 4
Available books:
No available books.

Choose an option: 0
```

### 2. Shapes

The Shapes exercise demonstrates interfaces and polymorphism.

It includes four shapes:

- Rectangle
- Circle
- Square
- Triangle

Each shape implements the `Shape` interface, which provides:

- `Area()`
- `Perimeter()`

The program stores different shapes in a slice of `Shape` and calculates their areas and perimeters.

**Sample session:**

```text
=== Shapes ===
Rectangle   area: 12.00   perimeter: 14.00
Circle      area: 3.14    perimeter: 6.28
Square      area: 4.00    perimeter: 8.00
Triangle    area: 6.00    perimeter: 12.00
```

### 3. Company Management

The Company exercise demonstrates interfaces and working with different employee types.

It includes:

- `Employee` interface
- `FullTimeEmployee`
- `PartTimeEmployee`
- `Company` structure

The company stores employees in a map using their IDs.

Each employee type implements `GetDetails()`, allowing the company to display different employee information through the same interface.

**Sample session:**

```text
=== Company ===
1. Add full-time employee
2. Add part-time employee
3. List employees
0. Back

Choose an option: 1
Enter employee ID: 101
Enter employee name: John
Enter monthly salary: 3000
Employee added successfully.

Choose an option: 2
Enter employee ID: 102
Enter employee name: Alex
Enter hourly rate: 20
Enter hours worked: 80
Employee added successfully.

Choose an option: 3
Employees:
ID: 101, Name: John, Type: Full-Time, Salary: 3000.00
ID: 102, Name: Alex, Type: Part-Time, Rate: 20.00, Hours: 80
```

### 4. Bank Account

The Bank exercise demonstrates structures, methods, pointers, slices, and error handling.

It supports:

- Depositing money.
- Withdrawing money.
- Checking the account balance.
- Viewing transaction history.

The account stores its transactions in a slice. Invalid operations are rejected, and unsuccessful transactions are not added to the history.

**Sample session:**

```text
=== Bank ===
1. Deposit
2. Withdraw
3. Check balance
4. Transaction history
0. Back

Choose an option: 1
Enter amount: 500
Deposit successful.

Choose an option: 2
Enter amount: 150
Withdrawal successful.

Choose an option: 3
Current balance: 350.00

Choose an option: 4
Transaction history:
Deposit: 500.00
Withdraw: 150.00
```

## Running Tests

To run all package tests:

```bash
go test ./...
```

To check the code with Go's static analysis tool:

```bash
go vet ./...
```

## Git

The project is maintained using Git.

The repository contains the development history and commits made during the assignment.

## Author

**Ibrokhimov Sultonbek**  
**Group:** SE-2501
