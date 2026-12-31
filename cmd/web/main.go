package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/habibdefunc/golang-clean-architecture/internal/config"
)

func main() {
	viperConfig := config.NewViper()
	log, closeLog := config.NewLogger(viperConfig)
	defer func() {
		_ = closeLog()
	}()

	db := config.NewDatabase(viperConfig, log)
	validate := config.NewValidator()
	app := config.NewFiber(viperConfig, log)

	config.Bootstrap(&config.BootstrapConfig{
		DB:       db,
		App:      app,
		Log:      log,
		Validate: validate,
		Config:   viperConfig,
	})

	webPort := viperConfig.GetInt("APP_PORT")
	if webPort <= 0 {
		webPort = 3000
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	listenErr := make(chan error, 1)
	go func() {
		log.Info("starting HTTP server", slog.Int("port", webPort))
		if err := app.Listen(fmt.Sprintf(":%d", webPort)); err != nil {
			listenErr <- err
		}
		close(listenErr)
	}()

	select {
	case err := <-listenErr:
		if err != nil {
			log.Error("failed to start HTTP server", slog.Any("error", err))
			os.Exit(1)
		}
	case <-ctx.Done():
		log.Info("shutting down HTTP server...")
		if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
			log.Error("failed to shutdown HTTP server gracefully", slog.Any("error", err))
			os.Exit(1)
		}
		log.Info("HTTP server stopped cleanly")
	}
}
