package passwordhash

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memory      = 64 * 1024
	iterations  = 3
	parallelism = 1
	saltLength  = 16
	keyLength   = 32
)

type Hasher struct{}

func NewHasher() *Hasher {
	return &Hasher{}
}

func (*Hasher) Hash(password string) (string, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	key := deriveKey(password, salt)
	return phcPrefix() + base64.RawStdEncoding.EncodeToString(salt) + "$" +
		base64.RawStdEncoding.EncodeToString(key), nil
}

func deriveKey(password string, salt []byte) []byte {
	return argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		keyLength,
	)
}

func phcPrefix() string {
	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$",
		argon2.Version,
		memory,
		iterations,
		parallelism,
	)
}

func (*Hasher) Verify(password, encoded string) (bool, error) {
	fields, supported := strings.CutPrefix(encoded, phcPrefix())
	saltText, keyText, found := strings.Cut(fields, "$")
	encoding := base64.RawStdEncoding.Strict()
	if !supported || !found || len(saltText) != encoding.EncodedLen(saltLength) ||
		len(keyText) != encoding.EncodedLen(keyLength) {
		return false, errors.New("invalid account password hash format")
	}
	salt, err := encoding.DecodeString(saltText)
	if err != nil || len(salt) != saltLength {
		return false, errors.New("invalid account password salt")
	}
	key, err := encoding.DecodeString(keyText)
	if err != nil || len(key) != keyLength {
		return false, errors.New("invalid account password digest")
	}
	return subtle.ConstantTimeCompare(deriveKey(password, salt), key) == 1, nil
}
