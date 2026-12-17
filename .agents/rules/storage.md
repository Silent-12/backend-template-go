# 数据库与 Redis

## 迁移与数据访问

- 数据库结构变更只新增 `manifest/sql/V{序号}__{描述}.sql`，按顺序执行一次；已执行迁移不可修改或删除，纠正通过新迁移完成。禁止启动时自动同步表结构或执行破坏性回滚。
- 生成工具只连接明确授权的独立开发 / 测试库；不为生成代码连接业务生产库。首次建库按全部迁移初始化后执行 `gf gen dao`，生成文件与手写代码分开检查。
- 数据写入使用生成的 DO，禁止用 g.Map、gdb.Map 或临时 map 替代 DO。可选字段保持 nil，由 ORM 忽略；显式写零值时通过非 nil 的 DO 字段传入。
- 创建和更新时间由 ORM 维护。当前表保留 Unix 毫秒，使用 `SoftTimeTypeTimestampMilli`，禁止手工写入时间字段或关闭自动维护；引入 deleted_at 时先评估迁移和业务语义，再使用原生软删除。
- SQL 使用参数绑定和生成的列元数据。动态排序字段使用白名单。遵守 `go.md` 的 Service 事务边界，Repository 执行必要原子操作。外部 HTTP / Redis 调用不在数据库长事务内执行。

## Redis 与资源生命周期

- `REDIS_KEY_PREFIX` 默认继承 `APP_NAME`，`THROTTLE_KEY_PREFIX` 默认继承 Redis 前缀，旧的显式限流前缀继续优先。公共 Cache 必须通过 `NewCache(client, prefix)` 创建并处理构造错误，自动附加 `<前缀>:cache:`；业务只传场景内的键。命名空间禁止花括号，以免覆盖 Cluster hash tag；设置合理 TTL，锁 / 幂等写入失败不得当作获取成功。
- MySQL / Redis 开关必须与实际资源一致，启用后启动检查失败应中止监听。关闭顺序为停止请求和后台任务、处理队列、关闭外部连接。
