# Go Integration Service – Production-Ready Starter Kit

This project shows how to build a real-world integration service in Go.

Most integration systems don’t fail because of code — they fail because they don’t control change.

This repository demonstrates how to design a system that remains stable even when external APIs and ERP systems change.

## What you will learn

- How to separate transport and domain models
- How to validate external data properly
- How to prevent silent data corruption
- How to structure integration services in Go
- How to write tests for real backend systems

## Architecture

The system is structured into clear layers:

- `transport` → external API models
- `validation` → business rules
- `mapping` → boundary between external & internal
- `domain` → core business model
- `handler` → HTTP layer

## API Testing

You can test the API using:

- Postman
- Bruno

### Using Bruno

1. Open Bruno
2. Load the `/bruno` folder
3. Run requests

### Using VS Code

```
go run ./cmd/server
```

```
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "message_id": "msg-1",
    "supplier_id": "supplier-1",
    "order": {
      "order_id": "ord-1",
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
  }’
```

## Who this is for

- Backend developers
- Engineers working with APIs or ERP systems
- Developers preparing for backend/system design interviews

## Premium Version

This repository is part of a premium learning package.

The full version includes:

- Extended validation scenarios
- Error handling patterns
- Production-ready structure
- Cheat sheet (PDF)
- Real-world integration patterns explained
