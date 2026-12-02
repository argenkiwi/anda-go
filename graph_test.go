package anda_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"anda"
)

var ctx = context.Background()

func tagNode(tag string) anda.NodeFn[[]string, struct{}, string] {
	return func(_ context.Context, trace []string, _ struct{}) ([]string, string) {
		return append(append([]string(nil), trace...), tag), "Done"
	}
}

func tagLoader(tag string) func() anda.NodeFn[[]string, struct{}, string] {
	return func() anda.NodeFn[[]string, struct{}, string] { return tagNode(tag) }
}

func parityNode() anda.NodeFn[[]string, struct{}, string] {
	return func(_ context.Context, trace []string, _ struct{}) ([]string, string) {
		if len(trace)%2 == 0 {
			return trace, "Even"
		}
		return trace, "Odd"
	}
}

func countToNode(target int) anda.NodeFn[int, struct{}, string] {
	return func(_ context.Context, n int, _ struct{}) (int, string) {
		n++
		if n < target {
			return n, "Again"
		}
		return n, "Finished"
	}
}

// Deliberately an object: covers method values as nodes.
type logNode struct{ tag string }

func (l logNode) Run(_ context.Context, _ struct{}, log *[]string) (struct{}, string) {
	*log = append(*log, l.tag)
	return struct{}{}, "Done"
}

