// Package pool holds connections. Nothing outside solution_exposed can import it.
package pool

type Pool struct{ size int }

func New(size int) *Pool { return &Pool{size: size} }

func (p *Pool) Size() int { return p.size }
