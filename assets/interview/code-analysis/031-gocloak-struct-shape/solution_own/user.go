// Package solution_own keeps User unchanged for updates and adds an 8-field Summary for callers that only read a few fields.
package solution_own

import "encoding/json"

type Credential struct {
	ID        *string `json:"id,omitempty"`
	Type      *string `json:"type,omitempty"`
	CreatedAt *int64  `json:"createdDate,omitempty"`
}

type User struct {
	ID                         *string             `json:"id,omitempty"`
	CreatedTimestamp           *int64              `json:"createdTimestamp,omitempty"`
	Username                   *string             `json:"username,omitempty"`
	Enabled                    *bool               `json:"enabled,omitempty"`
	Totp                       *bool               `json:"totp,omitempty"`
	EmailVerified              *bool               `json:"emailVerified,omitempty"`
	FirstName                  *string             `json:"firstName,omitempty"`
	LastName                   *string             `json:"lastName,omitempty"`
	Email                      *string             `json:"email,omitempty"`
	FederationLink             *string             `json:"federationLink,omitempty"`
	Attributes                 map[string][]string `json:"attributes,omitzero"`
	DisableableCredentialTypes []any               `json:"disableableCredentialTypes,omitzero"`
	RequiredActions            []string            `json:"requiredActions,omitzero"`
	Access                     map[string]bool     `json:"access,omitzero"`
	ClientRoles                map[string][]string `json:"clientRoles,omitzero"`
	RealmRoles                 []string            `json:"realmRoles,omitzero"`
	Groups                     []string            `json:"groups,omitzero"`
	ServiceAccountClientID     *string             `json:"serviceAccountClientId,omitempty"`
	Credentials                []Credential        `json:"credentials,omitzero"`
}

// DisableBody is the PUT body that switches a user off and leaves every other field as it is.
func DisableBody() ([]byte, error) {
	enabled := false
	return json.Marshal(User{Enabled: &enabled})
}

// Summary holds what a list screen shows. The decoder skips every other field of the response.
type Summary struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Enabled       bool   `json:"enabled"`
	EmailVerified bool   `json:"emailVerified"`
	FirstName     string `json:"firstName"`
	LastName      string `json:"lastName"`
	Email         string `json:"email"`
	Created       int64  `json:"createdTimestamp"`
}

func DecodeSummaries(body []byte) ([]Summary, error) {
	var users []Summary
	err := json.Unmarshal(body, &users)
	return users, err
}
