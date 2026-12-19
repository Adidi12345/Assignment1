# Assignment 1 — Go Basics

Single Go module containing four domain packages (`library`, `shapes`, `company`, `bank`) wired together through an interactive console menu in `main.go`.

- **Module:** `github.com/Adidi12345/assignment1`
- **Course:** Advanced Programming 1 (Attestation 1, Assignment 1)

## Project Structure

```text
assignment1/
├── go.mod
├── main.go              # Top-level menu (1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit)
├── library/
│   ├── library.go       # Book & Library structs, CRUD/borrow methods
│   └── library_test.go  # Unit tests for library package
├── shapes/
│   └── shapes.go        # Shape interface + Rectangle, Circle, Square, Triangle
├── company/
│   └── company.go       # Employee interface + FullTimeEmployee, PartTimeEmployee, Company
├── bank/
│   └── bank.go          # BankAccount struct, Deposit, Withdraw, transaction history
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## How to Run & Verify

Run all commands from the `assignment1/` directory:

```bash
# Run the interactive program
go run .

# Check for common issues
go vet ./...

# Run unit tests
go test ./...
```

## Sample Sessions

### 1. Library

```text
=== Assignment 1 ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
Choose an option: 1

Library
1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 4
Available books:
- B1: The Go Programming Language by Donovan
> 0
Returning to main menu...
```

### 2. Shapes

```text
=== Assignment 1 ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
Choose an option: 2

Rectangle | area: 12.00 | perimeter: 14.00
Circle    | area: 3.14  | perimeter: 6.28
Square    | area: 4.00  | perimeter: 8.00
Triangle  | area: 6.00  | perimeter: 12.00
```

### 3. Company

```text
=== Assignment 1 ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
Choose an option: 3

Employees:
[Full-Time] ID: 1 | Name: Alice | Monthly Salary: 500000.00
[Part-Time] ID: 2 | Name: Bob   | Hourly Rate: 4000.00 | Hours Worked: 20
```

### 4. Bank

```text
=== Assignment 1 ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
Choose an option: 4

=== Create Bank Account ===
Account number: 8 776 725 74 55
Holder name: Sultonbek

=== Bank ===
Account number: 8 776 725 74 55
Holder: Sultonbek
1. Deposit
2. Withdraw
3. Balance
4. Transaction History
0. Back
Choose an option: 1
Enter deposit amount (KZT): 50000
Successfully deposited 50000.00 KZT

Choose an option: 2
Enter withdrawal amount (KZT): 0
Error: amount must be greater than zero

Choose an option: 2
Enter withdrawal amount (KZT): 35000
Successfully withdrawn 35000.00 KZT

Choose an option: 3
Current balance: 15000.00 KZT

Choose an option: 4

=== Transaction History ===
1. Deposit      50000.00 KZT
2. Withdrawal   35000.00 KZT

Choose an option: 0
Returning to main menu...
```