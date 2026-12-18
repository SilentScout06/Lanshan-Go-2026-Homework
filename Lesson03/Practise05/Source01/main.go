package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Contains("seafood", "foo")) //判断包含
	fmt.Println(strings.Contains("user login", "user"))

	fmt.Println(strings.HasPrefix("INFO", "IN")) //前缀
	fmt.Println(strings.HasPrefix("INFO", "FO"))

	fmt.Println(strings.HasSuffix("app.log", "log")) //后缀
	fmt.Println(strings.HasSuffix("app.log", "app"))

}
