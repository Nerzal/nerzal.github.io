package solution_decoder

import (
	"encoding/json"
	"strings"
)

const defaultLimits = `{"max_rows":100000,"max_columns":512,"max_query_seconds":300,"max_insert_batch":50000,"max_connections":64}`

func Limit(name string) (int, error) {
	var limits map[string]int
	if err := json.NewDecoder(strings.NewReader(defaultLimits)).Decode(&limits); err != nil {
		return 0, err
	}
	return limits[name], nil
}
