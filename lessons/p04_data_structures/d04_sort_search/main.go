package main

import (
	"fmt"
	"sort"
)

func main() {
	scores := []int{86, 92, 78, 95, 67}

	// 二分查找前必须先排序；调试时先看排序后的 scores。
	sort.Ints(scores)
	fmt.Println("排序后：", scores)

	target := 92
	index := sort.SearchInts(scores, target)
	if index < len(scores) && scores[index] == target {
		fmt.Printf("找到了 %d，下标是 %d\n", target, index)
	} else {
		fmt.Println("没有找到目标分数")
	}
}
