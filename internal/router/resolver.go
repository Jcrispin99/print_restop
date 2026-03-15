package router

import (
	"fmt"

	"local_printer/internal/model"
)

type GroupedItems struct {
	Printer model.PrinterDevice
	Items   []model.OrderItem
}

type UnroutedItem struct {
	Item  model.OrderItem
	Error string
}

type ResolveResult struct {
	Groups   map[int]GroupedItems
	Unrouted []UnroutedItem
}

type Resolver struct{}

func NewResolver() *Resolver {
	return &Resolver{}
}

func (r *Resolver) Resolve(items []model.OrderItem, routes []model.ProductStationRoute, printers []model.PrinterDevice) ResolveResult {
	routeByProduct := make(map[int]model.ProductStationRoute, len(routes))
	for _, route := range routes {
		routeByProduct[route.ProductProductID] = route
	}

	printerByID := make(map[int]model.PrinterDevice, len(printers))
	printerByStation := make(map[int]model.PrinterDevice)
	for _, printer := range printers {
		printerByID[printer.ID] = printer
		if printer.StationID != nil {
			printerByStation[*printer.StationID] = printer
		}
	}

	result := ResolveResult{
		Groups: make(map[int]GroupedItems),
	}
	for _, item := range items {
		route, ok := routeByProduct[item.ProductProductID]
		if !ok {
			result.Unrouted = append(result.Unrouted, UnroutedItem{
				Item:  item,
				Error: fmt.Sprintf("missing route for product_product_id=%d", item.ProductProductID),
			})
			continue
		}

		var printer model.PrinterDevice
		var found bool
		if route.PrinterDeviceID != nil {
			printer, found = printerByID[*route.PrinterDeviceID]
		} else if route.StationID != nil {
			printer, found = printerByStation[*route.StationID]
		}
		if !found {
			result.Unrouted = append(result.Unrouted, UnroutedItem{
				Item:  item,
				Error: fmt.Sprintf("no printer for product_product_id=%d", item.ProductProductID),
			})
			continue
		}

		group := result.Groups[printer.ID]
		group.Printer = printer
		group.Items = append(group.Items, item)
		result.Groups[printer.ID] = group
	}
	return result
}
