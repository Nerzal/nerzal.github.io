package jsonreflection_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"nerzal.github.io/interview/code-analysis/023-json-reflection/problem"
	"nerzal.github.io/interview/code-analysis/023-json-reflection/solution_append"
	"nerzal.github.io/interview/code-analysis/023-json-reflection/solution_quote"
	"nerzal.github.io/interview/code-analysis/023-json-reflection/solution_struct"
)

type source struct {
	active bool
	amount float64
	id     int64
	name   string
	region string
}

func sources(count int) []source {
	regions := []string{"eu-central", "us-east", "ap-south"}
	result := make([]source, count)
	for index := range result {
		result[index] = source{index%2 == 0, float64(index)*1.25 + 0.5, int64(index), fmt.Sprintf("customer %d", index), regions[index%3]}
	}
	return result
}

func maps(input []source) []map[string]any {
	result := make([]map[string]any, len(input))
	for index, row := range input {
		result[index] = map[string]any{"active": row.active, "amount": row.amount, "id": row.id, "name": row.name, "region": row.region}
	}
	return result
}

func structs(input []source) []solution_struct.Row {
	result := make([]solution_struct.Row, len(input))
	for index, row := range input {
		result[index] = solution_struct.Row{Active: row.active, Amount: row.amount, ID: row.id, Name: row.name, Region: row.region}
	}
	return result
}

func appendRows(input []source) []solution_append.Row {
	result := make([]solution_append.Row, len(input))
	for index, row := range input {
		result[index] = solution_append.Row{Active: row.active, Amount: row.amount, ID: row.id, Name: row.name, Region: row.region}
	}
	return result
}

func quoteRows(input []source) []solution_quote.Row {
	result := make([]solution_quote.Row, len(input))
	for index, row := range input {
		result[index] = solution_quote.Row{Active: row.active, Amount: row.amount, ID: row.id, Name: row.name, Region: row.region}
	}
	return result
}

func awkward() []source {
	return []source{
		{true, 1.5, 1, `say "hi"` + "\n\ttab \\ <b>&</b>", "café   日本"},
		{false, 0.1, 2, "bell\x01end \b\f", "plain"},
	}
}

func TestEncodersMatchMarshal(t *testing.T) {
	for name, input := range map[string][]source{"plain": sources(50), "awkward": awkward(), "empty": nil} {
		want, err := problem.Encode(maps(input))
		if err != nil {
			t.Fatal(err)
		}
		got, err := solution_struct.Encode(structs(input))
		if err != nil || string(got) != string(want) {
			t.Fatalf("%s struct: %v\n got %s\nwant %s", name, err, got, want)
		}
		if got := solution_append.Encode(appendRows(input)); string(got) != string(want) {
			t.Fatalf("%s append:\n got %s\nwant %s", name, got, want)
		}
	}
}

// strconv.Quote writes \x01 and \U-style escapes that are not JSON.
func TestStrconvQuoteProducesInvalidJSON(t *testing.T) {
	output := solution_quote.Encode(quoteRows(awkward()))
	if json.Valid(output) {
		t.Fatalf("expected invalid JSON, got %s", output)
	}
	if !json.Valid(solution_append.Encode(appendRows(awkward()))) {
		t.Fatal("append encoder must produce valid JSON")
	}
}

func BenchmarkEncode(b *testing.B) {
	input := sources(1000)
	b.Run("problem", func(b *testing.B) {
		rows := maps(input)
		b.ReportAllocs()
		for b.Loop() {
			problem.Encode(rows)
		}
	})
	b.Run("solution_struct", func(b *testing.B) {
		rows := structs(input)
		b.ReportAllocs()
		for b.Loop() {
			solution_struct.Encode(rows)
		}
	})
	b.Run("solution_append", func(b *testing.B) {
		rows := appendRows(input)
		b.ReportAllocs()
		for b.Loop() {
			solution_append.Encode(rows)
		}
	})
	b.Run("solution_quote", func(b *testing.B) {
		rows := quoteRows(input)
		b.ReportAllocs()
		for b.Loop() {
			solution_quote.Encode(rows)
		}
	})
}
