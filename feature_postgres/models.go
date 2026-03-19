package feature_postgres

import "time"

type BookModel struct {
	ID          int
	Title       string
	Author      string
	Comment     string
	DateCreate  int
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}
