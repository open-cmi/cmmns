package license

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/open-cmi/cmmns/module/license/codec"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/pkg/eyas"
)

func GetLicensePath() string {
	if filepath.IsAbs(gConf.Lic) {
		return gConf.Lic
	}
	dataDir := eyas.GetDataDir()
	os.MkdirAll(dataDir, 0755)
	if gConf.Lic == "" {
		return filepath.Join(dataDir, fmt.Sprintf("%s.lic", getDeviceID()))
	}
	return filepath.Join(dataDir, gConf.Lic)
}

type LicenseInfo struct {
	ExpireTime int64    `json:"expire_time"`
	Version    string   `json:"version"`
	Edition    string   `json:"edition,omitempty"`
	Model      string   `json:"model,omitempty"`
	Prod       string   `json:"prod,omitempty"`
	Customer   string   `json:"customer,omitempty"`
	MaintUntil string   `json:"maint_until,omitempty"`
	Modules    []string `json:"modules"`
	MCode      string   `json:"mcode,omitempty"`
	Mode       string   `json:"mode,omitempty"` // file / serial
	IsValid    bool     `json:"is_valid"`
}

func prodName(prod uint8) string {
	switch prod {
	case codec.ProdAsset:
		return "asset"
	case codec.ProdXsnos:
		return "xsnos"
	default:
		return fmt.Sprintf("prod-%d", prod)
	}
}

func editionName(edition uint8) string {
	switch edition {
	case codec.EditionTrial:
		return "trial"
	case codec.EditionPro:
		return "pro"
	default:
		return "none"
	}
}

func modelName(model uint8) string {
	switch model {
	case codec.ModelStandard:
		return "standard"
	case codec.ModelMini:
		return "mini"
	default:
		return fmt.Sprintf("model-%d", model)
	}
}

func modulesFromMask(mask uint16) []string {
	mods := []string{}
	if mask&codec.ModPar != 0 {
		mods = append(mods, "par")
	}
	if mask&codec.ModApr != 0 {
		mods = append(mods, "apr")
	}
	return mods
}

func GetLicenseInfo() LicenseInfo {
	mcode := getDeviceID()
	mess := LicenseInfo{
		Version: "none",
		MCode:   mcode,
		Modules: []string{},
	}

	licFile := GetLicensePath()
	content, err := os.ReadFile(licFile)
	if err == nil {
		mess.Mode = "file"
		if pubKeys, err := getEd25519PubKeys(); err == nil {
			if p, err := codec.VerifyFileLicense(string(content), mcode, getReleaseDate(), nowFunc(), pubKeys); err == nil {
				mess.Prod = p.Prod
				mess.Edition = p.Edition
				mess.Version = p.Edition
				mess.Model = p.Model
				mess.Customer = p.Customer
				mess.Modules = p.Modules
				mess.ExpireTime = p.ExpireAt
				mess.MaintUntil = p.MaintUntil
				if p.MCode != "" {
					mess.MCode = p.MCode
				}
			}
		}
	} else if hasSerialRecord() {
		mess.Mode = "serial"
		if blsPubs, err := getBLSPubKeys(); err == nil {
			store := newKVActStore(mcode)
			if rec, err := store.Load(); err == nil {
				if p, err := codec.VerifyCode(rec.Code, mcode, blsPubs); err == nil {
					mess.Prod = prodName(p.Prod)
					mess.Edition = editionName(p.Edition)
					mess.Version = mess.Edition
					mess.Model = modelName(p.Model)
					mess.Modules = modulesFromMask(p.Modules)
					mess.MaintUntil = codec.DayToDate(p.MaintUntil)
					if p.Duration != codec.DurationPermanent {
						expDay := rec.ActivatedDay + p.Duration
						expTime := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(expDay))
						mess.ExpireTime = expTime.Unix()
					}
				}
			}
		}
	} else {
		logger.Errorf("open license failed: %s\n", err.Error())
	}

	CheckLicenseValid()
	mess.IsValid = LicenseCheckError() == nil
	return mess
}

// SetProductSerial 使用 BLS v2 序列号激活本机，不再依赖签发端私钥。
func SetProductSerial(serial string, prod string) error {
	mcode := getDeviceID()
	blsPubs, err := getBLSPubKeys()
	if err != nil {
		return err
	}

	p, err := codec.VerifyCode(serial, mcode, blsPubs)
	if err != nil {
		return err
	}
	if err := checkModelHardware(modelName(p.Model)); err != nil {
		return err
	}

	store := newKVActStore(mcode)
	if _, err := codec.Activate(serial, mcode, getReleaseDate(), blsPubs, store, nowFunc()); err != nil {
		return err
	}
	// 若旧 .lic 文件存在则清理，避免文件模式遮盖新激活的序列号
	_ = os.Remove(GetLicensePath())

	CheckLicenseValid()
	return LicenseCheckError()
}
