package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// 这个路径假设你从项目根目录运行 go run。
	path := filepath.Join("lessons", "p10_io", "d01_path_file_info", "main.go")
	info, err := os.Stat(path)
	if err != nil {
		fmt.Println("读取文件信息失败：", err)
		return
	}

	fmt.Println("路径：", path)
	fmt.Println("文件名：", info.Name())
	fmt.Println("是否目录：", info.IsDir())
	fmt.Println("文件大小：", info.Size())
}
