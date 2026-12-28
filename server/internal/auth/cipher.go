package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"

	"github.com/google/uuid"
)

// keyVersion names the token key in each sealed value, so a new key can come later without decrypting everything
// at once (3.7 Service tokens at rest).
const keyVersion = 1

// ErrUnreadable is a sealed token that does not open: altered, copied to another row or column, or sealed with
// another key.
var ErrUnreadable = errors.New("auth: the token cannot be decrypted")

// Cipher seals the service tokens with AES-256-GCM and the token key (TokensKey).
type Cipher struct{ aead cipher.AEAD }

// NewCipher returns the cipher of a 32-byte key.
func NewCipher(key []byte) (*Cipher, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("auth: the token key must be 32 bytes")
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// Seal encrypts plain for the column of the subscription id: the version byte, a random nonce, then the ciphertext
// with its tag. The id and the column are the additional data, so the value opens nowhere else.
func (c *Cipher) Seal(plain []byte, id uuid.UUID, column string) []byte {
	nonce := make([]byte, c.aead.NonceSize())
	_, _ = rand.Read(nonce) // never fails (crypto/rand)
	out := append([]byte{keyVersion}, nonce...)
	return c.aead.Seal(out, nonce, plain, additional(id, column))
}

// Open decrypts a value Seal made for the same id and column, or gives ErrUnreadable.
func (c *Cipher) Open(sealed []byte, id uuid.UUID, column string) ([]byte, error) {
	n := c.aead.NonceSize()
	if len(sealed) < 1+n || sealed[0] != keyVersion {
		return nil, ErrUnreadable
	}
	plain, err := c.aead.Open(nil, sealed[1:1+n], sealed[1+n:], additional(id, column))
	if err != nil {
		return nil, ErrUnreadable
	}
	return plain, nil
}

func additional(id uuid.UUID, column string) []byte { return append(id[:], column...) }
