// Package app 负责显式组装 Atlas Go 后端的基础设施和 HTTP 服务。
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/wwxst/atlas-console/backend-go/internal/config"
	"github.com/wwxst/atlas-console/backend-go/internal/platform/cache"
	"github.com/wwxst/atlas-console/backend-go/internal/platform/database"
	"github.com/wwxst/atlas-console/backend-go/internal/platform/httpserver"
	"github.com/wwxst/atlas-console/backend-go/internal/platform/logging"
)

// App 持有应用运行期间使用的资源。资源的创建和关闭都在这里集中管理。
type App struct {
	HTTP   *http.Server
	DB     *pgxpool.Pool
	Redis  *redis.Client
	Logger *slog.Logger
}

// New 使用显式构造函数组装应用，不使用反射或自动依赖注入框架。
func New(ctx context.Context, cfg config.Config) (*App, error) {
	logger, err := logging.New(cfg.Logging)
	if err != nil {
		return nil, fmt.Errorf("初始化日志失败：%w", err)
	}

	dbPool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("初始化 PostgreSQL 连接池失败：%w", err)
	}

	redisClient, err := cache.NewClient(ctx, cfg.Redis)
	if err != nil {
		dbPool.Close()
		return nil, fmt.Errorf("初始化 Redis 客户端失败：%w", err)
	}

	router := httpserver.New(cfg.Server, logger, dbPool, redisClient)
	httpServer := &http.Server{
		Addr:              cfg.Server.Address,
		Handler:           router,
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
		IdleTimeout:       cfg.Server.IdleTimeout,
	}

	return &App{HTTP: httpServer, DB: dbPool, Redis: redisClient, Logger: logger}, nil
}

// Close 按依赖顺序释放 Redis 和 PostgreSQL 连接。
func (a *App) Close() {
	if a.Redis != nil {
		if err := a.Redis.Close(); err != nil {
			a.Logger.Error("关闭 Redis 连接失败", "error", err)
		}
	}
	if a.DB != nil {
		a.DB.Close()
	}
}
