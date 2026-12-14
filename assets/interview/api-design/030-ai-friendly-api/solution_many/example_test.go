package db_test

import (
	"context"
	"fmt"
	"time"

	db "nerzal.github.io/interview/api-design/030-ai-friendly-api/solution_many"
)

func ExampleClient_QueryWithTimeout() {
	result, err := db.New().QueryWithTimeout(context.Background(), "SELECT 1", 5*time.Second)
	fmt.Println(result.Rows, err)
	// Output: 1 <nil>
}
