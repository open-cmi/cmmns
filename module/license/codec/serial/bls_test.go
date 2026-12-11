package serial

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cloudflare/circl/sign/bls"
	"github.com/open-cmi/cmmns/module/license/codec"
)

const (
	testProdAsset     uint8  = 1
	testProdXsnos     uint8  = 2
	testEditionTrial  uint8  = 1
	testEditionPro    uint8  = 2
	testModelStandard uint8  = 1
	testModelMini     uint8  = 2
	testModPar        uint16 = 1 << 0
	testModApr        uint16 = 1 << 1
)

type memStore struct {
	rec *ActRecord
}

func (s *memStore) Load() (*ActRecord, error) {
	if s.rec == nil {
		return nil, errors.New("not activated")
	}
	cp := *s.rec
	return &cp, nil
}

func (s *memStore) Save(rec *ActRecord) error {
	cp := *rec
	s.rec = &cp
	return nil
}

func dayFor(date string) uint16 {
	day, err := codec.DateToDay(date)
	if err != nil {
		panic(err)
	}
	return day
}

func TestIssueAndVerify(t *testing.T) {
	priv, pub, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	pubBytes, err := MarshalPublicKey(pub)
	if err != nil {
		t.Fatalf("MarshalPublicKey failed: %v", err)
	}
	pubKeys := map[uint8]*bls.PublicKey[bls.KeyG2SigG1]{1: pub}

	// 1. Trial（30 天，绑定机器码）
	trialPayload := &LicensePayload{
		Ver:       MakeVer(FormatVersionV2, 1),
		Prod:      testProdAsset,
		Edition:   testEditionTrial,
		Model:     testModelStandard,
		Modules:   testModPar | testModApr,
		ExpireDay: dayFor("2027-01-10"),
		Quota:     1001,
	}
	t0 := time.Now()
	trialCode, err := Issue(trialPayload, "MCODE-A1B2-C3D4", priv)
	signCost := time.Since(t0)
	if err != nil {
		t.Fatalf("Issue trial failed: %v", err)
	}

	t1 := time.Now()
	gotTrial, err := VerifyCode(trialCode, "MCODE-A1B2-C3D4", pubKeys)
	verifyCost := time.Since(t1)
	if err != nil {
		t.Fatalf("VerifyCode trial failed: %v", err)
	}
	if *gotTrial != *trialPayload {
		t.Fatalf("payload mismatch: got %+v, want %+v", gotTrial, trialPayload)
	}

	pureBase32Len := len(strings.ReplaceAll(trialCode, "-", ""))
	t.Logf("Trial 激活码: %s", trialCode)
	t.Logf("原始字节: %d B (Payload %d B + Sig %d B), 纯 Base32 字符: %d, 分组后总字符: %d, 公钥: %d B",
		PayloadLen+SigLen, PayloadLen, SigLen, pureBase32Len, len(trialCode), len(pubBytes))
	t.Logf("签发耗时: %v, 验签耗时: %v", signCost, verifyCost)

	// 2. Pro（永久使用 + 维保截止到 2027-12-11，绑定机器码）
	maintDay, err := codec.DateToDay("2027-12-11")
	if err != nil {
		t.Fatalf("DateToDay failed: %v", err)
	}
	proPayload := &LicensePayload{
		Ver:        MakeVer(FormatVersionV2, 1),
		Prod:       testProdXsnos,
		Edition:    testEditionPro,
		Model:      testModelMini,
		Modules:    testModPar | testModApr,
		ExpireDay:  0,
		MaintUntil: maintDay,
		Quota:      1002,
	}
	proCode, err := Issue(proPayload, "MCODE-PRO", priv)
	if err != nil {
		t.Fatalf("Issue pro failed: %v", err)
	}
	gotPro, err := VerifyCode(proCode, "MCODE-PRO", pubKeys)
	if err != nil {
		t.Fatalf("VerifyCode pro failed: %v", err)
	}
	if *gotPro != *proPayload {
		t.Fatalf("pro payload mismatch: got %+v, want %+v", gotPro, proPayload)
	}
	t.Logf("Pro 激活码: %s", proCode)
}

