package main

import "fmt"

type Stack[T any] struct {
	items []T
}

func main() {
	stack := Stack[string]{}
	// Stack[string] 表示这个栈只能放 string。
	stack.Push("Go")
	stack.Push("泛型")

	value, ok := stack.Pop()
	fmt.Println(value, ok)
	fmt.Println(stack)
}

func (s *Stack[T]) Push(value T) {
	s.items = append(s.items, value)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		// 空栈没有值可取，返回 T 的零值和 false。
		return zero, false
	}

	lastIndex := len(s.items) - 1
	value := s.items[lastIndex]
	s.items = s.items[:lastIndex]
	return value, true
}
