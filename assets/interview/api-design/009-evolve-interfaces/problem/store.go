package problem

// Store is implemented by users who plug in their own backend.
type Store interface {
	Get(key string) (string, error)
	Put(key, value string) error
}

// Sync copies the keys from src to dst, one round trip per key.
func Sync(dst, src Store, keys []string) error {
	for _, key := range keys {
		value, err := src.Get(key)
		if err != nil {
			return err
		}
		if err := dst.Put(key, value); err != nil {
			return err
		}
	}
	return nil
}
