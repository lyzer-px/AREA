package auth

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestDeriveKey(t *testing.T) {
	master := bytes.Repeat([]byte{7}, 32)
	tokens, cookies, hooks := DeriveKey(master, TokensKey), DeriveKey(master, CookiesKey), DeriveKey(master, HooksKey)
	if len(tokens) != 32 || bytes.Equal(tokens, cookies) || bytes.Equal(cookies, hooks) || bytes.Equal(tokens, hooks) {
		t.Fatal("each label must give its own 32-byte key")
	}
	if !bytes.Equal(cookies, DeriveKey(master, CookiesKey)) {
		t.Error("the same master and label must give the same key")
	}
	// RFC 5869, test case 3: SHA-256, no salt, no info. Guards the use of HKDF itself.
	ikm, _ := hex.DecodeString("0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b")
	want := "8da4e775a563c18f715f802a063c5a31b8a11f5c5ee1879ec3454e5f3c738d2d"
	if got := hex.EncodeToString(DeriveKey(ikm, "")); got != want {
		t.Errorf("DeriveKey(RFC 5869 case 3) = %s, want %s", got, want)
	}
}
