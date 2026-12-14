// Package db keeps the list of database servers a client may use.
package db

import "sync"

// Registry is safe for concurrent use.
type Registry struct {
	mutex  sync.Mutex
	hosts  []string
	labels map[string]string
}

func NewRegistry(hosts []string, labels map[string]string) *Registry {
	return &Registry{hosts: hosts, labels: labels}
}

func (r *Registry) Hosts() []string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.hosts
}

func (r *Registry) Labels() map[string]string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.labels
}
