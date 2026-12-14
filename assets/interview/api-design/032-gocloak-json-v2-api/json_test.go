package jsonv2api_test

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"testing"

	direct "nerzal.github.io/interview/api-design/032-gocloak-json-v2-api/solution_direct"
	hook "nerzal.github.io/interview/api-design/032-gocloak-json-v2-api/solution_hook"
	v1options "nerzal.github.io/interview/api-design/032-gocloak-json-v2-api/solution_v1options"
)

// A caller who wants the v2 API for request bodies must be able to say so without a fork.
const hookConsumer = `package consumer
import c "example.com/keycloak"
func Use(client *c.Client) { client.SetJSONMarshaler(func(value any) ([]byte, error) { return nil, nil }) }`

// updateBodies is the body each solution sends for the same update that only changes the e-mail address.
func updateBodies(t *testing.T) map[string]string {
	t.Helper()
	bodies := map[string]string{}
	build := func(name string, body []byte, err error) {
		if err != nil {
			t.Fatal(err)
		}
		bodies[name] = string(body)
	}
	body, err := hook.New().UpdateBody(hook.UserUpdate{Email: "new@example.com"})
	build("solution_hook", body, err)
	body, err = direct.New().UpdateBody(direct.UserUpdate{Email: "new@example.com"})
	build("solution_direct", body, err)
	body, err = v1options.New().UpdateBody(v1options.UserUpdate{Email: "new@example.com"})
	build("solution_v1options", body, err)
	return bodies
}

// With the v1 API the unset fields are null and the false flag is omitted. With the v2 API the same
// struct sends an explicit empty list and an explicit empty map, and enabled=false. Keycloak
// reads these as values, so the PUT can empty roles and disable the user.
func TestV2APIChangesTheRequestBody(t *testing.T) {
	bodies := updateBodies(t)
	want := `{"email":"new@example.com","realmRoles":null,"attributes":null}`
	if bodies["solution_hook"] != want || bodies["solution_v1options"] != want {
		t.Fatalf("v1 behaviour expected %s, got %v", want, bodies)
	}
	if bodies["solution_direct"] != `{"email":"new@example.com","enabled":false,"realmRoles":[],"attributes":{}}` {
		t.Fatalf("v2 body %s", bodies["solution_direct"])
	}
}

// Decoding with the exact field names Keycloak sends is the same on both APIs, but only v1 matches names case-insensitively.
func TestNameMatchingIsCaseSensitiveInV2(t *testing.T) {
	var fromV1, fromV2 hook.UserUpdate
	payload := []byte(`{"EMAIL":"x@example.com"}`)
	if err := json.Unmarshal(payload, &fromV1); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal(payload, &fromV2); err != nil {
		t.Fatal(err)
	}
	if fromV1.Email != "x@example.com" || fromV2.Email != "" {
		t.Fatalf("v1 %q, v2 %q", fromV1.Email, fromV2.Email)
	}
}

func TestHookLetsCallersChooseTheV2API(t *testing.T) {
	client := hook.New()
	client.SetJSONMarshaler(func(value any) ([]byte, error) { return jsonv2.Marshal(value) })
	body, err := client.UpdateBody(hook.UserUpdate{Email: "a@example.com"})
	if err != nil || string(body) != `{"email":"a@example.com","enabled":false,"realmRoles":[],"attributes":{}}` {
		t.Fatalf("%s %v", body, err)
	}
}

// Valid means: the default body is byte-identical to the v1 body, and callers have the escape hatch.
func TestValidFlagsMatchBehaviour(t *testing.T) {
	bodies := updateBodies(t)
	want := bodies["solution_hook"]
	for directory, valid := range validFlags(t) {
		got := bodies[directory] == want && compiles(t, directory, "example.com/keycloak", hookConsumer)
		if got != valid {
			t.Errorf("%s: valid=%v but identical body and hook=%v", directory, valid, got)
		}
	}
}
