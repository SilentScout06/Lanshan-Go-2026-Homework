package main

import (
	"fmt"
	"strconv"
)

func main() {
	/*
		base：进制，2~36；传 0 表示根据前缀自动识别
		bitSize：位宽，可取 0、8、16、32、64；传 0 表示 int。
		转化为十进制
	*/
	num, err := strconv.ParseInt("1010", 2, 64)
	if err != nil {
		fmt.Println("转换失败", err)
	} else {
		fmt.Println(num)
	}
	fnum, err := strconv.ParseFloat("3.1415926", 64)
	if err != nil {
		fmt.Println("转换失败", err)
	} else {
		fmt.Println(fnum)
	}
}
