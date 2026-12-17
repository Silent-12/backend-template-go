# API 契约与安全

## 路由与生成

- 全局前缀来自 `API_PREFIX`，默认为 `backend`。所有应用接口（包括探针、回调和 Webhook）默认注册在 `/<API_PREFIX>/v1` 分组下，空前缀省略该段，破坏性变更新建 `v2`。后台和用户端在版本分组下分别使用 `/admin/...` 和 `/user/...`。任何需要脱离前缀或版本分组的接口须事先说明原因并取得用户确认。
- 所有应用接口使用 GoFrame 类型化路由，使用独立 Req / Res 并通过 `g.Meta` 声明 path、method、tags、summary。使用仓库固定版本的 `./bin/tools/gf.exe gen ctrl`（Linux / macOS 用 `./bin/tools/gf gen ctrl`）生成 API 接口和缺失的控制器骨架，按项目分层完善骨架，并在编译期检查控制器实现生成接口。采用原始 Handler、手工拼装 OpenAPI 或其他方式生成接口及文档前，须说明原因并取得用户确认。
- 当前只注册 `v1`。新增 API 版本时，同步更新版本路径、`internal/server` 路由分组及 `internal/server/openapi_test.go` 的允许版本，覆盖新旧版本并存和旧调用方兼容性，不得直接移除版本校验。

## 契约与响应

- API 方法注释中的业务动作与 `g.Meta` 的 `summary` 保持一致。DTO 的 `dc`、`v`、`d` 标签分别说明接口语义、校验和默认值，不把持久化 Entity 当作响应 DTO；响应 DTO 与请求 DTO 一样必须写 `dc`。
- 启用文档时，所有应用接口都由 GoFrame 生成 OpenAPI 并在 Knife4j 展示，提供接口用途、请求与响应字段、参数约束、实际 HTTP 状态和可用的响应示例。说明正常结果和有明确协议语义的失败结果，示例使用虚构数据。Knife4j 页面、OpenAPI JSON 和文档资源属于文档设施，不参与应用路由版本分组。
- 修改 `manifest/openapi/examples/` 后，在仓库根目录执行 `./bin/tools/gf.exe pack manifest/openapi/examples internal/packed/openapi.go -n packed -p openapi/examples`（Linux / macOS 用 `./bin/tools/gf`）。`internal/packed/openapi.go` 无标准生成标记，仍须通过生成器更新。
- 路径资源编号不能被同名 query / body 参数覆盖；校验原始类型、范围、长度和枚举。
- 业务 JSON 响应统一包含 `code`、`message`、`data`、`timestamp`、`traceId`，code 与实际 HTTP 状态一致；写操作成功返回 `data: null`。
- 页码分页使用 `{ list, pagination: { page, pageSize, total, totalPages } }`，空列表为 `[]`。限制页容量和查询范围；导出条件使用独立模型，不复用分页 DTO。
- 响应字段最小化；对外使用 UUID / 稳定业务编号，不暴露自增主键、内部状态、审计字段或敏感信息。删除对外接口 / 字段属于兼容性变更，须保留版本或明确处理调用方。
- 探针、文件、SSE、Webhook 和 204 / 304 按接口适配各自协议，GoFrame 生成的状态码、内容类型、字段和示例须与实际响应一致。尚未提交的流或下载发生错误时也必须脱敏，已提交响应不得再次写 JSON。
- 生产关闭接口文档，CORS 使用明确来源白名单；代理地址只信任配置的 CIDR。管理端接口仍需业务鉴权，路径前缀不能代替权限校验。
- 文件上传由业务侧自行实现，统一上传 OSS；模板不提供本地上传目录、相对 / 绝对路径写入或静态文件托管。

## 验证

- 接口变更时，按 HTTP 方法和路径核对实际注册路由与 Knife4j 使用的 OpenAPI，确保覆盖全部应用接口。对变更接口通过实际路由测试成功与关键失败场景，核对状态码、Content-Type、字段和示例。特殊协议还须验证参数解析失败和未处理异常时的响应，防止重复包装或泄露底层错误。
