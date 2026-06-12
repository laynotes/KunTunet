# Go TCP Tunnel MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a runnable Go MVP for TCP intranet penetration using a public relay server and private-network client.

**Architecture:** The server accepts client control connections, registers TCP tunnel listeners, and pairs external tunnel connections with client-created data connections by request ID. The client keeps a control connection open and opens one authenticated data connection per external user connection.

**Tech Stack:** Go 1.18, standard library networking, newline-delimited JSON protocol, `go test`.

---

## File Structure

- `go.mod`: module definition.
- `internal/protocol`: shared newline-delimited JSON message types and validation.
- `internal/server`: public relay server, tunnel listener registry, pending connection pairing.
- `internal/client`: private-network agent that handles open requests and forwards to local services.
- `cmd/kuntunet-server`: server CLI.
- `cmd/kuntunet-client`: client CLI.
- `configs/client.example.json`: sample client config.
- `README.md`: usage and architecture notes.

## Tasks

- [ ] Add `go.mod` and protocol tests for message round-trip and tunnel validation.
- [ ] Implement `internal/protocol` until protocol tests pass.
- [ ] Add an end-to-end tunnel test that starts echo service, server, and client in-process.
- [ ] Implement `internal/server` and `internal/client` until the tunnel test passes.
- [ ] Add CLI binaries and JSON config loading.
- [ ] Add README and example config.
- [ ] Run `gofmt ./...` and `go test ./...`.
