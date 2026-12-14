package solution_keepstruct

import (
	"context"
	"time"
)

type Store struct {
	ctx     context.Context
	latency time.Duration
}

func NewStore(ctx context.Context, latency time.Duration) *Store {
	return &Store{ctx: ctx, latency: latency}
}

func (s *Store) Get(key string, ctx context.Context) (string, error) {
	timer := time.NewTimer(s.latency)
	defer timer.Stop()
	select {
	case <-timer.C:
		return "value:" + key, nil
	case <-s.ctx.Done():
		return "", s.ctx.Err()
	}
}

func (s *Store) Refresh(key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := s.Get(key, ctx)
	return err
}
