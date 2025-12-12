# API docs (simple)

This file explains the two endpoints. Plain and simple.

POST /webhook/payments
- Purpose: Receive payment webhooks from mock payment providers.
- URL:
  POST http://localhost:8000/webhook/payments
- Headers:
  - Content-Type: application/json
  - X-Razorpay-Signature: <signature>   (we simulate HMAC-SHA256 using secret "test_secret")
- Body: JSON payload in Razorpay/PayPal style (see mock_payloads/*.json)
- What it does:
  - Verifies signature: expected = HMAC-SHA256(secret="test_secret", raw_body)
  - If signature missing or wrong => 403 Forbidden
  - If JSON invalid => 400 Bad Request
  - Parses event_id, event_type, payment_id from payload
  - Stores full payload in DB with received_at timestamp
  - Ignores duplicate events (same event_id) so it is idempotent
- Responses:
  - 200 OK (or 202 Accepted) on success
  - 400 Bad Request for bad JSON
  - 403 Forbidden for missing/invalid signature

GET /payments/{payment_id}/events
- Purpose: fetch all received events for a payment
- URL example:
  GET http://localhost:8000/payments/pay_014/events
- Response:
  - 200 OK with JSON array of events sorted by received_at (oldest first)
  - Each event contains at least:
    {
      "event_type": "payment.authorized",
      "event_id": "evt_auth_014",
      "received_at": "2025-07-08T12:00:00Z",
      "payload": { ...full original payload... }
    }
- If no events found: return [] (empty array)


Edge cases and notes
- Signature must be computed on the raw request body bytes, not re-serialized JSON.
- Service stores the full raw payload (so you can inspect exact incoming data).
- Duplicate events (same event_id) are ignored — service will not store the same event twice.
- Timestamps are returned in UTC ISO-8601.
- If you want to support PayPal headers too, map their signature header and implement the same HMAC check.
- Limit request body size in production to avoid abuse.
- Add auth on GET endpoint if needed (not required for this task).