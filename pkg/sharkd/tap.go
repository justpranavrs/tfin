package sharkd

import (
	"encoding/json/v2"
	"fmt"
)

// MaxTaps is the maximum number of taps accepted by sharkd's tap method (tap0 through tap15).
const MaxTaps = 16

// Tap gets statistics from up to MaxTaps taps in one request.
func (c *SharkdClient) Tap(params TapParams) (*TapResponse, error) {
	response := new(TapResponse)
	if err := c.send(MethodTap, params, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}

	return response, nil
}

// TapParams contains the parameters for a tap request.
type TapParams struct {
	// Filter is the display filter applied to all requested taps.
	Filter string `json:"-"`
	// Taps lists the tap type requests in order. Sharkd expects these as
	// dynamic tap0, tap1, ... parameters.
	Taps []TapType `json:"-"`
}

// MarshalJSON encodes TapParams and its taps as sharkd expects.
func (p TapParams) MarshalJSON() ([]byte, error) {
	if len(p.Taps) > MaxTaps {
		return nil, fmt.Errorf("tap supports at most %d taps", MaxTaps)
	}

	params := make(map[string]any, 1+len(p.Taps))
	if p.Filter != "" {
		params["filter"] = p.Filter
	}
	for i, tap := range p.Taps {
		params[fmt.Sprintf("tap%d", i)] = tap
	}

	return json.Marshal(params)
}

// TapDetail describes one expert information entry returned by the expert tap.
type TapDetail struct {
	// Frame is the number of the frame that generated the expert information.
	Frame int `json:"f"`
	// Severity is the severity of the expert information.
	Severity string `json:"s,omitempty"`
	// Group is the expert information group.
	Group string `json:"g,omitempty"`
	// Message is the expert information message.
	Message string `json:"m"`
	// Protocol is the protocol that the message applies to.
	Protocol string `json:"p,omitempty"`
}

// TapStat is a statistics entry returned by a stats tap. Sub contains nested
// statistics entries.
type TapStat struct {
	// Name is the statistics item name.
	Name string `json:"name"`
	// Count is the statistics item counter.
	Count int `json:"count"`
	// Avg is the average value, when present.
	Avg float64 `json:"avg,omitempty"`
	// Min is the minimum value, when present.
	Min float64 `json:"min,omitempty"`
	// Max is the maximum value, when present.
	Max float64 `json:"max,omitempty"`
	// Rate is the item rate, when present.
	Rate float64 `json:"rate,omitempty"`
	// Perc is the item percentage, when present.
	Perc float64 `json:"perc,omitempty"`
	// BurstRate is the burst rate, when present.
	BurstRate float64 `json:"burstrate,omitempty"`
	// BurstCount is the maximum burst count, when present.
	BurstCount int `json:"burstcount,omitempty"`
	// BurstTime is the burst start time, when present.
	BurstTime float64 `json:"bursttime,omitempty"`
	// Sub contains nested statistics entries.
	Sub []TapStat `json:"sub,omitempty"`
}

// TapConversation describes one conversation returned by a conv tap.
type TapConversation struct {
	// SourceAddress is the source address.
	SourceAddress string `json:"saddr"`
	// DestinationAddress is the destination address.
	DestinationAddress string `json:"daddr"`
	// SourcePort is the source port, when the protocol has ports.
	SourcePort string `json:"sport,omitempty"`
	// DestinationPort is the destination port, when the protocol has ports.
	DestinationPort string `json:"dport,omitempty"`
	// RXFrames is the number of received frames.
	RXFrames uint64 `json:"rxf"`
	// RXBytes is the number of received bytes.
	RXBytes uint64 `json:"rxb"`
	// TXFrames is the number of transmitted frames.
	TXFrames uint64 `json:"txf"`
	// TXBytes is the number of transmitted bytes.
	TXBytes uint64 `json:"txb"`
	// Start is the relative time of the first packet.
	Start float64 `json:"start"`
	// Stop is the relative time of the last packet.
	Stop float64 `json:"stop"`
	// Filter is the display filter for the conversation.
	Filter string `json:"filter,omitempty"`
}

// TapHost describes one endpoint returned by a host tap.
type TapHost struct {
	// Host is the host address.
	Host string `json:"host"`
	// Port is the host port, when the protocol has ports.
	Port string `json:"port,omitempty"`
	// RXFrames is the number of received frames.
	RXFrames uint64 `json:"rxf"`
	// RXBytes is the number of received bytes.
	RXBytes uint64 `json:"rxb"`
	// TXFrames is the number of transmitted frames.
	TXFrames uint64 `json:"txf"`
	// TXBytes is the number of transmitted bytes.
	TXBytes uint64 `json:"txb"`
	// Filter is the display filter for the endpoint.
	Filter string `json:"filter,omitempty"`
}

// Tap contains the result for one requested tap.
type Tap struct {
	// Tap is the tap type string sent in the request.
	Tap TapType `json:"tap"`
	// Type is the output type produced by the tap.
	Type string `json:"type"`
	// Proto is the protocol short name for conversation, endpoint, and export object taps.
	Proto string `json:"proto,omitempty"`
	// GeoIP reports whether GeoIP information is available for a conversation
	// or endpoint tap.
	GeoIP bool `json:"geoip,omitempty"`
	// Name is the tap name for stats taps.
	Name string `json:"name,omitempty"`
	// Details contains the expert information entries for the expert tap.
	Details []TapDetail `json:"details,omitempty"`
	// Stats contains the statistics entries for stats taps.
	Stats []TapStat `json:"stats,omitempty"`
	// Convs contains the conversations returned by a conv tap.
	Convs []TapConversation `json:"convs,omitempty"`
	// Hosts contains the endpoints returned by a host tap.
	Hosts []TapHost `json:"hosts,omitempty"`
}

// TapResult contains the result of a tap request.
type TapResult struct {
	// Taps contains one result for each requested tap.
	Taps []Tap `json:"taps"`
}

// TapRequest represents a tap request sent to sharkd.
type TapRequest = Request[TapParams]

// TapResponse represents a tap response returned by sharkd.
type TapResponse = Response[TapResult]
