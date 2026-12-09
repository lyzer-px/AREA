// Package auth holds the server's cryptography: password hashes and token hashes (3.7).
package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed" // common_passwords.txt
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"
)

// The Argon2id parameters (3.7 Passwords): the second recommended setting of RFC 9106.
const (
	argonMemory  = 64 * 1024 // KiB
	argonTime    = 3
	argonThreads = 1
	argonKeyLen  = 32
	saltLen      = 16
)

// hashSlots lets at most 4 hashes run at once: each one takes 64 MiB (3.7 Limits).
var hashSlots = make(chan struct{}, 4)

// phc is the PHC string's base64: standard alphabet, no padding.
var phc = base64.RawStdEncoding

var errBadHash = errors.New("auth: not an Argon2id PHC string")

// DummyHash is a valid hash of a random password. Sign-in checks it for an unknown username, so that a wrong
// username takes as long as a wrong password (3.7, TH2).
const DummyHash = "$argon2id$v=19$m=65536,t=3,p=1$cIXBAtNN7yUJNmDY5Dkk+g$UgvvxLf2gZ3Xkv6llVHPfpSQgTuRDp9US3xKbRcYiV4"

// HashPassword returns the Argon2id hash of password, as a PHC string with its parameters and a random salt.
// It waits for a free slot as long as ctx allows.
func HashPassword(ctx context.Context, password string) (string, error) {
	salt := make([]byte, saltLen)
	_, _ = rand.Read(salt) // crypto/rand never fails on supported platforms
	key, err := derive(ctx, password, salt, argonMemory, argonTime, argonThreads, argonKeyLen)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, phc.EncodeToString(salt), phc.EncodeToString(key)), nil
}

// VerifyPassword checks password against a PHC string, with the parameters it carries. needsRehash reports
// parameters other than the current ones: after a successful sign-in, the password is hashed again.
func VerifyPassword(ctx context.Context, password, hash string) (ok, needsRehash bool, err error) {
	var version int
	var memory, time uint32
	var threads uint8
	parts := strings.Split(hash, "$") // "", "argon2id", "v=19", "m=…,t=…,p=…", salt, key
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, false, errBadHash
	}
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, false, errBadHash
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil || memory == 0 || time == 0 || threads == 0 {
		return false, false, errBadHash
	}
	salt, err := phc.DecodeString(parts[4])
	if err != nil {
		return false, false, errBadHash
	}
	want, err := phc.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, false, errBadHash
	}

	got, err := derive(ctx, password, salt, memory, time, threads, uint32(len(want))) //nolint:gosec // G115: len(want) comes from a short string
	if err != nil {
		return false, false, err
	}
	needsRehash = memory != argonMemory || time != argonTime || threads != argonThreads || len(want) != argonKeyLen
	return subtle.ConstantTimeCompare(got, want) == 1, needsRehash, nil
}

// derive computes the Argon2id key once a hashing slot is free, or gives up when ctx ends.
func derive(ctx context.Context, password string, salt []byte, memory, time uint32, threads uint8, keyLen uint32) ([]byte, error) {
	if err := ctx.Err(); err != nil { // select picks at random when a slot is also free
		return nil, err
	}
	select {
	case hashSlots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-hashSlots }()
	return argon2.IDKey([]byte(password), salt, time, memory, threads, keyLen), nil
}

// commonPasswordsFile is the NCSC list of the 100,000 most common passwords, from SecLists (MIT licence):
// Passwords/Common-Credentials/100k-most-used-passwords-NCSC.txt.
//
//go:embed common_passwords.txt
var commonPasswordsFile string

// commonPasswords is the list as a set, in lower case, built at the first use.
var commonPasswords = sync.OnceValue(func() map[string]struct{} {
	set := make(map[string]struct{}, 100_000)
	for line := range strings.Lines(commonPasswordsFile) {
		set[strings.ToLower(strings.TrimSuffix(line, "\n"))] = struct{}{}
	}
	return set
})

// IsCommonPassword reports whether p is in the common list, without regard to case (RG3).
func IsCommonPassword(p string) bool {
	_, ok := commonPasswords()[strings.ToLower(p)]
	return ok
}
