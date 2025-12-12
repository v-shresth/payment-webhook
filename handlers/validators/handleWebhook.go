package validators

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"

	"github.com/gin-gonic/gin"
)

type HandleWebhookRequest struct {
	Payload WebhookPayload
	Headers HandleWebhookHeaders
}

// Based on the mock payload examples
type WebhookPayload struct {
	ID        string `json:"id"`
	Event     string `json:"event"`
	CreatedAt int64  `json:"created_at"`
	Payload   struct {
		Payment struct {
			Entity struct {
				ID       string  `json:"id"`
				Status   string  `json:"status"`
				Amount   float64 `json:"amount"`
				Currency string  `json:"currency"`
			} `json:"entity"`
		} `json:"payment"`
	} `json:"payload"`
}

type HandleWebhookHeaders struct {
	// We need the 'header' tag here so Gin knows where to look
	Signature string `header:"X-Razorpay-Signature"`
}

// Define custom errors
var (
	ErrMissingSignature = errors.New("missing signature header")
	ErrInvalidSignature = errors.New("invalid signature")
)

func (h *HandleWebhookRequest) Validate(c *gin.Context, secretKey string) error {
	// 1. Get the headers first
	if err := c.ShouldBindHeader(&h.Headers); err != nil {
		// If headers can't even be bound, it's often a Bad Request
		return errors.New("malformed headers")
	}

	// 2. check if signature header is missing
	if h.Headers.Signature == "" {
		return ErrMissingSignature // Custom error for 403
	}

	// 3. Read the raw body bytes to verify the signature
	// We have to read it now because we need the raw data for the hash
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return errors.New("failed to read request body")
	}

	// 4. Restore the body so Gin can read it again later for JSON binding
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// 5. Calculate the expected signature using HMAC SHA256
	// Formula: hmac_sha256(secret, body)
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write(bodyBytes)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	// 6. Compare our calculated signature with the one from the header
	// Note: In real production code, use hmac.Equal() to prevent timing attacks.
	// But for this assignment, simple string comparison is okay if you prefer.
	if !hmac.Equal([]byte(expectedSignature), []byte(h.Headers.Signature)) {
		return ErrInvalidSignature // Custom error for 403
	}

	// 7. Finally, parse the JSON into our struct
	if err := c.ShouldBindJSON(&h.Payload); err != nil {
		return err
	}

	return nil
}
