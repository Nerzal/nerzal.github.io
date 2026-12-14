package solution_struct

type key struct {
	tenant string
	metric string
}

type Registry struct {
	values map[key]float64
}

func NewRegistry(tenants, metrics []string) *Registry {
	registry := &Registry{values: map[key]float64{}}
	for tenantIndex, tenant := range tenants {
		for metricIndex, metric := range metrics {
			registry.values[key{tenant, metric}] = float64(tenantIndex*len(metrics) + metricIndex)
		}
	}
	return registry
}

func (registry *Registry) Total(tenants, metrics []string) float64 {
	total := 0.0
	for _, tenant := range tenants {
		for _, metric := range metrics {
			total += registry.values[key{tenant, metric}]
		}
	}
	return total
}
