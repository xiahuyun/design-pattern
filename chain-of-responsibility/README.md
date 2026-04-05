# Go 责任链模式示例（纯 Go，无第三方框架）

项目里有三套实现：

- `cmd/server`：经典对象链（`SetNext/CallNext`）
- `cmd/arrayserver`：数组链（`[]Handler` 顺序执行）
- `cmd/httpserver`：`net/http` 中间件链（`Middleware + Chain`）

## 1. 运行

```bash
cd /Users/hxia/project/design-pattern/chain-of-responsibility
```

运行对象链示例（控制台模拟请求）：

```bash
go run ./cmd/server
```

运行数组链示例（控制台模拟请求）：

```bash
go run ./cmd/arrayserver
```

运行 `net/http` 示例（真实 HTTP 请求）：

```bash
go run ./cmd/httpserver
```

## 2. net/http 示例如何测试

服务地址：`http://localhost:8081`

```bash
curl http://localhost:8081/public
curl -X POST http://localhost:8081/api/order
curl -X POST -H "X-User: alice" http://localhost:8081/api/order
curl -X POST -H "X-User: bob" http://localhost:8081/api/order
curl -X POST -H "X-User: bob" http://localhost:8081/api/order
curl -X POST -H "X-User: bob" http://localhost:8081/api/order
```

最后一次 `bob` 请求会触发限流，返回 `429`。

## 3. 目录结构

```text
design-pattern/
├── cmd/
│   ├── arrayserver/main.go
│   ├── server/main.go
│   └── httpserver/main.go
├── internal/arraychain/
│   ├── context.go
│   ├── chain.go
│   └── handlers.go
├── internal/chain/
│   ├── context.go
│   ├── handler.go
│   ├── logging_handler.go
│   ├── auth_handler.go
│   ├── rate_limit_handler.go
│   └── order_handler.go
└── internal/httpchain/
    ├── chain.go
    ├── middleware.go
    └── response.go
```

## 4. 责任链在数组版代码中体现在哪里

1. 统一处理器抽象
- [chain.go](internal/arraychain/chain.go)
- `type Handler interface { Handle(ctx *Context) error }`

2. 链路存储
- [chain.go](internal/arraychain/chain.go)
- `type Chain struct { handlers []Handler }`

3. 链路组装
- [main.go](cmd/arrayserver/main.go)
- `arraychain.NewChain(h1, h2, h3, h4)`

4. 请求传递
- [chain.go](internal/arraychain/chain.go)
- `for _, handler := range c.handlers { ... }`

5. 链路短路
- [chain.go](internal/arraychain/chain.go)
- 某个 handler 返回 `error` 时立即 `return`，后续 handler 不执行

6. 具体处理器
- [handlers.go](internal/arraychain/handlers.go)
- `LoggingHandler / AuthHandler / RateLimitHandler / OrderHandler`

## 5. 责任链在 net/http 代码中体现在哪里

1. 统一处理器抽象
- [chain.go](internal/httpchain/chain.go)
- `type Middleware func(http.Handler) http.Handler`

2. 链路组装
- [main.go](cmd/httpserver/main.go)
- `orderChain := httpchain.Chain(order, Logging(), Auth(), RateLimit(...))`

3. 请求传递
- 在每个中间件里调用 `next.ServeHTTP(w, r)`，把请求交给下一个处理器

4. 链路短路
- `Auth` 失败时直接写 `401` 并 `return`
- `RateLimit` 失败时直接写 `429` 并 `return`
- 由于没有调用 `next.ServeHTTP`，后续处理器不会执行

5. 业务处理器
- `order` handler 只关注业务，不关心日志/鉴权/限流细节

## 6. 执行流（数组版）

```mermaid
sequenceDiagram
    participant C as Client
    participant CH as Chain ([]Handler)
    participant L as LoggingHandler
    participant A as AuthHandler
    participant R as RateLimitHandler
    participant O as OrderHandler

    C->>CH: Handle(ctx)
    CH->>L: Handle(ctx)
    L-->>CH: nil
    CH->>A: Handle(ctx)
    alt auth fail
        A-->>CH: error (401)
        CH-->>C: stop
    else auth pass
        A-->>CH: nil
        CH->>R: Handle(ctx)
        alt rate limit fail
            R-->>CH: error (429)
            CH-->>C: stop
        else rate limit pass
            R-->>CH: nil
            CH->>O: Handle(ctx)
            O-->>CH: nil
            CH-->>C: done
        end
    end
```

## 7. 执行流（net/http 版）

```mermaid
sequenceDiagram
    participant C as Client
    participant L as Logging Middleware
    participant A as Auth Middleware
    participant R as RateLimit Middleware
    participant H as Order Handler

    C->>L: POST /api/order
    L->>A: next.ServeHTTP
    A->>A: check X-User
    alt missing user
        A-->>C: 401
    else user ok
        A->>R: next.ServeHTTP
        R->>R: check quota
        alt over limit
            R-->>C: 429
        else allowed
            R->>H: next.ServeHTTP
            H-->>C: 200
        end
    end
```
