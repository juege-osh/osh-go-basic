# Go 基础入门 Demo

这个项目给 Go 初学者使用，结构参考 Java basics 的断点学习方式：所有 demo 按学习顺序放在 `lessons` 下，每个 demo 都是一个独立的小程序，可以单独运行、单独打断点。

目录和文件已经编号：先看 `p01_start`，再看 `p02_syntax`；每个文件夹里从 `d01_...`、`d02_...` 往后学习。这样在 VS Code、GoLand 或 GitHub 里按名称排序，就是推荐学习顺序。

## 适合谁

- 刚开始学 Go 的学生
- 已经会一点语法，但想把变量、切片、map、函数、结构体、接口、错误处理串起来的人
- 想用断点调试理解程序执行顺序的人

## 环境准备

### 1. 安装 Go 工具链

为什么要安装 Go：

- Go 工具链包含 `go run`、`go test`、`go build`、`gofmt` 等命令，是运行和检查 Go 程序的基础
- Go 项目通过 `go.mod` 管理模块名和语言版本；没有 Go 工具链就无法编译、运行、测试本项目
- `gofmt` 是 Go 官方格式化工具，真实项目里通常要求提交前自动格式化

检查是否安装成功：

```bash
go version
go env GOPATH
```

推荐安装 Go 1.22 或更高版本。项目没有第三方依赖，只需要官方 Go 工具链。

### 2. 安装编辑器或 IDE

推荐二选一：

- VS Code + Go 扩展：轻量，适合跟着 demo 打断点
- GoLand：功能完整，适合长期写 Go 项目

为什么建议使用 IDE：

- 可以跳转函数、查看类型、自动补全包名和变量名
- 可以在代码左侧打断点，用 Step Over、Step Into 查看变量变化
- 可以看到 `go vet`、编译错误、未使用变量等提示

## 打开项目

1. 打开 VS Code 或 GoLand
2. 选择 `Open Folder`，打开本项目目录
3. 等待 Go 扩展识别 `go.mod`
4. 从 `lessons/p01_start/d01_hello_world/main.go` 开始

## 命令行运行

运行第一个 demo：

```bash
go run ./lessons/p01_start/d01_hello_world
```

运行中间章节 demo：

```bash
go run ./lessons/p04_data_structures/d03_map_demo
```

运行专门的断点 demo：

```bash
go run ./lessons/p11_debug/d01_debug_scores
```

检查整个项目是否能编译：

```bash
go test ./...
```

格式化全部 Go 文件：

```bash
gofmt -w lessons
```

## 学习顺序

1. `p01_start`：Hello World、注释、打印、小练习
2. `p02_syntax`：变量、常量、基础类型、类型转换、运算符、流程控制、输入、作用域
3. `p03_string`：字符串、长度、切片、比较、格式化、简单匹配
4. `p04_data_structures`：数组、切片、map、排序、查找
5. `p05_functions`：函数、返回值、多返回值、递归、闭包
6. `p06_types_interfaces`：结构体、方法、指针接收者、接口、组合
7. `p07_errors`：错误返回、验证、自定义错误、panic/recover 的边界
8. `p08_generics_collections`：泛型函数、泛型类型、集合工具
9. `p09_modern_idioms`：defer、时间、金额精度、goroutine/channel 入门
10. `p10_io`：路径、文件信息、文本读写、资源关闭
11. `p11_debug`：专门为断点调试设计的综合练习

## Demo 清单

### p01_start

- `d01_hello_world`：第一个 Go 程序
- `d02_comments_print`：注释和打印输出
- `d03_mini_practice`：计算三科成绩总分、平均分、等级

### p02_syntax

- `d01_variables`：变量、常量、短变量声明
- `d02_basic_types`：整数、浮点数、布尔值、字符、零值
- `d03_type_conversion`：显式类型转换、整数除法
- `d04_operators`：算术、比较、逻辑运算符
- `d05_control_flow`：if、switch、for、break、continue
- `d06_input_scan`：控制台输入
- `d07_scope`：块作用域和变量遮蔽

### p03_string

- `d01_string_basic`：字符串基础、字节长度、rune
- `d02_string_slice`：索引和切片
- `d03_string_compare`：字符串比较和大小写
- `d04_formatting`：`fmt.Sprintf` 格式化
- `d05_pattern_match`：`strings` 和 `regexp`

### p04_data_structures

- `d01_array_slice`：数组和切片
- `d02_slice_algorithm`：求和、最大值、查找
- `d03_map_demo`：map 增删改查
- `d04_sort_search`：排序和二分查找

### p05_functions

- `d01_function_basic`：函数、参数、返回值
- `d02_multi_return`：多返回值和命名返回值
- `d03_recursion`：递归、阶乘
- `d04_closure`：闭包保存状态

### p06_types_interfaces

- `d01_struct_basic`：结构体和字段
- `d02_methods`：方法、值接收者、指针接收者
- `d03_interface`：接口和多态
- `d04_composition`：结构体组合

### p07_errors

- `d01_error_basic`：错误返回值
- `d02_validation_error`：输入验证和错误包装
- `d03_custom_error`：自定义错误类型
- `d04_panic_recover`：panic/recover 的基本边界

### p08_generics_collections

- `d01_generic_function`：泛型函数
- `d02_generic_stack`：泛型栈
- `d03_collection_helpers`：切片过滤、映射、去重

### p09_modern_idioms

- `d01_defer`：defer 执行顺序
- `d02_time`：时间、日期、格式化
- `d03_money_precision`：金额用整数分表示
- `d04_goroutine_channel`：goroutine 和 channel 入门

### p10_io

- `d01_path_file_info`：路径和文件信息
- `d02_read_write_text`：文本文件读写
- `d03_defer_close`：defer 关闭资源

### p11_debug

- `d01_debug_scores`：断点、单步、分支、函数调用、累计变量

## 新手必须掌握的易错点

- Go 程序入口固定是 `package main` 里的 `func main()`
- 同一个目录里不能有多个 `main()`，所以本项目每个 demo 都放在独立目录
- Go 不允许有未使用的局部变量和未使用的 import
- 字符串索引得到的是 byte；处理中文等 Unicode 字符时要理解 `rune`
- 整数除法会丢掉小数，例如 `10 / 3 == 3`
- 切片下标从 0 开始，越界会 panic
- map 读取不存在的 key 会返回零值，常用 `value, ok := m[key]` 判断是否存在
- Go 没有 Java 那种异常机制，普通失败通常用 `error` 返回值表达
- 文件、网络连接等资源要记得关闭，常用 `defer file.Close()`

## 小练习

- 修改 `p01_start/d03_mini_practice` 的分数，观察等级变化
- 给 `p04_data_structures/d02_slice_algorithm` 增加最小值计算
- 给 `p06_types_interfaces/d03_interface` 增加一个新的支付方式
- 给 `p07_errors/d02_validation_error` 增加用户名长度校验
- 在 `p11_debug/d01_debug_scores` 里把及格线从 60 改成 70，再重新调试
