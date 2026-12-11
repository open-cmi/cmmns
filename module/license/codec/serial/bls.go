package serial

import (
	"crypto/rand"
	"time"

	"github.com/cloudflare/circl/sign/bls"
	"github.com/open-cmi/cmmns/module/license/codec"
)

const SigLen = 48

var (
	ErrFormat       = codec.ErrFormat
	ErrSign         = codec.ErrSign
	ErrExpired      = codec.ErrExpired
	ErrClock        = codec.ErrClock
	ErrMaintExpired = codec.ErrMaintExpired
)

var epoch = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

// ActRecord 保存本地激活记录。
type ActRecord struct {
	Code         string
	ActivatedDay uint16
	LastSeenDay  uint16
}

// Store 抽象本地激活记录的持久化接口。
type Store interface {
	Load() (*ActRecord, error)
	Save(*ActRecord) error
}

// GenerateKey 生成一对 BLS12-381 min-sig（KeyG2SigG1）密钥。
func GenerateKey() (*bls.PrivateKey[bls.KeyG2SigG1], *bls.PublicKey[bls.KeyG2SigG1], error) {
	ikm := make([]byte, 32)
	if _, err := rand.Read(ikm); err != nil {
		return nil, nil, err
	}
	priv, err := bls.KeyGen[bls.KeyG2SigG1](ikm, nil, nil)
	if err != nil {
		return nil, nil, err
	}
	return priv, priv.PublicKey(), nil
}

// MarshalPrivateKey 将私钥序列化为字节切片。
func MarshalPrivateKey(priv *bls.PrivateKey[bls.KeyG2SigG1]) ([]byte, error) {
	return priv.MarshalBinary()
}

// UnmarshalPrivateKey 从字节切片反序列化私钥。
func UnmarshalPrivateKey(data []byte) (*bls.PrivateKey[bls.KeyG2SigG1], error) {
	var priv bls.PrivateKey[bls.KeyG2SigG1]
	if err := priv.UnmarshalBinary(data); err != nil {
		return nil, err
	}
	return &priv, nil
}

// MarshalPublicKey 将公钥序列化为字节切片（96 字节）。
func MarshalPublicKey(pub *bls.PublicKey[bls.KeyG2SigG1]) ([]byte, error) {
	return pub.MarshalBinary()
}

// UnmarshalPublicKey 从字节切片反序列化公钥。
func UnmarshalPublicKey(data []byte) (*bls.PublicKey[bls.KeyG2SigG1], error) {
	var pub bls.PublicKey[bls.KeyG2SigG1]
	if err := pub.UnmarshalBinary(data); err != nil {
		return nil, err
	}
	return &pub, nil
}

// Issue 使用 BLS12-381 min-sig 签发 v2 激活码。
func Issue(p *LicensePayload, mcode string, priv *bls.PrivateKey[bls.KeyG2SigG1]) (string, error) {
	if p == nil || p.FormatVersion() != FormatVersionV2 {
		return "", ErrFormat
	}
	payload := p.Marshal()
	sig := bls.Sign(priv, signMsg(payload, mcode))
	if len(sig) != SigLen {
		return "", ErrSign
	}
	raw := make([]byte, 0, PayloadLen+SigLen)
	raw = append(raw, payload...)
	raw = append(raw, sig...)
	return EncodeCode(raw), nil
}

// VerifyCode 解码并验证激活码签名，不检查激活时间。
func VerifyCode(code, localMCode string, pubKeys map[uint8]*bls.PublicKey[bls.KeyG2SigG1]) (*LicensePayload, error) {
	raw, err := DecodeCode(code)
	if err != nil || len(raw) != PayloadLen+SigLen {
		return nil, ErrFormat
	}
	payloadBytes, sig := raw[:PayloadLen], raw[PayloadLen:]
	p, err := UnmarshalPayload(payloadBytes)
	if err != nil || p.FormatVersion() != FormatVersionV2 {
		return nil, ErrFormat
	}
	pub, ok := pubKeys[p.KeyID()]
	if !ok || pub == nil {
		return nil, ErrSign
	}
	if !bls.Verify(pub, signMsg(payloadBytes, localMCode), sig) {
		return nil, ErrSign
	}
	return p, nil
}

func dayNumber(t time.Time) uint16 {
	d := t.UTC().Sub(epoch)
	if d < 0 {
		return 0
	}
	return uint16(d / (24 * time.Hour))
}

// Activate 首次激活：验签、检查授权到期日并写入激活记录。
func Activate(code, localMCode string, pubKeys map[uint8]*bls.PublicKey[bls.KeyG2SigG1], store Store, now time.Time) (*LicensePayload, error) {
	p, err := VerifyCode(code, localMCode, pubKeys)
	if err != nil {
		return nil, err
	}
	if p.ExpireDay > 0 && dayNumber(now) > p.ExpireDay {
		return nil, ErrExpired
	}
	today := dayNumber(now)
	if err := store.Save(&ActRecord{
		Code:         code,
		ActivatedDay: today,
		LastSeenDay:  today,
	}); err != nil {
		return nil, err
	}
	return p, nil
}

// Check 启动或定时检查：每次重新验签、检查授权到期日和时钟回拨。
func Check(localMCode string, pubKeys map[uint8]*bls.PublicKey[bls.KeyG2SigG1], store Store, now time.Time) (*LicensePayload, error) {
	rec, err := store.Load()
	if err != nil {
		return nil, err
	}
	p, err := VerifyCode(rec.Code, localMCode, pubKeys)
	if err != nil {
		return nil, err
	}
	today := dayNumber(now)
	if today+1 < rec.LastSeenDay {
		return nil, ErrClock
	}
	if p.ExpireDay > 0 && today > p.ExpireDay {
		return nil, ErrExpired
	}
	if today > rec.LastSeenDay {
		rec.LastSeenDay = today
		if err := store.Save(rec); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// CheckUpgradeMaintenance checks whether the target release date is covered by
// the maintenance period in a verified serial payload.
func CheckUpgradeMaintenance(p *LicensePayload, targetReleaseDate string) error {
	if p == nil {
		return codec.ErrFormat
	}
	return codec.CheckMaintenance(targetReleaseDate, codec.DayToDate(p.MaintUntil))
}
