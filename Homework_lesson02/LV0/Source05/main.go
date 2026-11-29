// 接口 1
package main

import (
	"fmt"
)

type Speaker interface {
	Speak() string
}
type Dog struct {
	Name string
}
type Cat struct {
	Name string
}

func (d Dog) Speak() string {
	return d.Name + " says woof"
}
func (c Cat) Speak() string {
	return c.Name + " says meow"
}
func main() {
	var d Speaker = Dog{
		Name: "David",
	}
	var c Speaker = Cat{
		Name: "Cindy",
	}
	fmt.Println(c.Speak())
	fmt.Println(d.Speak())
}
