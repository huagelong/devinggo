---
title: 在线插件开发
---

## 发给 AI

```text
按当前宿主协议生成一个笔记插件，让每个人只能读写自己的笔记。告诉我签名种子和公钥各放在哪里。请用只读角色和写入角色分别测试，再升级一次，检查旧笔记还在不在。
```

下面是项目支持的创建、打包和安装路径。


## 创建插件并声明页面

```bash
pnpm --dir ui install --frozen-lockfile
go run ./hack/generator plugin:create -name my-notes
```

在 `plugins/my-notes/frontend/crud.json` 声明字段。宿主据此绘制列表、筛选和表单。自定义操作打开宿主弹窗，在正文沙箱加载插件 Vue 组件。

```json
{
  "fields": [{ "key": "text", "label": "笔记内容", "searchable": true, "required": true }],
  "customAction": "查看统计"
}
```

`backend/main.go` 实现 `read` 和 `write`。前者返回当前用户完整记录数组；后者接收 `op`，更新和删除携带整数 `id`。写入成功返回完整数组，宿主即可刷新列表。自定义页面用插件提供的 `callPlugin` 发起调用。ABI 1 适用于用户私有数据，共享业务表和 Worker 应放进原生模块。

## 签名、安装和升级

在发布环境配置 `DEVINGGO_PLUGIN_SIGNING_SEED`，使用 Base64 编码的 32 字节 Ed25519 种子。同一发布者稳定使用同一签名密钥。服务端各节点配置对应公钥 `DEVINGGO_PLUGIN_PUBLIC_KEY`。

```bash
go run ./hack/generator plugin:build -dir plugins/my-notes -out my-notes.zip
```

产物包含清单、Wasm、页面和签名。内联页面上限 512 KiB，ZIP 上限 6 MiB。运行宿主迁移后，在「系统管理 → 插件」选择 ZIP 并安装。部署权限为 `system:systemModules:deploy`。角色读取使用 `plugin:<id>` 菜单，写操作另需 `plugin:<id>:write`。

先用只读角色检查列表，再用有写权限的角色新增一条笔记。升级练习使用同一标识、更高版本的签名包，检查旧记录和读写授权。卸载会删除数据和授权；验证升级保留数据时直接升级已安装包。
