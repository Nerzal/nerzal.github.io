package db_test

import (
	"context"
	"fmt"
	"time"

	db "nerzal.github.io/interview/api-design/030-ai-friendly-api/solution_request"
)

func ExampleClient_Query() {
	client := db.New()
	result, err := client.Query(context.Background(), db.Request{SQL: "SELECT 1", Timeout: 5 * time.Second, Retries: 2})
	fmt.Println(result.Rows, err)
	// Output: 1 <nil>
}
