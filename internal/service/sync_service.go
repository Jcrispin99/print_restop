package service

import (
	"context"
	"log/slog"

	"local_printer/internal/model"
)

type ConfigRepository interface {
	UpsertProductStationRoutes(ctx context.Context, routes []model.ProductStationRoute) error
	UpsertPrinterDevices(ctx context.Context, printers []model.PrinterDevice) error
}

type BackendClient interface {
	FetchProductStationRoutes(ctx context.Context) ([]model.ProductStationRoute, error)
	FetchPrinterDevices(ctx context.Context) ([]model.PrinterDevice, error)
}

type ConfigSyncService struct {
	repo    ConfigRepository
	backend BackendClient
	logger  *slog.Logger
}

func NewConfigSyncService(repo ConfigRepository, backend BackendClient, logger *slog.Logger) *ConfigSyncService {
	return &ConfigSyncService{repo: repo, backend: backend, logger: logger}
}

func (s *ConfigSyncService) Sync(ctx context.Context) error {
	routes, err := s.backend.FetchProductStationRoutes(ctx)
	if err != nil {
		return err
	}
	if err := s.repo.UpsertProductStationRoutes(ctx, routes); err != nil {
		return err
	}

	printers, err := s.backend.FetchPrinterDevices(ctx)
	if err != nil {
		return err
	}
	if err := s.repo.UpsertPrinterDevices(ctx, printers); err != nil {
		return err
	}

	s.logger.Info("config_sync_ok",
		"event", "config_sync",
		"status", "ok",
		"routes_count", len(routes),
		"printers_count", len(printers),
	)
	return nil
}
