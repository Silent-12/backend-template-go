// Package v1 定义示例模块的请求和响应协议，供派生服务照此扩展业务接口。
package v1

import (
	"net/http"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"

	"backend-template-go/internal/model"
)

// ListLogsReq 定义分页查询访问日志的协议，页码和页容量由入口校验。
// 示例模块保持模块根目录；派生服务应按实际端别把路由迁移到 admin 或 user 前缀下。
type ListLogsReq struct {
	g.Meta `path:"/example/logs" method:"get" tags:"示例模块" summary:"分页查询访问日志" dc:"按创建时间倒序分页查询访问日志。无记录时 list 为 []。MySQL 未启用时返回 HTTP 503。"`
	// Page 从 1 开始，默认第一页。GoFrame 的查询参数文档需显式声明数值边界。
	Page int `json:"page" in:"query" v:"min:1#页码最小为 1" d:"1" dc:"当前页码，从 1 开始" eg:"1" minimum:"1"`
	// PageSize 限制单次查询的记录数。
	PageSize int `json:"pageSize" in:"query" v:"min:1|max:100#每页条数需在 1 到 100 之间" d:"20" dc:"每页条数，1 到 100" eg:"20" minimum:"1" maximum:"100"`
}

// ListLogsRes 是访问日志分页结果，空列表编码为 []。
type ListLogsRes struct {
	g.Meta `dc:"访问日志及分页统计" resEg:"openapi/examples/logs.json"`
	// List 是当前页的日志记录，按创建时间倒序。
	List []LogItem `json:"list" dc:"访问日志列表，无记录时为空数组"`
	// Pagination 是页码分页统计。
	Pagination model.Pagination `json:"pagination" dc:"分页统计"`
}

// EnhanceResponseStatus 记录分页参数错误、数据库未启用和查询失败时的响应。
func (ListLogsRes) EnhanceResponseStatus() map[goai.EnhancedStatusCode]goai.EnhancedStatusType {
	return map[goai.EnhancedStatusCode]goai.EnhancedStatusType{
		http.StatusBadRequest:          errorResponse(http.StatusBadRequest, "请求参数不合法"),
		http.StatusServiceUnavailable:  errorResponse(http.StatusServiceUnavailable, "服务暂时不可用"),
		http.StatusInternalServerError: errorResponse(http.StatusInternalServerError, "服务器内部错误"),
	}
}

// LogItem 是访问日志的对外投影，不暴露自增主键和客户端 IP。
type LogItem struct {
	// TraceID 是服务端生成的请求追踪编号。
	TraceID string `json:"traceId" dc:"请求追踪编号"`
	// Method 是 HTTP 请求方法。
	Method string `json:"method" dc:"HTTP 请求方法"`
	// Path 是匹配到的路由模板，不含查询参数。
	Path string `json:"path" dc:"匹配的路由模板"`
	// StatusCode 是响应状态码。
	StatusCode int `json:"statusCode" dc:"HTTP 响应状态码"`
	// DurationMS 是请求处理耗时。
	DurationMS int64 `json:"durationMs" dc:"处理耗时，毫秒"`
	// CreatedAt 是记录写入时间。
	CreatedAt int64 `json:"createdAt" dc:"记录创建时间，Unix 毫秒"`
}

// ProbeUpstreamReq 定义示例上游探测协议，不接受调用方指定地址。
type ProbeUpstreamReq struct {
	g.Meta `path:"/example/upstream" method:"get" tags:"示例模块" summary:"探测示例上游可达性" dc:"探测服务配置的示例上游，无需请求参数。上游未配置时返回 HTTP 501，连接失败或上游返回非 2xx 时返回 HTTP 503。"`
}

// ProbeUpstreamRes 返回示例上游的响应状态，演示同时处理网络错误与 HTTP 状态。
type ProbeUpstreamRes struct {
	g.Meta `dc:"上游探测成功" resEg:"openapi/examples/upstream.json"`
	// StatusCode 是上游返回的 HTTP 状态码。
	StatusCode int `json:"statusCode" dc:"示例上游返回的 HTTP 状态码"`
}

// EnhanceResponseStatus 记录示例上游未配置和探测失败时的响应。
func (ProbeUpstreamRes) EnhanceResponseStatus() map[goai.EnhancedStatusCode]goai.EnhancedStatusType {
	return map[goai.EnhancedStatusCode]goai.EnhancedStatusType{
		http.StatusNotImplemented:     errorResponse(http.StatusNotImplemented, "功能尚未实现"),
		http.StatusServiceUnavailable: errorResponse(http.StatusServiceUnavailable, "服务暂时不可用"),
	}
}

// errorRes 描述统一错误响应，data 使用可空字段让 GoFrame 生成 nullable schema。
type errorRes struct {
	g.Meta    `dc:"标准业务错误响应"`
	Code      int     `json:"code" dc:"与实际 HTTP 状态一致的错误码"`
	Message   string  `json:"message" dc:"安全的错误提示"`
	Data      *string `json:"data" dc:"请求失败时固定为 null" nullable:"true"`
	Timestamp int64   `json:"timestamp" dc:"Unix 毫秒时间戳"`
	TraceID   string  `json:"traceId" dc:"与 X-Trace-Id 一致的请求追踪编号"`
}

// errorResponse 为指定 HTTP 状态生成统一错误响应的 OpenAPI 定义及示例。
func errorResponse(status int, message string) goai.EnhancedStatusType {
	return goai.EnhancedStatusType{
		Response: errorRes{},
		Examples: map[string]any{"error": errorRes{
			Code:      status,
			Message:   message,
			Timestamp: 1796947200000,
			TraceID:   "0123456789abcdef0123456789abcdef",
		}},
	}
}
