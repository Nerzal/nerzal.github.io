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

// fieldsByColumn maps each db tag to its field index. A tag on an unexported field is an error, not a silent skip.
func fieldsByColumn(structType reflect.Type) (map[string]int, error) {
	fields := map[string]int{}
	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)
		tag := field.Tag.Get("db")
		switch {
		case tag == "":
		case !field.IsExported():
			return nil, fmt.Errorf("scan: field %s.%s has a db tag but is unexported", structType, field.Name)
		default:
			fields[tag] = i
		}
	}
	return fields, nil
}

func (r *Rows) scanInto(destination any) error {
	structValue, err := structOf(destination)
	if err != nil {
		return err
	}
	fields, err := fieldsByColumn(structValue.Type())
	if err != nil {
		return err
	}
	for i, column := range r.columns {
		index, found := fields[column]
		if !found {
			return fmt.Errorf("scan: no field of %s has the tag db:%q", structValue.Type(), column)
		}
		if err := assign(structValue.Field(index), r.row[i]); err != nil {
			return fmt.Errorf("scan: column %q: %w", column, err)
		}
	}
	return nil
}

// ScanStruct returns a T filled by db tag. A method with its own type parameter needs go 1.27 or newer
// in the go.mod of every module that compiles it.
func (r *Rows) ScanStruct[T any]() (T, error) {
	var result T
	err := r.scanInto(&result)
	return result, err
}
