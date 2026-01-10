package api

import (
	"bytes"
	"html/template"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/alexnadreLamarre/grpc-channelz-debug-ui/pkg/pkg/graph"
	"github.com/alexnadreLamarre/grpc-channelz-debug-ui/pkg/util"
	"google.golang.org/grpc/channelz/grpc_channelz_v1"
)

func (srv *Server) serveChannelZServers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client, err := srv.client.GetChannelZClient()
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		resp, err := client.GetServers(r.Context(),
			&grpc_channelz_v1.GetServersRequest{
				StartServerId: 0,
				MaxResults:    100,
			})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var rows []serverRow
		for _, srv := range resp.GetServer() {
			d := srv.GetData()
			rows = append(rows, serverRow{
				ID:   srv.GetRef().GetServerId(),
				Name: srv.GetRef().GetName(),
				//nolint:gosec // G203: HTML is server-generated and trusted
				ListenSocket: template.HTML(writeList(
					util.Map(srv.GetListenSocket(), func(ref *grpc_channelz_v1.SocketRef) string {
						return renderSocketRef(ref)
					}),
				)),
				CreatedAt: renderTime(d.GetTrace().GetCreationTimestamp().AsTime()),
				//nolint:gosec // G203: HTML is server-generated and trusted
				Events:          template.HTML(renderEvents(d.GetTrace())),
				CallsStarted:    d.GetCallsStarted(),
				CallsSucceeded:  d.GetCallsSucceeded(),
				CallsFailed:     d.GetCallsFailed(),
				LastCallStarted: renderTime(d.GetLastCallStartedTimestamp().AsTime()),
			})
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := channelZServersTmpl.Execute(w, rows); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func (srv *Server) serveChannelZChannels() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client, err := srv.client.GetChannelZClient()
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		resp, err := client.GetTopChannels(r.Context(),
			&grpc_channelz_v1.GetTopChannelsRequest{
				StartChannelId: 0,
				MaxResults:     100,
			})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var rows []channelRow
		for _, ch := range resp.GetChannel() {
			d := ch.GetData()
			rows = append(rows, channelRow{
				ID:        ch.GetRef().GetChannelId(),
				Name:      ch.GetRef().GetName(),
				State:     d.GetState().GetState().String(),
				Target:    d.GetTarget(),
				CreatedAt: renderTime(d.GetTrace().GetCreationTimestamp().AsTime()),
				//nolint:gosec // G203: HTML is server-generated and trusted
				Events:          template.HTML(renderEvents(d.GetTrace())),
				CallsStarted:    d.GetCallsStarted(),
				CallsSucceeded:  d.GetCallsSucceeded(),
				CallsFailed:     d.GetCallsFailed(),
				LastCallStarted: renderTime(d.GetLastCallStartedTimestamp().AsTime()),
				//nolint:gosec // G203: HTML is server-generated and trusted
				SubChannels: template.HTML(writeList(
					util.Map(ch.GetSubchannelRef(), renderSubChannelRef),
				)),
				//nolint:gosec // G203: HTML is server-generated and trusted
				Channels: template.HTML(writeList(
					util.Map(ch.GetChannelRef(), renderChannelRef),
				)),
				//nolint:gosec // G203: HTML is server-generated and trusted
				Sockets: template.HTML(writeList(
					util.Map(ch.GetSocketRef(), renderSocketRef),
				)),
			})
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := channelZChannelsTmpl.Execute(w, rows); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func (srv *Server) channelZIndexHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, `<html>
<head>
<title>Channelz</title>
<style>
body { font-family: system-ui, -apple-system, sans-serif; margin: 40px; background: #f9fafb; }
h1 { color: #111827; margin-bottom: 24px; }
.card { background: #fff; border-radius: 8px; padding: 20px; margin-bottom: 16px; box-shadow: 0 1px 3px rgba(0,0,0,0.1); }
.card h2 { margin: 0 0 8px 0; font-size: 16px; }
.card p { margin: 0; color: #6b7280; font-size: 14px; }
.card a { color: #2563eb; text-decoration: none; }
.card a:hover { text-decoration: underline; }
.primary { border-left: 4px solid #2563eb; }
ul { list-style: none; padding: 0; margin: 16px 0 0 0; }
li { margin: 8px 0; }
</style>
</head>
<body>
<h1>Channelz Debug</h1>
<div class="card primary">
	<h2><a href="/channelz/dag">DAG Visualization</a></h2>
	<p>Interactive graph view of all gRPC channels, subchannels, sockets, and servers</p>
</div>
<div class="card">
	<h2>Table Views</h2>
	<ul>
		<li><a href="/channelz/channels/">Channels</a> - List of all top-level channels</li>
		<li><a href="/channelz/servers/">Servers</a> - List of all gRPC servers</li>
	</ul>
</div>
</body>
</html>
`)
	}
}

