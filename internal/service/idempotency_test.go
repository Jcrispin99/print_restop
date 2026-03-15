package service

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"local_printer/internal/model"
	"local_printer/internal/repository"
	"local_printer/internal/router"
)

type fakeRepo struct {
	job      *repository.PrintJob
	upserted int
}

func (f *fakeRepo) GetPrintJob(_ context.Context, _ string) (*repository.PrintJob, error) {
	return f.job, nil
}

func (f *fakeRepo) UpsertPrintJob(_ context.Context, _ string, _ string, _ string, _ *model.LocalPrintResponse) error {
	f.upserted++
	return nil
}

func (f *fakeRepo) GetProductStationRoutes(_ context.Context) ([]model.ProductStationRoute, error) {
	return nil, nil
}

func (f *fakeRepo) GetPrinterDevices(_ context.Context) ([]model.PrinterDevice, error) {
	return nil, nil
}

type fakeRenderer struct{}

func (f fakeRenderer) Render(_ model.LocalPrintRequest, _ []model.OrderItem) []byte {
	return []byte("ok")
}

type fakePrinter struct{}

func (f fakePrinter) Print(_ context.Context, _ string, _ int, _ []byte, _ time.Duration, _ int) error {
	return nil
}

func TestPrintRefIdempotencyAlreadyPrinted(t *testing.T) {
	req := model.LocalPrintRequest{
		PrintRef:  "same-ref",
		Source:    "pos",
		CompanyID: 1,
		Table: model.Table{
			ID:   1,
			Name: "M1",
		},
		Order: model.OrderPayload{
			LocalOrderID: "l-1",
			Items: []model.OrderItem{
				{ProductProductID: 10, Name: "A", Qty: 1},
			},
		},
	}
	hash, err := hashPayload(req)
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}

	expected := model.LocalPrintResponse{
		Success:  true,
		PrintRef: "same-ref",
		Summary:  model.PrintSummary{TotalPrinters: 1, OK: 1, Failed: 0},
		Results:  []model.PrinterResult{{PrinterDeviceID: 3, IP: "192.168.0.12", Port: 9100, Status: "printed"}},
	}

	repo := &fakeRepo{
		job: &repository.PrintJob{
			PrintRef:    "same-ref",
			PayloadHash: hash,
			Status:      "printed",
			Response:    &expected,
		},
	}
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	svc := NewPrintService(repo, router.NewResolver(), fakeRenderer{}, fakePrinter{}, logger, 500*time.Millisecond, 1)

	resp, code := svc.ProcessLocalPrint(context.Background(), req)

	if code != 200 {
		t.Fatalf("expected code 200, got %d", code)
	}
	if !resp.Success {
		t.Fatalf("expected success=true")
	}
	if len(resp.Results) != 1 {
		t.Fatalf("expected persisted response, got %d results", len(resp.Results))
	}
	if repo.upserted != 0 {
		t.Fatalf("expected no upsert call when already printed")
	}
}
