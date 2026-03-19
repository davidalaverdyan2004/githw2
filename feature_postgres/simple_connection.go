package feature_postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func CheckConnection(ctx context.Context) *pgx.Conn {
	conn, err := pgx.Connect(ctx, "postgres://postgres:1971@localhost:5432/postgres")
	if err != nil {
		panic(err)
	}

	if err := conn.Ping(ctx); err != nil {
		panic(err)
	}

	fmt.Println("подключение прошло успешно!")
	return conn
}
