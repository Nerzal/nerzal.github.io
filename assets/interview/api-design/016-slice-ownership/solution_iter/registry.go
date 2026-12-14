// Package db keeps the list of database servers a client may use.
package db

import (
	"iter"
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

// NewRegistry copies hosts and labels.
func NewRegistry(hosts []string, labels map[string]string) *Registry {
	return &Registry{hosts: slices.Clone(hosts), labels: maps.Clone(labels)}
}

// Hosts iterates over a snapshot of the hosts.
func (r *Registry) Hosts() iter.Seq[string] {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return slices.Values(slices.Clone(r.hosts))
}

// Labels iterates over a snapshot of the labels.
func (r *Registry) Labels() iter.Seq2[string, string] {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return maps.All(maps.Clone(r.labels))
}
