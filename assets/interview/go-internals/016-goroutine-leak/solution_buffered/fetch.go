package leak

// FirstResponse returns the answer of whichever fetch finishes first.
func FirstResponse(urls []string, fetch func(string) string) string {
	results := make(chan string, len(urls))
	for _, url := range urls {
		go func() {
			results <- fetch(url)
		}()
	}
	return <-results
}
