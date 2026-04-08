package util

type Stack[T any] []T

func (s *Stack[T]) Empty() bool {
	return len(*s) == 0
}

func (s *Stack[T]) Push(elem T) {
	*s = append(*s, elem)
}

func (s *Stack[T]) Peek() T {
	topIdx := len(*s) - 1
	return (*s)[topIdx]
}

func (s *Stack[T]) Pop() T {
	topIdx := len(*s) - 1
	top := (*s)[topIdx]
	*s = (*s)[:topIdx]
	return top
}