func TestCrockfordTolerance(t *testing.T) {
	priv, pub, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	pubKeys := map[uint8]*bls.PublicKey[bls.KeyG2SigG1]{1: pub}

	p := &LicensePayload{
		Ver:       MakeVer(FormatVersionV2, 1),
		Prod:      testProdAsset,
		Edition:   testEditionPro,
		Model:     testModelStandard,
		Modules:   testModPar,
		ExpireDay: dayFor("2100-01-01"),
		Quota:     42,
	}
	code, err := Issue(p, "M1", priv)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}

	// 小写 + 去掉连字符 + 将 1 替换为 i/l、0 替换为 o
	tolerant := strings.ToLower(strings.ReplaceAll(code, "-", ""))
	tolerant = strings.ReplaceAll(tolerant, "1", "i")
	tolerant = strings.ReplaceAll(tolerant, "0", "o")

	if _, err := VerifyCode(tolerant, "M1", pubKeys); err != nil {
		t.Fatalf("VerifyCode with Crockford tolerance failed: %v", err)
	}
}

func TestVerifyFailures(t *testing.T) {
	priv, pub, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	pubKeys := map[uint8]*bls.PublicKey[bls.KeyG2SigG1]{1: pub}

	p := &LicensePayload{
		Ver:       MakeVer(FormatVersionV2, 1),
		Prod:      testProdAsset,
		Edition:   testEditionPro,
		Model:     testModelStandard,
		Modules:   testModPar,
		ExpireDay: dayFor("2100-01-01"),
		Quota:     7,
	}
	code, err := Issue(p, "MCODE-1", priv)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}

	// 机器码不匹配
	if _, err := VerifyCode(code, "MCODE-2", pubKeys); !errors.Is(err, ErrSign) {
		t.Fatalf("expected ErrSign for wrong mcode, got %v", err)
	}

	// 单字符篡改（篡改签名区）
	tampered := []byte(code)
	if tampered[25] == 'A' {
		tampered[25] = 'B'
	} else {
		tampered[25] = 'A'
	}
	if _, err := VerifyCode(string(tampered), "MCODE-1", pubKeys); !errors.Is(err, ErrSign) {
		t.Fatalf("expected ErrSign for tampered code, got %v", err)
	}

	// 未知 kid
	if _, err := VerifyCode(code, "MCODE-1", map[uint8]*bls.PublicKey[bls.KeyG2SigG1]{2: pub}); !errors.Is(err, ErrSign) {
		t.Fatalf("expected ErrSign for unknown kid, got %v", err)
	}

	// 非法长度/格式
	if _, err := VerifyCode("ABCDE-12345", "MCODE-1", pubKeys); !errors.Is(err, ErrFormat) {
		t.Fatalf("expected ErrFormat for short code, got %v", err)
	}
}

func TestActivateAndCheck(t *testing.T) {
	priv, pub, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	pubKeys := map[uint8]*bls.PublicKey[bls.KeyG2SigG1]{1: pub}

	baseTime := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

	// 30 天试用
	p := &LicensePayload{
		Ver:       MakeVer(FormatVersionV2, 1),
		Prod:      testProdAsset,
		Edition:   testEditionTrial,
		Model:     testModelStandard,
		Modules:   testModPar,
		ExpireDay: dayNumber(baseTime.AddDate(0, 0, 30)),
		Quota:     99,
	}
	code, err := Issue(p, "M-TRIAL", priv)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}

	store := &memStore{}
	if _, err := Activate(code, "M-TRIAL", pubKeys, store, baseTime); err != nil {
		t.Fatalf("Activate failed: %v", err)
	}

	// 第 10 天：正常
	if _, err := Check("M-TRIAL", pubKeys, store, baseTime.AddDate(0, 0, 10)); err != nil {
		t.Fatalf("Check at day 10 failed: %v", err)
	}

	// 时钟回拨超过 1 天（回到第 5 天）：ErrClock
	if _, err := Check("M-TRIAL", pubKeys, store, baseTime.AddDate(0, 0, 5)); !errors.Is(err, ErrClock) {
		t.Fatalf("expected ErrClock, got %v", err)
	}

	// 到期日当天仍有效，次日过期。
	if _, err := Check("M-TRIAL", pubKeys, store, baseTime.AddDate(0, 0, 30)); err != nil {
		t.Fatalf("expected valid on expire day, got %v", err)
	}
	if _, err := Check("M-TRIAL", pubKeys, store, baseTime.AddDate(0, 0, 31)); !errors.Is(err, ErrExpired) {
		t.Fatalf("expected ErrExpired after expire day, got %v", err)
	}

	// Pro 永久授权 + 维保截止到 2027-12-11
	maintDay, err := codec.DateToDay("2027-12-11")
	if err != nil {
		t.Fatalf("DateToDay failed: %v", err)
	}
	perm := &LicensePayload{
		Ver:        MakeVer(FormatVersionV2, 1),
		Prod:       testProdAsset,
		Edition:    testEditionPro,
		Model:      testModelStandard,
		Modules:    testModPar | testModApr,
		ExpireDay:  0,
		MaintUntil: maintDay,
		Quota:      100,
	}
	permCode, err := Issue(perm, "M-PRO", priv)
	if err != nil {
		t.Fatalf("Issue perm failed: %v", err)
	}
	permStore := &memStore{}
	// 维保期内版本（2026-12-11 发布）：允许激活
	if _, err := Activate(permCode, "M-PRO", pubKeys, permStore, baseTime); err != nil {
		t.Fatalf("Activate perm failed: %v", err)
	}
	// 即使 10 年后（2036 年），运行发布日在维保期内的旧版本仍然有效
	if _, err := Check("M-PRO", pubKeys, permStore, baseTime.AddDate(10, 0, 0)); err != nil {
		t.Fatalf("Check perm after 10 years failed: %v", err)
	}
	// 如果升级到维保期后发布的新版本（2028-01-01），返回 ErrMaintExpired
	if err := CheckUpgradeMaintenance(perm, "2028-01-01"); !errors.Is(err, ErrMaintExpired) {
		t.Fatalf("expected ErrMaintExpired for newer release, got %v", err)
	}
}

