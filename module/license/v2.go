package license

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/open-cmi/cmmns/pkg/licensev2"
	"github.com/open-cmi/gobase/pkg/dev"
	"github.com/open-cmi/gobase/pkg/eyas"
	"github.com/shirou/gopsutil/v4/mem"
)

func resolveKeyPath(p string) string {
	if strings.HasPrefix(p, "/") ||
		strings.HasPrefix(p, "./") ||
		strings.HasPrefix(p, "../") {
		return p
	}
	return path.Join(eyas.GetConfDir(), p)
}

// LoadV2KeyRing loads configured Ed25519 public keys for v2 license verification.
func LoadV2KeyRing() (*licensev2.KeyRing, error) {
	ring := licensev2.NewKeyRing()

	if gConf.PublicV2File != "" {
		cont, err := os.ReadFile(resolveKeyPath(gConf.PublicV2File))
		if err != nil {
			return nil, fmt.Errorf("read public_v2_file failed: %w", err)
		}
		if err := ring.AddPEM("", cont); err != nil {
			return nil, fmt.Errorf("parse public_v2_file failed: %w", err)
		}
	}

	for kid, keyPath := range gConf.PublicV2Keys {
		if keyPath == "" {
			continue
		}
		cont, err := os.ReadFile(resolveKeyPath(keyPath))
		if err != nil {
			return nil, fmt.Errorf("read public_v2_keys[%s] failed: %w", kid, err)
		}
		if err := ring.AddPEM(kid, cont); err != nil {
			return nil, fmt.Errorf("parse public_v2_keys[%s] failed: %w", kid, err)
		}
	}

	if ring.Empty() {
		return nil, errors.New("no v2 public key configured (set license.public_v2_file or license.public_v2_keys)")
	}
	return ring, nil
}

// VerifyV2LicenseContent verifies a v2 license token against configured public keys and device state.
func VerifyV2LicenseContent(content string) (*licensev2.Payload, error) {
	ring, err := LoadV2KeyRing()
	if err != nil {
		return nil, err
	}

	var totalMem uint64
	if memstat, err := mem.VirtualMemory(); err == nil && memstat != nil {
		totalMem = memstat.Total
	}

	return licensev2.Verify(content, ring, licensev2.VerifyOptions{
		DeviceID:    dev.GetDeviceID(),
		Now:         time.Now().Unix(),
		TotalMemory: totalMem,
	})
}

// ActivateV2License verifies a v2 license token/file content, persists it atomically, and refreshes license status.
func ActivateV2License(content string) error {
	trimmed := strings.TrimSpace(content)
	if _, err := VerifyV2LicenseContent(trimmed); err != nil {
		return err
	}

	dst := GetLicensePath()
	tmpFile, err := os.CreateTemp(filepath.Dir(dst), ".lic-v2-*")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmpFile.Chmod(0600); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if _, err := tmpFile.WriteString(trimmed); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return err
	}
	cleanup = false

	CheckLicenseValid()
	return LicenseCheckError()
}
