package sharkd

import (
	"bytes"
	json "encoding/json/v2"
	"errors"
	"testing"
)

// TestSetConf checks that SetConf sends the request and accepts an OK response.
func TestSetConf(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"status": "OK"
				}
			}
		`)

	response, err := client.SetConf(SetConfParams{
		Name:  "tls.keylog_file",
		Value: "false",
	})
	if err != nil {
		t.Fatalf("SetConf() error = %v", err)
	}
	if response.Result.Status != "OK" {
		t.Fatalf("SetConf() status = %q, want %q", response.Result.Status, "OK")
	}

	var request SetConfRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Method != MethodSetConf {
		t.Fatalf("request method = %q, want %q", request.Method, MethodSetConf)
	}
	if request.Params.Name != "tls.keylog_file" {
		t.Fatalf("request name = %q, want %q", request.Params.Name, "tls.keylog_file")
	}
	if request.Params.Value != "false" {
		t.Fatalf("request value = %q, want %q", request.Params.Value, "false")
	}
}

// TestSetConfError checks that sharkd RPC errors are returned as *Error.
func TestSetConfError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, &bytes.Buffer{}, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"error": {
					"code": -4004,
					"message": "No such preference exists"
				}
			}
		`)

	response, err := client.SetConf(SetConfParams{
		Name:  "does.not.exist",
		Value: ":-:",
	})
	if err == nil {
		t.Fatal("SetConf() error = nil, want error")
	}
	if response == nil || response.Error == nil {
		t.Fatalf("SetConf() response = %#v, want response with error", response)
	}
	if response.Error.Code != ErrorCode(-4004) {
		t.Fatalf("error code = %d, want %d", response.Error.Code, ErrorCode(-4004))
	}
	if _, ok := errors.AsType[*Error](err); !ok {
		t.Fatalf("SetConf() error = %T, want *Error", err)
	}
}
