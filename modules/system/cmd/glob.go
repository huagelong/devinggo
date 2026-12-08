// Package cmd
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/main/LICENSE

package cmd

import (
	"context"
	"path/filepath"
	"sync"

	"devinggo/modules/system/pkg/cache"
	"devinggo/modules/system/pkg/redis"
	"devinggo/modules/system/pkg/utils/config"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gmode"
)

var runtimeInit sync.Once
var runtimeInitErr error

func CmdInit(ctx context.Context, parser *gcmd.Parser) error {
	initCommandConfig(ctx, parser)
	runtimeInit.Do(func() {
		runtimeInitErr = initializeMissingSQLite(ctx, g.DB())
		if runtimeInitErr != nil {
			return
		}
		if redis.Enabled(ctx) {
			if _, err := redis.GetRedis().Do(ctx, "PING"); err != nil {
				g.Log().Panicf(ctx, "failed to connect to Redis: %v", err)
			}
		}
		if err := cache.SetAdapter(ctx); err != nil {
			g.Log().Panicf(ctx, "failed to initialize cache: %v", err)
		}
	})
	return runtimeInitErr
}

func initCommandConfig(ctx context.Context, parser *gcmd.Parser) {
	once.Do(func() {
		configFile := parser.GetOpt("config").String()
		g.Log().Debug(ctx, "GetOptAll:", parser.GetOptAll())
		adapter := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
		if configFile == "" && gcmd.GetOptWithEnv("gf.gcfg.file").IsEmpty() && gcmd.GetOptWithEnv("gf.gcfg.path").IsEmpty() {
			configFile = "manifest/config/config.yaml"
		}
		if configFile != "" {
			path, err := filepath.Abs(configFile)
			if err != nil {
				g.Log().Panicf(ctx, "resolve config file %q: %v", configFile, err)
			}
			if !gfile.IsFile(path) {
				g.Log().Panicf(ctx, "%s: config file not found, please run devinggo unpack or mount a config file", path)
			}
			// GoFrame searches embedded resources before files with the same relative path.
			adapter.SetFileName(path)
		}

		configPath, _ := adapter.GetFilePath()
		g.Log().Debug(ctx, "use config file:", configPath)

		if gcmd.GetOptWithEnv("gf.gmode").IsEmpty() {
			gmode.Set(gmode.PRODUCT)
		}

		g.Log().Debug(ctx, "gmode:", gmode.Mode())

		// json格式日志
		logFormat := config.GetConfigString(ctx, "logger.format", "")
		if logFormat == "json" {
			glog.SetDefaultHandler(glog.HandlerJson)
		}

		// 异步打印日志 & 显示打印错误的文件行号, 对访问日志无效
		g.Log().SetFlags(glog.F_ASYNC | glog.F_TIME_STD | glog.F_FILE_LONG)

	})
}
