package client

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/laycoding/kuntunet/internal/logging"
	"github.com/laycoding/kuntunet/internal/metrics"
	"github.com/laycoding/kuntunet/internal/mux"
	"github.com/laycoding/kuntunet/internal/protocol"
	"github.com/laycoding/kuntunet/internal/relay"
)

type Options struct {
	ServerAddr        string
	ServerAddrs       []string
	Token             string
	ClientID          string
	Tunnels           []protocol.Tunnel
	DialTimeout       time.Duration
	ReconnectMinDelay time.Duration
	ReconnectMaxDelay time.Duration
	HeartbeatInterval time.Duration
	TLSConfig         *tls.Config
	Logger            logging.Logger
	Metrics           *metrics.Metrics
}

type Client struct {
	opts Options
}

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func New(opts Options) *Client {
	if opts.DialTimeout <= 0 {
		opts.DialTimeout = 10 * time.Second
	}
	if opts.ReconnectMinDelay <= 0 {
		opts.ReconnectMinDelay = time.Second
	}
	if opts.ReconnectMaxDelay <= 0 {
		opts.ReconnectMaxDelay = 30 * time.Second
	}
	if opts.HeartbeatInterval <= 0 {
		opts.HeartbeatInterval = 30 * time.Second
	}
	if opts.Logger == nil {
		opts.Logger = logging.NopLogger{}
	}
	if opts.Metrics == nil {
		opts.Metrics = &metrics.Metrics{}
	}
	if len(opts.ServerAddrs) == 0 && opts.ServerAddr != "" {
		opts.ServerAddrs = []string{opts.ServerAddr}
	}
	return &Client{opts: opts}
}

func (c *Client) Run(ctx context.Context) error {
	if len(c.opts.ServerAddrs) == 0 {
		return fmt.Errorf("server address is required")
	}
	if len(c.opts.Tunnels) == 0 {
		return fmt.Errorf("at least one tunnel is required")
	}
	for _, tunnel := range c.opts.Tunnels {
		if err := protocol.ValidateTunnel(tunnel); err != nil {
			return err
		}
	}

	delay := c.opts.ReconnectMinDelay
	attempt := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		addr := c.opts.ServerAddrs[attempt%len(c.opts.ServerAddrs)]
		attempt++
		err := c.runOnce(ctx, addr)
		if ctx.Err() != nil {
			return ctx.Err()
		}

		c.opts.Metrics.IncReconnects()
		logging.Warnf(c.opts.Logger, "agent disconnected server=%s error=%v next_reconnect=%s", addr, err, delay)

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		delay *= 2
		if delay > c.opts.ReconnectMaxDelay {
			delay = c.opts.ReconnectMaxDelay
		}
	}
}

func (c *Client) runOnce(ctx context.Context, serverAddr string) error {
	logging.Infof(c.opts.Logger, "connecting server=%s", serverAddr)
	conn, err := c.dialServer(ctx, serverAddr)
	if err != nil {
		logging.Warnf(c.opts.Logger, "connect failed server=%s error=%v", serverAddr, err)
		return err
	}
	defer conn.Close()
	logging.Infof(c.opts.Logger, "connected server=%s tls=%t", serverAddr, c.opts.TLSConfig != nil)

	stopClose := make(chan struct{})
	defer close(stopClose)
	go func() {
		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-stopClose:
		}
	}()

	if err := protocol.Encode(conn, protocol.Message{
		Type:     protocol.TypeHello,
		Token:    c.opts.Token,
		ClientID: c.opts.ClientID,
		Tunnels:  c.opts.Tunnels,
	}); err != nil {
		return err
	}

	reader := bufio.NewReader(conn)
	ready, err := protocol.Decode(reader)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	if ready.Type == protocol.TypeError {
		return fmt.Errorf("server rejected client: %s", ready.Error)
	}
	if ready.Type != protocol.TypeReady {
		return fmt.Errorf("expected ready message, got %q", ready.Type)
	}
	for _, tunnel := range ready.Tunnels {
		logging.Infof(c.opts.Logger, "tunnel %s ready remote=%s local=%s", tunnel.Name, tunnel.RemoteAddr, tunnel.LocalAddr)
	}

	session, err := mux.New(&bufferedConn{Conn: conn, reader: reader}, mux.SideClient)
	if err != nil {
		return err
	}
	heartbeatDone := make(chan struct{})
	go c.heartbeatLoop(ctx, session, heartbeatDone)
	defer func() {
		_ = session.Close()
		<-heartbeatDone
	}()

	logging.Infof(c.opts.Logger, "agent running")
	for {
		stream, err := session.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		go c.handleStream(ctx, stream)
	}
}

