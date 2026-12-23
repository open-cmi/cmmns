package license

import (
	"crypto/ed25519"
	"io/fs"

	"github.com/cloudflare/circl/sign/bls"
	"github.com/eyas-labs/lickit"
)

var ErrPublicKeysNotConfigured = lickit.ErrPublicKeysNotConfigured

// VerifiedLicense 是 cmmns 基础验签通过后传递给上层业务校验的通用信息。
type VerifiedLicense = lickit.VerifiedLicense

// BusinessValidator 由上层业务注册，用于校验产品名、型号硬件限制、模块权限等。
type BusinessValidator = lickit.BusinessValidator

// SerialFormatter 由上层业务注册，用于将序列号里的数字枚举翻译为展示字段。
type SerialFormatter = lickit.SerialFormatter

// RegisterEd25519PublicKeys 注册产品侧的 Ed25519 公钥映射表（kid -> 公钥）。
func RegisterEd25519PublicKeys(keys map[uint8]ed25519.PublicKey) {
	defaultManager.RegisterEd25519PublicKeys(keys)
}

// RegisterBLSPublicKeys 注册产品侧的 BLS12-381 公钥映射表（kid -> 公钥）。
func RegisterBLSPublicKeys(keys map[uint8]*bls.PublicKey[bls.KeyG2SigG1]) {
	defaultManager.RegisterBLSPublicKeys(keys)
}

// RegisterPublicKeysFS 从产品侧提供的 fs.FS（如 embed.FS）加载并注册 Ed25519 和 BLS 公钥。
// 对应目录传空字符串表示不注册该类型。
func RegisterPublicKeysFS(fsys fs.FS, ed25519Dir, blsDir string) error {
	return defaultManager.RegisterPublicKeysFS(fsys, ed25519Dir, blsDir)
}

// RegisterValidator 注册上层业务校验回调。
func RegisterValidator(fn BusinessValidator) {
	defaultManager.RegisterValidator(fn)
}

// RegisterSerialFormatter 注册序列号展示信息格式化回调。
func RegisterSerialFormatter(fn SerialFormatter) {
	defaultManager.RegisterSerialFormatter(fn)
}
