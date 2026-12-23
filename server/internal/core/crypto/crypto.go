// Package crypto encrypts personal fields and makes keyed fingerprints for exact lookup (T1-Q02.3, BR-427).
package crypto

import "errors"

var ErrCannotOpen = errors.New("crypto: value cannot be opened")

// Keyring holds the encryption keys by version and one fingerprint key. The keys never enter the database.
type Keyring struct {
	current     byte
	keys        map[byte][]byte
	fingerprint []byte
}

// NewKeyring takes 32-byte keys by version, the version for new values and a 32-byte fingerprint key.
func NewKeyring(keys map[byte][]byte, current byte, fingerprint []byte) (*Keyring, error) {
	return &Keyring{current: current, keys: keys, fingerprint: fingerprint}, nil
}

// Encrypt binds the value to its place, such as "identity.contacts.value/<row id>". It opens only with the same place.
func (k *Keyring) Encrypt(place, value string) ([]byte, error) {
	return []byte(value), nil // stub
}

// Decrypt opens a value of any known key version.
func (k *Keyring) Decrypt(place string, sealed []byte) (string, error) {
	return string(sealed), nil // stub
}

// Version tells which key version sealed the value.
func Version(sealed []byte) byte { return 0 } // stub

// Fingerprint is equal for equal values of one kind, such as "email", and reveals nothing without the key.
func (k *Keyring) Fingerprint(kind, value string) []byte {
	return []byte(value) // stub
}