func (srv *Server) serveChannelZDAG() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client, err := srv.client.GetChannelZClient()
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		// Get layout type from query parameter (default: hybrid)
		layoutType := graph.LayoutType(r.URL.Query().Get("layout"))
		switch layoutType {
		case graph.LayoutHierarchical, graph.LayoutForceDirected, graph.LayoutHierarchicalForce:
			// valid
		default:
			layoutType = graph.LayoutHierarchicalForce // default to hybrid layout
		}

		graphData, stats, err := srv.collectChannelZData(r.Context(), client, layoutType)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Generate SVG
		var svgBuf bytes.Buffer
		svgData := struct {
			Width  int
			Height int
			Nodes  []graph.SvgNodeData
			Edges  []graph.SvgEdgeData
		}{
			Width:  graphData.Width,
			Height: graphData.Height,
			Nodes:  graphData.PrepareSVGNodes(),
			Edges:  graphData.CalculateEdgeCoordinates(),
		}

		if err := dagSVGTemplate.Execute(&svgBuf, svgData); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Render full page
		pageData := struct {
			SVG           template.HTML
			Stats         *graph.DagStats
			HasNodes      bool
			CurrentLayout graph.LayoutType
		}{
			//nolint:gosec // G203: HTML is server-generated and trusted
			SVG:           template.HTML(svgBuf.String()),
			Stats:         stats,
			HasNodes:      len(graphData.Nodes) > 0,
			CurrentLayout: layoutType,
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := dagDashboardTemplate.Execute(w, pageData); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func (srv *Server) serveChannelZServer() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client, err := srv.client.GetChannelZClient()
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		path := r.URL.Path
		if r.URL.RawPath != "" {
			path = r.URL.RawPath
		}
		id := strings.TrimPrefix(path, "/channelz/server/")
		idN, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp, err := client.GetServer(r.Context(),
			&grpc_channelz_v1.GetServerRequest{
				ServerId: idN,
			})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		s := resp.GetServer()
		d := s.GetData()
		rows := []serverRow{
			{
				ID:   s.GetRef().GetServerId(),
				Name: s.GetRef().GetName(),
				//nolint:gosec // G203: HTML is server-generated and trusted
				ListenSocket: template.HTML(writeListItems(
					util.Map(s.GetListenSocket(), func(ref *grpc_channelz_v1.SocketRef) string {
						return renderSocketRef(ref)
					}),
				)),
				CreatedAt: renderTime(d.GetTrace().GetCreationTimestamp().AsTime()),
				//nolint:gosec // G203: HTML is server-generated and trusted
				Events:          template.HTML(renderEvents(d.GetTrace())),
				CallsStarted:    d.GetCallsStarted(),
				CallsSucceeded:  d.GetCallsSucceeded(),
				CallsFailed:     d.GetCallsFailed(),
				LastCallStarted: renderTime(d.GetLastCallStartedTimestamp().AsTime()),
			},
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tmpl := channelZServersTmpl
		if r.URL.Query().Get("view") == "card" {
			tmpl = channelZServerCardTmpl
		}
		if err := tmpl.Execute(w, rows); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func (srv *Server) serveChannelZSubChannel() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client, err := srv.client.GetChannelZClient()
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		path := r.URL.Path
		if r.URL.RawPath != "" {
			path = r.URL.RawPath
		}
		id := strings.TrimPrefix(path, "/channelz/subchannel/")
		idN, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp, err := client.GetSubchannel(r.Context(),
			&grpc_channelz_v1.GetSubchannelRequest{
				SubchannelId: idN,
			})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var rows []channelRow
		ch := resp.Subchannel
		d := ch.GetData()
		rows = append(rows, channelRow{
			ID:        ch.GetRef().GetSubchannelId(),
			Name:      ch.GetRef().GetName(),
			Type:      "Subchannel",
			State:     d.GetState().GetState().String(),
			Target:    d.GetTarget(),
			CreatedAt: renderTime(d.GetTrace().GetCreationTimestamp().AsTime()),
			//nolint:gosec // G203: HTML is server-generated and trusted
			Events:          template.HTML(renderEvents(d.GetTrace())),
			CallsStarted:    d.GetCallsStarted(),
			CallsSucceeded:  d.GetCallsSucceeded(),
			CallsFailed:     d.GetCallsFailed(),
			LastCallStarted: renderTime(d.GetLastCallStartedTimestamp().AsTime()),
			//nolint:gosec // G203: HTML is server-generated and trusted
			SubChannels: template.HTML(writeListItems(
				util.Map(ch.GetSubchannelRef(), renderSubChannelRef),
			)),
			//nolint:gosec // G203: HTML is server-generated and trusted
			Channels: template.HTML(writeListItems(
				util.Map(ch.GetChannelRef(), renderChannelRef),
			)),
			//nolint:gosec // G203: HTML is server-generated and trusted
			Sockets: template.HTML(writeListItems(
				util.Map(ch.GetSocketRef(), renderSocketRef),
			)),
		})

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tmpl := channelZChannelsTmpl
		if r.URL.Query().Get("view") == "card" {
			tmpl = channelZChannelCardTmpl
		}
		if err := tmpl.Execute(w, rows); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func (srv *Server) serveChannelZSocket() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client, err := srv.client.GetChannelZClient()
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		path := r.URL.Path
		if r.URL.RawPath != "" {
			path = r.URL.RawPath
		}
		id := strings.TrimPrefix(path, "/channelz/socket/")
		idN, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp, err := client.GetSocket(r.Context(),
			&grpc_channelz_v1.GetSocketRequest{
				SocketId: idN,
			})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		sock := resp.GetSocket()
		data := sock.GetData()

		// Format flow control windows
		localFCW := "-"
		if fcw := data.GetLocalFlowControlWindow(); fcw != nil {
			localFCW = strconv.FormatInt(fcw.GetValue(), 10)
		}
		remoteFCW := "-"
		if fcw := data.GetRemoteFlowControlWindow(); fcw != nil {
			remoteFCW = strconv.FormatInt(fcw.GetValue(), 10)
		}

		rows := []socketRow{
			{
				ID:                      sock.Ref.GetSocketId(),
				Name:                    sock.GetRef().GetName(),
				LocalAddr:               renderAddress(sock.GetLocal()),
				RemoteAddr:              renderAddress(sock.GetRemote()),
				RemoteName:              sock.GetRemoteName(),
				Security:                sock.GetSecurity().String(),
				StreamsStarted:          data.GetStreamsStarted(),
				StreamsSucceeded:        data.GetStreamsSucceeded(),
				StreamsFailed:           data.GetStreamsFailed(),
				MessagesSent:            data.GetMessagesSent(),
				MessagesReceived:        data.GetMessagesReceived(),
				KeepAlivesSent:          data.GetKeepAlivesSent(),
				LastLocalStreamCreated:  renderTime(data.GetLastLocalStreamCreatedTimestamp().AsTime()),
				LastRemoteStreamCreated: renderTime(data.GetLastRemoteStreamCreatedTimestamp().AsTime()),
				LastMessageSent:         renderTime(data.GetLastMessageSentTimestamp().AsTime()),
				LastMessageReceived:     renderTime(data.GetLastMessageReceivedTimestamp().AsTime()),
				LocalFlowControlWindow:  localFCW,
				RemoteFlowControlWindow: remoteFCW,
			},
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tmpl := channelZSocketTmpl
		if r.URL.Query().Get("view") == "card" {
			tmpl = channelZSocketCardTmpl
		}
		if err := tmpl.Execute(w, rows); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func (srv *Server) serveChannelZChannel() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client, err := srv.client.GetChannelZClient()
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		path := r.URL.Path
		if r.URL.RawPath != "" {
			path = r.URL.RawPath
		}
		id := strings.TrimPrefix(path, "/channelz/channel/")
		idN, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp, err := client.GetChannel(r.Context(),
			&grpc_channelz_v1.GetChannelRequest{
				ChannelId: idN,
			})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var rows []channelRow
		ch := resp.Channel
		d := ch.GetData()
		rows = append(rows, channelRow{
			ID:        ch.GetRef().GetChannelId(),
			Name:      ch.GetRef().GetName(),
			Type:      "Channel",
			State:     d.GetState().GetState().String(),
			Target:    d.GetTarget(),
			CreatedAt: renderTime(d.GetTrace().GetCreationTimestamp().AsTime()),
			//nolint:gosec // G203: HTML is server-generated and trusted
			Events:          template.HTML(renderEvents(d.GetTrace())),
			CallsStarted:    d.GetCallsStarted(),
			CallsSucceeded:  d.GetCallsSucceeded(),
			CallsFailed:     d.GetCallsFailed(),
			LastCallStarted: renderTime(d.GetLastCallStartedTimestamp().AsTime()),
			//nolint:gosec // G203: HTML is server-generated and trusted
			SubChannels: template.HTML(writeListItems(
				util.Map(ch.GetSubchannelRef(), renderSubChannelRef),
			)),
			//nolint:gosec // G203: HTML is server-generated and trusted
			Channels: template.HTML(writeListItems(
				util.Map(ch.GetChannelRef(), renderChannelRef),
			)),
			//nolint:gosec // G203: HTML is server-generated and trusted
			Sockets: template.HTML(writeListItems(
				util.Map(ch.GetSocketRef(), renderSocketRef),
			)),
		})

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tmpl := channelZChannelsTmpl
		if r.URL.Query().Get("view") == "card" {
			tmpl = channelZChannelCardTmpl
		}
		if err := tmpl.Execute(w, rows); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
