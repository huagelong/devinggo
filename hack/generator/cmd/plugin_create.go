package cmd

import (
	"context"
	"devinggo/examples/plugins/notes"
	"devinggo/modules/system/pkg/liveplugin"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/os/gcmd"
	"os"
	"path/filepath"
)

var PluginCreate = &gcmd.Command{
	Name: "plugin:create", Usage: "plugin:create -name <plugin-id>", Brief: "从示例创建插件",
	Arguments: []gcmd.Argument{{Name: "name", Short: "n", Brief: "插件标识"}},
	Func: func(ctx context.Context, parser *gcmd.Parser) error {
		return createPlugin(parser.GetOpt("name").String())
	},
}

func createPlugin(id string) error {
	if !liveplugin.ValidID.MatchString(id) || id == "system" || id == "api" {
		return errors.New("invalid plugin id")
	}
	if err := os.MkdirAll("plugins", 0755); err != nil {
		return err
	}
	dir := filepath.Join("plugins", id)
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	for _, name := range []string{
		liveplugin.ManifestFilename, "frontend/App.vue", "frontend/crud.json",
		"frontend/main.ts", "frontend/api.ts", "backend/main.go",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0755); err != nil {
			return err
		}
		src, err := notes.Starter.ReadFile(name)
		if err != nil {
			return err
		}
		if name == liveplugin.ManifestFilename {
			src, err = json.MarshalIndent(liveplugin.Manifest{ABI: 1, PageABI: liveplugin.PageABI, ID: id, Title: id, Description: "Describe this plugin", Version: 1}, "", "  ")
			if err != nil {
				return err
			}
		}
		if err = os.WriteFile(filepath.Join(dir, name), src, 0644); err != nil {
			return fmt.Errorf("create %s: %w", name, err)
		}
	}
	return nil
}
