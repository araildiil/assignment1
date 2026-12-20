# DECISIONS

## 1. Why a map for books and a slice for transactions?

In `library/library.go` the `Library` struct keeps `books map[string]Book`, because every
operation (`AddBook`, `BorrowBook`, `ReturnBook`) starts from a book ID. With a map,
`l.books[id]` finds the book directly, and `AddBook` checks for a duplicate ID with
`_, exists := l.books[b.ID]` in one step. In `bank/bank.go` the `BankAccount` keeps
`Transactions []Transaction`, because history is a sequence: order matters and we only ever
append and read from first to last. If I swapped them, every book lookup would need a loop
over the whole slice and duplicate checks would become O(n), and the transaction history
would lose its order, because Go does not keep map iteration order, and I would have to
invent keys for transactions.

## 2. A method that must have a pointer receiver

`func (a *BankAccount) Deposit(amount float64) error` in `bank/bank.go` must use a pointer
receiver. With a value receiver `(a BankAccount)`, Go passes a copy of the account, so
`a.Balance += amount` and the `append` to `a.Transactions` change only the copy. The method
would return `nil` (success), but after it the balance would still be 0 and the history
empty. I checked it by temporarily changing the receiver to a value: deposit 100 printed
"Deposited 100.00" but option 3 still printed "Balance: 0.00". I changed it back to `*BankAccount`.

## 3. How does ListEmployees print the right details?

`Company` in `company/company.go` stores `map[uint64]Employee`, where `Employee` is an
interface with one method, `GetDetails() string`. Both `FullTimeEmployee` and
`PartTimeEmployee` implement `GetDetails` in their own way. `ListEmployees` only calls
`c.employees[id].GetDetails()`; at run time Go calls the method of the concrete type that is
stored inside the interface value. That is why a full-time employee prints "Monthly salary"
and a part-time employee prints rate, hours and pay, without any type switch in
`ListEmployees`.

## 4. Change request: list available books in the order they were added

A map does not remember insertion order, and now `ListAvailableBooks` sorts by ID. I would
add a field `order []string` to the `Library` struct and initialise it in `NewLibrary`. In
`AddBook`, after the duplicate check, I would `append(l.order, b.ID)`. Then
`ListAvailableBooks` would loop over `l.order` instead of over the map, look up each book with
`l.books[id]`, keep it if `!book.IsBorrowed`, and the `sort.Slice` call would be removed.
The map stays, because `BorrowBook` and `ReturnBook` still need fast lookup by ID.

## 5. Checkpoint

There was no checkpoint at the week 2 practice (the teacher cancelled it),
so I did a self-check. Checks 1–4 passed: go run . started, go vet ./...
printed nothing, adding B1 twice gave "book with ID B1 already exists",
borrowing B7 gave "book B7 not found", the 3-4-5 triangle printed 6.00 and
12.00, and the bank refused a deposit of 0 and a withdrawal of 50 with
balance 0; the history showed only successful operations.
Clearest name: BorrowBook, it says exactly what the method does.
Least clear name: `in` in library/menu.go and bank/menu.go, it does not say
it is a reader of user input. I renamed it to `reader` in the commit
"rename in to reader after self-check".

## Checkpoint – week 2 practice, 20.12.2026

Arailym Amangeldi, SE-2528. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 3, ~ 1, ✗ 2), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                                                                                           |
| --- | -------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | go run . started, I opened Library, Shapes, Company and Bank from the top menu and exited with 0. go vet ./... printed nothing.                                                                |
| 2   | Library errors       | Passed | Added B1, then B1 again: "Error: book with ID B1 already exists". Borrow X9: "Error: book X9 not found".                                                                                       |
| 3   | Shapes 3-4-5         | Passed | Shapes printed "Triangle area: 6.00 perimeter: 12.00" for the 3-4-5 triangle.                                                                                                                  |
| 4   | Bank edge cases      | Passed | Deposit 0: "Error: deposit amount must be greater than 0". Deposit 100, withdraw 150: "Error: insufficient funds: balance is 100.00". History showed only "1. deposit 100.00 balance: 100.00". |

- The clearest name, and why: BorrowBook in library/library.go – it says exactly what the method does, and its errors ("book X9 not found", "book B1 is already borrowed") match the name.
- The least clear name, and why: `in` in main.go, library/menu.go and bank/menu.go – it did not say it is a reader of user input. I renamed it to `reader` in the commit "rename in to reader after checkpoint".

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() \*Library makes the map             | OK     | –    |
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
| C3  | Company keeps map[uint64]Employee; NewCompany() \*Company                         | OK     | –    |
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

