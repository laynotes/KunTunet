package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Metrics struct {
	OnlineAgents       int64
	RegisteredTunnels  int64
	ActiveConnections  int64
	TotalConnections   uint64
	BytesInbound       uint64
	BytesOutbound      uint64
	AuthFailures       uint64
	PairFailures       uint64
	Reconnects         uint64
	LocalDialFailures  uint64
	ControlConnections uint64
}

func (m *Metrics) IncOnlineAgents() {
	atomic.AddInt64(&m.OnlineAgents, 1)
}

func (m *Metrics) DecOnlineAgents() {
	atomic.AddInt64(&m.OnlineAgents, -1)
}

func (m *Metrics) AddTunnels(n int64) {
	atomic.AddInt64(&m.RegisteredTunnels, n)
}

func (m *Metrics) IncActiveConnections() {
	atomic.AddInt64(&m.ActiveConnections, 1)
	atomic.AddUint64(&m.TotalConnections, 1)
}

func (m *Metrics) DecActiveConnections() {
	atomic.AddInt64(&m.ActiveConnections, -1)
}

func (m *Metrics) AddBytes(inbound, outbound uint64) {
	atomic.AddUint64(&m.BytesInbound, inbound)
	atomic.AddUint64(&m.BytesOutbound, outbound)
}

func (m *Metrics) IncAuthFailures() {
	atomic.AddUint64(&m.AuthFailures, 1)
}

func (m *Metrics) IncPairFailures() {
	atomic.AddUint64(&m.PairFailures, 1)
}

func (m *Metrics) IncReconnects() {
	atomic.AddUint64(&m.Reconnects, 1)
}

func (m *Metrics) IncLocalDialFailures() {
	atomic.AddUint64(&m.LocalDialFailures, 1)
}

func (m *Metrics) IncControlConnections() {
	atomic.AddUint64(&m.ControlConnections, 1)
}

func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "kuntunet_online_agents %d\n", atomic.LoadInt64(&m.OnlineAgents))
		fmt.Fprintf(w, "kuntunet_registered_tunnels %d\n", atomic.LoadInt64(&m.RegisteredTunnels))
		fmt.Fprintf(w, "kuntunet_active_connections %d\n", atomic.LoadInt64(&m.ActiveConnections))
		fmt.Fprintf(w, "kuntunet_total_connections %d\n", atomic.LoadUint64(&m.TotalConnections))
		fmt.Fprintf(w, "kuntunet_bytes_inbound_total %d\n", atomic.LoadUint64(&m.BytesInbound))
		fmt.Fprintf(w, "kuntunet_bytes_outbound_total %d\n", atomic.LoadUint64(&m.BytesOutbound))
		fmt.Fprintf(w, "kuntunet_auth_failures_total %d\n", atomic.LoadUint64(&m.AuthFailures))
		fmt.Fprintf(w, "kuntunet_pair_failures_total %d\n", atomic.LoadUint64(&m.PairFailures))
		fmt.Fprintf(w, "kuntunet_reconnects_total %d\n", atomic.LoadUint64(&m.Reconnects))
		fmt.Fprintf(w, "kuntunet_local_dial_failures_total %d\n", atomic.LoadUint64(&m.LocalDialFailures))
		fmt.Fprintf(w, "kuntunet_control_connections_total %d\n", atomic.LoadUint64(&m.ControlConnections))
	})
}
