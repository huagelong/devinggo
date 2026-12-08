# 插件编写教程（ABI 1）

平台先发布包含在线模块宿主的 Go 服务和后台前端，执行项目的 `go run main.go migrate:up`。迁移新增两张 PostgreSQL 表及模块管理下的部署权限。插件安装、升级和停用随后均通过后台完成。所有实例使用同一 PostgreSQL 和发布者公钥。

## 创建和打包插件

在项目根目录安装依赖并创建插件。

```powershell
pnpm --dir ui install --frozen-lockfile
go run ./hack/generator plugin:create -name my-notes
```

`plugin:create` 生成的标准 CRUD 页面由后台渲染。编辑 `frontend/crud.json` 配置表格列、筛选和新增／编辑表单。当前支持 1 至 32 个文本字段。`searchable` 开启筛选，`required` 将输入设为必填。下面的声明还会在工具栏增加“查看统计”按钮。

```json
{
  "fields": [{ "key": "text", "label": "内容", "searchable": true, "required": true }],
  "customAction": "查看统计"
}
```

列表左侧支持逐行勾选和表头全选。后台负责表格、分页、编辑弹窗和全页遮罩。点击 `customAction` 后，后台打开弹窗，在沙箱内加载同包的 `frontend/App.vue`。插件作者可以在这里用 Vue 3、TypeScript 和 `<script setup>` 编写自定义内容，通过 `frontend/api.ts` 的 `callPlugin` 访问插件数据。省略 `customAction` 即可只显示标准 CRUD。整页自定义插件可省略 `crud.json`，让 `frontend/main.ts` 加载的页面占用整个插件内容区。

在 `backend/main.go` 中实现两个操作。`read` 返回当前用户的完整记录数组，每条记录包含整数 `id` 和声明的文本字段。`write` 接受 `op`（`create`、`update`、`delete`），更新和删除时传 `id`，新增和更新时传字段值。成功后返回完整记录数组，供列表刷新。

试用测试清单 v3 时，在后台“插件”页面的列表工具栏点击“安装插件包”，点击“选择 ZIP 插件包”，选中同标识、高版本的签名包并核对文件名，点击“安装或升级”，再重新打开测试清单。直接升级会保留原记录；删除插件会清除记录和授权。

```ts
const rows = await callPlugin<Note[]>('read');
const updated = await callPlugin<Note[]>('write', { op: 'create', text: '第一条笔记' });
```

`plugin:build` 使用后台工作区的 Vue 和 Vite 将组件、脚本及样式内联到单个 HTML，再编译 Go 后端并签名。前端 HTML 的上限为 512 KiB，建议按需引入组件和样式。插件数据通过宿主的 `read` 和 `write` 接口访问。纯 HTML 插件也可以继续使用 `index.html` 入口。

在发布机配置 `DEVINGGO_PLUGIN_SIGNING_SEED`。值为标准 Base64 编码的 32 字节 Ed25519 随机种子。首次试用可在 PowerShell 7 会话设置：

```powershell
$env:DEVINGGO_PLUGIN_SIGNING_SEED = [Convert]::ToBase64String([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
go run ./hack/generator plugin:build -dir plugins/my-notes -out my-notes.zip
```

正式发布将同一私钥保存在发布系统的密钥存储中。打包命令输出公钥。只把公钥配置到服务端的 `DEVINGGO_PLUGIN_PUBLIC_KEY`。包内包含 `module.json`、`backend.wasm`、`index.html` 和 Ed25519 签名。压缩包上限 6 MiB。

## 安装和授权

管理员打开 **系统管理 → 插件** 菜单，点击 **安装插件包**，选择 ZIP 并点击 **安装或升级**。安装完成后刷新浏览器即可打开新菜单。部署权限码为 `system:systemModules:deploy`。在角色管理中给使用者分配插件菜单 `plugin:<id>` 以允许读取，再按需分配按钮 `plugin:<id>:write` 以允许修改。插件停用、重新启用或在同一页面协议内升级时，插件菜单和写入按钮分别保留各自的启停设置。管理员单独停用写入按钮后，已获写权限的角色在升级或重新启用后仍只能读取。API 在服务端验证权限和启用状态。菜单和角色菜单授权直接读取数据库，开启全局数据库缓存时，刷新页面也能看到最新已提交的菜单状态。

