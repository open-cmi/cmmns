package license

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/open-cmi/cmmns/module/license/codec"
	"github.com/open-cmi/gobase/essential/cli"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/ticker"
	"github.com/open-cmi/gobase/initial"
	"github.com/open-cmi/gobase/pkg/dev"
	"github.com/shirou/gopsutil/v4/mem"
)

var (
	getDeviceID       = dev.GetDeviceID
	getEd25519PubKeys = codec.Ed25519PublicKeys
	getBLSPubKeys     = codec.BLSPublicKeys
	nowFunc           = time.Now
	getReleaseDate    = cli.GetReleaseDate
)

func checkModelHardware(model string) error {
	if model == "mini" {
		if memstat, err := mem.VirtualMemory(); err == nil && memstat != nil && memstat.Total > 8*1024*1024*1024 {
			return fmt.Errorf("license model mini is not supported on this device")
		}
	}
	return nil
}

// VerifyLicenseContent 校验 Ed25519 签名的 v2 License 文件内容。
func VerifyLicenseContent(content string) error {
	pubKeys, err := getEd25519PubKeys()
	if err != nil {
		return err
	}
	p, err := codec.VerifyFileLicense(content, getDeviceID(), getReleaseDate(), nowFunc(), pubKeys)
	if err != nil {
		return err
	}
	return checkModelHardware(p.Model)
}

var (
	gLicenseMu          sync.RWMutex
	gLicenseVerifyError error = nil
)

func setLicenseVerifyError(err error) {
	gLicenseMu.Lock()
	gLicenseVerifyError = err
	gLicenseMu.Unlock()
}

func LicenseCheckError() error {
	if ignoreLicense {
		return nil
	}
	gLicenseMu.RLock()
	err := gLicenseVerifyError
	gLicenseMu.RUnlock()
	return err
}

func CheckLicenseValid() {
	licFile := GetLicensePath()
	content, err := os.ReadFile(licFile)
	if err == nil {
		if err := VerifyLicenseContent(string(content)); err != nil {
			setLicenseVerifyError(err)
			logger.Errorf("license file check expired or invalid: %s\n", err.Error())
			return
		}
		setLicenseVerifyError(nil)
		return
	}

	if !os.IsNotExist(err) {
		setLicenseVerifyError(fmt.Errorf("open license file failed"))
		logger.Errorf("license file open failed: %s\n", err.Error())
		return
	}

	if !hasSerialRecord() {
		setLicenseVerifyError(fmt.Errorf("open license file failed"))
		logger.Errorf("license not found: neither license file nor serial record exists\n")
		return
	}

	blsPubs, err := getBLSPubKeys()
	if err != nil {
		setLicenseVerifyError(err)
		logger.Errorf("get bls public keys failed: %s\n", err.Error())
		return
	}
	store := newKVActStore(getDeviceID())
	p, err := codec.Check(getDeviceID(), getReleaseDate(), blsPubs, store, nowFunc())
	if err != nil {
		setLicenseVerifyError(err)
		logger.Errorf("serial license check failed: %s\n", err.Error())
		return
	}
	if err := checkModelHardware(modelName(p.Model)); err != nil {
		setLicenseVerifyError(err)
		logger.Errorf("serial license hardware check failed: %s\n", err.Error())
		return
	}
	setLicenseVerifyError(nil)
}

func Init() error {
	CheckLicenseValid()
	return nil
}

func init() {
	ticker.Register("license-verify-ticker", "0 */5 * * * *", func(name string, data interface{}) {
		CheckLicenseValid()
	}, nil)

	initial.Register("license", initial.PhaseDefault, Init)
}
