package main

import (
	"context"
	"fmt"

	"anda"
	"anda/examples/shared"
)

type StopOutcome string

const StopDone StopOutcome = "Done"

// StopNode displays the final count. Its only outcome is routed to END.
func StopNode[E shared.Console]() anda.NodeFn[*State, E, StopOutcome] {
	return func(_ context.Context, state *State, console E) (*State, StopOutcome) {
		console.WriteLine(fmt.Sprintf("Final count: %d", state.Count))
		return state, StopDone
	}
}
