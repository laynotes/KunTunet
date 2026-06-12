package main

import (
	"context"
	"crypto/tls"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/laycoding/kuntunet/internal/auth"
	"github.com/laycoding/kuntunet/internal/logging"
	"github.com/laycoding/kuntunet/internal/metrics"
	"github.com/laycoding/kuntunet/internal/server"
	"github.com/laycoding/kuntunet/internal/tlsconfig"
	"github.com/laycoding/kuntunet/internal/version"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		if err := version.Print(os.Stdout, "kuntunet-server"); err != nil {
			log.Fatal(err)
		}
		return
	}

	controlAddr := flag.String("control", ":7000", "control listener address")
	token := flag.String("token", os.Getenv("KUNTUNET_TOKEN"), "shared authentication token")
	tokenFile := flag.String("token-file", "", "JSON token file with expiry and revocation metadata")
	tlsCert := flag.String("tls-cert", "", "TLS certificate file")
	tlsKey := flag.String("tls-key", "", "TLS private key file")
	metricsAddr := flag.String("metrics", "", "metrics listener address, for example 127.0.0.1:9100")
	logLevel := flag.String("log-level", "info", "log level: debug, info, warn, error")
	flag.Parse()

	level, err := logging.ParseLevel(*logLevel)
	if err != nil {
		log.Fatal(err)
	}
	logger := logging.NewStandard(level)

	var authenticator auth.Authenticator
	if *tokenFile != "" {
		authenticator = auth.FileAuthenticator{Path: *tokenFile}
	} else {
		if *token == "" {
			log.Fatal("token is required; pass -token, -token-file, or set KUNTUNET_TOKEN")
		}
		authenticator = auth.StaticAuthenticator{Token: *token}
	}

	var tlsCfg *tls.Config
	if *tlsCert != "" || *tlsKey != "" {
		if *tlsCert == "" || *tlsKey == "" {
			log.Fatal("both -tls-cert and -tls-key are required when TLS is enabled")
		}
		tlsCfg, err = tlsconfig.Server(*tlsCert, *tlsKey)
		if err != nil {
			log.Fatal(err)
		}
	}

	m := &metrics.Metrics{}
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

	srv, err := server.Start(ctx, server.Options{
		ControlAddr:   *controlAddr,
		Token:         *token,
		Authenticator: authenticator,
		TLSConfig:     tlsCfg,
		Logger:        logger,
		Metrics:       m,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer srv.Close()

	logging.Infof(logger, "kuntunet server listening addr=%s tls=%t", srv.ControlAddr(), tlsCfg != nil)
	<-ctx.Done()
	logging.Infof(logger, "kuntunet server stopped")
}
