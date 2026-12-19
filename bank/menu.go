package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// Run starts the bank console menu (B6).
// It returns when the user chooses 0 (Back).
func Run(in *bufio.Reader) {
	account := NewBankAccount("KZ-0001", "Arailym Amangeldi")

	for {
		fmt.Println()
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		choice, ok := readLine(in, "> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			amount, err := readAmount(in)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposited %.2f\n", amount)
			}
		case "2":
			amount, err := readAmount(in)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdrew %.2f\n", amount)
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range account.Transactions {
				fmt.Printf("%d. %-8s %10.2f  balance: %.2f\n", i+1, t.Type, t.Amount, t.BalanceAfter)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

// readAmount asks for an amount and converts it to float64.
func readAmount(in *bufio.Reader) (float64, error) {
	text, _ := readLine(in, "Amount: ")
	amount, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", text)
	}
	return amount, nil
}

// readLine prints a prompt and reads one trimmed line.
// ok is false when the input has ended.
func readLine(in *bufio.Reader, prompt string) (string, bool) {
	fmt.Print(prompt)
	line, err := in.ReadString('\n')
	text := strings.TrimSpace(line)
	if err != nil && text == "" {
		return "", false
	}
	return text, true
}
