// Package problem models gocloak.User from github.com/Nerzal/gocloak (Apache-2.0): scalar fields are pointers so
// Keycloak's PUT can tell "not sent" from false, 0 and "". Maps and slices are values with omitzero.
package problem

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

func DecodeUsers(body []byte) ([]*User, error) {
	var users []*User
	err := json.Unmarshal(body, &users)
	return users, err
}

// DisableBody is the PUT body that switches a user off and leaves every other field as it is.
func DisableBody() ([]byte, error) {
	enabled := false
	return json.Marshal(User{Enabled: &enabled})
}
