package license

import (
	"crypto/ed25519"
	"errors"
	"io/fs"
	"sync"

	"github.com/cloudflare/circl/sign/bls"
	"github.com/open-cmi/cmmns/module/license/codec"
	"github.com/open-cmi/cmmns/module/license/codec/licfile"
	"github.com/open-cmi/cmmns/module/license/codec/serial"
)

var ErrPublicKeysNotConfigured = errors.New("license public keys not configured")

// VerifiedLicense 是 cmmns 基础验签通过后传递给上层业务校验的通用信息。
type VerifiedLicense struct {
	Mode   string                      // "file" / "serial"
	File   *licfile.FileLicensePayload // Mode == "file" 时非空
	Serial *serial.LicensePayload      // Mode == "serial" 时非空
	MCode  string
}

// BusinessValidator 由上层业务注册，用于校验产品名、型号硬件限制、模块权限等。
type BusinessValidator func(lic *VerifiedLicense) error

// SerialFormatter 由上层业务注册，用于将序列号里的数字枚举翻译为展示字段。
type SerialFormatter func(p *serial.LicensePayload, info *LicenseInfo)

var (
	hookMu          sync.RWMutex
	validators      []BusinessValidator
	serialFormatter SerialFormatter
	ed25519PubKeys  map[uint8]ed25519.PublicKey
	blsPubKeys      map[uint8]*bls.PublicKey[bls.KeyG2SigG1]
)

// RegisterEd25519PublicKeys 注册产品侧的 Ed25519 公钥映射表（kid -> 公钥）。
func RegisterEd25519PublicKeys(keys map[uint8]ed25519.PublicKey) {
	cp := make(map[uint8]ed25519.PublicKey, len(keys))
	for k, v := range keys {
		cp[k] = v
	}
	hookMu.Lock()
	ed25519PubKeys = cp
	hookMu.Unlock()
}

// RegisterBLSPublicKeys 注册产品侧的 BLS12-381 公钥映射表（kid -> 公钥）。
func RegisterBLSPublicKeys(keys map[uint8]*bls.PublicKey[bls.KeyG2SigG1]) {
	cp := make(map[uint8]*bls.PublicKey[bls.KeyG2SigG1], len(keys))
	for k, v := range keys {
		cp[k] = v
	}
	hookMu.Lock()
	blsPubKeys = cp
	hookMu.Unlock()
}

// RegisterPublicKeysFS 从产品侧提供的 fs.FS（如 embed.FS）加载并注册 Ed25519 和 BLS 公钥。
// 对应目录传空字符串表示不注册该类型。
func RegisterPublicKeysFS(fsys fs.FS, ed25519Dir, blsDir string) error {
	if ed25519Dir != "" {
		keys, err := codec.LoadEd25519PublicKeysFromFS(fsys, ed25519Dir)
		if err != nil {
			return err
		}
		RegisterEd25519PublicKeys(keys)
	}
	if blsDir != "" {
		keys, err := codec.LoadBLSPublicKeysFromFS(fsys, blsDir)
		if err != nil {
			return err
		}
		RegisterBLSPublicKeys(keys)
	}
	return nil
}

func registeredEd25519PublicKeys() (map[uint8]ed25519.PublicKey, error) {
	hookMu.RLock()
	keys := ed25519PubKeys
	hookMu.RUnlock()
	if len(keys) == 0 {
		return nil, ErrPublicKeysNotConfigured
	}
	return keys, nil
}

func registeredBLSPublicKeys() (map[uint8]*bls.PublicKey[bls.KeyG2SigG1], error) {
	hookMu.RLock()
	keys := blsPubKeys
	hookMu.RUnlock()
	if len(keys) == 0 {
		return nil, ErrPublicKeysNotConfigured
	}
	return keys, nil
}

// RegisterValidator 注册上层业务校验回调。
func RegisterValidator(fn BusinessValidator) {
	if fn == nil {
		return
	}
	hookMu.Lock()
	validators = append(validators, fn)
	hookMu.Unlock()
}

// RegisterSerialFormatter 注册序列号展示信息格式化回调。
func RegisterSerialFormatter(fn SerialFormatter) {
	hookMu.Lock()
	serialFormatter = fn
	hookMu.Unlock()
}

func runValidators(lic *VerifiedLicense) error {
	hookMu.RLock()
	fns := append([]BusinessValidator(nil), validators...)
	hookMu.RUnlock()

	for _, fn := range fns {
		if err := fn(lic); err != nil {
			return err
		}
	}
	return nil
}

func formatSerialInfo(p *serial.LicensePayload, info *LicenseInfo) {
	hookMu.RLock()
	fn := serialFormatter
	hookMu.RUnlock()

	if fn != nil {
		fn(p, info)
	}
}
