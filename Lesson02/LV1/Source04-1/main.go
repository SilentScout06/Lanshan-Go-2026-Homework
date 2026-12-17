package main

import (
	"fmt"
)

type Animals interface {
	Speak() string
	Nickname() string
	// Kind() string
}
type Dogs struct {
	name  string
	sound string
}

func (d *Dogs) Speak() string {
	return "Dog says " + d.sound
}
func (d *Dogs) Nickname() string {
	return "My dog's name is " + d.name
}

type Cats struct {
	name  string
	sound string
}

func (c *Cats) Speak() string {
	return "Cat says " + c.sound
}
func (c *Cats) Nickname() string {
	return "My cat's name is " + c.name
}

func Show(animal []Animals) {
	for i, d := range animal {
		_ = i
		fmt.Print("My animal:\n")
		fmt.Println("\t", d.Speak())
		fmt.Println("\t", d.Nickname())
	}
}
func NewDog(n string) *Dogs {
	return &Dogs{
		name:  n,
		sound: "woof",
	}
}
func NewCat(n string) *Cats {
	return &Cats{
		name:  n,
		sound: "meow",
	}
}
func main() {
	animals := []Animals{
		NewDog("David"),
		NewCat("Cindy"),
	}
	Show(animals)
}
