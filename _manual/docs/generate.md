---
title: 代码生成
---

## 发给 AI

```text
请使用 devinggo-generator 为【模块名】的【表名】生成【业务名称】后台管理功能。业务字段为【填写类型、必填项、筛选方式】，允许的操作为【填写】。先确认模块、表和 Entity 的现状，列出 up/down 迁移及 dry-run 结果，随后生成 Go 和 Vue 文件，检查路由、菜单、翻译和编译，列出需要手工补充的业务规则。
```

以 blog_post 为例。首次建表先完成[模块及迁移](./schema.md)，已有 Entity 可直接从下面的预览步骤开始。


## 预览生成范围

请 AI 先通过 `make gen-help` 查生成器入口，再用下方 CLI 的 `--dry-run` 预览范围。确认后用 Make 生成。只生成后端时省略 `frontend`。[Make 参数速查](./make.md)

```bash
go run ./hack/generator crud:generate -m=blog -t=blog_post -n=文章 --frontend --dry-run
make gen-crud module=blog table=blog_post name=文章 frontend=1
git status --short
```

模块前缀 `blog_` 被剥离后，页面和接口资源名为 `post`，数据库实体名仍是 `BlogPost`。保留生成器的完整输出。注册 service 或路由遇到问题时程序会打印警告，仍有可能打印“生成完成”。按下表检查实际文件。

| 位置 | 应检查的内容 |
| --- | --- |
| `modules/blog/api/blog` | 路由、请求类型、HTTP 方法、权限码，每个入口都有明确的输入 |
| `modules/blog/model/req`、`model/res` | 新增和编辑的必填项、列表可筛选字段、允许返回的字段 |
| `modules/blog/controller/blog` | 请求如何交给 service，分页如何封装，错误是否向上返回 |
| `modules/blog/logic/blog` | 新增、更新、回收站等操作的查询范围及业务约束 |
| `modules/blog/service` 和模块路由 | service 接口与实现对应，控制器已绑定，启动时引入了 Logic |
| `ui/apps/backend/src/views/blog/post` | 列表、列定义、表单弹窗及请求组合逻辑 |
| `resource/migrations/menu_blog_post.sql` | 菜单、按钮权限和页面组件路径，需整理成正式迁移 |

## 给标题补上业务校验

检查 Save、Update 请求中标题的 `v` 标签，要求非空且长度与数据库 `varchar(160)` 一致。保留服务端校验，即使页面也检查必填。用空标题、160 字、161 字分别提交，预期只有边界内的非空标题成功。若状态允许值只有 1 和 2，在服务端限制枚举值，同时在表单提供相同选项。

## 检查模块是否已接入

```bash
go build ./...
go test ./modules/blog/...
```

重启本地 HTTP 服务，在 Swagger 中查找文章列表和新增接口。编译通过而接口缺失时，依次检查 `modules/bootstrap/modules` 的模块导入、模块路由对控制器的绑定和路由分组。调用接口时若提示 service 未注册，检查 `modules/bootstrap/logic` 的导入、实现的 `init` 和注册函数名称。
