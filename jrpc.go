package jsonrpc

type MiddlewareFunc func(next HandlerFunc) HandlerFunc

type HandlerFunc func(c JContext) error
