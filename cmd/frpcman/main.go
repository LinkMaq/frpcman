package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"frpcman/internal/app"
	"frpcman/internal/config"
)

var (
	version   = "dev"
	commit    = "unknown"
	buildTime = "unknown"
)

func main() {
	var configPath string
	var showVersion bool
	flag.StringVar(&configPath, "config", "/etc/frpcman/config.yaml", "path to frpcman config file")
	flag.BoolVar(&showVersion, "version", false, "print version and exit")
	flag.Parse()

	if showVersion {
		fmt.Printf("version=%s commit=%s buildTime=%s\n", version, commit, buildTime)
		return
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	daemon, err := app.New(cfg)
	if err != nil {
		log.Fatalf("create daemon: %v", err)
	}

	if err := daemon.Run(ctx); err != nil {
		log.Fatalf("run daemon: %v", err)
	}
}
