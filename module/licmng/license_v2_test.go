package licmng

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/open-cmi/cmmns/pkg/licensev2"
)

func TestCreateLicenseContentV2(t *testing.T) {
	origConf := gConf
	t.Cleanup(func() {
		gConf = origConf
	})

	gConf = Config{}
	t.Setenv("LICMNG_PRIVKEY_V2", "")

	m := &LicenseModel{
		ID:         "lic-123",
		Customer:   "acme",
		Prod:       "asset",
		Version:    "pro",
		Model:      "standard",
		MCode:      "MCODE-1",
		ExpireTime: time.Now().Add(time.Hour).Unix(),
	}

	// Should fail when no private key is configured (no embedded fallback).
	if _, err := CreateLicenseContentV2(m); err == nil {
		t.Fatalf("expected error when privkey_v2 is not configured")
	}

	tmpDir := t.TempDir()
	privPEM, pubPEM, err := licensev2.GenerateKeyPairPEM()
	if err != nil {
		t.Fatal(err)
	}
	privPath := filepath.Join(tmpDir, "privkey_v2.pem")
	if err := os.WriteFile(privPath, privPEM, 0600); err != nil {
		t.Fatal(err)
	}

	gConf.PrivKeyV2 = privPath
	gConf.KeyIDV2 = "k-prod-1"

	token, err := CreateLicenseContentV2(m)
	if err != nil {
		t.Fatalf("CreateLicenseContentV2 failed: %v", err)
	}

	ring := licensev2.NewKeyRing()
	if err := ring.AddPEM("k-prod-1", pubPEM); err != nil {
		t.Fatal(err)
	}
	payload, err := licensev2.Verify(token, ring, licensev2.VerifyOptions{DeviceID: "MCODE-1"})
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if payload.ID != "lic-123" || payload.KeyID != "k-prod-1" || len(payload.Modules) != 2 {
		t.Fatalf("unexpected payload: %+v", payload)
	}

	// Env var overrides config.
	t.Setenv("LICMNG_PRIVKEY_V2", privPath)
	gConf.PrivKeyV2 = "/nonexistent/path.pem"
	if _, err := CreateLicenseContentV2(m); err != nil {
		t.Fatalf("expected LICMNG_PRIVKEY_V2 to override config, got %v", err)
	}
}
