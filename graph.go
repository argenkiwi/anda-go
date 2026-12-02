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

// Run executes from the entry node until an outcome routed to END. Nodes are
// loaded lazily, the first time they are reached.
//
// It returns an error if a node returns an undeclared outcome or ctx is
// cancelled between nodes; the Exit then holds the progress made so far.
func (g *Graph[S, E]) Run(ctx context.Context, input S, env E) (Exit[S], error) {
	state := input
	exit := Exit[S]{State: state}
	current := g.entry

	for {
		if err := ctx.Err(); err != nil {
			return exit, err
		}
		s := g.index[current]
		s.once.Do(func() { s.fn = s.load() })
		output, outcome := s.fn(ctx, state, env)
		exit = Exit[S]{State: output, LastNode: current, Outcome: outcome, Steps: exit.Steps + 1}

		next, ok := s.route[outcome]
		if !ok {
			return exit, fmt.Errorf("node '%s' returned undeclared outcome '%s'", current, outcome)
		}
		if next == END {
			return exit, nil
		}
		state, current = output, next
	}
}
