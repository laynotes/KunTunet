package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadClientReadsJSONConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.json")
	body := []byte(`{
  "server_addr": "127.0.0.1:7000",
  "token": "secret",
  "client_id": "devbox",
  "tunnels": [
    {
      "name": "web",
      "remote_addr": "127.0.0.1:9000",
      "local_addr": "127.0.0.1:8080"
    }
  ]
}`)

	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	cfg, err := LoadClient(path)
	if err != nil {
		t.Fatalf("LoadClient() error = %v", err)
	}

	if cfg.ServerAddr != "127.0.0.1:7000" {
		t.Fatalf("ServerAddr = %q, want %q", cfg.ServerAddr, "127.0.0.1:7000")
	}
	if cfg.Token != "secret" {
		t.Fatalf("Token = %q, want %q", cfg.Token, "secret")
	}
	if cfg.ClientID != "devbox" {
		t.Fatalf("ClientID = %q, want %q", cfg.ClientID, "devbox")
	}
	if len(cfg.Tunnels) != 1 {
		t.Fatalf("Tunnels len = %d, want 1", len(cfg.Tunnels))
	}
	if cfg.Tunnels[0].Name != "web" || cfg.Tunnels[0].RemoteAddr != "127.0.0.1:9000" || cfg.Tunnels[0].LocalAddr != "127.0.0.1:8080" {
		t.Fatalf("Tunnel = %#v", cfg.Tunnels[0])
	}
}

func TestLoadClientRejectsInvalidTunnel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.json")
	body := []byte(`{
  "server_addr": "127.0.0.1:7000",
  "token": "secret",
  "client_id": "devbox",
  "tunnels": [
    {
      "name": "web",
      "remote_addr": "127.0.0.1:9000"
    }
  ]
}`)

	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := LoadClient(path); err == nil {
		t.Fatal("LoadClient() error = nil, want non-nil")
	}
}
