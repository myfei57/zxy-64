package balance

type Balance struct {
	done bool
}

func New() *Balance {
	return &Balance{}
}
