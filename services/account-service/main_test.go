package main

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestShowAccount(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/accounts/456", nil)
	response := httptest.NewRecorder()

	router := http.NewServeMux()
	router.HandleFunc("/accounts/{id}", newShowAccountHandler(
		func(_ context.Context, id string) (Account, error) {
			if id != "456" {
				t.Errorf("отримали ID %q, очікували 456", id)
			}

			return Account{ID: id, OwnerID: "bob"}, nil
		},
	))
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Errorf("отримали статус %d, очікували 200", response.Code)
	}
}

func TestAccountNotFound(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/accounts/999", nil)
	response := httptest.NewRecorder()

	router := http.NewServeMux()
	router.HandleFunc("/accounts/{id}", newShowAccountHandler(
		func(_ context.Context, id string) (Account, error) {
			return Account{}, sql.ErrNoRows
		},
	))
	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Errorf("отримали статус %d, очікували 404", response.Code)
	}
}

func TestAccountLookupTimeout(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/accounts/123", nil)
	response := httptest.NewRecorder()

	router := http.NewServeMux()
	router.HandleFunc("/accounts/{id}", newShowAccountHandler(
		func(ctx context.Context, _ string) (Account, error) {
			<-ctx.Done()
			return Account{}, ctx.Err()
		},
	))
	router.ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Errorf("отримали статус %d, очікували 503", response.Code)
	}
}
