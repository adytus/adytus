package crypto

import (
	"bytes"
	"errors"
	"testing"
)

func TestOpenWithFormat(t *testing.T) {
	key := bytes.Repeat([]byte{7}, KeySize)
	payload := []byte("message")
	context := []byte("object:1")
	legacy, err := Seal(key, payload, context)
	if err != nil {
		t.Fatal(err)
	}
	versioned, err := Seal(key, payload, []byte("adytus:ciphertext\x00\x01object:1"))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name   string
		format CiphertextFormat
		sealed []byte
		aad    []byte
		valid  bool
	}{
		{"legacy", FormatLegacy, legacy, context, true},
		{"versioned", FormatV1XChaCha20Poly1305, versioned, context, true},
		{"downgrade", FormatLegacy, versioned, context, false},
		{"legacy as versioned", FormatV1XChaCha20Poly1305, legacy, context, false},
		{"unknown format", 255, legacy, context, false},
		{"wrong context", FormatV1XChaCha20Poly1305, versioned, []byte("object:2"), false},
		{"truncated", FormatV1XChaCha20Poly1305, versioned[:1], context, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := OpenWithFormat(tc.format, key, tc.sealed, tc.aad)
			if tc.valid {
				if err != nil || !bytes.Equal(got, payload) {
					t.Fatalf("got %q, %v", got, err)
				}
			} else if !errors.Is(err, ErrDecrypt) || got != nil {
				t.Fatalf("expected decryption failure, got %q, %v", got, err)
			}
		})
	}
}
