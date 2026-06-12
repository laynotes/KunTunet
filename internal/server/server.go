package server

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/laycoding/kuntunet/internal/auth"
	"github.com/laycoding/kuntunet/internal/logging"
	"github.com/laycoding/kuntunet/internal/metrics"
	"github.com/laycoding/kuntunet/internal/mux"
	"github.com/laycoding/kuntunet/internal/protocol"
	"github.com/laycoding/kuntunet/internal/relay"
)

type Options struct {
	ControlAddr   string
	Token         string
	Authenticator auth.Authenticator
	TLSConfig     *tls.Config
	PairTimeout   time.Duration
	Logger        logging.Logger
	Metrics       *metrics.Metrics
}

type Server struct {
	opts      Options
	controlLn net.Listener

	mu        sync.RWMutex
	tunnels   map[string]*tunnelListener
	closed    chan struct{}
	closeOnce sync.Once
	reqSeq    uint64
}

type session struct {
	server    *Server
	conn      net.Conn
	mux       *mux.Mux
	clientID  string
	projectID string
	listeners []*tunnelListener
}

type tunnelListener struct {
	tunnel  protocol.Tunnel
	ln      net.Listener
	session *session
}

func Start(ctx context.Context, opts Options) (*Server, error) {
	if opts.ControlAddr == "" {
		opts.ControlAddr = ":7000"
	}
	if opts.PairTimeout <= 0 {
		opts.PairTimeout = 10 * time.Second
	}
	if opts.Logger == nil {
		opts.Logger = logging.NopLogger{}
	}
	if opts.Metrics == nil {
		opts.Metrics = &metrics.Metrics{}
	}
	if opts.Authenticator == nil {
		opts.Authenticator = auth.StaticAuthenticator{Token: opts.Token}
	}

	var ln net.Listener
	var err error
	if opts.TLSConfig != nil {
		ln, err = tls.Listen("tcp", opts.ControlAddr, opts.TLSConfig)
	} else {
		ln, err = net.Listen("tcp", opts.ControlAddr)
		logging.Warnf(opts.Logger, "TLS is disabled; use -tls-cert and -tls-key for production")
	}
	if err != nil {
		return nil, fmt.Errorf("listen control %q: %w", opts.ControlAddr, err)
	}

	s := &Server{
		opts:      opts,
		controlLn: ln,
		tunnels:   make(map[string]*tunnelListener),
		closed:    make(chan struct{}),
	}

	go func() {
		<-ctx.Done()
		_ = s.Close()
	}()
	go s.acceptControl(ctx)
	logging.Infof(s.opts.Logger, "control listener ready addr=%s", s.ControlAddr())

	return s, nil
}

func (s *Server) ControlAddr() string {
	return s.controlLn.Addr().String()
}

func (s *Server) TunnelAddr(name string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tl, ok := s.tunnels[name]
	if !ok {
		return "", false
	}
	return tl.tunnel.RemoteAddr, true
}

func (s *Server) Close() error {
	var closeErr error
	s.closeOnce.Do(func() {
		close(s.closed)
		closeErr = s.controlLn.Close()

		var listeners []net.Listener
		s.mu.Lock()
		for _, tl := range s.tunnels {
			listeners = append(listeners, tl.ln)
		}
		s.tunnels = make(map[string]*tunnelListener)
		s.mu.Unlock()

		for _, ln := range listeners {
			_ = ln.Close()
		}
	})
	return closeErr
}

func (s *Server) acceptControl(ctx context.Context) {
	for {
		conn, err := s.controlLn.Accept()
		if err != nil {
			if s.isClosed() || ctx.Err() != nil {
				return
			}
			logging.Warnf(s.opts.Logger, "accept control failed error=%v", err)
			continue
		}
		s.opts.Metrics.IncControlConnections()
		go s.handleControl(ctx, conn)
	}
}

