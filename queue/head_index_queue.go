package queue

type Queue[T any] struct {
	buf  []T
	head int
}

func (q *Queue[T]) Len() int {
	return len(q.buf) - q.head
}

func (q *Queue[T]) Enqueue(v T) {
	q.buf = append(q.buf, v)
}

func (q *Queue[T]) Top() (x T, ok bool) {
	if q.head >= len(q.buf) {
		return
	}
	x = q.buf[q.head]
	ok = true
	return
}

func (q *Queue[T]) Dequeue() (x T, ok bool) {
	x, ok = q.Top()
	if !ok {
		return
	}
	q.head += 1

	// optional compaction
	q_len := q.Len()
	if q.head > 64 && q.head*2 >= len(q.buf) {
		compact_buf := q.buf[:q_len]
		copy(compact_buf, q.buf[q.head:])
		q.head = 0
		q.buf = compact_buf
	}
	return
}
