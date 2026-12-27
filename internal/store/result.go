package store

import (
	"encoding/json"
	"path/filepath"

	"wirecord/internal/i18n"
)

// Result is what a scheduled task tells the process that started it. Like the
// state it can be read by everyone and must never contain secrets.
type Result struct {
	// Run grows with every run, so a reader can tell a new result from the
	// one before it.
	Run      int       `json:"run"`
	Messages []Message `json:"messages"`
	Done     bool      `json:"done"`
	ExitCode int       `json:"exit_code"`
}

// Message holds one text in every language, because a task that runs as SYSTEM
// does not know the language of the user.
type Message struct {
	Error bool                 `json:"error,omitempty"`
	Texts map[i18n.Lang]string `json:"texts"`
}

// Every task has a file of its own, so two tasks never overwrite each other.
func (l Layout) resultPath(task string) string {
	return filepath.Join(l.Root, "result-"+task+".json")
}

// ReadResult returns an empty result when the task has not run yet or its
// file is being replaced.
func (l Layout) ReadResult(task string) Result {
	var result Result
	data, err := readFile(l.resultPath(task))
	if err != nil || json.Unmarshal(data, &result) != nil {
		return Result{}
	}
	return result
}

func (l Layout) WriteResult(task string, result Result) error {
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return l.write(l.resultPath(task), data)
}
