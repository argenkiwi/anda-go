package shared_test

import (
	"context"
	"math"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/argenkiwi/anda-go/examples/shared"
)

func inc() func(context.Context, *simple, *shared.ScriptedEnv) (*simple, shared.TickOutcome) {
	return shared.TickNode[*simple, *shared.ScriptedEnv](shared.TickOptions{
		Op:              func(n int64) (int64, bool) { return n + 1, true },
		Delay:           time.Second,
		StopProbability: 0.5,
	})
}

func TestTickPrintsSleepsAppliesAndStops(t *testing.T) {
	env := shared.NewScriptedEnv("", true)
	s, outcome := inc()(context.Background(), &simple{5}, env)
	if s.v != 6 || outcome != shared.TickStop || env.Slept != time.Second {
		t.Fatalf("got %d %v %v", s.v, outcome, env.Slept)
	}
	if got := env.Lines(); !reflect.DeepEqual(got, []string{"5"}) {
		t.Fatalf("got %q", got)
	}
}

func TestTickAppliesAndContinues(t *testing.T) {
	env := shared.NewScriptedEnv("", false)
	s, outcome := inc()(context.Background(), &simple{5}, env)
	if s.v != 6 || outcome != shared.TickContinue {
		t.Fatalf("got %d %v", s.v, outcome)
	}
}

func TestTickOverflowKeepsValueAndSkipsRoll(t *testing.T) {
	env := shared.NewScriptedEnv("") // no rolls: a Roll would panic
	node := shared.TickNode[*simple, *shared.ScriptedEnv](shared.TickOptions{
		Op: func(n int64) (int64, bool) {
			if n == math.MaxInt64 {
				return 0, false
			}
			return n + 1, true
		},
		Delay:           time.Second,
		StopProbability: 0.5,
	})
	s, outcome := node(context.Background(), &simple{math.MaxInt64}, env)
	if s.v != math.MaxInt64 || outcome != shared.TickOverflow {
		t.Fatalf("got %d %v", s.v, outcome)
	}
	want := []string{strconv.FormatInt(math.MaxInt64, 10), "Stopping: the next value would overflow."}
	if got := env.Lines(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}
