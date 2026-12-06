package main

import (
    "errors"
    "fmt"
)

func validatePayment(amount int64, balance int64) error {
    // Implement your logic here
	if amount <= 0 {
        return errors.New("INVALID_AMOUNT")
    }

	if amount < 10000 {
		return errors.New("BELOW_MINIMUM")
	}

	if amount > balance {
		return errors.New("INSUFFICIENT_BALANCE")
	}

	return nil
}

func main() {
    err := validatePayment(5000, 1000)
    fmt.Println(err)
}