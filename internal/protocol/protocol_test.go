package protocol

import (
	"bufio"
	"bytes"
	"testing"
)

func TestEncodeDecodeRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	want := Message{
		Type:      TypeHello,
		Token:     "secret",
		ClientID:  "laptop",
		RequestID: "req-1",
		Tunnels: []Tunnel{
			{Name: "ssh", RemoteAddr: "127.0.0.1:0", LocalAddr: "127.0.0.1:22"},
		},
	}

	if err := Encode(&buf, want); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	got, err := Decode(bufio.NewReader(&buf))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if got.Type != want.Type || got.Token != want.Token || got.ClientID != want.ClientID || got.RequestID != want.RequestID {
		t.Fatalf("Decode() = %#v, want %#v", got, want)
	}
	if len(got.Tunnels) != 1 {
		t.Fatalf("Decode() tunnels len = %d, want 1", len(got.Tunnels))
	}
	if got.Tunnels[0] != want.Tunnels[0] {
		t.Fatalf("Decode() tunnel = %#v, want %#v", got.Tunnels[0], want.Tunnels[0])
	}
}

func TestValidateTunnelRejectsMissingFields(t *testing.T) {
	tests := []struct {
		name   string
		tunnel Tunnel
	}{
		{name: "missing name", tunnel: Tunnel{RemoteAddr: "127.0.0.1:0", LocalAddr: "127.0.0.1:22"}},
		{name: "missing remote", tunnel: Tunnel{Name: "ssh", LocalAddr: "127.0.0.1:22"}},
		{name: "missing local", tunnel: Tunnel{Name: "ssh", RemoteAddr: "127.0.0.1:0"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateTunnel(tt.tunnel); err == nil {
				t.Fatal("ValidateTunnel() error = nil, want non-nil")
			}
		})
	}
}

func TestValidateTunnelAcceptsCompleteTunnel(t *testing.T) {
	tunnel := Tunnel{Name: "web", RemoteAddr: "127.0.0.1:0", LocalAddr: "127.0.0.1:8080"}

	if err := ValidateTunnel(tunnel); err != nil {
		t.Fatalf("ValidateTunnel() error = %v", err)
	}
}
