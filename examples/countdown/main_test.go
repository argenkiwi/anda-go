package main

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/argenkiwi/anda-go/examples/shared"
)

var ctx = context.Background()

func step(t *testing.T, start int64) (*State, StepOutcome, *shared.ScriptedEnv) {
	t.Helper()
	env := shared.NewScriptedEnv("")
	s, outcome := StepNode[*State, *shared.ScriptedEnv](TickDelay)(ctx, &State{start}, env)
	return s, outcome, env
}

func TestStepPositivePrintsSleepsAndDecrements(t *testing.T) {
	s, outcome, env := step(t, 2)
	if s.Remaining != 1 || outcome != StepContinue || env.Slept != TickDelay {
		t.Fatalf("got %d %v %v", s.Remaining, outcome, env.Slept)
	}
	if got := env.Lines(); !reflect.DeepEqual(got, []string{"2"}) {
		t.Fatalf("got %q", got)
	}
}

func TestStepZeroIsDoneWithoutSleeping(t *testing.T) {
	s, outcome, env := step(t, 0)
	if s.Remaining != 0 || outcome != StepDone || env.Slept != 0 {
		t.Fatalf("got %d %v %v", s.Remaining, outcome, env.Slept)
	}
	if got := env.Lines(); !reflect.DeepEqual(got, []string{"0"}) {
		t.Fatalf("got %q", got)
	}
}

func TestStepNegativeIsDoneAndUnchanged(t *testing.T) {
	s, outcome, env := step(t, -999)
	if s.Remaining != -999 || outcome != StepDone || env.Slept != 0 {
		t.Fatalf("got %d %v %v", s.Remaining, outcome, env.Slept)
	}
	if got := env.Lines(); !reflect.DeepEqual(got, []string{"-999"}) {
		t.Fatalf("got %q", got)
	}
}

func run(t *testing.T, input string) (slept time.Duration, steps int, remaining int64) {
	t.Helper()
	env := shared.NewScriptedEnv(input)
	exit, err := CountdownGraph[*shared.ScriptedEnv]().Run(ctx, &State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	return env.Slept, exit.Steps, exit.State.Remaining
}

func TestCountsDownToZeroAndStops(t *testing.T) {
	env := shared.NewScriptedEnv("3\n")
	exit, err := CountdownGraph[*shared.ScriptedEnv]().Run(ctx, &State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	if exit.LastNode != "step" || exit.Outcome != "Done" || exit.State.Remaining != 0 || exit.Steps != 5 {
		t.Fatalf("got %+v", exit) // start + steps for 3, 2, 1, 0
	}
	want := []string{"Enter a starting number [0]: 3", "2", "1", "0"}
	if got := env.Lines(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
	if env.Slept != 3*TickDelay {
		t.Fatalf("slept %v", env.Slept)
	}
}

func TestEmptyInputStartsAndFinishesAtZero(t *testing.T) {
	slept, steps, _ := run(t, "\n")
	if steps != 2 || slept != 0 {
		t.Fatalf("steps %d slept %v", steps, slept)
	}
}

func TestInvalidInputReprompts(t *testing.T) {
	_, steps, remaining := run(t, "nope\n1\n")
	if steps != 4 || remaining != 0 { // start(invalid) -> start(valid) -> step(1) -> step(0)
		t.Fatalf("steps %d remaining %d", steps, remaining)
	}
}

func TestNegativeStartStopsImmediately(t *testing.T) {
	_, steps, remaining := run(t, "-5\n")
	if steps != 2 || remaining != -5 {
		t.Fatalf("steps %d remaining %d", steps, remaining)
	}
}
