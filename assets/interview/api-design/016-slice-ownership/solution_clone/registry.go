// Package db keeps the list of database servers a client may use.
package db

import (
	"maps"
	"slices"
	"sync"
)

// Registry is safe for concurrent use. It never shares its internal slice or map with callers.
type Registry struct {
	mutex  sync.Mutex
	hosts  []string
	labels map[string]string
}

// NewRegistry copies hosts and labels, so later changes by the caller do not affect the registry.
func NewRegistry(hosts []string, labels map[string]string) *Registry {
	return &Registry{hosts: slices.Clone(hosts), labels: maps.Clone(labels)}
}

// Hosts returns a copy that the caller may modify.
func (r *Registry) Hosts() []string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return slices.Clone(r.hosts)
}

// Labels returns a copy that the caller may modify.
func (r *Registry) Labels() map[string]string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return maps.Clone(r.labels)
}
