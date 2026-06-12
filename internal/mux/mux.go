package mux

import (
	"errors"
	"io"
	"net"
	"time"

	"github.com/hashicorp/yamux"
)

type Side int

const (
	SideClient Side = iota
	SideServer
)

var ErrClosed = errors.New("mux closed")

type Mux struct {
	session *yamux.Session
}

func New(conn net.Conn, side Side) (*Mux, error) {
	cfg := yamux.DefaultConfig()
	cfg.AcceptBacklog = 256
	cfg.EnableKeepAlive = true
	cfg.KeepAliveInterval = 30 * time.Second
	cfg.ConnectionWriteTimeout = 10 * time.Second
	cfg.MaxStreamWindowSize = 4 * 1024 * 1024
	cfg.StreamOpenTimeout = 10 * time.Second
	cfg.StreamCloseTimeout = 5 * time.Second
	cfg.LogOutput = io.Discard

	var (
		session *yamux.Session
		err     error
	)
	switch side {
	case SideClient:
		session, err = yamux.Client(conn, cfg)
	case SideServer:
		session, err = yamux.Server(conn, cfg)
	default:
		err = errors.New("unknown mux side")
	}
	if err != nil {
		return nil, err
	}
	return &Mux{session: session}, nil
}

func (m *Mux) OpenStream() (net.Conn, error) {
	conn, err := m.session.Open()
	if err != nil {
		if m.session.IsClosed() {
			return nil, ErrClosed
		}
		return nil, err
	}
	return conn, nil
}

func (m *Mux) Accept() (net.Conn, error) {
	conn, err := m.session.Accept()
	if err != nil {
		if m.session.IsClosed() {
			return nil, ErrClosed
		}
		return nil, err
	}
	return conn, nil
}

func (m *Mux) Close() error {
	return m.session.Close()
}

func (m *Mux) NumStreams() int {
	return m.session.NumStreams()
}
