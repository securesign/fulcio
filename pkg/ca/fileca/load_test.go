// Copyright 2021 The Sigstore Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package fileca

import (
	"crypto/mldsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sigstore/fulcio/pkg/test"
)

func TestValidLoadKeyPair(t *testing.T) {
	keypairs := []string{
		"ecdsa",
		"ed25519",
		"rsa4096",
		"openssl",
		"intermediate-2",
		"intermediate-3",
		"mldsa",
	}

	for _, keypair := range keypairs {
		t.Run(keypair, func(t *testing.T) {
			if keypair == "mldsa" {
				test.RequireMLDSA(t)
			}
			keyPath := fmt.Sprintf("testdata/%s-key.pem", keypair)
			certPath := fmt.Sprintf("testdata/%s-cert.pem", keypair)

			_, err := loadKeyPair(certPath, keyPath, testKeyPass)
			if err != nil {
				t.Errorf("Failed to load key pair of type %s: %v", keypair, err)
			}
		})
	}
}

// RHTAS FIPS - DO NOT REMOVE
// ========================================
func TestValidLoadKeyPairNoPassword(t *testing.T) {
	keypairs := []string{
		"ecdsa-pkcs8",
		"ed25519-pkcs8",
		"rsa4096-pkcs8",
	}

	for _, keypair := range keypairs {
		keyPath := fmt.Sprintf("testdata/%s-key.pem", keypair)
		certPath := fmt.Sprintf("testdata/%s-cert.pem", keypair)

		_, err := loadKeyPair(certPath, keyPath, "")
		if err != nil {
			t.Errorf("Failed to load unencrypted key pair of type %s: %v", keypair, err)
		}
	}
}

func TestLoadUnencryptedMLDSAKey(t *testing.T) {
	test.RequireMLDSA(t)
	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "key.pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadUnencryptedKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if !key.PublicKey().Equal(loaded.Public()) {
		t.Fatal("loaded public key does not match")
	}
}

func TestEncryptedKeyWithoutPassword(t *testing.T) {
	keypairs := []struct {
		name string
		key  string
		cert string
	}{
		{"PKCS#8 encrypted", "testdata/ed25519-key.pem", "testdata/ed25519-cert.pem"},
		{"RFC 1423 encrypted", "testdata/ecdsa-key.pem", "testdata/ecdsa-cert.pem"},
	}

	for _, kp := range keypairs {
		_, err := loadKeyPair(kp.cert, kp.key, "")
		if err == nil {
			t.Errorf("%s: expected error when loading encrypted key without password", kp.name)
		}
		if err != nil && !strings.Contains(err.Error(), "encrypted") {
			t.Errorf("%s: expected error mentioning encryption, got: %v", kp.name, err)
		}
	}
}

// ========================================

func TestInvalidLoadKeyPair(t *testing.T) {
	keypairs := []string{
		"notca",
		"mismatch",
		"eku-chaining-violation",
		"mldsa-mixed",
	}

	for _, keypair := range keypairs {
		t.Run(keypair, func(t *testing.T) {
			if keypair == "mldsa-mixed" {
				test.RequireMLDSA(t)
			}
			keyPath := fmt.Sprintf("testdata/%s-key.pem", keypair)
			certPath := fmt.Sprintf("testdata/%s-cert.pem", keypair)

			_, err := loadKeyPair(certPath, keyPath, testKeyPass)
			if err == nil {
				t.Errorf("Expected invalid key pair of type %s to fail to load", keypair)
			}
		})
	}
}
