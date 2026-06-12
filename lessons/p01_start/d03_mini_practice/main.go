package main

import "fmt"

func main() {
	chinese := 86
	math := 92
	english := 78

	total := chinese + math + english
	average := float64(total) / 3

	// 适合打断点：修改三个分数后，观察 total、average、grade 的变化。
	grade := "继续加油"
	if average >= 90 {
		grade = "优秀"
	} else if average >= 80 {
		grade = "良好"
	}

	fmt.Printf("总分：%d\n", total)
	fmt.Printf("平均分：%.2f\n", average)
	fmt.Printf("等级：%s\n", grade)
}
