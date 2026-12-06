# ImmyGo p API index

Generated from example.com/p by go generate ./skills. Do not edit. Details: go doc example.com/p <Name>

## Constants and variables

- `const Answer` — Answer is the answer.
- `const Left, Right` — Left and Right are sides.

## Functions

- `func Greet(name string) string` — Greet says hello.

## Types

### type Box

Box holds a value.

- `func NewBox(v int) *Box` — NewBox makes a Box.
- `func (b *Box) Double() int` — Double returns twice the value.

### type last

Unexported; reached through the API above.

- `func (l *last) Close()` — Close is reached only through stack.Done.

### type stack

Unexported; reached through the API above.

- `func Stack() *stack` — Stack lays out children in a column.
- `func (s *stack) Done() *last` — Done ends the chain.
- `func (s *stack) Gap(n int) *stack` — Gap sets the space between children.
