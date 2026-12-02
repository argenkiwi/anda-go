package shared

import (
	"context"
	"strings"
	"time"
)

// ScriptedEnv is a deterministic environment for tests: input lines and dice
// rolls are scripted up front, output is captured and sleeping is instant.
type ScriptedEnv struct {
	input  []string
	rolls  []bool
	Output strings.Builder
	// Slept is the total duration requested to sleep.
	Slept time.Duration
}

// NewScriptedEnv splits input into lines; each Roll returns the next value of rolls.
func NewScriptedEnv(input string, rolls ...bool) *ScriptedEnv {
	var lines []string
	if input != "" {
		lines = strings.SplitAfter(input, "\n")
		if lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
	}
	return &ScriptedEnv{input: lines, rolls: rolls}
}

// Lines returns the captured output split into lines, without a trailing empty one.
func (e *ScriptedEnv) Lines() []string {
	out := e.Output.String()
	if out == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(out, "\n"), "\n")
}

func (e *ScriptedEnv) Write(text string)     { e.Output.WriteString(text) }
func (e *ScriptedEnv) WriteLine(text string) { e.Output.WriteString(text + "\n") }

func (e *ScriptedEnv) ReadLine() (string, error) {
	if len(e.input) == 0 {
		return "", nil
	}
	line := e.input[0]
	e.input = e.input[1:]
	return line, nil
}

func (e *ScriptedEnv) Sleep(_ context.Context, d time.Duration) error {
	e.Slept += d
	return nil
}

// Roll panics if the script has run out of rolls.
func (e *ScriptedEnv) Roll(float64) bool {
	if len(e.rolls) == 0 {
		panic("ScriptedEnv ran out of rolls")
	}
	next := e.rolls[0]
	e.rolls = e.rolls[1:]
	return next
}
