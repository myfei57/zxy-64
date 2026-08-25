package ns

type Namespace struct {
	ID   string
	Name string
}

func New(id, name string) *Namespace {
	return &Namespace{ID: id, Name: name}
}

func (n *Namespace) Key() string {
	return n.ID
}