func eq(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestLinearGraphEndsAtEnd(t *testing.T) {
	g := anda.MustGraph("a",
		anda.Node("a", tagLoader("a"), anda.On("Done", "b")),
		anda.Node("b", tagLoader("b"), anda.On("Done", "c")),
		anda.Node("c", tagLoader("c"), anda.End("Done")),
	)
	exit, err := g.Run(ctx, nil, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	eq(t, exit.State, []string{"a", "b", "c"})
	eq(t, exit.LastNode, "c")
	eq(t, exit.Outcome, "Done")
	eq(t, exit.Steps, 3)
}

func TestSelfLoopRunsUntilEnd(t *testing.T) {
	g := anda.MustGraph("count",
		anda.Node("count", func() anda.NodeFn[int, struct{}, string] { return countToNode(1000) },
			anda.On("Again", "count"), anda.End("Finished")),
	)
	exit, err := g.Run(ctx, 0, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	eq(t, exit.State, 1000)
	eq(t, exit.Steps, 1000)
	eq(t, exit.Outcome, "Finished")
}

func TestBranchingFollowsOutcome(t *testing.T) {
	g := anda.MustGraph("check",
		anda.Node("check", parityLoader, anda.On("Even", "even"), anda.On("Odd", "odd")),
		anda.Node("even", tagLoader("even"), anda.End("Done")),
		anda.Node("odd", tagLoader("odd"), anda.End("Done")),
	)
	exit, _ := g.Run(ctx, nil, struct{}{})
	eq(t, exit.State, []string{"even"})
	exit, _ = g.Run(ctx, []string{"x"}, struct{}{})
	eq(t, exit.State, []string{"x", "odd"})
}

func parityLoader() anda.NodeFn[[]string, struct{}, string] { return parityNode() }

func TestEnvironmentIsSharedAcrossNodes(t *testing.T) {
	loader := func(tag string) func() anda.NodeFn[struct{}, *[]string, string] {
		return func() anda.NodeFn[struct{}, *[]string, string] { return logNode{tag}.Run }
	}
	g := anda.MustGraph("a",
		anda.Node("a", loader("a"), anda.On("Done", "b")),
		anda.Node("b", loader("b"), anda.End("Done")),
	)
	var log []string
	if _, err := g.Run(ctx, struct{}{}, &log); err != nil {
		t.Fatal(err)
	}
	eq(t, log, []string{"a", "b"})
}

func TestTypedOutcomes(t *testing.T) {
	type Outcome string
	const (
		Again Outcome = "Again"
		Done  Outcome = "Done"
	)
	g := anda.MustGraph("inc",
		anda.Node("inc", func() anda.NodeFn[int, struct{}, Outcome] {
			return func(_ context.Context, n int, _ struct{}) (int, Outcome) {
				if n >= 2 {
					return n + 1, Done
				}
				return n + 1, Again
			}
		}, anda.On(Again, "inc"), anda.End(Done)),
	)
	exit, err := g.Run(ctx, 0, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	eq(t, exit.State, 3)
	eq(t, exit.Steps, 3)
}

func TestNodesAreCreatedLazilyOnceAndOnlyWhenReached(t *testing.T) {
	var created []string
	make := func(tag string) func() anda.NodeFn[[]string, struct{}, string] {
		return func() anda.NodeFn[[]string, struct{}, string] {
			created = append(created, tag)
			return tagNode(tag)
		}
	}
	g := anda.MustGraph("a",
		anda.Node("a", make("a"), anda.On("Done", "b")),
		anda.Node("b", make("b"), anda.End("Done")),
		anda.Node("unused", make("unused"), anda.End("Done")),
	)
	eq(t, len(created), 0)
	g.Run(ctx, nil, struct{}{})
	g.Run(ctx, nil, struct{}{})
	eq(t, created, []string{"a", "b"})
}

func TestUndeclaredOutcomeIsAnError(t *testing.T) {
	g := anda.MustGraph("x",
		anda.Node("x", func() anda.NodeFn[int, struct{}, string] {
			return func(_ context.Context, n int, _ struct{}) (int, string) { return n, "Nope" }
		}, anda.End("Done")),
	)
	_, err := g.Run(ctx, 0, struct{}{})
	if err == nil || !strings.Contains(err.Error(), "undeclared outcome 'Nope'") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCancelledContextStopsRun(t *testing.T) {
	g := anda.MustGraph("a", anda.Node("a", tagLoader("a"), anda.On("Done", "a")))
	c, cancel := context.WithCancel(ctx)
	cancel()
	_, err := g.Run(c, nil, struct{}{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

func TestBuildErrors(t *testing.T) {
	cases := map[string]struct {
		entry string
		nodes []anda.NodeDef[[]string, struct{}]
		want  string
	}{
		"unknown target": {"a", []anda.NodeDef[[]string, struct{}]{anda.Node("a", tagLoader("a"), anda.On("Done", "ghost"))}, "undeclared node 'ghost'"},
		"unknown entry":  {"zzz", []anda.NodeDef[[]string, struct{}]{anda.Node("a", tagLoader("a"), anda.End("Done"))}, "not a declared node"},
		"duplicate node": {"a", []anda.NodeDef[[]string, struct{}]{anda.Node("a", tagLoader("a"), anda.End("Done")), anda.Node("a", tagLoader("a"), anda.End("Done"))}, "more than once"},
		"duplicate edge": {"a", []anda.NodeDef[[]string, struct{}]{anda.Node("a", tagLoader("a"), anda.End("Done"), anda.End("Done"))}, "routed more than once"},
		"empty name":     {"", []anda.NodeDef[[]string, struct{}]{anda.Node("", tagLoader("a"), anda.End("Done"))}, "must not be empty"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := anda.NewGraph(c.entry, c.nodes...)
			var be *anda.BuildError
			if !errors.As(err, &be) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want BuildError containing %q", err, c.want)
			}
		})
	}
}

func countLoader(loads *int) func() anda.NodeFn[int, struct{}, string] {
	return func() anda.NodeFn[int, struct{}, string] {
		*loads++
		return countToNode(3)
	}
}

func TestMermaidRendersTopologyWithoutLoadingNodes(t *testing.T) {
	loads := 0
	g := anda.MustGraph("count",
		anda.Node("count", countLoader(&loads), anda.On("Again", "count"), anda.On("Finished", "end")),
		anda.Node("end", func() anda.NodeFn[int, struct{}, string] {
			loads++
			return func(_ context.Context, n int, _ struct{}) (int, string) { return 0, "Done" }
		}, anda.End("Done")),
	)
	want := strings.Join([]string{
		"flowchart TD",
		"  __start(( )) --> n_count",
		`  n_count["count"]`,
		`  n_end["end"]`,
		`  n_count -->|"Again"| n_count`,
		`  n_count -->|"Finished"| n_end`,
		`  n_end -->|"Done"| __end`,
		`  __end((("END")))`,
		"",
	}, "\n")
	eq(t, g.Mermaid(anda.MermaidOptions{}), want)
	eq(t, loads, 0)
}

func TestMermaidEscapesNamesDisambiguatesIDsSupportsOptions(t *testing.T) {
	g := anda.MustGraph("a-b",
		anda.Node("a-b", tagLoader("x"), anda.On("Done", "a_b")),
		anda.Node("a_b", tagLoader("y"), anda.End("Done")),
	)
	out := g.Mermaid(anda.MermaidOptions{Direction: "LR", Title: `My "graph"`})
	for _, want := range []string{`title: "My #quot;graph#quot;"`, "flowchart LR", "n_a_b_2"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestMermaidMergesOutcomesWithSameTarget(t *testing.T) {
	g := anda.MustGraph("start",
		anda.Node("start", func() anda.NodeFn[[]string, struct{}, string] {
			return func(_ context.Context, s []string, _ struct{}) ([]string, string) { return s, "Empty" }
		},
			anda.On("Empty", "step"), anda.End("Bad"), anda.On("Valid", "step"),
			anda.End("Other"), anda.On("Retry", "start")),
		anda.Node("step", tagLoader("y"), anda.End("Done")),
	)
	want := strings.Join([]string{
		"flowchart TD",
		"  __start(( )) --> n_start",
		`  n_start["start"]`,
		`  n_step["step"]`,
		`  n_start -->|"Empty / Valid"| n_step`,
		`  n_start -->|"Bad / Other"| __end`,
		`  n_start -->|"Retry"| n_start`,
		`  n_step -->|"Done"| __end`,
		`  __end((("END")))`,
		"",
	}, "\n")
	eq(t, g.Mermaid(anda.MermaidOptions{}), want)
}

func TestMermaidOmitsEndNodeWhenNothingReachesIt(t *testing.T) {
	g := anda.MustGraph("a", anda.Node("a", tagLoader("x"), anda.On("Done", "a")))
	if strings.Contains(g.Mermaid(anda.MermaidOptions{}), "__end") {
		t.Fatal("unexpected __end")
	}
}

func TestDescribeReturnsDeclaredTopologyWithoutLoadingNodes(t *testing.T) {
	throwing := func() anda.NodeFn[int, struct{}, string] { panic("loaded") }
	g := anda.MustGraph("count",
		anda.Node("count", throwing, anda.On("Again", "count"), anda.On("Finished", "end")),
		anda.Node("end", throwing, anda.End("Done")),
	)
	eq(t, g.Describe(), anda.Description{
		Entry: "count",
		Nodes: []anda.DescribedNode{
			{Name: "count", On: []anda.Edge[string]{{Outcome: "Again", To: "count"}, {Outcome: "Finished", To: "end"}}},
			{Name: "end", On: []anda.Edge[string]{{Outcome: "Done", To: anda.END}}},
		},
	})
}

func TestDescribeResultIsACopy(t *testing.T) {
	g := anda.MustGraph("a", anda.Node("a", tagLoader("x"), anda.End("Done")))
	g.Describe().Nodes[0].On[0].To = "a"
	eq(t, g.Describe().Nodes[0].On[0].To, anda.END)
}

func TestValidateValidGraph(t *testing.T) {
	g := anda.MustGraph("a",
		anda.Node("a", parityLoader, anda.On("Even", "b"), anda.End("Odd")),
		anda.Node("b", tagLoader("x"), anda.End("Done")),
	)
	eq(t, len(g.Validate()), 0)
}

func TestValidateReportsUnreachableInDeclarationOrder(t *testing.T) {
	g := anda.MustGraph("a",
		anda.Node("a", tagLoader("x"), anda.End("Done")),
		anda.Node("z", tagLoader("y"), anda.End("Done")),
		anda.Node("m", tagLoader("y"), anda.On("Done", "z")),
	)
	eq(t, g.Validate(), []anda.Problem{{anda.Unreachable, "z"}, {anda.Unreachable, "m"}})
}

func TestValidateReportsNoPathToEndIncludingExitlessCycles(t *testing.T) {
	g := anda.MustGraph("a",
		anda.Node("a", parityLoader, anda.On("Even", "b"), anda.End("Odd")),
		anda.Node("b", tagLoader("x"), anda.On("Done", "c")),
		anda.Node("c", tagLoader("y"), anda.On("Done", "b")),
		anda.Node("self", tagLoader("z"), anda.On("Done", "self")),
	)
	eq(t, g.Validate(), []anda.Problem{
		{anda.NoPathToEnd, "b"},
		{anda.NoPathToEnd, "c"},
		{anda.Unreachable, "self"},
		{anda.NoPathToEnd, "self"},
	})
	eq(t, g.Validate(), g.Validate())
}
