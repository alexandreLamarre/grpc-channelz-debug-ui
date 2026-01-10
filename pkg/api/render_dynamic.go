package api

import (
	"fmt"
	"html/template"
	"net"
	"strings"
	"time"

	"google.golang.org/grpc/channelz/grpc_channelz_v1"
)

type channelRow struct {
	ID              int64
	Name            string
	Type            string
	State           string
	Target          string
	CreatedAt       string
	Events          template.HTML
	CallsStarted    int64
	CallsSucceeded  int64
	CallsFailed     int64
	LastCallStarted string
	SubChannels     template.HTML
	Channels        template.HTML
	Sockets         template.HTML
}

type socketRow struct {
	ID         int64
	Name       string
	LocalAddr  string
	RemoteAddr string
	RemoteName string
	Security   string
	// Stream stats
	StreamsStarted   int64
	StreamsSucceeded int64
	StreamsFailed    int64
	// Message stats
	MessagesSent     int64
	MessagesReceived int64
	KeepAlivesSent   int64
	// Timestamps
	LastLocalStreamCreated  string
	LastRemoteStreamCreated string
	LastMessageSent         string
	LastMessageReceived     string
	// Flow control
	LocalFlowControlWindow  string
	RemoteFlowControlWindow string
}

type serverRow struct {
	ID              int64
	Name            string
	ListenSocket    template.HTML
	CreatedAt       string
	Events          template.HTML
	CallsStarted    int64
	CallsSucceeded  int64
	CallsFailed     int64
	LastCallStarted string
}

func renderTime(t time.Time) string {
	return t.Format(time.RFC3339)
}

// renderAddress formats a channelz Address into a human-readable string
func renderAddress(addr *grpc_channelz_v1.Address) string {
	if addr == nil {
		return "-"
	}

	switch a := addr.GetAddress().(type) {
	case *grpc_channelz_v1.Address_TcpipAddress:
		if a.TcpipAddress == nil {
			return "-"
		}
		ip := net.IP(a.TcpipAddress.GetIpAddress())
		port := a.TcpipAddress.GetPort()
		if ip.To4() != nil {
			return fmt.Sprintf("%s:%d", ip.String(), port)
		}
		// IPv6 addresses need brackets
		return fmt.Sprintf("[%s]:%d", ip.String(), port)

	case *grpc_channelz_v1.Address_UdsAddress_:
		if a.UdsAddress == nil {
			return "-"
		}
		return fmt.Sprintf("unix://%s", a.UdsAddress.GetFilename())

	case *grpc_channelz_v1.Address_OtherAddress_:
		if a.OtherAddress == nil {
			return "-"
		}
		name := a.OtherAddress.GetName()
		if name == "" {
			return "other"
		}
		return name

	default:
		return "-"
	}
}

func renderChannelRef(ref *grpc_channelz_v1.ChannelRef) string {
	var name string
	if ref.GetName() != "" {
		name = fmt.Sprintf("%d | %s", ref.GetChannelId(), ref.GetName())
	} else {
		name = fmt.Sprintf("%d", ref.GetChannelId())
	}
	return fmt.Sprintf(`<a href="/channelz/channel/%d?view=card"> %s </a>`, ref.GetChannelId(), name)
}

func renderSubChannelRef(ref *grpc_channelz_v1.SubchannelRef) string {
	var name string
	if ref.GetName() != "" {
		name = fmt.Sprintf("%d | %s", ref.GetSubchannelId(), ref.GetName())
	} else {
		name = fmt.Sprintf("%d", ref.GetSubchannelId())
	}
	return fmt.Sprintf(`<a href="/channelz/subchannel/%d?view=card"> %s </a>`, ref.GetSubchannelId(), name)
}

func renderSocketRef(ref *grpc_channelz_v1.SocketRef) string {
	var name string
	if ref.GetName() != "" {
		name = fmt.Sprintf("%d | %s", ref.GetSocketId(), ref.GetName())
	} else {
		name = fmt.Sprintf("%d", ref.GetSocketId())
	}
	return fmt.Sprintf(`<a href="/channelz/socket/%d?view=card"> %s </a>`, ref.GetSocketId(), name)
}

func writeList(items []string) string {
	sb := strings.Builder{}
	sb.WriteString("<ul>")
	for _, item := range items {
		sb.WriteString("<li>")
		sb.WriteString(item)
		sb.WriteString("</li>")
	}
	sb.WriteString("</ul>")
	return sb.String()
}

// writeListItems returns just the <li> items without the <ul> wrapper (for card templates)
func writeListItems(items []string) string {
	sb := strings.Builder{}
	for _, item := range items {
		sb.WriteString("<li>")
		sb.WriteString(item)
		sb.WriteString("</li>")
	}
	return sb.String()
}

func writeCell(content string) string {
	return fmt.Sprintf("<td> %s </td>", content)
}

func renderEvents(trace *grpc_channelz_v1.ChannelTrace) string {
	tableContents := strings.Builder{}
	for _, event := range trace.GetEvents() {
		tableContents.WriteString(renderEvent(event))
	}
	return fmt.Sprintf(`<details>
		<summary>
			details (%d)
		</summary>
		<table>
			<tr>
				<th> Timestamp </th>
				<th> Severity </th>
				<th> Description </th>
			</tr>
			%s
		</table>
	</details>
	`, trace.GetNumEventsLogged(), tableContents.String())
}

func renderEvent(event *grpc_channelz_v1.ChannelTraceEvent) string {
	if event == nil {
		return ""
	}
	sb := strings.Builder{}
	sb.WriteString("<tr>")
	sb.WriteString(writeCell(renderTime(event.GetTimestamp().AsTime())))
	// TODO : child ref
	sb.WriteString(writeCell(event.GetSeverity().String()))
	sb.WriteString(writeCell(event.GetDescription()))
	sb.WriteString("</tr>")
	return sb.String()
}
