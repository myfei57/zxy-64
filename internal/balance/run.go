package balance

func (b *Balance) Run() {
	b.done = true
}

func (b *Balance) Done() bool {
	return b.done
}

func (b *Balance) Reset() {
	b.done = false
}
