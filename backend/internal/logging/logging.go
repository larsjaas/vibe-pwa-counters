package logging

// Global holds the singleton SlackLogger instance for the application.
var Global *SlackLogger

// SetSlackLogger sets the global Slack error logger.
// Call once during application startup from cmd/server/server.go.
func SetSlackLogger(logger *SlackLogger) {
	Global = logger
}
