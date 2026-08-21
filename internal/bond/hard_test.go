package bond

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestHandleOccupyDispatchHonorsCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(2 * time.Second):
			w.WriteHeader(204)
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- HandleOccupyDispatch(ctx, srv.URL, []byte("section=up"))
	}()
	time.Sleep(30 * time.Millisecond)
	cancel()
	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("expected cancel error")
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("HandleOccupyDispatch did not return after cancel")
	}
}

func TestOccupyRetryableClassifiesWrapped(t *testing.T) {
	err := WrapOccupyRetryable("occupy-notify", errors.New("boom"))
	if !IsOccupyRetryable(err) {
		t.Fatalf("expected retryable, got %v", err)
	}
	if ClassifyOccupy(err) != "retry" {
		t.Fatalf("classify=%s", ClassifyOccupy(err))
	}
}

func TestSectionRegistryConcurrentPutGet(t *testing.T) {
	r := NewSectionRegistry()
	done := make(chan struct{})
	go func() {
		r.Put("a", "1")
		r.Put("b", "2")
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("SectionRegistry.Put deadlocks on successive puts (missing unlock)")
	}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			k := sectionKey(i)
			r.Put(k, k)
			if _, ok := r.Get(k); !ok {
				t.Errorf("missing %s", k)
			}
		}(i)
	}
	wg.Wait()
	if r.Len() < 32 {
		t.Fatalf("len=%d", r.Len())
	}
}

func sectionKey(i int) string {
	if i == 0 {
		return "sec-0"
	}
	var b [16]byte
	n := len(b)
	x := i
	for x > 0 {
		n--
		b[n] = byte('0' + x%10)
		x /= 10
	}
	return "sec-" + string(b[n:])
}

func TestOccupyBreakerSuccessClearsStreak(t *testing.T) {
	b := NewOccupyBreaker(2)
	b.Fail()
	RecordOccupyOutcome(b, nil)
	b.Fail()
	if b.Open() {
		t.Fatal("success should clear streak so one later fail does not open")
	}
}

func TestOccupyNonceRejectsReplay(t *testing.T) {
	book := NewOccupyNonceBook()
	if !book.CheckAndRemember("occ-1") {
		t.Fatal("first should accept")
	}
	if book.CheckAndRemember("occ-1") {
		t.Fatal("replay must be rejected")
	}
}
