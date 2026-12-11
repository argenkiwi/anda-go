package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/argenkiwi/anda-go"
	"github.com/argenkiwi/anda-go/examples/shared"
)

// TickDelay is how long STEP waits each tick.
const TickDelay = time.Second

func CountdownGraph[E interface {
	shared.Console
	shared.Clock
}]() *anda.Graph[*State, E] {
	return anda.MustGraph("start",
		anda.Node("start", shared.StartNode[*State, E],
			anda.On(shared.StartEmpty, "step"),
			anda.On(shared.StartValid, "step"),
			anda.On(shared.StartInvalid, "start"),
			anda.End(shared.StartIoError),
		),
		anda.Node("step", func() anda.NodeFn[*State, E, StepOutcome] {
			return StepNode[*State, E](TickDelay)
		},
			anda.On(StepContinue, "step"),
			anda.End(StepDone),
		),
	)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if _, err := CountdownGraph[*shared.SystemEnv]().Run(ctx, &State{}, shared.NewSystemEnv()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
