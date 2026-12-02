package anda

import (
	"fmt"
	"regexp"
	"strings"
)

// MermaidOptions configures RenderMermaid.
type MermaidOptions struct {
	// Direction is the layout direction: "TD" (default) or "LR".
	Direction string
	// Title is an optional diagram title (rendered via Mermaid frontmatter);
	// empty means no title.
	Title string
}

var nonIDChar = regexp.MustCompile(`[^A-Za-z0-9_]`)

func quote(text string) string {
	return `"` + strings.ReplaceAll(text, `"`, "#quot;") + `"`
}

// RenderMermaid renders a topology as a Mermaid flowchart. Pure and
// deterministic: node order is declaration order, edge order is outcome
// declaration order.
func RenderMermaid(d Description, opts MermaidOptions) string {
	direction := opts.Direction
	if direction == "" {
		direction = "TD"
	}

	// Always prefixed so names like "end" or "graph" never clash with Mermaid keywords.
	ids := make(map[string]string, len(d.Nodes))
	used := map[string]bool{"__start": true, "__end": true}
	for _, n := range d.Nodes {
		base := "n_" + nonIDChar.ReplaceAllString(n.Name, "_")
		id := base
		for i := 2; used[id]; i++ {
			id = fmt.Sprintf("%s_%d", base, i)
		}
		used[id] = true
		ids[n.Name] = id
	}

	var lines []string
	if opts.Title != "" {
		lines = append(lines, "---", "title: "+quote(opts.Title), "---")
	}
	lines = append(lines, "flowchart "+direction)
	lines = append(lines, "  __start(( )) --> "+ids[d.Entry])
	for _, n := range d.Nodes {
		lines = append(lines, fmt.Sprintf("  %s[%s]", ids[n.Name], quote(n.Name)))
	}

	reachesEnd := false
	for _, n := range d.Nodes {
		// Group outcomes by target, in order of first appearance of each target.
		var order []string
		groups := map[string][]string{}
		for _, e := range n.On {
			if _, seen := groups[e.To]; !seen {
				order = append(order, e.To)
			}
			groups[e.To] = append(groups[e.To], e.Outcome)
		}
		for _, to := range order {
			target := "__end"
			if to == END {
				reachesEnd = true
			} else {
				target = ids[to]
			}
			lines = append(lines, fmt.Sprintf("  %s -->|%s| %s", ids[n.Name], quote(strings.Join(groups[to], " / ")), target))
		}
	}
	if reachesEnd {
		lines = append(lines, "  __end(((\"END\")))")
	}
	return strings.Join(lines, "\n") + "\n"
}
