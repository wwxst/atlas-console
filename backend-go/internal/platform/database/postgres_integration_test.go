package database

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/wwxst/atlas-console/backend-go/internal/config"
)

func TestPostgresConnectionIntegration(t *testing.T) {
	databaseURL := os.Getenv("ATLAS_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("未设置 ATLAS_TEST_DATABASE_URL，跳过 PostgreSQL 集成测试")
	}

	pool, err := NewPool(context.Background(), config.DatabaseConfig{
		URL:             databaseURL,
		MaxConns:        4,
		MinConns:        0,
		MaxConnLifetime: time.Minute,
		ConnectTimeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatalf("连接测试 PostgreSQL 失败：%v", err)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var result int
	if err := pool.QueryRow(ctx, "SELECT 1").Scan(&result); err != nil {
		t.Fatalf("执行数据库探测查询失败：%v", err)
	}
	if result != 1 {
		t.Fatalf("数据库探测结果错误，期望 1，实际 %d", result)
	}
}
