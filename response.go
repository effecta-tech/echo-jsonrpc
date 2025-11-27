package jsonrpc

import (
	"net/http"

	"github.com/goccy/go-json"
)

type Response struct {
	Version string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id"`
	Result  any              `json:"result,omitempty"`
	Error   *Error           `json:"error,omitempty"`
}

func NewResultResponse(id *json.RawMessage, result any) Response {
	return Response{Version: "2.0", ID: id, Result: result}
}

func NewErrorResponse(id *json.RawMessage, err *Error) Response {
	return Response{Version: "2.0", ID: id, Error: err}
}

func (r Response) WritePrefix(writer http.ResponseWriter) {
	_, _ = writer.Write([]byte(`{"jsonrpc": "` + r.Version + `", `))
	if r.ID != nil {
		_, _ = writer.Write([]byte(`"id": `))
		_, _ = writer.Write(*r.ID)
		_, _ = writer.Write([]byte(`, `))
	}
	if r.Error != nil {
		_, _ = writer.Write([]byte(`"error": `))
		return
	}
	_, _ = writer.Write([]byte(`"result": `))
}

func (r Response) WriteSuffix(writer http.ResponseWriter) {
	_, _ = writer.Write([]byte(`}`))
}
