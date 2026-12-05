package license

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/open-cmi/cmmns/pkg/licensev2"
	"github.com/open-cmi/gobase/pkg/dev"
)

func TestV2VerificationAndCoexistence(t *testing.T) {
	origConf := gConf
	t.Cleanup(func() {
		gConf = origConf
		setLicenseVerifyError(nil)
	})

	tmpDir := t.TempDir()
	privPEM, pubPEM, err := licensev2.GenerateKeyPairPEM()
	if err != nil {
		t.Fatal(err)
	}
	priv, err := licensev2.ParsePrivateKeyPEM(privPEM)
	if err != nil {
		t.Fatal(err)
	}

	pubPath := filepath.Join(tmpDir, "pubkey_v2.pem")
	if err := os.WriteFile(pubPath, pubPEM, 0644); err != nil {
		t.Fatal(err)
	}
	licPath := filepath.Join(tmpDir, "device.lic")

	gConf = Config{
		Lic:          licPath,
		PublicV2File: pubPath,
	}

	deviceID := dev.GetDeviceID()
	version := licensev2.VersionPro
	if deviceID == "" {
		version = licensev2.VersionEnterprise
	}

	token, err := licensev2.Sign(licensev2.Payload{
		KeyID:      "v2-default",
		Version:    version,
		Model:      licensev2.ModelStandard,
		MCode:      deviceID,
		ExpireTime: time.Now().Add(24 * time.Hour).Unix(),
	}, priv)
	if err != nil {
		t.Fatal(err)
	}

	if err := ActivateV2License(token); err != nil {
		t.Fatalf("ActivateV2License failed: %v", err)
	}

	info := GetLicenseInfo()
	if !info.IsValid || info.Schema != licensev2.SchemaVersion || info.Version != version {
		t.Fatalf("unexpected GetLicenseInfo: %+v", info)
	}

	// SetProductSerial should also accept a v2 token directly.
	if err := SetProductSerial(token, "swapi"); err != nil {
		t.Fatalf("SetProductSerial with v2 token failed: %v", err)
	}

	// Default AllowV1 is true.
	if !IsV1Allowed() {
		t.Fatalf("expected IsV1Allowed() == true by default")
	}

	// Disabling AllowV1 rejects v1 content while still accepting v2.
	allowV1 := false
	gConf.AllowV1 = &allowV1
	if err := VerifyLicenseContent("invalid-v1-content"); err == nil || err.Error() != "v1 license is disabled, please use v2 license" {
		t.Fatalf("expected v1 disabled error, got %v", err)
	}
	if err := VerifyLicenseContent(token); err != nil {
		t.Fatalf("expected v2 license to still verify when AllowV1=false, got %v", err)
	}
}
