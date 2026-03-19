package main

import (
	"context"
	"fmt"
	"githw2/feature_postgres"
)

func main() {
	fmt.Println("hi venomous!!")

	ctx := context.Background()

	conn := feature_postgres.CheckConnection(ctx)
	if err := feature_postgres.CreateTable(ctx, conn); err != nil {
		panic(err)
	}

	// book := feature_postgres.BookModel{
	// 	Title:      "Дубровский",
	// 	Author:     "Пушкин",
	// 	DateCreate: 1841,
	// 	Comment:    "повесть о дворянине-разбойнике",
	// 	Completed:  false,
	// 	CreatedAt:  time.Now(),
	// }

	// if err := feature_postgres.InsetrtTable(ctx, conn, book); err != nil {
	// 	panic(err)
	// }

	// books, err := feature_postgres.SelectRows(ctx, conn)
	// if err != nil {
	// 	panic(err)
	// }

	// for _, book := range books {
	// 	if book.ID == 2 {
	// 		book.Title = "standoff2"
	// 		book.Author = "Данил Колбасенко"
	// 		now := time.Now()
	// 		book.DateCreate = 2026
	// 		book.Comment = "хайп"
	// 		book.Completed = true
	// 		book.CompletedAt = &now

	// 		if err := feature_postgres.UpdateRows(ctx, conn, book); err != nil {
	// 			panic(err)
	// 		}

	// 		break
	// 	}

	// }

	if err := feature_postgres.ListPages(ctx, conn, 5); err != nil {
		panic(err)
	}

	//pp.Println(books)
}
