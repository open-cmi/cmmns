package codec

import (
	"crypto/ed25519"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestIssueAndVerifyFileLicense(t *testing.T) {
	pub, priv, err := GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}
	pubKeys := map[uint8]ed25519.PublicKey{1: pub}
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)

	// 1. Pro 永久使用 + 维保截止到 2027-12-11
	pro := &FileLicensePayload{
		LicenseID:   "lic-20261211-0001",
		Prod:        "asset",
		SoftVersion: "2.1.x",
		Edition:     "pro",
		Model:       "standard",
		Customer:    "Example Corp",
		Modules:     []string{"par", "apr"},
		MCode:       "MCODE-FILE-01",
		IssuedAt:    now.Unix(),
		ExpireAt:    0, // 永久使用
		MaintUntil:  "2027-12-11",
	}

	licText, err := IssueFileLicense(1, pro, priv)
	if err != nil {
		t.Fatalf("IssueFileLicense failed: %v", err)
	}
	t.Logf("生成的 Ed25519 License 文件内容:\n%s", licText)

	// 维保期内版本（2026-12-11），即使当前时间是 10 年后也允许运行
	got, err := VerifyFileLicense(licText, "MCODE-FILE-01", "2026-12-11", now.AddDate(10, 0, 0), pubKeys)
	if err != nil {
		t.Fatalf("VerifyFileLicense failed: %v", err)
	}
	if got.LicenseID != pro.LicenseID || got.Customer != pro.Customer {
		t.Fatalf("decoded payload mismatch: %+v", got)
	}

	// 维保期外新版本（2028-01-01），拒绝升级
	if _, err := VerifyFileLicense(licText, "MCODE-FILE-01", "2028-01-01", now.AddDate(2, 0, 0), pubKeys); !errors.Is(err, ErrMaintExpired) {
		t.Fatalf("expected ErrMaintExpired, got %v", err)
	}

	// 机器码不匹配
	if _, err := VerifyFileLicense(licText, "MCODE-OTHER", "2026-12-11", now, pubKeys); !errors.Is(err, ErrSign) {
		t.Fatalf("expected ErrSign for mcode mismatch, got %v", err)
	}

	// 2. Trial 试用版过期校验
	trial := &FileLicensePayload{
		LicenseID: "lic-20261211-0002",
		Prod:      "xsnos",
		Edition:   "trial",
		Model:     "mini",
		Modules:   []string{"par"},
		MCode:     "MCODE-TRIAL",
		IssuedAt:  now.Unix(),
		ExpireAt:  now.AddDate(0, 1, 0).Unix(),
	}
	trialText, err := IssueFileLicense(1, trial, priv)
	if err != nil {
		t.Fatalf("IssueFileLicense trial failed: %v", err)
	}
	if _, err := VerifyFileLicense(trialText, "MCODE-TRIAL", "2026-12-11", now.AddDate(0, 2, 0), pubKeys); !errors.Is(err, ErrExpired) {
		t.Fatalf("expected ErrExpired for trial, got %v", err)
	}
}

func TestFileLicenseTamperAndUnknownKid(t *testing.T) {
	pub, priv, err := GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}
	pubKeys := map[uint8]ed25519.PublicKey{1: pub}
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)

	p := &FileLicensePayload{
		LicenseID: "lic-tamper",
		Prod:      "asset",
		Edition:   "pro",
		Model:     "standard",
		Modules:   []string{"par"},
		IssuedAt:  now.Unix(),
	}
	licText, err := IssueFileLicense(1, p, priv)
	if err != nil {
		t.Fatalf("IssueFileLicense failed: %v", err)
	}

	// 篡改 kid
	tamperedKid := strings.Replace(licText, "v2.1.", "v2.2.", 1)
	if _, err := VerifyFileLicense(tamperedKid, "", "2026-12-11", now, map[uint8]ed25519.PublicKey{1: pub, 2: pub}); !errors.Is(err, ErrSign) {
		t.Fatalf("expected ErrSign for tampered kid, got %v", err)
	}

	// 未知 kid
	if _, err := VerifyFileLicense(licText, "", "2026-12-11", now, map[uint8]ed25519.PublicKey{2: pub}); !errors.Is(err, ErrSign) {
		t.Fatalf("expected ErrSign for unknown kid, got %v", err)
	}

	// 篡改 payload
	lines := strings.Split(strings.TrimSpace(licText), "\n")
	parts := strings.Split(lines[1], ".")
	parts[2] = "A" + parts[2][1:]
	tamperedPayload := strings.Join(parts, ".")
	if _, err := VerifyFileLicense(tamperedPayload, "", "2026-12-11", now, pubKeys); !errors.Is(err, ErrSign) {
		t.Fatalf("expected ErrSign for tampered payload, got %v", err)
	}
}

