package shared

import (
	"bufio"
	"context"
	"errors"
	"io"
	"math/rand/v2"
	"os"
	"time"
)

// SystemEnv is the real world: stdin, stdout, the system clock and math/rand.
type SystemEnv struct {
	in *bufio.Reader
}

// NewSystemEnv returns an environment backed by the process's standard streams.
func NewSystemEnv() *SystemEnv { return &SystemEnv{in: bufio.NewReader(os.Stdin)} }

func (e *SystemEnv) Write(text string)     { os.Stdout.WriteString(text) }
func (e *SystemEnv) WriteLine(text string) { os.Stdout.WriteString(text + "\n") }

func (e *SystemEnv) ReadLine() (string, error) {
	line, err := e.in.ReadString('\n')
	if errors.Is(err, io.EOF) {
		return line, nil
	}
	return line, err
}

func (e *SystemEnv) Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (e *SystemEnv) Roll(probability float64) bool { return rand.Float64() < probability }
