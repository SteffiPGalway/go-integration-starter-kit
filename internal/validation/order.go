package validation

import (
	"errors"

	"github.com/SteffiPGalway/go-integration-starter-kit/internal/transport"
)

func ValidateOrder(req transport.IncomingOrderRequest) error {
	// Mandatory fields
	if req.MessageID == "" {
		return errors.New("missing message_id")
	}
	if req.SupplierID == "" {
		return errors.New("missing supplier_id")
	}
	if req.Order.OrderID == "" {
		return errors.New("missing order_id")
	}
	if req.Order.Currency == "" {
		return errors.New("missing currency")
	}
	if req.Order.TotalAmount <= 0 {
		return errors.New("total_amount must be > 0")
	}
	if len(req.Order.Lines) == 0 {
		return errors.New("order must contain at least one line")
	}
	for _, l := range req.Order.Lines {
		if l.SKU == "" {
			return errors.New("line sku missing")
		}
		if l.Qty <= 0 {
			return errors.New("qty must be > 0")
		}
		if l.UnitPrice < 0 {
			return errors.New("unit_price must be >= 0")
		}
	}
	return nil
}
