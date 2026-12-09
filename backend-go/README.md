# Atlas Go 后端

这是 Atlas Console 的新 Go 后端工程基础，与现有 Java 后端并行存在。

当前只搭建工程骨架、基础设施、质量门禁和长期维护规范，不迁移 Java 业务代码，不预设尚未确认的业务表，也不接管现有生产部署。

## 技术栈

- Go 1.26
- Gin：HTTP 路由和中间件
- PostgreSQL + pgx：数据库连接和连接池
- sqlc：根据 SQL 生成类型安全的 Go 数据访问代码
- Goose：数据库版本迁移
- Redis + go-redis：缓存和协调能力
- Viper：配置文件与环境变量读取，最终映射到类型化配置
- slog：Go 标准库结构化日志

## 目录约定

- cmd/：可执行程序入口。
- internal/：本项目私有代码。
- internal/platform/：数据库、缓存、日志、HTTP 等基础设施。
- internal/<业务模块>/：按业务划分的模块；新增模块必须有自己的 README。
- migrations/：只放 Goose 版本迁移 SQL。
- sql/queries/：sqlc 的查询 SQL 源文件。
- docs/：架构、开发、数据库、发布和排障文档。

## 本地启动

需要 Go 1.26 或兼容的较新版本、PostgreSQL。Redis 当前为可选依赖；配置 Redis 地址后，应用启动时会检查连接。

~~~bash
cd backend-go
cp configs/config.example.yaml configs/config.yaml
export ATLAS_DATABASE_URL='postgres://atlas:密码@127.0.0.1:5432/atlas?sslmode=disable'
# 可选：启用 Redis
export ATLAS_REDIS_ADDR='127.0.0.1:6379'

make tidy
make run
~~~

健康检查：

- GET /health/live：进程存活检查，不依赖数据库。
- GET /health/ready：检查 PostgreSQL；配置了 Redis 时也检查 Redis。

## 常用命令

~~~bash
make tools          # 安装固定版本的 sqlc、Goose 和 golangci-lint
make tidy           # 整理依赖并更新 go.sum
make fmt            # 格式化 Go 代码
make test           # 单元测试和已配置的集成测试
make test-race      # 数据竞争检测
make vet            # Go 官方静态检查
make lint           # golangci-lint
make build          # 编译服务
make generate       # 有 SQL 查询后，运行 sqlc 生成代码
make migrate-status # 查看数据库迁移状态
make migrate-up     # 执行待处理迁移
make verify         # 执行完整本地质量检查
~~~

迁移命令需要设置 DATABASE_URL 或 ATLAS_DATABASE_URL。生产环境执行迁移前必须先完成备份和恢复验证。

## 当前边界

1. 现有 backend/ Java + Spring Boot + Flyway 项目保持不变。
2. 本目录的 Go 后端使用独立的 Goose 迁移历史，不混用 Flyway 的版本表。
3. 当前没有迁移任何 Java 业务表或数据。业务表结构由后续需求确认后，再创建第一份 Goose 迁移。
4. 本工程暂不接入现有生产 Compose、安装器和发布流程。
5. 不提前创建用户、租户、社交媒体等业务表。

开始开发前，先阅读本目录的 AGENTS.md 和 docs/。
