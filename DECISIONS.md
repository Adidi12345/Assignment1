## Checkpoint – week 2 practice, 18.12.2026

Sultonbek, SE-2501. Reviewer: Nurdaulet.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 5:35, 0 hint(s) – Circle confusion.
- Change race: Employees in order – 3/3 tests in 3:39.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: ListAvailableBooks — clearly tells what it does and returns.
- The least clear name, and why: e in AddEmployee — too short, employee would be clearer.

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                | Req. | Topic | Result | My prediction                                                                                                                                                                                                     | Did what A1 asks |
| ------------------- | ---- | ----- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Same list twice?    | L6   | Maps  | ✓      | No, the order won't be the same every time (unless my code explicitly sorts the keys). In Go, map iteration order is intentionally randomized, so B1, B2, B3, B4 can be printed in a different order on each run. | –                |
| Same employee twice | C4   | Maps  | ✓      | employee with ID 1 already exists                                                                                                                                                                                 | –                |
| Forget make         | L2   | Maps  | ✓      | –                                                                                                                                                                                                                 | –                |

### Recall – my code from memory

| Question                                                                       | My answer                  | Result |
| ------------------------------------------------------------------------------ | -------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction | ✓      |
| The exact error message when you borrow a book that does not exist.            | Book not found             | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit() Withdraw()       | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | fmt.Printf("%T\n", shape)  | ✓      |
| Key type and value type of the map in Company.                                 | map[string]Employee        | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

### 5. Checkpoint Reflection

During the week 2 practice on December 18, 2026, my reviewer Nurdaulet checked my understanding of the project. I passed the official checks for the Library, Shapes, and Bank exercises, as well as the main project requirements. I also completed the change race task, where I had to display employees in order. No major problems were found during the review.

After the checkpoint, I continued working on the project. On December 19, I added the Bank account operations and transaction history and connected the Bank menu to the main application. I also improved the project documentation.

