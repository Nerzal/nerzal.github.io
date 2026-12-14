package problem

const maxSessions = 500

// boundedSessions evicts in insertion order once maxSessions is reached.
type boundedSessions struct {
	byID  map[string]*Session
	order []string
}

var bounded = boundedSessions{byID: map[string]*Session{}}

// HandleRequestBounded is HandleRequest with a size limit on the session cache.
func HandleRequestBounded(userID string) int {
	response := renderResponse(userID)
	bounded = bounded.with(userID, newSession(userID))
	return len(response)
}

func (cache boundedSessions) with(userID string, session *Session) boundedSessions {
	if _, known := cache.byID[userID]; !known {
		cache.order = append(cache.order, userID)
	}
	cache.byID[userID] = session
	if len(cache.order) > maxSessions {
		delete(cache.byID, cache.order[0])
		cache.order = cache.order[1:]
	}
	return cache
}

// CachedSessionsBounded reports how many sessions the bounded cache holds.
func CachedSessionsBounded() int { return len(bounded.byID) }

// ResetBounded empties the bounded cache so tests do not influence each other.
func ResetBounded() { bounded = boundedSessions{byID: map[string]*Session{}} }
