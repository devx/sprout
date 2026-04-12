package machine

import "fmt"

var transitions = map[State]map[State]struct{}{
	StateDiscovered: {
		StateEnlisted:      {},
		StateCommissioning: {},
	},
	StateEnlisted: {
		StateCommissioning: {},
		StateRetired:       {},
	},
	StateCommissioning: {
		StateReady:  {},
		StateFailed: {},
	},
	StateReady: {
		StateProvisioning: {},
		StateMaintenance:  {},
		StateRetired:      {},
	},
	StateProvisioning: {
		StateProvisioned: {},
		StateFailed:      {},
	},
	StateProvisioned: {
		StateMaintenance: {},
		StateReleasing:   {},
		StateFailed:      {},
	},
	StateMaintenance: {
		StateReady:        {},
		StateProvisioning: {},
		StateFailed:       {},
	},
	StateReleasing: {
		StateReady:   {},
		StateRetired: {},
		StateFailed:  {},
	},
	StateFailed: {
		StateCommissioning: {},
		StateProvisioning:  {},
		StateMaintenance:   {},
		StateRetired:       {},
	},
}

func CanTransition(from, to State) bool {
	if from == to {
		return true
	}
	next, ok := transitions[from]
	if !ok {
		return false
	}
	_, ok = next[to]
	return ok
}

func Transition(from, to State) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("invalid lifecycle transition %s -> %s", from, to)
	}
	return nil
}
