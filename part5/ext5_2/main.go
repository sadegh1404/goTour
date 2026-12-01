package main

import "fmt"

func Index[T comparable](s []T, x T) int {

	for c, i := range s {
		if i == x {
			return c
		}
	}
	return -1
}

func Contain[T comparable](s []T, x T) bool {
	return Index(s, x) != -1
}

func main() {
	fmt.Println(Index([]string{"a", "b", "c"}, "C"))
	fmt.Println(Contain([]string{"a", "b", "c"}, "C"))
	fmt.Println(Contain([]string{"a", "b", "c"}, "b"))
	// mt.Println(Index([][]int{{1}, {2}}, []int{2})) // []int does not satisfy comparable
}
