package main

import (
	"fmt"
)

type myType interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~int
}

type kq[T myType] struct {
	data T
}

func (k *kq[T]) Eat(foodName string, foodNumber T) {
	fmt.Printf("我吃了%d个%s\n", foodNumber, foodName)
}
func Kq_Eat[T myType](_ kq[T], foodName string, foodNumber T) {
	fmt.Printf("我吃了%d个%s\n", foodNumber, foodName)
}
func main() {
	var x kq[int32] = kq[int32]{
		data: 4,
	}
	x.Eat("Apple", 3)
	x.Eat("Apple", 4)
}
