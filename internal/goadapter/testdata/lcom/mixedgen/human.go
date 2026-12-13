package mixedgen

// S is a hand-written type with two cohesive methods.
type S struct {
	x int //nolint:unused
}

// A accesses x.
func (s *S) A() int {
	return s.x
}

// B also accesses x, so A-B are in one component.
func (s *S) B() int {
	return s.x + 1
}
