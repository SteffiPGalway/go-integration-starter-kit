package domain

type InternalOrder struct {
	MessageID   string
	OrderID     string
	SupplierID  string
	OrderDate   string
	Currency    string
	TotalAmount float64
	Lines       []InternalOrderLine
}

type InternalOrderLine struct {
	SKU       string
	Qty       int
	UnitPrice float64
}
