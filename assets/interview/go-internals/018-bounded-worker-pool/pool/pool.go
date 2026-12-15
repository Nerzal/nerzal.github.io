package pool

import "sync"

type Pool struct {
	jobs    chan func()
	workers sync.WaitGroup
}

func New(workers, queue int) *Pool {
	pool := &Pool{jobs: make(chan func(), queue)}
	for range workers {
		pool.workers.Go(func() {
			for job := range pool.jobs {
				job()
			}
		})
	}
	return pool
}

// Submit blocks while every worker is busy and the queue is full.
func (pool *Pool) Submit(job func()) {
	pool.jobs <- job
}

func (pool *Pool) Close() {
	close(pool.jobs)
	pool.workers.Wait()
}
