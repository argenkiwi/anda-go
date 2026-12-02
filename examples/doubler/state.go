package main

// State is the doubler's state. Shared nodes only see Current (through
// shared.Value); Original is doubler-only state.
type State struct{ Original, Current int64 }

func (s *State) Value() int64     { return s.Current }
func (s *State) SetValue(v int64) { s.Current = v }
