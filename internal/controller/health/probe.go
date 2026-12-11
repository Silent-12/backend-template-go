package health

import (
	"context"
	"net/http"

	"github.com/gogf/gf/v2/frame/g"

	v1 "backend-template-go/api/health/v1"
	"backend-template-go/internal/infrastructure"
)

// Live 检查服务存活状态，直接写入探针协议响应，不访问外部依赖。
func (c *Controller) Live(ctx context.Context, _ *v1.LiveReq) (res *v1.LiveRes, err error) {
	res = &v1.LiveRes{Status: "ok"}
	g.RequestFromCtx(ctx).Response.WriteJson(res)
	return res, nil
}

// Ready 检查服务就绪状态，任一已启用依赖故障时直接写入探针协议的 503 响应。
func (c *Controller) Ready(ctx context.Context, _ *v1.ReadyReq) (res *v1.ReadyRes, err error) {
	response := g.RequestFromCtx(ctx).Response
	for _, status := range c.resources.Health(ctx) {
		if status == infrastructure.StatusDown {
			response.WriteHeader(http.StatusServiceUnavailable)
			response.WriteJson(v1.NotReadyRes{Status: "unavailable"})
			return nil, nil
		}
	}
	res = &v1.ReadyRes{Status: "ok"}
	response.WriteJson(res)
	return res, nil
}
