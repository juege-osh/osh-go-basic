package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// 使用临时目录，避免在项目里留下练习生成的文件。
	path := filepath.Join(os.TempDir(), "go-basic-note.txt")
	content := "Go 文件读写练习\n第二行内容\n"

	err := os.WriteFile(path, []byte(content), 0o644)
	if err != nil {
		fmt.Println("写文件失败：", err)
		return
	}

	// ReadFile 适合读取较小文本文件；大文件通常用流式读取。
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("读文件失败：", err)
		return
	}

	fmt.Println("文件路径：", path)
	fmt.Print(string(data))
}
