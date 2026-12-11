package shared_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/argenkiwi/anda-go"
	"github.com/argenkiwi/anda-go/examples/shared"
)

type simple struct{ v int64 }

func (s *simple) Value() int64     { return s.v }
func (s *simple) SetValue(v int64) { s.v = v }

func startWith(input string, s *simple) (*simple, shared.StartOutcome, *shared.ScriptedEnv) {
	env := shared.NewScriptedEnv(input)
	next, outcome := shared.StartNode[*simple, *shared.ScriptedEnv]()(context.Background(), s, env)
	return next, outcome, env
}

func TestStartEmptyInputUsesDefault(t *testing.T) {
	s, outcome, _ := startWith("\n", &simple{42})
	if outcome != shared.StartEmpty || s.v != shared.DefaultStart {
		t.Fatalf("got %v %d", outcome, s.v)
	}
}

func TestStartEndOfInputUsesDefault(t *testing.T) {
	s, outcome, _ := startWith("", &simple{42})
	if outcome != shared.StartEmpty || s.v != shared.DefaultStart {
		t.Fatalf("got %v %d", outcome, s.v)
	}
}

func TestStartValidInputSetsValue(t *testing.T) {
	s, outcome, env := startWith("  -7 \n", &simple{})
	if outcome != shared.StartValid || s.v != -7 {
		t.Fatalf("got %v %d", outcome, s.v)
	}
	if got := env.Output.String(); got != "Enter a starting number [0]: " {
		t.Fatalf("output %q", got)
	}
}

func TestStartOutOfRangeIsInvalid(t *testing.T) {
	_, outcome, _ := startWith("9223372036854775808\n", &simple{})
	if outcome != shared.StartInvalid {
		t.Fatalf("got %v", outcome)
	}
}

func TestStartInvalidInputReprompts(t *testing.T) {
	g := anda.MustGraph("start",
		anda.Node("start", shared.StartNode[*simple, *shared.ScriptedEnv],
			anda.End(shared.StartEmpty),
			anda.End(shared.StartValid),
			anda.On(shared.StartInvalid, "start"),
			anda.End(shared.StartIoError),
		),
	)
	env := shared.NewScriptedEnv("abc\n1.5\n12\n")
	exit, err := g.Run(context.Background(), &simple{}, env)
	if err != nil {
		t.Fatal(err)
	}
	if exit.Outcome != "Valid" || exit.State.v != 12 || exit.Steps != 3 {
		t.Fatalf("got %+v", exit)
	}
	out := env.Output.String()
	for _, want := range []string{"'abc' is not a valid number", "'1.5' is not a valid number"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
}

func TestScriptedEnvLines(t *testing.T) {
	env := shared.NewScriptedEnv("")
	if env.Lines() != nil {
		t.Fatal("want nil")
	}
	env.WriteLine("a")
	env.Write("b")
	if got := env.Lines(); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("got %q", got)
	}
}
