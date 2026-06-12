# Go 断点调试指南

## 推荐调试文件

优先调试：

```text
lessons/p11_debug/d01_debug_scores/main.go
```

这个文件包含循环、分支、函数调用和累计变量，适合练习 Step Over 和 Step Into。

## 建议断点

1. 在 `for index, score := range scores {` 打断点：观察循环从第几个元素开始
2. 在 `passed := isPassed(score)` 打断点：练习 Step Into 进入函数
3. 在 `if passed {` 打断点：观察分支条件
4. 在 `average := calculateAverage(total, len(scores))` 打断点：观察循环结束后的计算

## 建议观察变量

- `index`：当前遍历到第几个分数
- `score`：当前分数
- `passed`：当前分数是否及格
- `passedCount`：已经累计的及格人数
- `total`：已经累计的总分
- `average`：最后算出的平均分

## Step Over 和 Step Into

- Step Over：执行当前行，但不进入函数内部。适合先看主流程。
- Step Into：进入当前调用的函数内部。适合观察 `isPassed`、`gradeOf`、`calculateAverage` 这些函数怎么返回结果。
- Step Out：已经进入函数后，想回到调用处时使用。

## VS Code 提示

1. 安装官方 Go 扩展
2. 打开本项目根目录
3. 打开某个 `main.go`
4. 在行号左侧点击添加断点
5. 打开 Run and Debug，选择 Go: Launch Package

如果调试配置没有自动生成，可以创建 `.vscode/launch.json`，但本项目没有强制提交这类个人 IDE 配置。

## Go 调试时常见问题

- 当前目录不是项目根目录：请打开包含 `go.mod` 的目录
- 同一目录多个 `main()`：本项目已经避免，每个 demo 都独立成目录
- 变量被优化看不到：初学阶段可以直接用 Debug 启动，必要时在 IDE 配置里关闭优化
- 输入类 demo 卡住：`d06_input_scan` 需要手动输入，自动运行时可以跳过
