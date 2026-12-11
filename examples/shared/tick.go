package shared

import (
	"context"
	"strconv"
	"time"

	"github.com/argenkiwi/anda-go"
)

type TickOutcome string

const (
	TickContinue TickOutcome = "Continue"
	TickStop     TickOutcome = "Stop"
	TickOverflow TickOutcome = "Overflow"
)

type TickOptions struct {
	// Op computes the next value from the current one; ok is false on overflow.
	Op func(n int64) (next int64, ok bool)
	// Delay is how long to wait each tick.
	Delay time.Duration
	// StopProbability is the chance (0.0 <= p <= 1.0) of returning TickStop.
	StopProbability float64
}

// TickNode prints the value, waits Delay, applies Op to it, then randomly
// decides whether to continue or stop.
//
// Op is what makes one graph count and another double: the node itself is the
// same.
func TickNode[S Value, E interface {
	Console
	Clock
	Chance
}](opts TickOptions) anda.NodeFn[S, E, TickOutcome] {
	return func(ctx context.Context, state S, env E) (S, TickOutcome) {
		env.WriteLine(strconv.FormatInt(state.Value(), 10))
		if err := env.Sleep(ctx, opts.Delay); err != nil {
			// Cancelled: leave the value alone; Graph.Run reports ctx.Err before the next node.
			return state, TickStop
		}

		next, ok := opts.Op(state.Value())
		if !ok {
			env.WriteLine("Stopping: the next value would overflow.")
			return state, TickOverflow
		}

		state.SetValue(next)
		if env.Roll(opts.StopProbability) {
			return state, TickStop
		}
		return state, TickContinue
	}
}
