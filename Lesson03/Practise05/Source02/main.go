package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.TrimSpace("  Hello, World!  "))
	// 去首尾空白（空格、\t、\r、\n)

	fmt.Println(strings.Trim("!!!Hello, World!!!", "!"))
	// 去首尾出现的任意一个字符"Hello, World"

	fmt.Println(strings.TrimPrefix("!!!Hello, World!!!", "!"))
	// 去掉前缀,"!!Hello, World!!!"

	fmt.Println(strings.TrimSuffix("!!!Hello, World!!!", "!"))
	// 去掉后缀,"!!!Hello, World!!"

	fmt.Println(strings.TrimLeft("!!!Hello, World!!!", "!"))
	// 去掉左边的前缀,"Hello, World!!!"

	fmt.Println(strings.TrimRight("!!!Hello, World!!!", "!"))
	// 去掉右边的后缀,"!!!Hello, World"
}
