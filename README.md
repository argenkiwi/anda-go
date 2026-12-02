# anda-go

> Programs as graphs: atomic nodes connected declaratively by their outcomes.

A Go port of [anda-ts](../anda-ts), itself a port of [anda](https://github.com/argenkiwi/anda).

- A **node** (`anda.NodeFn`) is an atomic unit of domain logic: it takes a state and returns a state plus an *outcome*.
- Each node type declares its own outcome type (a `~string` type with constants, e.g. `StartEmpty`).
- `anda.NewGraph` / `anda.MustGraph` declare the graph from an entry name and an ordered list of `anda.Node(name, loader, edges...)`. Each edge routes one outcome to a node name or `anda.END`.
- Nodes are created lazily by a loader, once, the first time they are reached.
- A program ends when a node produces an outcome routed to `END`.
- All nodes in a graph share one state type `S` and one environment type `E`.

## Example

```go
inc := func() anda.NodeFn[int, struct{}, string] {
	return func(_ context.Context, n int, _ struct{}) (int, string) {
		if n+1 < 3 {
			return n + 1, "Again"
		}
		return n + 1, "Done"
	}
}

g := anda.MustGraph("inc",
	anda.Node("inc", inc, anda.On("Again", "inc"), anda.End("Done")),
)

exit, err := g.Run(context.Background(), 0, struct{}{})
fmt.Println(exit.State, exit.Outcome, err) // 3 Done <nil>
```

## Differences from the TypeScript version

- **Exhaustiveness is checked at run time, not compile time.** Go can't see a node's outcome set, so a node returning an unrouted outcome makes `Run` return an error (as the TS runtime check does). Typed outcomes still catch typos: `anda.On(shared.StartEmpty, ...)` only accepts the node's own outcome type. `NewGraph` returns a `*anda.BuildError` for an unknown entry/target, duplicate node or outcome, or empty name.
- **`END` is `""`**, so node names must be non-empty. Edges are an ordered list (not a record) to keep declaration order for Mermaid output.
- **Synchronous nodes with `context.Context`.** No promises: `Run(ctx, state, env)` is a plain loop; `ctx` cancels between nodes and `Clock.Sleep` honours it.
- **State capabilities are interfaces**: `shared.Value` is `Value() int64` / `SetValue(int64)`, replacing TS getters/setters. Example states are pointers.
- **Integers are `int64`**, so overflow is checked against `math.MaxInt64` rather than `Number.MAX_SAFE_INTEGER`.
- `MermaidOptions.Title == ""` means no title.

## Visualising, describing and validating

```go
fmt.Print(g.Mermaid(anda.MermaidOptions{Direction: "LR"})) // paste into https://mermaid.live
d := g.Describe()                                            // plain data, no node is loaded
problems := g.Validate()                                     // anda.Unreachable / anda.NoPathToEnd
```

## Run example programs

```sh
go test ./...
go run ./examples/counter
go run ./examples/countdown
go run ./examples/doubler
```

Program specs are in [`specs/`](specs).
