package main

import "fmt"

func main() {
	name := "小赵"
	score := 91.5

	line := fmt.Sprintf("%s 的分数是 %.1f", name, score)
	fmt.Println(line)

	// %T 可以打印变量类型，调试基础语法时很有用。
	fmt.Printf("name 的类型：%T\n", name)
	fmt.Printf("score 的类型：%T\n", score)
}
