---
title: 业务模块与数据库迁移
---

## 发给 AI

```text
请根据【字段和约束】创建原生模块和 PostgreSQL 迁移，分别解释 up/down 对现有行的影响。核对 gf 的连接，生成 DAO，并给我表结构、Entity 和生成差异。
```

下面用 blog_post 作为可替换的练习数据。


## 创建文章模块

在应用仓库根目录使用独立的 `blog` 模块和 `blog_post` 表。示例命令会写入当前工作树，在自己的开发分支执行。

```bash
go run ./hack/generator module:create -name blog
go run ./hack/generator module:validate -name blog
go run main.go migrate:create -name create_blog_post
```

打开迁移命令打印的两份 SQL 文件。up 描述正向结构，down 描述如何撤销这一版。在 up 文件写入以下 PostgreSQL 示例。

```sql
CREATE TABLE blog_post (
  id bigserial PRIMARY KEY,
  title varchar(160) NOT NULL,
  status smallint NOT NULL DEFAULT 1,
  created_by bigint,
  updated_by bigint,
  created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at timestamp,
  deleted_at timestamp
);
COMMENT ON COLUMN blog_post.title IS '文章标题';
COMMENT ON COLUMN blog_post.status IS '文章状态';
```

对应的 down 文件写入 `DROP TABLE blog_post;`。执行回滚会删除练习数据。以后给已有表增加必填列时，分步添加列、回填已有记录、再添加非空约束。

## 生成数据访问层

```bash
go run main.go migrate:up
gf gen dao
```

检查 `internal/model/entity/blog_post.go`、`internal/model/do/blog_post.go` 和 `internal/dao/blog_post.go`。Entity 描述数据库行，DO 用于构造查询和写入，DAO 提供表及列的访问入口。业务校验放到请求模型和 Logic，以免重新生成时覆盖。

生成器会读取 `internal/model/entity/blog_post.go` 的字段。若该文件缺失，先在刚迁移的开发库运行下列查询，再检查 `hack/config.yaml` 中的 DAO 连接以及表过滤配置。

```sql
SELECT column_name, data_type, is_nullable
FROM information_schema.columns
WHERE table_schema = current_schema() AND table_name = 'blog_post'
ORDER BY ordinal_position;
```
