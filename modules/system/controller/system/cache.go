// Package system
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/main/LICENSE

package system

import (
	"context"

	"devinggo/modules/system/api/system"
	"devinggo/modules/system/controller/base"
	"devinggo/modules/system/model/res"
	"devinggo/modules/system/pkg/cache"
	"devinggo/modules/system/pkg/redis"

	"github.com/gogf/gf/v2/util/gconv"
)

var (
	CacheController = cacheController{}
)

type cacheController struct {
	base.BaseController
}

func (c *cacheController) GetCacheInfo(ctx context.Context, in *system.GetCacheInfoReq) (out *system.GetCacheInfoRes, err error) {
	out = &system.GetCacheInfoRes{}
	keys, err := cache.GetKeys(ctx)
	if err != nil {
		return
	}
	if keys == nil {
		keys = []string{}
	}
	out.Data = res.CacheInfo{Backend: "database", Keys: keys}
	if !redis.Enabled(ctx) {
		return
	}
	infoArr, err := cache.GetInfo(ctx)
	if err != nil {
		return
	}
	var infoServer = infoArr["Server"]
	var infoPersistence = infoArr["Persistence"]
	var infoMemory = infoArr["Memory"]
	var infoClients = infoArr["Clients"]
	var infoStats = infoArr["Stats"]
	redisMode := "单机"
	if gconv.String(infoServer["redis_mode"]) != "standalone" {
		redisMode = "集群"
	}
	aofEnabled := "关闭"
	if gconv.Int(infoPersistence["aof_enabled"]) != 0 {
		aofEnabled = "开启"
	}

	// 计算命中率
	hits := gconv.Float64(infoStats["keyspace_hits"])
	misses := gconv.Float64(infoStats["keyspace_misses"])
	hitRate := float64(0)
	if hits+misses > 0 {
		hitRate = hits / (hits + misses) * 100
	}

	out.Data.Backend = "redis"
	out.Data.Server = &res.ServerInfo{
		Version:          gconv.String(infoServer["redis_version"]),
		RedisMode:        redisMode,
		RunDays:          gconv.String(infoServer["uptime_in_days"]),
		AofEnabled:       aofEnabled,
		UseMemory:        gconv.String(infoMemory["used_memory_human"]),
		Port:             gconv.String(infoServer["tcp_port"]),
		Clients:          gconv.String(infoClients["connected_clients"]),
		ExpiredKeys:      gconv.String(infoStats["expired_keys"]),
		SysTotalKeys:     len(keys),
		Qps:              gconv.String(infoStats["instantaneous_ops_per_sec"]),
		HitRate:          hitRate,
		BlockedClients:   gconv.String(infoClients["blocked_clients"]),
		RejectedConn:     gconv.String(infoStats["rejected_connections"]),
		MemoryPeak:       gconv.String(infoMemory["used_memory_peak_human"]),
		MemFragmentRatio: gconv.String(infoMemory["mem_fragmentation_ratio"]),
		TotalCommands:    gconv.String(infoStats["total_commands_processed"]),
	}
	return
}

func (c *cacheController) ViewCache(ctx context.Context, in *system.ViewCacheReq) (out *system.ViewCacheRes, err error) {
	out = &system.ViewCacheRes{}

	if !redis.Enabled(ctx) {
		value, err := cache.Get(ctx, in.Key)
		if err != nil {
			return nil, err
		}
		out.Content = value.String()
		return out, nil
	}
	keyTypeResult, err := cache.GetRedisClient().Do(ctx, "TYPE", in.Key)
	if err != nil {
		return
	}
	keyType := keyTypeResult.String()

	var content string
	switch keyType {
	case "string":
		rs, err := cache.Get(ctx, in.Key)
		if err != nil {
			return nil, err
		}
		content = rs.String()
	case "hash":
		rs, err := cache.GetRedisClient().Do(ctx, "HGETALL", in.Key)
		if err != nil {
			return nil, err
		}
		content = rs.String()
	case "list":
		rs, err := cache.GetRedisClient().Do(ctx, "LRANGE", in.Key, 0, -1)
		if err != nil {
			return nil, err
		}
		content = rs.String()
	case "set":
		rs, err := cache.GetRedisClient().Do(ctx, "SMEMBERS", in.Key)
		if err != nil {
			return nil, err
		}
		content = rs.String()
	case "zset":
		rs, err := cache.GetRedisClient().Do(ctx, "ZRANGE", in.Key, 0, -1, "WITHSCORES")
		if err != nil {
			return nil, err
		}
		content = rs.String()
	case "none":
		content = ""
	default:
		rs, err := cache.Get(ctx, in.Key)
		if err != nil {
			return nil, err
		}
		content = rs.String()
	}

	out.Content = content
	return
}

func (c *cacheController) DeleteCache(ctx context.Context, in *system.DeleteCacheReq) (out *system.DeleteCacheRes, err error) {
	out = &system.DeleteCacheRes{}
	_, err = cache.Remove(ctx, in.Key)
	if err != nil {
		return
	}
	return
}

func (c *cacheController) DeleteAllCache(ctx context.Context, in *system.DeleteAllCacheReq) (out *system.DeleteAllCacheRes, err error) {
	err = cache.ClearCacheAll(ctx)
	if err != nil {
		return
	}
	return
}
