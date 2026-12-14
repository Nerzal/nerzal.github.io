// Package scan reads result rows.
package scan

import "fmt"

// Rows holds the current row of a result set.
type Rows struct {
	columns []string
	row     []any
}

func NewRows(columns []string, row []any) *Rows { return &Rows{columns: columns, row: row} }

// Scan copies the columns, in order, into the destinations.
func (r *Rows) Scan(dest ...any) error {
	for i, value := range r.row {
		switch target := dest[i].(type) {
		case *int64:
			*target = value.(int64)
		case *string:
			*target = value.(string)
		default:
			return fmt.Errorf("scan: unsupported destination %T", target)
		}
	}
	return nil
}
