package solution_ctxfirst

import (
	"context"
	"time"
)

type Store struct {
	latency time.Duration
}

func NewStore(latency time.Duration) *Store { return &Store{latency: latency} }

func (s *Store) Get(ctx context.Context, key string) (string, error) {
	timer := time.NewTimer(s.latency)
	defer timer.Stop()
	select {
	case <-timer.C:
		return "value:" + key, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (s *Store) Refresh(ctx context.Context, key string) error {
	_, err := s.Get(ctx, key)
	return err
}
