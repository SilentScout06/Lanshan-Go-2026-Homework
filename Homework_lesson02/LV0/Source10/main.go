// 泛型
package main

import (
	"fmt"
)

// 泛型函数
type myType interface {
	~int | ~int32 | ~int64 | ~float32
	/*
		~ 代表支持衍生类型(自定义类型)，
		比如type Myint int
	*/
}

// func Max[T int32 | float32](a, b T) T
func Max[T myType](a, b T) T {
	if a > b {
		return a
	} else {
		return b
	}
}

// 泛型结构体
type List[T any] struct {
	data []T
}

type Map[K comparable, V any] struct {
	hashMap map[K]V
}

// 泛型方法
type Astruct[K comparable, V any] struct {
	hashMap map[K]V
}

func NewAstruct[K comparable, V any]() *Astruct[K, V] {
	return &Astruct[K, V]{
		make(map[K]V),
	}
}
func (a *Astruct[K, V]) Get(Key K) V {
	return a.hashMap[Key]
}
func (a *Astruct[K, V]) Set(Key K, value V) {
	a.hashMap[Key] = value
}
func main() {
	var a, b int32
	fmt.Println("请输入两个数字")
	fmt.Scan(&a, &b)
	fmt.Println(Max[int32](a, b), "\n")
	/**/
	ls := List[int32]{
		data: []int32{1, 2, 3},
	}
	fmt.Printf("%+v\n", ls)
	fmt.Printf("%#v\n\n", ls)
}
