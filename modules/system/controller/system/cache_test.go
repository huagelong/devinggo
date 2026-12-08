package system_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	api "devinggo/modules/system/api/system"
	ctrl "devinggo/modules/system/controller/system"
	"devinggo/modules/system/pkg/cache"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/stretchr/testify/require"
)

func TestCacheMonitorWithoutRedis(t *testing.T) {
	ctx := t.Context()
	originalAdapter := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent(`{"redis":{"enabled":false}}`)
	require.NoError(t, err)
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(originalAdapter) })

	originalDBConfig := gdb.GetConfig("default")
	link := "sqlite::@file(" + filepath.ToSlash(filepath.Join(t.TempDir(), "cache.sqlite")) + ")"
	require.NoError(t, gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: link}}))
	db := g.DB()
	t.Cleanup(func() {
		require.NoError(t, db.Close(context.Background()))
		require.NoError(t, gdb.SetConfigGroup("default", originalDBConfig))
	})
	ddl, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "resource", "migrations", "sqlite", "20261207130000_runtime_without_redis.up.sql"))
	require.NoError(t, err)
	_, err = db.Exec(ctx, string(ddl))
	require.NoError(t, err)

	monitor, err := ctrl.CacheController.GetCacheInfo(ctx, &api.GetCacheInfoReq{})
	require.NoError(t, err)
	require.Equal(t, "database", monitor.Data.Backend)
	require.Nil(t, monitor.Data.Server)
	require.Equal(t, []string{}, monitor.Data.Keys)

	require.NoError(t, cache.Set(ctx, "live-key", "cached-value", time.Hour))
	_, err = db.Exec(ctx, `INSERT INTO system_runtime_cache (cache_key, key_name, cache_data, expires_at)
		VALUES (?, ?, ?, ?)`, "expired-key", "expired-key", `"expired"`, time.Now().Add(-time.Hour).UnixMilli())
	require.NoError(t, err)

	monitor, err = ctrl.CacheController.GetCacheInfo(ctx, &api.GetCacheInfoReq{})
	require.NoError(t, err)
	require.Equal(t, []string{"live-key"}, monitor.Data.Keys)
	view, err := ctrl.CacheController.ViewCache(ctx, &api.ViewCacheReq{Key: "live-key"})
	require.NoError(t, err)
	require.Equal(t, "cached-value", view.Content)
}
