package payment

import (
	"context"
	"strings"
	"testing"
)

func TestMockProvider_CreateAndGetPayment(t *testing.T) {
	provider := NewMockProvider("https://shop.example.com")

	url, ref, err := provider.CreatePayment(context.Background(), 9900, "RUB", "Заказ №1", "https://shop.example.com/orders", map[string]string{"order_id": "42"})
	if err != nil {
		t.Fatalf("CreatePayment: %v", err)
	}
	if ref == "" {
		t.Fatal("expected non-empty providerRef")
	}
	if !strings.HasPrefix(url, "https://shop.example.com/mock-payment?") {
		t.Fatalf("unexpected confirmation url: %s", url)
	}
	if !strings.Contains(url, "order=42") || !strings.Contains(url, "amount=9900") || !strings.Contains(url, "ref="+ref) {
		t.Fatalf("confirmation url missing expected params: %s", url)
	}
	if !strings.Contains(url, "mode=shop") {
		t.Fatalf("confirmation url missing mode=shop marker (needed so the Telegram Mini App router picks the shop tree on this hard navigation): %s", url)
	}

	status, _, err := provider.GetPayment(context.Background(), ref)
	if err != nil {
		t.Fatalf("GetPayment: %v", err)
	}
	if status != "succeeded" {
		t.Fatalf("expected status=succeeded, got %s", status)
	}
}

func TestMockProvider_DefaultsWebOrigin(t *testing.T) {
	provider := NewMockProvider("")
	url, _, err := provider.CreatePayment(context.Background(), 100, "RUB", "x", "", map[string]string{"order_id": "1"})
	if err != nil {
		t.Fatalf("CreatePayment: %v", err)
	}
	if !strings.HasPrefix(url, "http://localhost:5173/mock-payment?") {
		t.Fatalf("expected default web origin fallback, got: %s", url)
	}
}
