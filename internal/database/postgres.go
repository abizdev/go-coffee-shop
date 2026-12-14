package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		closeErr := db.Close()
		if closeErr != nil {
			return nil, errors.Join(
				fmt.Errorf("ping postgres: %w", err),
				fmt.Errorf("close postgres connection: %w", closeErr),
			)
		}

		return nil, fmt.Errorf("ping postgress: %w", err)
	}

	return db, nil
}
