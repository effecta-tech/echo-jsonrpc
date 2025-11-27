package jsonrpc

import (
	"context"

	"github.com/labstack/echo/v4"
)

type Server struct {
	echo                  *echo.Echo
	mws                   []MiddlewareFunc
	singleReqMiddlewares  []MiddlewareFunc
	batchReqsMiddlewares  []MiddlewareFunc
	batchMiddlewares      []MiddlewareFunc
	allMethodsMiddlewares []MiddlewareFunc
	methods               map[string]Method
}

func NewServer(endpoint string, middlewares ...echo.MiddlewareFunc) *Server {
	return NewServerWithCustomContext(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			jCtx, err := NewContext(c)
			if err != nil {
				return err
			}
			return next(jCtx)
		}
	}, endpoint, middlewares...)
}

func NewServerWithCustomContext(context echo.MiddlewareFunc, endpoint string, middlewares ...echo.MiddlewareFunc) *Server {
	return NewServerWithMiddlewares(endpoint, append([]echo.MiddlewareFunc{context}, middlewares...)...)
}

func NewServerWithMiddlewares(endpoint string, middlewares ...echo.MiddlewareFunc) *Server {
	server := &Server{methods: map[string]Method{}, echo: echo.New()}
	for _, middleware := range middlewares {
		server.echo.Use(middleware)
	}
	if endpoint == "" {
		endpoint = "/"
	}
	server.echo.Any(endpoint, func(c echo.Context) error { // Switch to interface
		return server.HandleRequest(c.(JContext))
	})
	return server
}

func (s *Server) HandleRequest(jCtx JContext) error {
	jCtx.Response().Header().Set(echo.HeaderContentType, echo.MIMEApplicationJSONCharsetUTF8)
	if jCtx.JSONRPCIsBatch() {
		return s.HandleBatch(jCtx)
	}
	return s.HandleSingleRequest(jCtx)
}

func (s *Server) ServeRequest(jCtx JContext, middlewares ...MiddlewareFunc) error {
	var h HandlerFunc
	method, ok := s.methods[jCtx.JSONRPCCurrentRequest().Method]
	h = method.Handler
	if !ok {
		h = func(j JContext) error { // handler when has no method
			if len(jCtx.JSONRPCRequests()) == 0 {
				return jCtx.JSONRPCError(400, ServerVersion, nil, ErrInvalidRequest(nil))
			}

			if jCtx.JSONRPCCurrentRequest().Method == "" {
				return jCtx.JSONRPCError(400, ServerVersion, nil, ErrInvalidRequest(nil))
			}
			return jCtx.JSONRPCErrorResponse(ErrMethodNotFound(jCtx.JSONRPCCurrentRequest().Method))
		}
	}
	middlewares = append(middlewares, s.allMethodsMiddlewares...)
	middlewares = append(middlewares, method.Middlewares...)

	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	if err := h(jCtx); err != nil {
		return err
	}
	return nil
}

func (s *Server) HandleSingleRequest(jCtx JContext) error {
	mws := append(s.mws, s.singleReqMiddlewares...)
	if err := s.ServeRequest(jCtx, mws...); err != nil {
		return jCtx.JSONRPCErrorResponse(ErrInternal(err.Error()))
	}
	return nil
}

func (s *Server) HandleBatch(jCtx JContext) error {
	_ = jCtx.String(200, "[")
	defer func() {
		_ = jCtx.String(200, "]")
	}()
	h := func(jCtx JContext) error {
		batch := NewBatch(s.echo, jCtx)
		batch.Run(s)
		batch.Wait()
		batch.Flush()
		return nil
	}
	mws := append(s.mws, s.batchMiddlewares...)
	for i := len(mws) - 1; i >= 0; i-- {
		h = s.mws[i](h)
	}
	if err := h(jCtx); err != nil {
		return err
	}
	return nil
}

func (s *Server) Use(middlewares ...MiddlewareFunc) *Server { // Root lvl of middlewares after echo
	s.mws = middlewares
	return s
}

func (s *Server) BatchMiddlewares(middlewares ...MiddlewareFunc) *Server { // Applying to all batch request
	s.batchMiddlewares = middlewares
	return s
}

func (s *Server) BatchReqsMiddlewares(middlewares ...MiddlewareFunc) *Server { // Applying to any request in batch
	s.batchReqsMiddlewares = middlewares
	return s
}

func (s *Server) SingleRequestMiddlewares(middlewares ...MiddlewareFunc) *Server { // Applying to single request (non-batched)
	s.singleReqMiddlewares = middlewares
	return s
}

func (s *Server) AllMethodsMiddlewares(middlewares ...MiddlewareFunc) *Server { // Applying to all json-rpc methods
	s.allMethodsMiddlewares = middlewares
	return s
}

func (s *Server) AddMethod(name string, handler HandlerFunc, middlewares ...MiddlewareFunc) *Server { // You can add middleware for method here
	s.methods[name] = Method{
		Name:        name,
		Middlewares: middlewares,
		Handler:     handler,
	}
	return s
}

func (s *Server) AddMethods(methods ...Method) *Server {
	for _, method := range methods {
		s.methods[method.Name] = method
	}
	return s
}

func (s *Server) Start(addr string) error {
	return s.echo.Start(addr)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.echo.Shutdown(ctx)
}
