package main

import (
	"errors"
)

type customer struct {
	id      int
	balance float64
}

type transactionType string

const (
	transactionDeposit    transactionType = "deposit"
	transactionWithdrawal transactionType = "withdrawal"
)

type transaction struct {
	customerID      int
	amount          float64
	transactionType transactionType
}

// Don't touch above this line
func updateBalance(ptrCustomer *customer, trans transaction) error {
	switch trans.transactionType {
	case transactionDeposit:
		ptrCustomer.balance += trans.amount
	case transactionWithdrawal:
		if ptrCustomer.balance < trans.amount {
			return errors.New("insufficient funds")
		}
		ptrCustomer.balance -= trans.amount
	default:
		return errors.New("unknown transaction type")
	}
	return nil
}

// ?
