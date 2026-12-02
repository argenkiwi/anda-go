package main

// State is shared by every node of the countdown program. It satisfies
// shared.Value through Remaining.
type State struct{ Remaining int64 }

func (s *State) Value() int64     { return s.Remaining }
func (s *State) SetValue(v int64) { s.Remaining = v }
