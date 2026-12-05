package licensev2

import (
	"strings"
	"testing"
	"time"
)

func TestKeyGenSignAndVerify(t *testing.T) {
	privPEM, pubPEM, err := GenerateKeyPairPEM()
	if err != nil {
		t.Fatalf("GenerateKeyPairPEM failed: %v", err)
	}
	priv, err := ParsePrivateKeyPEM(privPEM)
	if err != nil {
		t.Fatalf("ParsePrivateKeyPEM failed: %v", err)
	}
	ring := NewKeyRing()
	if err := ring.AddPEM("k1", pubPEM); err != nil {
		t.Fatalf("AddPEM failed: %v", err)
	}

	now := time.Now().Unix()
	cases := []struct {
		name    string
		payload Payload
		opts    VerifyOptions
		wantErr string
	}{
		{
			name: "valid trial",
			payload: Payload{
				KeyID:      "k1",
				Version:    VersionTrial,
				Model:      ModelStandard,
				MCode:      "DEV-001",
				ExpireTime: now + 3600,
			},
			opts: VerifyOptions{DeviceID: "DEV-001", Now: now},
		},
		{
			name: "valid pro",
			payload: Payload{
				KeyID:      "k1",
				Version:    VersionPro,
				Model:      ModelStandard,
				MCode:      "DEV-001",
				ExpireTime: 0,
			},
			opts: VerifyOptions{DeviceID: "DEV-001", Now: now},
		},
		{
			name: "valid enterprise",
			payload: Payload{
				KeyID:      "k1",
				Version:    VersionEnterprise,
				Model:      ModelStandard,
				ExpireTime: now + 3600,
			},
			opts: VerifyOptions{DeviceID: "ANY-DEV", Now: now},
		},
		{
			name: "valid mini within 8GB",
			payload: Payload{
				KeyID:   "k1",
				Version: VersionPro,
				Model:   ModelMini,
				MCode:   "DEV-001",
			},
			opts: VerifyOptions{DeviceID: "DEV-001", Now: now, TotalMemory: 4 * 1024 * 1024 * 1024},
		},
		{
			name: "mini exceeds 8GB",
			payload: Payload{
				KeyID:   "k1",
				Version: VersionPro,
				Model:   ModelMini,
				MCode:   "DEV-001",
			},
			opts:    VerifyOptions{DeviceID: "DEV-001", Now: now, TotalMemory: 16 * 1024 * 1024 * 1024},
			wantErr: ">8GB",
		},
		{
			name: "expired trial",
			payload: Payload{
				KeyID:      "k1",
				Version:    VersionTrial,
				MCode:      "DEV-001",
				ExpireTime: now - 10,
			},
			opts:    VerifyOptions{DeviceID: "DEV-001", Now: now},
			wantErr: "expired",
		},
		{
			name: "expired enterprise",
			payload: Payload{
				KeyID:      "k1",
				Version:    VersionEnterprise,
				ExpireTime: now - 10,
			},
			opts:    VerifyOptions{DeviceID: "DEV-001", Now: now},
			wantErr: "expired",
		},
		{
			name: "mismatched mcode",
			payload: Payload{
				KeyID:   "k1",
				Version: VersionPro,
				MCode:   "DEV-001",
			},
			opts:    VerifyOptions{DeviceID: "DEV-OTHER", Now: now},
			wantErr: "machine code",
		},
		{
			name: "not yet valid",
			payload: Payload{
				KeyID:     "k1",
				Version:   VersionPro,
				MCode:     "DEV-001",
				NotBefore: now + 100,
			},
			opts:    VerifyOptions{DeviceID: "DEV-001", Now: now},
			wantErr: "not yet valid",
		},
		{
			name: "unknown kid",
			payload: Payload{
				KeyID:   "k-missing",
				Version: VersionPro,
				MCode:   "DEV-001",
			},
			opts:    VerifyOptions{DeviceID: "DEV-001", Now: now},
			wantErr: "no v2 public key",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			token, err := Sign(tc.payload, priv)
			if err != nil {
				t.Fatalf("Sign failed: %v", err)
			}
			if !IsV2(token) {
				t.Fatalf("expected IsV2(token) == true")
			}

			got, err := Verify(token, ring, tc.opts)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Verify failed: %v", err)
			}
			if got.Version != tc.payload.Version || got.KeyID != tc.payload.KeyID {
				t.Fatalf("unexpected payload: %+v", got)
			}
		})
	}
}

func TestTamperedTokenAndKeyRotation(t *testing.T) {
	priv1PEM, pub1PEM, err := GenerateKeyPairPEM()
	if err != nil {
		t.Fatal(err)
	}
	priv2PEM, pub2PEM, err := GenerateKeyPairPEM()
	if err != nil {
		t.Fatal(err)
	}
	priv1, _ := ParsePrivateKeyPEM(priv1PEM)
	priv2, _ := ParsePrivateKeyPEM(priv2PEM)

	ring := NewKeyRing()
	if err := ring.AddPEM("k1", pub1PEM); err != nil {
		t.Fatal(err)
	}
	if err := ring.AddPEM("k2", pub2PEM); err != nil {
		t.Fatal(err)
	}

	tok1, err := Sign(Payload{KeyID: "k1", Version: VersionEnterprise}, priv1)
	if err != nil {
		t.Fatal(err)
	}
	tok2, err := Sign(Payload{KeyID: "k2", Version: VersionEnterprise}, priv2)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := Verify(tok1, ring, VerifyOptions{}); err != nil {
		t.Fatalf("k1 verify failed: %v", err)
	}
	if _, err := Verify(tok2, ring, VerifyOptions{}); err != nil {
		t.Fatalf("k2 verify failed: %v", err)
	}

	// Tamper signature
	tampered := tok1[:len(tok1)-1] + "A"
	if tampered == tok1 {
		tampered = tok1[:len(tok1)-1] + "B"
	}
	if _, err := Verify(tampered, ring, VerifyOptions{}); err == nil {
		t.Fatalf("expected tampered token to fail verification")
	}
}
