// Command csp-report-server receives CSP reports over HTTP and writes them to a log file.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"csp-report-server/pkg/config"
	"csp-report-server/pkg/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}

	logFile, err := os.OpenFile(cfg.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Fatalf("open log file %q: %v", cfg.LogFile, err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "", log.LstdFlags|log.LUTC)
	srv := server.New(cfg.Addr(), &server.Handler{Log: logger})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := server.Run(ctx, srv); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
