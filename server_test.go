package jsonrpc

import (
	"testing"
)

func TestServerMethod(t *testing.T) {
	/*method, payload := "testing", "method_testing"
	srv := NewServer().AddMethod(method, func(c echo.Context) error {
		return c.String(200, payload)
	})
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"jsonrpc":"2.0","id":"1","method":"testing"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := srv.echo.NewContext(req, rec)

	if assert.NoError(t, srv.methods["testing"].Handler(c)) {
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, payload, rec.Body.String())
	}*/
}
