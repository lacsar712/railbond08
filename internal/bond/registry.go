package bond

import "sync"

// SectionRegistry tracks live section→feed bindings; concurrent Put/Get must be serialized.
type SectionRegistry struct {
	mu sync.Mutex
	m  map[string]string
}

func NewSectionRegistry() *SectionRegistry {
	return &SectionRegistry{m: make(map[string]string)}
}

func (r *SectionRegistry) Put(key, val string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[key] = val
}

func (r *SectionRegistry) Get(key string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.m[key]
	return v, ok
}

func (r *SectionRegistry) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.m)
}
