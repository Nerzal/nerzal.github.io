// Every number in exercise.json is computed here. If you change one, change both.
package keyvaluestore_test

import (
	"math"
	"os"
	"strings"
	"testing"
)

const (
	replicas      = 5
	writeQuorum   = 3
	dataTB        = 50
	copies        = 3
	nodeTB        = 2
	nodesBefore   = 75
	smallReplicas = 3
	smallWrite    = 2
	smallRead     = 2
)

func smallestReadQuorum(replicaCount, write int) int {
	for read := 1; read <= replicaCount; read++ {
		if read+write > replicaCount {
			return read
		}
	}
	return replicaCount
}

func TestStoreNumbers(t *testing.T) {
	nodesAfter := nodesBefore + 1
	checks := []struct {
		name      string
		got, want int
	}{
		{"smallest R for N=5, W=3", smallestReadQuorum(replicas, writeQuorum), 3},
		{"nodes", dataTB * copies / nodeTB, nodesBefore},
		{"consistent hashing moved percent, tenths", int(math.Round(1000 / float64(nodesAfter))), 13},
		{"modulo hashing moved percent", int(math.Round(100 * float64(nodesBefore) / float64(nodesAfter))), 99},
		{"quorum sum for N=3", smallRead + smallWrite, 4},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
	if smallRead+smallWrite <= smallReplicas || replicas-writeQuorum+1 != 3 {
		t.Error("quorums must overlap")
	}
}

func TestExerciseTextMatchesNumbers(t *testing.T) {
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"R > 5 - 3 = 2", "R + W = 6 > 5", "R + W = 4 > 3", "1.3 percent", "1,3 Prozent", "99 percent", "99 Prozent", "76th", "76.",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
