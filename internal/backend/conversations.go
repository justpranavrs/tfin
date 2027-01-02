package backend

import (
	"fmt"

	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// ReadConversations fetches Ethernet, IPv4, IPv6, TCP, and UDP conversations
// from sharkd in one tap request. Results are keyed by their tap name because
// sharkd may return them in a different order than requested.
func ReadConversations(client *sharkd.SharkdClient) (map[sharkd.TapType][]sharkd.TapConversation, error) {
	if client == nil {
		return nil, fmt.Errorf("read conversations: sharkd client is not running")
	}

	response, err := client.Tap(sharkd.TapParams{Taps: []sharkd.TapType{
		sharkd.TapTypeConvEthernet,
		sharkd.TapTypeConvIPv4,
		sharkd.TapTypeConvIPv6,
		sharkd.TapTypeConvTCP,
		sharkd.TapTypeConvUDP,
	}})
	if err != nil {
		return nil, fmt.Errorf("read conversations: %w", err)
	}

	conversations := make(map[sharkd.TapType][]sharkd.TapConversation, len(response.Result.Taps))
	for _, tap := range response.Result.Taps {
		conversations[tap.Tap] = tap.Convs
	}

	return conversations, nil
}
