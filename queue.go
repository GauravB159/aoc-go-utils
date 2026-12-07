package aocutils

type Queue[T any] []T

func (s *Queue[T]) Push(value T) {
	*s = append(*s, value)
}

func (s *Queue[T]) Pop() (T, bool) {
	if len(*s) == 0 {
		var zero T
		return zero, true
	}
	element := (*s)[0]
	*s = (*s)[1:]
	return element, false
}

func (s *Queue[T]) Peek() (T, bool) {
	if len(*s) == 0 {
		var zero T
		return zero, true
	}
	element := (*s)[0]
	return element, false
}

func (s *Queue[T]) IsEmpty() bool {
	return len(*s) == 0
}
