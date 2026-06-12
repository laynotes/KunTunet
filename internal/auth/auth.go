package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Identity struct {
	AgentID   string
	ProjectID string
}

type Authenticator interface {
	Authenticate(token string, now time.Time) (Identity, error)
}

type StaticAuthenticator struct {
	Token string
}

func (a StaticAuthenticator) Authenticate(token string, now time.Time) (Identity, error) {
	if a.Token == "" {
		return Identity{}, fmt.Errorf("server token is not configured")
	}
	if token != a.Token {
		return Identity{}, fmt.Errorf("invalid token")
	}
	return Identity{}, nil
}

type FileAuthenticator struct {
	Path string
}

type TokenFile struct {
	Tokens []TokenRecord `json:"tokens"`
}

type TokenRecord struct {
	Token     string `json:"token"`
	AgentID   string `json:"agent_id"`
	ProjectID string `json:"project_id"`
	ExpiresAt string `json:"expires_at"`
	Revoked   bool   `json:"revoked"`
}

func (a FileAuthenticator) Authenticate(token string, now time.Time) (Identity, error) {
	file, err := os.Open(a.Path)
	if err != nil {
		return Identity{}, fmt.Errorf("open token file: %w", err)
	}
	defer file.Close()

	var tf TokenFile
	if err := json.NewDecoder(file).Decode(&tf); err != nil {
		return Identity{}, fmt.Errorf("decode token file: %w", err)
	}

	for _, record := range tf.Tokens {
		if record.Token != token {
			continue
		}
		if record.Revoked {
			return Identity{}, fmt.Errorf("token revoked")
		}
		if record.ExpiresAt != "" {
			expiresAt, err := time.Parse(time.RFC3339, record.ExpiresAt)
			if err != nil {
				return Identity{}, fmt.Errorf("invalid token expiry for agent %q: %w", record.AgentID, err)
			}
			if !now.Before(expiresAt) {
				return Identity{}, fmt.Errorf("token expired")
			}
		}
		return Identity{AgentID: record.AgentID, ProjectID: record.ProjectID}, nil
	}

	return Identity{}, fmt.Errorf("invalid token")
}
