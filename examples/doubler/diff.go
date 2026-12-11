package main

import (
	"context"
	"fmt"

	"github.com/argenkiwi/anda-go"
	"github.com/argenkiwi/anda-go/examples/shared"
)

type DiffOutcome string

const DiffDone DiffOutcome = "Done"

// DiffNode prints the difference between the final and the original number.
// Its only outcome is routed to END.
func DiffNode[E shared.Console]() anda.NodeFn[*State, E, DiffOutcome] {
	return func(_ context.Context, state *State, console E) (*State, DiffOutcome) {
		console.WriteLine(fmt.Sprintf("%d - %d = %d", state.Current, state.Original, state.Current-state.Original))
		return state, DiffDone
	}
}
