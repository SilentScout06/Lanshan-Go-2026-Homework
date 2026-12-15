package main

import (
	"fmt"
)

type i32 = int32

func modifyValue(v i32) {
	// 值传递
	v *= 2
}
func modifyPointer(v *i32) {
	// 地址传递
	*v *= 2
	// *v，表示取出指针指向的值
}
func main() {
	var v i32
	fmt.Scan(&v)
	modifyValue(v)
	fmt.Printf("modifyValue : %d\n", v)
	modifyPointer(&v)
	fmt.Printf("modifyPointer : %d\n", v)
}
