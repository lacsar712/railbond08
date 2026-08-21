package bond

import "sync"

// OccupyNonceBook remembers accepted occupy tokens so replays are rejected across requests.
type OccupyNonceBook struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewOccupyNonceBook() *OccupyNonceBook {
	return &OccupyNonceBook{seen: make(map[string]struct{})}
}

func (b *OccupyNonceBook) CheckAndRemember(token string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if token == "" {
		return false
	}
	if _, ok := b.seen[token]; ok {
		return false
	}
	b.seen[token] = struct{}{}
	return true
}
