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

// StopProbability is the chance that DOUBLE moves to DIFF after each tick.
const StopProbability = 0.2

// TickDelay is how long DOUBLE waits each tick.
const TickDelay = time.Second

// checkedDouble doubles n, reporting false if the result would overflow int64.
func checkedDouble(n int64) (int64, bool) {
	if n > math.MaxInt64/2 || n < math.MinInt64/2 {
		return 0, false
	}
	return n * 2, true
}

func DoublerGraph[E shared.Env]() *anda.Graph[*State, E] {
	return anda.MustGraph("start",
		anda.Node("start", shared.StartNode[*State, E],
			anda.On(shared.StartEmpty, "remember"),
			anda.On(shared.StartValid, "remember"),
			anda.On(shared.StartInvalid, "start"),
			anda.End(shared.StartIoError),
		),
		anda.Node("remember", RememberNode[E],
			anda.On(RememberDone, "double"),
		),
		anda.Node("double", func() anda.NodeFn[*State, E, shared.TickOutcome] {
			return shared.TickNode[*State, E](shared.TickOptions{
				Op:              checkedDouble,
				Delay:           TickDelay,
				StopProbability: StopProbability,
			})
		},
			anda.On(shared.TickContinue, "double"),
			anda.On(shared.TickStop, "diff"),
			anda.On(shared.TickOverflow, "diff"),
		),
		anda.Node("diff", DiffNode[E],
			anda.End(DiffDone),
		),
	)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if _, err := DoublerGraph[*shared.SystemEnv]().Run(ctx, &State{}, shared.NewSystemEnv()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
