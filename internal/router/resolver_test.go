package router

import (
	"testing"

	"local_printer/internal/model"
)

func TestResolveGroupsByPrinter(t *testing.T) {
	stationID := 5
	items := []model.OrderItem{
		{ProductProductID: 10, Name: "A", Qty: 1},
		{ProductProductID: 11, Name: "B", Qty: 1},
		{ProductProductID: 99, Name: "C", Qty: 1},
	}
	routes := []model.ProductStationRoute{
		{ProductProductID: 10, StationID: &stationID},
		{ProductProductID: 11, StationID: &stationID},
	}
	printers := []model.PrinterDevice{
		{ID: 3, StationID: &stationID, IP: "192.168.0.10", Port: 9100, IsActive: true},
	}

	resolver := NewResolver()
	result := resolver.Resolve(items, routes, printers)

	if len(result.Groups) != 1 {
		t.Fatalf("expected 1 printer group, got %d", len(result.Groups))
	}
	group := result.Groups[3]
	if len(group.Items) != 2 {
		t.Fatalf("expected 2 items in printer group, got %d", len(group.Items))
	}
	if len(result.Unrouted) != 1 {
		t.Fatalf("expected 1 unrouted item, got %d", len(result.Unrouted))
	}
}
