---
title: 主要功能生命周期
---

从触发动作读起，沿箭头找到最后能观察到的结果。排查问题时，先确认走到了哪一步，再打开对应教程。

## 开发与发布

### 业务模块从建表到可用

<ol className="lifecycle-flow" aria-label="业务模块开发流程">
  <li>迁移创建业务表</li><li>生成 DAO 和 Entity</li><li>预览并生成 CRUD</li><li>配置菜单与角色</li><li>从后台菜单读写记录</li>
</ol>

生成器从 Entity 读取字段。页面已经生成但普通账号进不去时，检查角色菜单和接口权限。[数据表迁移](./schema.md) · [代码生成](./generate.md) · [前端开发](./frontend.md)

### 版本从构建到上线

<ol className="lifecycle-flow" aria-label="默认 Docker 镜像发布流程">
  <li>构建候选镜像</li><li>容器执行迁移</li><li>启动 HTTP 和 Worker</li><li>登录并验证读写与消费</li>
</ol>

默认 Docker 入口在迁移失败时退出。用容器日志确定失败的版本，迁移通过后再从真实访问地址验证页面和任务结果。[环境搭建](./setup.md) · [生产部署](./deployment.md)

## 一次请求或任务怎样完成

### 公告列表请求

<ol className="lifecycle-flow" aria-label="普通角色查询公告">
  <li>页面提交筛选条件</li><li>验证登录和查询权限</li><li>Logic 筛选并分页</li><li>返回记录和总数</li><li>列表刷新</li>
</ol>

普通角色缺少查询权限时，请求在鉴权环节结束。若页面能显示但条数不对，比较请求参数、查询条件和响应中的 `pageInfo.total`。[权限控制](./permissions.md) · [公告请求实例](./notice.md)

### 异步任务

<ol className="lifecycle-flow" aria-label="异步任务处理流程">
  <li>业务端组装参数</li><li>发送到 Redis 队列</li><li>Worker 取出任务</li><li>处理器更新业务记录</li>
</ol>

`Send` 返回成功时可确认任务已入队。按业务 ID 核对消费日志和记录的最终状态。处理器遇到重试时，也用这个 ID 判断操作是否已完成。[消息队列](./worker.md)

### 定时任务

<ol className="lifecycle-flow" aria-label="一次定时触发的流程">
  <li>启用计划并填写目标</li><li>匹配已注册的任务类型</li><li>到达周期后入队</li><li>Worker 执行并记录输出</li>
</ol>

启用的计划会在后续周期继续触发。停用后，从调度日志区分新触发的任务和先前已经入队的任务。[定时任务](./cron.md)

## 数据如何刷新

### Redis 缓存

<ol className="lifecycle-flow" aria-label="一次缓存未命中及后续失效">
  <li>按键读取缓存</li><li>未命中时查询数据库</li><li>写入缓存并返回</li><li>业务更新提交</li><li>按标签失效</li>
</ol>

命中时直接返回缓存值。详情和列表共用一个失效标签时，更新后两处都会在下次未命中时重新读取数据库。[Redis 缓存](./cache.md)

### WebSocket 通知

<ol className="lifecycle-flow" aria-label="频道通知的生命周期">
  <li>客户端建立连接</li><li>订阅频道</li><li>服务端发布事件</li><li>页面收到事件帧</li><li>离开时解除绑定</li>
</ol>

私有频道在订阅时还需要授权。连接成功后若仍收不到消息，先看订阅确认，再核对两端的频道名和事件名。[WebSocket 实时通知](./realtime.md)

### 插件从开发到升级

<ol className="lifecycle-flow" aria-label="插件发布与升级流程">
  <li>编写页面和读写操作</li><li>构建并签名 ZIP</li><li>宿主安装并验签</li><li>为角色授权使用</li><li>安装更高版本</li>
</ol>

升级使用同一标识的签名包，安装后核对旧数据和角色权限。卸载会删除该插件的数据和授权。[插件开发](./plugins.md)
