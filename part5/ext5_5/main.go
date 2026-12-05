package main

import "fmt"

// Let's describe stack
// it's a datastructure that Last In is First out element
// So it has an elment and a list of others .

type Stack[T any] struct {
	values []T
}

func (s *Stack[T]) Push(v T) bool {
	s.values = append(s.values, v)
	return true
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.values) == 0 {
		var zero T
		return zero, false
	}
	value := s.values[len(s.values)-1]
	s.values = s.values[:len(s.values)-1]
	return value, true
}

func (s *Stack[T]) Peek() (T, bool) {
	if len(s.values) == 0 {
		var zero T
		return zero, false
	}
	return s.values[len(s.values)-1], true
}

func (s *Stack[T]) Len() int {
	return len(s.values)
}

func balance(s string) bool {
	stack := Stack[rune]{}
	for _, c := range s {
		switch c {
		case '[':
			stack.Push(c)
		case '{':
			stack.Push(c)
		case '(':
			stack.Push(c)
		case ']':
			if v, _ := stack.Pop(); v != '[' {
				return false
			}
		case '}':
			if v, _ := stack.Pop(); v != '{' {
				return false
			}
		case ')':
			if v, _ := stack.Pop(); v != '(' {
				return false
			}
		default:
			stack.Push(c)
		}
	}
	return stack.Len() == 0
}

func main() {
	fmt.Println(balance("{{([([]))}}"))
}
