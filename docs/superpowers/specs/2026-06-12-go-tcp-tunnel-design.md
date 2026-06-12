# Go TCP Tunnel MVP Design

## Goal

Build a Go-based intranet penetration MVP that exposes TCP services running behind NAT through a public relay server.

## Scope

The first version supports TCP forwarding only. A client inside the private network connects outward to the public server, registers one or more tunnels, and opens a data connection back to the server whenever an outside user connects to a remote tunnel port.

HTTP host routing, TLS termination, UDP, QUIC, Web UI, and peer-to-peer NAT traversal are intentionally out of scope for this first build.

## Architecture

The system has two binaries:

- `kuntunet-server`: runs on a public machine and listens for client control/data connections plus external tunnel connections.
- `kuntunet-client`: runs inside the private network and forwards requested streams to local services.

The server uses one control listener. Client control connections start with a `hello` protocol message containing a token and tunnel definitions. Per-user data streams use separate short-lived data connections, also authenticated by token and paired by request ID.

This avoids writing a full stream multiplexer in the MVP while keeping a clean upgrade path to yamux, smux, or QUIC streams later.

## Protocol

Messages are newline-delimited JSON. The initial supported message types are:

- `hello`: client registers its tunnels.
- `ready`: server confirms registered tunnel addresses.
- `open`: server asks client to open a data connection for an external user connection.
- `data`: client identifies a newly opened data connection.
- `ping` and `pong`: lightweight liveness messages.
- `error`: fatal protocol or authorization failure.

After a `data` message is accepted, both sides stop parsing JSON on that connection and pipe raw bytes.

## Error Handling

Invalid tokens are rejected before registering tunnels or pairing data connections. Invalid tunnel definitions fail the control connection. If a data connection is not paired within a timeout, the external connection is closed and the pending request is removed.

## Testing

Tests cover protocol encoding and validation, then an end-to-end tunnel scenario:

1. Start an in-process TCP echo service.
2. Start an in-process public tunnel server.
3. Start an in-process tunnel client that forwards the server tunnel to the echo service.
4. Dial the server's remote tunnel address and verify bytes round-trip through the client to the local echo service.
