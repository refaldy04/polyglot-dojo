package main

import (
    "encoding/json"
    "errors"
    "log"
    "net/http"
)

type PaymentRequest struct {
    Amount  int64 `json:"amount"`
    Balance int64 `json:"balance"`
}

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

func paymentHandler(w http.ResponseWriter, r *http.Request) {
    var req PaymentRequest

    // TODO 1: Set Content-Type header
    w.Header().Set("Content-Type", "application/json")

    // TODO 2: Decode JSON request body
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"valid": false, "error": "Invalid JSON"})
		return
	}

    // TODO 3: Call validatePayment()
	err = validatePayment(req.Amount, req.Balance)

    // TODO 4: Return HTTP 400 if validation fails
    if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"valid": false, "error": err.Error()})
        return
    }

    // TODO 5: Return HTTP 200 if validation succeeds
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]any{"valid": true})
}


func main() {
    http.HandleFunc(
        "POST /payments/validate",
        paymentHandler,
    )

    addr := ":3000"
    log.Printf("Starting HTTP server on %s", addr)
    log.Fatal(http.ListenAndServe(addr, nil))
}
