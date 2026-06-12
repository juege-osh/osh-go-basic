package main

import "fmt"

func main() {
	// 单行注释用于解释下一行代码为什么这样写。
	name := "小明"
	age := 18

	/*
		多行注释适合临时记录较长说明。
		真实项目里不要把已经废弃的大段代码长期留在注释中。
	*/
	fmt.Print("姓名：")
	fmt.Println(name)
	fmt.Printf("年龄：%d 岁\n", age)
}
