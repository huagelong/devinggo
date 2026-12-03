package system

import (
	"context"
	"crypto/ed25519"
	api "devinggo/modules/system/api/system"
	"devinggo/modules/system/codes"
	"devinggo/modules/system/pkg/contexts"
	"devinggo/modules/system/pkg/liveplugin"
	"devinggo/modules/system/service"
	"encoding/base64"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"io"
	"os"
)

func (c *systemModulesController) DeployPlugin(ctx context.Context, in *api.DeployPluginReq) (*api.PluginOK, error) {
	key, err := base64.StdEncoding.DecodeString(os.Getenv("DEVINGGO_PLUGIN_PUBLIC_KEY"))
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, errors.New("configure DEVINGGO_PLUGIN_PUBLIC_KEY before installing plugins")
	}
	f, err := in.File.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, liveplugin.MaxPackage+1))
	if err != nil {
		return nil, err
	}
	b, err := liveplugin.Open(raw, key)
	if err != nil {
		return nil, err
	}
	return &api.PluginOK{}, liveplugin.Install(ctx, b)
}
func (c *systemModulesController) PluginList(ctx context.Context, in *api.PluginListReq) (*api.PluginListRes, error) {
	rows, err := g.DB().GetAll(ctx, "SELECT id,title,description,menu_id AS installation,version,enabled,(page_abi <> ?) AS upgrade_required FROM live_plugin ORDER BY id", liveplugin.PageABI)
	if err != nil {
		return nil, err
	}
	return &api.PluginListRes{Items: rows.List()}, nil
}
func (c *systemModulesController) DeletePlugin(ctx context.Context, in *api.DeletePluginReq) (*api.PluginOK, error) {
	return &api.PluginOK{}, liveplugin.Delete(ctx, in.ID, in.Installation, in.Version)
}
func (c *systemModulesController) EnablePlugin(ctx context.Context, in *api.EnablePluginReq) (*api.PluginOK, error) {
	return &api.PluginOK{}, liveplugin.SetEnabled(ctx, in.ID, *in.Enabled)
}
func pluginPermission(ctx context.Context, id string, write bool) error {
	if !liveplugin.ValidID.MatchString(id) {
		return errors.New("invalid plugin id")
	}
	code := "plugin:" + id
	if write {
		code += ":write"
	}
	contexts.SetPermission(ctx, code)
	if !service.SystemRole().Verify(g.RequestFromCtx(ctx)) {
		return gerror.NewCode(codes.CodeForbidden, "permission denied")
	}
	return nil
}
func (c *systemModulesController) PluginPage(ctx context.Context, in *api.PluginPageReq) (*api.PluginPageRes, error) {
	if err := pluginPermission(ctx, in.ID, false); err != nil {
		return nil, err
	}
	r, err := g.DB().GetOne(ctx, "SELECT title,version,html,page_abi FROM live_plugin WHERE id=? AND enabled", in.ID)
	if err != nil {
		return nil, err
	}
	if len(r) == 0 {
		return nil, errors.New("module unavailable")
	}
	if r["page_abi"].Int() != liveplugin.PageABI {
		return nil, errors.New("plugin page protocol requires upgrade")
	}
	return &api.PluginPageRes{Title: r["title"].String(), Version: r["version"].Int(), HTML: r["html"].String()}, nil
}
func (c *systemModulesController) PluginCall(ctx context.Context, in *api.PluginCallReq) (*api.PluginCallRes, error) {
	if err := pluginPermission(ctx, in.ID, false); err != nil {
		return nil, err
	}
	if in.Action == "write" {
		if err := pluginPermission(ctx, in.ID, true); err != nil {
			return nil, err
		}
	}
	data, err := liveplugin.Call(ctx, in.ID, contexts.GetUserId(ctx), in.Version, in.Action, in.Input)
	return &api.PluginCallRes{Result: data}, err
}
