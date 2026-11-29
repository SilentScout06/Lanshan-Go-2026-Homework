package main

import (
	"Source01/FastIO"
	"Source01/calc"
	"fmt"
)

func main() {
	fmt.Println("请输入含两个整数的四则运算")
	x, y, op := FastIO.ReExpr()
	calc := calc.CalcFactory(op)
	var ans int = calc(x, y)
	fmt.Printf("%d %s %d = %d\n", x, op, y, ans)
}
