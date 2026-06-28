package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"aromatype/internal/domain"
)

type Verifier struct {
	botToken string
}

func NewVerifier(botToken string) *Verifier {
	return &Verifier{botToken: botToken}
}

func (v *Verifier) Verify(initData string) (int64, error) {
	values, err := url.ParseQuery(initData)
	if err != nil {
		return 0, domain.ErrUnauthorized
	}

	if v.botToken != "" {
		if err := v.checkSignature(values); err != nil {
			return 0, err
		}
	}

	telegramID := parseUserID(values)
	if telegramID == 0 {
		// dev-режим без user в initData — пускаем под фиксированным тестовым id,
		// чтобы корзина/избранное работали локально.
		if v.botToken == "" {
			return devUserID, nil
		}
		return 0, domain.ErrUnauthorized
	}
	return telegramID, nil
}

// devUserID — id для локальной разработки без Telegram.
const devUserID int64 = 1

func (v *Verifier) checkSignature(values url.Values) error {
	hash := values.Get("hash")
	if hash == "" {
		return domain.ErrUnauthorized
	}
	values.Del("hash")

	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+values.Get(k))
	}
	dataCheckString := strings.Join(parts, "\n")

	mac := hmac.New(sha256.New, []byte("WebAppData"))
	mac.Write([]byte(v.botToken))
	secretKey := mac.Sum(nil)

	mac2 := hmac.New(sha256.New, secretKey)
	mac2.Write([]byte(dataCheckString))
	expectedHash := hex.EncodeToString(mac2.Sum(nil))

	if !hmac.Equal([]byte(hash), []byte(expectedHash)) {
		return domain.ErrUnauthorized
	}
	return nil
}

func parseUserID(values url.Values) int64 {
	userJSON := values.Get("user")
	if userJSON == "" {
		return 0
	}
	var u struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(userJSON), &u); err != nil {
		return 0
	}
	return u.ID
}

// ParseInitDataUser extracts user profile from raw TMA initData string.
// Call this only after Verify() has succeeded.
func ParseInitDataUser(initData string) (WebAuthData, error) {
	values, err := url.ParseQuery(initData)
	if err != nil {
		return WebAuthData{}, fmt.Errorf("cannot parse initData")
	}
	userJSON := values.Get("user")
	if userJSON == "" {
		return WebAuthData{}, fmt.Errorf("user field missing in initData")
	}
	var u struct {
		ID        int64  `json:"id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Username  string `json:"username"`
		PhotoURL  string `json:"photo_url"`
	}
	if err := json.Unmarshal([]byte(userJSON), &u); err != nil {
		return WebAuthData{}, fmt.Errorf("cannot parse user JSON")
	}
	return WebAuthData{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Username:  u.Username,
		PhotoURL:  u.PhotoURL,
	}, nil
}
