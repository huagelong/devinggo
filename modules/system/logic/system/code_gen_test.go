package system

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"devinggo/modules/system/model/req"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/stretchr/testify/require"
)

func TestCodeGenImportsSameTableNameFromDifferentSources(t *testing.T) {
	const subprocess = "DEVINGGO_CODE_GEN_SOURCE_TEST"
	if os.Getenv(subprocess) == "" {
		exe, err := os.Executable()
		require.NoError(t, err)
		cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestCodeGenImportsSameTableNameFromDifferentSources$")
		cmd.Env = append(os.Environ(), subprocess+"=1")
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", output)
		return
	}

	ctx := t.Context()
	originalAdapter := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent("{}")
	require.NoError(t, err)
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(originalAdapter) })

	dir := t.TempDir()
	sources := []string{"default", "secondary"}
	for _, source := range sources {
		original := gdb.GetConfig(source)
		link := "sqlite::@file(" + filepath.ToSlash(filepath.Join(dir, source+".sqlite")) + ")"
		require.NoError(t, gdb.SetConfigGroup(source, gdb.ConfigGroup{{Link: link}}))
		t.Cleanup(func() { require.NoError(t, gdb.SetConfigGroup(source, original)) })
	}
	for _, source := range sources {
		db, err := gdb.Instance(source)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, db.Close(context.Background())) })
		if source == "default" {
			for _, name := range []string{"20261203110000_baseline.up.sql", "20261207120000_code_gen_source.up.sql", "20261207160000_code_gen_source_unique.up.sql"} {
				ddl, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "resource", "migrations", "sqlite", name))
				require.NoError(t, err)
				_, err = db.Exec(ctx, string(ddl))
				require.NoError(t, err)
			}
			appDB := g.DB()
			t.Cleanup(func() { require.NoError(t, appDB.Close(context.Background())) })
		}
		_, err = db.Exec(ctx, "CREATE TABLE shared_schema_name (id INTEGER PRIMARY KEY, "+source+"_only TEXT)")
		require.NoError(t, err)
	}

	generator := NewCodeGen()
	for _, source := range []string{"", "default", "secondary", "secondary"} {
		require.NoError(t, generator.LoadTable(ctx, &req.CodeGenLoadTable{
			Source: source,
			Names:  []req.CodeGenLoadTableItem{{Name: "shared_schema_name"}},
		}, 1))
	}

	type importedTable struct {
		ID     int64
		Source string
	}
	var tables []importedTable
	require.NoError(t, g.DB().Model("code_gen_tables").Ctx(ctx).
		Where("table_name", "shared_schema_name").OrderAsc("source").Scan(&tables))
	require.Len(t, tables, 2)
	for i, source := range []string{"default", "secondary"} {
		require.Equal(t, source, tables[i].Source)
		fields, err := g.DB().Model("code_gen_fields").Ctx(ctx).
			Where("table_id", tables[i].ID).Array("column_name")
		require.NoError(t, err)
		require.Len(t, fields, 2)
		require.ElementsMatch(t, []string{"id", source + "_only"}, []string{fields[0].String(), fields[1].String()})
	}

	require.NoError(t, generator.SyncTable(ctx, tables[1].ID, 1))

	archive, err := generator.GenerateCode(ctx, fmt.Sprintf("%d,%d", tables[0].ID, tables[1].ID))
	require.NoError(t, err)
	zipFile, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	require.NoError(t, err)
	require.Len(t, zipFile.File, 10)
	names := make(map[string]bool, len(zipFile.File))
	for _, file := range zipFile.File {
		require.False(t, names[file.Name], "duplicate ZIP entry %s", file.Name)
		names[file.Name] = true
	}
	for source, field := range map[string]string{"default": "DefaultOnly", "secondary": "SecondaryOnly"} {
		entry, err := zipFile.Open("source-" + source + "/shared_schema_name/entity/shared_schema_name.go")
		require.NoError(t, err)
		body, err := io.ReadAll(entry)
		require.NoError(t, entry.Close())
		require.NoError(t, err)
		require.Contains(t, string(body), field)
	}

	single, err := generator.GenerateCode(ctx, fmt.Sprint(tables[0].ID))
	require.NoError(t, err)
	singleZip, err := zip.NewReader(bytes.NewReader(single), int64(len(single)))
	require.NoError(t, err)
	entry, err := singleZip.Open("shared_schema_name/entity/shared_schema_name.go")
	require.NoError(t, err)
	require.NoError(t, entry.Close())
}
