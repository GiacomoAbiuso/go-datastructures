package NodeStack

// NodeStack rappresenta uno stack LIFO generico basato su nodi.
type NodeStack[T any] struct {
	top  *Node[T]
	size int
}

// New restituisce un nuovo stack vuoto.
// È opzionale, puoi anche usare semplicemente var s NodeStack[T].
func New[T any]() NodeStack[T] {
	return NodeStack[T]{top: nil, size: 0}
}

// Push aggiunge un elemento in cima allo stack.
func (s *NodeStack[T]) Push(v T) {
	newNode := &Node[T]{value: v, next: s.top}
	s.top = newNode
	s.size++
}

// Pop rimuove e restituisce l'elemento in cima allo stack.
// Il secondo valore restituito è false se lo stack è vuoto.
func (s *NodeStack[T]) Pop() (T, bool) {
	var zero T
	if s.IsEmpty() {
		return zero, false
	}
	v := s.top.value
	s.top = s.top.next
	s.size--
	return v, true
}

// Peek restituisce l'elemento in cima allo stack senza rimuoverlo.
// Il secondo valore è false se lo stack è vuoto.
func (s *NodeStack[T]) Peek() (T, bool) {
	var zero T
	if s.IsEmpty() {
		return zero, false
	}
	return s.top.value, true
}

// Len restituisce il numero di elementi nello stack.
func (s *NodeStack[T]) Len() int {
	return s.size
}

// IsEmpty restituisce true se lo stack è vuoto.
func (s *NodeStack[T]) IsEmpty() bool {
	return s.size == 0
}
