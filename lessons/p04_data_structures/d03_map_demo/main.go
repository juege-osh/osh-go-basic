package main

import "fmt"

func main() {
	scores := map[string]int{
		"小王": 88,
		"小李": 92,
	}

	// map 支持按 key 增加、修改和删除数据。
	scores["小赵"] = 79
	scores["小王"] = 90
	delete(scores, "小赵")

	name := "小李"
	score, ok := scores[name]
	// ok 用来判断 key 是否存在，避免把“不存在”和“值为 0”混在一起。
	if ok {
		fmt.Printf("%s 的分数是 %d\n", name, score)
	} else {
		fmt.Printf("没有找到 %s\n", name)
	}

	for student, value := range scores {
		fmt.Printf("%s => %d\n", student, value)
	}
}
