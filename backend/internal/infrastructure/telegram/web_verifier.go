package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

// WebAuthData holds the fields sent by the Telegram Login Widget.
type WebAuthData struct {
	ID        int64
	FirstName string
	LastName  string
	Username  string
	PhotoURL  string
	AuthDate  int64
}

// VerifyWebLogin verifies Telegram Login Widget data.
// fields is the raw map received from the client (all string values as sent by Telegram).
// Returns parsed WebAuthData on success, error if signature is invalid or data is stale (> 24h).
func VerifyWebLogin(fields map[string]string, botToken string) (WebAuthData, error) {
	hash, ok := fields["hash"]
	if !ok {
		return WebAuthData{}, fmt.Errorf("hash отсутствует")
	}

	keys := make([]string, 0, len(fields)-1)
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

	// secret_key = SHA-256(bot_token) as raw bytes
	h := sha256.New()
	h.Write([]byte(botToken))
	secretKey := h.Sum(nil)

	// expected = HMAC-SHA256(data_check_string, secret_key)
	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(dataCheckString))
	expected := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(expected), []byte(hash)) {
		return WebAuthData{}, fmt.Errorf("неверная подпись")
	}

	// Check freshness — reject data older than 24 hours
	var authDate int64
	fmt.Sscan(fields["auth_date"], &authDate)
	if time.Now().Unix()-authDate > 86400 {
		return WebAuthData{}, fmt.Errorf("данные устарели")
	}

	var data WebAuthData
	fmt.Sscan(fields["id"], &data.ID)
	data.FirstName = fields["first_name"]
	data.LastName = fields["last_name"]
	data.Username = fields["username"]
	data.PhotoURL = fields["photo_url"]
	data.AuthDate = authDate
	return data, nil
}
