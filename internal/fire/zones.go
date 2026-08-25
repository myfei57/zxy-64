package fire

type Zone struct {
	Name  string
	Temp  float64
	Smoke float64
}

func (z *Zone) Triggered(tempLimit, smokeLimit float64) bool {
	return z.Temp > tempLimit || z.Smoke > smokeLimit
}
