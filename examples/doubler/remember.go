package main

import (
	"context"

	"github.com/argenkiwi/anda-go"
)

type RememberOutcome string

const RememberDone RememberOutcome = "Done"

// RememberNode records the entered number as Original before doubling starts.
// Pure: works with any environment.
func RememberNode[E any]() anda.NodeFn[*State, E, RememberOutcome] {
	return func(_ context.Context, state *State, _ E) (*State, RememberOutcome) {
		state.Original = state.Current
		return state, RememberDone
	}
}
