package feature_postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/k0kubun/pp"
)

func ListPages(ctx context.Context, conn *pgx.Conn, n int) error {
	sqlQuare := `
		SELECT id, title, author, comment, date_create, completed, created_at, completed_at 
		FROM books
		ORDER BY id
		LIMIT  $1
		OFFSET  $2
	`

	var p = 0
	var page = 1
	for {
		rows, err := conn.Query(ctx, sqlQuare, n, p)
		if err != nil {
			return err
		}

		books := make([]BookModel, 0)

		for rows.Next() {
			var book BookModel

			err := rows.Scan(
				&book.ID,
				&book.Title,
				&book.Author,
				&book.Comment,
				&book.DateCreate,
				&book.Completed,
				&book.CreatedAt,
				&book.CompletedAt,
			)
			if err != nil {
				rows.Close()
				return err
			}
			books = append(books, book)
		}

		rows.Close()

		if len(books) == 0 {
			return nil
		}

		pp.Println("страницы:", page, books)

		if len(books) < n {
			return nil
		}

		p += n
		page++

	}
}
