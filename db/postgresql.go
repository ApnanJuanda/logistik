package db

import (
	"database/sql"
	_ "github.com/lib/pq"
	"lion_logistik/lib/env"
	"log"
)

func PostgresqlOpen() *sql.DB {
	var sqlDb *sql.DB
	var err error
	sqlDb, err = sql.Open("postgres", env.String("POSTGRESQL_URL", "postgresql://postgres:postgres@127.0.0.1:5432/db_lion?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	return sqlDb
}
