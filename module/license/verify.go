package license

import (
	"github.com/open-cmi/gobase/essential/ticker"
	"github.com/open-cmi/gobase/initial"
)

// VerifyLicenseContent 校验 Ed25519 签名的 v2 License 文件内容，并触发上层业务校验回调。
func VerifyLicenseContent(content string) error {
	return defaultManager.VerifyContent(content)
}

// CheckLicenseUpgrade validates the active license for an upgrade to the
// supplied release date. Routine startup and periodic checks intentionally do
// not enforce MaintUntil; this check is for the upgrade workflow only.
func CheckLicenseUpgrade(targetReleaseDate string) error {
	return defaultManager.CheckUpgrade(targetReleaseDate)
}

func LicenseCheckError() error {
	return defaultManager.CheckError()
}

func CheckLicenseValid() {
	_ = defaultManager.Check()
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
