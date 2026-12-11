package shared

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/argenkiwi/anda-go"
)

// DefaultStart is the starting value used when the user enters nothing.
const DefaultStart int64 = 0

type StartOutcome string

const (
	StartEmpty   StartOutcome = "Empty"
	StartValid   StartOutcome = "Valid"
	StartInvalid StartOutcome = "Invalid"
	StartIoError StartOutcome = "IoError"
)

// StartNode prompts for the starting number.
func StartNode[S Value, E Console]() anda.NodeFn[S, E, StartOutcome] {
	return func(_ context.Context, state S, console E) (S, StartOutcome) {
		console.Write(fmt.Sprintf("Enter a starting number [%d]: ", DefaultStart))

		line, err := console.ReadLine()
		if err != nil {
			console.WriteLine(fmt.Sprintf("Failed to read input: %v", err))
			return state, StartIoError
		}

		text := strings.TrimSpace(line)
		if text == "" {
			state.SetValue(DefaultStart)
			return state, StartEmpty
		}

		// ParseInt accepts an optional sign and rejects anything out of int64 range.
		if n, err := strconv.ParseInt(text, 10, 64); err == nil {
			state.SetValue(n)
			return state, StartValid
		}

		console.WriteLine(fmt.Sprintf("'%s' is not a valid number, please try again.", text))
		return state, StartInvalid
	}
}
