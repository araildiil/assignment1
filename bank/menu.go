package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func Run(reader *bufio.Reader) {
	account := NewBankAccount("KZ-0001", "Arailym Amangeldi")

	for {
		fmt.Println()
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		choice, ok := readLine(reader, "> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			amount, err := readAmount(reader)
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
			amount, err := readAmount(reader)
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

func readAmount(reader *bufio.Reader) (float64, error) {
	text, _ := readLine(reader, "Amount: ")
	amount, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", text)
	}
	return amount, nil
}

func readLine(reader *bufio.Reader, prompt string) (string, bool) {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	text := strings.TrimSpace(line)
	if err != nil && text == "" {
		return "", false
	}
	return text, true
}
