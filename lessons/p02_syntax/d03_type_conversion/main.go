package main

import "fmt"

func main() {
	total := 10
	count := 3

	integerAverage := total / count
	floatAverage := float64(total) / float64(count)

	// Go 不会自动把 int 转成 float64，需要显式转换。
	fmt.Println("整数除法：", integerAverage)
	fmt.Printf("浮点数除法：%.2f\n", floatAverage)

	var small int32 = 100
	big := int64(small)
	fmt.Printf("small=%d, big=%d\n", small, big)
}
