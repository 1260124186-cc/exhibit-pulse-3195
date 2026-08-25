package id

import (
	"fmt"
	"sync"
)

type Generator struct {
	mu       sync.Mutex
	counters map[string]int
}

func NewGenerator() *Generator { return &Generator{counters: make(map[string]int)} }
func (g *Generator) Next(prefix string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.counters[prefix]++
	return fmt.Sprintf("%s-%03d", prefix, g.counters[prefix])
}
