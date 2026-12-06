// Package p is a small package for testing the index.
package p

// Answer is the answer. It never changes.
const Answer = 42

const (
	// Left and Right are sides.
	Left = iota
	Right
)

// Greet says hello. It is polite.
func Greet(name string) string { return "hi " + name }

// Box holds a value.
type Box struct{ V int }

// NewBox makes a Box.
func NewBox(v int) *Box { return &Box{v} }

// Double returns twice the value.
func (b *Box) Double() int { return b.V * 2 }

func (b *Box) secret() {}

// Stack lays out children in a column.
func Stack() *stack { return &stack{} }

type stack struct{ gap int }

// Gap sets the space between children.
func (s *stack) Gap(n int) *stack { s.gap = n; return s }

// Done ends the chain.
func (s *stack) Done() *last { return &last{} }

func (s *stack) hidden() {}

type last struct{}

// Close is reached only through stack.Done.
func (l *last) Close() {}

type unused struct{}

func (u unused) Exported() {}
