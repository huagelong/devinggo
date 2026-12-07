package websocket

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/stretchr/testify/require"
)

func TestDatabaseWebSocketRoutesByLeaseAndMembership(t *testing.T) {
	original := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent("{}")
	require.NoError(t, err)
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(original) })
	link := "sqlite::@file(" + filepath.ToSlash(filepath.Join(t.TempDir(), "runtime.sqlite")) + ")?busy_timeout=5000&foreign_keys=ON"
	require.NoError(t, gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: link}}))
	t.Cleanup(func() { _ = g.DB().Close(context.Background()) })
	ctx := t.Context()
	ddl, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "resource", "migrations", "sqlite", "20261207130000_runtime_without_redis.up.sql"))
	require.NoError(t, err)
	_, err = g.DB().Exec(ctx, string(ddl))
	require.NoError(t, err)
	first, err := registerDatabaseNode(ctx, "node")
	require.NoError(t, err)
	second, err := registerDatabaseNode(ctx, "node")
	require.NoError(t, err)
	require.NotEqual(t, first, second)
	require.NoError(t, insertSocket(ctx, "socket1", first, "app1"))
	require.NoError(t, insertSocket(ctx, "socket2", second, "app1"))
	require.NoError(t, setDatabaseMember(ctx, "socket2", "presence-team", "user", map[string]any{"name": "Test"}))
	require.NoError(t, setDatabaseMember(ctx, "socket2", "presence-team", "", nil))
	members, err := databasePresence(ctx, "app1", "presence-team")
	require.NoError(t, err)
	require.Contains(t, members, "user")
	foreign, err := databasePresence(ctx, "app2", "presence-team")
	require.NoError(t, err)
	require.Empty(t, foreign)

	message := &TopicWResponse{Topic: "presence-team", AppID: "app1", PusherResponse: &PusherResponse{Event: "test"}}
	target := activeSockets(ctx).WhereIn("socket_id", activeMembers(ctx).Where("channel_name", "presence-team").Fields("socket_id"))
	require.NoError(t, publishDatabaseEvent(ctx, target, message))
	var received []string
	dispatch := func(_ context.Context, payload string) { received = append(received, payload) }
	require.NoError(t, drainDatabaseEvents(ctx, first, dispatch))
	require.Empty(t, received)
	require.NoError(t, drainDatabaseEvents(ctx, second, dispatch))
	require.Len(t, received, 1)
	require.Contains(t, received[0], "presence-team")
	require.NoError(t, drainDatabaseEvents(ctx, second, dispatch))
	require.Len(t, received, 1)

	require.NoError(t, setDatabaseMember(ctx, "socket1", "presence-team", "remaining", map[string]any{"name": "Remaining"}))
	_, err = wsTable(ctx, wsNodes).Where("node_id", second).Update(g.Map{"expires_at": time.Now().Add(-time.Second).UnixMilli()})
	require.NoError(t, err)
	require.NoError(t, cleanDatabaseSockets(ctx))
	members, err = databasePresence(ctx, "app1", "presence-team")
	require.NoError(t, err)
	require.NotContains(t, members, "user")
	require.Contains(t, members, "remaining")
	received = nil
	require.NoError(t, drainDatabaseEvents(ctx, first, dispatch))
	require.Len(t, received, 1)
	require.Contains(t, received[0], "member_removed")
}
