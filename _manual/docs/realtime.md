---
title: WebSocket 与缓存
---

## 让 AI 接入实时通知

```text
请用项目已有的 Pusher 协议实现，带我在开发环境订阅一条测试通知。从 modules/system/router/websocket/router.go 开始，找到前端连接配置、应用 key 的来源、WsAuth 和频道订阅规则。提供连接、订阅、推送的一次完整观测，以及断开重连后如何确认收到下一条消息。
```

路由由 `group.ALL("/app/*", websocket.WsPage)` 和 `WsAuth` 绑定，协议与前端连接示例见 `modules/system/pkg/websocket/README.md`。按浏览器网络面板顺序检查握手、订阅响应和业务事件。涉及多实例时，用两个节点分别连接与推送，要求 AI 对照 `pubsub.go` 的跨节点传播路径定位本节点能收到、另一节点收不到的问题。

## 让 AI 修改一项缓存

```text
某个列表修改后仍显示旧值。请从它的 Logic 查询定位缓存入口，记录实际键、有效期、用户或租户范围、标签和写操作的失效时机。给我最小修复和两个独立用户的测试结果。
```

`modules/system/pkg/cache` 提供 Redis 缓存和按标签失效能力，`modules/system/pkg/orm` 也有查询缓存相关逻辑。先确认目标查询实际走哪条路径。在独立开发数据上依次读、改、再读，记录数据库提交与页面刷新结果。对分页列表额外改变一条记录的筛选字段，验证旧筛选结果、总数和新筛选结果均更新。
