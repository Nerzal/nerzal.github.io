// Package problem is a request handler with two independent sources of slow requests: a rare expensive code path and a maintenance task that holds the shared lock.
package problem

import (
	"crypto/sha256"
	"sync"
	"time"
)

const lightRounds = 8 // about 20 microseconds of hashing

// Config selects which sources of slowness are present. Zero values switch them off.
type Config struct {
	HeavyEvery int           // every n-th request takes the expensive path
	LockHold   time.Duration // how long maintenance holds the lock each round
	LockGap    time.Duration // pause between maintenance rounds
}

type Service struct {
	config Config
	now    func() int64
	mutex  sync.Mutex
	state  int
}

// NewService takes the clock as an argument so callers can pass a fine-grained one (time.Now is coarse on some systems).
func NewService(config Config, now func() int64) *Service {
	return &Service{config: config, now: now}
}

// Result says which slow sources a single request met.
type Result struct {
	Heavy        bool
	LockWaitNano int64
}

func (service *Service) Handle(id int) Result {
	heavy := service.config.HeavyEvery > 0 && id%service.config.HeavyEvery == 0
	rounds := lightRounds
	if heavy {
		rounds = lightRounds * 12
	}
	var sum byte
	var payload [4096]byte
	for round := range rounds {
		payload[0] = byte(id + round)
		digest := sha256.Sum256(payload[:])
		sum ^= digest[0]
	}
	waitStart := service.now()
	service.mutex.Lock()
	service.state += int(sum & 1)
	service.mutex.Unlock()
	return Result{Heavy: heavy, LockWaitNano: service.now() - waitStart}
}

// Maintain holds the lock for LockHold, releases it, and sleeps LockGap, until stop is closed.
func (service *Service) Maintain(stop <-chan struct{}) {
	if service.config.LockHold == 0 {
		return
	}
	for {
		select {
		case <-stop:
			return
		default:
		}
		service.mutex.Lock()
		deadline := service.now() + int64(service.config.LockHold)
		for service.now() < deadline {
		}
		service.mutex.Unlock()
		time.Sleep(service.config.LockGap)
	}
}
