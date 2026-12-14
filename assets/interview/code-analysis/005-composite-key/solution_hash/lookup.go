package solution_hash

import "hash/fnv"

type Registry struct {
	values map[uint64]float64
}

func hashKey(tenant, metric string) uint64 {
	hasher := fnv.New64a()
	hasher.Write([]byte(tenant))
	hasher.Write([]byte{':'})
	hasher.Write([]byte(metric))
	return hasher.Sum64()
}

func NewRegistry(tenants, metrics []string) *Registry {
	registry := &Registry{values: map[uint64]float64{}}
	for tenantIndex, tenant := range tenants {
		for metricIndex, metric := range metrics {
			registry.values[hashKey(tenant, metric)] = float64(tenantIndex*len(metrics) + metricIndex)
		}
	}
	return registry
}

func (registry *Registry) Total(tenants, metrics []string) float64 {
	total := 0.0
	for _, tenant := range tenants {
		for _, metric := range metrics {
			total += registry.values[hashKey(tenant, metric)]
		}
	}
	return total
}
