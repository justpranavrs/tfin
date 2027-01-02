package sharkd

// TapType identifies a tap type accepted by sharkd's tap method.
type TapType string

const (
	// TapTypeConvEthernet requests Ethernet conversations.
	TapTypeConvEthernet TapType = "conv:Ethernet"
	// TapTypeConvIPv4 requests IPv4 conversations.
	TapTypeConvIPv4 TapType = "conv:IPv4"
	// TapTypeConvIPv6 requests IPv6 conversations.
	TapTypeConvIPv6 TapType = "conv:IPv6"
	// TapTypeConvTCP requests TCP conversations.
	TapTypeConvTCP TapType = "conv:TCP"
	// TapTypeConvUDP requests UDP conversations.
	TapTypeConvUDP TapType = "conv:UDP"

	// TapTypeExpert requests expert information (errors, warnings, notes and chats).
	TapTypeExpert TapType = "expert"
	// TapTypeStatHTTP requests HTTP packet counts by request method and response code.
	TapTypeStatHTTP TapType = "stat:http"
)
