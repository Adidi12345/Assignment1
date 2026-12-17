# Assignment 1 – Library (Exercise 1)

This is an intermediate version containing only Exercise 1: Library Management System.
The Shapes, Company, and Bank packages are intentionally not included yet.

## Requirements covered

- `Book` struct with `ID`, `Title`, `Author`, and `IsBorrowed`.
- `Library` stores books in `map[string]Book`.
- `NewLibrary() *Library`.
- `AddBook`, `BorrowBook`, `ReturnBook`, and `ListAvailableBooks`.
- Console menu: Add, Borrow, Return, List available, Back.
- Input validation and error messages for the required edge cases.

## Open and run in VS Code

1. Extract the ZIP archive.
2. In VS Code, choose **File → Open Folder...**.
3. Select the extracted `assignment1_library` folder.
4. Open `main.go`.
5. Use **Run → Start Without Debugging** or the Run button if your Go extension displays it.

The project is a Go module. The normal Go command for running it from the project folder is `go run .`.

## Sample session

```text
=== Assignment 1 ===
1. Library
0. Exit
Choose an option: 1

=== Library ===
1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back
Choose an option: 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.

Choose an option: 4
Available books:
ID: B1 | Title: The Go Programming Language | Author: Donovan

Choose an option: 2
ID: B1
Book borrowed.

Choose an option: 4
No available books.

Choose an option: 3
ID: B1
Book returned.
```

## Notes

- Go map iteration order is not guaranteed, so available books are not promised to appear in insertion order.
- The top-level menu currently contains only Library and Exit because the other three exercises are being added later.
- This ZIP does not contain the Git history required for the final submission.
