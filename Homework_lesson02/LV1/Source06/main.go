package main

import (
	"fmt"
)

type integar interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}
type numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func Add[T numeric | ~string](a, b T) T {
	return a + b
}
func main() {
	var s1 string = "hello,"
	var s2 string = " world"
	fmt.Println(Add(s1, s2), Add(1.2, 4))
}
