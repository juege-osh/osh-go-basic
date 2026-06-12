package main

import "fmt"

func main() {
	var name string
	var score int

	fmt.Print("请输入姓名和分数，例如：小王 88：")
	// Scan 会从标准输入读取数据。这个 demo 适合手动运行，不适合无输入的自动测试。
	_, err := fmt.Scan(&name, &score)
	if err != nil {
		fmt.Println("输入格式不正确：", err)
		return
	}

	fmt.Printf("%s 的分数是 %d\n", name, score)
}
