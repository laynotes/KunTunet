package integration_test

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/laycoding/kuntunet/internal/client"
	"github.com/laycoding/kuntunet/internal/protocol"
	"github.com/laycoding/kuntunet/internal/server"
)

func TestTCPTunnelForwardsBytesToLocalService(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	echoAddr, closeEcho := startEchoServer(t)
	defer closeEcho()

	srv, err := server.Start(ctx, server.Options{
		ControlAddr: "127.0.0.1:0",
		Token:       "secret",
		PairTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("server.Start() error = %v", err)
	}
	defer srv.Close()

	agent := client.New(client.Options{
		ServerAddr:  srv.ControlAddr(),
		Token:       "secret",
		ClientID:    "test-client",
		DialTimeout: time.Second,
		Tunnels: []protocol.Tunnel{
			{Name: "echo", RemoteAddr: "127.0.0.1:0", LocalAddr: echoAddr},
		},
	})

	clientDone := make(chan error, 1)
	go func() {
		clientDone <- agent.Run(ctx)
	}()

	remoteAddr := waitForTunnelAddr(t, srv, "echo")

	conn, err := net.DialTimeout("tcp", remoteAddr, time.Second)
	if err != nil {
		t.Fatalf("DialTimeout(%q) error = %v", remoteAddr, err)
	}
	defer conn.Close()

	if _, err := conn.Write([]byte("hello through tunnel")); err != nil {
		t.Fatalf("conn.Write() error = %v", err)
	}

	got := make([]byte, len("hello through tunnel"))
	if _, err := io.ReadFull(conn, got); err != nil {
		t.Fatalf("ReadFull() error = %v", err)
	}
	if string(got) != "hello through tunnel" {
		t.Fatalf("tunneled echo = %q, want %q", string(got), "hello through tunnel")
	}

	cancel()
	select {
	case err := <-clientDone:
		if err != nil && err != context.Canceled {
			t.Fatalf("client Run() error after cancel = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("client did not stop after context cancellation")
	}
}

func startEchoServer(t *testing.T) (string, func()) {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, _ = io.Copy(c, c)
			}(conn)
		}
	}()

	return ln.Addr().String(), func() {
		_ = ln.Close()
		<-done
	}
}

func waitForTunnelAddr(t *testing.T, srv *server.Server, name string) string {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if addr, ok := srv.TunnelAddr(name); ok {
			return addr
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("tunnel %q was not registered", name)
	return ""
}
