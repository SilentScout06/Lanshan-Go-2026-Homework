package main

import (
	"fmt"
)

type Animal struct {
	Type string
	Age  int8
}
type Speaker interface {
	Speak() string
}
type Dog struct {
	Animal
	Name string
}

func (self Dog) Speak() string {
	/*
		(self Dog)中的self为接收者的变量名，
	*/
	return "woof"
}
func NewDog(n string, a int8) Dog {
	return Dog{
		Animal: Animal{
			Type: "Dog",
			Age:  a,
		},
		Name: n,
	}
}
func main() {
	dog_val := NewDog("A", 1) //值类型
	dog_ptr := &Dog{}         //指针类型
	fmt.Println(dog_val.Speak())
	_ = dog_ptr
}
