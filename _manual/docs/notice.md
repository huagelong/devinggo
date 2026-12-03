---
title: MVC 实例：公告筛选
---

## 发给 AI

```text
公告现在能按标题筛选，我想用同样的方式按备注筛选。请找出从 Vue 表单到 Go 查询条件要改哪些文件。改完检查备注留空、与其他条件组合时的结果，以及分页总数。
```

调试时可以把网络面板的参数和返回条数贴回对话，请 AI 判断条件在哪里丢失。


## 从页面追到数据库

在「公告」列表输入标题、选择类型，然后点搜索。在浏览器网络面板找到以 `/system/notice/index` 结尾的 GET 请求。下面的文件路径分别相对于 `ui/apps/backend/src` 和 `modules/system`。

1. `views/system/notice/use-notice-crud.ts` 用 `buildParams` 组装条件。标题非空时发送，类型经过 `Number` 转换，日期范围需要两个端点。回收站切换到另一个 API 函数。
2. `api/system/notice.ts` 的 `getNoticePageList` 调用 `requestClient.get`，把条件放在 `params`。前端返回值的结构由 `NoticeApi.ListResponse` 描述。
3. `api/system/notice.go` 的 `IndexNoticeReq` 嵌入 `AuthorHeader`、`PageListReq`、`SystemNoticeSearch`。资源路径 `/notice/index` 位于 system 路由组下，权限码为 `system:notice:index`。
4. `controller/system/notice.go` 的 `Index` 把分页与筛选分别传给 `service.SystemNotice().GetPageListForSearch`，没有记录时显式返回空数组，再用 `PageRes.Pack` 封装分页信息。
5. `logic/system/system_notice.go` 的 `handleSearch` 对标题加 `LIKE` 条件，对类型做等值过滤，用 `whereDateRange` 处理 `created_at`。`WithPageListReq(...).ScanAndCount(...)` 同时得到实体列表和匹配总数，再将实体转换成响应模型。

```go
if !g.IsEmpty(in.Title) {
    m = m.Where("title like ?", "%"+in.Title+"%")
}
```

## 练习：为公告增加备注筛选

前端列表项本身已包含 `remark`。在 `schemas.ts` 增加备注输入，在 `ListQuery` 和 `buildParams` 中传递非空 `remark`。Go 端给 `SystemNoticeSearch` 增加对应字段，在 `handleSearch` 增加参数化的备注条件。两处列表共用查询逻辑，普通列表与回收站都要验证。

准备三条公告，其中两条备注相同。在小分页下查询该备注，确认翻页合计两条；再叠加标题过滤，检查 `pageInfo.total` 随条件减少。清空备注重新搜索，在网络面板确认参数消失。请求参数正确但总数异常时，先检查过滤条件是否在 `ScanAndCount` 之前加入同一个查询对象。
