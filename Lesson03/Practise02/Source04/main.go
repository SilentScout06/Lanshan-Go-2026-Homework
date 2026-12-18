package main

import (
	"fmt"
	"os"
)

func main() {
	fstdin,errin:=os.Open("data.in")
	fstdout,errout:=os.Create("data.out")
	if errin!=nil{
		fmt.Println("文件打开失败", errin)
		return
	}
	if errout!=nil{
		fmt.Println("文件创建失败", errout)
		return
	}
	defer fstdin.Close()
	defer fstdout.Close()

	var name string
	var age int

	for {
		_,err:=fmt.Fscanf(fstdin,"%s %d\n",&name,&age)
		if err!=nil{
			break
		}
		fmt.Fprintf(fstdout,"姓名: %-10s 年龄: %-3d\n",name,age)
	}
}
