package jsonrpc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode"
)

const ServerVersion = "2.0"

var (
	ErrIncorrectReq = errors.New("incorrect request")
	ErrParseReq     = errors.New("can't parse request")
)

type Request struct {
	Version string           `json:"jsonrpc"`
	Method  string           `json:"method"`
	Params  *json.RawMessage `json:"params,omitempty"`
	ID      *json.RawMessage `json:"id"`
}

func ParseRequests(body io.Reader) ([]Request, bool, error) {
	reqs := make([]Request, 0, 1)
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, false, err
	}
	body = io.NopCloser(bytes.NewBuffer(data))
	var firstSymbol uint8
	for _, symbol := range data {
		if !unicode.IsSpace(rune(symbol)) {
			firstSymbol = symbol
			break
		}
	}
	if firstSymbol != 123 && firstSymbol != 91 { // { - 123, [ - 91
		return nil, false, ErrIncorrectReq
	}
	if firstSymbol == 123 {
		var req Request
		if err = json.Unmarshal(data, &req); err != nil {
			return nil, false, fmt.Errorf("%w: %s", ErrParseReq, err)
		}
		reqs = append(reqs, req)
		return reqs, false, nil
	}
	if err = json.Unmarshal(data, &reqs); err != nil {
		return nil, true, fmt.Errorf("%w: %s", ErrParseReq, err)
	}
	return reqs, true, nil
}
