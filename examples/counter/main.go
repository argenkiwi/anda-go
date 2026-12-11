package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/signal"
	"time"

	"github.com/argenkiwi/anda-go"
	"github.com/argenkiwi/anda-go/examples/shared"
)

// StopProbability is the chance that COUNT moves to STOP after each tick.
const StopProbability = 0.2

// TickDelay is how long COUNT waits each tick.
const TickDelay = time.Second

func CounterGraph[E shared.Env]() *anda.Graph[*State, E] {
	return anda.MustGraph("start",
		anda.Node("start", shared.StartNode[*State, E],
			anda.On(shared.StartEmpty, "count"),
			anda.On(shared.StartValid, "count"),
			anda.On(shared.StartInvalid, "start"),
			anda.End(shared.StartIoError),
		),
		anda.Node("count", func() anda.NodeFn[*State, E, shared.TickOutcome] {
			return shared.TickNode[*State, E](shared.TickOptions{
				Op: func(n int64) (int64, bool) {
					if n == math.MaxInt64 {
						return 0, false
					}
					return n + 1, true
				},
				Delay:           TickDelay,
				StopProbability: StopProbability,
			})
		},
			anda.On(shared.TickContinue, "count"),
			anda.On(shared.TickStop, "stop"),
			anda.On(shared.TickOverflow, "stop"),
		),
		anda.Node("stop", StopNode[E],
			anda.End(StopDone),
		),
	)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if _, err := CounterGraph[*shared.SystemEnv]().Run(ctx, &State{}, shared.NewSystemEnv()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
