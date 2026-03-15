package model

import "testing"

func TestLocalPrintRequestValidate(t *testing.T) {
	req := LocalPrintRequest{
		PrintRef:  "abc",
		Source:    "pos",
		CompanyID: 1,
		Table: Table{
			ID:   12,
			Name: "MESA 12",
		},
		Order: OrderPayload{
			LocalOrderID: "local-1",
			Items: []OrderItem{
				{ProductProductID: 10, Name: "Lomo Saltado", Qty: 2},
			},
		},
	}

	if err := req.Validate(); err != nil {
		t.Fatalf("expected valid request, got error: %v", err)
	}
}

func TestLocalPrintRequestValidateMissingPrintRef(t *testing.T) {
	req := LocalPrintRequest{
		Source:    "pos",
		CompanyID: 1,
		Table: Table{
			ID:   12,
			Name: "MESA 12",
		},
		Order: OrderPayload{
			LocalOrderID: "local-1",
			Items: []OrderItem{
				{ProductProductID: 10, Name: "Lomo Saltado", Qty: 2},
			},
		},
	}

	if err := req.Validate(); err == nil {
		t.Fatalf("expected validation error")
	}
}
