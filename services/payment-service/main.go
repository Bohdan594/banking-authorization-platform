package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type TransferResult struct {
	AccountID string `json:"accountId"`
	Status    string `json:"status"`
}

func simulateTransfer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	result := TransferResult{
		AccountID: id,
		Status:    "simulated",
	}

	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(result)

	if err != nil {
		fmt.Println("Помилка запису відповіді:", err)
	}
}

func main() {
	http.HandleFunc("POST /accounts/{id}/transfers", simulateTransfer)

	address := os.Getenv("BANKING_HTTP_ADDR")
	if address == "" {
		address = "localhost:8081"
	}

	fmt.Println("Payment Service слухає", address)
	err := http.ListenAndServe(address, nil)
	if err != nil {
		fmt.Println(err)
	}
}
