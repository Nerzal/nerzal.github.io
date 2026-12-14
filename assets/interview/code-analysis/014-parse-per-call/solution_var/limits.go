package solution_var

import "encoding/json"

const defaultLimits = `{"max_rows":100000,"max_columns":512,"max_query_seconds":300,"max_insert_batch":50000,"max_connections":64}`

var limits = mustParseLimits()

func mustParseLimits() map[string]int {
	var parsed map[string]int
	if err := json.Unmarshal([]byte(defaultLimits), &parsed); err != nil {
		panic(err)
	}
	return parsed
}

func Limit(name string) (int, error) {
	return limits[name], nil
}
