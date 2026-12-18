package main
import (
	"fmt"
)
func divide(a,b float64) (float64, error){
	if b == 0{
		return 0,
		  fmt.Errorf("不能将 %f 除以 0",a)
	}
	return a/b,nil
}
func main(){
	var a,b float64
	fmt.Print("请输入两个数字：")
	fmt.Scanln(&a,&b)
	res,err := divide(a,b)
	if err != nil{
		fmt.Println(err)
	}else{
		fmt.Printf("%f / %f = %.10f\n",a,b,res)
	}
}
