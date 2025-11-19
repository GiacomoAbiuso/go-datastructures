package queue

type Queue[T any] struct {
	head *Node[T]
	tail *Node[T]
}

// New restituisce una nuova coda vuota.
// È opzionale, puoi anche usare semplicemente var q Queue[T].
func New[T any]() Queue[T] {
	return Queue[T]{head: nil, tail: nil}
}

// Enqueue aggiunge un elemento alla fine della coda.
// Se la coda è vuota, l'elemento diventa la testa e la coda.
func (q *Queue[T]) Enqueue(v T) {
	newNode := &Node[T]{value: v, next: nil}
	if q.IsEmpty() {
		q.head = newNode
		q.tail = newNode
		return
	}

	if q.head == q.tail {
		q.head.next = newNode
		q.tail = newNode
		return
	}

	q.tail.next = newNode
	q.tail = newNode
}

// Dequeue rimuove e restituisce l'elemento in testa alla coda.
// Il secondo valore restituito è false se la coda è vuota.
func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if q.IsEmpty() {
		return zero, false
	}

	v := q.head.value
	q.head = q.head.next
	if q.head == nil {
		q.tail = nil
	}
	return v, true
}

// IsEmpty restituisce true se la coda è vuota.
func (q *Queue[T]) IsEmpty() bool {
	return q.head == nil
}

// Peek restituisce l'elemento in testa alla coda senza rimuoverlo.
// Il secondo valore è false se la coda è vuota.
func (q *Queue[T]) Peek() (T, bool) {
	var zero T
	if q.IsEmpty() {
		return zero, false
	}
	return q.head.value, true
}

// Len restituisce il numero di elementi nella coda.
func (q *Queue[T]) Len() int {
	count := 0
	current := q.head
	for current != nil {
		count++
		current = current.next
	}
	return count
}

// Clear rimuove tutti gli elementi dalla coda.
func (q *Queue[T]) Clear() {
	q.head = nil
	q.tail = nil
}
