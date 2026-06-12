package main

import "fmt"

func main() {
	ch := make(chan string)

	go func() {
		// goroutine 是轻量级并发执行单元。这里把结果发送到 channel。
		ch <- "任务完成"
	}()

	message := <-ch
	fmt.Println(message)
}
