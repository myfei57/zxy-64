package fire

type Stage string

const (
	StageIdle   Stage = "idle"
	StageDetect Stage = "detect"
	StageValve  Stage = "valve"
)

func (f *Fire) Stage() Stage {
	if f.valveOpen {
		return StageValve
	}
	if f.detected {
		return StageDetect
	}
	return StageIdle
}
