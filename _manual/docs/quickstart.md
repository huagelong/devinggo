---
title: 快速开始
description: 使用 SQLite 在本机启动 DevingGo，验证后台和 API。
---

本例使用 `dev` 分支、全新目录和 SQLite。先按[环境搭建](./setup.md)检查 Go、Node.js、pnpm 和 Make。Windows 用户可在 Git Bash 中执行下列命令。

## 获取项目

```bash
git clone -b dev https://github.com/huagelong/devinggo.git
cd devinggo
cp manifest/config/config.example.yaml manifest/config/config.yaml
cp hack/config.example.yaml hack/config.yaml
```

已有项目请保留本地配置，跳过复制。检查 `manifest/config/config.yaml` 中的 `database.default.link`，确认使用本地 SQLite 文件 `data/devinggo.sqlite`，Redis 保持关闭。使用其他分支或数据库时，请先[核对应用与生成器的连接配置](./setup.md)。

## 构建并启动

```bash
make build
go run main.go
```

首次构建需要下载依赖并打包后台。启动时如果 SQLite 文件不存在，应用会创建文件并初始化表。若构建失败，先查[构建命令的前置依赖](./make.md)，再根据首条错误定位问题。

## 验证结果

1. 保持终端运行，打开 [本地后台](http://localhost:8070/)。如果端口有变化，以启动日志为准。
2. 新初始化的练习库使用项目 README 中的演示账号登录。打开「系统管理 → 菜单管理」，确认能看到菜单列表。
3. 打开 [Swagger](http://localhost:8070/swagger)，查看 API 定义。如果后台能打开却没有数据，检查浏览器网络面板中列表请求的状态码，参考[命令与排障](./reference.md)。

按 Ctrl+C 停止服务。再次启动可直接执行 `go run main.go`。已有数据库升级前请先备份并按[部署指南](./deployment.md)执行迁移。

## 下一步

想知道列表数据从哪里来，跟着[公告请求实例](./notice.md)读一遍代码。要做自己的管理页，从[创建业务表](./schema.md)开始，注意该练习使用 PostgreSQL。
