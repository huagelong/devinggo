package system

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"devinggo/modules/system/model/res"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilterMonitorGroups(t *testing.T) {
	raw := map[string]any{
		"logger": map[string]any{"path": "logs/"},
		"default": map[string]any{
			"link": "pgsql:postgres:pass@tcp(127.0.0.1:5432)/devinggo?sslmode=disable",
		},
		"report": map[string]any{
			"link": "pgsql:postgres:pass@tcp(127.0.0.1:5432)/reporting?sslmode=disable",
		},
		"shadow": map[string]any{
			"link": "mysql:root:pass@tcp(127.0.0.1:3306)/shadow",
		},
		"local": map[string]any{"link": "sqlite::@file(data/devinggo.sqlite)"},
	}

	groups := filterMonitorGroups(raw)
	assert.Equal(t, []res.DbMonitorGroup{
		{GroupName: "default", IsDefault: true, DbType: "postgres"},
		{GroupName: "local", DbType: "sqlite"},
		{GroupName: "report", IsDefault: false, DbType: "postgres"},
		{GroupName: "shadow", DbType: "mysql"},
	}, groups)
}

func TestSQLiteMonitorSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "monitor.sqlite")
	db, err := gdb.New(gdb.ConfigNode{Link: "sqlite::@file(" + filepath.ToSlash(path) + ")"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close(context.Background())) })
	_, err = db.Exec(t.Context(), "CREATE TABLE fixture (id INTEGER PRIMARY KEY)")
	require.NoError(t, err)
	info, err := os.Stat(path)
	require.NoError(t, err)
	snapshot, err := sqliteMonitorSnapshot(t.Context(), db, "local")
	require.NoError(t, err)
	require.Equal(t, "monitor.sqlite", snapshot.DatabaseName)
	require.NotEmpty(t, snapshot.Version)
	require.Equal(t, info.Size(), snapshot.DatabaseSize)
	require.NotNil(t, snapshot.SQLitePageCount)
	require.Positive(t, *snapshot.SQLitePageCount)
}

func TestBuildPointAndCapabilities(t *testing.T) {
	prev := dbSnapshot{
		CollectedAt:         time.Unix(0, 0),
		XactCommit:          100,
		XactRollback:        2,
		BlksHit:             900,
		BlksRead:            100,
		HasPgStatStatements: true,
		TotalCalls:          200,
		TotalExecMs:         5000,
		SlowCalls:           10,
	}
	curr := dbSnapshot{
		CollectedAt:         time.Unix(10, 0),
		XactCommit:          170,
		XactRollback:        5,
		BlksHit:             990,
		BlksRead:            110,
		HasPgStatStatements: true,
		TotalCalls:          260,
		TotalExecMs:         6800,
		SlowCalls:           13,
	}

	point := buildPoint(prev, curr)
	assert.InDelta(t, 7.3, point.Tps, 0.1)
	assert.InDelta(t, 0.3, point.RollbackTps, 0.1)
	if assert.NotNil(t, point.AvgQueryMs) {
		assert.InDelta(t, 30, *point.AvgQueryMs, 0.1)
	}
	if assert.NotNil(t, point.SlowQueryCount) {
		assert.Equal(t, int64(3), *point.SlowQueryCount)
	}

	capabilities := buildCapabilities(false)
	assert.False(t, capabilities.HasPgStatStatements)
	assert.Contains(t, capabilities.UnavailableMetrics, "avgQueryMs")
	assert.Contains(t, capabilities.UnavailableMetrics, "slowQueryCount")
}
