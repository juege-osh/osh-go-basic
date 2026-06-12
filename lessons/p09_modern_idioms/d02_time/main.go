package main

import (
	"fmt"
	"time"
)

func main() {
	// 用固定时间做 demo，输出稳定，方便和 README 对照。
	start := time.Date(2026, 6, 12, 9, 30, 0, 0, time.Local)
	end := start.Add(90 * time.Minute)

	fmt.Println("开始时间：", start.Format("2006-01-02 15:04"))
	fmt.Println("结束时间：", end.Format("2006-01-02 15:04"))
	fmt.Println("持续时间：", end.Sub(start))
}
