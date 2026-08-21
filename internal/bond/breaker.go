package bond

import "sync"

// OccupyBreaker opens after consecutive notify failures; Success must clear the streak across requests.
type OccupyBreaker struct {
	mu       sync.Mutex
	failures int
	open     bool
	limit    int
}

func NewOccupyBreaker(limit int) *OccupyBreaker {
	if limit <= 0 {
		limit = 2
	}
	return &OccupyBreaker{limit: limit}
}

func (b *OccupyBreaker) Fail() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures++
	if b.failures >= b.limit {
		b.open = true
	}
}

func (b *OccupyBreaker) Success() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures = 0
	b.open = false
}

func (b *OccupyBreaker) Open() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.open
}

func RecordOccupyOutcome(b *OccupyBreaker, err error) {
	if err != nil {
		b.Fail()
		return
	}
	b.Success()
}
