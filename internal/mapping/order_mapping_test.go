package mapping

import (
	"testing"

	"github.com/SteffiPGalway/go-integration-starter-kit/internal/transport"
)

func TestMapToInternal_Success(t *testing.T) {
	req := transport.IncomingOrderRequest{
		MessageID:  "msg-1",
		SupplierID: "supplier-1",
		Order: transport.IncomingOrder{
			OrderID:     "ord-1",
			OrderDate:   "2026-01-01",
			Currency:    "EUR",
			TotalAmount: 100,
			Lines: []transport.IncomingOrderLine{
				{
					SKU:       "SKU-1",
					Qty:       2,
					UnitPrice: 50,
				},
			},
		},
	}

	result := MapToInternal(req)

	if result.OrderID != "ord-1" {
		t.Errorf("expected order_id ord-1, got %s", result.OrderID)
	}

	if len(result.Lines) != 1 {
		t.Errorf("expected 1 line, got %d", len(result.Lines))
	}

	if result.Lines[0].Qty != 2 {
		t.Errorf("expected qty 2, got %d", result.Lines[0].Qty)
	}
}

func TestMapToInternal_EmptyLines(t *testing.T) {
	req := transport.IncomingOrderRequest{
		MessageID:  "msg-1",
		SupplierID: "supplier-1",
		Order: transport.IncomingOrder{
			OrderID:     "ord-1",
			OrderDate:   "2026-01-01",
			Currency:    "EUR",
			TotalAmount: 100,
			Lines:       []transport.IncomingOrderLine{},
		},
	}

	result := MapToInternal(req)

	if len(result.Lines) != 0 {
		t.Errorf("expected 0 lines, got %d", len(result.Lines))
	}
}
