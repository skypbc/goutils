package gcertutil

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"

	"github.com/skypbc/goutils/gerrors"
)

type publicMethod interface {
	Public() crypto.PublicKey
}

func NewPrivateKey(privKey crypto.PrivateKey) (*PrivateKey, error) {
	_, ok := privKey.(publicMethod)
	if !ok {
		return nil, gerrors.NewUnknownError().
			SetTemplate("private key does not implement Public() method")
	}
	return &PrivateKey{
		privKey: privKey,
	}, nil
}

type PrivateKey struct {
	privKey crypto.PrivateKey
}

func (k *PrivateKey) Equal(x crypto.PrivateKey) bool {
	return k.privKey == x
}

func (k *PrivateKey) Public() crypto.PublicKey {
	return k.privKey.(publicMethod).Public()
}

func (k *PrivateKey) PublicPKIXPEM() ([]byte, error) {
	var der []byte
	var err error
	switch key := k.privKey.(type) {
	case *rsa.PrivateKey:
		der, err = x509.MarshalPKIXPublicKey(&key.PublicKey)
	case *ecdsa.PrivateKey:
		der, err = x509.MarshalPKIXPublicKey(&key.PublicKey)
	case ed25519.PrivateKey:
		der, err = x509.MarshalPKIXPublicKey(key.Public().(ed25519.PublicKey))
	default:
		return nil, gerrors.NewUnknownError().
			SetTemplate("unsupported private key type")
	}
	if err != nil {
		return nil, gerrors.Wrap(err).
			SetTemplate("failed to marshal public key")
	}
	pemBlock := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: der,
	}
	return pem.EncodeToMemory(pemBlock), nil
}

func (k *PrivateKey) Private() crypto.PrivateKey {
	return k.privKey
}

func (k *PrivateKey) PrivatePKCS8PEM() ([]byte, error) {
	var der []byte
	var err error

	switch key := k.privKey.(type) {
	case *rsa.PrivateKey:
		der, err = x509.MarshalPKCS8PrivateKey(key)
	case *ecdsa.PrivateKey:
		der, err = x509.MarshalPKCS8PrivateKey(key)
	case ed25519.PrivateKey:
		der, err = x509.MarshalPKCS8PrivateKey(key)
	default:
		return nil, gerrors.NewUnknownError().
			SetTemplate("unsupported private key type")
	}
	if err != nil {
		return nil, gerrors.Wrap(err).
			SetTemplate("failed to marshal private key")
	}
	pemBlock := &pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: der,
	}
	return pem.EncodeToMemory(pemBlock), nil
}

func NewPrivateKeyFromPEM(pemData []byte) (*PrivateKey, error) {
	block, _ := pem.Decode(pemData)
	if block == nil {
		return nil, gerrors.NewUnknownError().
			SetTemplate("failed to parse PEM block containing the key")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return NewPrivateKey(key)
	}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		switch key := key.(type) {
		case ed25519.PrivateKey, *rsa.PrivateKey, *ecdsa.PrivateKey:
			return NewPrivateKey(key)
		default:
			return nil, gerrors.NewUnknownError().
				SetTemplate("parsed PKCS#8 private key is of unknown type")
		}
	}
	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return NewPrivateKey(key)
	}
	return nil, gerrors.NewUnknownError().
		SetTemplate("failed to parse private key")
}
