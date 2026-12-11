package main

import (
	"context"
	"strconv"
	"time"

	"github.com/argenkiwi/anda-go"
	"github.com/argenkiwi/anda-go/examples/shared"
)

type StepOutcome string

const (
	StepContinue StepOutcome = "Continue"
	StepDone     StepOutcome = "Done"
)

// StepNode prints the remaining value. At zero or below it is done; otherwise
// it waits delay and decrements.
func StepNode[S shared.Value, E interface {
	shared.Console
	shared.Clock
}](delay time.Duration) anda.NodeFn[S, E, StepOutcome] {
	return func(ctx context.Context, state S, env E) (S, StepOutcome) {
		env.WriteLine(strconv.FormatInt(state.Value(), 10))
		if state.Value() <= 0 {
			return state, StepDone
		}
		if err := env.Sleep(ctx, delay); err != nil {
			// Cancelled: Graph.Run reports ctx.Err before the next node.
			return state, StepContinue
		}
		state.SetValue(state.Value() - 1)
		return state, StepContinue
	}
}
