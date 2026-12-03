---
title: 生产部署
---

开始对话前准备发布提交、目标操作系统及架构、Docker 或二进制部署方式、反向代理入口、数据库备份位置和维护窗口。数据库及 Redis 地址用占位符，真实密钥从部署环境注入。

## 发给 AI

```text
我要发布到 Linux，目标架构是【填写】，部署方式是【Docker 或二进制】，配置来自【挂载目录或密钥服务】。
请对照当前提交的 Dockerfile、docs/docker/start.sh、docs/devinggo.service 和 README，写一份发布单。写清怎样构建、去哪里取产物、谁执行迁移，以及首次启动和升级分别要做什么。列出查日志和回滚的步骤，在预发布环境演练后填上每一步的实际结果。
```

## 让 AI 展开发布命令

让 AI 先运行 `make -n build` 或 `make -n image TAG=release-test`，根据实际目标选择二进制或镜像构建。推送镜像对应 `make image.push`，集群发布对应 `make deploy`。发布前核对渲染的镜像、命名空间和 kubectl 上下文。[发布目标及参数](./make.md)

## Docker 的迁移发生在哪里

在项目根目录可用 `docker build -t devinggo:候选版本 .` 构建镜像，将示例标签换成实际提交号。Dockerfile 的构建阶段使用容器用配置、执行 `make build` 并释放资源。当前 Dockerfile 复制的是 `linux_amd64` 产物，其他架构要先核对并适配构建目标。最终工作目录是 `/app`，应用端口是 `8070`。

核对发布单里的实际启动命令。默认入口 `docs/docker/start.sh` 使用 `set -eu`，先运行 `./devinggo migrate:up`，成功后才 `exec` 主进程。覆盖容器 `command` 时要显式确定迁移由谁执行。升级多个副本前，安排好这次迁移的执行顺序，再逐步接入流量。脚本当前传入 `--gf.gmod=develop`，因此要核对目标环境实际使用的运行模式、日志设置，以及对外开放的接口。

## 二进制如何升级

```bash
make build
# 在 bin/<version>/<os>_<arch>/ 对应的发布目录内，首次部署执行
./devinggo unpack
# 核对释放的配置、数据库与 Redis 指向，再运行
./devinggo migrate:up
./devinggo
```

首次 `unpack` 会生成 `.init.lock`。升级前保存已有配置和上一版二进制，明确新版本需要的资源差异。使用 systemd 时核对 `WorkingDirectory` 与 `ExecStart` 的绝对路径，示例服务使用 `/opt/devinggo/`。让 AI 检查 `token.secretKey`、`settings.aesKey` 和数据库凭据是否已按生产环境设置，报告中只写配置项和来源。

## 如何判断本次发布可用

在预发布环境用真实发布入口打开后台并登录，用普通角色查询一个列表，再发送一条可追踪的测试任务，检查 Worker 日志和业务结果。在发布单里记下迁移版本、镜像标签或二进制对应的提交，以及 HTTP 检查和任务消费的结果。数据库不可达时，默认镜像应在迁移阶段退出，日志应指向迁移错误。

回退前先核对新表结构与旧程序能否共同工作。兼容时可切回已验证的旧产物。存在删列或数据转换时，根据备份和迁移 SQL 演练数据恢复，并记录恢复时间与可能丢失的数据窗口。
