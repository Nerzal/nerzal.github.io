// Package db keeps the list of database servers a client may use.
package db

import "sync"

// Registry is safe for concurrent use.
type Registry struct {
	mutex  sync.Mutex
	hosts  []string
	labels map[string]string
}

// NewRegistry takes ownership of hosts and labels. The caller must not modify them afterwards.
func NewRegistry(hosts []string, labels map[string]string) *Registry {
	return &Registry{hosts: hosts, labels: labels}
}

// Hosts returns the internal slice. The caller must not modify it.
func (r *Registry) Hosts() []string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.hosts
}

// Labels returns the internal map. The caller must not modify it.
func (r *Registry) Labels() map[string]string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.labels
}
