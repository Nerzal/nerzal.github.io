package problem

import (
	"bytes"
	"sync"
)

// Session is what the service remembers about a user between requests.
type Session struct {
	ID          string
	History     []byte
	Preferences []byte
}

// sessions is shared by all requests.
var sessions = map[string]*Session{}

var (
	templatesOnce sync.Once
	templates     []byte
)

// HandleRequest renders a response and updates the user's session.
func HandleRequest(userID string) int {
	response := renderResponse(userID)
	sessions[userID] = newSession(userID)
	return len(response)
}

func renderResponse(userID string) []byte {
	templatesOnce.Do(func() { templates = loadTemplates() })
	return bytes.Repeat([]byte(userID), 8<<10)
}

func loadTemplates() []byte {
	return make([]byte, 512<<10)
}

func newSession(userID string) *Session {
	return &Session{ID: userID, History: loadHistory(userID), Preferences: loadPreferences(userID)}
}

func loadHistory(userID string) []byte {
	return make([]byte, 3<<10)
}

func loadPreferences(userID string) []byte {
	return make([]byte, 1<<10)
}

// CachedSessions reports how many sessions the unbounded cache holds.
func CachedSessions() int { return len(sessions) }

// Reset empties the cache so tests do not influence each other.
func Reset() { sessions = map[string]*Session{} }
