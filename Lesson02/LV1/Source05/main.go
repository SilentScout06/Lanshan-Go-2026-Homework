package main

import (
	"fmt"
)

type grade byte // uint8
type i32 = int32
type Person struct {
	Name string
	Age  i32
}
type Citizen struct {
	Name         string
	Native_place string
}
type Student struct {
	Person
	Grade grade
	Citizen
}
type Teacher struct {
	Person
	Subject string
	Citizen
}

func main() {
	lsyu := Student{
		Person: Person{
			Name: "Lsyu",
			Age:  18,
		},
		// Grade: grade('A'),
		Grade: grade('A'),
		Citizen: Citizen{
			Name:         "LaiSiyu",
			Native_place: "Guangdong",
		},
	}
	zhangsan := Teacher{
		Person: Person{},
		Citizen: Citizen{
			Name:         "ZhangSan",
			Native_place: "Chongqing",
		},
		Subject: "Math",
	}
	fmt.Printf("%+v\n", lsyu)
	fmt.Printf("%+v\n", zhangsan)
}
