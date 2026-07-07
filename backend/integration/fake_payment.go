package integration

import (
	"context"
	"fmt"
	"sync"
)

type fakePaymentProvider struct {
	mu       sync.Mutex
	counter  int
	status   map[string]string
	metadata map[string]map[string]string
}

func newFakePaymentProvider() *fakePaymentProvider {
	return &fakePaymentProvider{
		status:   map[string]string{},
		metadata: map[string]map[string]string{},
	}
}

func (f *fakePaymentProvider) CreatePayment(_ context.Context, _ int64, _, _, _ string, metadata map[string]string) (string, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counter++
	ref := fmt.Sprintf("fake-payment-%d", f.counter)
	f.status[ref] = "pending"
	f.metadata[ref] = metadata
	return "https://fake-yookassa.test/pay/" + ref, ref, nil
}

func (f *fakePaymentProvider) GetPayment(_ context.Context, providerRef string) (string, map[string]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	status, ok := f.status[providerRef]
	if !ok {
		return "", nil, fmt.Errorf("fake payment not found: %s", providerRef)
	}
	return status, f.metadata[providerRef], nil
}

func (f *fakePaymentProvider) markSucceeded(providerRef string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status[providerRef] = "succeeded"
}
