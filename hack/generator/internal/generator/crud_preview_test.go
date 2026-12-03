package generator

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCRUDPreviewLeavesWorkspaceUnchanged(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"internal/model/entity/blog_post.go":                  "package entity\ntype BlogPost struct {\n Title string `json:\"title\" orm:\"title\"`\n}\n",
		"modules/blog/router/blog/router.go":                  "group.Bind(\n\t\tblog.TestController,\n)\n",
		"modules/blog/service/system.go":                      "package service\n",
		"ui/apps/backend/src/locales/langs/en-US/system.json": "{}",
		"ui/apps/backend/src/locales/langs/zh-CN/system.json": "{}",
	}
	for name, content := range files {
		filename := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := func() map[string]string {
		t.Helper()
		result := map[string]string{}
		err := fs.WalkDir(os.DirFS(root), ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				result[path] = "directory"
				return nil
			}
			data, err := fs.ReadFile(os.DirFS(root), path)
			result[path] = string(data)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	before := snapshot()
	gen, err := NewCRUDGenerator("blog", "blog_post", "文章")
	if err != nil {
		t.Fatal(err)
	}
	gen.WorkDir = root
	gen.SetDryRun(true)
	gen.SetGenerateFrontend(true)
	gen.SetForce(true)
	if err := gen.Generate(); err != nil {
		t.Fatal(err)
	}
	if len(gen.GeneratedFiles) == 0 {
		t.Fatal("expected planned output files")
	}
	if !reflect.DeepEqual(before, snapshot()) {
		t.Fatal("CRUD preview modified workspace")
	}
}
