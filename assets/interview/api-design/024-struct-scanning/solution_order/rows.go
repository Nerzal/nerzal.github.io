// Package scan reads result rows.
package scan

import (
	"fmt"
	"reflect"
)

// Rows holds the current row of a result set.
type Rows struct {
	columns []string
	row     []any
}

func NewRows(columns []string, row []any) *Rows { return &Rows{columns: columns, row: row} }

// Scan copies the columns, in order, into the destinations.
func (r *Rows) Scan(dest ...any) error {
	if len(dest) != len(r.row) {
		return fmt.Errorf("scan: %d destinations for %d columns", len(dest), len(r.row))
	}
	for i, value := range r.row {
		switch target := dest[i].(type) {
		case *int64:
			number, ok := value.(int64)
			if !ok {
				return fmt.Errorf("scan: column %d is %T, not int64", i, value)
			}
			*target = number
		case *string:
			text, ok := value.(string)
			if !ok {
				return fmt.Errorf("scan: column %d is %T, not string", i, value)
			}
			*target = text
		default:
			return fmt.Errorf("scan: unsupported destination %T", target)
		}
	}
	return nil
}

func assign(field reflect.Value, value any) error {
	if value == nil {
		field.SetZero()
		return nil
	}
	source := reflect.ValueOf(value)
	if !source.Type().AssignableTo(field.Type()) {
		return fmt.Errorf("cannot store %s in a %s field", source.Type(), field.Type())
	}
	field.Set(source)
	return nil
}

func structOf(destination any) (reflect.Value, error) {
	target := reflect.ValueOf(destination)
	if target.Kind() != reflect.Pointer || target.IsNil() || target.Elem().Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("scan: destination must be a non-nil pointer to a struct, got %T", destination)
	}
	return target.Elem(), nil
}

// ScanStruct fills the exported fields of *destination in field order.
func (r *Rows) ScanStruct(destination any) error {
	structValue, err := structOf(destination)
	if err != nil {
		return err
	}
	if len(r.row) > structValue.NumField() {
		return fmt.Errorf("scan: %d columns for %d fields", len(r.row), structValue.NumField())
	}
	for i, value := range r.row {
		if err := assign(structValue.Field(i), value); err != nil {
			return fmt.Errorf("scan: column %d: %w", i, err)
		}
	}
	return nil
}
