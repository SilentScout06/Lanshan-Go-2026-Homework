package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Split("a,b,c", ","))
	// 字符串按指定分隔符分割成切片,["a" "b" "c"]
	fmt.Println(strings.SplitN("a,b,c", ",", 2))
	// n` 表示最多切几段 ["a" "b,c"]
}
