package problem

import "encoding/json"

// Encode serialises query result rows as a JSON array.
func Encode(rows []map[string]any) ([]byte, error) {
	return json.Marshal(rows)
}
