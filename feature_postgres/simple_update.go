package feature_postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func UpdateRows(ctx context.Context, conn *pgx.Conn, book BookModel) error {

	sqlQuare := `
		UPDATE books
		SET title=$1, author=$2, comment=$3,  date_create=$4, completed=$5, created_at=$6, completed_at=$7
		WHERE id = $8
	`

	_, err := conn.Exec(
		ctx,
		sqlQuare,
		book.Title,
		book.Author,
		book.Comment,
		book.DateCreate,
		book.Completed,
		book.CreatedAt,
		book.CompletedAt,
		book.ID)

	return err

}
