---
title: 权限控制
---

运营需要查询公告，编辑需要修改公告。把角色、允许的动作和要保护的数据说清楚，AI 才能把需求落实到菜单、接口和角色授权上。

## 发给 AI

```text
运营只能查看公告，编辑可以修改。请从当前仓库找到公告列表和编辑接口，看看现有角色配置能否满足这两个要求。
把每个角色能做的操作列成表，对应到 API 的 x-permission、菜单或按钮的 code，以及前端控制按钮的位置。如果要补权限数据，给出一对迁移，并写出用这两个普通角色验证的步骤。
```

## 核对服务端如何作决定

1. 从 `modules/system/api/system/notice.go` 找到 `GET /notice/index` 和 `PUT /notice/update/{Id}`，对应 `system:notice:index` 与 `system:notice:update`。页面是否需要读取详情，还要看编辑弹窗实际调用的接口。
2. 在 `modules/system/logic/middleware/admin_auth.go` 中，`AdminAuth` 检查当前用户与路由例外，再调用 `SystemRole().Verify(r)`。把业务接口绑定到已有鉴权路由组。
3. 在 `modules/system/logic/system/system_role.go` 中，普通用户的角色 ID 映射为可用菜单 ID，`GetMenuByPermission` 在这些菜单中匹配当前请求的权限码。超级管理员有单独判断，所以要用普通账号验收。
4. 页面进入权、按钮显示和服务端写权限分别检查。若“只能修改自己创建的公告”也是需求，还需在 Logic 查询或更新条件中落实记录范围。接口权限控制的是能否执行动作。

## 给 AI 的验收任务

准备一条专用测试记录。给运营分配页面和查询权限，给编辑分配本次练习所需的读写权限。

- 用编辑账号修改记录并保存，核对保存后的值。
- 切换到运营账号，确认可以浏览列表。用这个账号自己的会话请求修改同一条记录，应收到拒绝，记录仍是编辑保存的值。
- 退出并重新登录，核对两个角色各自看到的导航和按钮。

请助手把结果按登录角色、操作、服务端结果和记录前后值列出来。

若列表能打开、弹窗却加载失败，把失败请求的方法和路径交给 AI，让它检查详情读取的权限码及其菜单关联。

## 同一角色能打开列表，为什么不能编辑

用该角色重新登录，在网络面板分别记下打开弹窗和保存时的请求。详情请求失败，检查读取权限；详情成功而保存失败，再检查更新权限。打开 `modules/system/logic/system/system_menu.go` 的 `GetMenuByPermission`，它在可用菜单中按权限码查询，并用当前角色关联的菜单 ID 缩小范围。

可以在练习库中先检查这两个权限码对应的菜单记录，两条记录即使都存在，还要在角色管理里核对它们是否分给了正在测试的普通账号。

```sql
SELECT id, parent_id, code, status
FROM system_menu
WHERE code IN ('system:notice:read', 'system:notice:update')
ORDER BY code, id;
```
