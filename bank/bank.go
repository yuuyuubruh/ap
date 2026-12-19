package bank

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return errors.New("insufficient balance")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdrawal", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 { return a.Balance }

func Run() {
	in := bufio.NewReader(os.Stdin)
	account := &BankAccount{
		AccountNumber: "ACC001",
		HolderName:    "Student",
		Balance:       0,
		Transactions:  make([]Transaction, 0),
	}
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")
		choice, _ := in.ReadString('\n')
		switch strings.TrimSpace(choice) {
		case "1":
			var amount float64
			fmt.Print("Amount: ")
			if _, err := fmt.Fscan(in, &amount); err != nil {
				fmt.Println("Invalid amount.")
				_, _ = in.ReadString('\n')
				continue
			}
			_, _ = in.ReadString('\n')
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			var amount float64
			fmt.Print("Amount: ")
			if _, err := fmt.Fscan(in, &amount); err != nil {
				fmt.Println("Invalid amount.")
				_, _ = in.ReadString('\n')
				continue
			}
			_, _ = in.ReadString('\n')
			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions.")
			}
			for i, tx := range account.Transactions {
				fmt.Printf("%d. %s: %.2f\n", i+1, tx.Type, tx.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
