---
title: Make 命令指南
---

在 **DevingGo 应用仓库根目录**运行 Make。根 `Makefile` 引入 `hack/hack.mk`，其中再引入 `hack/hack-cli.mk` 和 `hack/hack-cus.mk`。Windows 下配方使用 `C:/Program Files/Git/bin/sh.exe`，可以在 PowerShell 中输入 `make` 命令。要查看生成器帮助，执行 `make gen-help`。

## 让 AI 选择命令

```text
我需要在 blog 模块给 blog_post 表生成文章管理页。请先读取当前 Makefile 和 hack/*.mk，检查模块、表、Entity 是否存在。用 make -n 展开你选择的目标，解释参数、依赖和会写入的文件。用生成器的 --dry-run 核对生成范围。实施后列出实际变更、菜单权限和验证结果。
```

`make -n` 可查看展开后的命令。生成器自己的 `--dry-run` 在下一层运行，用来预览 CRUD 输出。两步分别回答“Make 会调用什么”和“生成器准备生成什么”。

## 创建模块与生成代码

| 任务 | 命令 | 参数和结果 |
| --- | --- | --- |
| 检查已有模块 | `make list-modules`、`make validate-module name=blog` | 列出模块并检查指定模块结构 |
| 创建或克隆 | `make gen-module name=blog`、`make clone-module source=blog name=catalog` | 创建模块目录，或用源模块生成新模块 |
| 导入或导出 | `make export-module name=blog`、`make import-module file=./blog.zip` | 导入时将 `file` 替换成实际导出的 ZIP 路径 |
| 从表生成数据层 | `make dao` | 读取开发配置并运行 `gf gen dao`，检查生成的 DAO、DO 和 Entity |
| 生成 CRUD 和页面 | `make gen-crud table=blog_post module=blog name=文章 frontend=1` | `table` 必填，省略 `name` 时使用表名。`frontend` 按非空判断，只生成后端时省略该参数，传 `0` 也会生成前端 |
| 更新接口与控制器 | `make service`、`make ctrl` | 分别运行 service 接口生成和控制器生成。`service` 还会显式扫描 system 和 api 的 Logic 目录 |
| 创建 Worker | `make gen-worker module=blog worker=PublishPost type=task` | `module` 和 `worker` 必填，`type` 可按任务选 `task`、`cron`、`both` |

枚举和 Protobuf 另有 `make enums`、`make pb`、`make pbentity`。运行后检查生成差异，再进入所属模块编译。数据库迁移沿用 `go run main.go migrate:up`。

## 本地运行与前端构建

| 命令 | 实际行为 |
| --- | --- |
| `make cli`、`make cli.install` | 安装 GoFrame CLI。两者最终都执行 `go install ...@latest`，涉及网络和本机工具版本 |
| `make install` | 调用应用的 `go run main.go install` 初始化命令 |
| `make run` | 先执行 `dao` 和 `service`，再 `go mod tidy` 和 `go run main.go`。需要可访问的开发数据库，并可能改动生成代码和依赖文件 |
| `make ui.install` | 依赖 `cli.install`，在 `ui` 目录执行 `corepack enable` 和 `pnpm install --frozen-lockfile` |
| `make ui.build` | 先执行 `ui.install`，再构建后台并以 `ui/apps/backend/dist` 产物替换 `resource/public/admin` 的内容 |
| `make skills`、`make skills.check` | 把 `.agents/skills` 同步到 `.claude/skills`，再用目录差异检查两份内容是否一致 |
| `make lint`、`make fmt` | 分别运行代码检查和全仓格式化。`fmt` 会写回文件，两个目标的配方均包含按 `@latest` 获取工具的操作 |
| `make up` | 执行 `gf up -a` 升级框架依赖。升级后检查依赖差异并运行回归测试 |

## 发布产物

`make build` 会先构建后台，更新 `hack/config.yaml` 的版本字段，清理旧的 `internal/packed/packed.go`，再运行 `go mod tidy` 和 `gf build -ew`。让 AI 报告产物路径、目标架构和工作区差异。

`make image TAG=release-test` 通过 `gf docker` 构建指定标签的镜像。`make image.push TAG=release-test` 会构建并推送。使用前核对仓库名 `DOCKER_NAME`、标签和目标镜像仓库。

`make deploy _ENV=develop` 会从 `manifest/deploy/kustomize/overlays/develop` 渲染 YAML，用当前 kubectl 上下文执行 `apply`，并可能 patch Deployment。当前配方虽然计算了 `_TAG`，但渲染命令没有使用它。发布前让 AI 展示 overlay 中实际的镜像与标签、目标集群和命名空间。详细验收见[生产部署](./deployment.md)。
