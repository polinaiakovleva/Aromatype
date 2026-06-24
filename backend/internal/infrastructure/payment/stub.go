package payment

import (
	"context"
	"fmt"
)

type StubProvider struct{}

func NewStubProvider() *StubProvider { return &StubProvider{} }

func (s *StubProvider) CreatePayment(_ context.Context, _ int64, _, _ string) (string, string, error) {
	return "", "", fmt.Errorf("платёжный провайдер не настроен")
}
