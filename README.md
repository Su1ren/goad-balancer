# Goad-Balancer

基于 Go 标准库的 HTTP 反向代理负载均衡器。接收客户端请求，根据可选的负载均衡算法将流量分发至后端服务器，通过主动 + 被动双重健康检查确保高可用性。

参考 [simplelb](https://github.com/kasvith/simplelb/)，结合 Go 1.22+ 最新特性与行业实践重新设计实现。

## 快速开始

```bash
# 编译
go build ./cmd/goad-balancer

# 启动（Round-Robin，默认端口 3030）
./goad-balancer -backends "http://localhost:8081,http://localhost:8082"

# 启动（Weighted Round-Robin，权重 3:1）
./goad-balancer \
  -backends "http://localhost:8081#3,http://localhost:8082#1" \
  -algorithm weighted-round-robin

# 启动（Least Connections）
./goad-balancer \
  -backends "http://localhost:8081,http://localhost:8082" \
  -algorithm least-connections
```

### 完整参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `-backends` | (必填) | 后端列表，逗号分隔。支持 `url#weight` 格式指定权重 |
| `-port` | `3030` | 监听端口 |
| `-algorithm` | `round-robin` | 均衡算法：`round-robin` / `weighted-round-robin` / `least-connections` |
| `-health-interval` | `10` | 健康检查间隔（秒） |
| `-health-path` | `/` | 健康检查请求路径 |
| `-health-fail-threshold` | `3` | 连续失败 N 次后标记后端下线 |
| `-health-recover-threshold` | `2` | 连续成功 N 次后标记后端上线 |

## 项目结构

```
goad-balancer/
├── cmd/
│   └── goad-balancer/
│       └── main.go              # 入口：解析参数，组装依赖，errgroup 生命周期
├── internal/
│   ├── config/
│   │   └── config.go            # 命令行参数 → Config 结构体
│   ├── backend/
│   │   └── backend.go           # Backend 类型：URL、atomic 状态、连接计数
│   ├── pool/
│   │   └── pool.go              # ServerPool：线程安全的后端集合管理
│   ├── balancer/
│   │   ├── balancer.go          # Balancer 接口定义
│   │   ├── roundrobin.go        # Round-Robin（atomic.Uint64 计数器）
│   │   ├── weightedrr.go        # Weighted Round-Robin（Nginx 平滑加权算法）
│   │   └── leastconn.go         # Least Connections（atomic.Int64 连接计数）
│   ├── health/
│   │   └── checker.go           # 主动健康检查：HTTP 探测 + 阈值防抖
│   ├── proxy/
│   │   └── proxy.go             # ReverseProxy 构建：Rewrite API + ErrorHandler
│   └── server/
│       └── server.go            # HTTP Handler：请求调度 + 连接计数
├── go.mod
└── go.sum
```

### 各模块职责

| 模块 | 职责 | 关键技术 |
|------|------|----------|
| `cmd/goad-balancer` | 程序入口，组装依赖 | `signal.NotifyContext`, `errgroup.WithContext` |
| `internal/config` | 命令行参数解析 | `flag` 标准库，命名类型 `Algorithm` |
| `internal/backend` | 单个后端的抽象 | `atomic.Bool`, `atomic.Int64`, `atomic.Int32` |
| `internal/pool` | 后端集合管理 | `sync.RWMutex` 保护切片，浅拷贝快照 |
| `internal/balancer` | 负载均衡算法 | 接口抽象 + 三种实现 |
| `internal/health` | 主动健康检查 | `context.WithTimeout`, 阈值防抖 |
| `internal/proxy` | 反向代理构建 | `httputil.ReverseProxy.Rewrite`, 被动健康检查 |
| `internal/server` | HTTP 请求处理 | `Acquire()/Release()` 连接计数 |

## 功能特性

| 功能 | 技术实现 | 业务场景 |
|------|----------|----------|
| 反向代理 | `httputil.ReverseProxy` + `Rewrite` API | HTTP 流量转发，负载均衡核心能力 |
| Round-Robin | `atomic.Uint64` 原子计数器 | 后端性能一致的场景，最简均衡策略 |
| Weighted Round-Robin | Nginx 平滑加权算法 + `sync.Mutex` | 后端性能不一致时，按权重比例分配流量 |
| Least Connections | `atomic.Int64` 连接计数 | 请求处理耗时差异大，避免慢请求堆积 |
| 主动健康检查 | HTTP GET 探测 + 阈值防抖 | 定期探测后端，及时发现故障并隔离 |
| 被动健康检查 | `ReverseProxy.ErrorHandler` | 代理失败时实时感知故障，不依赖探测间隔 |
| 优雅关闭 | `signal.NotifyContext` + `errgroup` + `Server.Shutdown` | 不丢失正在处理的请求 |
| 结构化日志 | `log/slog` + 类型化属性 | 可观测性，便于日志分析和告警 |
| 超时防护 | `ReadTimeout` / `WriteTimeout` / `ReadHeaderTimeout` | 防止 Slowloris 等慢速攻击 |
| 类型安全 Context Key | 未导出 `contextKey` 结构体类型 | 避免跨包 key 冲突 |

## 最新改进（相对原版 simplelb）

原版 [simplelb](https://github.com/kasvith/simplelb/) 是一个 7 年前（Go 1.13）的单文件 225 行实现。本项目在其基础上做了以下现代化改进：

| # | 原版问题 | 改进方案 | Go 特性 |
|---|---------|---------|---------|
| 1 | 单文件全局状态 | 模块化 `internal/` 包结构 | Go module, `internal` 约定 |
| 2 | `sync.RWMutex` + `bool` | `atomic.Bool` 无锁状态 | `sync/atomic` (Go 1.19+) |
| 3 | `log.Printf` 无结构 | `log/slog` 结构化日志 | `log/slog` (Go 1.21+) |
| 4 | 已废弃的 `Director` | `Rewrite` + `ProxyRequest` | `net/http/httputil` (Go 1.20+) |
| 5 | 裸 `int` context key | 未导出结构体类型 key | `context` 最佳实践 |
| 6 | 仅 Round-Robin 硬编码 | `Balancer` 接口 + 三种算法 | Go interface |
| 7 | TCP 拨号健康检查 | HTTP 探测 + 阈值防抖 | `net/http`, `context.WithTimeout` |
| 8 | 健康检查无法停止 | `ctx.Done()` 响应关闭信号 | `context.Context` |
| 9 | 无 HTTP 超时配置 | 四项超时全配置 | `net/http.Server` |
| 10 | 无优雅关闭 | `errgroup` + `Server.Shutdown` | `golang.org/x/sync/errgroup` |
| 11 | `atomic.AddUint64` 裸调用 | `atomic.Uint64` 类型方法 | `sync/atomic` (Go 1.19+) |
| 12 | Go 1.13 | Go 1.22+ | 现代工具链 |

## 运行测试

```bash
# 全部测试
go test ./...

# 竞态检测
go test -race ./...

# 测试覆盖率
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

## 依赖

- Go 1.22+
- `golang.org/x/sync`（errgroup）

无其他外部依赖。
