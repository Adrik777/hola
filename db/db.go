package db

import (
	"context"
	"database/sql"
	"sync"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var (
	postgres *sql.DB
	once     sync.Once
)

func Instance() *sql.DB {
	once.Do(func() {
		var err error
		dsn := "postgres://postgres:password@localhost:5432/mydb?sslmode=disable"
		postgres, err = sql.Open("pgx", dsn)
		if err != nil {
			panic(err)
		}

	})
	return postgres
}
func init() {
	ctx := context.Background()
	if err := Instance().PingContext(ctx); err != nil {
		panic(err)
	}
}
