package license

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/open-cmi/cmmns/module/license/codec/licfile"
	"github.com/open-cmi/cmmns/module/license/codec/serial"
	"github.com/open-cmi/gobase/essential/cli"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/ticker"
	"github.com/open-cmi/gobase/initial"
	"github.com/open-cmi/gobase/pkg/dev"
)

var (
	getDeviceID       = dev.GetDeviceID
	getEd25519PubKeys = registeredEd25519PublicKeys
	getBLSPubKeys     = registeredBLSPublicKeys
	nowFunc           = time.Now
	getReleaseDate    = cli.GetReleaseDate
)

// VerifyLicenseContent 校验 Ed25519 签名的 v2 License 文件内容，并触发上层业务校验回调。
func VerifyLicenseContent(content string) error {
	pubKeys, err := getEd25519PubKeys()
	if err != nil {
		return err
	}
	mcode := getDeviceID()
	p, err := licfile.VerifyFileLicense(content, mcode, nowFunc(), pubKeys)
	if err != nil {
		return err
	}
	return runValidators(&VerifiedLicense{
		Mode:  "file",
		File:  p,
		MCode: mcode,
	})
}

// CheckLicenseUpgrade validates the active license for an upgrade to the
// supplied release date. Routine startup and periodic checks intentionally do
// not enforce MaintUntil; this check is for the upgrade workflow only.
func CheckLicenseUpgrade(targetReleaseDate string) error {
	licFile := GetLicensePath()
	content, err := os.ReadFile(licFile)
	if err == nil {
		pubKeys, err := getEd25519PubKeys()
		if err != nil {
			return err
		}
		mcode := getDeviceID()
		p, err := licfile.VerifyFileLicense(string(content), mcode, nowFunc(), pubKeys)
		if err != nil {
			return err
		}
		if err := runValidators(&VerifiedLicense{Mode: "file", File: p, MCode: mcode}); err != nil {
			return err
		}
		return licfile.CheckUpgradeMaintenance(p, targetReleaseDate)
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("open license file failed: %w", err)
	}
	if !hasSerialRecord() {
		return fmt.Errorf("license not found: neither license file nor serial record exists")
	}
	blsPubs, err := getBLSPubKeys()
	if err != nil {
		return err
	}
	mcode := getDeviceID()
	p, err := serial.Check(mcode, blsPubs, newKVActStore(mcode), nowFunc())
	if err != nil {
		return err
	}
	if err := runValidators(&VerifiedLicense{Mode: "serial", Serial: p, MCode: mcode}); err != nil {
		return err
	}
	return serial.CheckUpgradeMaintenance(p, targetReleaseDate)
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
	mcode := getDeviceID()
	store := newKVActStore(mcode)
	p, err := serial.Check(mcode, blsPubs, store, nowFunc())
	if err != nil {
		setLicenseVerifyError(err)
		logger.Errorf("serial license check failed: %s\n", err.Error())
		return
	}
	if err := runValidators(&VerifiedLicense{
		Mode:   "serial",
		Serial: p,
		MCode:  mcode,
	}); err != nil {
		setLicenseVerifyError(err)
		logger.Errorf("serial license business check failed: %s\n", err.Error())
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
