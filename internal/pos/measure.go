package pos

type Encoder struct {
	base int
	step int
}

func NewEncoder(base, step int) *Encoder {
	if step <= 0 {
		step = 1
	}
	return &Encoder{base: base, step: step}
}

func (e *Encoder) Read(raw int) int {
	return e.base + raw*e.step
}

func (e *Encoder) Offset(raw int) int {
	return raw * e.step
}

func (e *Encoder) Adjust(offset int) int {
	return e.base + offset
}
