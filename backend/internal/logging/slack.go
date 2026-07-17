package logging

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// SlackLogger sends error messages to a Slack channel via Incoming Webhooks.
type SlackLogger struct {
	webhookURL string
	httpClient *http.Client
}

// slackPayload is the JSON structure sent to Slack's Incoming Webhook API.
type slackPayload struct {
	Text   string     `json:"text"`
	Blocks []slackBlock `json:"blocks,omitempty"`
}

type slackBlock struct {
	Type string     `json:"type"`
	Text slackText  `json:"text"`
}

type slackText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// NewSlackLogger creates a logger that posts to the given webhook URL.
// If the URL is empty, all methods become no-ops (no startup failure).
func NewSlackLogger(webhookURL string) *SlackLogger {
	if webhookURL == "" {
		log.Println("Warning: SLACK_WEBHOOK_URL is not set — Slack error logging disabled")
		return nil
	}
	return &SlackLogger{
		webhookURL: webhookURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// LogError posts an error message to Slack asynchronously.
// Callers should still log locally with log.Printf for debugging.
func (s *SlackLogger) LogError(component, message string, err error) {
	if s == nil || s.webhookURL == "" {
		return
	}
	timestamp := time.Now().UTC().Format(time.RFC3339)
	var errDetail string
	if err != nil {
		errDetail = err.Error()
	}

	go s.send(slackPayload{
		Text: fmt.Sprintf("🔴 Counters Backend Error — %s: %s", component, message),
		Blocks: []slackBlock{
			{
				Type: "section",
				Text: slackText{
					Type: "mrkdwn",
					Text: fmt.Sprintf(
						"*🔴 Counters Backend Error*\nComponent: `%s`\nMessage: %s\nDetails: `%s`\nTime: %s",
						component, message, errDetail, timestamp,
					),
				},
			},
		},
	})
}

// send posts the payload to Slack with retry logic (3 attempts, 1s backoff).
func (s *SlackLogger) send(payload slackPayload) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("SlackLogger: marshal failed: %v", err)
		return
	}

	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
		if s.doSend(data) {
			return
		}
	}
	log.Printf("SlackLogger: failed to send after 3 attempts — message dropped")
}

// doSend performs a single HTTP POST to the webhook URL.
// Returns true on success.
func (s *SlackLogger) doSend(data []byte) bool {
	resp, err := s.httpClient.Post(
		s.webhookURL,
		"application/json",
		bytes.NewReader(data),
	)
	if err != nil {
		log.Printf("SlackLogger: request failed: %v", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("SlackLogger: unexpected status %d", resp.StatusCode)
		return false
	}
	return true
}
