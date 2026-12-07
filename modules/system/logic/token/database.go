package token

import (
	"context"
	"time"

	"devinggo/modules/system/model"
	"devinggo/modules/system/myerror"
	"devinggo/modules/system/pkg/utils/config"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

const tokenTable = "system_runtime_token"

func databaseTokens(ctx context.Context) *gdb.Model {
	return g.DB().Model(tokenTable).Ctx(ctx)
}

func storeDatabaseToken(ctx context.Context, key, app string, user int64, token *Token, multi bool) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		tokens := tx.Model(tokenTable)
		if !multi {
			if _, err := tx.Model("system_runtime_token_owner").Data(g.Map{"app_id": app, "user_id": user}).
				OnConflict("app_id", "user_id").Save(); err != nil {
				return err
			}
			if _, err := tokens.Clone().Where("app_id", app).Where("user_id", user).Delete(); err != nil {
				return err
			}
		}
		_, err := tokens.Data(g.Map{
			"token_key": key, "app_id": app, "user_id": user, "expires_at": token.ExpireAt,
			"refreshed_at": token.RefreshAt, "refresh_count": token.RefreshCount,
		}).OnConflict("token_key").Save()
		return err
	})
}

func revokeDatabaseTokens(ctx context.Context, user int64, app string) error {
	tokens := databaseTokens(ctx).Where("user_id", user)
	if app != "" {
		tokens = tokens.Where("app_id", app)
	}
	_, err := tokens.Delete()
	return err
}

func validateDatabaseToken(ctx context.Context, key, app string, user *model.Identity) (*model.Identity, error) {
	now := time.Now().Unix()
	current := databaseTokens(ctx).Master().Where("token_key", key).Where("app_id", app).
		Where("user_id", user.Id).WhereGT("expires_at", now)
	row, err := current.Clone().One()
	if err != nil {
		return nil, err
	}
	if row.IsEmpty() {
		return nil, myerror.ValidationFailed(ctx, "token验证失败")
	}
	refreshCount := row["refresh_count"].Int64()
	refreshAt := row["refreshed_at"].Int64()
	maxRefresh := config.GetConfigInt64(ctx, "token.maxRefreshTimes", -1)
	if config.GetConfigBool(ctx, "token.autoRefresh", true) &&
		(maxRefresh == -1 || refreshCount < maxRefresh) &&
		refreshAt+config.GetConfigInt64(ctx, "token.refreshInterval", 86400) <= now {
		_, err = current.Where("refresh_count", refreshCount).Update(g.Map{
			"expires_at":   now + config.GetConfigInt64(ctx, "token.expires", 604800),
			"refreshed_at": now, "refresh_count": refreshCount + 1,
		})
		if err != nil {
			return nil, err
		}
	}
	return user, nil
}
