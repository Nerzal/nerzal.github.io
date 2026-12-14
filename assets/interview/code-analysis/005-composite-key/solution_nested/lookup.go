package solution_nested

type Registry struct {
	values map[string]map[string]float64
}

func NewRegistry(tenants, metrics []string) *Registry {
	registry := &Registry{values: map[string]map[string]float64{}}
	for tenantIndex, tenant := range tenants {
		registry.values[tenant] = map[string]float64{}
		for metricIndex, metric := range metrics {
			registry.values[tenant][metric] = float64(tenantIndex*len(metrics) + metricIndex)
		}
	}
	return registry
}

func (registry *Registry) Total(tenants, metrics []string) float64 {
	total := 0.0
	for _, tenant := range tenants {
		byMetric := registry.values[tenant]
		for _, metric := range metrics {
			total += byMetric[metric]
		}
	}
	return total
}
