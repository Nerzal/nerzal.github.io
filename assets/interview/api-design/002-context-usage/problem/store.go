package problem

import (
	"context"
	"time"
)

// Store reads values from a remote database.
type Store struct {
	ctx     context.Context
	latency time.Duration
}

func NewStore(ctx context.Context, latency time.Duration) *Store {
	return &Store{ctx: ctx, latency: latency}
}

func (s *Store) Get(key string, ctx context.Context) (string, error) {
	if err := s.ctx.Err(); err != nil {
		return "", err
	}
	time.Sleep(s.latency)
	return "value:" + key, nil
}

func (s *Store) Refresh(key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := s.Get(key, ctx)
	return err
}
