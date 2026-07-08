package payment

// MOCK PROVIDER — simulates payment flow for demo/course purposes. No real money processing.

import (
	"context"
	"fmt"
)

type MockProvider struct {
	webOrigin string
}

func NewMockProvider(webOrigin string) *MockProvider {
	if webOrigin == "" {
		webOrigin = "http://localhost:5173"
	}
	return &MockProvider{webOrigin: webOrigin}
}

// CreatePayment returns a link to the frontend's mock checkout page instead of
// a real gateway. The page "pays" client-side and calls the existing webhook
// with the returned providerRef, so no other backend code needs to know it's a mock.
//
// The order handler's Pay() reaches this via a hard `window.location.href`
// navigation (same reasoning as returnURL in order_service.go), so this URL
// needs its own ?mode=shop marker — it's the very first load of the shop
// tree, before the frontend's own sticky-marker logic ever gets a chance to
// run.
func (p *MockProvider) CreatePayment(_ context.Context, amountCents int64, _, _, _ string, metadata map[string]string) (string, string, error) {
	ref := newIdempotenceKey()
	confirmationURL := fmt.Sprintf("%s/mock-payment?order=%s&amount=%d&ref=%s&mode=shop", p.webOrigin, metadata["order_id"], amountCents, ref)
	return confirmationURL, ref, nil
}

// GetPayment always reports success — the mock page only calls the webhook
// once the user clicks "Pay", so by the time this is invoked payment is done.
func (p *MockProvider) GetPayment(_ context.Context, _ string) (string, map[string]string, error) {
	return "succeeded", nil, nil
}
