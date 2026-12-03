---
title: 插件开发
---

## 发给 AI

```text
按当前宿主协议生成一个笔记插件，让每个人只能读写自己的笔记。告诉我签名种子和公钥各放在哪里。请用只读角色和写入角色分别测试，再升级一次，检查旧笔记还在不在。
```


## 创建插件并声明页面

```bash
pnpm --dir ui install --frozen-lockfile
go run ./hack/generator plugin:create -name my-notes
```

在 `plugins/my-notes/frontend/crud.json` 声明笔记字段。宿主用这些字段生成列表、筛选框和表单。示例中的「查看统计」会打开宿主弹窗，在弹窗正文的沙箱中加载插件的 Vue 组件。

```json
{
  "fields": [{ "key": "text", "label": "笔记内容", "searchable": true, "required": true }],
  "customAction": "查看统计"
}
```

在 `backend/main.go` 实现 `read` 和 `write`。`read` 返回当前用户的全部记录。`write` 接收 `op`，更新或删除时还需要整数 `id`。写入成功后返回完整记录数组，宿主用它刷新列表。自定义页面通过 `callPlugin` 调用这两个操作。

ABI 1 适合保存用户自己的数据。需要共享业务表或 Worker 时，使用原生模块。

## 签名、安装和升级

在发布环境配置 `DEVINGGO_PLUGIN_SIGNING_SEED`，使用 Base64 编码的 32 字节 Ed25519 种子。同一发布者的后续版本沿用这把签名密钥。服务端各节点配置对应公钥 `DEVINGGO_PLUGIN_PUBLIC_KEY`。

```bash
go run ./hack/generator plugin:build -dir plugins/my-notes -out my-notes.zip
```

打包前核对大小。内联页面上限为 512 KiB，包含清单、Wasm、页面和签名的 ZIP 上限为 6 MiB。

宿主迁移完成后，用有 `system:systemModules:deploy` 权限的账号进入「系统管理 → 插件」，选择 ZIP 并安装。给使用者分配 `plugin:<id>` 菜单即可读取记录，需要写入的角色还要分配 `plugin:<id>:write`。

先用只读角色检查列表，再用有写权限的角色新增一条笔记。卸载会删除数据和授权。要验证升级能否保留数据，请直接安装同一标识、更高版本的签名包，再用两个角色核对旧记录和读写权限。
