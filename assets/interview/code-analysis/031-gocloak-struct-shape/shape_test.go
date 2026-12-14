package structshape_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"nerzal.github.io/interview/code-analysis/031-gocloak-struct-shape/problem"
	"nerzal.github.io/interview/code-analysis/031-gocloak-struct-shape/solution_own"
	"nerzal.github.io/interview/code-analysis/031-gocloak-struct-shape/solution_stream"
	"nerzal.github.io/interview/code-analysis/031-gocloak-struct-shape/solution_values"
)

// usersPayload builds a response like the Keycloak admin API returns for GET /users, modelled on gocloak's benchmark payload.
func usersPayload(count int) []byte {
	var body strings.Builder
	body.WriteString("[")
	for index := range count {
		if index > 0 {
			body.WriteString(",")
		}
		fmt.Fprintf(&body, `{"id":"0f1e2d3c-4b5a-6978-8796-%012d","createdTimestamp":%d,"username":"user-%05d","enabled":true,"totp":false,"emailVerified":%t,"firstName":"Max","lastName":"Mustermann-%d","email":"user-%05d@example.com","attributes":{"department":["engineering"],"locale":["de"],"phone":["+49 30 1234567"]},"disableableCredentialTypes":[],"requiredActions":[],"access":{"manageGroupMembership":true,"view":true,"mapRoles":true,"impersonate":false,"manage":true}}`,
			index, 1763700000000+index, index, index%2 == 0, index, index)
	}
	body.WriteString("]")
	return []byte(body.String())
}

type shape struct {
	name   string
	decode func([]byte) (int, error)
}

func shapes() []shape {
	return []shape{
		{"problem", func(body []byte) (int, error) { users, err := problem.DecodeUsers(body); return len(users), err }},
		{"solution_values", func(body []byte) (int, error) {
			users, err := solution_values.DecodeUsers(body)
			return len(users), err
		}},
		{"solution_own", func(body []byte) (int, error) {
			users, err := solution_own.DecodeSummaries(body)
			return len(users), err
		}},
		{"solution_stream", func(body []byte) (int, error) {
			users, err := solution_stream.DecodeUsers(body)
			return len(users), err
		}},
	}
}

// cost returns heap bytes and allocations of one decode; both are deterministic, unlike time.
func cost(decode func([]byte) (int, error), body []byte) (bytes, allocations float64) {
	const runs = 5
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for range runs {
		_, _ = decode(body)
	}
	runtime.ReadMemStats(&after)
	return float64(after.TotalAlloc-before.TotalAlloc) / runs, float64(after.Mallocs-before.Mallocs) / runs
}

func TestAllShapesDecodeTheSameUsers(t *testing.T) {
	body := usersPayload(1000)
	for _, current := range shapes() {
		if count, err := current.decode(body); err != nil || count != 1000 {
			t.Errorf("%s: got %d users, err %v", current.name, count, err)
		}
	}
	pointers, _ := problem.DecodeUsers(body)
	values, _ := solution_values.DecodeUsers(body)
	summaries, _ := solution_own.DecodeSummaries(body)
	streamed, _ := solution_stream.DecodeUsers(body)
	for _, index := range []int{0, 999} {
		want := fmt.Sprintf("%s %s %t", *pointers[index].Username, *pointers[index].Email, *pointers[index].EmailVerified)
		for name, got := range map[string]string{
			"values": fmt.Sprintf("%s %s %t", values[index].Username, values[index].Email, values[index].EmailVerified),
			"own":    fmt.Sprintf("%s %s %t", summaries[index].Username, summaries[index].Email, summaries[index].EmailVerified),
			"stream": fmt.Sprintf("%s %s %t", *streamed[index].Username, *streamed[index].Email, *streamed[index].EmailVerified),
		} {
			if got != want {
				t.Errorf("user %d, %s: %q, want %q", index, name, got, want)
			}
		}
	}
}

// Keycloak treats a field that is missing from a PUT body as "keep". Only a pointer can say "enabled is false".
func TestOnlyPointersCanDisableAUser(t *testing.T) {
	pointerBody, _ := problem.DisableBody()
	valueBody, _ := solution_values.DisableBody()
	ownBody, _ := solution_own.DisableBody()
	if string(pointerBody) != `{"enabled":false}` {
		t.Fatalf("pointer body %s", pointerBody)
	}
	if string(valueBody) != `{}` {
		t.Fatalf("value body %s: false is dropped by omitempty, so the update changes nothing", valueBody)
	}
	if string(ownBody) != string(pointerBody) {
		t.Fatalf("solution_own keeps the pointer type for updates, got %s", ownBody)
	}
}

func TestCostOfEachShape(t *testing.T) {
	body := usersPayload(1000)
	baseBytes, baseAllocations := cost(shapes()[0].decode, body)
	ratios := map[string][2]float64{}
	for _, current := range shapes()[1:] {
		bytes, allocations := cost(current.decode, body)
		ratios[current.name] = [2]float64{bytes / baseBytes, allocations / baseAllocations}
		t.Logf("%s: %.2fx bytes, %.2fx allocations of problem (%.0f B, %.0f allocations)", current.name, bytes/baseBytes, allocations/baseAllocations, baseBytes, baseAllocations)
	}
	if values := ratios["solution_values"]; values[0] <= 1.1 || values[1] >= 0.8 {
		t.Errorf("values: want clearly more bytes and clearly fewer allocations, got %v", values)
	}
	if own := ratios["solution_own"]; own[0] >= 0.5 || own[1] >= 0.5 {
		t.Errorf("own struct: want less than half the bytes and allocations, got %v", own)
	}
	if stream := ratios["solution_stream"]; stream[0] <= 1.2 {
		t.Errorf("stream: want clearly more bytes than Unmarshal, got %v", stream)
	}
}

// valid in exercise.json means: it is cheaper and the update path still works.
func TestValidFlagsMatchMeasurements(t *testing.T) {
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	var content struct {
		Steps []struct {
			Choices []struct {
				Valid bool   `json:"valid"`
				File  string `json:"file"`
			} `json:"choices"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(raw, &content); err != nil {
		t.Fatal(err)
	}
	body := usersPayload(1000)
	baseBytes, baseAllocations := cost(shapes()[0].decode, body)
	measured := map[string]bool{}
	for _, current := range shapes() {
		bytes, allocations := cost(current.decode, body)
		cheaper := bytes < baseBytes && allocations < baseAllocations
		measured[current.name] = cheaper && current.name != "solution_values"
	}
	for _, step := range content.Steps {
		for _, item := range step.Choices {
			directory := filepath.Dir(item.File)
			if want, ok := measured[directory]; ok && want != item.Valid {
				t.Errorf("%s: valid=%v but measured cheaper-and-update-safe=%v", directory, item.Valid, want)
			}
		}
	}
}

func BenchmarkShape(b *testing.B) {
	body := usersPayload(1000)
	for _, current := range shapes() {
		b.Run(current.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := current.decode(body); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
