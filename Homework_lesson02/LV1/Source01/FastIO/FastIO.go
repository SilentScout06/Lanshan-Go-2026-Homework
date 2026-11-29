package FastIO

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func Getchar() byte {
	re := bufio.NewReader(os.Stdin)
	for {
		b, err := re.ReadByte()
		if err == io.EOF {
			return 0
		}
		if err != nil {
			fmt.Println("读取错误")
			return 0
		}
		return b
	}
}
func Putchar(ch byte) {
	wr := bufio.NewWriter(os.Stdout)
	defer wr.Flush()

	wr.WriteByte(ch)
}

type Integar interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func Re[T Integar]() T {
	var a int64 = 0
	var f bool = true
	ch := Getchar()
	for ; ch != '-' && (ch < '0' || ch > '9'); ch = Getchar() {
	}
	if ch == '-' {
		f = false
		ch = Getchar()
	}
	for ; ch >= '0' && ch <= '9'; ch = Getchar() {
		a = (a << 3) + (a << 1) + (int64(ch) ^ 48)
	}
	if f {
		return T(a)
	}
	return T(-a)
}
func Wr[T Integar](n T) {
	var top int8 = 0
	var a [50]byte
	var u int64 = int64(n)
	if u < 0 {
		Putchar('-')
		u = -u
	}
	a[top] = byte(u%10) ^ 48
	top++
	u /= 10
	for u > 0 {
		a[top] = byte((u % 10) ^ 48)
		top++
		u /= 10
	}
	for ; top > 0; top-- {
		Putchar(byte(a[top]))
	}
}
func ReExpr() (int, int, string) {
	var x, y int
	var expr, op string
	fmt.Scan(&x, &expr)
	/*
		fmt.Print(x, ",", expr, "\n")
	*/
	for i, ch := range expr {
		// fmt.Println(i, " , ", string(ch))
		if ch == '+' || ch == '-' || ch == '*' || ch == '/' {
			op += string(expr[i])
		} else if ch >= '0' && ch <= '9' {
			y = (y << 3) + (y << 1) + int(ch^48)
		} else {
			continue
		}
	}
	return x, y, op
}
