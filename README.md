# Assignment 1 – Go Basics

Advanced Programming 1 · Arailym Amangeldi · SE-2528

One Go module with four packages: `library`, `shapes`, `company`, `bank`.
`main.go` shows a top-level menu and runs the chosen exercise.

## How to run

```bash
cd assignment1
go run .
```

Checks before submitting:

```bash
gofmt -l .      # prints nothing = code is formatted
go vet ./...    # prints nothing = no problems found
```

## Project structure

```
assignment1/
├── go.mod
├── main.go             top-level menu: 1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
├── library/library.go  Book, Library, NewLibrary, AddBook, BorrowBook, ReturnBook, ListAvailableBooks
├── library/menu.go     Run – the library console menu
├── shapes/shapes.go    Shape interface, Rectangle, Circle, Square, Triangle, Run
├── company/company.go  Employee interface, FullTimeEmployee, PartTimeEmployee, Company, Run
├── bank/bank.go        Transaction, BankAccount, Deposit, Withdraw, GetBalance
├── bank/menu.go        Run – the bank console menu
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Sample sessions

### 1. Library

```
=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
...
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 2
ID: B1
Book borrowed.
> 2
ID: B1
Error: book B1 is already borrowed
> 4
No available books.
> 3
ID: B1
Book returned.
> 4
B1 | The Go Programming Language | Donovan
> 0
```

### 2. Shapes

```
=== Shapes ===
Rectangle area:  12.00  perimeter:  14.00
Circle    area:   3.14  perimeter:   6.28
Square    area:   4.00  perimeter:   8.00
Triangle  area:   6.00  perimeter:  12.00
```

### 3. Company

```
=== Company ===
Error: employee with ID 2 already exists
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 450000.00
Part-time | ID: 2 | Name: Daniyar | Rate: 3000.00/h | Hours: 40.0 | Pay: 120000.00
Full-time | ID: 3 | Name: Madina | Monthly salary: 520000.00
```

### 4. Bank

```
=== Bank ===
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 2
Amount: 50
Error: insufficient funds: balance is 0.00
> 1
Amount: 100
Deposited 100.00
> 2
Amount: 30
Withdrew 30.00
> 3
Balance: 70.00
> 4
1. deposit      100.00  balance: 100.00
2. withdraw      30.00  balance: 70.00
> 0
```
