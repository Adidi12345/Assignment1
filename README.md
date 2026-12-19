# Go Programming — Assignment 1

A console-based application developed using **Go (Golang)** for Advanced Programming 1.

The project demonstrates fundamental Go programming concepts through four independent modules: Library Management, Shapes, Company Management, and Banking.

## Features

### 1. Library Management
- Add new books.
- Borrow books.
- Return borrowed books.
- Display available books.
- Prevent duplicate book IDs.
- Handle invalid operations and missing books.

### 2. Shapes
- Rectangle
- Circle
- Square
- Triangle
- Calculate area and perimeter using a common Shape interface.

### 3. Company Management
- Employee interface.
- Full-time employees.
- Part-time employees.
- Salary and hourly rate calculations.
- Display employee information.

### 4. Banking System
- Create a bank account.
- Deposit money.
- Withdraw money.
- Check account balance.
- View transaction history.
- Validate transaction amounts.
- Prevent withdrawals exceeding the available balance.

All banking amounts are displayed in **KZT (Kazakhstani tenge)**.

## Technologies

- **Language:** Go (Golang)
- **Version:** Compatible with the Go version specified in `go.mod`
- **Standard Library:** Go built-in packages
- **Testing:** Go testing package
- **Version Control:** Git and GitHub

## Project Structure

```text
Assignment1/
│
├── main.go
├── go.mod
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
├── bank/
│   └── bank.go
│
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Getting Started

### Prerequisites

Install Go on your computer.

Check your installation:

```bash
go version
```

### Clone the Repository

```bash
git clone https://github.com/Adidi12345/Assignment1.git
```

Navigate to the project directory:

```bash
cd Assignment1
```

### Run the Application

```bash
go run .
```

## Main Menu

After starting the application, the following menu appears:

```text
=== Assignment 1 ===

1. Library
2. Shapes
3. Company
4. Bank
0. Exit

Choose an option:
```

Select a number to open the corresponding module.

## Testing and Code Verification

Run all unit tests:

```bash
go test ./...
```

Check the code for common errors:

```bash
go vet ./...
```

Run the application:

```bash
go run .
```

## Concepts Demonstrated

This assignment demonstrates several fundamental programming concepts:

- **Structs:** Organizing related data.
- **Methods:** Defining behavior for custom types.
- **Interfaces:** Implementing common behavior across different types.
- **Pointers:** Working with references to data.
- **Slices:** Managing collections of elements.
- **Packages:** Organizing code into separate modules.
- **Error Handling:** Handling invalid input and operations.
- **Unit Testing:** Verifying application behavior.

## Author

**Sultonbek Ibrokhimov**

**Group:** SE-2501

**Course:** Advanced Programming 1

**Assignment:** Assignment 1 — Go Basics

---


*Developed as part of the Advanced Programming 1 coursework.*
