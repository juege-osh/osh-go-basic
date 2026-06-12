package main

import "fmt"

func main() {
	fmt.Println("开始")
	// defer 会在当前函数返回前执行，多个 defer 按后进先出的顺序执行。
	defer fmt.Println("最后执行：关闭资源")
	defer fmt.Println("倒数第二执行：记录日志")

	fmt.Println("处理中")
}
