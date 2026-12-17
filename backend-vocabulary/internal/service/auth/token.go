package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// newToken creates a random session token. The user gets the token itself, the database keeps only its hash:
// a leaked database does not let anyone sign in.
func newToken() (token string, hash []byte, err error) {
	raw := make([]byte, 32) // 256 bit random
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, hashToken(token), nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}