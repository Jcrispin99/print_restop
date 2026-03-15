package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// FlexString desmarca un valor JSON que puede ser un string o un número
// (int o float). Útil para campos como local_order_id que pueden venir
// como string "123" o como número 123 dependiendo del frontend.
type FlexString string

func (f *FlexString) UnmarshalJSON(data []byte) error {
	// Intentar como string JSON
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = FlexString(s)
		return nil
	}
	// Intentar como número JSON
	var n json.Number
	if err := json.Unmarshal(data, &n); err == nil {
		*f = FlexString(n.String())
		return nil
	}
	return fmt.Errorf("no se puede convertir %s a FlexString", strconv.Quote(string(data)))
}

func (f FlexString) String() string {
	return string(f)
}

type LocalPrintRequest struct {
	PrintRef  string       `json:"print_ref"`
	Source    string       `json:"source"`
	CompanyID int          `json:"company_id"`
	Table     Table        `json:"table"`
	Order     OrderPayload `json:"order"`
}

type Table struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type OrderPayload struct {
	LocalOrderID FlexString  `json:"local_order_id"` // Acepta string o número del frontend
	Notes        string      `json:"notes"`
	Items        []OrderItem `json:"items"`
}

type OrderItem struct {
	ProductProductID int    `json:"product_product_id"`
	Name             string `json:"name"`
	Qty              int    `json:"qty"`
	Notes            string `json:"notes"`
}

type PrinterResult struct {
	PrinterDeviceID int    `json:"printer_device_id"`
	IP              string `json:"ip"`
	Port            int    `json:"port"`
	Status          string `json:"status"`
	Error           string `json:"error"`
}

type PrintSummary struct {
	TotalPrinters int `json:"total_printers"`
	OK            int `json:"ok"`
	Failed        int `json:"failed"`
}

type LocalPrintResponse struct {
	Success  bool            `json:"success"`
	PrintRef string          `json:"print_ref"`
	Summary  PrintSummary    `json:"summary"`
	Results  []PrinterResult `json:"results"`
}

type ProductStationRoute struct {
	ProductProductID int  `json:"product_product_id"`
	StationID        *int `json:"service_station_id,omitempty"`
	PrinterDeviceID  *int `json:"printer_device_id,omitempty"`
}

type PrinterDevice struct {
	ID       int    `json:"id"`
	StationID *int  `json:"service_station_id,omitempty"`
	Name     string `json:"name"`
	IP       string `json:"ip_address"`
	Port     int    `json:"port"`
	IsActive bool   `json:"is_active"`
}

func (r LocalPrintRequest) Validate() error {
	if strings.TrimSpace(r.PrintRef) == "" {
		return errors.New("print_ref is required")
	}
	if strings.TrimSpace(r.Source) == "" {
		return errors.New("source is required")
	}
	if r.CompanyID <= 0 {
		return errors.New("company_id must be > 0")
	}
	if r.Table.ID <= 0 {
		return errors.New("table.id must be > 0")
	}
	if strings.TrimSpace(r.Table.Name) == "" {
		return errors.New("table.name is required")
	}
	if strings.TrimSpace(r.Order.LocalOrderID.String()) == "" {
		return errors.New("order.local_order_id is required")
	}
	if len(r.Order.Items) == 0 {
		return errors.New("order.items must not be empty")
	}

	for i, item := range r.Order.Items {
		if item.ProductProductID <= 0 {
			return fmt.Errorf("order.items[%d].product_product_id must be > 0", i)
		}
		if strings.TrimSpace(item.Name) == "" {
			return fmt.Errorf("order.items[%d].name is required", i)
		}
		if item.Qty <= 0 {
			return fmt.Errorf("order.items[%d].qty must be > 0", i)
		}
	}
	return nil
}
