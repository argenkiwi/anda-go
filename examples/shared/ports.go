package shared

import (
	"context"
	"time"
)

// Console is the program's terminal.
type Console interface {
	// Write writes text as-is (no newline).
	Write(text string)
	// WriteLine writes text followed by a newline.
	WriteLine(text string)
	// ReadLine reads one line, including its newline if present. It returns
	// "" and a nil error at end of input.
	ReadLine() (string, error)
}

// Clock lets nodes wait.
type Clock interface {
	// Sleep blocks for d, or until ctx is done (returning its error).
	Sleep(ctx context.Context, d time.Duration) error
}

// Chance is a source of randomness.
type Chance interface {
	// Roll returns true with the given probability (0.0 <= probability <= 1.0).
	Roll(probability float64) bool
}

// Env is the full environment used by the example programs.
type Env interface {
	Console
	Clock
	Chance
}
