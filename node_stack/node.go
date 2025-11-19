package NodeStack

// Node rappresenta un nodo con valore generico e puntamento al nodo successivo.
type Node[T any] struct {
	value T
	next  *Node[T]
}