| Card                     | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                                                                                                                                                                                                            | Did what A1 asks |
| ------------------------ | ---- | --------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Forget make              | L2   | Maps                  | ✗      | In library/library.go, if NewLibrary returns &Library{} without make, the books map is nil. In AddBook                                                                                                                                                                                                                                                                                                     | yes              |
| Remove one star          | B2   | Pointer receivers     | ✗      | In bank/bank.go, if Deposit has a value receiver (a BankAccount) instead of (a \*BankAccount), Go passes a copy of the account. a.Balance += amount and the append to a.Transactions change only the copy, and Deposit still returns nil. So the menu prints "Deposited 50.00", but Balance shows 0.00 and the transaction history stays empty. The pointer receiver lets Deposit change the real account. | yes              |
| Same employee twice      | C4   | Maps                  | ~      | In company/company.go the Company map is map[uint64]Employee: the key type is uint64 (the employee ID) and the value type is the Employee interface, so one map holds both FullTimeEmployee and PartTimeEmployee. AddEmployee checks the key with \_, exists := c.employees[id] and returns the error instead of overwriting.                                                                              | yes              |
| A book that is not there | L4   | Errors and edge cases | ✓      | Error: book X9 not found Error: book B1 is not borrowed                                                                                                                                                                                                                                                                                                                                                    | yes              |
| Same list twice?         | L6   | Maps                  | ✓      | B1 / <title> / <author> B2 / <title> / <author> B3 / <title> / <author> B4 / <title> / <author> Same order every time: map order in Go is random, but ListAvailableBooks in library/library.go sorts the books by ID with sort.Slice before returning them.                                                                                                                                                | yes              |
| Zero and minus           | B2   | Errors and edge cases | ✓      | Error: deposit amount must be greater than 0 Error: deposit amount must be greater than 0 Both are refused by this line in Deposit in bank/bank.go: if amount <= 0 { return errors.New("deposit amount must be greater than 0") }. The balance and the transaction history do not change.                                                                                                                  | yes              |

### Bug forecast – on my own

| Bug                    | My forecast                                                                                                                                                                                                                                                                                                                      | What I saw                                                                                                                                                                                                           | Result |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Borrowed but not saved | In library/library.go, BorrowBook gets a copy of the book from the map, so without l.books[id] = book the change IsBorrowed = true is lost. Borrow still prints "Book borrowed.", but List available still shows the book, and borrowing it again succeeds instead of giving "book B1 is already borrowed".                      | go vet ./... printed nothing, the code compiles. Borrow B1 printed "Book borrowed." twice with no error, and List available still showed B1, so the borrow was not saved in the map.                                 | ✓      |
| Lost side              | In shapes/shapes.go, Triangle.Perimeter would return SideA + SideB = 7 for the 3-4-5 triangle. My Area uses Heron's formula with p = t.Perimeter() / 2, so the area breaks too: p = 3.5 and the area becomes about 1.15. In menu 2 (Shapes) the Triangle line would show area 1.15 and perimeter 7.00 instead of 6.00 and 12.00. | go vet ./... printed nothing. In menu 2 the Triangle line showed area 1.15 and perimeter 7.00 instead of 6.00 and 12.00, so the forecast was right: Area also broke because it uses Perimeter() for Heron's formula. | ✓      |
| Friendly overdraft     | In bank/bank.go, Withdraw would accept up to 100 more than the balance. In menu 4 (Bank), with balance 0, withdraw 50 would print "Withdrew 50.00", Balance would show -50.00, and the history would list the withdrawal. Only more than balance + 100 would still give "insufficient funds".                                    | go vet ./... printed nothing. With balance 0, withdraw 50 printed "Withdrew 50.00" and Balance showed -50.00, so the overdraft bug went through without any error.                                                   | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                        | Result |
| ------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                                                                                       | ✓      |
| The exact error message when you borrow a book that does not exist.            | book X9 not found                                                                                                | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | All three: Deposit, Withdraw and GetBalance use \*BankAccount.                                                   | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | shapeName(s Shape) uses a type switch switch s.(type) and returns "Rectangle", "Circle", "Square" or "Triangle". | ✓      |
| Key type and value type of the map in Company.                                 | map[uint64]Employee: key uint64, value is the Employee interface.                                                | ✓      |

### To revise before the Defence Quiz

- Pointer receivers – Lecture 2: value receiver = copy, pointer receiver = the original.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)
