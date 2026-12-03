//go:build integration

package system

import (
	"testing"

	"devinggo/modules/system/model/req"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

// Run with GF_GCFG_PATH pointing at a local development database configuration.
func TestPostgresListDateFilters(t *testing.T) {
	ctx := t.Context()
	dates := []string{"2026-12-02", "2026-12-19"}
	menu := NewSystemMenu()
	if _, err := menu.GetTreeList(ctx, &req.SystemMenuSearch{CreatedAt: dates}); err != nil {
		t.Fatal(err)
	}
	if _, err := menu.GetRecycleTreeList(ctx, &req.SystemMenuSearch{CreatedAt: dates, Recycle: true}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		search func() (*gdb.Model, error)
	}{
		{"application", func() (*gdb.Model, error) {
			return NewSystemApp().handleSearch(ctx, &req.SystemAppSearch{CreatedAt: dates})
		}},
		{"api", func() (*gdb.Model, error) {
			return NewSystemApi().handleSearch(ctx, &req.SystemApiSearch{CreatedAt: dates})
		}},
		{"api group", func() (*gdb.Model, error) {
			return NewSystemApiGroup().handleSearch(ctx, &req.SystemApiGroupSearch{CreatedAt: dates})
		}},
		{"dictionary type", func() (*gdb.Model, error) {
			return NewSystemDictType().handleSearch(ctx, &req.SystemDictTypeSearch{CreatedAt: dates})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := tc.search()
			if err != nil {
				t.Fatal(err)
			}
			n, err := m.Where("(created_at < ? OR created_at >= ?)", "2026-12-02 00:00:00", "2026-12-20 00:00:00").Count()
			if err != nil {
				t.Fatal(err)
			}
			if n != 0 {
				t.Errorf("query included %d records outside the selected dates", n)
			}
		})
	}
}
