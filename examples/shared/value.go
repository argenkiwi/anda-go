// Package shared holds the ports, environments and nodes reused by the
// example programs.
package shared

// Value is a state capability: the program state has one integer value that
// shared nodes read and update.
//
// Shared nodes are generic over S Value rather than tied to one concrete
// state type, so each graph can keep extra state of its own (e.g. the
// doubler's Original) without the shared nodes knowing about it.
type Value interface {
	Value() int64
	SetValue(int64)
}
