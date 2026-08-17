package catalog

type Activity struct {
	resolutions int
}

func (a *Activity) RecordResolution() {
	a.resolutions++
}

func (a *Activity) Resolutions() int {
	return a.resolutions
}
