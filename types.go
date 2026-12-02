// Package anda models programs as graphs: atomic nodes connected
// declaratively by their outcomes.
package anda

import (
	"context"
	"fmt"
)

// END is the edge target that ends the program. It is the empty string, so
// node names must be non-empty.
const END = ""

// NodeFn is an atomic unit of domain logic.
//
// It takes the program state and returns the (possibly updated) state
// together with one of its outcomes. The graph uses the outcome to decide
// which node runs next. E is the environment through which the node performs
// side effects.
//
// A method value (obj.Run) is a NodeFn, so object-style nodes need no adapter.
type NodeFn[S, E any, O ~string] func(ctx context.Context, state S, env E) (S, O)

// Loader creates a node. It is called at most once per graph, the first time
// the node is reached.
type Loader[S, E any, O ~string] func() NodeFn[S, E, O]

// Exit describes how a program ended.
type Exit[S any] struct {
	// State is the output of the last node that ran.
	State S
	// LastNode is the name of the last node that ran.
	LastNode string
	// Outcome is the outcome (routed to END) that ended the program.
	Outcome string
	// Steps is how many node executions happened.
	Steps int
}

// BuildError is returned when graph construction fails.
type BuildError struct{ msg string }

func (e *BuildError) Error() string { return e.msg }

func buildErrorf(format string, args ...any) *BuildError {
	return &BuildError{msg: fmt.Sprintf(format, args...)}
}
