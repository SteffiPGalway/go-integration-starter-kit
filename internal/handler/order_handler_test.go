package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOrderHandler_Success(t *testing.T) {
	body := []byte(`{
		"message_id": "msg-1",
		"supplier_id": "supplier-1",
		"order": {
			"order_id": "ord-1",
			"order_date": "2026-01-01",
			"currency": "EUR",
			"total_amount": 100,
			"lines": [
				{
					"sku": "SKU-1",
					"qty": 1,
					"unit_price": 100
				}
			]
		}
	}`)

	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	OrderHandler(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rr.Code)
	}
}

func TestOrderHandler_InvalidRequest(t *testing.T) {
	body := []byte(`{
		"message_id": "",
		"supplier_id": "supplier-1",
		"order": {
			"order_id": "",
			"currency": "EUR",
			"total_amount": 0,
			"lines": []
		}
	}`)

	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	OrderHandler(rr, req)

	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected status 422, got %d", rr.Code)
	}
}
