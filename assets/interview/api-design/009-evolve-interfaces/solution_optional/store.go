package solution_optional

import "fmt"

// Store is frozen: adding a method would break every user implementation.
type Store interface {
	Get(key string) (string, error)
	Put(key, value string) error
}

// BatchGetter is an optional capability. A Store that also implements it is read in one round trip.
type BatchGetter interface {
	GetMany(keys []string) (map[string]string, error)
}

// Sync copies the keys from src to dst. It uses GetMany when src implements BatchGetter.
func Sync(dst, src Store, keys []string) error {
	values, err := readAll(src, keys)
	if err != nil {
		return err
	}
	for _, key := range keys {
		value, found := values[key]
		if !found {
			return fmt.Errorf("sync: key %q missing from source", key)
		}
		if err := dst.Put(key, value); err != nil {
			return err
		}
	}
	return nil
}

func readAll(src Store, keys []string) (map[string]string, error) {
	if batch, ok := src.(BatchGetter); ok {
		return batch.GetMany(keys)
	}
	values := make(map[string]string, len(keys))
	for _, key := range keys {
		value, err := src.Get(key)
		if err != nil {
			return nil, err
		}
		values[key] = value
	}
	return values, nil
}
