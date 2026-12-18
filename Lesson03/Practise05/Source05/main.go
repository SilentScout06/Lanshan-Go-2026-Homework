package main

import (
	"fmt"
	"strings"
)

func main() {
	str := "a,b,c,d,e"
	fmt.Println(strings.Replace(str, ",", "-", 1))
	// a_b,c
	fmt.Println(strings.Replace(str, ",", "-", -1))
	// a-b-c
	fmt.Println(strings.ReplaceAll(str, ",", "-"))
	// a-b-c
}
