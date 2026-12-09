# Atlas Go 后端架构

## 架构目标

采用模块化单体。一个 Go 服务进程承载多个边界清晰的业务模块，不提前拆微服务，不建设自定义通用框架。

当前只实现服务启动、配置、日志、数据库连接、可选 Redis、请求追踪和健康检查。业务模块与数据表在需求确认后逐个增加。

## 目录结构

~~~text
backend-go/
├── cmd/server/                  # 服务启动入口
├── internal/
│   ├── app/                     # 显式依赖组装和资源生命周期
│   ├── config/                  # 配置读取与启动校验
│   └── platform/
│       ├── apperr/              # 应用错误类型
│       ├── cache/               # Redis 客户端
│       ├── database/            # PostgreSQL 连接池
│       ├── httpserver/          # Gin、路由、健康检查和中间件
│       ├── httpx/               # HTTP 通用响应
│       └── logging/             # slog 与请求上下文
├── migrations/                  # Goose 数据库迁移
├── sql/queries/                 # sqlc 查询源文件
├── configs/                     # 配置示例
├── docs/                        # 工程文档
└── tests/                       # 跨模块测试
~~~

## 业务模块约定

未来每个业务模块放在 internal/<module>/，例如 internal/social/。模块内部按实际复杂度拆分 handler、service、repository、model 和测试，不要求每个模块机械复制相同目录。

每个模块必须有 README，至少说明模块职责、对外入口、依赖、数据表、重要业务规则、事务边界和测试方式。

## 依赖方向

~~~text
HTTP 路由 / Handler
        |
        v
业务模块 Service
        |
        v
业务模块 Repository / SQL
        |
        v
pgx / PostgreSQL
~~~

- Handler 负责 HTTP 参数解析和响应转换，不承载复杂业务规则。
- Service 负责业务流程和事务边界。
- Repository 负责数据读写，SQL 保留在源码文件中。
- 模块之间只通过明确的导出函数或方法协作，不跨模块访问对方的私有实现。
- 只有存在真实替换需求或测试边界时才定义接口，不为了抽象而抽象。

## 请求与日志

所有 HTTP 请求先经过 request_id 中间件。请求 ID 写入响应头 X-Request-ID，并放入 context。日志通过 logging.FromContext 获取带 request_id 的 Logger。

不得把密码、Token、密钥或完整敏感请求体写入日志。

## 数据库与事务

PostgreSQL 由 pgxpool 管理连接。常规查询使用 sqlc 生成的类型安全方法；特殊动态查询可以直接使用 pgx。事务由 Service 显式开启、提交和回滚，禁止隐藏事务边界。

SQL 源文件和迁移文件都必须进入版本控制。sqlc 生成代码可以阅读，但不直接手工修改。

## HTTP 服务边界

当前只提供 /health/live 和 /health/ready。尚未确定的业务 API 不提前创建。HTTP Server 设置读取请求头超时和空闲超时；未来如果增加 SSE 或长连接，必须单独评估写超时和连接生命周期，不要用全局短写超时破坏流式接口。
