package main

import "fmt"

func main() {
	text := "gopher"

	first := text[0]
	part := text[1:4]

	// 字符串按字节索引。英文安全，中文要先转 []rune 再按字符处理。
	fmt.Printf("第一个字节：%c\n", first)
	fmt.Println("切片：", part)

	chinese := []rune("你好Go")
	fmt.Printf("第一个字符：%c\n", chinese[0])
}
