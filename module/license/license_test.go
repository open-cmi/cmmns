package license

import (
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/cloudflare/circl/sign/bls"
	"github.com/open-cmi/cmmns/module/license/codec"
	"github.com/open-cmi/cmmns/module/license/codec/licfile"
	"github.com/open-cmi/cmmns/module/license/codec/serial"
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

	content, err := licfile.IssueFileLicense(1, &licfile.FileLicensePayload{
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

	// 日常授权检查不受维保截止日影响；升级检查按目标版本日期判断。
	getReleaseDate = func() string { return "2028-01-01" }
	CheckLicenseValid()
	if LicenseCheckError() != nil {
		t.Fatalf("routine license check should ignore maint_until: %v", LicenseCheckError())
	}
	if err := CheckLicenseUpgrade("2028-01-01"); !errors.Is(err, licfile.ErrMaintExpired) {
		t.Fatalf("expected upgrade check to reject release after maint_until, got %v", err)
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

	priv, pub, err := serial.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	getBLSPubKeys = func() (map[uint8]*bls.PublicKey[bls.KeyG2SigG1], error) {
		return map[uint8]*bls.PublicKey[bls.KeyG2SigG1]{1: pub}, nil
	}

	// 业务层自定义枚举示例
	const (
		prodAsset     uint8  = 1
		editionTrial  uint8  = 1
		modelStandard uint8  = 1
		modPar        uint16 = 1 << 0
		modApr        uint16 = 1 << 1
	)

	expireDay, err := codec.DateToDay(now.AddDate(0, 0, 30).UTC().Format("2006-01-02"))
	if err != nil {
		t.Fatalf("DateToDay failed: %v", err)
	}
	serial, err := serial.Issue(&serial.LicensePayload{
		Ver:       serial.MakeVer(serial.FormatVersionV2, 1),
		Prod:      prodAsset,
		Edition:   editionTrial,
		Model:     modelStandard,
		Modules:   modPar | modApr,
		ExpireDay: expireDay,
		Quota:     88,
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
	if !info.IsValid || info.Mode != "serial" || info.Edition != "1" {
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

func TestBusinessValidatorAndFormatter(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	setupTestEnv(t, "MCODE-HOOK-01", "2026-12-11", now)

	hookMu.Lock()
	origValidators := validators
	origFormatter := serialFormatter
	validators = nil
	serialFormatter = nil
	hookMu.Unlock()
	t.Cleanup(func() {
		hookMu.Lock()
		validators = origValidators
		serialFormatter = origFormatter
		hookMu.Unlock()
	})

	RegisterValidator(func(lic *VerifiedLicense) error {
		if lic.Mode == "file" && lic.File.Prod != "asset" {
			return os.ErrPermission
		}
		if lic.Mode == "serial" && lic.Serial.Prod != 1 {
			return os.ErrPermission
		}
		return nil
	})
	RegisterSerialFormatter(func(p *serial.LicensePayload, info *LicenseInfo) {
		if p.Prod == 1 {
			info.Prod = "asset"
		}
		if p.Edition == 2 {
			info.Edition = "pro"
		}
	})

	// 1. 文件模式被业务回调拦截
	pub, priv, err := codec.GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}
	getEd25519PubKeys = func() (map[uint8]ed25519.PublicKey, error) {
		return map[uint8]ed25519.PublicKey{1: pub}, nil
	}
	badFile, err := licfile.IssueFileLicense(1, &licfile.FileLicensePayload{
		LicenseID: "lic-bad-prod",
		Prod:      "other-prod",
		Edition:   "pro",
		Model:     "standard",
		Modules:   []string{"par"},
		MCode:     "MCODE-HOOK-01",
		IssuedAt:  now.Unix(),
	}, priv)
	if err != nil {
		t.Fatalf("IssueFileLicense failed: %v", err)
	}
	if err := VerifyLicenseContent(badFile); err == nil {
		t.Fatal("expected business validator to reject mismatched product")
	}

	// 2. 序列号模式被业务回调拦截 + 正常通过后由 formatter 翻译展示字段
	blsPriv, blsPub, err := serial.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	getBLSPubKeys = func() (map[uint8]*bls.PublicKey[bls.KeyG2SigG1], error) {
		return map[uint8]*bls.PublicKey[bls.KeyG2SigG1]{1: blsPub}, nil
	}
	badSerial, err := serial.Issue(&serial.LicensePayload{
		Ver:       serial.MakeVer(serial.FormatVersionV2, 1),
		Prod:      9,
		Edition:   2,
		Model:     1,
		ExpireDay: 0,
		Quota:     1,
	}, "MCODE-HOOK-01", blsPriv)
	if err != nil {
		t.Fatalf("Issue badSerial failed: %v", err)
	}
	if err := SetProductSerial(badSerial, "asset"); err == nil {
		t.Fatal("expected business validator to reject serial with prod=9")
	}

	goodSerial, err := serial.Issue(&serial.LicensePayload{
		Ver:       serial.MakeVer(serial.FormatVersionV2, 1),
		Prod:      1,
		Edition:   2,
		Model:     1,
		ExpireDay: 0,
		Quota:     2,
	}, "MCODE-HOOK-01", blsPriv)
	if err != nil {
		t.Fatalf("Issue goodSerial failed: %v", err)
	}
	if err := SetProductSerial(goodSerial, "asset"); err != nil {
		t.Fatalf("SetProductSerial failed: %v", err)
	}
	info := GetLicenseInfo()
	if !info.IsValid || info.Prod != "asset" || info.Edition != "pro" {
		t.Fatalf("expected formatted LicenseInfo, got %+v", info)
	}
}

func TestRegisterPublicKeysFSAndUnconfigured(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	setupTestEnv(t, "MCODE-REG-01", "2026-12-11", now)

	hookMu.Lock()
	origEd := ed25519PubKeys
	origBLS := blsPubKeys
	ed25519PubKeys = nil
	blsPubKeys = nil
	hookMu.Unlock()
	t.Cleanup(func() {
		hookMu.Lock()
		ed25519PubKeys = origEd
		blsPubKeys = origBLS
		hookMu.Unlock()
	})

	// 1. 未配置公钥时明确返回 ErrPublicKeysNotConfigured
	if err := VerifyLicenseContent("dummy"); !errors.Is(err, ErrPublicKeysNotConfigured) {
		t.Fatalf("expected ErrPublicKeysNotConfigured, got %v", err)
	}
	if err := SetProductSerial("dummy", "asset"); !errors.Is(err, ErrPublicKeysNotConfigured) {
		t.Fatalf("expected ErrPublicKeysNotConfigured, got %v", err)
	}

	// 2. 通过产品侧 fs.FS 注册后，文件与序列号均可正常验签
	edPub, edPriv, err := codec.GenerateEd25519Key()
	if err != nil {
		t.Fatalf("GenerateEd25519Key failed: %v", err)
	}
	edPEM, err := codec.MarshalEd25519PublicKeyPEM(edPub)
	if err != nil {
		t.Fatalf("MarshalEd25519PublicKeyPEM failed: %v", err)
	}
	blsPriv, blsPub, err := serial.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	blsPEM, err := codec.MarshalBLSPublicKeyPEM(blsPub)
	if err != nil {
		t.Fatalf("MarshalBLSPublicKeyPEM failed: %v", err)
	}

	productFS := fstest.MapFS{
		"pubkeys/ed25519/1.pem": &fstest.MapFile{Data: edPEM},
		"pubkeys/bls/1.pem":     &fstest.MapFile{Data: blsPEM},
	}
	if err := RegisterPublicKeysFS(productFS, "pubkeys/ed25519", "pubkeys/bls"); err != nil {
		t.Fatalf("RegisterPublicKeysFS failed: %v", err)
	}

	licText, err := licfile.IssueFileLicense(1, &licfile.FileLicensePayload{
		LicenseID: "lic-reg-1",
		Prod:      "asset",
		Edition:   "pro",
		Model:     "standard",
		Modules:   []string{"par"},
		MCode:     "MCODE-REG-01",
		IssuedAt:  now.Unix(),
	}, edPriv)
	if err != nil {
		t.Fatalf("IssueFileLicense failed: %v", err)
	}
	if err := VerifyLicenseContent(licText); err != nil {
		t.Fatalf("VerifyLicenseContent after RegisterPublicKeysFS failed: %v", err)
	}

	serial, err := serial.Issue(&serial.LicensePayload{
		Ver:       serial.MakeVer(serial.FormatVersionV2, 1),
		Prod:      1,
		Edition:   2,
		Model:     1,
		ExpireDay: 0,
		Quota:     1,
	}, "MCODE-REG-01", blsPriv)
	if err != nil {
		t.Fatalf("Issue serial failed: %v", err)
	}
	if err := SetProductSerial(serial, "asset"); err != nil {
		t.Fatalf("SetProductSerial after RegisterPublicKeysFS failed: %v", err)
	}
}
