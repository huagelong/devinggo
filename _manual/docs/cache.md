---
title: 缓存
---

用一次读写练习检查键是否命中、数据库是否已经更新，以及哪些查询需要清理旧缓存。`redis.enabled` 为 `true` 时使用 Redis，为 `false` 或省略时使用主数据库。请在独立的开发环境里运行下面的示例。

如果缓存监控显示 `0`，可以直接查看[后台缓存验证步骤](#在后台查看缓存)。

## 让助手找出缓存入口

```text
我修改了一篇文章，列表还显示旧标题。请从这个页面的 Logic 查到实际读取点，列出缓存键、标签、有效期和写入后的失效位置。标清它调用的是 modules/system/pkg/cache 还是 ORM 查询缓存。用同一条开发记录复现，并记录数据库值和两次读取的值。
```

`modules/system/pkg/cache/cache.go` 的 `SetAdapter` 同时配置数据库缓存适配器、通用缓存和标签缓存。若独立测试遇到 `cache uninitialized`，先核对测试的初始化过程。`GetOrSetFunc` 命中时直接返回已有值，未命中才调用传入的函数。函数返回错误时错误会传给调用者，返回 `nil` 时跳过写入。

## 用两个键验证标签失效

以下片段可放在已初始化缓存的开发服务中，调用处传入 `ctx`，函数返回 `error`。引入 `time` 和 `devinggo/modules/system/pkg/cache`。先记下两个键的初始状态，练习中同时给详情和列表打上同一个标签。

```go
const tag = "demo:articles:42"
for _, key := range []string{"demo:article:42", "demo:articles:page:1"} {
    if err := cache.Set(ctx, key, "旧标题", 5*time.Minute, tag); err != nil {
        return err
    }
}
```

用 `cache.Get(ctx, key)` 分别读取两个键，两者都应返回「旧标题」。更新开发库中的标题，等事务提交成功后，再执行下面的操作。

```go
if err := cache.RemoveByTag(ctx, tag); err != nil {
    return err
}
```

用 `cache.Contains(ctx, key)` 逐一检查，预期两个键都消失。回到业务读取入口，第一次应从数据库取得新标题。再读一次，检查查询日志和返回值。若只改了详情页，列表缓存仍可能留着旧标题或旧的分页总数。

## 把演示键换成真实查询键

详情键需要区分业务对象。列表键还要区分页码、筛选和排序。查询结果随用户或租户变化时，把对应范围也放进键。用两个独立用户做测试，让两人拥有不同的可见记录，先后打开相同筛选条件，两次结果应各自符合授权范围。

练习完成后按演示标签清理。若业务层手动缓存已失效而页面仍旧，沿请求回到 DAO，检查 ORM 查询是否另设了缓存。对照 `modules/system/pkg/cache/adapter.go`、`tag_cache.go` 和实际 Logic，记录是哪次读取返回了旧值。

## 在后台查看缓存

打开「系统管理 > 数据 > 缓存监控」。数据库模式显示有效缓存键数，Redis 模式显示版本、内存和命中率等指标。两种模式都能搜索和查看缓存键，也能删除指定键。

数据库模式显示 `0` 时，当前没有可列出的有效缓存键。过期键、登录会话和令牌都不计入。`settings.enableGlobalDbCache` 默认关闭。要在开发环境验证普通业务查询产生的缓存，可将其设为 `true`，重启后端，打开「用户管理」，再回到「缓存监控」刷新。
