# Go 基础第一天快速开始

这份清单适合第一天学习。不要急着一次看完所有章节，先跑通命令，再用断点观察变量变化。

## 第 1 步：确认工具

```bash
go version
```

如果提示 `go: command not found`，说明还没有安装 Go 工具链。先安装 Go，再回到本项目。

## 第 2 步：运行 10 个入门 demo

按顺序执行：

```bash
go run ./lessons/p01_start/d01_hello_world
go run ./lessons/p01_start/d02_comments_print
go run ./lessons/p01_start/d03_mini_practice
go run ./lessons/p02_syntax/d01_variables
go run ./lessons/p02_syntax/d03_type_conversion
go run ./lessons/p02_syntax/d05_control_flow
go run ./lessons/p03_string/d01_string_basic
go run ./lessons/p04_data_structures/d01_array_slice
go run ./lessons/p05_functions/d01_function_basic
go run ./lessons/p11_debug/d01_debug_scores
```

## 第 3 步：第一次打断点

1. 打开 `lessons/p11_debug/d01_debug_scores/main.go`
2. 在 `passed := isPassed(score)` 这一行打断点
3. 用 Debug 模式运行
4. 每次按 Step Over，看 `index`、`score`、`passed`、`passedCount`、`total` 怎么变化

## 第 4 步：当天目标

- 能解释 `func main()` 为什么是入口
- 能区分变量声明、赋值、短变量声明
- 能用 `for` 遍历切片
- 能看懂函数参数和返回值
- 能在断点处查看变量值
