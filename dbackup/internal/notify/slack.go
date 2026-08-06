package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jumon000/dbackup/dbackup/internal/logger"
)

type slackPayload struct {
	Text string `json:"text"`
}

// SlackResult posts a summary of a backup/restore run to a Slack incoming
// webhook. It is best-effort: a failed notification should never fail the
// backup itself, so callers typically just log the returned error.
func SlackResult(webhookURL string, r logger.OperationResult) error {
	if webhookURL == "" {
		return fmt.Errorf("notify: slack webhook URL is empty")
	}

	text := formatMessage(r)
	body, err := json.Marshal(slackPayload{Text: text})
	if err != nil {
		return fmt.Errorf("notify: failed to encode Slack payload: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(webhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("notify: failed to reach Slack webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("notify: Slack webhook returned status %d", resp.StatusCode)
	}
	return nil
}

func formatMessage(r logger.OperationResult) string {
	if r.Success {
		return fmt.Sprintf(":white_check_mark: dbackup %s succeeded — db=%s output=%s size=%d bytes duration=%s",
			r.Operation, r.DBType, r.OutputPath, r.BytesOut, r.Duration().Round(time.Millisecond))
	}
	return fmt.Sprintf(":x: dbackup %s failed — db=%s duration=%s error=%v",
		r.Operation, r.DBType, r.Duration().Round(time.Millisecond), r.Err)
}
