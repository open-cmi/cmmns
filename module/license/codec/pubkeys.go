package codec

import (
	"crypto/ed25519"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"
	"sync"

	"github.com/cloudflare/circl/sign/bls"
)

//go:embed pubkeys
var pubKeysFS embed.FS

var (
	ed25519PubOnce sync.Once
	ed25519PubMap  map[uint8]ed25519.PublicKey
	ed25519PubErr  error

	blsPubOnce sync.Once
	blsPubMap  map[uint8]*bls.PublicKey[bls.KeyG2SigG1]
	blsPubErr  error
)

// loadPEMMapFromFS 从 fsys 的指定目录读取所有 <kid>.pem 文件，返回 kid -> PEM 内容映射表。
func loadPEMMapFromFS(fsys fs.FS, dir string) (map[uint8]string, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return map[uint8]string{}, nil
		}
		return nil, err
	}
	out := make(map[uint8]string, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".pem") {
			continue
		}
		base := name[:len(name)-4]
		kid, err := strconv.ParseUint(base, 10, 8)
		if err != nil || kid > 15 {
			return nil, fmt.Errorf("invalid public key filename %q: expected <kid>.pem with kid 0..15", name)
		}
		data, err := fs.ReadFile(fsys, path.Join(dir, name))
		if err != nil {
			return nil, err
		}
		out[uint8(kid)] = string(data)
	}
	return out, nil
}

// ParseEd25519PublicKeyMap 解析 kid -> Ed25519 公钥 PEM 映射表（空字符串条目会被跳过）。
func ParseEd25519PublicKeyMap(pems map[uint8]string) (map[uint8]ed25519.PublicKey, error) {
	out := make(map[uint8]ed25519.PublicKey, len(pems))
	for kid, pemStr := range pems {
		if strings.TrimSpace(pemStr) == "" {
			continue
		}
		pub, err := ParseEd25519PublicKeyPEM([]byte(pemStr))
		if err != nil {
			return nil, err
		}
		out[kid] = pub
	}
	return out, nil
}

// ParseBLSPublicKeyMap 解析 kid -> BLS12-381 公钥 PEM 映射表（空字符串条目会被跳过）。
func ParseBLSPublicKeyMap(pems map[uint8]string) (map[uint8]*bls.PublicKey[bls.KeyG2SigG1], error) {
	out := make(map[uint8]*bls.PublicKey[bls.KeyG2SigG1], len(pems))
	for kid, pemStr := range pems {
		if strings.TrimSpace(pemStr) == "" {
			continue
		}
		pub, err := ParseBLSPublicKeyPEM([]byte(pemStr))
		if err != nil {
			return nil, err
		}
		out[kid] = pub
	}
	return out, nil
}

// Ed25519PublicKeys 返回内置的 Ed25519 公钥映射表（带缓存）。
func Ed25519PublicKeys() (map[uint8]ed25519.PublicKey, error) {
	ed25519PubOnce.Do(func() {
		pems, err := loadPEMMapFromFS(pubKeysFS, "pubkeys/ed25519")
		if err != nil {
			ed25519PubErr = err
			return
		}
		ed25519PubMap, ed25519PubErr = ParseEd25519PublicKeyMap(pems)
	})
	return ed25519PubMap, ed25519PubErr
}

// BLSPublicKeys 返回内置的 BLS12-381 公钥映射表（带缓存）。
func BLSPublicKeys() (map[uint8]*bls.PublicKey[bls.KeyG2SigG1], error) {
	blsPubOnce.Do(func() {
		pems, err := loadPEMMapFromFS(pubKeysFS, "pubkeys/bls")
		if err != nil {
			blsPubErr = err
			return
		}
		blsPubMap, blsPubErr = ParseBLSPublicKeyMap(pems)
	})
	return blsPubMap, blsPubErr
}
