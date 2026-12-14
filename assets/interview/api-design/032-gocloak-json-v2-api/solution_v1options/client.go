// Package keycloak models how gocloak builds the body of a user update.
package keycloak

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
)

// UserUpdate is the request type. Keycloak treats a field that is missing from a PUT body as "keep".
type UserUpdate struct {
	Email      string              `json:"email,omitempty"`
	Enabled    bool                `json:"enabled,omitempty"`
	RealmRoles []string            `json:"realmRoles"`
	Attributes map[string][]string `json:"attributes"`
}

// Client builds request bodies.
type Client struct {
	marshal func(any) ([]byte, error)
}

func New() *Client {
	return &Client{marshal: func(value any) ([]byte, error) { return jsonv2.Marshal(value, json.DefaultOptionsV1()) }}
}

// UpdateBody returns the JSON body of a PUT /users/{id} request.
func (c *Client) UpdateBody(update UserUpdate) ([]byte, error) { return c.marshal(update) }
