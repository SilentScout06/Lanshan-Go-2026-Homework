package main

import (
	"fmt"
	"strings"
)

func main() {
	str := "  a b  c   "
	// Fields: 按空白切分，并丢弃空字段
	fmt.Println(strings.Fields(str))
	// Split: 按指定字符切分
	// fmt.Println(strings.Split(str, " "))
}
