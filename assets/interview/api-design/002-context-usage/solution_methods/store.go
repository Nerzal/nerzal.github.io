package solution_methods

import (
	"context"
	"time"
)

type Store struct {
	lifetime context.Context // only used by the deprecated methods
	latency  time.Duration
}

func New(latency time.Duration) *Store {
	return &Store{lifetime: context.Background(), latency: latency}
}

// Deprecated: use New. The context only bounds the deprecated Get and Refresh.
func NewStore(ctx context.Context, latency time.Duration) *Store {
	return &Store{lifetime: ctx, latency: latency}
}

func (s *Store) GetContext(ctx context.Context, key string) (string, error) {
	timer := time.NewTimer(s.latency)
	defer timer.Stop()
	select {
	case <-timer.C:
		return "value:" + key, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Deprecated: use GetContext.
func (s *Store) Get(key string, ctx context.Context) (string, error) {
	if err := s.lifetime.Err(); err != nil {
		return "", err
	}
	return s.GetContext(ctx, key)
}

func (s *Store) RefreshContext(ctx context.Context, key string) error {
	_, err := s.GetContext(ctx, key)
	return err
}

// Deprecated: use RefreshContext. It keeps its one-second limit.
func (s *Store) Refresh(key string) error {
	ctx, cancel := context.WithTimeout(s.lifetime, time.Second)
	defer cancel()
	return s.RefreshContext(ctx, key)
}