func TestKeyMarshalRoundTrip(t *testing.T) {
	priv, pub, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	privBytes, err := MarshalPrivateKey(priv)
	if err != nil {
		t.Fatalf("MarshalPrivateKey failed: %v", err)
	}
	pubBytes, err := MarshalPublicKey(pub)
	if err != nil {
		t.Fatalf("MarshalPublicKey failed: %v", err)
	}

	priv2, err := UnmarshalPrivateKey(privBytes)
	if err != nil {
		t.Fatalf("UnmarshalPrivateKey failed: %v", err)
	}
	pub2, err := UnmarshalPublicKey(pubBytes)
	if err != nil {
		t.Fatalf("UnmarshalPublicKey failed: %v", err)
	}

	p := &LicensePayload{
		Ver:       MakeVer(FormatVersionV2, 1),
		Prod:      testProdAsset,
		Edition:   testEditionPro,
		Model:     testModelStandard,
		Modules:   testModPar,
		ExpireDay: dayFor("2100-01-01"),
		Quota:     5,
	}
	code, err := Issue(p, "M-RT", priv2)
	if err != nil {
		t.Fatalf("Issue with unmarshaled key failed: %v", err)
	}
	if _, err := VerifyCode(code, "M-RT", map[uint8]*bls.PublicKey[bls.KeyG2SigG1]{1: pub2}); err != nil {
		t.Fatalf("VerifyCode with unmarshaled key failed: %v", err)
	}
}

func TestNewSerialPayload(t *testing.T) {
	priv, pub, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	pubKeys := map[uint8]*bls.PublicKey[bls.KeyG2SigG1]{1: pub}

	// 1. 正常构造（永久 + 维保）+ 签发验签闭环
	p, err := NewSerialPayload(SerialPayloadParams{
		KID:        1,
		Prod:       testProdAsset,
		Edition:    testEditionPro,
		Model:      testModelStandard,
		Modules:    testModPar | testModApr,
		ExpireDay:  0,
		MaintUntil: "2027-12-11",
		Quota:      2048,
	})
	if err != nil {
		t.Fatalf("NewSerialPayload failed: %v", err)
	}
	if p.ExpireDay != 0 || p.Modules != (testModPar|testModApr) || p.KeyID() != 1 || p.Quota != 2048 {
		t.Fatalf("unexpected payload: %+v", p)
	}

	code, err := Issue(p, "MCODE-NEW", priv)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	got, err := VerifyCode(code, "MCODE-NEW", pubKeys)
	if err != nil {
		t.Fatalf("VerifyCode failed: %v", err)
	}
	if got.Prod != testProdAsset || got.Edition != testEditionPro || got.Model != testModelStandard || got.Quota != 2048 {
		t.Fatalf("unexpected decoded payload: %+v", got)
	}

	// 2. 协议层参数校验
	invalidCases := []SerialPayloadParams{
		{KID: 16, Prod: 1, Edition: 2, Model: 1},
		{KID: 1, Prod: 1, Edition: 2, Model: 1, MaintUntil: "2027/12/11"},
	}
	for i, tc := range invalidCases {
		if _, err := NewSerialPayload(tc); err == nil {
			t.Fatalf("case %d: expected error for invalid params %+v", i, tc)
		}
	}
}
