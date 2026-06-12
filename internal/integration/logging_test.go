package integration_test

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/laycoding/kuntunet/internal/client"
	"github.com/laycoding/kuntunet/internal/protocol"
	"github.com/laycoding/kuntunet/internal/server"
)

func TestClientAndServerLogSuccessfulTunnelRegistration(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var serverLogs bytes.Buffer
	var clientLogs bytes.Buffer

	srv, err := server.Start(ctx, server.Options{
		ControlAddr: "127.0.0.1:0",
		Token:       "secret",
		Logger:      log.New(&serverLogs, "", 0),
	})
	if err != nil {
		t.Fatalf("server.Start() error = %v", err)
	}
	defer srv.Close()

	agent := client.New(client.Options{
		ServerAddr: srv.ControlAddr(),
		Token:      "secret",
		ClientID:   "test-client",
		Logger:     log.New(&clientLogs, "", 0),
		Tunnels: []protocol.Tunnel{
			{Name: "web", RemoteAddr: "127.0.0.1:0", LocalAddr: "127.0.0.1:8080"},
		},
	})

	clientDone := make(chan error, 1)
	go func() {
		clientDone <- agent.Run(ctx)
	}()
	defer func() {
		cancel()
		select {
		case <-clientDone:
		case <-time.After(time.Second):
			t.Fatal("client did not stop after context cancellation")
		}
	}()

	waitForLog(t, &serverLogs, "registered tunnel web")
	waitForLog(t, &clientLogs, "tunnel web ready")
}

func waitForLog(t *testing.T, logs *bytes.Buffer, want string) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(logs.String(), want) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("log output %q did not contain %q", logs.String(), want)
}
