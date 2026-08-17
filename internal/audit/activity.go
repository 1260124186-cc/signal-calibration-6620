package audit

type Activity struct {
	completions int
}

func (a *Activity) RecordCompletion() {
	a.completions++
}

func (a *Activity) Completions() int {
	return a.completions
}
