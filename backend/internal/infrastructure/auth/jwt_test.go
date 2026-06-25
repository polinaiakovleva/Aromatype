package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-secret-that-is-long-enough-32c"

func TestJWT_Issue_ReturnsToken(t *testing.T) {
	svc := NewService(testSecret)
	token, err := svc.Issue(123456789)
	if err != nil {
		t.Fatalf("Issue вернул ошибку: %v", err)
	}
	if token == "" {
		t.Fatal("Issue вернул пустой токен")
	}
}

func TestJWT_Verify_ReturnsCorrectID(t *testing.T) {
	svc := NewService(testSecret)
	const wantID int64 = 987654321

	token, err := svc.Issue(wantID)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	gotID, err := svc.Verify(token)
	if err != nil {
		t.Fatalf("Verify вернул ошибку: %v", err)
	}
	if gotID != wantID {
		t.Fatalf("хотели ID %d, получили %d", wantID, gotID)
	}
}

func TestJWT_Verify_WrongSecret(t *testing.T) {
	svc := NewService(testSecret)
	token, _ := svc.Issue(111)

	other := NewService("completely-different-secret-here-x")
	_, err := other.Verify(token)
	if err == nil {
		t.Fatal("ожидали ошибку при неверном секрете, но ошибки нет")
	}
}

func TestJWT_Verify_ExpiredToken(t *testing.T) {
	svc := NewService(testSecret)

	raw := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "555",
		"exp": time.Now().Add(-1 * time.Hour).Unix(),
		"iat": time.Now().Add(-2 * time.Hour).Unix(),
	})
	tokenStr, err := raw.SignedString(svc.secret)
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.Verify(tokenStr)
	if err == nil {
		t.Fatal("ожидали ошибку для истёкшего токена, но ошибки нет")
	}
}

func TestJWT_Verify_ZeroID(t *testing.T) {
	svc := NewService(testSecret)

	raw := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "0",
		"exp": time.Now().Add(1 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	})
	tokenStr, _ := raw.SignedString(svc.secret)

	_, err := svc.Verify(tokenStr)
	if err == nil {
		t.Fatal("ожидали ошибку для нулевого ID, но ошибки нет")
	}
}

func TestJWT_Verify_GarbageToken(t *testing.T) {
	svc := NewService(testSecret)
	_, err := svc.Verify("это.не.токен")
	if err == nil {
		t.Fatal("ожидали ошибку для невалидного токена")
	}
}
