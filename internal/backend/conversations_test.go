package backend

import (
	json "encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// TestReadConversations checks that all conversation taps are requested in one
// request and that results are mapped back by tap name.
func TestReadConversations(t *testing.T) {
	requestFile := filepath.Join(t.TempDir(), "request.json")
	t.Setenv("TAP_REQUEST_FILE", requestFile)

	response := `{
		"jsonrpc": "2.0",
		"id": 1,
		"result": {
			"taps": [
				{
					"tap": "conv:UDP",
					"type": "conv",
					"proto": "UDP",
					"convs": [
						{
							"saddr": "192.168.1.10",
							"daddr": "192.168.1.1",
							"sport": "58164",
							"dport": "53",
							"rxf": 1,
							"rxb": 98,
							"txf": 1,
							"txb": 71,
							"start": 0.164432,
							"stop": 0.342976
						}
					]
				},
				{
					"tap": "conv:TCP",
					"type": "conv",
					"proto": "TCP",
					"convs": []
				},
				{
					"tap": "conv:IPv6",
					"type": "conv",
					"proto": "IPv6",
					"convs": []
				},
				{
					"tap": "conv:IPv4",
					"type": "conv",
					"proto": "IPv4",
					"convs": [
						{
							"saddr": "192.168.1.10",
							"daddr": "192.168.1.1",
							"rxf": 12,
							"rxb": 864,
							"txf": 12,
							"txb": 690,
							"start": 0.164432,
							"stop": 23.135927
						}
					]
				},
				{
					"tap": "conv:Ethernet",
					"type": "conv",
					"proto": "Ethernet",
					"convs": []
				}
			]
		}
	}`

	sharkd.WriteFakeSharkd(t, fmt.Sprintf(`
		echo 'Hello in child.' >&2
		IFS= read -r request
		printf '%%s' "$request" > "$TAP_REQUEST_FILE"
		printf '%%s\n' '%s'
		IFS= read -r _
		printf '%%s\n' '{"jsonrpc":"2.0","id":2,"result":{"status":"OK"}}'
	`, response))

	client, err := NewClient(t.Context())
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() {
		_ = Close(client)
	})

	conversations, err := ReadConversations(client)
	if err != nil {
		t.Fatalf("ReadConversations() error = %v", err)
	}

	if len(conversations) != 5 {
		t.Fatalf("ReadConversations() returned %d taps, want 5", len(conversations))
	}
	if got := conversations[sharkd.TapTypeConvUDP]; len(got) != 1 || got[0].SourcePort != "58164" || got[0].DestinationPort != "53" {
		t.Fatalf("UDP conversations = %#v, want one conversation from port 58164 to 53", got)
	}
	if got := conversations[sharkd.TapTypeConvIPv4]; len(got) != 1 || got[0].SourceAddress != "192.168.1.10" || got[0].DestinationAddress != "192.168.1.1" {
		t.Fatalf("IPv4 conversations = %#v, want 192.168.1.10 to 192.168.1.1", got)
	}
	for _, tap := range []sharkd.TapType{sharkd.TapTypeConvEthernet, sharkd.TapTypeConvIPv6, sharkd.TapTypeConvTCP} {
		if got := conversations[tap]; len(got) != 0 {
			t.Fatalf("%s conversations = %#v, want none", tap, got)
		}
	}

	requestBytes, err := os.ReadFile(requestFile)
	if err != nil {
		t.Fatalf("read Tap request: %v", err)
	}
	var request struct {
		Method string            `json:"method"`
		Params map[string]string `json:"params"`
	}
	if err := json.Unmarshal(requestBytes, &request); err != nil {
		t.Fatalf("unmarshal Tap request: %v", err)
	}
	if request.Method != "tap" {
		t.Fatalf("request method = %q, want tap", request.Method)
	}
	wantTaps := map[string]string{
		"tap0": string(sharkd.TapTypeConvEthernet),
		"tap1": string(sharkd.TapTypeConvIPv4),
		"tap2": string(sharkd.TapTypeConvIPv6),
		"tap3": string(sharkd.TapTypeConvTCP),
		"tap4": string(sharkd.TapTypeConvUDP),
	}
	if len(request.Params) != len(wantTaps) {
		t.Fatalf("request params = %#v, want %d tap entries", request.Params, len(wantTaps))
	}
	for key, want := range wantTaps {
		if got := request.Params[key]; got != want {
			t.Fatalf("request params[%q] = %q, want %q", key, got, want)
		}
	}
}

// TestReadConversationsNilClient checks that a missing client returns an error.
func TestReadConversationsNilClient(t *testing.T) {
	t.Parallel()

	if _, err := ReadConversations(nil); err == nil {
		t.Fatal("ReadConversations(nil) error = nil, want error")
	}
}
