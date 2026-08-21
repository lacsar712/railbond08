package bond

import (
	"errors"
	"fmt"
	"strings"
)

var ErrOccupyRetryable = errors.New("railbond occupy retryable")

func WrapOccupyRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "occupy"
	}
	return fmt.Errorf("%s: %w", op, ErrOccupyRetryable)
}

// IsOccupyRetryable must unwrap wrapped notify failures so interlocking can re-queue.
func IsOccupyRetryable(err error) bool {
	return errors.Is(err, ErrOccupyRetryable)
}

func ClassifyOccupy(err error) string {
	if err == nil {
		return "ok"
	}
	if IsOccupyRetryable(err) {
		return "retry"
	}
	return "terminal"
}