func (s *Server) handleControl(ctx context.Context, conn net.Conn) {
	reader := bufio.NewReader(conn)
	hello, err := protocol.Decode(reader)
	if err != nil {
		logging.Warnf(s.opts.Logger, "decode hello failed remote=%s error=%v", conn.RemoteAddr(), err)
		_ = conn.Close()
		return
	}
	if hello.Type != protocol.TypeHello {
		_ = protocol.Encode(conn, protocol.Message{Type: protocol.TypeError, Error: "first message must be hello"})
		_ = conn.Close()
		return
	}

	identity, err := s.opts.Authenticator.Authenticate(hello.Token, time.Now())
	if err != nil {
		s.opts.Metrics.IncAuthFailures()
		logging.Warnf(s.opts.Logger, "rejected control remote=%s client=%s error=%v", conn.RemoteAddr(), hello.ClientID, err)
		_ = protocol.Encode(conn, protocol.Message{Type: protocol.TypeError, Error: "authentication failed"})
		_ = conn.Close()
		return
	}
	if len(hello.Tunnels) == 0 {
		_ = protocol.Encode(conn, protocol.Message{Type: protocol.TypeError, Error: "at least one tunnel is required"})
		_ = conn.Close()
		return
	}

	clientID := hello.ClientID
	if clientID == "" {
		clientID = identity.AgentID
	}
	if clientID == "" {
		clientID = conn.RemoteAddr().String()
	}

	sess := &session{
		server:    s,
		conn:      conn,
		clientID:  clientID,
		projectID: identity.ProjectID,
	}

	tunnels, err := s.registerTunnels(sess, hello.Tunnels)
	if err != nil {
		_ = protocol.Encode(conn, protocol.Message{Type: protocol.TypeError, Error: err.Error()})
		_ = conn.Close()
		return
	}
	defer s.unregisterSession(sess)

	if err := protocol.Encode(conn, protocol.Message{Type: protocol.TypeReady, Tunnels: tunnels}); err != nil {
		_ = conn.Close()
		return
	}

	sess.mux, err = mux.New(conn, mux.SideServer)
	if err != nil {
		_ = conn.Close()
		return
	}
	s.opts.Metrics.IncOnlineAgents()
	defer s.opts.Metrics.DecOnlineAgents()

	logging.Infof(s.opts.Logger, "client connected client_id=%s project_id=%s remote=%s tunnels=%d", sess.clientID, sess.projectID, conn.RemoteAddr(), len(tunnels))

	for {
		stream, err := sess.mux.Accept()
		if err != nil {
			if ctx.Err() == nil && !s.isClosed() {
				logging.Warnf(s.opts.Logger, "mux accept ended client_id=%s error=%v", sess.clientID, err)
			}
			return
		}
		go s.handleMuxStream(sess, stream)
	}
}

func (s *Server) handleMuxStream(sess *session, stream net.Conn) {
	defer stream.Close()

	reader := bufio.NewReader(stream)
	msg, err := protocol.Decode(reader)
	if err != nil {
		if !errors.Is(err, io.EOF) {
			logging.Warnf(s.opts.Logger, "decode mux stream failed client_id=%s error=%v", sess.clientID, err)
		}
		return
	}

	switch msg.Type {
	case protocol.TypePing:
		_ = protocol.Encode(stream, protocol.Message{Type: protocol.TypePong})
	default:
		_ = protocol.Encode(stream, protocol.Message{Type: protocol.TypeError, Error: "unsupported stream message"})
	}
}

