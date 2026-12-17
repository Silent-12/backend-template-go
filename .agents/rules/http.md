# 出站 HTTP 请求

- 所有本项目代码主动发送的 HTTP 请求，包括测试中的实际请求，统一通过 `internal/httpclient.New` 创建 Resty 客户端。不得直接使用 `http.Client`、`http.DefaultClient`、`http.Get/Post`、GoFrame `g.Client/gclient` 或在业务包调用 `resty.New*`。
- `net/http` 可用于服务端、状态码、Handler、Header 和统一工厂中的 Transport；纯入站测试使用 `httptest.NewRequest`。第三方 SDK 内部实现不在此静态检查范围内，新增 SDK 时需核实其 HTTP 配置方式。
- 上游客户端由 `httpclient.Registry` 统一创建与关闭，业务不自行创建客户端，也不自行调用 `CloseIdleConnections`。
- 每个上游独立创建并复用客户端，启动后不并发修改其配置；每次通过 `R().SetContext(ctx)` 创建请求。认证头、结果对象、请求参数放在 Request 上，禁止用共享客户端保存用户态数据。
- 工厂的 `SetPreRequestHook` 负责在最终请求头合并后按当前 Context 重建追踪头，业务不得覆盖它；扩展请求处理使用 `OnBeforeRequest`。
- 默认开启证书校验，配置有限超时、响应体上限和连接池；关闭自动重试、重定向、Cookie 持久化和报文调试。不得用 `InsecureSkipVerify` 解决证书问题。
- 调用方必须同时处理 `err` 和 HTTP 状态；Resty 的非 2xx 响应不等于网络错误。需要特定状态语义时由上游适配组件转换为领域结果或安全错误。
- 仅在证明幂等且请求体可重放时按上游单独配置有限重试；支付、创建、发货等写请求不得默认重试。跨主机重定向和自动转发凭据必须有明确设计。
- 上游地址来自可信配置，不直接接收用户传入的完整 URL；防范 SSRF。流式读取由业务侧限定大小并关闭响应 Body，不把普通请求改成无界读取。
