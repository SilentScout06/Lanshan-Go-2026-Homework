package main

import (
	"fmt"
	"strconv"
)

func main() {
	num := 3.14159
	str := strconv.FormatFloat(num, 'f', 2, 64)
	/*
		值,格式（`'f'` 定点、`'e'` 科学计数、`'g'` 自动）、
		小数位数（`-1` 表示用最少位数完整表示）、位宽。
	*/
	fmt.Println(str)
	fmt.Println(strconv.Itoa(200))
	fmt.Println(strconv.FormatInt(255, 16))

}
