package serial

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/open-cmi/cmmns/module/license/codec"
)

const (
	FormatVersionV2   uint8  = 2
	PayloadLen               = 12
	DurationPermanent uint16 = 0xFFFF
)

// LicensePayload 为固定 12 字节的大端序紧凑二进制负载（不含业务语义）。
type LicensePayload struct {
	Ver        uint8  // 高 4 位：格式版本（2），低 4 位：密钥编号 kid（0..15）
	Prod       uint8  // 产品编号（业务层自定义）
	Edition    uint8  // 版本编号（业务层自定义）
	Model      uint8  // 型号编号（业务层自定义）
	Modules    uint16 // 模块位掩码（业务层自定义）
	Duration   uint16 // 自激活起有效天数，0xFFFF 表示永久
	MaintUntil uint16 // 维保截止日：自 2020-01-01 起的天数，0 表示无限制
	Quota      uint16 // 0 表示不限制，正数表示授权上限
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
	binary.BigEndian.PutUint16(b[10:], p.Quota)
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
		Quota:      binary.BigEndian.Uint16(b[10:]),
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

// SerialPayloadParams 为构造 BLS 序列号 LicensePayload 的协议参数。
type SerialPayloadParams struct {
	KID          uint8  // 密钥编号（0..15）
	Prod         uint8  // 产品编号（业务层定义）
	Edition      uint8  // 版本编号（业务层定义）
	Model        uint8  // 型号编号（业务层定义）
	Modules      uint16 // 模块位掩码（业务层定义）
	DurationDays uint16 // 0 表示永久（自动转为 DurationPermanent），>0 表示自激活起有效天数
	MaintUntil   string // "YYYY-MM-DD"，空表示无维保限制
	Quota        uint16 // 0 表示不限制
}

// NewSerialPayload 校验协议参数并构造 12 字节序列号 LicensePayload。
func NewSerialPayload(p SerialPayloadParams) (*LicensePayload, error) {
	if p.KID > 15 {
		return nil, fmt.Errorf("invalid kid %d: must be 0..15", p.KID)
	}
	maintDay, err := codec.DateToDay(p.MaintUntil)
	if err != nil {
		return nil, err
	}
	duration := p.DurationDays
	if duration == 0 {
		duration = DurationPermanent
	}

	return &LicensePayload{
		Ver:        MakeVer(FormatVersionV2, p.KID),
		Prod:       p.Prod,
		Edition:    p.Edition,
		Model:      p.Model,
		Modules:    p.Modules,
		Duration:   duration,
		MaintUntil: maintDay,
		Quota:      p.Quota,
	}, nil
}