func (s *Server) registerTunnels(sess *session, tunnels []protocol.Tunnel) ([]protocol.Tunnel, error) {
	registered := make([]protocol.Tunnel, 0, len(tunnels))

	for _, tunnel := range tunnels {
		if err := protocol.ValidateTunnel(tunnel); err != nil {
			s.unregisterSession(sess)
			return nil, err
		}

		ln, err := net.Listen("tcp", tunnel.RemoteAddr)
		if err != nil {
			s.unregisterSession(sess)
			return nil, fmt.Errorf("listen tunnel %q on %q: %w", tunnel.Name, tunnel.RemoteAddr, err)
		}

		actual := tunnel
		actual.RemoteAddr = ln.Addr().String()
		tl := &tunnelListener{tunnel: actual, ln: ln, session: sess}

		s.mu.Lock()
		if _, exists := s.tunnels[tunnel.Name]; exists {
			s.mu.Unlock()
			_ = ln.Close()
			s.unregisterSession(sess)
			return nil, fmt.Errorf("tunnel %q already registered", tunnel.Name)
		}
		s.tunnels[tunnel.Name] = tl
		s.mu.Unlock()

		sess.listeners = append(sess.listeners, tl)
		registered = append(registered, actual)
		s.opts.Metrics.AddTunnels(1)
		logging.Infof(s.opts.Logger, "registered tunnel %s client_id=%s remote=%s local=%s", actual.Name, sess.clientID, actual.RemoteAddr, actual.LocalAddr)
		go s.acceptTunnel(tl)
	}

	return registered, nil
}

func (s *Server) unregisterSession(sess *session) {
	var listeners []net.Listener

	s.mu.Lock()
	for _, tl := range sess.listeners {
		if current, ok := s.tunnels[tl.tunnel.Name]; ok && current == tl {
			delete(s.tunnels, tl.tunnel.Name)
			s.opts.Metrics.AddTunnels(-1)
		}
		listeners = append(listeners, tl.ln)
	}
	s.mu.Unlock()

	for _, ln := range listeners {
		_ = ln.Close()
	}
	if sess.mux != nil {
		_ = sess.mux.Close()
	} else {
		_ = sess.conn.Close()
	}
	if sess.clientID != "" {
		logging.Infof(s.opts.Logger, "client disconnected client_id=%s", sess.clientID)
	}
}

func (s *Server) acceptTunnel(tl *tunnelListener) {
	for {
		conn, err := tl.ln.Accept()
		if err != nil {
			return
		}
		go s.handleExternal(tl, conn)
	}
}

func (s *Server) handleExternal(tl *tunnelListener, external net.Conn) {
	requestID := s.nextRequestID()
	s.opts.Metrics.IncActiveConnections()
	defer s.opts.Metrics.DecActiveConnections()

	logging.Infof(s.opts.Logger, "request open request_id=%s client_id=%s tunnel=%s external=%s", requestID, tl.session.clientID, tl.tunnel.Name, external.RemoteAddr())

	if tl.session.mux == nil {
		s.opts.Metrics.IncPairFailures()
		_ = external.Close()
		return
	}

	stream, err := tl.session.mux.OpenStream()
	if err != nil {
		s.opts.Metrics.IncPairFailures()
		logging.Warnf(s.opts.Logger, "request stream open failed request_id=%s error=%v", requestID, err)
		_ = external.Close()
		return
	}

	if err := protocol.Encode(stream, protocol.Message{
		Type:       protocol.TypeOpen,
		RequestID:  requestID,
		TunnelName: tl.tunnel.Name,
	}); err != nil {
		s.opts.Metrics.IncPairFailures()
		logging.Warnf(s.opts.Logger, "request stream handshake failed request_id=%s error=%v", requestID, err)
		_ = stream.Close()
		_ = external.Close()
		return
	}

	stats := relay.CopyBidirectionalStats(stream, external)
	s.opts.Metrics.AddBytes(stats.BToA, stats.AToB)
	logging.Infof(s.opts.Logger, "request closed request_id=%s tunnel=%s inbound_bytes=%d outbound_bytes=%d", requestID, tl.tunnel.Name, stats.BToA, stats.AToB)
}

func (s *Server) nextRequestID() string {
	next := atomic.AddUint64(&s.reqSeq, 1)
	return fmt.Sprintf("%d", next)
}

func (s *Server) isClosed() bool {
	select {
	case <-s.closed:
		return true
	default:
		return false
	}
}
