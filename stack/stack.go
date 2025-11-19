package stack

// Stack rappresenta uno stack LIFO generico.
// Lo zero value (Stack[T]{}) è valido e rappresenta uno stack vuoto.
type Stack[T any] struct {
	data []T
}

// New restituisce un nuovo stack vuoto.
// È opzionale, puoi anche usare semplicemente var s Stack[T].
func New[T any]() Stack[T] {
	return Stack[T]{data: make([]T, 0)}
}

// Push aggiunge un elemento in cima allo stack.
func (s *Stack[T]) Push(v T) {
	s.data = append(s.data, v)
}

// Pop rimuove e restituisce l'elemento in cima allo stack.
// Il secondo valore restituito è false se lo stack è vuoto.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T

	if _, ok := s.Peek(); !ok {
		return zero, false
	}

	lastIndex := len(s.data) - 1
	v := s.data[lastIndex]

	// Evita di tenere referenze inutili in memoria
	s.data[lastIndex] = zero
	s.data = s.data[:lastIndex]

	return v, true
}

// Peek restituisce l'elemento in cima allo stack senza rimuoverlo.
// Il secondo valore è false se lo stack è vuoto.
func (s *Stack[T]) Peek() (T, bool) {
	var zero T

	if len(s.data) == 0 {
		return zero, false
	}

	return s.data[len(s.data)-1], true
}

// Len restituisce il numero di elementi nello stack.
func (s *Stack[T]) Len() int {
	return len(s.data)
}

// IsEmpty restituisce true se lo stack è vuoto.
func (s *Stack[T]) IsEmpty() bool {
	return len(s.data) == 0
}
