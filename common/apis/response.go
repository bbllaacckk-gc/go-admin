package apis

import (
	"github.com/go-admin-team/go-admin-core/sdk/pkg/response"
)

type responseNew struct {
	response.Response
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func (e *responseNew) SetData(data interface{}) {
	e.Data = data
}

func (e responseNew) Clone() response.Responses {
	return &e
}

func (e *responseNew) SetTraceID(id string) {
	e.RequestId = id
}

func (e *responseNew) SetMsg(s string) {
	e.Msg = s
	e.Message = s
}

func (e *responseNew) SetCode(code int32) {
	e.Code = code
}

func (e *responseNew) SetSuccess(success bool) {
	if !success {
		e.Status = "error"
	}
}
