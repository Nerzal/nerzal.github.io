// Package problem is a request pipeline in two builds: before a deploy, and after a deploy that added one validation step.
package problem

import "crypto/sha256"

// Cost of each stage in rounds of SHA-256 over 4 KiB, roughly 2.5 microseconds each.
const (
	parseRounds    = 5
	handleRounds   = 20
	encodeRounds   = 10
	validateRounds = 5
)

func spin(rounds, seed int) byte {
	var payload [4096]byte
	var sum byte
	for round := range rounds {
		payload[0] = byte(seed + round)
		digest := sha256.Sum256(payload[:])
		sum ^= digest[0]
	}
	return sum
}

func Parse(seed int) byte  { return spin(parseRounds, seed) }
func Handle(seed int) byte { return spin(handleRounds, seed) }
func Encode(seed int) byte { return spin(encodeRounds, seed) }

// Validate was added by the deploy.
func Validate(seed int) byte { return spin(validateRounds, seed) }

// Serve handles count requests. withValidation stands for the build: false is the old pipeline, true is the one after the deploy.
// Both builds share this function so that a profile diff compares like with like, as it would for one binary at two versions.
func Serve(count int, withValidation bool) byte {
	var sum byte
	for request := range count {
		sum ^= Parse(request)
		if withValidation {
			sum ^= Validate(request)
		}
		sum ^= Handle(request) ^ Encode(request)
	}
	return sum
}
