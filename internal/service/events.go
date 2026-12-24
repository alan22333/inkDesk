package service

// JobLine is one line of output from a command the app runs (preview server,
// build, deploy). It is emitted as the "job:line" event.
type JobLine struct {
	Job    string `json:"job"`    // "preview", "build", "deploy"
	Stream string `json:"stream"` // "stdout" or "stderr"
	Text   string `json:"text"`
}

// JobDone is emitted as the "job:done" event when a job finishes.
type JobDone struct {
	Job      string `json:"job"`
	OK       bool   `json:"ok"`
	ExitCode int    `json:"exitCode"`
	Message  string `json:"message,omitempty"`
	Hint     string `json:"hint,omitempty"` // code like "deps-missing", "port-in-use"
}

// Event names.
const (
	EventJobLine = "job:line"
	EventJobDone = "job:done"
)
