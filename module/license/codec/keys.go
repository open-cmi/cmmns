package codec

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"

	"github.com/cloudflare/circl/sign/bls"
)

// GenerateEd25519Key 生成一对 Ed25519 密钥。
func GenerateEd25519Key() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	return ed25519.GenerateKey(rand.Reader)
}

// MarshalEd25519PrivateKeyPEM 将 Ed25519 私钥编码为 PKCS#8 PEM。
func MarshalEd25519PrivateKeyPEM(priv ed25519.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

// ParseEd25519PrivateKeyPEM 从 PKCS#8 PEM 解析 Ed25519 私钥。
func ParseEd25519PrivateKeyPEM(pemBytes []byte) (ed25519.PrivateKey, error) {
	blk, _ := pem.Decode(pemBytes)
	if blk == nil {
		return nil, errors.New("invalid ed25519 private key pem")
	}
	key, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	priv, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("not an ed25519 private key")
	}
	return priv, nil
}

// MarshalEd25519PublicKeyPEM 将 Ed25519 公钥编码为 PKIX PEM。
func MarshalEd25519PublicKeyPEM(pub ed25519.PublicKey) ([]byte, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), nil
}

// ParseEd25519PublicKeyPEM 从 PKIX PEM 解析 Ed25519 公钥。
func ParseEd25519PublicKeyPEM(pemBytes []byte) (ed25519.PublicKey, error) {
	blk, _ := pem.Decode(pemBytes)
	if blk == nil {
		return nil, errors.New("invalid ed25519 public key pem")
	}
	key, err := x509.ParsePKIXPublicKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	pub, ok := key.(ed25519.PublicKey)
	if !ok {
		return nil, errors.New("not an ed25519 public key")
	}
	return pub, nil
}

// SaveEd25519PrivateKeyFile 将 Ed25519 私钥以 0600 权限写入文件。
func SaveEd25519PrivateKeyFile(path string, priv ed25519.PrivateKey) error {
	data, err := MarshalEd25519PrivateKeyPEM(priv)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// LoadEd25519PrivateKeyFile 从文件加载 Ed25519 私钥。
func LoadEd25519PrivateKeyFile(path string) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseEd25519PrivateKeyPEM(data)
}

// BLS key serialization helpers are shared by serial signing and key tools.
func MarshalPrivateKey(priv *bls.PrivateKey[bls.KeyG2SigG1]) ([]byte, error) {
	return priv.MarshalBinary()
}

func UnmarshalPrivateKey(data []byte) (*bls.PrivateKey[bls.KeyG2SigG1], error) {
	var priv bls.PrivateKey[bls.KeyG2SigG1]
	if err := priv.UnmarshalBinary(data); err != nil {
		return nil, err
	}
	return &priv, nil
}

func MarshalPublicKey(pub *bls.PublicKey[bls.KeyG2SigG1]) ([]byte, error) { return pub.MarshalBinary() }

func UnmarshalPublicKey(data []byte) (*bls.PublicKey[bls.KeyG2SigG1], error) {
	var pub bls.PublicKey[bls.KeyG2SigG1]
	if err := pub.UnmarshalBinary(data); err != nil {
		return nil, err
	}
	return &pub, nil
}

// SaveBLSPrivateKeyFile 将 BLS12-381 私钥以 PEM 格式、0600 权限写入文件。
func SaveBLSPrivateKeyFile(path string, priv *bls.PrivateKey[bls.KeyG2SigG1]) error {
	raw, err := MarshalPrivateKey(priv)
	if err != nil {
		return err
	}
	data := pem.EncodeToMemory(&pem.Block{Type: "BLS PRIVATE KEY", Bytes: raw})
	return os.WriteFile(path, data, 0600)
}

// LoadBLSPrivateKeyFile 从 PEM 文件加载 BLS12-381 私钥。
func LoadBLSPrivateKeyFile(path string) (*bls.PrivateKey[bls.KeyG2SigG1], error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(data)
	if blk == nil || blk.Type != "BLS PRIVATE KEY" {
		return nil, errors.New("invalid bls private key pem")
	}
	return UnmarshalPrivateKey(blk.Bytes)
}

// MarshalBLSPublicKeyPEM 将 BLS12-381 公钥编码为 PEM。
func MarshalBLSPublicKeyPEM(pub *bls.PublicKey[bls.KeyG2SigG1]) ([]byte, error) {
	raw, err := MarshalPublicKey(pub)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "BLS PUBLIC KEY", Bytes: raw}), nil
}

// ParseBLSPublicKeyPEM 从 PEM 解析 BLS12-381 公钥。
func ParseBLSPublicKeyPEM(pemBytes []byte) (*bls.PublicKey[bls.KeyG2SigG1], error) {
	blk, _ := pem.Decode(pemBytes)
	if blk == nil || blk.Type != "BLS PUBLIC KEY" {
		return nil, errors.New("invalid bls public key pem")
	}
	return UnmarshalPublicKey(blk.Bytes)
}
