---
title: WebSocket 实时通知
---

先用一个公开测试频道跑通页面订阅，再接入业务事件。浏览器网络面板可以分别看到连接握手、订阅确认和事件帧。实时通知涉及用户私有数据时，使用需要授权的频道。

## 从后台现有连接开始

```text
我想让开发后台的两个页面收到同一条测试通知。请复用 usePusher，给出连接地址、应用 key 的配置来源和订阅代码。推送只包含测试文本。把握手结果、订阅确认和两个页面收到的事件分别记下来。
```

`ui/apps/backend/src/composables/pusher/use-pusher.ts` 复用一个 Pusher 客户端。它从 `VITE_PUSHER_APP_KEY` 读取应用 key，默认值是 `system`。主机默认取页面所在主机，WS 与 WSS 端口默认 `8070`，HTTPS 页面会启用 TLS。实际部署经过反向代理时，核对浏览器连接的主机和端口。Go 路由位于 `modules/system/router/websocket/router.go`，路径是 `/app/*`。

## 在 Vue 页面订阅测试频道

把这段代码放在专用于本次练习的页面组件中，打开两个标签页。示例约定频道名 `demo-notices`、事件名 `notice.updated`。让助手按同一名称从开发服务发出一次事件。

```ts
import { onMounted, onUnmounted } from 'vue';
import { usePusher } from '#/composables/pusher/use-pusher';

const { subscribe, bind, unsubscribe } = usePusher();
let unbind: (() => void) | undefined;
onMounted(() => {
  const channel = subscribe('demo-notices');
  unbind = bind(channel, 'notice.updated', (data) => console.log(data));
});
onUnmounted(() => {
  unbind?.();
  unsubscribe('demo-notices');
});
```

同一页面上的多个组件共用一个频道时，应由共同的拥有者管理频道订阅，各组件卸载时解除自己的事件回调。关闭其中一个独立标签页，再发送一次事件，确认另一个页面仍收到。断开并重新连接后，用新的测试文本检查订阅是否恢复。

## 从 Go 服务发出事件

在已初始化 WebSocket 的开发服务中，对照 `modules/system/logic/system/system_queue_message.go` 的通知发送代码。下面片段使用同一频道和事件名，`ctx` 取自业务函数。引入 `devinggo/modules/system/pkg/websocket`。

```go
const channel = "demo-notices"
message := &websocket.PusherResponse{
    Event:   "notice.updated",
    Channel: channel,
    Data:    `{"text":"demo-01"}`,
}
websocket.SendToChannel(channel, message)
return websocket.PublishChannelMessage(ctx, channel, &websocket.TopicWResponse{
    Topic: channel, PusherResponse: message,
})
```

第一个调用向本节点的频道发送事件，后一个调用按频道查找服务节点并发布。更换 `demo-01` 的值再发一次，在两个标签页中核对收到的新值。

## 选择频道和排查收不到的消息

- `subscribe` 订阅公开频道，适合无敏感信息的测试事件。`subscribePrivate` 和 `subscribePresence` 分别补上 `private-`、`presence-` 前缀，后者还用于成员状态。客户端的授权地址基于 `VITE_GLOB_API_URL` 拼接 `/system/pusher/auth`。先核对测试账号是否应当加入该频道，再看授权请求和订阅响应。
- 握手成功但无业务事件时，把收到的订阅确认、频道名和绑定的事件名放在一起核对。生产端的 `modules/system/pkg/websocket/publish_message.go` 中，`PublishChannelMessage` 会先查询订阅该频道的服务节点，列表为空就直接返回。要证明消息送达，请保留客户端收到的事件帧。
- 多实例时，把两个标签页连接到不同节点。选定同一频道，记录两边的连接和订阅，再从一个节点发布事件。若只有一个页面收到，沿 `GetAllServerNameByChannel` 和 `NewPubSub().PublishMessage` 检查节点列表和跨节点分发。

频道与事件名称校验有独立测试，可以先在应用根目录运行。浏览器握手、实际订阅和跨节点送达需按上面的步骤另行检查。

```bash
go test ./modules/system/pkg/websocket -run '^(TestValidateChannelName|TestValidateEventName)$' -count=1
```
