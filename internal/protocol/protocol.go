package protocol

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const (
	TypeHello = "hello"
	TypeReady = "ready"
	TypeOpen  = "open"
	TypeData  = "data"
	TypePing  = "ping"
	TypePong  = "pong"
	TypeError = "error"
)

type Tunnel struct {
	Name       string `json:"name"`
	RemoteAddr string `json:"remote_addr"`
	LocalAddr  string `json:"local_addr"`
}

type Message struct {
	Type       string   `json:"type"`
	Token      string   `json:"token,omitempty"`
	ClientID   string   `json:"client_id,omitempty"`
	RequestID  string   `json:"request_id,omitempty"`
	TunnelName string   `json:"tunnel_name,omitempty"`
	Tunnels    []Tunnel `json:"tunnels,omitempty"`
	Error      string   `json:"error,omitempty"`
}

func Encode(w io.Writer, msg Message) error {
	if err := json.NewEncoder(w).Encode(msg); err != nil {
		return fmt.Errorf("encode protocol message: %w", err)
	}
	return nil
}

func Decode(r *bufio.Reader) (Message, error) {
	line, err := r.ReadBytes('\n')
	if err != nil {
		return Message{}, err
	}

	var msg Message
	if err := json.Unmarshal(line, &msg); err != nil {
		return Message{}, fmt.Errorf("decode protocol message: %w", err)
	}
	if strings.TrimSpace(msg.Type) == "" {
		return Message{}, fmt.Errorf("protocol message missing type")
	}
	return msg, nil
}

func ValidateTunnel(t Tunnel) error {
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("tunnel name is required")
	}
	if strings.TrimSpace(t.RemoteAddr) == "" {
		return fmt.Errorf("tunnel %q remote_addr is required", t.Name)
	}
	if strings.TrimSpace(t.LocalAddr) == "" {
		return fmt.Errorf("tunnel %q local_addr is required", t.Name)
	}
	return nil
}
