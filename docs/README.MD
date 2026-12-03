> install
```shell
sudo chmod 0777 devinggo
cp devinggo.service /usr/lib/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable devinggo
sudo systemctl start devinggo
```

> dev
```shell
gf gen service
gf gen service -s=modules/system/logic -d=modules/system/service
gf gen service -s=modules/api/logic -d=modules/api/service
```

## 系统列表的日期筛选

部门、菜单、用户、角色、应用、接口、接口分组、字典和日志等列表的日期范围按 `YYYY-MM-DD` 传入，包含首尾两天。例如选择 `2026-12-18` 至 `2027-01-17` 时，查询从 `2026-12-18 00:00:00` 起，到 `2027-01-18 00:00:00` 之前的记录。只传开始日期时，从当天零点起查询。无效日期或倒序范围返回参数错误。

附件、上传列表和附件回收站使用同一接口约定，前端将选定的两个日期分别传入 `minDate` 和 `maxDate`。工作台登录趋势按相邻两个自然日的零点统计。

菜单、部门、日志和使用公共 CRUD 的列表由公共请求层显示查询失败提示。数据库操作异常的 SQL 和驱动详情记录在服务端日志，客户端收到本地化的数据库错误消息。
