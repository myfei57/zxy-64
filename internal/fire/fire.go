package fire

type Fire struct {
	valveOpen bool
	detected  bool
}

func New() *Fire {
	return &Fire{}
}

func (f *Fire) Detected() bool {
	return f.detected
}

func (f *Fire) SetDetected(value bool) {
	f.detected = value
}
