package jsonrpc

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseRequestsSingleReq(t *testing.T) {
	reqs, batch, err := ParseRequests(strings.NewReader(`{"jsonrpc":"2.0","id":"1","method":"testing"}`))
	require.NoError(t, err)
	require.Len(t, reqs, 1)
	require.False(t, batch)
}

func TestParseRequestsBatch(t *testing.T) {
	reqs, batch, err := ParseRequests(strings.NewReader(`[{"jsonrpc":"2.0","id":"1","method":"testing"},{"jsonrpc":"2.0","id":"2","method":"echo"}]`))
	require.NoError(t, err)
	require.Len(t, reqs, 2)
	require.True(t, batch)
}
