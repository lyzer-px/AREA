package auth

import (
	"crypto/hkdf"
	"crypto/sha256"
)

// The labels of the keys derived from AREA_ENCRYPTION_KEY, one per purpose (3.7 Keys). Never reuse a key for
// another purpose: add a label.
const (
	TokensKey  = "area/tokens/v1"  // AES-256-GCM, the service tokens at rest
	CookiesKey = "area/cookies/v1" // AES-256-GCM, the area_oauth cookie
	HooksKey   = "area/hooks/v1"   // HMAC, one secret per webhook
)

// DeriveKey gives the 32-byte key of label, with HKDF-SHA-256 from the master key.
func DeriveKey(master []byte, label string) []byte {
	key, err := hkdf.Key(sha256.New, master, nil, label, 32)
	if err != nil {
		panic("auth: HKDF of 32 bytes cannot fail: " + err.Error())
	}
	return key
}
