package transport

type IncomingOrderRequest struct {
	MessageID  string        `json:"message_id"`
	SupplierID string        `json:"supplier_id"`
	Order      IncomingOrder `json:"order"`
}

type IncomingOrder struct {
	OrderID     string              `json:"order_id"`
	OrderDate   string              `json:"order_date"`
	Currency    string              `json:"currency"`
	TotalAmount float64             `json:"total_amount"`
	Lines       []IncomingOrderLine `json:"lines"`
}

type IncomingOrderLine struct {
	SKU       string  `json:"sku"`
	Qty       int     `json:"qty"`
	UnitPrice float64 `json:"unit_price"`
}
