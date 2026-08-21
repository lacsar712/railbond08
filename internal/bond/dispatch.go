package bond

import (
	"context"
	"fmt"
	"strings"
)

// HandleOccupyDispatch forwards interlocking cancel into the outbound occupy notify path.
func HandleOccupyDispatch(ctx context.Context, endpoint string, payload []byte) error {
	if strings.TrimSpace(endpoint) == "" {
		return fmt.Errorf("empty occupy endpoint")
	}
	return PostOccupyNotify(ctx, endpoint, payload)
}
