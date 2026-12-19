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
