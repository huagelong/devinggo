---
title: 环境搭建
---

## 发给 AI

```text
用 devinggo-project-init 检查本机工具。哪些已安装，各是什么版本？还缺哪些？
再对照现有配置，列出应用和 DAO 生成器各自连接的数据库主机、端口和库名。只做检查，隐藏凭据。
```

如果 API 能打开但后台请求失败，把网络面板中的请求路径、状态和前端终端输出交给 AI，请它核对代理目标与后端监听端口。


## 对齐工具链

在应用仓库根目录执行以下命令。Go 版本以 `go.mod` 的 `1.26.11` 为准。后台工作区要求 Node ≥ 20.19、pnpm ≥ 10，锁定的包管理器为 pnpm 10.32.1。数据库可选 PostgreSQL 13 或更高版本、MySQL 8.4 或 SQLite。启用 Redis 时需要 Redis 5 或更高版本。生成 DAO 还需 GoFrame CLI。

```bash
go version
gf -v
node -v
pnpm -v
make --version
make gen-help
```

### 安装开发依赖

核对工具版本后，在应用仓库执行。

```bash
go mod download
make ui.install
```

`make ui.install` 会安装 GoFrame CLI 并按锁文件安装前端依赖。运行开发服务时，`make run` 还会先生成 DAO 和 Service。首次搭建请先配好数据库并完成下文的迁移。[Make 目标与依赖](./make.md)

## 区分两份配置

在 PowerShell 里首次创建配置。已有配置时保留本地值。

```powershell
if (!(Test-Path manifest/config/config.yaml)) {
  Copy-Item manifest/config/config.example.yaml manifest/config/config.yaml
}
if (!(Test-Path hack/config.yaml)) {
  Copy-Item hack/config.example.yaml hack/config.yaml
}
```

在 `manifest/config/config.yaml` 的 `database.default` 中选择主库。如果使用 SQLite，先确认数据库文件路径。启用 Redis 时再填写 Redis 连接配置。生成 DAO 时，还要将 `hack/config.yaml` 中 `gfcli.gen.dao` 下的 `link` 指向同一个开发库。如果两份配置指向不同的库，迁移成功后生成器也可能找不到新表。使用独立的练习库，后续会在其中创建和回滚表。

## 确认练习库并迁移

核对上一步显示的主机、端口和库名。填写已确认的目标，再把这段发给 AI。

```text
我确认练习库是【主机、端口、库名】。核对两份配置后执行迁移，告诉我结果。迁移成功后，说明启动命令会改哪些文件，再启动开发服务。
```

```bash
go run main.go migrate:up
```

首次启动 HTTP 或 Worker 时，如果 SQLite 数据库文件不存在，程序会创建目录并执行初始化迁移。升级已有数据库时，启动前执行上面的迁移命令。

### 启动 HTTP 和 Worker

`make run` 会安装 `gf@latest`，从开发库重新生成 DAO 和 Service，执行 `go mod tidy`，然后启动服务。运行前后用 `git status --short` 比较生成代码和依赖文件的变化。

```bash
make run
```

保持 `make run` 所在的终端运行，HTTP 和 Worker 会一同启动。在第二个终端执行 `pnpm --dir ui dev:backend`。默认配置下，打开 `http://localhost:8070/swagger` 查看 API 定义，打开 `http://localhost:5999` 进入后台。若端口不同，以本机启动日志为准。登录后从菜单打开公告列表，在浏览器网络面板确认列表请求成功。

需要分别调试两个进程时，使用 `go run main.go http` 和 `go run main.go worker` 单独启动对应服务。

## 检查迁移到底连到了哪个库

如果迁移命令已经结束，生成 DAO 却看不到新表，先用开发库账号在 PostgreSQL 客户端运行下面的只读查询。把库名和 schema 与生成器配置进行比较，报告中省略连接串和密码。

```sql
SELECT current_database() AS database_name, current_schema() AS schema_name;
SELECT to_regclass('system_migrations') AS migration_table,
       to_regclass('blog_post') AS article_table;
```

`modules/system/cmd/migrate.go` 从 `resource/migrations` 读取迁移，使用 `system_migrations` 记录版本。首次初始化项目之后，第一列应该能找到迁移表。`blog_post` 属于手册中的文章练习，完成对应迁移后才会出现。若库名正确而表名返回空，检查当前 schema，再看迁移命令的错误输出。[创建业务表](./schema.md)
