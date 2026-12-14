// Package solution_values has the scalar fields of problem.User as values.
package solution_values

import "encoding/json"

type Credential struct {
	ID        string `json:"id,omitempty"`
	Type      string `json:"type,omitempty"`
	CreatedAt int64  `json:"createdDate,omitempty"`
}

type User struct {
	ID                         string              `json:"id,omitempty"`
	CreatedTimestamp           int64               `json:"createdTimestamp,omitempty"`
	Username                   string              `json:"username,omitempty"`
	Enabled                    bool                `json:"enabled,omitempty"`
	Totp                       bool                `json:"totp,omitempty"`
	EmailVerified              bool                `json:"emailVerified,omitempty"`
	FirstName                  string              `json:"firstName,omitempty"`
	LastName                   string              `json:"lastName,omitempty"`
	Email                      string              `json:"email,omitempty"`
	FederationLink             string              `json:"federationLink,omitempty"`
	Attributes                 map[string][]string `json:"attributes,omitzero"`
	DisableableCredentialTypes []any               `json:"disableableCredentialTypes,omitzero"`
	RequiredActions            []string            `json:"requiredActions,omitzero"`
	Access                     map[string]bool     `json:"access,omitzero"`
	ClientRoles                map[string][]string `json:"clientRoles,omitzero"`
	RealmRoles                 []string            `json:"realmRoles,omitzero"`
	Groups                     []string            `json:"groups,omitzero"`
	ServiceAccountClientID     string              `json:"serviceAccountClientId,omitempty"`
	Credentials                []Credential        `json:"credentials,omitzero"`
}

func DecodeUsers(body []byte) ([]User, error) {
	var users []User
	err := json.Unmarshal(body, &users)
	return users, err
}

// DisableBody is the PUT body that tries to switch a user off.
func DisableBody() ([]byte, error) {
	return json.Marshal(User{Enabled: false})
}
