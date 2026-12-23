// Package crypto encrypts personal fields and makes keyed fingerprints for exact lookup (T1-Q02.3, BR-427).
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
)

var ErrCannotOpen = errors.New("crypto: value cannot be opened")

// Keyring holds the encryption keys by version and one fingerprint key. The keys never enter the database.
type Keyring struct {
	current     byte
	sealers     map[byte]cipher.AEAD
	fingerprint []byte
}

// NewKeyring takes 32-byte keys by version, the version for new values and a 32-byte fingerprint key.
func NewKeyring(keys map[byte][]byte, current byte, fingerprint []byte) (*Keyring, error) {
	k := &Keyring{current: current, sealers: map[byte]cipher.AEAD{}, fingerprint: fingerprint}
	for version, key := range keys {
		if version == 0 {
			return nil, errors.New("crypto: key versions start at 1")
		}
		if len(key) != 32 {
			return nil, fmt.Errorf("crypto: key version %d has %d bytes, want 32", version, len(key))
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		if k.sealers[version], err = cipher.NewGCMWithRandomNonce(block); err != nil {
			return nil, err
		}
	}
	if k.sealers[current] == nil {
		return nil, fmt.Errorf("crypto: current key version %d is missing", current)
	}
	if len(fingerprint) != 32 {
		return nil, fmt.Errorf("crypto: fingerprint key has %d bytes, want 32", len(fingerprint))
	}
	return k, nil
}

// Encrypt binds the value to its place, such as "identity.contacts.value/<row id>". It opens only with the same place.
func (k *Keyring) Encrypt(place, value string) ([]byte, error) {
	// The first byte is the key version, followed by the nonce and the sealed value.
	return k.sealers[k.current].Seal([]byte{k.current}, nil, []byte(value), []byte(place)), nil
}

// Decrypt opens a value of any known key version.
func (k *Keyring) Decrypt(place string, sealed []byte) (string, error) {
	sealer := k.sealers[Version(sealed)]
	if sealer == nil {
		return "", ErrCannotOpen
	}
	value, err := sealer.Open(nil, nil, sealed[1:], []byte(place))
	if err != nil {
		return "", ErrCannotOpen
	}
	return string(value), nil
}

// Version tells which key version sealed the value. An empty value has version 0, which is never a key.
func Version(sealed []byte) byte {
	if len(sealed) == 0 {
		return 0
	}
	return sealed[0]
}

// Fingerprint is equal for equal values of one kind, such as "email", and reveals nothing without the key.
func (k *Keyring) Fingerprint(kind, value string) []byte {
	mac := hmac.New(sha256.New, k.fingerprint)
	mac.Write([]byte(kind + "\x00" + value))
	return mac.Sum(nil)
}
