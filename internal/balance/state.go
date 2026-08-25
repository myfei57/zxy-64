package balance

type State string

const (
	StateIdle      State = "idle"
	StateBalancing State = "balancing"
	StateDone      State = "done"
)

func (b *Balance) State() State {
	if b.done {
		return StateDone
	}
	return StateIdle
}

func (b *Balance) Elapsed(steps, total int) int {
	if total <= 0 {
		return 0
	}
	if steps > total {
		steps = total
	}
	return steps
}
