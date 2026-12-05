package server

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"
)

func TestParsePrivateKey_PKCS8(t *testing.T) {
	pk, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("Failed to generate RSA key: %v", err)
	}

	pk8Bytes, err := x509.MarshalPKCS8PrivateKey(pk)
	if err != nil {
		t.Fatalf("Failed to marshal PKCS8: %v", err)
	}

	pemBlock := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pk8Bytes})
	key, err := parsePrivateKey(pemBlock)
	if err != nil || key == nil {
		t.Errorf("parsePrivateKey PKCS8 expected key, got err=%v", err)
	}
}
