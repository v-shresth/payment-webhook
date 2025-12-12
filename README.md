# Webhook Service - README

This is a small Go webhook listener for mocked payment updates (Razorpay/PayPal style).
It checks a fake HMAC signature, saves events to a DB, prevents duplicates, and lets you fetch events.

Quick setup (very simple)
1. Clone the repo:
   git clone <your-repo-url> d:\webhook-service
   cd d:\webhook-service

2. Build and run (Windows PowerShell):
   go run .

3. Set the shared secret 

How to test (easy)

Using Postman
1. Create a new POST request to http://localhost:8000/webhook/payments
2. In Headers add:
   Key: Content-Type   Value: application/json
   Key: X-Razorpay-Signature 
3. In Body -> raw -> select JSON and paste one of the files from mock_payloads/
4. Send. Then GET http://localhost:8000/payments/pay_014/events to check stored events.

Notes
- Default test secret is "test_secret". You can set WEBHOOK_SECRET env var to change it.
- You should compute HMAC-SHA256 over raw body and set real signature.
- DB is configured inside the project. Check config if you want Postgres.
- Keep mock payloads in mock_payloads/ as: payment_authorized.json, payment_captured.json, payment_failed.json