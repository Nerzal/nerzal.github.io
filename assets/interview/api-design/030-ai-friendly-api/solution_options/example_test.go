package db_test

import (
	"context"
	"fmt"
	"time"

	db "nerzal.github.io/interview/api-design/030-ai-friendly-api/solution_options"
)

func ExampleClient_Query() {
	client := db.New()
	result, err := client.Query(context.Background(), "SELECT 1", db.WithTimeout(5*time.Second), db.WithRetries(2))
	fmt.Println(result.Rows, err)
	// Output: 1 <nil>
}
