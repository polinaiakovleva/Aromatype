package payment

import (
	"context"
	"fmt"
)

type StubProvider struct{}

func NewStubProvider() *StubProvider { return &StubProvider{} }

func (s *StubProvider) CreatePayment(_ context.Context, _ int64, _, _, _ string, _ map[string]string) (string, string, error) {
	return "", "", fmt.Errorf("платёжный провайдер не настроен")
}

func (s *StubProvider) GetPayment(_ context.Context, _ string) (string, map[string]string, error) {
	return "", nil, fmt.Errorf("платёжный провайдер не настроен")
}
