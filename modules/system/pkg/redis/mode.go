package redis

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

func Enabled(ctx context.Context) bool {
	return g.Cfg().MustGet(ctx, "redis.enabled", false).Bool()
}
