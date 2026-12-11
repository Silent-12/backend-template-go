// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package example

import (
	"context"

	"backend-template-go/api/example/v1"
)

type IExampleV1 interface {
	ListLogs(ctx context.Context, req *v1.ListLogsReq) (res *v1.ListLogsRes, err error)
	ProbeUpstream(ctx context.Context, req *v1.ProbeUpstreamReq) (res *v1.ProbeUpstreamRes, err error)
}
