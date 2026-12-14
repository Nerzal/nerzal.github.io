package solution_struct

import "encoding/json"

// Row has the fields in alphabetical order, the order json.Marshal uses for map keys.
type Row struct {
	Active bool    `json:"active"`
	Amount float64 `json:"amount"`
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Region string  `json:"region"`
}

func Encode(rows []Row) ([]byte, error) {
	return json.Marshal(rows)
}
