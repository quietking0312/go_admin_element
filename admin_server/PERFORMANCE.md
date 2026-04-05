# 性能分析与调优指南

## pprof 性能分析

本项目集成了 Go 的 pprof 性能分析工具，可以帮助分析 CPU、内存、Goroutine 等性能数据。

### 访问 pprof

pprof 路由在 **debug 模式**下自动启用，访问地址：`http://localhost:8088/debug/pprof/`

#### 可用端点

| 端点 | 说明 |
|------|------|
| `/debug/pprof/` | pprof 主页，列出所有可用分析 |
| `/debug/pprof/heap` | 堆内存分析 |
| `/debug/pprof/goroutine` | Goroutine 分析 |
| `/debug/pprof/block` | 阻塞分析 |
| `/debug/pprof/mutex` | 互斥锁分析 |
| `/debug/pprof/cpu` | CPU 分析（30秒）|
| `/debug/pprof/trace` | 程序执行追踪 |
| `/debug/pprof/allocs` | 内存分配分析 |

### 访问控制

pprof 端点默认只允许 **本地访问**（127.0.0.1 或 ::1）。

如需远程访问，可通过以下方式：

#### 方式一：设置访问密钥

```go
// 在环境变量中设置
export PPROF_ACCESS_KEY=your-secret-key

// 访问时添加 Header
curl -H "X-Pprof-Key: your-secret-key" http://your-server/debug/pprof/
```

#### 方式二：修改访问控制逻辑

编辑 `internal/router/pprof.go` 中的 `isLocalIP` 函数，添加允许的 IP 段。

### 使用命令行工具分析

#### 1. CPU 分析

```bash
# 采集 30 秒 CPU 数据
go tool pprof http://localhost:8088/debug/pprof/profile?seconds=30

# 进入交互模式后，常用命令：
# top - 显示耗时最多的函数
# web - 生成 SVG 火焰图（需要 graphviz）
# list <函数名> - 查看具体函数源码级分析
# png - 生成 PNG 图片
```

#### 2. 内存分析

```bash
# 查看堆内存
go tool pprof http://localhost:8088/debug/pprof/heap

# 查看内存分配
go tool pprof http://localhost:8088/debug/pprof/allocs

# 查看正在使用的内存（inuse_space）
go tool pprof -inuse_space http://localhost:8088/debug/pprof/heap

# 查看分配的内存总量（alloc_space）
go tool pprof -alloc_space http://localhost:8088/debug/pprof/heap
```

#### 3. Goroutine 分析

```bash
# 查看 Goroutine 情况
go tool pprof http://localhost:8088/debug/pprof/goroutine

# 生成 Goroutine 全量 dump
curl http://localhost:8088/debug/pprof/goroutine?debug=2
```

#### 4. 阻塞分析

```bash
# 查看阻塞情况（需要先启用 block profile）
go tool pprof http://localhost:8088/debug/pprof/block
```

### 可视化工具

#### 使用 Graphviz 生成图片

```bash
# 安装 graphviz
# macOS: brew install graphviz
# Ubuntu: apt-get install graphviz

# 生成 PNG
go tool pprof -png http://localhost:8088/debug/pprof/heap > heap.png

# 生成 PDF
go tool pprof -pdf http://localhost:8088/debug/pprof/cpu > cpu.pdf

# 生成 SVG 并在浏览器中打开
go tool pprof -web http://localhost:8088/debug/pprof/heap
```

#### 使用火焰图 (go-torch)

```bash
# 安装
go install github.com/uber/go-torch@latest

# 生成火焰图
go-torch -u http://localhost:8088 -t 30
```

## 代码中集成性能分析

### 使用 StartProfiling

```go
package main

import (
    "admin_server/internal/utils"
    "time"
)

func main() {
    // 启动全量性能分析
    config := utils.PprofConfig{
        CPUProfile:       true,
        MemProfile:       true,
        GoroutineProfile: true,
        BlockProfile:     true,
        MutexProfile:     true,
        ProfileDuration:  60 * time.Second,
        OutputDir:        "./pprof",
    }
    
    stop, err := utils.StartProfiling(config)
    if err != nil {
        panic(err)
    }
    defer stop() // 程序结束时停止分析
    
    // 你的代码...
}
```

### 使用 StartCPUProfile（简化版）

```go
// 启动 30 秒 CPU 分析
stop, err := utils.StartCPUProfile(30 * time.Second)
if err != nil {
    panic(err)
}
defer stop()
```

### 内存 Dump

```go
// 在关键位置保存内存快照
filename, err := utils.DumpHeapProfile("./pprof")
if err != nil {
    log.Println("dump heap failed:", err)
} else {
    log.Println("heap saved to:", filename)
}
```

### Goroutine Dump

```go
// 保存 Goroutine 状态
filename, err := utils.DumpGoroutineProfile("./pprof")
if err != nil {
    log.Println("dump goroutine failed:", err)
}
```

### 带上下文的性能分析

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

// 启动性能分析，ctx 取消时自动停止
err := utils.ProfileWithContext(ctx, config)
if err != nil {
    panic(err)
}

// 运行一段时间后取消
// cancel() // 调用后会自动保存分析结果
```

## 性能优化建议

### 1. CPU 优化

- 使用 `top` 命令找到热点函数
- 关注 `flat` 列（函数自身耗时）和 `cum` 列（包含子函数总耗时）
- 优化高频调用的函数

### 2. 内存优化

- 使用 `-inuse_space` 查看当前占用的内存
- 使用 `-alloc_space` 查看总共分配的内存
- 关注内存分配次数，减少小对象分配
- 检查是否有内存泄漏（内存持续增长）

### 3. Goroutine 优化

- 检查 Goroutine 数量是否异常增长
- 查看是否有阻塞的 Goroutine
- 避免创建过多短生命周期的 Goroutine

### 4. 阻塞优化

- 分析 block profile 找出阻塞点
- 优化锁的粒度，减少锁竞争
- 使用 channel 代替锁（如果适用）

## 生产环境注意事项

1. **性能开销**：CPU profiling 有约 5% 的性能开销，生产环境谨慎使用
2. **采样率**：可以通过 `runtime.SetCPUProfileRate` 调整采样率
3. **安全**：pprof 端点不要暴露在公网，使用访问控制
4. **存储**：定期清理生成的 pprof 文件，避免磁盘满

## 参考文档

- [Go pprof 官方文档](https://golang.org/pkg/net/http/pprof/)
- [Go 性能分析实战](https://blog.golang.org/profiling-go-programs)
- [High Performance Go Workshop](https://dave.cheney.net/high-performance-go-workshop/dotgo-paris.html)
