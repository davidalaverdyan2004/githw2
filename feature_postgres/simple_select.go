package feature_postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func SelectRows(ctx context.Context, conn *pgx.Conn) ([]BookModel, error) {
	sqlQuare := `
	SELECT id, title, author, comment, date_create, completed, created_at, completed_at
	FROM books
	ORDER BY id ASC
	`

	rows, err := conn.Query(ctx, sqlQuare)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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
			return nil, err
		}

		books = append(books, book)

		//printBooks(book)
	}
	return books, nil
}

func printBooks(book BookModel) {
	fmt.Println("----------------------------------------")
	fmt.Println("id:", book.ID)
	fmt.Println("Title:", book.Title)
	fmt.Println("author:", book.Author)
	fmt.Println("Comment:", book.Comment)
	fmt.Println("Date Create:", book.DateCreate)
	fmt.Println("Completed:", book.Completed)
	fmt.Println("Created at:", book.CreatedAt)
	fmt.Println("Completed at:", book.CompletedAt)
}
