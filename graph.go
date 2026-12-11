package anda

import (
	"context"
	"fmt"
	"sync"
)

// Edge routes one outcome of a node to another node, or to END.
type Edge[O ~string] struct {
	Outcome O
	// To is a node name, or END.
	To string
}

// On routes outcome to the node named to.
func On[O ~string](outcome O, to string) Edge[O] { return Edge[O]{Outcome: outcome, To: to} }

// End routes outcome to END.
func End[O ~string](outcome O) Edge[O] { return Edge[O]{Outcome: outcome, To: END} }

// NodeDef declares one node: its name, how to obtain it and where each
// outcome leads. Create with Node.
type NodeDef[S, E any] struct {
	name string
	load func() NodeFn[S, E, string]
	on   []Edge[string]
}

// Node declares a node. Outcomes are typed by O, so edges built with On/End
// must use the node's own outcome constants. Edges are kept in the order
// given, which is the order Mermaid renders them in.
//
// Go cannot check that every outcome of O is routed (the set of outcomes is
// not visible to the compiler), so a node returning an unrouted outcome is
// reported by Graph.Run as an error.
func Node[S, E any, O ~string](name string, load func() NodeFn[S, E, O], edges ...Edge[O]) NodeDef[S, E] {
	on := make([]Edge[string], len(edges))
	for i, e := range edges {
		on[i] = Edge[string]{Outcome: string(e.Outcome), To: e.To}
	}
	return NodeDef[S, E]{
		name: name,
		load: func() NodeFn[S, E, string] {
			fn := load()
			return func(ctx context.Context, state S, env E) (S, string) {
				next, outcome := fn(ctx, state, env)
				return next, string(outcome)
			}
		},
		on: on,
	}
}

type slot[S, E any] struct {
	name  string
	load  func() NodeFn[S, E, string]
	on    []Edge[string]
	route map[string]string

	// Memoised so the node is created once, on first use.
	once sync.Once
	fn   NodeFn[S, E, string]
}

// Graph is a built, runnable program. It is safe to Run concurrently provided
// the nodes themselves are.
type Graph[S, E any] struct {
	entry string
	slots []*slot[S, E]
	index map[string]*slot[S, E]
}

// NewGraph declares a graph. It returns a *BuildError if the entry or any edge
// target is not a declared node, or if names or outcomes are empty or repeated.
func NewGraph[S, E any](entry string, nodes ...NodeDef[S, E]) (*Graph[S, E], error) {
	g := &Graph[S, E]{entry: entry, index: make(map[string]*slot[S, E], len(nodes))}
	for _, def := range nodes {
		if def.name == END {
			return nil, buildErrorf("node name must not be empty")
		}
		if _, dup := g.index[def.name]; dup {
			return nil, buildErrorf("node '%s' is declared more than once", def.name)
		}
		s := &slot[S, E]{name: def.name, load: def.load, on: def.on, route: make(map[string]string, len(def.on))}
		for _, e := range def.on {
			if _, dup := s.route[e.Outcome]; dup {
				return nil, buildErrorf("outcome '%s' of node '%s' is routed more than once", e.Outcome, def.name)
			}
			s.route[e.Outcome] = e.To
		}
		g.slots = append(g.slots, s)
		g.index[def.name] = s
	}
	if _, ok := g.index[entry]; !ok {
		return nil, buildErrorf("graph entry '%s' is not a declared node", entry)
	}
	for _, s := range g.slots {
		for _, e := range s.on {
			if _, ok := g.index[e.To]; e.To != END && !ok {
				return nil, buildErrorf("outcome '%s' of node '%s' targets undeclared node '%s'", e.Outcome, s.name, e.To)
			}
		}
	}
	return g, nil
}

// MustGraph is like NewGraph but panics on a *BuildError. Use it for graphs
// declared statically in code.
func MustGraph[S, E any](entry string, nodes ...NodeDef[S, E]) *Graph[S, E] {
	g, err := NewGraph(entry, nodes...)
	if err != nil {
		panic(err)
	}
	return g
}

// Describe returns the declared topology as plain data. It uses only the entry
// and each node's edges, so no node is loaded or run. The result is a copy.
func (g *Graph[S, E]) Describe() Description {
	d := Description{Entry: g.entry, Nodes: make([]DescribedNode, len(g.slots))}
	for i, s := range g.slots {
		d.Nodes[i] = DescribedNode{Name: s.name, On: append([]Edge[string](nil), s.on...)}
	}
	return d
}

