package bank

import "testing"

func TestDepositWithdrawAndHistory(t *testing.T) {
	account := NewBankAccount("0001", "Holder", 100)

	if err := account.Deposit(0); err == nil {
		t.Fatal("zero deposit should return an error")
	}
	if err := account.Withdraw(101); err == nil {
		t.Fatal("withdrawal above balance should return an error")
	}
	if err := account.Deposit(25); err != nil {
		t.Fatalf("Deposit returned an error: %v", err)
	}
	if err := account.Withdraw(10); err != nil {
		t.Fatalf("Withdraw returned an error: %v", err)
	}
	if account.GetBalance() != 115 {
		t.Fatalf("expected balance 115, got %.2f", account.GetBalance())
	}
	if len(account.Transactions()) != 2 {
		t.Fatalf("expected 2 successful transactions, got %d", len(account.Transactions()))
	}
}