插件包可在 `module.json` 中填写 `description`（最多 500 字符）。安装或升级后，描述显示在插件名称下。具有部署权限的管理员可以删除插件。确认后，系统永久删除该插件、所有用户的插件数据、菜单和角色授权。重新安装后需重新授权。仅需暂停使用时可关闭插件开关。

## 后端和页面协议

- `module.json` 定义后端 `abi: 1`、页面 `pageAbi: 2`、稳定的小写 `id`、菜单 `title` 和单调递增的整数 `version`。
- 构建工具将 `backend` 目录中的 Go main 包编译为 `wasip1/wasm`。每次执行读取一份 stdin JSON `{action,state,input}`，输出 `{data}` 或 `{data,state}`。业务失败返回 `{error:"说明"}`。`probe` 在激活前执行，`read` 只读，只有 `write` 可以返回新状态。读写按插件及当前用户隔离，写入同一用户状态时由数据库串行化。宿主限制状态 256 KiB、输入 64 KiB、Wasm 内存 64 MiB、并发 4 个，排队、数据库读写及 Wasm 执行共用 10 秒期限；插件无宿主目录挂载、网络或数据库连接。
- `index.html` 是自包含页面，运行在隔离的 iframe。页面通过 `window.devinggo.postMessage({type:'devinggo.call',request:1,action:'read',input:null})` 发起请求，通过 `window.devinggo.onmessage` 监听宿主返回的 `devinggo.result`，按 `request` 关联 `result` 或 `error`。前端入口和笔记示例展示了完整交互。宿主令牌仅由宿主页持有。插件打开 TDesign 模态弹窗时，宿主页同步遮住导航和标签栏，关闭弹窗后恢复。
- 平台原子更新页面、Wasm 和版本，失败的签名、探测或数据库事务保留原版本。升级后旧页面需刷新。停用保留用户数据。成功升级后的回退需用更高版本重新打包兼容的旧实现。状态结构兼容由插件作者维护。ABI 1 适合用户私有 CRUD；共享业务表、任意 SQL 迁移、Worker、外网调用及 LinaPro 二进制兼容均不属于此版协议。

## 验证

`go test ./modules/system/pkg/liveplugin` 构建真实笔记 Wasm 并验证签名和读写。设置 `DEVINGGO_PLUGIN_TEST_DSN` 后，在选定的 PostgreSQL、MySQL 或 SQLite 测试库上还会验证安装、升级、停用和同一用户的并发写入。使用已执行全部迁移、尚未安装 notes 插件的一次性测试库，DSN 使用与主库配置相同的 GoFrame 连接格式，PostgreSQL 示例为 `pgsql:user:password@tcp(host:port)/database?sslmode=disable`。

个人笔记 v2 兼容 v1 的笔记数组，首次写入时保存笔记和已分配的最大编号。保存或删除期间锁定页面操作，收到响应后恢复。

个人笔记 v5 在清单中声明 `pageAbi: 2`，使用文档专属 MessagePort。原先使用 `parent.postMessage` 的页面需要改用上述接口、提高插件版本并重新签名上传。迁移保留已有插件的启停设置，隐藏旧协议的业务菜单和写权限按钮，管理员可在模块管理中查看升级提示。安装兼容包后沿用菜单和按钮各自的设置。若旧版迁移已将旧协议插件的两个入口都关闭，管理员需在菜单管理中确认并开启所需入口。对于当前协议中已停用且两个入口均关闭的历史记录，数据迁移仅恢复读取菜单的设置；重新启用插件后，已获菜单授权的角色可以读取，写入按钮须由管理员明确开启。安装时校验清单中的页面协议。后端在各节点首次调用时读取并编译当前版本的 Wasm，每个请求创建独立实例。升级节点释放旧版本，其他节点在下一次调用新版本时释放。

菜单管理中，每个插件的“写入 / Write”子权限用于授权写操作。