// Mermaid describes the graph as a Mermaid flowchart. No node is loaded or run.
func (g *Graph[S, E]) Mermaid(opts MermaidOptions) string { return RenderMermaid(g.Describe(), opts) }

// Validate returns structural problems in the declared topology; empty when valid.
func (g *Graph[S, E]) Validate() []Problem { return Validate(g.Describe()) }

// Cursor creates an initial Cursor at the graph's entry node.
func (g *Graph[S, E]) Cursor(input S) Cursor[S] { return Cursor[S]{Node: g.entry, State: input} }

func (g *Graph[S, E]) checkCursor(c Cursor[S]) (*slot[S, E], error) {
	s, ok := g.index[c.Node]
	if !ok {
		return nil, fmt.Errorf("unknown node '%s'", c.Node)
	}
	if c.Steps < 0 {
		return nil, fmt.Errorf("invalid cursor steps '%d'", c.Steps)
	}
	return s, nil
}

// Step executes a single node from c. Nodes are loaded lazily, the first time
// they are reached. It returns an error for an invalid cursor or an undeclared
// outcome; ctx is not consulted (Resume checks it between nodes).
func (g *Graph[S, E]) Step(ctx context.Context, c Cursor[S], env E) (StepResult[S], error) {
	s, err := g.checkCursor(c)
	if err != nil {
		return StepResult[S]{}, err
	}
	s.once.Do(func() { s.fn = s.load() })
	output, outcome := s.fn(ctx, c.State, env)
	steps := c.Steps + 1

	next, ok := s.route[outcome]
	if !ok {
		res := StepResult[S]{Done: true, Exit: Exit[S]{State: output, LastNode: c.Node, Outcome: outcome, Steps: steps}}
		return res, fmt.Errorf("node '%s' returned undeclared outcome '%s'", c.Node, outcome)
	}
	if next == END {
		return StepResult[S]{Done: true, Exit: Exit[S]{State: output, LastNode: c.Node, Outcome: outcome, Steps: steps}}, nil
	}
	return StepResult[S]{
		Cursor:   Cursor[S]{Node: next, State: output, Steps: steps},
		LastNode: c.Node,
		Outcome:  outcome,
	}, nil
}

// Resume runs from start until END or a cooperative pause (ctx cancelled,
// opts.MaxSteps reached, or opts.OnStep returning false), in which case the
// result is not Done and holds the cursor to continue from. Pausing is not an
// error; invalid cursors, undeclared outcomes and OnStep errors are.
func (g *Graph[S, E]) Resume(ctx context.Context, start Cursor[S], env E, opts ResumeOptions[S]) (ResumeResult[S], error) {
	if _, err := g.checkCursor(start); err != nil {
		return ResumeResult[S]{}, err
	}
	if opts.MaxSteps < 0 {
		return ResumeResult[S]{}, fmt.Errorf("MaxSteps must be non-negative, got %d", opts.MaxSteps)
	}
	cursor := start
	for executed := 0; ; executed++ {
		if ctx.Err() != nil || (opts.MaxSteps > 0 && executed >= opts.MaxSteps) {
			return ResumeResult[S]{Cursor: cursor}, nil
		}
		res, err := g.Step(ctx, cursor, env)
		if err != nil {
			return ResumeResult[S]{}, err
		}
		cont := true
		if opts.OnStep != nil {
			if cont, err = opts.OnStep(res); err != nil {
				return ResumeResult[S]{}, err
			}
		}
		if res.Done {
			return ResumeResult[S]{Done: true, Exit: res.Exit}, nil
		}
		cursor = res.Cursor
		if !cont {
			return ResumeResult[S]{Cursor: cursor}, nil
		}
	}
}

// Run executes from the entry node until an outcome routed to END. Nodes are
// loaded lazily, the first time they are reached.
//
// It returns an error if a node returns an undeclared outcome or ctx is
// cancelled between nodes; the Exit then holds the progress made so far.
func (g *Graph[S, E]) Run(ctx context.Context, input S, env E) (Exit[S], error) {
	cursor := g.Cursor(input)
	exit := Exit[S]{State: input}
	for {
		if err := ctx.Err(); err != nil {
			return exit, err
		}
		res, err := g.Step(ctx, cursor, env)
		if res.Done {
			return res.Exit, err
		}
		if err != nil {
			return exit, err
		}
		exit = Exit[S]{State: res.Cursor.State, LastNode: res.LastNode, Outcome: res.Outcome, Steps: res.Cursor.Steps}
		cursor = res.Cursor
	}
}
