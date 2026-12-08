package system_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	api "devinggo/modules/system/api/system"
	ctrl "devinggo/modules/system/controller/system"
	_ "devinggo/modules/system/logic"
	"devinggo/modules/system/model/res"
	"devinggo/modules/system/service"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/stretchr/testify/require"
)

func TestDictionaryQueryFilters(t *testing.T) {
	ctx := t.Context()
	link := os.Getenv("DEVINGGO_DICT_TEST_DSN")
	if link == "" {
		link = "sqlite::@file(" + filepath.ToSlash(filepath.Join(t.TempDir(), "dictionary.sqlite")) + ")"
	}
	originalAdapter := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent(`{"server":{"pprofEnabled":false}}`)
	require.NoError(t, err)
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(originalAdapter) })
	originalDBConfig := gdb.GetConfig("default")
	require.NoError(t, gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: link}}))
	t.Cleanup(func() { require.NoError(t, gdb.SetConfigGroup("default", originalDBConfig)) })
	db := g.DB()
	t.Logf("database driver: %s", db.GetConfig().Type)
	_, err = db.Exec(ctx, `CREATE TABLE system_dict_data (
		id BIGINT PRIMARY KEY, label VARCHAR(80), value VARCHAR(80), code VARCHAR(80), sort INT
	)`)
	require.NoError(t, err, "DEVINGGO_DICT_TEST_DSN must point to an empty test database")
	t.Cleanup(func() {
		cleanupCtx := context.Background()
		defer db.Close(cleanupCtx)
		_, err := db.Exec(cleanupCtx, "DROP TABLE system_dict_data")
		require.NoError(t, err)
	})
	_, err = db.Exec(ctx, `INSERT INTO system_dict_data (id, label, value, code, sort) VALUES
		(1, 'Enabled', 'ACTIVE', 'data_status', 10),
		(2, 'Blue', 'BLUE', 'color', 20),
		(3, 'Medium', 'MEDIUM', 'size', 30)`)
	require.NoError(t, err)
	status := res.SystemDictData{Id: 1, Key: "ACTIVE", Title: "Enabled", Code: "data_status"}
	color := res.SystemDictData{Id: 2, Key: "BLUE", Title: "Blue", Code: "color"}

	t.Run("HTTP list by code returns key alias", func(t *testing.T) {
		server := ghttp.GetServer(t.TempDir())
		server.SetAddr("127.0.0.1:0")
		server.SetDumpRouterMap(false)
		server.Group("/system", func(group *ghttp.RouterGroup) {
			group.Middleware(service.Middleware().ResponseHandler)
			group.Bind(ctrl.DictController.DataDictList)
		})
		require.NoError(t, server.Start())
		t.Cleanup(func() { require.NoError(t, server.Shutdown()) })

		client := &http.Client{Timeout: 5 * time.Second}
		url := fmt.Sprintf("http://127.0.0.1:%d/system/dataDict/list?code=data_status", server.GetListenedPort())
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
		require.NoError(t, err)
		request.Header.Set("Authorization", "Bearer dictionary-test")
		response, err := client.Do(request)
		require.NoError(t, err)
		defer response.Body.Close()
		require.Equal(t, http.StatusOK, response.StatusCode)
		var body struct {
			Code    int
			Message string
			Data    json.RawMessage
		}
		require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
		require.Zero(t, body.Code, body.Message)
		require.JSONEq(t, `[{"id":1,"key":"ACTIVE","title":"Enabled","code":"data_status"}]`, string(body.Data))
	})

	t.Run("mixed-case label and value", func(t *testing.T) {
		for _, filter := range []struct{ name, label, value string }{
			{name: "label", label: "nAbLe"},
			{name: "value", value: "cTiV"},
		} {
			t.Run(filter.name, func(t *testing.T) {
				request := &api.DataDictListReq{}
				request.Label = filter.label
				request.Value = filter.value
				response, err := ctrl.DictController.DataDictList(ctx, request)
				require.NoError(t, err)
				require.Equal(t, []res.SystemDictData{status}, response.Data)
			})
		}
	})
	t.Run("only requested codes", func(t *testing.T) {
		response, err := ctrl.DictController.DataDictLists(ctx, &api.DataDictListsReq{Codes: " data_status, ,color,missing,data_status "})
		require.NoError(t, err)
		require.Equal(t, map[string]res.SystemDictData{"data_status": status, "color": color}, response.Data)
	})
	t.Run("no usable codes", func(t *testing.T) {
		response, err := ctrl.DictController.DataDictLists(ctx, &api.DataDictListsReq{Codes: " , , "})
		require.NoError(t, err)
		require.Empty(t, response.Data)
	})
}
