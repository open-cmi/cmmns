package licensev2

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	// Prefix identifies a v2 license token / file.
	Prefix        = "EYAS-LIC-V2."
	SchemaVersion = 2

	VersionTrial      = "trial"
	VersionPro        = "pro"
	VersionEnterprise = "enterprise"

	ModelStandard = "standard"
	ModelMini     = "mini"

	// MaxMiniMemoryBytes is the maximum allowed RAM (8 GiB) for mini model licenses.
	MaxMiniMemoryBytes = uint64(8 * 1024 * 1024 * 1024)
)

// Payload represents the signed claims inside a v2 license.
type Payload struct {
	Schema     int      `json:"schema"`
	ID         string   `json:"id,omitempty"`
	KeyID      string   `json:"kid"`
	Customer   string   `json:"customer,omitempty"`
	Prod       string   `json:"prod,omitempty"`
	Version    string   `json:"version"`
	Model      string   `json:"model,omitempty"`
	Modules    []string `json:"modules,omitempty"`
	MCode      string   `json:"mcode,omitempty"`
	IssuedAt   int64    `json:"iat"`
	NotBefore  int64    `json:"nbf,omitempty"`
	ExpireTime int64    `json:"exp"`
}

// VerifyOptions configures runtime verification checks.
type VerifyOptions struct {
	DeviceID    string
	Now         int64
	TotalMemory uint64
}

// KeyRing holds Ed25519 public keys indexed by KeyID (kid), plus an optional default key.
type KeyRing struct {
	defaultKey ed25519.PublicKey
	keys       map[string]ed25519.PublicKey
}

// NewKeyRing creates an empty KeyRing.
func NewKeyRing() *KeyRing {
	return &KeyRing{
		keys: make(map[string]ed25519.PublicKey),
	}
}

// AddPEM parses a PKIX public key PEM and adds it to the ring.
// If kid is empty, it sets the default fallback key.
func (r *KeyRing) AddPEM(kid string, pemBytes []byte) error {
	pub, err := ParsePublicKeyPEM(pemBytes)
	if err != nil {
		return err
	}
	if kid == "" {
		r.defaultKey = pub
		return nil
	}
	r.keys[kid] = pub
	return nil
}

// Resolve returns the public key matching kid, or the default key if configured.
func (r *KeyRing) Resolve(kid string) (ed25519.PublicKey, error) {
	if r == nil {
		return nil, errors.New("no v2 public key ring configured")
	}
	if kid != "" {
		if pub, ok := r.keys[kid]; ok {
			return pub, nil
		}
	}
	if r.defaultKey != nil {
		return r.defaultKey, nil
	}
	return nil, fmt.Errorf("no v2 public key found for kid %q", kid)
}

// Empty reports whether the KeyRing contains any public keys.
func (r *KeyRing) Empty() bool {
	if r == nil {
		return true
	}
	return r.defaultKey == nil && len(r.keys) == 0
}

// IsV2 reports whether content is formatted as a v2 license.
func IsV2(content string) bool {
	return strings.HasPrefix(strings.TrimSpace(content), Prefix)
}

// GenerateKeyPairPEM generates a new Ed25519 keypair encoded as PKCS#8 PRIVATE KEY and PKIX PUBLIC KEY PEMs.
func GenerateKeyPairPEM() (privPEM []byte, pubPEM []byte, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}

	privDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, nil, err
	}
	pubDER, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil, nil, err
	}

	privPEM = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER})
	pubPEM = pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})
	return privPEM, pubPEM, nil
}

// ParsePrivateKeyPEM parses an Ed25519 private key from PKCS#8 PEM bytes.
func ParsePrivateKeyPEM(pemBytes []byte) (ed25519.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, errors.New("invalid private key PEM")
	}
	if block.Type != "PRIVATE KEY" {
		return nil, fmt.Errorf("unexpected private key PEM type: %s", block.Type)
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	priv, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("private key is not an Ed25519 key")
	}
	return priv, nil
}

