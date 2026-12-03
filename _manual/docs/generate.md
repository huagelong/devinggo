---
title: 代码生成
---

## 发给 AI

```text
用 devinggo-generator 检查【模块名】里的【表名】和对应的 Entity。根据【字段、筛选方式、允许的操作】，列出要生成的文件和需要的权限。
确认当前版本支持只读预览，再运行 --dry-run。把预览结果发给我，到这里停下。
```

以 blog_post 为例。首次建表先完成[模块及迁移](./schema.md)，已有 Entity 可直接从下面的预览步骤开始。


## 预览生成范围

本章的只读预览修复随 `dev` 提交 `6bb892d` 提供。较早版本可能在预览期间写入注册文件和翻译。先确认当前分支包含该提交，或在独立工作区试验。

### 检查生成范围（只读）

从应用仓库根目录运行，核对输出中的模块、表名和文件路径。

```bash
go run ./hack/generator crud:generate --dry-run -m=blog -t=blog_post -n=文章 --frontend
```

### 写入项目文件

核对预览里的模块、表和文件列表后，把这段话发给助手。

```text
模块、表和预期文件都已确认。请运行下面的 Make 命令。哪些文件生成了，哪些跳过了？如果有注册警告，贴出原文，并告诉我编译结果。
```

```bash
make gen-crud module=blog table=blog_post name=文章 frontend=1
```

用 `git status --short` 检查变更。只生成后端时省略 `frontend`。[Make 参数速查](./make.md)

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

## 检查生成器能否再次运行

生成后第一次能编译，还需要看看下次增加字段会碰到哪些手写代码。先在开发分支执行 `git status --short`，记下已生成的文件和自己修改过的页面。按上面的命令再次只读预览，逐项比较计划输出和跳过列表。

模块 Service 模板保留了 `codegen:interfaces`、`codegen:variables` 和 `codegen:functions` 三处插入标记。路由生成会查找模块里的 `TestController` 锚点。若生成输出出现注册警告，先对照 `hack/generator/templates/module/service_system.go.tpl` 和模块路由，确认是否在手工整理代码时移除了锚点。

```bash
go test ./hack/generator/internal/generator -run '^TestCRUDPreviewLeavesWorkspaceUnchanged$' -count=1
```

这个回归用例在临时目录里准备 Entity、路由、Service 和两份翻译文件，组合使用前端生成、覆盖和预览选项，比较运行前后的文件内容及目录。自己模块的编译结果仍按上一节单独检查。
