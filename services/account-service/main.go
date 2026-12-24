package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"database/sql"
	"errors"
)

type Account struct {
	ID      string `json:"id"`
	OwnerID string `json:"ownerId"`
}

func newShowAccountHandler(lookup func(context.Context, string) (Account, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		defer func() {
			log.Printf("Запит рахунку завершено: метод=%s тривалість=%s",
				r.Method, time.Since(startedAt))
		}()

		id := r.PathValue("id")

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		account, err := lookup(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Рахунок не знайдено", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("Помилка читання рахунку з PostgreSQL: %v", err)
			http.Error(w, "Дані рахунку тимчасово недоступні", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(account)

		if err != nil {
			log.Printf("Помилка запису відповіді: %v", err)
		}
	}
}

func main() {
	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 5*time.Second)

	db, dbErr := openAccountsDB(startupCtx, os.Getenv("BANKING_DATABASE_URL"))
	cancelStartup()

	if dbErr != nil {
		log.Fatal("Не вдалося підключитися до PostgreSQL: ", dbErr)
	}
	defer db.Close()

	//============================================

	http.HandleFunc("/accounts/{id}", newShowAccountHandler(
		func(ctx context.Context, id string) (Account, error) {
			return findAccountInDB(ctx, db, id)
		},
	))

	http.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()

		err := db.PingContext(ctx) //перевіряє чи го програма може звязатись із PostgreSQL
		if err != nil {
			http.Error(w, "PostgreSQL недоступний", http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
	})

	http.HandleFunc("/livez", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	address := os.Getenv("BANKING_HTTP_ADDR")
	if address == "" {
		address = "localhost:8080"
	}

	fmt.Println("Сервер слухає", address)
	err := http.ListenAndServe(address, nil)

	if err != nil {
		fmt.Println(err)
	}
}
