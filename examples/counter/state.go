package main

// State is shared by every node of the counter program. It satisfies
// shared.Value through Count.
type State struct{ Count int64 }

func (s *State) Value() int64     { return s.Count }
func (s *State) SetValue(v int64) { s.Count = v }
