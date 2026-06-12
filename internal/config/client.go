package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/laycoding/kuntunet/internal/protocol"
)

type ClientConfig struct {
	ServerAddr            string            `json:"server_addr"`
	ServerAddrs           []string          `json:"server_addrs"`
	Token                 string            `json:"token"`
	ClientID              string            `json:"client_id"`
	Tunnels               []protocol.Tunnel `json:"tunnels"`
	TLS                   bool              `json:"tls"`
	TLSCA                 string            `json:"tls_ca"`
	TLSServerName         string            `json:"tls_server_name"`
	TLSInsecureSkipVerify bool              `json:"tls_insecure_skip_verify"`
	ReconnectMin          string            `json:"reconnect_min"`
	ReconnectMax          string            `json:"reconnect_max"`
	Heartbeat             string            `json:"heartbeat"`
}

func LoadClient(path string) (ClientConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		return ClientConfig{}, fmt.Errorf("open client config %q: %w", path, err)
	}
	defer file.Close()

	var cfg ClientConfig
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return ClientConfig{}, fmt.Errorf("decode client config %q: %w", path, err)
	}
	if err := validateClient(cfg); err != nil {
		return ClientConfig{}, err
	}
	return cfg, nil
}

func validateClient(cfg ClientConfig) error {
	if strings.TrimSpace(cfg.ServerAddr) == "" && len(cfg.ServerAddrs) == 0 {
		return fmt.Errorf("server_addr is required")
	}
	if len(cfg.Tunnels) == 0 {
		return fmt.Errorf("at least one tunnel is required")
	}
	for _, tunnel := range cfg.Tunnels {
		if err := protocol.ValidateTunnel(tunnel); err != nil {
			return err
		}
	}
	return nil
}
