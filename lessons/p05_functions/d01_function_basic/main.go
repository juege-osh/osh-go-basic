package main

import "fmt"

func main() {
	result := add(10, 20)
	fmt.Println("相加结果：", result)

	message := buildMessage("小王", 88)
	fmt.Println(message)
}

func add(a int, b int) int {
	// 适合 Step Into：从 main 进入这里，看参数 a、b 的值。
	return a + b
}

func buildMessage(name string, score int) string {
	return fmt.Sprintf("%s 的分数是 %d", name, score)
}
