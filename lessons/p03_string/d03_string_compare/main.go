package main

import (
	"fmt"
	"strings"
)

func main() {
	a := "Go"
	b := "go"

	// Go 字符串可以直接用 == 比较内容；大小写不同就不相等。
	fmt.Println("完全相等：", a == b)
	fmt.Println("忽略大小写：", strings.EqualFold(a, b))
	fmt.Println("转换为小写：", strings.ToLower(a))
}
