package main

import (
	"fmt"
	"strconv"
)

func main() {
	b := []byte("number:")
	b = strconv.AppendInt(b, 123, 10)
	fmt.Println(string(b))
	/*
		AppendInt，它实际上等价于
		append(dst, FormatInt(I, base)...)
	*/
}
