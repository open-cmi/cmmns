package licmng

import (
	"errors"
	"os"
	"path"
	"strings"
	"time"

	"github.com/open-cmi/cmmns/pkg/licensev2"
	"github.com/open-cmi/gobase/pkg/eyas"
)

// GetPrivKeyV2Path returns the external Ed25519 private key path from LICMNG_PRIVKEY_V2 or config.
func GetPrivKeyV2Path() string {
	if envPath := strings.TrimSpace(os.Getenv("LICMNG_PRIVKEY_V2")); envPath != "" {
		return envPath
	}
	if gConf.PrivKeyV2 == "" {
		return ""
	}
	if strings.HasPrefix(gConf.PrivKeyV2, "/") ||
		strings.HasPrefix(gConf.PrivKeyV2, "./") ||
		strings.HasPrefix(gConf.PrivKeyV2, "../") {
		return gConf.PrivKeyV2
	}
	return path.Join(eyas.GetConfDir(), gConf.PrivKeyV2)
}

// GetKeyIDV2 returns the configured v2 Key ID or a default value.
func GetKeyIDV2() string {
	if gConf.KeyIDV2 != "" {
		return gConf.KeyIDV2
	}
	return "v2-default"
}

// CreateLicenseContentV2 signs a v2 Ed25519 license token using the configured external private key.
func CreateLicenseContentV2(m *LicenseModel) (string, error) {
	if m == nil {
		return "", errors.New("license model is nil")
	}

	privPath := GetPrivKeyV2Path()
	if privPath == "" {
		return "", errors.New("licmng v2 private key is not configured (set licmng.privkey_v2 or LICMNG_PRIVKEY_V2)")
	}

	pemBytes, err := os.ReadFile(privPath)
	if err != nil {
		return "", err
	}

	privKey, err := licensev2.ParsePrivateKeyPEM(pemBytes)
	if err != nil {
		return "", err
	}

	var modules []string
	if strings.TrimSpace(m.Modules) != "" {
		for _, part := range strings.Split(m.Modules, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				modules = append(modules, trimmed)
			}
		}
	} else if m.Prod == "asset" || m.Prod == "xsnos" {
		modules = []string{"par", "apr"}
	} else {
		modules = []string{}
	}

	payload := licensev2.Payload{
		Schema:     licensev2.SchemaVersion,
		ID:         m.ID,
		KeyID:      GetKeyIDV2(),
		Customer:   m.Customer,
		Prod:       m.Prod,
		Version:    m.Version,
		Model:      m.Model,
		Modules:    modules,
		MCode:      m.MCode,
		IssuedAt:   time.Now().Unix(),
		ExpireTime: m.ExpireTime,
	}

	return licensev2.Sign(payload, privKey)
}
