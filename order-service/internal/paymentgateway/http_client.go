package paymentgateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type PaymentGateway interface {
	ProcessPayment(ctx context.Context, orderID string, amount int64) (string, error)
}

type httpPaymentGateway struct {
	client  *http.Client
	baseURL string
}

func NewHTTPPaymentGateway(baseURL string, timeout time.Duration) PaymentGateway {
	return &httpPaymentGateway{
		client: &http.Client{
			Timeout: timeout,
		},
		baseURL: baseURL,
	}
}

type paymentRequest struct {
	OrderID string `json:"order_id"`
	Amount  int64  `json:"amount"`
}

type paymentResponse struct {
	Status        string `json:"status"`
	TransactionID string `json:"transaction_id"`
	OrderID       string `json:"order_id"`
}

func (g *httpPaymentGateway) ProcessPayment(ctx context.Context, orderID string, amount int64) (string, error) {
	reqBody := paymentRequest{
		OrderID: orderID,
		Amount:  amount,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/payments", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", errors.New("failed to process payment in external service")
	}

	var pResp paymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&pResp); err != nil {
		return "", err
	}

	return pResp.Status, nil 
}
