package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"local_printer/internal/model"
	"local_printer/internal/repository"
	"local_printer/internal/router"
)

type Repository interface {
	GetPrintJob(ctx context.Context, printRef string) (*repository.PrintJob, error)
	UpsertPrintJob(ctx context.Context, printRef, payloadHash, status string, response *model.LocalPrintResponse) error
	GetProductStationRoutes(ctx context.Context) ([]model.ProductStationRoute, error)
	GetPrinterDevices(ctx context.Context) ([]model.PrinterDevice, error)
}

type TicketRenderer interface {
	Render(req model.LocalPrintRequest, items []model.OrderItem) []byte
}

type PrinterClient interface {
	Print(ctx context.Context, ip string, port int, payload []byte, timeout time.Duration, retries int) error
}

type PrintService struct {
	repo         Repository
	resolver     *router.Resolver
	renderer     TicketRenderer
	printer      PrinterClient
	logger       *slog.Logger
	timeout      time.Duration
	retries      int
}

func NewPrintService(repo Repository, resolver *router.Resolver, renderer TicketRenderer, printer PrinterClient, logger *slog.Logger, timeout time.Duration, retries int) *PrintService {
	return &PrintService{
		repo:     repo,
		resolver: resolver,
		renderer: renderer,
		printer:  printer,
		logger:   logger,
		timeout:  timeout,
		retries:  retries,
	}
}

func (s *PrintService) ProcessLocalPrint(ctx context.Context, req model.LocalPrintRequest) (model.LocalPrintResponse, int) {
	if err := req.Validate(); err != nil {
		return model.LocalPrintResponse{
			Success: false,
			PrintRef: req.PrintRef,
			Results: []model.PrinterResult{
				{Status: "failed", Error: err.Error()},
			},
		}, 400
	}

	payloadHash, err := hashPayload(req)
	if err != nil {
		return model.LocalPrintResponse{
			Success: false,
			PrintRef: req.PrintRef,
			Results: []model.PrinterResult{
				{Status: "failed", Error: "cannot hash payload"},
			},
		}, 500
	}

	existing, err := s.repo.GetPrintJob(ctx, req.PrintRef)
	if err != nil {
		return model.LocalPrintResponse{
			Success: false,
			PrintRef: req.PrintRef,
			Results: []model.PrinterResult{
				{Status: "failed", Error: "cannot read idempotency state"},
			},
		}, 500
	}

	if existing != nil {
		if existing.PayloadHash != payloadHash {
			return model.LocalPrintResponse{
				Success: false,
				PrintRef: req.PrintRef,
				Results: []model.PrinterResult{
					{Status: "failed", Error: "print_ref already exists with different payload"},
				},
			}, 409
		}
		if existing.Status == "printed" && existing.Response != nil {
			return *existing.Response, 200
		}
		if existing.Status == "printed" {
			return model.LocalPrintResponse{
				Success: true,
				PrintRef: req.PrintRef,
				Summary: model.PrintSummary{},
				Results: []model.PrinterResult{},
			}, 200
		}
	}

	_ = s.repo.UpsertPrintJob(context.Background(), req.PrintRef, payloadHash, "processing", nil)

	routes, err := s.repo.GetProductStationRoutes(ctx)
	if err != nil {
		return model.LocalPrintResponse{
			Success: false,
			PrintRef: req.PrintRef,
			Results: []model.PrinterResult{
				{Status: "failed", Error: "cannot load product-station-routes from cache"},
			},
		}, 500
	}
	printers, err := s.repo.GetPrinterDevices(ctx)
	if err != nil {
		return model.LocalPrintResponse{
			Success: false,
			PrintRef: req.PrintRef,
			Results: []model.PrinterResult{
				{Status: "failed", Error: "cannot load printer-devices from cache"},
			},
		}, 500
	}

	resolve := s.resolver.Resolve(req.Order.Items, routes, printers)
	results := make([]model.PrinterResult, 0, len(resolve.Groups)+len(resolve.Unrouted))
	for _, unrouted := range resolve.Unrouted {
		results = append(results, model.PrinterResult{
			PrinterDeviceID: 0,
			IP:              "",
			Port:            0,
			Status:          "failed",
			Error:           unrouted.Error,
		})
	}

	printerIDs := make([]int, 0, len(resolve.Groups))
	for printerID := range resolve.Groups {
		printerIDs = append(printerIDs, printerID)
	}
	sort.Ints(printerIDs)

	ch := make(chan model.PrinterResult, len(printerIDs))
	var wg sync.WaitGroup
	for _, printerID := range printerIDs {
		group := resolve.Groups[printerID]
		wg.Add(1)
		go func(group router.GroupedItems) {
			defer wg.Done()
			start := time.Now()
			payload := s.renderer.Render(req, group.Items)
			err := s.printer.Print(ctx, group.Printer.IP, group.Printer.Port, payload, s.timeout, s.retries)
			duration := time.Since(start).Milliseconds()

			result := model.PrinterResult{
				PrinterDeviceID: group.Printer.ID,
				IP:              group.Printer.IP,
				Port:            group.Printer.Port,
				Status:          "printed",
			}
			if err != nil {
				result.Status = "failed"
				result.Error = err.Error()
			}

			s.logger.Info("printer_result",
				"event", "print_per_printer",
				"print_ref", req.PrintRef,
				"printer_device_id", group.Printer.ID,
				"ip", group.Printer.IP,
				"duration_ms", duration,
				"status", result.Status,
				"error", result.Error,
			)
			ch <- result
		}(group)
	}

	wg.Wait()
	close(ch)
	for result := range ch {
		results = append(results, result)
	}

	summary := model.PrintSummary{
		TotalPrinters: len(results),
	}
	for _, result := range results {
		if strings.EqualFold(result.Status, "printed") {
			summary.OK++
		} else {
			summary.Failed++
		}
	}

	response := model.LocalPrintResponse{
		Success:  summary.Failed == 0,
		PrintRef: req.PrintRef,
		Summary:  summary,
		Results:  results,
	}

	status := "printed"
	if !response.Success {
		status = "failed"
	}
	if err := s.repo.UpsertPrintJob(context.Background(), req.PrintRef, payloadHash, status, &response); err != nil {

		s.logger.Error("persist_print_job_failed",
			"event", "idempotency_upsert",
			"print_ref", req.PrintRef,
			"status", status,
			"error", err.Error(),
		)
	}

	return response, 200
}

func hashPayload(payload model.LocalPrintRequest) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
