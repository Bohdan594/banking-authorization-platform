package main

import (
	"context"
	"database/sql"
	"errors"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func openAccountsDB(ctx context.Context, databaseURL string) (*sql.DB, error) {
	if databaseURL == "" {
		return nil, errors.New("змінна BANKING_DATABASE_URL не задана")
	}

	db, err := sql.Open("pgx", databaseURL) // pgx це драйвер для го який передає команду постгресу
	if err != nil {
		return nil, err
	}

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func findAccountInDB(ctx context.Context, db *sql.DB, id string) (Account, error) {
	var account Account

	err := db.QueryRowContext(ctx,
		"SELECT id, owner_id FROM accounts WHERE id = $1",
		id,
	).Scan(&account.ID, &account.OwnerID)
	if err != nil {
		return Account{}, err
	}

	return account, nil
}
