package main

import (
	"fmt"
	"strconv"
)

func main() {
	var str string
	fmt.Scan(&str)
	n, err := strconv.Atoi(str)
	if err != nil {
		fmt.Println("转换失败", err)
		/*
			abc
			转换失败 strconv.Atoi: parsing "abc": invalid syntax
		*/
	} else {
		fmt.Println(n)
	}

}
