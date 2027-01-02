package sharkd

import (
	"bytes"
	json "encoding/json/v2"
	"errors"
	"testing"
)

// TestTap checks that Tap sends the request and decodes tap results.
func TestTap(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"taps": [
						{
							"tap": "expert",
							"type": "expert",
							"details": [
								{
									"f": 279,
									"s": "Note",
									"g": "Sequence",
									"m": "This frame undergoes the connection closing",
									"p": "TCP"
								}
							]
						},
						{
							"tap": "stats:http",
							"type": "stats",
							"name": "HTTP//Packet Counter",
							"stats": [
								{
									"name": "Total HTTP Packets",
									"count": 40,
									"rate": 0.0014,
									"perc": 100,
									"burstrate": 0.02,
									"bursttime": 4.635,
									"sub": [
										{
											"name": "HTTP Request Packets",
											"count": 20,
											"rate": 0.0007,
											"perc": 50
										}
									]
								}
							]
						}
					]
				}
			}
		`)

	response, err := client.Tap(TapParams{Taps: []TapType{TapTypeExpert, TapTypeStatHTTP}})
	if err != nil {
		t.Fatalf("Tap() error = %v", err)
	}
	if len(response.Result.Taps) != 2 {
		t.Fatalf("Tap() result taps = %d, want 2", len(response.Result.Taps))
	}

	expert := response.Result.Taps[0]
	if expert.Tap != "expert" || expert.Type != "expert" {
		t.Fatalf("expert tap = %q, type = %q, want expert", expert.Tap, expert.Type)
	}
	if len(expert.Details) != 1 {
		t.Fatalf("expert details = %d, want 1", len(expert.Details))
	}
	if expert.Details[0].Frame != 279 || expert.Details[0].Severity != "Note" || expert.Details[0].Group != "Sequence" || expert.Details[0].Protocol != "TCP" {
		t.Fatalf("expert detail = %#v, want frame 279 Note Sequence TCP", expert.Details[0])
	}

	stats := response.Result.Taps[1]
	if stats.Tap != "stats:http" || stats.Type != "stats" || stats.Name != "HTTP//Packet Counter" {
		t.Fatalf("stats tap = %#v, want stats:http HTTP//Packet Counter", stats)
	}
	if len(stats.Stats) != 1 || len(stats.Stats[0].Sub) != 1 {
		t.Fatalf("stats entries = %#v, want one entry with one sub entry", stats.Stats)
	}
	if stats.Stats[0].Count != 40 || stats.Stats[0].Sub[0].Name != "HTTP Request Packets" || stats.Stats[0].Sub[0].Count != 20 {
		t.Fatalf("stats entries = %#v, want total 40 and request 20", stats.Stats)
	}

	var request TapRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Method != MethodTap {
		t.Fatalf("request method = %q, want %q", request.Method, MethodTap)
	}
}

// TestTapParams checks that taps are sent as dynamic tapN params.
func TestTapParams(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"taps": []
				}
			}
		`)

	_, err := client.Tap(TapParams{
		Filter: "tcp",
		Taps:   []TapType{"stat:http", "expert"},
	})
	if err != nil {
		t.Fatalf("Tap() error = %v", err)
	}

	var request struct {
		Params struct {
			Filter string `json:"filter"`
			Tap0   string `json:"tap0"`
			Tap1   string `json:"tap1"`
		} `json:"params"`
	}
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Params.Filter != "tcp" {
		t.Fatalf("request filter = %q, want %q", request.Params.Filter, "tcp")
	}
	if request.Params.Tap0 != "stat:http" || request.Params.Tap1 != "expert" {
		t.Fatalf("request taps = %q, %q, want stat:http, expert", request.Params.Tap0, request.Params.Tap1)
	}
}

// TestTapParamsLimit checks that too many taps are rejected when marshaling.
func TestTapParamsLimit(t *testing.T) {
	t.Parallel()

	params := TapParams{Taps: make([]TapType, MaxTaps+1)}
	if _, err := json.Marshal(params); err == nil {
		t.Fatal("Marshal(TapParams) error = nil, want tap limit error")
	}
}

// TestTapError checks that sharkd RPC errors are returned as *Error.
func TestTapError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, &bytes.Buffer{}, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"error": {
					"code": -11012,
					"message": "sharkd_session_process_tap() unknown not recognized"
				}
			}
		`)

	response, err := client.Tap(TapParams{Taps: []TapType{"unknown"}})
	if err == nil {
		t.Fatal("Tap() error = nil, want error")
	}
	if response == nil || response.Error == nil {
		t.Fatalf("Tap() response = %#v, want response with error", response)
	}
	if response.Error.Code != ErrorCode(-11012) {
		t.Fatalf("error code = %d, want %d", response.Error.Code, ErrorCode(-11012))
	}
	if _, ok := errors.AsType[*Error](err); !ok {
		t.Fatalf("Tap() error = %T, want *Error", err)
	}
}
