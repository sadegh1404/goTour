package main

import "fmt"

func Map[T, U any](inputs []T, f func(T) U) []U {

	results := make([]U, len(inputs))
	for c, i := range inputs {
		results[c] = f(i)
	}
	return results
}

func Filter[T any](s []T, f func(T) bool) []T {

	results := make([]T, 0, len(s))
	for _, i := range s {
		if f(i) {
			results = append(results, i)
		}
	}
	return results
}

func Reduce[T, A any](s []T, init A, f func(T, A) A) A {
	var result A = init

	for _, i := range s {
		result = f(i, result)
	}

	return result
}

func longerThanThree(s string) bool {
	return len(s) > 3

}

func length(s string) int {
	return len(s)
}

func sumLength(s int, l int) int {
	return s + l
}

func main() {
	inputs := []string{"go", "kafka", "k8s", "elasticsearch"}
	inputs = Filter(inputs, longerThanThree)
	fmt.Println(inputs)
	maps := Map(inputs, length)
	fmt.Println(maps)
	reduces := Reduce(maps, 0, sumLength)
	fmt.Println(reduces)

}
