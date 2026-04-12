package mapping

import (
	"github.com/SteffiPGalway/go-integration-starter-kit/internal/domain"
	"github.com/SteffiPGalway/go-integration-starter-kit/internal/transport"
)

func MapToInternal(req transport.IncomingOrderRequest) domain.InternalOrder {
	lines := make([]domain.InternalOrderLine, 0, len(req.Order.Lines))

	for _, l := range req.Order.Lines {
		lines = append(lines, domain.InternalOrderLine{
			SKU:       l.SKU,
			Qty:       l.Qty,
			UnitPrice: l.UnitPrice,
		})
	}

	return domain.InternalOrder{
		MessageID:   req.MessageID,
		OrderID:     req.Order.OrderID,
		SupplierID:  req.SupplierID,
		OrderDate:   req.Order.OrderDate,
		Currency:    req.Order.Currency,
		TotalAmount: req.Order.TotalAmount,
		Lines:       lines,
	}
}
