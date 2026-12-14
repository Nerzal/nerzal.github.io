package solution_once

import (
	"encoding/json"
	"sync"
)

const defaultLimits = `{"max_rows":100000,"max_columns":512,"max_query_seconds":300,"max_insert_batch":50000,"max_connections":64}`

type parsedLimits struct {
	values map[string]int
	err    error
}

var loadLimits = sync.OnceValue(func() parsedLimits {
	var values map[string]int
	err := json.Unmarshal([]byte(defaultLimits), &values)
	return parsedLimits{values: values, err: err}
})

func Limit(name string) (int, error) {
	loaded := loadLimits()
	if loaded.err != nil {
		return 0, loaded.err
	}
	return loaded.values[name], nil
}
