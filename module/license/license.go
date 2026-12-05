package license

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/open-cmi/cmmns/module/licmng"
	"github.com/open-cmi/cmmns/pkg/licensev2"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/pkg/dev"
	"github.com/open-cmi/gobase/pkg/eyas"
	"github.com/shirou/gopsutil/v4/mem"
)

func GetLicensePath() string {
	if gConf.Lic == "" {
		confDir := eyas.GetDataDir()
		os.MkdirAll(confDir, 0755)
		mcode := dev.GetDeviceID()
		return path.Join(confDir, fmt.Sprintf("%s.lic", mcode))
	}

	if strings.HasPrefix(gConf.Lic, "/") ||
		strings.HasPrefix(gConf.Lic, "./") ||
		strings.HasPrefix(gConf.Lic, "../") {
		return gConf.Lic
	}
	confDir := eyas.GetDataDir()
	os.MkdirAll(confDir, 0755)
	return path.Join(confDir, gConf.Lic)
}

type LicenseInfo struct {
	licmng.LicenseInfo
	IsValid bool   `json:"is_valid"`
	Schema  int    `json:"schema"`
	Model   string `json:"model,omitempty"`
	KeyID   string `json:"kid,omitempty"`
}

func GetLicenseInfo() LicenseInfo {
	var mess LicenseInfo
	mess.Version = "none"
	mess.MCode = dev.GetDeviceID()

	licFile := GetLicensePath()
	rd, err := os.Open(licFile)
	if err != nil {
		logger.Errorf("open license file failed: %s\n", err.Error())
		return mess
	}
	defer rd.Close()

	content, err := io.ReadAll(rd)
	if err != nil {
		logger.Errorf("read license file failed: %s\n", err.Error())
		return mess
	}

	rawStr := string(content)
	if licensev2.IsV2(rawStr) {
		payload, _, _, err := licensev2.ParseUnverified(rawStr)
		if err != nil {
			logger.Errorf("v2 license parse failed: %s\n", err.Error())
			return mess
		}
		mess.Schema = licensev2.SchemaVersion
		mess.Version = payload.Version
		mess.Model = payload.Model
		mess.KeyID = payload.KeyID
		mess.ExpireTime = payload.ExpireTime
		mess.Modules = payload.Modules
		mess.MCode = dev.GetDeviceID()
		CheckLicenseValid()
		mess.IsValid = LicenseCheckError() == nil
		return mess
	}

	arr := strings.SplitN(rawStr, "\n", 2)
	if len(arr) != 2 {
		logger.Errorf("license content error\n")
		return mess
	}
	licBase64 := arr[0]

	data, err := base64.StdEncoding.DecodeString(licBase64)
	if err != nil {
		logger.Errorf("license base64 decode failed: %s\n", err.Error())
		return mess
	}
	err = json.Unmarshal(data, &mess)
	if err != nil {
		logger.Errorf("license json decode failed: %s\n", err.Error())
		return mess
	}
	mess.Schema = 1
	mess.MCode = dev.GetDeviceID()
	CheckLicenseValid()
	mess.IsValid = LicenseCheckError() == nil
	return mess
}

func SetProductSerial(serial string, prod string) error {
	if licensev2.IsV2(serial) {
		return ActivateV2License(serial)
	}
	if !IsV1Allowed() {
		return errors.New("v1 serial activation is disabled, please use v2 license")
	}

	mcode := dev.GetDeviceID()

	var version string = "pro"
	var model string = "standard"
	var expireTime int64 = 0
	s := licmng.GenerateGeneralSerial(mcode)
	if s != serial {
		var versions []string = []string{"trial", "pro", "enterprise"}
		var models []string = []string{"standard", "mini"}
		var verifySuccess bool = false
		tp := strings.LastIndex(serial, "-") + 1
		expirestr := serial[tp:]
		expireTime, _ = strconv.ParseInt(expirestr, 16, 0)
		for _, ver := range versions {
			for _, mdl := range models {
				s = licmng.GenerateSerial(ver, mdl, mcode, expireTime)
				if s == serial {
					version = ver
					model = mdl
					verifySuccess = true
					break
				}
			}
		}
		if !verifySuccess {
			return fmt.Errorf("invalid serial")
		}
	}
	if model == "mini" {
		// 验证model, mini版本要求内存小于等于8G，如果当前设备大于8G，则失败
		if memstat, err := mem.VirtualMemory(); err == nil && memstat != nil && memstat.Total > 8*1024*1024*1024 {
			return fmt.Errorf("serial on this device is not supported")
		}
	}

	if version == "trial" {
		now := time.Now()
		n := now.AddDate(0, 6, 0)
		if expireTime > n.Unix() {
			return fmt.Errorf("invalid serial on trial version")
		}
	}

	// 验证通过后，自动生成license，并通知校验license
	lic := licmng.New()
	lic.Customer = "local_user"
	lic.Prod = prod
	lic.Version = version
	lic.ExpireTime = expireTime
	lic.MCode = mcode
	lic.Model = model

	content, err := licmng.CreateLicenseContent(lic)
	if err != nil {
		logger.Errorf("create license content failed: %s\n", err.Error())
		return err
	}

	licFile := GetLicensePath()
	wf, err := os.OpenFile(licFile, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0600)
	if err != nil {
		logger.Errorf("open lic failed: %s\n", err.Error())
		return err
	}
	_, err = wf.WriteString(content)
	if err != nil {
		return err
	}
	wf.Close()

	CheckLicenseValid()

	return LicenseCheckError()
}
