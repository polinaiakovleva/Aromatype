package payment

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const yookassaBaseURL = "https://api.yookassa.ru/v3"

type YooKassaProvider struct {
	shopID    string
	secretKey string
	baseURL   string
	http      *http.Client
}

func NewYooKassaProvider(shopID, secretKey string) *YooKassaProvider {
	return &YooKassaProvider{
		shopID:    shopID,
		secretKey: secretKey,
		baseURL:   yookassaBaseURL,
		http:      &http.Client{Timeout: 15 * time.Second},
	}
}

type yookassaAmount struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
}

type yookassaConfirmation struct {
	Type            string `json:"type"`
	ReturnURL       string `json:"return_url,omitempty"`
	ConfirmationURL string `json:"confirmation_url,omitempty"`
}

type yookassaPayment struct {
	ID           string               `json:"id"`
	Status       string               `json:"status"`
	Amount       yookassaAmount       `json:"amount"`
	Confirmation yookassaConfirmation `json:"confirmation"`
	Metadata     map[string]string    `json:"metadata"`
}

func (p *YooKassaProvider) CreatePayment(ctx context.Context, amountCents int64, currency, description, returnURL string, metadata map[string]string) (string, string, error) {
	reqBody := struct {
		Amount       yookassaAmount       `json:"amount"`
		Capture      bool                 `json:"capture"`
		Confirmation yookassaConfirmation `json:"confirmation"`
		Description  string               `json:"description"`
		Metadata     map[string]string    `json:"metadata,omitempty"`
	}{
		Amount:       yookassaAmount{Value: formatAmount(amountCents), Currency: currency},
		Capture:      true,
		Confirmation: yookassaConfirmation{Type: "redirect", ReturnURL: returnURL},
		Description:  description,
		Metadata:     metadata,
	}

	var result yookassaPayment
	if err := p.do(ctx, http.MethodPost, "/payments", reqBody, &result); err != nil {
		return "", "", err
	}
	if result.Confirmation.ConfirmationURL == "" {
		return "", "", fmt.Errorf("yookassa: пустой confirmation_url в ответе")
	}
	return result.Confirmation.ConfirmationURL, result.ID, nil
}

func (p *YooKassaProvider) GetPayment(ctx context.Context, providerRef string) (string, map[string]string, error) {
	var result yookassaPayment
	if err := p.do(ctx, http.MethodGet, "/payments/"+providerRef, nil, &result); err != nil {
		return "", nil, err
	}
	return result.Status, result.Metadata, nil
}

func (p *YooKassaProvider) do(ctx context.Context, method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("yookassa: маршалинг запроса: %w", err)
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, p.baseURL+path, reader)
	if err != nil {
		return fmt.Errorf("yookassa: создание запроса: %w", err)
	}
	req.SetBasicAuth(p.shopID, p.secretKey)
	req.Header.Set("Content-Type", "application/json")
	if method == http.MethodPost {
		req.Header.Set("Idempotence-Key", newIdempotenceKey())
	}

	resp, err := p.http.Do(req)
	if err != nil {
		return fmt.Errorf("yookassa: запрос: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("yookassa: чтение ответа: %w", err)
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("yookassa: статус %d: %s", resp.StatusCode, string(respBody))
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("yookassa: парсинг ответа: %w", err)
	}
	return nil
}

func formatAmount(cents int64) string {
	if cents < 0 {
		cents = 0
	}
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

func newIdempotenceKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
