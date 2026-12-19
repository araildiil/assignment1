package bank

import (
	"errors"
	"fmt"
)

// Transaction is one successful deposit or withdrawal.
type Transaction struct {
	Type         string // "deposit" or "withdraw"
	Amount       float64
	BalanceAfter float64
}

// BankAccount holds the balance and the history of transactions (B1).
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

// NewBankAccount returns an account with zero balance and no transactions.
func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

// Deposit adds money; the amount must be greater than 0 (B2, B5).
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "deposit", Amount: amount, BalanceAfter: a.Balance})
	return nil
}

// Withdraw takes money out; the amount must be > 0 and not above the balance (B3, B5).
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdraw amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "withdraw", Amount: amount, BalanceAfter: a.Balance})
	return nil
}

// GetBalance returns the current balance (B4).
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
