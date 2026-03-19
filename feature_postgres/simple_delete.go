package feature_postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func DeleteRows(ctx context.Context, conn pgx.Conn, booksId []int) error {
	sqlQuare := `
		DELETE FROM books
		WHERE id = ANY($1)
	`
	_, err := conn.Exec(ctx, sqlQuare, booksId)
	return err
}
