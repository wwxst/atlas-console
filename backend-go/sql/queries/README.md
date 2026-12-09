# sqlc 查询源文件

业务查询 SQL 按业务模块放在本目录，例如：

~~~text
sql/queries/
├── user/
│   └── user.sql
└── social/
    ├── account.sql
    └── video.sql
~~~

每条查询使用 sqlc 的命名注释声明名称和返回行数，例如：

~~~sql
-- name: GetUserByID :one
SELECT id, username
FROM users
WHERE id = $1;
~~~

SQL 文件是查询逻辑的唯一维护源。生成代码可以阅读，不直接修改；修改 SQL 后运行 make generate。
