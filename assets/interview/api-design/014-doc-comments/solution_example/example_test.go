package db_test

import (
	"errors"
	"fmt"

	db "nerzal.github.io/interview/api-design/014-doc-comments/solution_example"
)

func ExampleOpen() {
	conn, err := db.Open("localhost:5432")
	if err != nil {
		fmt.Println("open failed:", err)
		return
	}
	fmt.Println(conn.Addr())
	// Output: localhost:5432
}

func ExampleOpen_emptyAddress() {
	_, err := db.Open("")
	fmt.Println(errors.Is(err, db.ErrNoAddr))
	// Output: true
}
