package licfile

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/open-cmi/cmmns/module/license/codec"
)

var (
	ErrFormat       = codec.ErrFormat
	ErrSign         = codec.ErrSign
	ErrExpired      = codec.ErrExpired
	ErrMaintExpired = codec.ErrMaintExpired
)

const (
	FilePEMHeader = "-----BEGIN FLYOVER LICENSE-----"
	FilePEMFooter = "-----END FLYOVER LICENSE-----"
)

// FileLicensePayload 为基于 Ed25519 签名的文件型 License 负载。
type FileLicensePayload struct {
	LicenseID  string         `json:"lid"`
	Prod       string         `json:"prod"`
	Edition    string         `json:"edition"` // trial / pro
	Model      string         `json:"model"`   // standard / mini
	Customer   string         `json:"customer,omitempty"`
	Modules    []string       `json:"modules"`
	Quota      uint16         `json:"quota,omitempty"`
	MCode      string         `json:"mcode,omitempty"`
	IssuedAt   int64          `json:"iat"`
	ExpireAt   int64          `json:"exp"`                   // 0 表示永久使用
	MaintUntil string         `json:"maint_until,omitempty"` // YYYY-MM-DD，空表示无维保限制
	Extra      map[string]any `json:"extra,omitempty"`
}

// IssueFileLicense 使用 Ed25519 私钥签发 PEM 包裹的 v2 License 文件内容。
func IssueFileLicense(kid uint8, p *FileLicensePayload, priv ed25519.PrivateKey) (string, error) {
	if kid > 15 || p == nil || len(priv) != ed25519.PrivateKeySize {
		return "", ErrFormat
	}
	rawJSON, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(rawJSON)
	body := fmt.Sprintf("v2.%d.%s", kid, payloadB64)
	sig := ed25519.Sign(priv, []byte("v2|"+body))
	sigB64 := base64.RawURLEncoding.EncodeToString(sig)

	return fmt.Sprintf("%s\n%s.%s\n%s\n", FilePEMHeader, body, sigB64, FilePEMFooter), nil
}

// VerifyFileLicense 解析并验证 Ed25519 License 文件（支持 PEM 包裹或纯 v2.<kid>.<payload>.<sig> 文本）。
func VerifyFileLicense(content, localMCode string, now time.Time, pubKeys map[uint8]ed25519.PublicKey) (*FileLicensePayload, error) {
	token := stripFilePEM(content)
	parts := strings.Split(token, ".")
	if len(parts) != 4 || parts[0] != "v2" {
		return nil, ErrFormat
	}

	kid64, err := strconv.ParseUint(parts[1], 10, 8)
	if err != nil || kid64 > 15 {
		return nil, ErrFormat
	}
	kid := uint8(kid64)

	pub, ok := pubKeys[kid]
	if !ok || len(pub) != ed25519.PublicKeySize {
		return nil, ErrSign
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[3])
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, ErrFormat
	}

	signingInput := "flyover-licfile-v2|" + parts[0] + "." + parts[1] + "." + parts[2]
	if !ed25519.Verify(pub, []byte(signingInput), sig) {
		return nil, ErrSign
	}

	rawJSON, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrFormat
	}
	var p FileLicensePayload
	if err := json.Unmarshal(rawJSON, &p); err != nil {
		return nil, ErrFormat
	}

	if p.MCode != "" && p.MCode != localMCode {
		return nil, ErrSign
	}
	if p.ExpireAt > 0 && now.Unix() > p.ExpireAt {
		return nil, ErrExpired
	}
	return &p, nil
}

// CheckUpgradeMaintenance checks whether the target release date is covered by
// the maintenance period in a verified file license.
func CheckUpgradeMaintenance(p *FileLicensePayload, targetReleaseDate string) error {
	if p == nil {
		return codec.ErrFormat
	}
	return codec.CheckMaintenance(targetReleaseDate, p.MaintUntil)
}

func stripFilePEM(content string) string {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	var kept []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || line == FilePEMHeader || line == FilePEMFooter {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "")
}
