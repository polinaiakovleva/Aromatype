package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"
)

const testToken = "123456:test_bot_token"

func buildHash(fields map[string]string, botToken string) string {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		if k != "hash" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+fields[k])
	}
	dataCheckString := strings.Join(parts, "\n")

	h := sha256.New()
	h.Write([]byte(botToken))
	secretKey := h.Sum(nil)

	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(dataCheckString))
	return hex.EncodeToString(mac.Sum(nil))
}

func validFields(telegramID int64) map[string]string {
	fields := map[string]string{
		"id":         fmt.Sprintf("%d", telegramID),
		"first_name": "Test",
		"last_name":  "User",
		"username":   "testuser",
		"auth_date":  fmt.Sprintf("%d", time.Now().Unix()),
	}
	fields["hash"] = buildHash(fields, testToken)
	return fields
}

func TestVerifyWebLogin_Valid(t *testing.T) {
	data, err := VerifyWebLogin(validFields(123456789), testToken)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.ID != 123456789 {
		t.Fatalf("expected ID=123456789, got %d", data.ID)
	}
	if data.FirstName != "Test" {
		t.Fatalf("expected FirstName=Test, got %s", data.FirstName)
	}
}

func TestVerifyWebLogin_TamperedHash(t *testing.T) {
	fields := validFields(123456789)
	fields["hash"] = "deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef"

	_, err := VerifyWebLogin(fields, testToken)
	if err == nil {
		t.Fatal("expected error for tampered hash")
	}
}

func TestVerifyWebLogin_MissingHash(t *testing.T) {
	fields := map[string]string{
		"id":         "123456789",
		"first_name": "Test",
		"auth_date":  fmt.Sprintf("%d", time.Now().Unix()),
	}

	_, err := VerifyWebLogin(fields, testToken)
	if err == nil {
		t.Fatal("expected error when hash is absent")
	}
}

func TestVerifyWebLogin_StaleDate(t *testing.T) {
	fields := map[string]string{
		"id":         "123456789",
		"first_name": "Test",
		"auth_date":  fmt.Sprintf("%d", time.Now().Unix()-90000),
	}
	fields["hash"] = buildHash(fields, testToken)

	_, err := VerifyWebLogin(fields, testToken)
	if err == nil {
		t.Fatal("expected error for stale auth_date")
	}
}

func TestVerifyWebLogin_ParsesAllFields(t *testing.T) {
	fields := map[string]string{
		"id":         "42",
		"first_name": "Anna",
		"last_name":  "Smith",
		"username":   "anna_s",
		"photo_url":  "https://t.me/photo/1",
		"auth_date":  fmt.Sprintf("%d", time.Now().Unix()),
	}
	fields["hash"] = buildHash(fields, testToken)

	data, err := VerifyWebLogin(fields, testToken)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.LastName != "Smith" {
		t.Errorf("expected LastName=Smith, got %s", data.LastName)
	}
	if data.Username != "anna_s" {
		t.Errorf("expected Username=anna_s, got %s", data.Username)
	}
	if data.PhotoURL != "https://t.me/photo/1" {
		t.Errorf("expected PhotoURL set, got %s", data.PhotoURL)
	}
}
