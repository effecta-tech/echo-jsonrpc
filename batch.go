package jsonrpc

import (
	"bytes"
	"github.com/labstack/echo/v4"
	"io"
	"net/http"
	"sync"
)

const DefaultWriterBufferSize = 2048

type Batch struct {
	echo    *echo.Echo
	jCtx    JContext
	reqs    []Request
	tasks   []*Task
	current int
	ready   *sync.WaitGroup
}

func NewBatch(echo *echo.Echo, jCtx JContext) *Batch {
	reqs := jCtx.JSONRPCRequests()
	return &Batch{
		echo:  echo,
		tasks: make([]*Task, 0, len(reqs)),
		reqs:  reqs,
		ready: &sync.WaitGroup{},
		jCtx:  jCtx,
	}
}

func (b *Batch) Run(s *Server) {
	b.ready.Add(len(b.reqs))
	for i, _ := range b.reqs {
		task := NewTask(b)
		task.position = i
		task.jCtx.JSONRPCSetCurrentRequest(i)
		b.tasks = append(b.tasks, task)
		if i == 0 { // FIFO
			task.Activate()
		}
		// Serve requests
		go func() {
			defer b.ready.Done()
			defer task.Done()
			if err := s.ServeRequest(task.jCtx, s.batchReqsMiddlewares...); err != nil {
				_ = task.jCtx.JSONRPCErrorResponse(ErrInternal(err.Error()))
			}
			_ = task.size
		}()
	}
}

func (b *Batch) Wait() {
	b.ready.Wait()
}

func (b *Batch) Flush() {
	for _, t := range b.tasks {
		t.Activate()
	}
}

func (b *Batch) Next() {
	if b.current < len(b.tasks) {
		b.tasks[b.current].Activate()
		return
	}
	b.current++
}

type Task struct {
	echoCtx   echo.Context
	jCtx      JContext
	batch     *Batch
	activated bool // Had been run
	done      bool // Task is done
	completed bool // All data is written
	position  int

	// Writer
	statusCode int
	size       uint64
	buffer     io.ReadWriter
	rw         http.ResponseWriter
}

func NewTask(batch *Batch) *Task {
	newEchoCtx := batch.echo.AcquireContext()
	newJCtx := batch.jCtx.JSONRPCloneContext(newEchoCtx)
	task := &Task{
		echoCtx: newEchoCtx,
		rw:      batch.jCtx.Response().Writer,
		buffer:  bytes.NewBuffer(make([]byte, 0, DefaultWriterBufferSize)),
		batch:   batch,
		jCtx:    newJCtx,
	}
	newJCtx.Response().Writer = task
	return task
}

func (t *Task) Done() {
	t.done = true
	if t.done && t.activated {
		t.completed = true
	}
	/*if t.position != len(t.batch.tasks)-1 && t.size > 0 {
		_, _ = t.Write([]byte(", "))
	}*/
	t.batch.Next()
	t.batch.echo.ReleaseContext(t.echoCtx)
}

func (t *Task) Activate() {
	if t.completed {
		return
	}
	t.activated = true
	if t.done {
		t.completed = true
	}
	if t.size > 0 {
		_, _ = t.Write([]byte(","))
	}
	data, _ := io.ReadAll(t.buffer)
	if len(data) > 0 {
		_, _ = t.rw.Write(data)
	}
}

func (t *Task) Flush() {
	if t.activated {
		t.rw.(http.Flusher).Flush()
	}
}

func (t *Task) Header() http.Header {
	// TODO implement me
	// Merge strategy
	return make(http.Header)
}

func (t *Task) Write(b []byte) (n int, err error) {
	if t.activated {
		n, err = t.rw.Write(b)
		t.size += uint64(n)
		return
	}
	n, err = t.buffer.Write(b)
	t.size += uint64(n)
	return
}

func (t *Task) WriteHeader(statusCode int) {
	t.statusCode = statusCode
}
