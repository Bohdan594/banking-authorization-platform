package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestSimulateTransfer(t *testing.T) {
    request := httptest.NewRequest(http.MethodPost, "/accounts/456/transfers", nil)
    response := httptest.NewRecorder()

    router := http.NewServeMux()
    router.HandleFunc("POST /accounts/{id}/transfers", simulateTransfer)
    router.ServeHTTP(response, request)

    if response.Code != http.StatusOK {
        t.Errorf("отримали статус %d, очікували 200", response.Code)
    }
}