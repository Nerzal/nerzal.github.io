package db_test

import (
	"fmt"

	db "nerzal.github.io/interview/api-design/014-doc-comments/solution_nooutput"
)

func ExampleOpen() {
	conn, _ := db.Open("localhost:5432")
	fmt.Println(conn.Addr())
}
