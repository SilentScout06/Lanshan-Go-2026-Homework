package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Index("app.log", "."))
	fmt.Println(strings.LastIndex("a.b.c", "."))
}
