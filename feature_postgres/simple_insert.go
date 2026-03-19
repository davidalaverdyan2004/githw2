package feature_postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func InsetrtTable(ctx context.Context, conn *pgx.Conn, book BookModel) error {
	sqlQuary := `
		INSERT INTO books (title, author, comment, date_create, completed, created_at)
		VALUES ($1, $2, $3, $4, $5, $6);
	`
	_, err := conn.Exec(ctx,
		sqlQuary,
		book.Title,
		book.Author,
		book.Comment,
		book.DateCreate,
		book.Completed,
		book.CreatedAt,
	)

	return err
}
