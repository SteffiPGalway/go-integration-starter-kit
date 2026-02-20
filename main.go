package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

var processedOrders = make(map[string]bool)

// This structs represent the incoming order request, the incoming order, and the incoming order line
// that we will receive from the supplier.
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

// Internal Domain models for the order and order line.
// These are the models that we will use internally in our application.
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

func validateRequest(req IncomingOrderRequest) error {
	// Mandatory fields
	if req.MessageID == "" {
		return errors.New("missing message_id")
	}
	if req.SupplierID == "" {
		return errors.New("missing supplier_id")
	}

	// Fields related to order
	if req.Order.OrderID == "" {
		return errors.New("missing order_id")
	}
	if req.Order.Currency == "" {
		return errors.New("missing currency")
	}
	if req.Order.TotalAmount <= 0 {
		return errors.New("total_amount must be > 0")
	}

	// Fields related to Order Lines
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

func mapToInternal(req IncomingOrderRequest) InternalOrder {
	lines := make([]InternalOrderLine, 0, len(req.Order.Lines))

	for _, l := range req.Order.Lines {
		lines = append(lines, InternalOrderLine{
			SKU:       l.SKU,
			Qty:       l.Qty,
			UnitPrice: l.UnitPrice,
		})
	}

	return InternalOrder{
		MessageID:   req.MessageID,
		OrderID:     req.Order.OrderID,
		SupplierID:  req.SupplierID,
		OrderDate:   req.Order.OrderDate,
		Currency:    req.Order.Currency,
		TotalAmount: req.Order.TotalAmount,
		Lines:       lines,
	}
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	// Allow only POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// JSON decode
	var req IncomingOrderRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest) // 400
		return
	}

	// Validation
	err = validateRequest(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity) // 422
		return
	}

	// Idempotency check
	if processedOrders[req.Order.OrderID] {
		// Order already processed
		w.WriteHeader(http.StatusConflict) // 409
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "duplicate",
			"message": "order already processed",
		})
		return
	}

	// Mapping
	internalOrder := mapToInternal(req)

	log.Printf("Order processed: %+v\n", internalOrder)

	processedOrders[req.Order.OrderID] = true

	// Response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201

	json.NewEncoder(w).Encode(map[string]string{
		"status":   "ok",
		"order_id": internalOrder.OrderID,
	})
}

func main() {

	// Example JSON payload representing an incoming order request
	// 	jsonPayload := `{
	//   "message_id": "msg-123",
	//   "supplier_id": "supplier-42",
	//   "order": {
	//     "order_id": "ord-999",
	//     "order_date": "2026-02-01",
	//     "currency": "EUR",
	//     "total_amount": 199.90,
	//     "lines": [
	//       {
	//         "sku": "SKU-1",
	//         "qty": 2,
	//         "unit_price": 49.95
	//       },
	//       {
	//         "sku": "SKU-2",
	//         "qty": 1,
	//         "unit_price": 99.99
	//       }
	//     ]
	//   }
	// }`

	http.HandleFunc("/orders", orderHandler)

	fmt.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

	// var req IncomingOrderRequest

	// err := json.Unmarshal([]byte(jsonPayload), &req)
	// if err != nil {
	// 	log.Fatal("JSON decode error:", err)
	// }

	// fmt.Printf("Decoded Order: %+v\n", req)

	// err = validateRequest(req)
	// if err != nil {
	// 	log.Fatal("Validation failed:", err)
	// }

	// fmt.Println("Validation OK")

	// internalOrder := mapToInternal(req)

	// fmt.Printf("Internal Model: %+v\n", internalOrder)

	//	func main() {
	//		fmt.Println("Hello Go!")
	//	}
}
