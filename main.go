package main

import (
	"context"
	"fmt"
	simple_connection "githw2/feature_postgres"
)

func main() {
	fmt.Println("hi venomus!!")

	ctx := context.Background()

	simple_connection.CheckConnection(ctx)
}
