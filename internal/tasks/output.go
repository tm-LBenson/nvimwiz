package tasks

import (
	"regexp"
	"strings"
	"sync"
)

var terminalEscape = regexp.MustCompile("\\x1b\\[[0-?]*[ -/]*[@-~]")

type lineOutput struct {
	mu      sync.Mutex
	pending string
	log     func(string)
}

func (w *lineOutput) Write(data []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.pending += terminalEscape.ReplaceAllString(string(data), "")
	for {
		at := strings.IndexAny(w.pending, "\r\n")
		if at < 0 {
			break
		}
		line := strings.TrimSpace(w.pending[:at])
		w.pending = w.pending[at+1:]
		if line != "" && w.log != nil {
			w.log(line)
		}
	}
	return len(data), nil
}

func (w *lineOutput) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pending != "" && w.log != nil {
		w.log(w.pending)
	}
	w.pending = ""
}
