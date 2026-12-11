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

## Stepping and resuming

`Run` goes from the entry to `END` in one go. To survive interruptions, drive the graph a node at a time with a **cursor**: the next node, its input state and how many steps have run.

- `g.Cursor(input)` creates a cursor at the entry node.
- `g.Step(ctx, cursor, env)` runs one node and returns a `StepResult` (`Done` with `Exit`, or the next `Cursor`).
- `g.Resume(ctx, cursor, env, anda.ResumeOptions{...})` steps until `END`, or pauses cleanly (`Done == false`, with the cursor to continue from) when `ctx` is cancelled, `MaxSteps` nodes have run (`0` = unlimited), or `OnStep` returns `false`.

```go
res, err := g.Resume(ctx, saved, env, anda.ResumeOptions[State]{
	MaxSteps: 100,
	OnStep: func(r anda.StepResult[State]) (bool, error) {
		return true, store.Put(r) // persist r.Cursor, or clean up on r.Done
	},
})
```

Checkpoints happen only between completed nodes, so a crash mid-node replays that node (at least once): make side effects idempotent. If `OnStep` returns an error, `Resume` returns it even though the node ran. A cursor naming an unknown node or with negative `Steps` is rejected. A cursor is serialisable only if `S` is.

Differences from TS: `ctx` replaces `AbortSignal`; `MaxSteps == 0` means unlimited; Go loaders cannot fail, so there is no load-retry logic.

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

## Releases

Every pull request into `main` must carry exactly one label declaring its semver impact (checked by `.github/workflows/semver-label.yml`; see the PR template):

| Label | Effect on merge |
| --- | --- |
| `semver:patch` | `vX.Y.Z+1`, new release |
| `semver:minor` | `vX.Y+1.0`, new release |
| `semver:major` | `vX+1.0.0`, new release |
| `semver:none` | no tag, no release (docs, CI, tests) |

On merge, `.github/workflows/release.yml` runs `go vet` and `go test`, then `scripts/next-version.sh` derives the next version from the latest `vX.Y.Z` tag (the first release is `v0.1.0`), tags the merge commit and creates a GitHub Release with generated notes. Go modules are versioned by tag, so no version file is rewritten. A `semver:major` bump to `v2` is refused until the module path gains a `/v2` suffix.
