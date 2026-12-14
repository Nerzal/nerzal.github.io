package solution_store2

type Store interface {
	Get(key string) (string, error)
	Put(key, value string) error
}

// Store2 adds batch reads to Store.
type Store2 interface {
	Store
	GetMany(keys []string) (map[string]string, error)
}

func Sync(dst Store, src Store2, keys []string) error {
	values, err := src.GetMany(keys)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if err := dst.Put(key, values[key]); err != nil {
			return err
		}
	}
	return nil
}
