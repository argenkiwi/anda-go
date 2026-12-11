package main

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/argenkiwi/anda-go/examples/shared"
)

var ctx = context.Background()

func TestRememberCopiesCurrentIntoOriginal(t *testing.T) {
	s, outcome := RememberNode[any]()(ctx, &State{Current: 7}, nil)
	if s.Original != 7 || s.Current != 7 || outcome != RememberDone {
		t.Fatalf("got %+v %v", s, outcome)
	}
}

func TestDiffPrintsDifferenceAndIsDone(t *testing.T) {
	env := shared.NewScriptedEnv("")
	_, outcome := DiffNode[*shared.ScriptedEnv]()(ctx, &State{3, 24}, env)
	if outcome != DiffDone {
		t.Fatalf("got %v", outcome)
	}
	if got := env.Lines(); !reflect.DeepEqual(got, []string{"24 - 3 = 21"}) {
		t.Fatalf("got %q", got)
	}
}

func TestFullProgramDoublesUntilStop(t *testing.T) {
	env := shared.NewScriptedEnv("3\n", false, false, true)
	exit, err := DoublerGraph[*shared.ScriptedEnv]().Run(ctx, &State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	if exit.LastNode != "diff" || exit.Outcome != "Done" || *exit.State != (State{3, 24}) || exit.Steps != 6 {
		t.Fatalf("got %+v", exit) // start + remember + 3 doubles + diff
	}
	want := []string{"Enter a starting number [0]: 3", "6", "12", "24 - 3 = 21"}
	if got := env.Lines(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestNegativeNumbersDivergeDownwards(t *testing.T) {
	env := shared.NewScriptedEnv("-5\n", false, true)
	exit, err := DoublerGraph[*shared.ScriptedEnv]().Run(ctx, &State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	if exit.State.Current != -20 || !strings.HasSuffix(env.Output.String(), "-20 - -5 = -15\n") {
		t.Fatalf("got %+v %q", exit.State, env.Output.String())
	}
}

func TestOverflowGoesToDiff(t *testing.T) {
	start := int64(math.MaxInt64/2 + 1) // doubling once overflows int64
	env := shared.NewScriptedEnv(fmt.Sprintf("%d\n", start))
	exit, err := DoublerGraph[*shared.ScriptedEnv]().Run(ctx, &State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	if exit.LastNode != "diff" || exit.State.Current != start {
		t.Fatalf("got %+v", exit)
	}
	if want := fmt.Sprintf("%d - %d = 0\n", start, start); !strings.HasSuffix(env.Output.String(), want) {
		t.Fatalf("output %q", env.Output.String())
	}
}

func TestCheckedDoubleBounds(t *testing.T) {
	if _, ok := checkedDouble(math.MinInt64 / 2); !ok {
		t.Fatal("MinInt64/2 doubles exactly to MinInt64")
	}
	if _, ok := checkedDouble(math.MinInt64/2 - 1); ok {
		t.Fatal("expected overflow")
	}
}
