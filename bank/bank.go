package bank

import "fmt"

type Transaction struct {
	Kind         string
	Amount       float64
	BalanceAfter float64
}

type BankAccount struct {
	AccountNumber     string
	HolderName        string
	Balance           float64
	TransactionsSlice []Transaction
}

func NewBankAccount(accountNumber string, holderName string, initialBalance float64) *BankAccount {
	return &BankAccount{
		AccountNumber:     accountNumber,
		HolderName:        holderName,
		Balance:           initialBalance,
		TransactionsSlice: make([]Transaction, 0),
	}
}

func (account *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}

	account.Balance += amount
	account.TransactionsSlice = append(account.TransactionsSlice, Transaction{
		Kind: "Deposit", Amount: amount, BalanceAfter: account.Balance,
	})
	return nil
}

func (account *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > account.Balance {
		return fmt.Errorf("withdrawal amount cannot exceed the balance")
	}

	account.Balance -= amount
	account.TransactionsSlice = append(account.TransactionsSlice, Transaction{
		Kind: "Withdrawal", Amount: amount, BalanceAfter: account.Balance,
	})
	return nil
}

func (account *BankAccount) GetBalance() float64 {
	return account.Balance
}

func (account *BankAccount) Transactions() []Transaction {
	history := make([]Transaction, len(account.TransactionsSlice))
	copy(history, account.TransactionsSlice)
	return history
}
