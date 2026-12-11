package main

import (
	"context"
	"math"
	"reflect"
	"strconv"
	"testing"

	"github.com/argenkiwi/anda-go/examples/shared"
)

var ctx = context.Background()

func TestStopNodePrintsFinalCount(t *testing.T) {
	env := shared.NewScriptedEnv("")
	s, outcome := StopNode[*shared.ScriptedEnv]()(ctx, &State{9}, env)
	if s.Count != 9 || outcome != StopDone {
		t.Fatalf("got %d %v", s.Count, outcome)
	}
	if got := env.Lines(); !reflect.DeepEqual(got, []string{"Final count: 9"}) {
		t.Fatalf("got %q", got)
	}
}

func TestFullProgramCountsUntilStop(t *testing.T) {
	env := shared.NewScriptedEnv("3\n", false, false, true)
	exit, err := CounterGraph[*shared.ScriptedEnv]().Run(ctx, &State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	if exit.LastNode != "stop" || exit.Outcome != "Done" || exit.State.Count != 6 || exit.Steps != 5 {
		t.Fatalf("got %+v", exit) // start + 3 counts + stop
	}
	// Scripted input isn't echoed: the "3" after the prompt is the first tick.
	want := []string{"Enter a starting number [0]: 3", "4", "5", "Final count: 6"}
	if got := env.Lines(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
	if env.Slept != 3*TickDelay {
		t.Fatalf("slept %v", env.Slept)
	}
}

func TestInvalidThenEmptyStartsFromDefault(t *testing.T) {
	env := shared.NewScriptedEnv("nope\n\n", true)
	exit, err := CounterGraph[*shared.ScriptedEnv]().Run(ctx, &State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	// start(invalid) -> start(empty) -> count -> stop
	if exit.Steps != 4 || exit.State.Count != shared.DefaultStart+1 {
		t.Fatalf("got %+v", exit)
	}
}

func TestOverflowGoesToStop(t *testing.T) {
	env := shared.NewScriptedEnv(strconv.FormatInt(math.MaxInt64, 10) + "\n")
	exit, err := CounterGraph[*shared.ScriptedEnv]().Run(ctx, &State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	if exit.LastNode != "stop" || exit.State.Count != math.MaxInt64 {
		t.Fatalf("got %+v", exit)
	}
}

func TestGraphIsValid(t *testing.T) {
	if p := CounterGraph[*shared.ScriptedEnv]().Validate(); len(p) != 0 {
		t.Fatalf("problems: %v", p)
	}
}
