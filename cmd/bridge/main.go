package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"local_printer/internal/backend"
	"local_printer/internal/config"
	"local_printer/internal/escpos"
	"local_printer/internal/httpserver"
	"local_printer/internal/printer"
	"local_printer/internal/repository"
	"local_printer/internal/router"
	"local_printer/internal/service"
)

func main() {
	// Carga .env si existe (en producción se pueden usar vars de entorno directamente)
	_ = godotenv.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config_error", "event", "startup", "status", "failed", "error", err.Error())
		os.Exit(1)
	}

	repo, err := repository.NewSQLiteRepository(cfg.DBPath)
	if err != nil {
		logger.Error("db_error", "event", "startup", "status", "failed", "error", err.Error())
		os.Exit(1)
	}
	defer repo.Close()

	migrationPath := filepath.Join("migrations", "001_init.sql")
	if err := repo.ApplyMigrations(context.Background(), migrationPath); err != nil {
		logger.Error("migration_error", "event", "startup", "status", "failed", "error", err.Error())
		os.Exit(1)
	}

	backendClient := backend.NewClient(cfg.BackendBaseURL, cfg.BackendToken, cfg.TenantMode, cfg.TenantHeader, cfg.TenantKey)
	syncService := service.NewConfigSyncService(repo, backendClient, logger)
	printService := service.NewPrintService(
		repo,
		router.NewResolver(),
		escpos.NewRenderer(),
		printer.NewTCPClient(),
		logger,
		time.Duration(cfg.PrintTimeoutMS)*time.Millisecond,
		cfg.PrintRetries,
	)

	startConfigSyncLoop(syncService, logger, time.Duration(cfg.ConfigSyncIntervalSec)*time.Second)

	server := httpserver.NewServer(printService, logger, cfg.BridgeAPIKey, cfg.AllowedOrigins)
	httpServer := &http.Server{
		Addr:              cfg.Address(),
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("bridge_listening", "event", "server_start", "status", "running", "address", cfg.Address(), "scheme", cfg.BridgeScheme)
		var serveErr error
		if cfg.BridgeScheme == "https" {
			serveErr = httpServer.ListenAndServeTLS(cfg.TLSCertFile, cfg.TLSKeyFile)
		} else {
			serveErr = httpServer.ListenAndServe()
		}
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			logger.Error("server_error", "event", "server_start", "status", "failed", "error", serveErr.Error())
			os.Exit(1)
		}
	}()

	waitForShutdown(httpServer, logger)
}

func startConfigSyncLoop(syncService *service.ConfigSyncService, logger *slog.Logger, interval time.Duration) {
	if interval <= 0 {
		logger.Info("config_sync_disabled", "event", "config_sync", "status", "disabled", "details", "CONFIG_SYNC_INTERVAL_SEC=0, sync deshabilitado")
		return
	}

	go func() {
		// Sync inicial al arrancar
		if err := syncService.Sync(context.Background()); err != nil {
			logger.Warn("config_sync_failed", "event", "config_sync", "status", "failed", "error", err.Error())
		}

		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			if err := syncService.Sync(context.Background()); err != nil {
				logger.Warn("config_sync_failed", "event", "config_sync", "status", "failed", "error", err.Error())
			}
		}
	}()
}

func waitForShutdown(httpServer *http.Server, logger *slog.Logger) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("shutdown_error", "event", "shutdown", "status", "failed", "error", err.Error())
		return
	}
	logger.Info("shutdown_ok", "event", "shutdown", "status", "ok")
}