func TestKeyFilesRoundTrip(t *testing.T) {
	dir := t.TempDir()

	// Ed25519 密钥文件往返
	edPub, edPriv, err := GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}
	edPath := filepath.Join(dir, "ed25519_v2_1.pem")
	if err := SaveEd25519PrivateKeyFile(edPath, edPriv); err != nil {
		t.Fatalf("SaveEd25519PrivateKeyFile failed: %v", err)
	}
	edPriv2, err := LoadEd25519PrivateKeyFile(edPath)
	if err != nil {
		t.Fatalf("LoadEd25519PrivateKeyFile failed: %v", err)
	}
	edPubPEM, err := MarshalEd25519PublicKeyPEM(edPub)
	if err != nil {
		t.Fatalf("MarshalEd25519PublicKeyPEM failed: %v", err)
	}
	edPub2, err := ParseEd25519PublicKeyPEM(edPubPEM)
	if err != nil {
		t.Fatalf("ParseEd25519PublicKeyPEM failed: %v", err)
	}
	if !edPriv2.Equal(edPriv) || !edPub2.Equal(edPub) {
		t.Fatal("ed25519 key round-trip mismatch")
	}

	// BLS 密钥文件往返
	blsPriv, blsPub, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	blsPath := filepath.Join(dir, "bls_v2_1.pem")
	if err := SaveBLSPrivateKeyFile(blsPath, blsPriv); err != nil {
		t.Fatalf("SaveBLSPrivateKeyFile failed: %v", err)
	}
	blsPriv2, err := LoadBLSPrivateKeyFile(blsPath)
	if err != nil {
		t.Fatalf("LoadBLSPrivateKeyFile failed: %v", err)
	}
	if !blsPriv2.PublicKey().Equal(blsPub) {
		t.Fatal("bls key round-trip mismatch")
	}
}

func TestParsePublicKeyMaps(t *testing.T) {
	if m, err := Ed25519PublicKeys(); err != nil || m == nil {
		t.Fatalf("Ed25519PublicKeys failed: %v", err)
	}
	if m, err := BLSPublicKeys(); err != nil || m == nil {
		t.Fatalf("BLSPublicKeys failed: %v", err)
	}

	edPub, _, err := GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}
	edPEM, err := MarshalEd25519PublicKeyPEM(edPub)
	if err != nil {
		t.Fatalf("MarshalEd25519PublicKeyPEM failed: %v", err)
	}
	edMap, err := ParseEd25519PublicKeyMap(map[uint8]string{1: string(edPEM), 2: ""})
	if err != nil || len(edMap) != 1 || !edMap[1].Equal(edPub) {
		t.Fatalf("ParseEd25519PublicKeyMap failed: err=%v, map=%v", err, edMap)
	}

	_, blsPub, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	blsPEM, err := MarshalBLSPublicKeyPEM(blsPub)
	if err != nil {
		t.Fatalf("MarshalBLSPublicKeyPEM failed: %v", err)
	}
	blsMap, err := ParseBLSPublicKeyMap(map[uint8]string{1: string(blsPEM), 2: ""})
	if err != nil || len(blsMap) != 1 || !blsMap[1].Equal(blsPub) {
		t.Fatalf("ParseBLSPublicKeyMap failed: err=%v, map=%v", err, blsMap)
	}
}

func TestLoadPEMMapFromFS(t *testing.T) {
	edPub1, _, err := GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}
	edPEM1, err := MarshalEd25519PublicKeyPEM(edPub1)
	if err != nil {
		t.Fatalf("MarshalEd25519PublicKeyPEM failed: %v", err)
	}
	edPub2, _, err := GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}
	edPEM2, err := MarshalEd25519PublicKeyPEM(edPub2)
	if err != nil {
		t.Fatalf("MarshalEd25519PublicKeyPEM failed: %v", err)
	}

	_, blsPub1, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	blsPEM1, err := MarshalBLSPublicKeyPEM(blsPub1)
	if err != nil {
		t.Fatalf("MarshalBLSPublicKeyPEM failed: %v", err)
	}

	fsys := fstest.MapFS{
		"pubkeys/ed25519/1.pem":     &fstest.MapFile{Data: edPEM1},
		"pubkeys/ed25519/2.pem":     &fstest.MapFile{Data: edPEM2},
		"pubkeys/ed25519/README.md": &fstest.MapFile{Data: []byte("ignored")},
		"pubkeys/bls/1.pem":         &fstest.MapFile{Data: blsPEM1},
	}

	edPEMs, err := loadPEMMapFromFS(fsys, "pubkeys/ed25519")
	if err != nil {
		t.Fatalf("loadPEMMapFromFS ed25519 failed: %v", err)
	}
	edMap, err := ParseEd25519PublicKeyMap(edPEMs)
	if err != nil || len(edMap) != 2 || !edMap[1].Equal(edPub1) || !edMap[2].Equal(edPub2) {
		t.Fatalf("ParseEd25519PublicKeyMap failed: err=%v, map=%v", err, edMap)
	}

	blsPEMs, err := loadPEMMapFromFS(fsys, "pubkeys/bls")
	if err != nil {
		t.Fatalf("loadPEMMapFromFS bls failed: %v", err)
	}
	blsMap, err := ParseBLSPublicKeyMap(blsPEMs)
	if err != nil || len(blsMap) != 1 || !blsMap[1].Equal(blsPub1) {
		t.Fatalf("ParseBLSPublicKeyMap failed: err=%v, map=%v", err, blsMap)
	}

	emptyMap, err := loadPEMMapFromFS(fsys, "pubkeys/missing")
	if err != nil || len(emptyMap) != 0 {
		t.Fatalf("expected empty map for missing dir, got err=%v, map=%v", err, emptyMap)
	}

	for _, badName := range []string{"16.pem", "bad.pem"} {
		badFS := fstest.MapFS{
			"pubkeys/ed25519/" + badName: &fstest.MapFile{Data: edPEM1},
		}
		if _, err := loadPEMMapFromFS(badFS, "pubkeys/ed25519"); err == nil {
			t.Fatalf("expected error for invalid filename %q", badName)
		}
	}
}
