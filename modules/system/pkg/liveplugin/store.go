package liveplugin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

const page = "system/livePlugin/index"

func Install(ctx context.Context, b Bundle) error {
	if _, err := Run(ctx, b.Wasm, Request{Action: "probe"}); err != nil {
		return fmt.Errorf("module probe: %w", err)
	}
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// Serialize concurrent first installs as well as upgrades of the same module.
		if err := lockAdministration(tx, b.ID); err != nil {
			return err
		}
		row, err := tx.GetOne("SELECT version,menu_id FROM live_plugin WHERE id=?"+lockClause(tx, " FOR UPDATE"), b.ID)
		if err != nil {
			return err
		}
		wasm := base64.StdEncoding.EncodeToString(b.Wasm)
		if len(row) > 0 {
			if row["version"].Int() >= b.Version {
				return errors.New("version must increase")
			}
			if _, err = tx.Exec("UPDATE system_menu SET name=? WHERE id=?", b.Title, row["menu_id"].Int64()); err != nil {
				return err
			}
			_, err = tx.Exec("UPDATE live_plugin SET title=?, description=?, version=?, page_abi=?, wasm=?, html=? WHERE id=?", b.Title, b.Description, b.Version, b.PageABI, wasm, b.HTML, b.ID)
			return err
		}
		code := "plugin:" + b.ID
		menu, err := tx.InsertAndGetId("system_menu", g.Map{
			"parent_id": 1000, "level": ",0,1000,", "name": b.Title, "code": code,
			"route": "plugin-" + b.ID, "component": page, "type": "M", "status": 1, "is_hidden": 2,
		})
		if err != nil {
			return err
		}
		write, err := tx.InsertAndGetId("system_menu", g.Map{
			"parent_id": menu, "level": fmt.Sprintf(",0,1000,%d,", menu), "name": "写入 / Write",
			"code": code + ":write", "type": "B", "status": 1, "is_hidden": 1,
		})
		if err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO live_plugin(id,title,description,version,page_abi,wasm,html,menu_id,write_menu_id) VALUES(?,?,?,?,?,?,?,?,?)", b.ID, b.Title, b.Description, b.Version, b.PageABI, wasm, b.HTML, menu, write)
		return err
	})
	if err == nil {
		retireBefore(b.ID, b.Version)
	}
	return err
}

// Delete removes only the installation and version confirmed by the administrator.
func Delete(ctx context.Context, id string, installation int64, version int) error {
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := lockAdministration(tx, id); err != nil {
			return err
		}
		row, err := tx.GetOne("SELECT write_menu_id FROM live_plugin WHERE id=? AND menu_id=? AND version=?"+lockClause(tx, " FOR UPDATE"), id, installation, version)
		if err != nil {
			return err
		}
		if len(row) == 0 {
			return errors.New("plugin changed or removed; refresh the list")
		}
		write := row["write_menu_id"].Int64()
		if _, err = tx.Exec("DELETE FROM live_plugin_state WHERE plugin_id=?", id); err != nil {
			return err
		}
		if _, err = tx.Exec("DELETE FROM system_role_menu WHERE menu_id IN (?,?)", installation, write); err != nil {
			return err
		}
		if _, err = tx.Exec("DELETE FROM live_plugin_repaired_read_menu WHERE menu_id=?", installation); err != nil {
			return err
		}
		if _, err = tx.Exec("DELETE FROM live_plugin WHERE id=?", id); err != nil {
			return err
		}
		_, err = tx.Exec("DELETE FROM system_menu WHERE id IN (?,?)", installation, write)
		return err
	})
	if err == nil {
		if value, ok := programs.LoadAndDelete(id); ok {
			slot := value.(*programSlot)
			slot.Lock()
			if slot.program != nil {
				slot.program.runtime.Close(context.Background())
				slot.program = nil
			}
			slot.Unlock()
		}
	}
	return err
}

func lockAdministration(tx gdb.TX, id string) error {
	switch tx.GetDB().GetConfig().Type {
	case "sqlite":
		// Acquire SQLite's write lock before taking a read snapshot.
		_, err := tx.Exec("UPDATE live_plugin_admin_lock SET id=id WHERE id=1")
		return err
	case "mysql":
		_, err := tx.GetValue("SELECT id FROM live_plugin_admin_lock WHERE id=1 FOR UPDATE")
		return err
	default:
		_, err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "live-plugin:"+id)
		return err
	}
}

func lockClause(tx gdb.TX, clause string) string {
	if tx.GetDB().GetConfig().Type == "sqlite" {
		return ""
	}
	return clause
}

func SetEnabled(ctx context.Context, id string, enabled bool) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if tx.GetDB().GetConfig().Type == "sqlite" {
			if err := lockAdministration(tx, id); err != nil {
				return err
			}
		}
		row, err := tx.GetOne("SELECT id FROM live_plugin WHERE id=? AND (page_abi=? OR NOT ?)"+lockClause(tx, " FOR UPDATE"), id, PageABI, enabled)
		if err != nil {
			return err
		}
		if len(row) == 0 {
			return errors.New("module not found")
		}
		_, err = tx.Exec("UPDATE live_plugin SET enabled=? WHERE id=?", enabled, id)
		return err
	})
}

func Call(ctx context.Context, id string, user int64, version int, action string, input json.RawMessage) (json.RawMessage, error) {
	if user <= 0 || len(input) > 64<<10 || (action != "read" && action != "write") {
		return nil, errors.New("invalid module request")
	}
	ctx, release, err := admit(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	var data json.RawMessage
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if tx.GetDB().GetConfig().Type == "sqlite" && action == "write" {
			if err := lockAdministration(tx, id); err != nil {
				return err
			}
		}
		r, e := tx.GetOne("SELECT menu_id FROM live_plugin WHERE id=? AND enabled AND version=? AND page_abi=?"+lockClause(tx, " FOR SHARE"), id, version, PageABI)
		if e != nil {
			return e
		}
		if len(r) == 0 {
			return errors.New("module unavailable or page version expired")
		}
		loadCode := func() ([]byte, error) {
			value, err := tx.GetValue("SELECT wasm FROM live_plugin WHERE id=?", id)
			if err != nil {
				return nil, err
			}
			return base64.StdEncoding.DecodeString(value.String())
		}
		q := "SELECT state FROM live_plugin_state WHERE plugin_id=? AND user_id=?"
		insert := "INSERT INTO live_plugin_state(plugin_id,user_id) VALUES(?,?) ON CONFLICT DO NOTHING"
		if tx.GetDB().GetConfig().Type == "mysql" {
			insert = "INSERT INTO live_plugin_state(plugin_id,user_id) VALUES(?,?) ON DUPLICATE KEY UPDATE user_id=live_plugin_state.user_id"
		}
		if action == "write" {
			if _, e = tx.Exec(insert, id, user); e != nil {
				return e
			}
			q += lockClause(tx, " FOR UPDATE")
		}
		state, e := tx.GetValue(q, id, user)
		if e != nil {
			return e
		}
		var prior json.RawMessage
		if state != nil {
			prior = json.RawMessage(state.String())
		}
		program, releaseProgram, e := deployedProgram(ctx, id, version, r["menu_id"].Int64(), loadCode)
		if e != nil {
			return e
		}
		defer releaseProgram()
		out, e := program.run(ctx, Request{action, prior, input})
		if e != nil {
			return e
		}
		if len(out.State) > 0 {
			if _, e = tx.Exec("UPDATE live_plugin_state SET state=? WHERE plugin_id=? AND user_id=?", string(out.State), id, user); e != nil {
				return e
			}
		}
		data = out.Data
		return nil
	})
	return data, err
}
