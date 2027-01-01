// Package secrets encrypts what DockLog has to save and use again, such as the
// password of a registry, so that a copy of the database alone does not give
// it away.
package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"

	"docklog/config"
)

// aead makes the key from SECRET_KEY. Its label is as old as the first use, for
// hosts, and must stay, or saved secrets can no longer be read.
func aead(secretKey []byte) (cipher.AEAD, error) {
	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte("docklog hosts"))
	block, err := aes.NewCipher(mac.Sum(nil))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Seal encrypts a secret. It can be opened only with the same owner, so that a
// value moved to another row is of no use.
func Seal(secret []byte, owner string) (string, error) {
	box, err := aead(config.SecretKey)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, box.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(box.Seal(nonce, nonce, secret, []byte(owner))), nil
}

// Open decrypts what Seal returned. A new place for sealed values must also be
// added to Rekey.
func Open(sealed, owner string) ([]byte, error) {
	return openWith(config.SecretKey, sealed, owner)
}

func openWith(key []byte, sealed, owner string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil {
		return nil, err
	}
	box, err := aead(key)
	if err != nil {
		return nil, err
	}
	if len(data) < box.NonceSize() {
		return nil, errors.New("too short")
	}
	return box.Open(nil, data[:box.NonceSize()], data[box.NonceSize():], []byte(owner))
}
