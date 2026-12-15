package main

import (
	"fmt"
)

type i32 = int32
type User struct {
	Name string
	Age  i32
}

func (u User) UpdateVal(name string) {
	u.Name = name
}
func (u *User) UpdatePtr(name string) {
	(*u).Name = name
	u.Name = name
}
func main() {
	var l User = User{
		Name: "Lsyu",
		Age:  18,
	}
	l.UpdateVal("laisiyu")
	fmt.Printf("UpdateVal : %s\n", l.Name)
	l.UpdatePtr("LaiSiyu")
	fmt.Printf("UpdatePtr : %s\n", l.Name)
}
