package system_test

import (
	"context"
	"devinggo/modules/system/codes"
	ctrl "devinggo/modules/system/controller/system"
	_ "devinggo/modules/system/logic"
	"devinggo/modules/system/model"
	"devinggo/modules/system/model/res"
	"devinggo/modules/system/pkg/contexts"
	"devinggo/modules/system/pkg/liveplugin"
	"devinggo/modules/system/service"
	"encoding/base64"
	"encoding/json"
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// This test uses a fixture identity in place of token parsing, then runs the real
// HTTP request binder, dynamic role checks, WASI call and response serialization.
func TestOnlineModuleHTTPRoles(t *testing.T) {
	link := os.Getenv("DEVINGGO_PLUGIN_HTTP_TEST_DSN")
	if link == "" {
		t.Skip("requires a disposable PostgreSQL database with the notes plugin installed")
	}
	ctx := context.Background()
	adapter, err := gcfg.NewAdapterContent(`{"settings":{"enableGlobalDbCache":true}}`)
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	if err = gdb.SetConfigGroup("default", gdb.ConfigGroup{{Type: "pgsql", Link: link}}); err != nil {
		t.Fatal(err)
	}
	db := g.DB()
	menuVisible := func() bool {
		t.Helper()
		routes, err := service.SystemMenu().GetSuperAdminRouters(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var contains func([]*res.Router) bool
		contains = func(nodes []*res.Router) bool {
			for _, node := range nodes {
				if node.Name == "plugin:notes" || contains(node.Children) {
					return true
				}
			}
			return false
		}
		return contains(routes)
	}
	if !menuVisible() {
		t.Fatal("installed plugin missing")
	}
	if err := liveplugin.SetEnabled(ctx, "notes", false); err != nil {
		t.Fatal(err)
	}
	if menuVisible() {
		t.Fatal("cached disabled menu")
	}
	if err := liveplugin.SetEnabled(ctx, "notes", true); err != nil {
		t.Fatal(err)
	}
	if !menuVisible() {
		t.Fatal("reenabled plugin missing")
	}
	role, err := db.GetValue(ctx, "INSERT INTO system_role(name,code) VALUES('reader','plugin-http-reader') RETURNING id")
	if err != nil {
		t.Fatal(err)
	}
	uid := int64(318497)
	if _, err = db.Exec(ctx, "INSERT INTO system_user_role(user_id,role_id) VALUES(?,?)", uid, role.Int64()); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, "INSERT INTO system_role_menu(role_id,menu_id) SELECT ?,menu_id FROM live_plugin WHERE id='notes'", role.Int64()); err != nil {
		t.Fatal(err)
	}
	s := g.Server("online-module-http")
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.Group("/system", func(group *ghttp.RouterGroup) {
		group.Middleware(func(r *ghttp.Request) {
			contexts.Init(r, &model.Context{Module: "system", User: &model.Identity{Id: uid}, Data: g.Map{}})
			r.Middleware.Next()
		}, ghttp.MiddlewareHandlerResponse)
		group.Bind(ctrl.SystemModulesController)
	})
	if err = s.Start(); err != nil {
		t.Fatal(err)
	}
	defer s.Shutdown()
	call := func(version int, action string) (int, string) {
		t.Helper()
		payload := fmt.Sprintf(`{"id":"notes","version":%d,"action":%q,"input":{"op":"create","text":"HTTP note"}}`, version, action)
		req, err := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/system/livePlugin/call", s.GetListenedPort()), strings.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "fixture")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out struct {
			Code    int
			Message string
			Data    json.RawMessage
		}
		if err = json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out.Code, string(out.Data) + out.Message
	}
	if c, d := call(2, "read"); c != 0 {
		t.Fatalf("read %d %s", c, d)
	}
	if c, d := call(2, "write"); c == 0 {
		t.Fatalf("read-only role wrote: %s", d)
	}
	if _, err = db.Exec(ctx, "INSERT INTO system_role_menu(role_id,menu_id) SELECT ?,write_menu_id FROM live_plugin WHERE id='notes'", role.Int64()); err != nil {
		t.Fatal(err)
	}
	if c, d := call(2, "write"); c != 0 || !strings.Contains(d, "HTTP note") {
		t.Fatalf("write %d %s", c, d)
	}
	row, err := db.GetOne(ctx, "SELECT title,wasm,html,write_menu_id FROM live_plugin WHERE id='notes'")
	if err != nil {
		t.Fatal(err)
	}
	wasm, err := base64.StdEncoding.DecodeString(row["wasm"].String())
	if err != nil {
		t.Fatal(err)
	}
	if err := service.SystemMenu().ChangeStatus(ctx, row["write_menu_id"].Int64(), 2); err != nil {
		t.Fatal(err)
	}
	if c, d := call(2, "write"); c != codes.CodeForbidden.Code() {
		t.Fatalf("disabled write before upgrade: %d %s", c, d)
	}
	upgrade := liveplugin.Bundle{Manifest: liveplugin.Manifest{ABI: 1, PageABI: liveplugin.PageABI, ID: "notes", Title: row["title"].String(), Version: 3}, Wasm: wasm, HTML: row["html"].String()}
	if err := liveplugin.Install(ctx, upgrade); err != nil {
		t.Fatal(err)
	}
	if c, d := call(3, "read"); c != 0 || !strings.Contains(d, "HTTP note") {
		t.Fatalf("read after upgrade: %d %s", c, d)
	}
	if c, d := call(3, "write"); c != codes.CodeForbidden.Code() {
		t.Fatalf("disabled write after upgrade: %d %s", c, d)
	}
	if err := liveplugin.SetEnabled(ctx, "notes", false); err != nil {
		t.Fatal(err)
	}
	if menuVisible() {
		t.Fatal("disabled plugin visible")
	}
	if c, d := call(3, "read"); c != codes.CodeForbidden.Code() {
		t.Fatalf("read while disabled: %d %s", c, d)
	}
	if err := liveplugin.SetEnabled(ctx, "notes", true); err != nil {
		t.Fatal(err)
	}
	if !menuVisible() {
		t.Fatal("reenabled plugin missing")
	}
	if c, d := call(3, "read"); c != 0 || !strings.Contains(d, "HTTP note") {
		t.Fatalf("read after reenable: %d %s", c, d)
	}
	if c, d := call(3, "write"); c != codes.CodeForbidden.Code() {
		t.Fatalf("disabled write after reenable: %d %s", c, d)
	}
	// Exercise a legacy page upgrade with the existing role and its disabled write button.
	if _, err := db.Exec(ctx, "UPDATE live_plugin SET page_abi=1 WHERE id='notes'"); err != nil {
		t.Fatal(err)
	}
	if menuVisible() {
		t.Fatal("legacy page visible")
	}
	upgrade.Version = 4
	if err := liveplugin.Install(ctx, upgrade); err != nil {
		t.Fatal(err)
	}
	checkReadOnly := func() {
		t.Helper()
		if c, d := call(4, "read"); c != 0 || !strings.Contains(d, "HTTP note") {
			t.Fatalf("read after transition: %d %s", c, d)
		}
		if c, d := call(4, "write"); c != codes.CodeForbidden.Code() {
			t.Fatalf("write after transition: %d %s", c, d)
		}
	}
	checkReadOnly()
	// Recreate the pre-migration state left by the old plugin switch.
	migrate := func(direction string) {
		t.Helper()
		sql, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "resource", "migrations", "20261202100000_live_plugin_disabled_menu_repair."+direction+".sql"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, string(sql)); err != nil {
			t.Fatal(err)
		}
	}
	migrate("down")
	if err := liveplugin.SetEnabled(ctx, "notes", false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE system_menu SET status=2 WHERE id=(SELECT menu_id FROM live_plugin WHERE id='notes')"); err != nil {
		t.Fatal(err)
	}
	migrate("up")
	migrate("down")
	status, err := db.GetValue(ctx, "SELECT status FROM system_menu WHERE id=(SELECT menu_id FROM live_plugin WHERE id='notes')")
	if err != nil || status.Int() != 2 {
		t.Fatalf("rollback menu status: %v, %v", status, err)
	}
	migrate("up")
	if menuVisible() {
		t.Fatal("migration exposed disabled plugin")
	}
	if err := liveplugin.SetEnabled(ctx, "notes", true); err != nil {
		t.Fatal(err)
	}
	checkReadOnly()

	upgrade.Version = 5
	upgrade.Description = "Private notes"
	if err := liveplugin.Install(ctx, upgrade); err != nil {
		t.Fatal(err)
	}
	installed, err := db.GetOne(ctx, "SELECT description,menu_id,write_menu_id FROM live_plugin WHERE id='notes'")
	if err != nil || installed["description"].String() != upgrade.Description {
		t.Fatalf("description: %v %v", installed, err)
	}
	installation := installed["menu_id"].Int64()
	if err := liveplugin.Delete(ctx, "notes", installation, 4); err == nil {
		t.Fatal("deleted a newer version")
	}
	if err := liveplugin.Delete(ctx, "notes", installation, 5); err != nil {
		t.Fatal(err)
	}
	if menuVisible() {
		t.Fatal("deleted menu remains visible")
	}
	for _, query := range []string{"SELECT count(*) FROM system_menu WHERE id IN (?,?)", "SELECT count(*) FROM system_role_menu WHERE menu_id IN (?,?)"} {
		count, err := db.GetValue(ctx, query, installation, installed["write_menu_id"].Int64())
		if err != nil || count.Int() != 0 {
			t.Fatalf("delete cleanup: %v %v", count, err)
		}
	}
	if err := liveplugin.Install(ctx, upgrade); err != nil {
		t.Fatal(err)
	}
	if err := liveplugin.Delete(ctx, "notes", installation, 5); err == nil {
		t.Fatal("deleted a replacement installation")
	}
	if c, d := call(5, "read"); c != codes.CodeForbidden.Code() {
		t.Fatalf("old grant survived reinstall: %d %s", c, d)
	}
	state, err := liveplugin.Call(ctx, "notes", uid, 5, "read", nil)
	if err != nil || string(state) != "[]" {
		t.Fatalf("old notes survived reinstall: %s %v", state, err)
	}

}
