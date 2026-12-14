package productionprofiling_test

import (
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"testing"
	"time"

	googleprofile "github.com/google/pprof/profile"

	"nerzal.github.io/interview/profiling/010-production-profiling/problem"
)

var generate = flag.Bool("generate", false, "write exposure.json, admin-profile.json and overhead.json (used by go generate)")

func get(t *testing.T, handler http.Handler, path, authorization string) (int, []byte) {
	t.Helper()
	server := httptest.NewServer(handler)
	defer server.Close()
	request, err := http.NewRequest(http.MethodGet, server.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, body
}

// exposure records what each way of serving pprof answers to an unauthenticated request.
func exposure(t *testing.T) map[string]int {
	t.Helper()
	statuses := map[string]int{}
	statuses["mistaken DefaultServeMux, no token"], _ = get(t, problem.NewMistakenHandler(), "/debug/pprof/", "")
	statuses["public mux"], _ = get(t, problem.NewPublicHandler(), "/debug/pprof/", "")
	statuses["admin mux, no token"], _ = get(t, problem.NewAdminHandler("secret"), "/debug/pprof/", "")
	statuses["admin mux, wrong token"], _ = get(t, problem.NewAdminHandler("secret"), "/debug/pprof/", "Bearer guess")
	statuses["admin mux, right token"], _ = get(t, problem.NewAdminHandler("secret"), "/debug/pprof/", "Bearer secret")
	return statuses
}

func TestExposure(t *testing.T) {
	statuses := exposure(t)
	want := map[string]int{
		"mistaken DefaultServeMux, no token": http.StatusOK,
		"public mux":                         http.StatusNotFound,
		"admin mux, no token":                http.StatusUnauthorized,
		"admin mux, wrong token":             http.StatusUnauthorized,
		"admin mux, right token":             http.StatusOK,
	}
	for name, status := range want {
		if statuses[name] != status {
			t.Errorf("%s: got %d, want %d", name, statuses[name], status)
		}
	}
}

func TestSecondsParameterControlsProfileLength(t *testing.T) {
	_, body := get(t, problem.NewAdminHandler("secret"), "/debug/pprof/profile?seconds=1", "Bearer secret")
	parsed, err := googleprofile.ParseData(body)
	if err != nil {
		t.Fatal(err)
	}
	if seconds := time.Duration(parsed.DurationNanos).Seconds(); seconds < 0.9 || seconds > 1.5 {
		t.Fatalf("seconds=1 should give about one second, got %.2f", seconds)
	}
}

func TestGenerate(t *testing.T) {
	if !*generate {
		t.Skip("run with -generate (go generate does)")
	}
	writeJSON(t, "exposure.json", exposure(t))

	_, body := get(t, problem.NewAdminHandler("secret"), "/debug/pprof/profile?seconds=2", "Bearer secret")
	parsed, err := googleprofile.ParseData(body)
	if err != nil {
		t.Fatal(err)
	}
	writeJSON(t, "admin-profile.json", map[string]any{
		"requestedSeconds":   2,
		"durationSeconds":    time.Duration(parsed.DurationNanos).Seconds(),
		"periodNanoseconds":  parsed.Period,
		"sampleTypes":        sampleTypes(parsed),
		"samplingHertz":      1e9 / float64(parsed.Period),
		"memProfileRateByte": runtime.MemProfileRate,
	})

	writeJSON(t, "overhead.json", measureOverhead(t, 10))
}

func sampleTypes(parsed *googleprofile.Profile) []string {
	var names []string
	for _, sampleType := range parsed.SampleType {
		names = append(names, sampleType.Type+"/"+sampleType.Unit)
	}
	return names
}

// measureOverhead alternates runs without and with an active CPU profile, so drift hits both the same way.
func measureOverhead(t *testing.T, rounds int) map[string][]int64 {
	t.Helper()
	problem.Work() // warm up
	result := map[string][]int64{}
	for range rounds {
		result["profileOffMilliseconds"] = append(result["profileOffMilliseconds"], timeWork().Milliseconds())
		discard, err := os.CreateTemp(t.TempDir(), "cpu")
		if err != nil {
			t.Fatal(err)
		}
		if err := pprof.StartCPUProfile(discard); err != nil {
			t.Fatal(err)
		}
		result["profileOnMilliseconds"] = append(result["profileOnMilliseconds"], timeWork().Milliseconds())
		pprof.StopCPUProfile()
		discard.Close()
	}
	slices.Sort(result["profileOffMilliseconds"])
	slices.Sort(result["profileOnMilliseconds"])
	return result
}

func timeWork() time.Duration {
	start := time.Now()
	problem.Work()
	return time.Since(start)
}

func writeJSON(t *testing.T, name string, value any) {
	t.Helper()
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
