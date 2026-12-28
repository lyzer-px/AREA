package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/argon2"
)

func TestHashPassword(t *testing.T) {
	ctx := context.Background()
	a, err := HashPassword(ctx, "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := HashPassword(ctx, "correct horse battery staple")
	if !strings.HasPrefix(a, "$argon2id$v=19$m=65536,t=3,p=1$") {
		t.Errorf("hash %q: want the PHC string with the current parameters", a)
	}
	if a == b {
		t.Error("two hashes of one password are equal: the salt is not random")
	}
}

func TestVerifyPassword(t *testing.T) {
	ctx := context.Background()
	current, _ := HashPassword(ctx, "correct horse battery staple")
	// The same password hashed with t=2, as an older release would have stored it.
	salt := []byte("0123456789abcdef")
	older := "$argon2id$v=19$m=65536,t=2,p=1$" + phc.EncodeToString(salt) + "$" +
		phc.EncodeToString(argon2.IDKey([]byte("correct horse battery staple"), salt, 2, 65536, 1, 32))

	tests := []struct {
		name             string
		password, hash   string
		want, wantRehash bool
		wantErr          bool
	}{
		{name: "right password", password: "correct horse battery staple", hash: current, want: true},
		{name: "wrong password", password: "correct horse battery stapler", hash: current},
		{name: "older parameters", password: "correct horse battery staple", hash: older, want: true, wantRehash: true},
		{name: "dummy hash", password: "anything at all", hash: DummyHash},
		{name: "not a PHC string", password: "x", hash: "plain", wantErr: true},
		{name: "bcrypt", password: "x", hash: "$2a$10$abcdefghijklmnopqrstuuABCDEFGHIJKLMNOPQRSTUVWXYZ01234", wantErr: true},
		{name: "zero passes", password: "x", hash: "$argon2id$v=19$m=65536,t=0,p=1$c2FsdA$a2V5", wantErr: true},
		{name: "bad base64", password: "x", hash: "$argon2id$v=19$m=65536,t=3,p=1$!!$a2V5", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ok, rehash, err := VerifyPassword(ctx, tc.password, tc.hash)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if ok != tc.want || rehash != tc.wantRehash {
				t.Errorf("ok, needsRehash = %v, %v; want %v, %v", ok, rehash, tc.want, tc.wantRehash)
			}
		})
	}
}

// The fifth hash waits for a free slot, and gives up when its context ends.
func TestHashPasswordWaitsForASlot(t *testing.T) {
	for range cap(hashSlots) {
		hashSlots <- struct{}{}
	}
	defer func() {
		for range cap(hashSlots) {
			<-hashSlots
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := HashPassword(ctx, "correct horse battery staple"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}
	if _, _, err := VerifyPassword(ctx, "x", DummyHash); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("VerifyPassword error = %v, want context.DeadlineExceeded", err)
	}
}

func TestIsCommonPassword(t *testing.T) {
	tests := []struct {
		name, password string
		want           bool
	}{
		{name: "in the list", password: "password1234", want: true},
		{name: "other case", password: "PASSWORD1234", want: true},
		{name: "first entry", password: "123456", want: true},
		{name: "not in the list", password: "correct horse battery staple"},
		{name: "empty", password: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsCommonPassword(tc.password); got != tc.want {
				t.Errorf("IsCommonPassword(%q) = %v, want %v", tc.password, got, tc.want)
			}
		})
	}
	// 99,839 lines; fewer once lower-cased, since the list holds "Password1234" and "password1234".
	if n := len(commonPasswords()); n < 95_000 {
		t.Errorf("the set has %d entries, want the whole embedded list", n)
	}
}
