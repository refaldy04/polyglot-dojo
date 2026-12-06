function validatePayment(amount: number, balance: number): void {
  if (amount <= 0) {
    throw new Error("INVALID_AMOUNT");
  }

  if (amount < 10000) {
    throw new Error("BELOW_MINIMUM");
  }

  if (amount > balance) {
    throw new Error("INSUFFICIENT_BALANCE");
  }
}
