package state

import "time"

type State int

const (
	Loading State = iota
	Idle
	Command
	Execute
	Downloading
	Installing
	Error
	Success
	Help
)

type StateMachine struct {
	current  State
	changed  time.Time
	escCount int
}

func New() *StateMachine {
	return &StateMachine{
		current:  Idle,
		escCount: 0,
	}
}

func (sm *StateMachine) Get() State {
	return sm.current
}

func (sm *StateMachine) Set(s State) {
	sm.current = s
	sm.changed = time.Now()
}

func (sm *StateMachine) GetChanged() time.Time {
	return sm.changed
}

func (sm *StateMachine) IncrementEsc() int {
	sm.escCount++
	return sm.escCount
}

func (sm *StateMachine) ResetEsc() {
	sm.escCount = 0
}

func (sm *StateMachine) GetEscCount() int {
	return sm.escCount
}

func (sm *StateMachine) Is(s State) bool {
	return sm.current == s
}

func (sm *StateMachine) IsAny(states ...State) bool {
	for _, s := range states {
		if sm.current == s {
			return true
		}
	}
	return false
}
