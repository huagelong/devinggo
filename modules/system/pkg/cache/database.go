package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

const databaseCacheTable = "system_runtime_cache"
const databaseTagTable = "system_runtime_cache_tag"

func databaseCacheKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func databaseCacheExpiry(duration time.Duration) int64 {
	if duration == 0 {
		return 0
	}
	return time.Now().Add(duration).UnixMilli()
}

func liveDatabaseCache(ctx context.Context) *gdb.Model {
	return g.DB().Model(databaseCacheTable).Ctx(ctx).Master().
		Where("(expires_at = 0 OR expires_at > ?)", time.Now().UnixMilli())
}

func writeDatabaseCache(ctx context.Context, key string, value any, duration time.Duration, tags []any, onlyNew bool) (bool, error) {
	hash := databaseCacheKey(key)
	entry := g.Map{"cache_key": hash, "key_name": key, "cache_data": gconv.String(value), "expires_at": databaseCacheExpiry(duration)}
	written := false
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		switch {
		case onlyNew:
			if _, err := tx.Model(databaseCacheTable).Where("cache_key", hash).
				Where("expires_at > 0 AND expires_at <= ?", time.Now().UnixMilli()).Delete(); err != nil {
				return err
			}
			result, err := tx.Model(databaseCacheTable).Data(entry).InsertIgnore()
			if err != nil {
				return err
			}
			affected, err := result.RowsAffected()
			if err != nil || affected == 0 {
				return err
			}
		default:
			if _, err := tx.Model(databaseCacheTable).Data(entry).OnConflict("cache_key").Save(); err != nil {
				return err
			}
			if _, err := tx.Model(databaseTagTable).Where("cache_key", hash).Delete(); err != nil {
				return err
			}
		}
		for _, tag := range gconv.Strings(tags) {
			if tag == "" {
				continue
			}
			if _, err := tx.Model(databaseTagTable).Data(g.Map{"cache_key": hash, "tag_name": tag}).InsertIgnore(); err != nil {
				return err
			}
		}
		written = true
		return nil
	})
	return written && err == nil, err
}
