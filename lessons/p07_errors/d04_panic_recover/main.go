package main

import "fmt"

func main() {
	fmt.Println("开始")
	safeRun()
	fmt.Println("结束")
}

func safeRun() {
	defer func() {
		if value := recover(); value != nil {
			fmt.Println("捕获 panic：", value)
		}
	}()

	// 初学阶段只需要知道：普通业务失败优先返回 error，不要滥用 panic。
	panic("演示 panic 和 recover")
}
