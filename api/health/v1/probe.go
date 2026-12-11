package v1

import (
	"net/http"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

// LiveReq 定义存活探针协议，无需请求参数。
type LiveReq struct {
	g.Meta `path:"/livez" method:"get" tags:"健康探针" summary:"检查服务存活状态" dc:"判断服务进程是否能响应 HTTP 请求，不检查 MySQL 或 Redis。"`
}

// LiveRes 返回探针协议的存活状态。
type LiveRes struct {
	g.Meta `mime:"application/json" dc:"服务进程可响应" resEg:"openapi/examples/probe_ok.json"`
	Status string `json:"status" dc:"服务存活状态，固定为 ok" eg:"ok"`
}

// ReadyReq 定义就绪探针协议，无需请求参数。
type ReadyReq struct {
	g.Meta `path:"/readyz" method:"get" tags:"健康探针" summary:"检查服务就绪状态" dc:"并行检查已启用的 MySQL 和 Redis。任一已启用依赖不可用时返回 HTTP 503，未启用的依赖不参与判断。"`
}

// ReadyRes 返回所有已启用依赖均可用时的就绪状态。
type ReadyRes struct {
	g.Meta `mime:"application/json" dc:"已启用的依赖均可用" resEg:"openapi/examples/probe_ok.json"`
	Status string `json:"status" dc:"服务就绪状态，固定为 ok" eg:"ok"`
}

// NotReadyRes 返回至少一个已启用依赖不可用时的就绪状态。
type NotReadyRes struct {
	g.Meta `mime:"application/json" dc:"至少一个已启用的依赖不可用"`
	Status string `json:"status" dc:"服务未就绪，固定为 unavailable" eg:"unavailable"`
}

// EnhanceResponseStatus 向 GoFrame 声明就绪探针的 HTTP 503 响应和示例。
func (ReadyRes) EnhanceResponseStatus() map[goai.EnhancedStatusCode]goai.EnhancedStatusType {
	return map[goai.EnhancedStatusCode]goai.EnhancedStatusType{
		http.StatusServiceUnavailable: {
			Response: NotReadyRes{},
			Examples: map[string]any{"unavailable": NotReadyRes{Status: "unavailable"}},
		},
	}
}
