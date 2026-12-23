package crypto

import (
	"bytes"
	"errors"
	"testing"
)

const place = "identity.contacts.value/1"

func key(fill byte, size int) []byte { return bytes.Repeat([]byte{fill}, size) }

func ring(t *testing.T, current byte, versions ...byte) *Keyring {
	t.Helper()
	keys := map[byte][]byte{}
	for _, v := range versions {
		keys[v] = key(v, 32)
	}
	k, err := NewKeyring(keys, current, key(99, 32))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func seal(t *testing.T, k *Keyring, value string) []byte {
	t.Helper()
	sealed, err := k.Encrypt(place, value)
	if err != nil {
		t.Fatal(err)
	}
	return sealed
}

func wantOpen(t *testing.T, k *Keyring, sealed []byte, want string) {
	t.Helper()
	if got, err := k.Decrypt(place, sealed); err != nil || got != want {
		t.Errorf("Decrypt = %q, %v, want %q", got, err, want)
	}
}

func wantClosed(t *testing.T, k *Keyring, where string, sealed []byte) {
	t.Helper()
	if got, err := k.Decrypt(where, sealed); !errors.Is(err, ErrCannotOpen) || got != "" {
		t.Errorf("Decrypt = %q, %v, want no value and ErrCannotOpen", got, err)
	}
}

func TestTC0_18_BR427_KeysCanChange(t *testing.T) {
	first, both := ring(t, 1, 1), ring(t, 2, 1, 2)
	old, fresh := seal(t, first, "Nguyễn Thị Lan"), seal(t, both, "Nguyễn Thị Lan")
	if got := Version(old); got != 1 {
		t.Errorf("version of the old value = %d, want 1", got)
	}
	if got := Version(fresh); got != 2 {
		t.Errorf("version of the new value = %d, want 2", got)
	}
	wantOpen(t, both, old, "Nguyễn Thị Lan")
	wantOpen(t, both, fresh, "Nguyễn Thị Lan")
	wantClosed(t, first, place, fresh)
}

func TestTC0_18_BR427_WrongKeysAreRefused(t *testing.T) {
	good := key(1, 32)
	for name, tc := range map[string]struct {
		keys        map[byte][]byte
		current     byte
		fingerprint []byte
	}{
		"key of 31 bytes":             {map[byte][]byte{1: key(1, 31)}, 1, good},
		"key of 33 bytes":             {map[byte][]byte{1: key(1, 33)}, 1, good},
		"older key of 31 bytes":       {map[byte][]byte{1: key(1, 31), 2: good}, 2, good},
		"current version is missing":  {map[byte][]byte{1: good}, 2, good},
		"no keys":                     {nil, 1, good},
		"fingerprint key of 31 bytes": {map[byte][]byte{1: good}, 1, key(9, 31)},
		"fingerprint key of 33 bytes": {map[byte][]byte{1: good}, 1, key(9, 33)},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewKeyring(tc.keys, tc.current, tc.fingerprint); err == nil {
				t.Error("NewKeyring accepted it")
			}
		})
	}
}

func TestTC0_19_BR427_SameEmailDiffersButFingerprintIsEqual(t *testing.T) {
	const email = "lan@example.com"
	k := ring(t, 1, 1)
	a, b := seal(t, k, email), seal(t, k, email)
	if bytes.Equal(a, b) {
		t.Error("two encrypted values of the same email are equal")
	}
	wantOpen(t, k, a, email)
	wantOpen(t, k, b, email)

	print := k.Fingerprint("email", email)
	if !bytes.Equal(print, k.Fingerprint("email", email)) {
		t.Error("fingerprints of the same email differ")
	}
	if !bytes.Equal(print, ring(t, 2, 1, 2).Fingerprint("email", email)) {
		t.Error("fingerprint changed with the encryption key")
	}
	if bytes.Contains(print, []byte(email)) {
		t.Error("fingerprint contains the email")
	}
	otherKey, err := NewKeyring(map[byte][]byte{1: key(1, 32)}, 1, key(98, 32))
	if err != nil {
		t.Fatal(err)
	}
	for name, other := range map[string][]byte{
		"another email":           k.Fingerprint("email", "nam@example.com"),
		"another kind":            k.Fingerprint("username", email),
		"another fingerprint key": otherKey.Fingerprint("email", email),
	} {
		if bytes.Equal(print, other) {
			t.Errorf("fingerprint equals that of %s", name)
		}
	}
}

func TestTC0_20_BR427_MovedValueDoesNotOpen(t *testing.T) {
	k := ring(t, 1, 1)
	sealed := seal(t, k, "0912346789")
	wantOpen(t, k, sealed, "0912346789")

	t.Run("another record", func(t *testing.T) { wantClosed(t, k, "identity.contacts.value/2", sealed) })
	t.Run("one byte changed", func(t *testing.T) {
		for i := range sealed {
			changed := bytes.Clone(sealed)
			changed[i] ^= 1
			if _, err := k.Decrypt(place, changed); !errors.Is(err, ErrCannotOpen) {
				t.Fatalf("byte %d changed: error = %v, want ErrCannotOpen", i, err)
			}
		}
	})
	t.Run("cut short", func(t *testing.T) {
		for size := range sealed {
			if _, err := k.Decrypt(place, sealed[:size]); !errors.Is(err, ErrCannotOpen) {
				t.Fatalf("%d bytes: error = %v, want ErrCannotOpen", size, err)
			}
		}
	})
}
