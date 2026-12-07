package liveplugin

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func sample(t *testing.T) Bundle {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "..", "examples", "plugins", "notes")
	wasm := filepath.Join(t.TempDir(), "notes.wasm")
	cmd := exec.Command("go", "build", "-o", wasm, "./backend")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	read := func(p string) []byte {
		v, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	key, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := Pack(read(filepath.Join(dir, "module.json")), read(wasm), read(filepath.Join(dir, "index.html")), priv)
	if err != nil {
		t.Fatal(err)
	}
	other, _, _ := ed25519.GenerateKey(nil)
	if _, err = Open(pkg, other); err == nil {
		t.Fatal("accepted foreign publisher")
	}
	b, err := Open(pkg, key)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func TestNotesRuntime(t *testing.T) {
	b := sample(t)
	ctx := context.Background()
	res, err := Run(ctx, b.Wasm, Request{Action: "write", Input: json.RawMessage(`{"op":"create","text":"hello"}`)})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Run(ctx, b.Wasm, Request{Action: "read", State: res.State})
	if err != nil || string(out.Data) != `[{"id":1,"text":"hello"}]` {
		t.Fatalf("read: %s %v", out.Data, err)
	}
}

// Run against an empty, disposable database with the live-module migration installed.
func TestDatabaseLifecycle(t *testing.T) {
	link := os.Getenv("DEVINGGO_PLUGIN_TEST_DSN")
	if link == "" {
		t.Skip("set disposable test DSN")
	}
	if err := gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: link}}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	b := sample(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	legacy := b
	legacy.Version = 1
	wasm := filepath.Join(t.TempDir(), "legacy.wasm")
	cmd := exec.Command("go", "build", "-o", wasm, "./testdata/notes-v1")
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build legacy writer: %v %s", err, out)
	}
	code, err := os.ReadFile(wasm)
	must(err)
	legacy.Wasm = code
	must(Install(ctx, legacy))
	call := func(uid int64, v int, action, input string) string {
		t.Helper()
		data, err := Call(ctx, b.ID, uid, v, action, json.RawMessage(input))
		must(err)
		return string(data)
	}
	call(1, 1, "write", `{"op":"create","text":"hello"}`)
	if call(2, 1, "read", "null") != "[]" {
		t.Fatal("cross-user state")
	}
	bad := b
	bad.Version = 2
	bad.Wasm = []byte("broken")
	if Install(ctx, bad) == nil {
		t.Fatal("accepted broken upgrade")
	}
	if call(1, 1, "read", "null") != `[{"id":1,"text":"hello"}]` {
		t.Fatal("old version not serving")
	}
	b.Version = 2
	must(Install(ctx, b))
	if _, err := Call(ctx, b.ID, 1, 1, "read", nil); err == nil {
		t.Fatal("accepted stale page")
	}
	if call(1, 2, "read", "null") != `[{"id":1,"text":"hello"}]` {
		t.Fatal("lost upgrade state")
	}
	call(1, 2, "write", `{"op":"update","id":1,"text":"updated"}`)
	must(SetEnabled(ctx, b.ID, false))
	if _, err := Call(ctx, b.ID, 1, 2, "write", nil); err == nil {
		t.Fatal("disabled module ran")
	}
	must(SetEnabled(ctx, b.ID, true))
	must(SetEnabled(ctx, b.ID, true))
	if call(1, 2, "write", `{"op":"delete","id":1}`) != "[]" {
		t.Fatal("failed to delete")
	}
	// All writers start with the same user and no existing state row.
	const concurrentUser int64 = 937
	const writes = 4
	start := make(chan struct{})
	results := make(chan error, writes)
	for i := range writes {
		go func() {
			<-start
			input, err := json.Marshal(map[string]any{"op": "create", "text": fmt.Sprintf("note-%d", i)})
			if err == nil {
				_, err = Call(ctx, b.ID, concurrentUser, b.Version, "write", input)
			}
			results <- err
		}()
	}
	close(start)
	for range writes {
		if err := <-results; err != nil {
			t.Errorf("concurrent write: %v", err)
		}
	}
	var notes []struct {
		ID   int
		Text string
	}
	must(json.Unmarshal([]byte(call(concurrentUser, b.Version, "read", "null")), &notes))
	ids := make(map[int]bool, writes)
	texts := make(map[string]bool, writes)
	for _, note := range notes {
		ids[note.ID] = true
		texts[note.Text] = true
	}
	if len(notes) != writes || len(ids) != writes {
		t.Errorf("expected %d notes with unique IDs, got %+v", writes, notes)
	}
	for i := range writes {
		if !texts[fmt.Sprintf("note-%d", i)] {
			t.Errorf("missing note from writer %d", i)
		}
	}
	installation, err := g.DB().GetValue(ctx, "SELECT menu_id FROM live_plugin WHERE id=?", b.ID)
	must(err)
	must(Delete(ctx, b.ID, installation.Int64(), b.Version))
}
func TestQueuedCallRespectsDeadlineBeforeDatabase(t *testing.T) {
	for i := 0; i < cap(slots); i++ {
		slots <- struct{}{}
	}
	defer func() {
		for i := 0; i < cap(slots); i++ {
			<-slots
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	_, err := Call(ctx, "notes", 1, 2, "read", nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("queued call: %v", err)
	}
}
func TestDeployedProgramReuse(t *testing.T) {
	b := sample(t)
	ctx := context.Background()
	const id = "test-program-reuse"
	defer retireBefore(id, 3)
	loads := 0
	load := func() ([]byte, error) { loads++; return b.Wasm, nil }
	p, release, err := deployedProgram(ctx, id, 1, 1, load)
	if err != nil {
		t.Fatal(err)
	}
	release()
	again, release, err := deployedProgram(ctx, id, 1, 1, load)
	if err != nil {
		t.Fatal(err)
	}
	release()
	if p != again || loads != 1 {
		t.Fatal("sequential call repeated compilation")
	}
	next, release, err := deployedProgram(ctx, id, 2, 1, load)
	if err != nil {
		t.Fatal(err)
	}
	release()
	if p == next || loads != 2 {
		t.Fatal("version change retained old program")
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := next.run(ctx, Request{Action: "probe"})
			if err != nil {
				t.Errorf("parallel instance: %v", err)
			}
		}()
	}
	wg.Wait()
}
func TestPageProtocolRequired(t *testing.T) {
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, manifest := range []string{`{"abi":1,"id":"notes","title":"notes","version":1}`, `{"abi":1,"pageAbi":1,"id":"notes","title":"notes","version":1}`} {
		legacy, err := Pack([]byte(manifest), []byte("wasm"), []byte("legacy page"), private)
		if err == nil {
			t.Fatal("pack accepted legacy page")
		}
		if _, err = Open(legacy, public); err == nil || !strings.Contains(err.Error(), "unsupported page protocol") {
			t.Fatalf("signed legacy package: %v", err)
		}
	}
}

// TestLegacyMenuVisibility exercises both migration directions and the normal upgrade path.
func TestLegacyMenuVisibility(t *testing.T) {
	link := os.Getenv("DEVINGGO_PLUGIN_TEST_DSN")
	if !strings.HasPrefix(link, "pgsql:") {
		t.Skip("requires a disposable PostgreSQL database")
	}
	if err := gdb.SetConfigGroup("default", gdb.ConfigGroup{{Type: "pgsql", Link: link}}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	db, err := gdb.Instance()
	if err != nil {
		t.Fatal(err)
	}
	b := sample(t)
	for _, enabled := range []bool{true, false} {
		id := "legacy-off"
		if enabled {
			id = "legacy-on"
		}
		t.Run(id, func(t *testing.T) {
			b.ID = id
			b.Version = 1
			if err := Install(ctx, b); err != nil {
				t.Fatal(err)
			}
			if err := SetEnabled(ctx, id, enabled); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(ctx, "UPDATE live_plugin SET page_abi=1 WHERE id=?", id); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(ctx, "UPDATE system_menu SET status=2 WHERE id=(SELECT write_menu_id FROM live_plugin WHERE id=?)", id); err != nil {
				t.Fatal(err)
			}
			check := func() {
				t.Helper()
				row, err := db.GetOne(ctx, `SELECT p.enabled, m.status AS page, w.status AS button FROM live_plugin p JOIN system_menu m ON m.id=p.menu_id JOIN system_menu w ON w.id=p.write_menu_id WHERE p.id=?`, id)
				if err != nil {
					t.Fatal(err)
				}
				if len(row) == 0 || row["enabled"].Bool() != enabled || row["page"].Int() != 1 || row["button"].Int() != 2 {
					t.Fatalf("expected enabled=%v page=1 button=2, got %v", enabled, row)
				}
			}
			migrate := func(direction string) {
				t.Helper()
				sql, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "resource", "migrations", "20261202094000_live_plugin_menu_visibility."+direction+".sql"))
				if err != nil {
					t.Fatal(err)
				}
				if _, err = db.Exec(ctx, string(sql)); err != nil {
					t.Fatal(err)
				}
			}
			migrate("up")
			check()
			migrate("down")
			check()
			migrate("up")
			check()
			b.Version = 2
			if err := Install(ctx, b); err != nil {
				t.Fatal(err)
			}
			check()
		})
	}
}
