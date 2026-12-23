package license

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/eyas-labs/lickit"
	"github.com/eyas-labs/lickit/store"
	"github.com/open-cmi/gobase/essential/cli"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/pkg/dev"
	"github.com/open-cmi/gobase/pkg/eyas"
)

var (
	getDeviceID    = dev.GetDeviceID
	nowFunc        = time.Now
	getReleaseDate = cli.GetReleaseDate
)

var defaultManager = mustNewDefaultManager()

func mustNewDefaultManager() *lickit.Manager {
	mgr, err := lickit.New(lickit.Config{
		DeviceIDFunc: func() string { return getDeviceID() },
		LicensePathFunc: func(mcode string) string {
			return filepath.Join(eyas.GetDataDir(), fmt.Sprintf("%s.lic", mcode))
		},
		ActivationStoreFunc: func(mcode string) store.ActivationStore {
			return newKVActStore(mcode)
		},
		Now:         func() time.Time { return nowFunc() },
		IgnoreCheck: ignoreLicense,
		OnError: func(err error) {
			logger.Errorf("license check failed: %s\n", err.Error())
		},
	})
	if err != nil {
		panic(err)
	}
	return mgr
}

type LicenseInfo = lickit.Info

func GetLicensePath() string {
	return defaultManager.LicensePath()
}

func GetLicenseInfo() LicenseInfo {
	return defaultManager.Info()
}

// SetProductSerial 使用 BLS v2 序列号激活本机，不再依赖签发端私钥。
func SetProductSerial(serial string, prod string) error {
	return defaultManager.ActivateSerial(serial)
}
