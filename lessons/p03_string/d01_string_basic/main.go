package main

import "fmt"

func main() {
	text := "Go语言"

	// len 返回字节数，不是字符数。中文通常占多个字节。
	fmt.Println("内容：", text)
	fmt.Println("字节长度：", len(text))
	fmt.Println("字符数量：", len([]rune(text)))

	for index, char := range text {
		fmt.Printf("index=%d, char=%c\n", index, char)
	}
}
