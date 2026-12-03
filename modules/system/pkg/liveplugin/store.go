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
		if _, err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "live-plugin:"+b.ID); err != nil {
			return err
		}
		row, err := tx.GetOne("SELECT version,menu_id FROM live_plugin WHERE id=? FOR UPDATE", b.ID)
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
		menu, err := tx.GetValue("INSERT INTO system_menu(parent_id,level,name,code,route,component,type,status,is_hidden) VALUES(1000,',0,1000,',?,?,?,?,'M',1,2) RETURNING id", b.Title, code, "plugin-"+b.ID, page)
		if err != nil {
			return err
		}
		write, err := tx.GetValue("INSERT INTO system_menu(parent_id,level,name,code,type,status,is_hidden) VALUES(?,?,?,?,'B',1,1) RETURNING id", menu.Int64(), fmt.Sprintf(",0,1000,%d,", menu.Int64()), "鍐欏叆 / Write", code+":write")
		if err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO live_plugin(id,title,description,version,page_abi,wasm,html,menu_id,write_menu_id) VALUES(?,?,?,?,?,?,?,?,?)", b.ID, b.Title, b.Description, b.Version, b.PageABI, wasm, b.HTML, menu.Int64(), write.Int64())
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
		if _, err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "live-plugin:"+id); err != nil {
			return err
		}
		row, err := tx.GetOne("SELECT write_menu_id FROM live_plugin WHERE id=? AND menu_id=? AND version=? FOR UPDATE", id, installation, version)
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

func SetEnabled(ctx context.Context, id string, enabled bool) error {
	r, err := g.DB().GetOne(ctx, "UPDATE live_plugin SET enabled=? WHERE id=? AND (page_abi=? OR NOT ?) RETURNING id", enabled, id, PageABI, enabled)
	if err != nil {
		return err
	}
	if len(r) == 0 {
		return errors.New("module not found")
	}
	return nil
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
		r, e := tx.GetOne("SELECT menu_id FROM live_plugin WHERE id=? AND enabled AND version=? AND page_abi=? FOR SHARE", id, version, PageABI)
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
		q := "SELECT state::text FROM live_plugin_state WHERE plugin_id=? AND user_id=?"
		if action == "write" {
			if _, e = tx.Exec("INSERT INTO live_plugin_state(plugin_id,user_id) VALUES(?,?) ON CONFLICT DO NOTHING", id, user); e != nil {
				return e
			}
			q += " FOR UPDATE"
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
			if _, e = tx.Exec("UPDATE live_plugin_state SET state=CAST(? AS jsonb) WHERE plugin_id=? AND user_id=?", string(out.State), id, user); e != nil {
				return e
			}
		}
		data = out.Data
		return nil
	})
	return data, err
}
