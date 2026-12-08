package cmd

import (
	"context"
	"crypto/ed25519"
	"devinggo/modules/system/pkg/liveplugin"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/os/gcmd"
	"os"
	"os/exec"
	"path/filepath"
)

var PluginBuild = &gcmd.Command{Name: "plugin:build", Usage: "plugin:build -dir <plugin directory> -out <package.zip>", Brief: "编译并签名插件", Func: func(ctx context.Context, p *gcmd.Parser) error {
	dir := p.GetOpt("dir").String()
	out := p.GetOpt("out").String()
	if dir == "" || out == "" {
		return errors.New("specify -dir and -out")
	}
	seed, err := base64.StdEncoding.DecodeString(os.Getenv("DEVINGGO_PLUGIN_SIGNING_SEED"))
	if err != nil || len(seed) != ed25519.SeedSize {
		return errors.New("DEVINGGO_PLUGIN_SIGNING_SEED requires a base64-encoded 32-byte seed")
	}
	key := ed25519.NewKeyFromSeed(seed)
	manifest, err := os.ReadFile(filepath.Join(dir, liveplugin.ManifestFilename))
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "devinggo-plugin-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	html, err := buildPluginPage(ctx, dir, tmp)
	if err != nil {
		return err
	}
	artifact := filepath.Join(tmp, "backend.wasm")
	cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-ldflags=-s -w", "-o", artifact, "./backend")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=wasip1", "GOARCH=wasm")
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
		return err
	}
	wasm, err := os.ReadFile(artifact)
	if err != nil {
		return err
	}
	data, err := liveplugin.Pack(manifest, wasm, html, key)
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, data, 0644); err != nil {
		return err
	}
	fmt.Printf("Package %s built. Publisher public key: %s\n", out, base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)))
	return nil
}}

func buildPluginPage(ctx context.Context, dir, tmp string) ([]byte, error) {
	entry := filepath.Join(dir, "frontend", "main.ts")
	if _, err := os.Stat(entry); errors.Is(err, os.ErrNotExist) {
		return os.ReadFile(filepath.Join(dir, "index.html"))
	} else if err != nil {
		return nil, err
	}
	out := filepath.Join(tmp, "index.html")
	cmd := exec.CommandContext(ctx, "node", filepath.Join("ui", "scripts", "build-plugin.mjs"), entry, out)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("build Vue plugin page (run from project root after pnpm --dir ui install): %w", err)
	}
	return os.ReadFile(out)
}
