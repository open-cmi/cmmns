package codec

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

const (
	FormatVersionV2   uint8  = 2
	PayloadLen               = 12
	DurationPermanent uint16 = 0xFFFF
)

// 产品、版本、型号、模块枚举示例
const (
	ProdAsset uint8 = 1
	ProdXsnos uint8 = 2

	EditionTrial uint8 = 1
	EditionPro   uint8 = 2

	ModelStandard uint8 = 1
	ModelMini     uint8 = 2

	ModPar uint16 = 1 << 0
	ModApr uint16 = 1 << 1
)

// LicensePayload 为固定 12 字节的大端序紧凑二进制负载（不含 Deadline）。
type LicensePayload struct {
	Ver        uint8  // 高 4 位：格式版本（2），低 4 位：密钥编号 kid（0..15）
	Prod       uint8  // 产品枚举
	Edition    uint8  // 版本枚举
	Model      uint8  // 型号枚举
	Modules    uint16 // 模块位掩码
	Duration   uint16 // 自激活起有效天数，0xFFFF 表示永久
	MaintUntil uint16 // 维保截止日：自 2020-01-01 起的天数，0 表示无限制
	Serial     uint16 // license 流水号
}

// MakeVer 将格式版本号与密钥编号打包为 1 字节。
func MakeVer(formatVer, kid uint8) uint8 {
	return (formatVer << 4) | (kid & 0x0F)
}

// FormatVersion 返回高 4 位的格式版本号。
func (p *LicensePayload) FormatVersion() uint8 {
	return p.Ver >> 4
}

// KeyID 返回低 4 位的密钥编号。
func (p *LicensePayload) KeyID() uint8 {
	return p.Ver & 0x0F
}

// Marshal 将 LicensePayload 序列化为固定 12 字节的大端序切片。
func (p *LicensePayload) Marshal() []byte {
	b := make([]byte, PayloadLen)
	b[0] = p.Ver
	b[1] = p.Prod
	b[2] = p.Edition
	b[3] = p.Model
	binary.BigEndian.PutUint16(b[4:], p.Modules)
	binary.BigEndian.PutUint16(b[6:], p.Duration)
	binary.BigEndian.PutUint16(b[8:], p.MaintUntil)
	binary.BigEndian.PutUint16(b[10:], p.Serial)
	return b
}

// UnmarshalPayload 从 12 字节切片反序列化出 LicensePayload。
func UnmarshalPayload(b []byte) (*LicensePayload, error) {
	if len(b) != PayloadLen {
		return nil, errors.New("invalid payload length")
	}
	return &LicensePayload{
		Ver:        b[0],
		Prod:       b[1],
		Edition:    b[2],
		Model:      b[3],
		Modules:    binary.BigEndian.Uint16(b[4:]),
		Duration:   binary.BigEndian.Uint16(b[6:]),
		MaintUntil: binary.BigEndian.Uint16(b[8:]),
		Serial:     binary.BigEndian.Uint16(b[10:]),
	}, nil
}

// signMsg 构造签发端与验证端共用的签名原文："flyover-lic-v2|" || payload || sha256(mcode)。
func signMsg(payload []byte, mcode string) []byte {
	h := sha256.Sum256([]byte(mcode))
	msg := make([]byte, 0, len("flyover-lic-v2|")+len(payload)+len(h))
	msg = append(msg, "flyover-lic-v2|"...)
	msg = append(msg, payload...)
	msg = append(msg, h[:]...)
	return msg
}
