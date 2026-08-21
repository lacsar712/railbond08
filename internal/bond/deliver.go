package bond

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// PostOccupyNotify posts an occupancy change using the caller's context so cancel aborts the HTTP round-trip.
func PostOccupyNotify(ctx context.Context, endpoint string, payload []byte) error {
	client := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-Railbond-Section", "occupy")
	resp, err := client.Do(req)
	if err != nil {
		return WrapOccupyRetryable("occupy-notify", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 500 {
		return WrapOccupyRetryable("occupy-notify", fmt.Errorf("status %d", resp.StatusCode))
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("occupy-notify client error: %d", resp.StatusCode)
	}
	return nil
}
