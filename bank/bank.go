package bank

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"strconv"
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

func NewBankAccount(accountNumber, holderName string) *BankAccount {
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
		Balance:       0,
		Transactions:  []Transaction{},
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be greater than zero")
	}

	newBalance := a.Balance + amount
	if math.IsInf(newBalance, 0) {
		return errors.New("balance is too large")
	}

	a.Balance = newBalance
	a.Transactions = append(a.Transactions, Transaction{
		Type:   "Deposit",
		Amount: amount,
	})

	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be greater than zero")
	}

	if amount > a.Balance {
		return errors.New("insufficient balance")
	}

	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:   "Withdrawal",
		Amount: amount,
	})

	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func Run(reader *bufio.Reader, account *BankAccount) {
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("Account number:", account.AccountNumber)
		fmt.Println("Holder:", account.HolderName)
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction History")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")

		choice := readLine(reader)

		switch choice {
		case "1":
			fmt.Print("Enter deposit amount (KZT): ")
			amount := readAmount(reader)

			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Successfully deposited %.2f KZT\n", amount)
			}

		case "2":
			fmt.Print("Enter withdrawal amount (KZT): ")
			amount := readAmount(reader)

			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Successfully withdrawn %.2f KZT\n", amount)
			}

		case "3":
			fmt.Printf("Current balance: %.2f KZT\n", account.GetBalance())

		case "4":
			showTransactionHistory(account)

		case "0":
			fmt.Println("Returning to main menu...")
			return

		default:
			fmt.Println("Invalid option. Please choose 0, 1, 2, 3 or 4.")
		}
	}
}

func showTransactionHistory(account *BankAccount) {
	fmt.Println("\n=== Transaction History ===")

	if len(account.Transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}

	for i, transaction := range account.Transactions {
		fmt.Printf("%d. %-12s %.2f KZT\n",
			i+1, transaction.Type, transaction.Amount)
	}
}

func readAmount(reader *bufio.Reader) float64 {
	for {
		value := readLine(reader)
		amount, err := strconv.ParseFloat(value, 64)

		if err == nil {
			return amount
		}

		fmt.Print("Invalid amount. Try again: ")
	}
}

func readLine(reader *bufio.Reader) string {
	value, _ := reader.ReadString('\n')
	return strings.TrimSpace(value)
}