func (c *Client) heartbeatLoop(ctx context.Context, session *mux.Mux, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(c.opts.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := c.ping(session); err != nil {
				logging.Warnf(c.opts.Logger, "heartbeat failed error=%v", err)
				_ = session.Close()
				return
			}
			logging.Debugf(c.opts.Logger, "heartbeat ok")
		}
	}
}

func (c *Client) ping(session *mux.Mux) error {
	stream, err := session.OpenStream()
	if err != nil {
		return err
	}
	defer stream.Close()

	_ = stream.SetDeadline(time.Now().Add(c.opts.DialTimeout))
	if err := protocol.Encode(stream, protocol.Message{Type: protocol.TypePing}); err != nil {
		return err
	}
	msg, err := protocol.Decode(bufio.NewReader(stream))
	if err != nil {
		return err
	}
	if msg.Type != protocol.TypePong {
		return fmt.Errorf("expected pong, got %q", msg.Type)
	}
	return nil
}

func (c *Client) handleStream(ctx context.Context, stream net.Conn) {
	defer stream.Close()

	reader := bufio.NewReader(stream)
	msg, err := protocol.Decode(reader)
	if err != nil {
		if !errorsIsEOF(err) {
			logging.Warnf(c.opts.Logger, "decode stream failed error=%v", err)
		}
		return
	}
	if msg.Type != protocol.TypeOpen {
		_ = protocol.Encode(stream, protocol.Message{Type: protocol.TypeError, Error: "expected open"})
		return
	}

	tunnel, ok := c.findTunnel(msg.TunnelName)
	if !ok || msg.RequestID == "" {
		logging.Warnf(c.opts.Logger, "invalid open request request_id=%s tunnel=%s", msg.RequestID, msg.TunnelName)
		return
	}

	localConn, err := c.dial(ctx, tunnel.LocalAddr)
	if err != nil {
		c.opts.Metrics.IncLocalDialFailures()
		logging.Warnf(c.opts.Logger, "local dial failed request_id=%s tunnel=%s local=%s error=%v", msg.RequestID, tunnel.Name, tunnel.LocalAddr, err)
		return
	}

	logging.Infof(c.opts.Logger, "forwarding start request_id=%s tunnel=%s remote=%s local=%s", msg.RequestID, tunnel.Name, tunnel.RemoteAddr, tunnel.LocalAddr)
	stats := relay.CopyBidirectionalStats(&bufferedConn{Conn: stream, reader: reader}, localConn)
	c.opts.Metrics.AddBytes(stats.BToA, stats.AToB)
	logging.Infof(c.opts.Logger, "forwarding closed request_id=%s tunnel=%s inbound_bytes=%d outbound_bytes=%d", msg.RequestID, tunnel.Name, stats.BToA, stats.AToB)
}

func (c *Client) findTunnel(name string) (protocol.Tunnel, bool) {
	for _, tunnel := range c.opts.Tunnels {
		if tunnel.Name == name {
			return tunnel, true
		}
	}
	return protocol.Tunnel{}, false
}

func (c *Client) dial(ctx context.Context, addr string) (net.Conn, error) {
	dialer := net.Dialer{Timeout: c.opts.DialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	return conn, nil
}

func (c *Client) dialServer(ctx context.Context, addr string) (net.Conn, error) {
	dialer := net.Dialer{Timeout: c.opts.DialTimeout}
	if c.opts.TLSConfig != nil {
		tlsDialer := tls.Dialer{NetDialer: &dialer, Config: c.opts.TLSConfig}
		conn, err := tlsDialer.DialContext(ctx, "tcp", addr)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, err
		}
		return conn, nil
	}
	return c.dial(ctx, addr)
}

func (c *bufferedConn) Read(p []byte) (int, error) {
	if c.reader.Buffered() > 0 {
		return c.reader.Read(p)
	}
	return c.Conn.Read(p)
}

func errorsIsEOF(err error) bool {
	return err == io.EOF
}
