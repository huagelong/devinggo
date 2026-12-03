---
title: 目录、模块与 MVC
---

## 发给 AI

```text
我刚接手这套后台。以公告列表为例，画出一次查询从 Vue 到 PostgreSQL 再回到页面的过程。沿途标明文件、函数、输入和输出。
如果我要加一个原生业务模块，应该在哪里注册？字段校验和业务过滤各写在哪里？
```

从 `ui/apps/backend/src/api/system/notice.ts` 找到 HTTP 方法和参数，再读 `modules/system/api/system/notice.go` 中的请求定义。Controller 把分页和查询条件交给 Service，Logic 构造查询，`internal/dao` 提供表访问。Controller 将结果转换成页面需要的响应。要求 AI 标出 `GetPageListForSearch` 的接口声明和实现两个位置，再看实现通过哪个 `init` 注册。

## 修改模块时先看入口

`modules/bootstrap/modules` 引入模块，`modules/bootstrap/logic` 引入业务实现，Worker 还有自己的导入入口。新接口编译成功后重启开发服务，在 Swagger 按路径查找。让 AI 给出“未注册路由”和“已路由但无权限”各自应检查的文件。要加拦截器时，先列出路由组现有的中间件、`r.Middleware.Next()` 的位置和提前返回条件，再用一个正常请求和一个拒绝请求检查链路。

需要观察每个步骤时，沿着源码里的查询和响应字段逐项核对。[公告列表实例](./notice.md)
