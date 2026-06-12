package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/laycoding/kuntunet/internal/client"
	"github.com/laycoding/kuntunet/internal/config"
	"github.com/laycoding/kuntunet/internal/logging"
	"github.com/laycoding/kuntunet/internal/metrics"
	"github.com/laycoding/kuntunet/internal/protocol"
	"github.com/laycoding/kuntunet/internal/tlsconfig"
	"github.com/laycoding/kuntunet/internal/version"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		if err := version.Print(os.Stdout, "kuntunet-client"); err != nil {
			log.Fatal(err)
		}
		return
	}

	configPath := flag.String("config", "", "path to client JSON config")
	serverAddr := flag.String("server", "", "server control address")
	token := flag.String("token", os.Getenv("KUNTUNET_TOKEN"), "agent authentication token")
	clientID := flag.String("client-id", defaultClientID(), "client identifier")
	name := flag.String("name", "", "tunnel name")
	remoteAddr := flag.String("remote", "", "remote listener address on the server")
	localAddr := flag.String("local", "", "local service address")
	tlsEnabled := flag.Bool("tls", false, "enable TLS for the server connection")
	tlsCA := flag.String("tls-ca", "", "TLS CA certificate file")
	tlsServerName := flag.String("tls-server-name", "", "TLS server name override")
	tlsInsecure := flag.Bool("tls-insecure-skip-verify", false, "skip TLS server certificate verification")
	reconnectMin := flag.Duration("reconnect-min", time.Second, "minimum reconnect delay")
	reconnectMax := flag.Duration("reconnect-max", 30*time.Second, "maximum reconnect delay")
	heartbeat := flag.Duration("heartbeat", 30*time.Second, "heartbeat interval")
	metricsAddr := flag.String("metrics", "", "metrics listener address, for example 127.0.0.1:9101")
	logLevel := flag.String("log-level", "info", "log level: debug, info, warn, error")
	flag.Parse()

	level, err := logging.ParseLevel(*logLevel)
	if err != nil {
		log.Fatal(err)
	}
	logger := logging.NewStandard(level)

	opts, err := loadOptions(*configPath, *serverAddr, *token, *clientID, *name, *remoteAddr, *localAddr, *tlsEnabled, *tlsCA, *tlsServerName, *tlsInsecure, *reconnectMin, *reconnectMax, *heartbeat, logger)
	if err != nil {
		log.Fatal(err)
	}

	m := &metrics.Metrics{}
	opts.Metrics = m
	if *metricsAddr != "" {
		go func() {
			logging.Infof(logger, "metrics listener ready addr=%s", *metricsAddr)
			if err := http.ListenAndServe(*metricsAddr, m.Handler()); err != nil {
				logging.Errorf(logger, "metrics listener failed error=%v", err)
			}
		}()
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	agent := client.New(opts)
	if err := agent.Run(ctx); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
}

func loadOptions(configPath, serverAddr, token, clientID, name, remoteAddr, localAddr string, tlsEnabled bool, tlsCA, tlsServerName string, tlsInsecure bool, reconnectMin, reconnectMax, heartbeat time.Duration, logger logging.Logger) (client.Options, error) {
	if configPath != "" {
		cfg, err := config.LoadClient(configPath)
		if err != nil {
			return client.Options{}, err
		}
		reconnectMin, err = parseDurationDefault(cfg.ReconnectMin, reconnectMin)
		if err != nil {
			return client.Options{}, err
		}
		reconnectMax, err = parseDurationDefault(cfg.ReconnectMax, reconnectMax)
		if err != nil {
			return client.Options{}, err
		}
		heartbeat, err = parseDurationDefault(cfg.Heartbeat, heartbeat)
		if err != nil {
			return client.Options{}, err
		}
		tlsCfg, err := buildTLS(cfg.TLS, cfg.TLSCA, cfg.TLSServerName, cfg.TLSInsecureSkipVerify)
		if err != nil {
			return client.Options{}, err
		}
		return client.Options{
			ServerAddr:        cfg.ServerAddr,
			ServerAddrs:       cfg.ServerAddrs,
			Token:             cfg.Token,
			ClientID:          cfg.ClientID,
			Tunnels:           cfg.Tunnels,
			TLSConfig:         tlsCfg,
			ReconnectMinDelay: reconnectMin,
			ReconnectMaxDelay: reconnectMax,
			HeartbeatInterval: heartbeat,
			Logger:            logger,
		}, nil
	}

	tunnel := protocol.Tunnel{Name: name, RemoteAddr: remoteAddr, LocalAddr: localAddr}
	if err := protocol.ValidateTunnel(tunnel); err != nil {
		return client.Options{}, err
	}
	tlsCfg, err := buildTLS(tlsEnabled, tlsCA, tlsServerName, tlsInsecure)
	if err != nil {
		return client.Options{}, err
	}

	return client.Options{
		ServerAddr:        serverAddr,
		Token:             token,
		ClientID:          clientID,
		Tunnels:           []protocol.Tunnel{tunnel},
		TLSConfig:         tlsCfg,
		ReconnectMinDelay: reconnectMin,
		ReconnectMaxDelay: reconnectMax,
		HeartbeatInterval: heartbeat,
		Logger:            logger,
	}, nil
}

func buildTLS(enabled bool, caFile, serverName string, insecure bool) (*tls.Config, error) {
	if !enabled && caFile == "" && serverName == "" && !insecure {
		return nil, nil
	}
	return tlsconfig.Client(caFile, serverName, insecure)
}

func parseDurationDefault(value string, fallback time.Duration) (time.Duration, error) {
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q: %w", value, err)
	}
	return parsed, nil
}

func defaultClientID() string {
	hostname, err := os.Hostname()
	if err != nil || hostname == "" {
		return "kuntunet-client"
	}
	return hostname
}
