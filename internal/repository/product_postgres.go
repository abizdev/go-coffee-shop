package repository

import "database/sql"


type PostgresProductRepository struct {
	db *sql.DB
}