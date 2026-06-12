package main

import "fmt"

const school = "Go 基础训练营"

func main() {
	var name string = "小李"
	var age int
	age = 20

	// := 是短变量声明，只能在函数内部使用。
	score := 95
	level := "A"

	fmt.Println("学校：", school)
	fmt.Println("姓名：", name)
	fmt.Println("年龄：", age)
	fmt.Println("分数：", score)
	fmt.Println("等级：", level)
}