// ParsePublicKeyPEM parses an Ed25519 public key from PKIX PEM bytes.
func ParsePublicKeyPEM(pemBytes []byte) (ed25519.PublicKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, errors.New("invalid public key PEM")
	}
	if block.Type != "PUBLIC KEY" {
		return nil, fmt.Errorf("unexpected public key PEM type: %s", block.Type)
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	pub, ok := parsed.(ed25519.PublicKey)
	if !ok {
		return nil, errors.New("public key is not an Ed25519 key")
	}
	return pub, nil
}

// Sign encodes and signs a v2 license payload using an Ed25519 private key.
func Sign(payload Payload, priv ed25519.PrivateKey) (string, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return "", errors.New("invalid Ed25519 private key")
	}
	switch payload.Version {
	case VersionTrial, VersionPro, VersionEnterprise:
	default:
		return "", fmt.Errorf("unsupported license version: %s", payload.Version)
	}

	payload.Schema = SchemaVersion
	if payload.IssuedAt == 0 {
		payload.IssuedAt = time.Now().Unix()
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(raw)
	signingInput := Prefix + encodedPayload
	sig := ed25519.Sign(priv, []byte(signingInput))
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// ParseUnverified decodes a v2 license token without verifying its cryptographic signature.
func ParseUnverified(token string) (*Payload, string, []byte, error) {
	trimmed := strings.TrimSpace(token)
	if !strings.HasPrefix(trimmed, Prefix) {
		return nil, "", nil, errors.New("not a v2 license")
	}
	rest := strings.TrimPrefix(trimmed, Prefix)
	parts := strings.Split(rest, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, "", nil, errors.New("invalid v2 license format")
	}

	rawPayload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, "", nil, errors.New("invalid v2 license payload encoding")
	}

	var payload Payload
	if err := json.Unmarshal(rawPayload, &payload); err != nil {
		return nil, "", nil, errors.New("invalid v2 license payload json")
	}
	if payload.Schema != SchemaVersion {
		return nil, "", nil, fmt.Errorf("unsupported v2 schema version: %d", payload.Schema)
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, "", nil, errors.New("invalid v2 license signature encoding")
	}

	return &payload, Prefix + parts[0], sig, nil
}

// Verify cryptographically verifies a v2 license token and validates its claims against opts.
func Verify(token string, ring *KeyRing, opts VerifyOptions) (*Payload, error) {
	payload, signingInput, sig, err := ParseUnverified(token)
	if err != nil {
		return nil, err
	}

	pub, err := ring.Resolve(payload.KeyID)
	if err != nil {
		return nil, err
	}

	if !ed25519.Verify(pub, []byte(signingInput), sig) {
		return nil, errors.New("v2 license signature verification failed")
	}

	now := opts.Now
	if now <= 0 {
		now = time.Now().Unix()
	}

	if payload.NotBefore > 0 && now < payload.NotBefore {
		return nil, errors.New("license is not yet valid")
	}

	switch payload.Version {
	case VersionTrial:
		if payload.MCode == "" || payload.MCode != opts.DeviceID {
			return nil, errors.New("machine code not matched")
		}
		if payload.ExpireTime <= 0 || payload.ExpireTime < now {
			return nil, errors.New("license is expired")
		}
	case VersionPro:
		if payload.MCode == "" || payload.MCode != opts.DeviceID {
			return nil, errors.New("machine code not matched")
		}
		if payload.ExpireTime > 0 && payload.ExpireTime < now {
			return nil, errors.New("license is expired")
		}
	case VersionEnterprise:
		if payload.MCode != "" && payload.MCode != opts.DeviceID {
			return nil, errors.New("machine code not matched")
		}
		if payload.ExpireTime > 0 && payload.ExpireTime < now {
			return nil, errors.New("license is expired")
		}
	default:
		return nil, fmt.Errorf("unsupported license version: %s", payload.Version)
	}

	if payload.Model == ModelMini && opts.TotalMemory > 0 && opts.TotalMemory > MaxMiniMemoryBytes {
		return nil, errors.New("mini license is not supported on device with >8GB memory")
	}

	return payload, nil
}
