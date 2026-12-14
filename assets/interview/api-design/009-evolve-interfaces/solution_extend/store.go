package solution_extend

type Store interface {
	Get(key string) (string, error)
	GetMany(keys []string) (map[string]string, error)
	Put(key, value string) error
}

func Sync(dst, src Store, keys []string) error {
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
