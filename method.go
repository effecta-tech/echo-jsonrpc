package jsonrpc

type Method struct {
	Name        string
	Middlewares []MiddlewareFunc
	Handler     HandlerFunc
}
