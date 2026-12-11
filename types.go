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

// Cursor is the execution position between node steps. It is serialisable
// only if S is.
type Cursor[S any] struct {
	// Node is the name of the next node to execute.
	Node string
	// State is the input state to pass to Node.
	State S
	// Steps is the cumulative number of node executions completed so far.
	Steps int
}

// StepResult is the result of executing a single node via Graph.Step. When
// Done, Exit is set; otherwise Cursor is the next position.
type StepResult[S any] struct {
	Done   bool
	Exit   Exit[S]
	Cursor Cursor[S]
	// LastNode and Outcome describe the node that just ran.
	LastNode string
	Outcome  string
}

// ResumeOptions configures Graph.Resume. ctx cancellation also pauses it.
type ResumeOptions[S any] struct {
	// MaxSteps is the maximum number of nodes to execute in this call.
	// Zero means unlimited; negative is an error.
	MaxSteps int
	// OnStep is called after each node, before the next one starts. Use it to
	// persist result.Cursor (or clean up on result.Done). Returning false
	// pauses cleanly after the checkpoint. A returned error is returned by
	// Resume even though the node already ran: treat the last persisted
	// cursor as current, so that node is replayed and its side effects should
	// be idempotent.
	OnStep func(result StepResult[S]) (bool, error)
}

// ResumeResult is the result of Graph.Resume. When Done, Exit is set;
// otherwise execution paused and Cursor is where to continue.
type ResumeResult[S any] struct {
	Done   bool
	Exit   Exit[S]
	Cursor Cursor[S]
}
