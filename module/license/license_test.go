package license

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cloudflare/circl/sign/bls"
	"github.com/open-cmi/cmmns/module/license/codec"
)

func setupTestEnv(t *testing.T, mcode, releaseDate string, now time.Time) map[string]string {
	t.Helper()
	origDev := getDeviceID
	origNow := nowFunc
	origRel := getReleaseDate
	origEd := getEd25519PubKeys
	origBLS := getBLSPubKeys
	origKVGet := kvGet
	origKVSet := kvSet
	origConf := gConf

	memKV := make(map[string]string)
	gConf.Lic = filepath.Join(t.TempDir(), "test.lic")
	getDeviceID = func() string { return mcode }
	nowFunc = func() time.Time { return now }
	getReleaseDate = func() string { return releaseDate }
	kvGet = func(key string) (string, bool) {
		v, ok := memKV[key]
		return v, ok
	}
	kvSet = func(key, value string) error {
		memKV[key] = value
		return nil
	}

	t.Cleanup(func() {
		getDeviceID = origDev
		nowFunc = origNow
		getReleaseDate = origRel
		getEd25519PubKeys = origEd
		getBLSPubKeys = origBLS
		kvGet = origKVGet
		kvSet = origKVSet
		gConf = origConf
	})
	return memKV
}

func TestFileLicenseEndToEnd(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	setupTestEnv(t, "MCODE-VER-01", "2026-12-11", now)

	pub, priv, err := codec.GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}
	getEd25519PubKeys = func() (map[uint8]ed25519.PublicKey, error) {
		return map[uint8]ed25519.PublicKey{1: pub}, nil
	}

	content, err := codec.IssueFileLicense(1, &codec.FileLicensePayload{
		LicenseID:  "lic-file-1",
		Prod:       "asset",
		Edition:    "pro",
		Model:      "standard",
		Customer:   "Test Corp",
		Modules:    []string{"par", "apr"},
		MCode:      "MCODE-VER-01",
		IssuedAt:   now.Unix(),
		ExpireAt:   0,
		MaintUntil: "2027-12-11",
	}, priv)
	if err != nil {
		t.Fatalf("IssueFileLicense failed: %v", err)
	}

	if err := VerifyLicenseContent(content); err != nil {
		t.Fatalf("VerifyLicenseContent failed: %v", err)
	}
	if err := os.WriteFile(GetLicensePath(), []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	info := GetLicenseInfo()
	if !info.IsValid || info.Mode != "file" || info.Edition != "pro" || info.Customer != "Test Corp" {
		t.Fatalf("unexpected LicenseInfo: %+v", info)
	}

	// 维保超期版本拒绝
	getReleaseDate = func() string { return "2028-01-01" }
	CheckLicenseValid()
	if LicenseCheckError() == nil {
		t.Fatal("expected error when release date exceeds maint_until")
	}

	// 机器码不匹配拒绝
	getReleaseDate = func() string { return "2026-12-11" }
	getDeviceID = func() string { return "MCODE-OTHER" }
	if err := VerifyLicenseContent(content); err == nil {
		t.Fatal("expected error on mcode mismatch")
	}
}

func TestSerialLicenseEndToEnd(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	memKV := setupTestEnv(t, "MCODE-SER-01", "2026-12-11", now)

	priv, pub, err := codec.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	getBLSPubKeys = func() (map[uint8]*bls.PublicKey[bls.KeyG2SigG1], error) {
		return map[uint8]*bls.PublicKey[bls.KeyG2SigG1]{1: pub}, nil
	}

	serial, err := codec.Issue(&codec.LicensePayload{
		Ver:      codec.MakeVer(codec.FormatVersionV2, 1),
		Prod:     codec.ProdAsset,
		Edition:  codec.EditionTrial,
		Model:    codec.ModelStandard,
		Modules:  codec.ModPar | codec.ModApr,
		Duration: 30,
		Serial:   88,
	}, "MCODE-SER-01", priv)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}

	if err := SetProductSerial(serial, "asset"); err != nil {
		t.Fatalf("SetProductSerial failed: %v", err)
	}
	if _, err := os.Stat(GetLicensePath()); !os.IsNotExist(err) {
		t.Fatalf("expected no .lic file created for serial mode, got err=%v", err)
	}
	if memKV[serialKVKey] == "" {
		t.Fatal("expected serial record saved in k_v_table")
	}

	info := GetLicenseInfo()
	if !info.IsValid || info.Mode != "serial" || info.Edition != "trial" {
		t.Fatalf("unexpected LicenseInfo: %+v", info)
	}

	// 31 天后过期
	nowFunc = func() time.Time { return now.AddDate(0, 0, 31) }
	CheckLicenseValid()
	if LicenseCheckError() == nil {
		t.Fatal("expected error after trial expiration")
	}

	// 篡改 k_v_table 中的激活记录，HMAC 校验应拒绝
	nowFunc = func() time.Time { return now }
	memKV[serialKVKey] = `{"code":"` + serial + `","activated_day":9999,"last_seen_day":9999,"mac":"deadbeef"}`
	CheckLicenseValid()
	if LicenseCheckError() == nil {
		t.Fatal("expected error when activation record is tampered")
	}
}
