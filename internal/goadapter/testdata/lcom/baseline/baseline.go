package baseline

// S is a hand-written type with cohesive methods and no generated header.
type S struct {
	x int //nolint:unused
}

// Get returns x.
func (s *S) Get() int {
	return s.x
}

// Set assigns x.
func (s *S) Set(v int) {
	s.x = v
}

// Inc increments x.
func (s *S) Inc() {
	s.x++
}
