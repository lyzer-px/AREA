package auth

import (
	"bytes"
	"errors"
	"testing"

	"github.com/google/uuid"
)

// Case 2: each seal differs, and a value opens only for its row and column.
func TestCipher(t *testing.T) {
	c, err := NewCipher(DeriveKey(bytes.Repeat([]byte{5}, 32), TokensKey))
	if err != nil {
		t.Fatal(err)
	}
	id, plain := uuid.New(), []byte("1234/webhook-token")
	a, b := c.Seal(plain, id, "access_token"), c.Seal(plain, id, "access_token")
	if bytes.Equal(a, b) || a[0] != keyVersion || bytes.Contains(a, plain) {
		t.Fatal("two seals must differ, start with the version, and hide the token")
	}
	if got, err := c.Open(a, id, "access_token"); err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("Open = %q, %v", got, err)
	}
	other, _ := NewCipher(DeriveKey(bytes.Repeat([]byte{6}, 32), TokensKey))
	changed := bytes.Clone(a)
	changed[len(changed)-1] ^= 1
	for name, open := range map[string]func() ([]byte, error){
		"another row":    func() ([]byte, error) { return c.Open(a, uuid.New(), "access_token") },
		"another column": func() ([]byte, error) { return c.Open(a, id, "refresh_token") },
		"another key":    func() ([]byte, error) { return other.Open(a, id, "access_token") },
		"a changed byte": func() ([]byte, error) { return c.Open(changed, id, "access_token") },
		"too short":      func() ([]byte, error) { return c.Open([]byte{1, 2}, id, "access_token") },
		"another version": func() ([]byte, error) {
			v := bytes.Clone(a)
			v[0] = 2
			return c.Open(v, id, "access_token")
		},
	} {
		if _, err := open(); !errors.Is(err, ErrUnreadable) {
			t.Errorf("%s: error = %v, want ErrUnreadable", name, err)
		}
	}
}
