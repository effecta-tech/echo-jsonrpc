package jsonrpc

import (
	"encoding/json"
	"fmt"
	"github.com/labstack/echo/v4"
	"sync"
)

type JContext interface {
	JSONRPCloneContext(ctx echo.Context) JContext
	JSONRPCParseRequests() error
	JSONRPCRequests() []Request
	JSONRPCCurrentRequest() Request
	JSONRPCIsBatch() bool
	JSONRPCSetCurrentRequest(pos int)
	JSONRPCCurrentRequestPos() int
	JSONRPCResponse(any) error
	JSONRPCErrorResponse(*Error) error
	JSONRPCWriteResponsePrefix() error
	JSONRPCRequestVersion() string
	JSONRPCRequestID() *json.RawMessage
	JSONRPCError(code int, version string, id *json.RawMessage, e *Error) error

	echo.Context
}

type Context struct {
	currentRequest    Request
	currentRequestPos int
	requests          []Request
	isBatch           bool
	echo.Context
	sync.RWMutex
}

func NewContext(c echo.Context) (*Context, error) {
	ctx := &Context{Context: c}
	return ctx, ctx.JSONRPCParseRequests()
}

func CloneContext(rpc *Context, pos int, c echo.Context) *Context {
	return &Context{
		requests:       rpc.requests,
		isBatch:        rpc.isBatch,
		currentRequest: rpc.requests[pos],
		Context:        c,
	}
}

func (c *Context) JSONRPCCurrentRequest() Request {
	c.RLock()
	defer c.RUnlock()
	return c.currentRequest
}

func (c *Context) JSONRPCRequests() []Request {
	c.RLock()
	defer c.RUnlock()
	return c.requests
}

func (c *Context) JSONRPCCurrentRequestPos() int {
	c.RLock()
	defer c.RUnlock()
	return c.currentRequestPos
}

func (c *Context) JSONRPCIsBatch() bool {
	c.RLock()
	defer c.RUnlock()
	return c.isBatch
}

func (c *Context) JSONRPCParseRequests() error {
	if len(c.requests) > 0 { // Already parsed
		return nil
	}
	reqs, batch, err := ParseRequests(c.Request().Body)
	if err != nil {
		return err
	}
	c.requests = reqs
	c.isBatch = batch
	if !batch {
		c.currentRequest = reqs[0]
	}
	return nil
}

func (c *Context) JSONRPCSetCurrentRequest(pos int) {
	c.currentRequest = c.requests[pos]
	c.currentRequestPos = pos
}

func (c *Context) JSONRPCResponse(i any) error {
	req := c.currentRequest
	version := ServerVersion
	if req.Version != "" {
		version = req.Version
	}
	return c.JSON(200, Response{
		Version: version,
		ID:      req.ID,
		Result:  i,
	})
}

func (c *Context) JSONRPCWriteResponsePrefix() error {
	req := c.currentRequest
	version := ServerVersion
	if req.Version != "" {
		version = req.Version
	}
	b, err := json.Marshal(req.ID)
	if err != nil {
		return err
	}
	_, err = c.Response().Writer.Write([]byte(fmt.Sprintf(`{"jsonrpc": "%s", "id": %s, "result": `, version, string(b))))
	return err
}

func (c *Context) JSONRPCRequestVersion() string {
	version := ServerVersion
	if c.currentRequest.Version != "" {
		version = c.currentRequest.Version
	}
	return version
}

func (c *Context) JSONRPCRequestID() *json.RawMessage {
	return c.currentRequest.ID
}

func (c *Context) JSONRPCErrorResponse(e *Error) error {
	return c.JSON(200, Response{
		Version: c.JSONRPCRequestVersion(),
		ID:      c.JSONRPCRequestID(),
		Error:   e,
	})
}

func (c *Context) JSONRPCError(code int, version string, id *json.RawMessage, e *Error) error {
	return c.JSON(code, Response{
		Version: version,
		ID:      id,
		Error:   e,
	})
}

func (c *Context) JSONRPCloneContext(e echo.Context) JContext {
	newCtx := &Context{
		Context:  e,
		requests: c.requests,
		isBatch:  c.isBatch,
	}
	newCtx.Reset(c.Request().Clone(c.Request().Context()), c.Response().Writer)
	newCtx.SetPath(c.Path())
	newCtx.SetParamNames(c.ParamNames()...)
	newCtx.SetParamValues(c.ParamValues()...)
	newCtx.SetHandler(c.Handler())
	return newCtx
}
