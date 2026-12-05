package installer

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func stream(cmd *exec.Cmd, log func(string)) error {
	output := &lineWriter{log: log}
	cmd.Stdout, cmd.Stderr = output, output
	err := cmd.Run()
	output.flush()
	if err != nil {
		return fmt.Errorf("%s failed: %w", cmd.Args[0], err)
	}
	return nil
}

// Using the same writer for stdout and stderr lets os/exec serialize writes.
type lineWriter struct {
	pending bytes.Buffer
	log     func(string)
}

func (w *lineWriter) Write(data []byte) (int, error) {
	n := len(data)
	for len(data) > 0 {
		line, rest, complete := bytes.Cut(data, []byte("\n"))
		w.pending.Write(line)
		if complete {
			w.flush()
		}
		data = rest
	}
	return n, nil
}

func (w *lineWriter) flush() {
	if line := strings.TrimSpace(w.pending.String()); line != "" {
		w.log(line)
	}
	w.pending.Reset()
}
