package problem

import (
	"crypto/sha256"
	"sync"
	"time"
)

const (
	producerCount = 8
	jobCount      = 400
)

// Run pushes jobCount jobs from producerCount producers through one channel to consumerCount consumers.
func Run(consumerCount int) {
	jobs := make(chan int)

	var consumers sync.WaitGroup
	for range consumerCount {
		consumers.Add(1)
		go func() {
			defer consumers.Done()
			for job := range jobs {
				process(job)
			}
		}()
	}

	var producers sync.WaitGroup
	for range producerCount {
		producers.Add(1)
		go func() {
			defer producers.Done()
			for job := range jobCount / producerCount {
				jobs <- job
			}
		}()
	}

	producers.Wait()
	close(jobs)
	consumers.Wait()
}

// process stands for a job that does a little work and then waits for a downstream service.
func process(job int) {
	checksum := sha256.Sum256([]byte{byte(job)})
	for range 2000 {
		checksum = sha256.Sum256(checksum[:])
	}
	time.Sleep(2 * time.Millisecond)
}
