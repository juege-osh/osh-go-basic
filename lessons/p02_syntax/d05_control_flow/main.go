package main

import "fmt"

func main() {
	score := 83

	// 适合打断点：修改 score 后，观察程序进入哪个分支。
	if score >= 90 {
		fmt.Println("优秀")
	} else if score >= 60 {
		fmt.Println("通过")
	} else {
		fmt.Println("需要补习")
	}

	day := "Monday"
	switch day {
	case "Saturday", "Sunday":
		fmt.Println("周末")
	default:
		fmt.Println("工作日或学习日")
	}

	// Go 没有 while 关键字，常用 for 表达所有循环。
	for i := 1; i <= 5; i++ {
		if i == 2 {
			continue
		}
		if i == 5 {
			break
		}
		fmt.Println("循环数字：", i)
	}
}
