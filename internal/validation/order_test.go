package validation

import (
	"testing"

	"github.com/SteffiPGalway/go-integration-starter-kit/internal/transport"
)

func TestValidateOrder_Valid(t *testing.T) {
	req := createValidRequest()

	err := ValidateOrder(req)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestValidateOrder_MissingOrderID(t *testing.T) {
	req := createValidRequest()
	req.Order.OrderID = ""

	err := ValidateOrder(req)
	if err == nil {
		t.Error("expected validation error for missing order_id")
	}
}

func createValidRequest() transport.IncomingOrderRequest {
	return transport.IncomingOrderRequest{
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
					Qty:       1,
					UnitPrice: 100,
				},
			},
		},
	}
}
