package settings

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

var ErrNoSecretKey = errors.New("SERIEMA_SECRET_KEY is not set")

type box struct{ aead cipher.AEAD }

func newBox(key []byte) (*box, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &box{aead: aead}, nil
}

// The owner is authenticated, so a secret copied to another row does not open.
// GCM with a random nonce prefixes the nonce itself, hence the nil nonce.
func (b *box) seal(plain []byte, owner string) []byte {
	return b.aead.Seal(nil, nil, plain, []byte(owner))
}

func (b *box) open(sealed []byte, owner string) ([]byte, error) {
	return b.aead.Open(nil, nil, sealed, []byte(owner))
}
