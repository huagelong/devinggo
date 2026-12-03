---
title: 环境搭建
---

## 发给 AI

```text
请使用 devinggo-project-init 检查我的开发环境。先列出 Go、gf、Node、pnpm、PostgreSQL、Redis 的实际版本和缺项，对照 go.mod 和 ui/package.json。准备两份本地配置，报告它们各自的用途，用指定练习库迁移，然后启动后台并检查 Swagger 和列表请求。请在每个失败步骤记录原始错误和下一项检查。
```

如果 API 能打开但后台请求失败，把网络面板中的请求路径、状态和前端终端输出交给 AI，请它核对代理目标与后端监听端口。


## 对齐工具链

在应用仓库根目录执行以下命令。Go 版本以 `go.mod` 的 `1.26.11` 为准。后台工作区要求 Node ≥ 20.19、pnpm ≥ 10，锁定的包管理器为 pnpm 10.32.1。准备 PostgreSQL 13 或更高版本、Redis 5 或更高版本。生成 DAO 还需 GoFrame CLI。

```bash
go version
gf -v
node -v
pnpm -v
go mod download
make --version
make gen-help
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

运行时配置中的 PostgreSQL、Redis 指向本地开发服务。在 `hack/config.yaml` 中，将 `gfcli.gen.dao` 下的 `link` 指向同一个开发库。两者错配会产生一个典型现象：迁移成功，生成器却找不到新表。使用独立的练习数据库，后续会在其中创建和回滚表。

## 迁移并启动

```bash
go run main.go migrate:up
go run main.go http
```

保持 HTTP 终端运行。在第二个终端执行 `pnpm --dir ui dev:backend`。默认配置下，打开 `http://localhost:8070/swagger` 查看 API 定义，打开 `http://localhost:5999` 进入后台。若端口不同，以本机启动日志为准。登录后从菜单打开公告列表，在浏览器网络面板确认列表请求成功。

需要队列时在第三个终端执行 `go run main.go worker`。也可以用 `go run main.go all` 一次启动 HTTP 和 Worker。端口被占用时先检查是否已有 `all` 或 `http` 实例。
