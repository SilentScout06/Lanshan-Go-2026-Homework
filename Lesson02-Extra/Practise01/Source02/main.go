package main

import (
	"fmt"
)

type Dog struct {
	Type string
	Name string
	Age  int8
}

func NewDog(n string, a int8) Dog {
	return Dog{
		Type: "Dog",
		Age:  a,
		Name: n,
	}
}
func NewDogPtr(n string, a int8) *Dog {
	return &Dog{
		Type: "Dog",
		Age:  a,
		Name: n,
	}
}
func main() {
	dog_val := NewDog("A", 1) //值类型
	dog_ptr := NewDogPtr("B", 2)
	fmt.Printf("%+v\n%+v\n", dog_val, dog_ptr)
}
