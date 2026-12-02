package anda

// Description is the plain-data declared topology of a graph. An edge whose To
// is END ends the program. Nodes are listed in declaration order.
type Description struct {
	Entry string
	Nodes []DescribedNode
}

// DescribedNode is one node of a Description. On lists edges in declaration order.
type DescribedNode struct {
	Name string
	On   []Edge[string]
}

// ProblemKind classifies a structural problem found by Validate.
type ProblemKind string

const (
	// Unreachable: the node cannot be reached from the entry.
	Unreachable ProblemKind = "unreachable"
	// NoPathToEnd: no END is reachable from the node.
	NoPathToEnd ProblemKind = "noPathToEnd"
)

// Problem is a structural problem found by Validate.
type Problem struct {
	Kind ProblemKind
	Node string
}

// Validate checks a description structurally. Problems are ordered by node
// declaration order (Unreachable before NoPathToEnd for the same node); the
// result is empty when valid. Pure and deterministic.
func Validate(d Description) []Problem {
	forward := make(map[string][]string, len(d.Nodes))
	backward := make(map[string][]string, len(d.Nodes))
	for _, n := range d.Nodes {
		forward[n.Name] = nil
		backward[n.Name] = nil
	}
	var enders []string
	for _, n := range d.Nodes {
		ends := false
		for _, e := range n.On {
			if e.To == END {
				ends = true
			} else if _, ok := forward[e.To]; ok {
				forward[n.Name] = append(forward[n.Name], e.To)
				backward[e.To] = append(backward[e.To], n.Name)
			}
		}
		if ends {
			enders = append(enders, n.Name)
		}
	}

	reach := func(starts []string, edges map[string][]string) map[string]bool {
		seen := make(map[string]bool, len(starts))
		queue := append([]string(nil), starts...)
		for _, s := range starts {
			seen[s] = true
		}
		for len(queue) > 0 {
			head := queue[0]
			queue = queue[1:]
			for _, next := range edges[head] {
				if !seen[next] {
					seen[next] = true
					queue = append(queue, next)
				}
			}
		}
		return seen
	}

	reachable := reach([]string{d.Entry}, forward)
	canEnd := reach(enders, backward)

	var problems []Problem
	for _, n := range d.Nodes {
		if !reachable[n.Name] {
			problems = append(problems, Problem{Unreachable, n.Name})
		}
		if !canEnd[n.Name] {
			problems = append(problems, Problem{NoPathToEnd, n.Name})
		}
	}
	return problems
}
