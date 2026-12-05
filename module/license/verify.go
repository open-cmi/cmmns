package license

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/open-cmi/cmmns/module/licmng"
	"github.com/open-cmi/cmmns/pkg/licensev2"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/ticker"
	"github.com/open-cmi/gobase/initial"
	"github.com/open-cmi/gobase/pkg/dev"
)

func VerifySigned(origin string, signed string) error {
	pub, err := GetPubPemContent()
	if err != nil {
		logger.Errorf("Get pub pem content failed: %s\n", err.Error())
		return err
	}

	pubPem, _ := pem.Decode(pub)
	if pubPem == nil {
		logger.Errorf("Unable to decode RSA public key PEM")
		return errors.New("invalid public key pem")
	}
	var pubPemBytes []byte
	if pubPem.Type != "PUBLIC KEY" {
		logger.Errorf("RSA private key is of the wrong type :%s", pubPem.Type)
		return errors.New("rsa private key")
	}
	pubPemBytes = pubPem.Bytes

	var parsedKey interface{}
	if parsedKey, err = x509.ParsePKCS1PublicKey(pubPemBytes); err != nil {
		if parsedKey, err = x509.ParsePKIXPublicKey(pubPemBytes); err != nil {
			logger.Errorf("Unable to parse RSA private key: %s", err.Error())
			return err
		}
	}

	var publicKey *rsa.PublicKey
	var ok bool
	publicKey, ok = parsedKey.(*rsa.PublicKey)
	if !ok {
		logger.Errorf("Unable to parse RSA public key: key is not RSA")
		return errors.New("pub key is not rsa public key")
	}

	// Before signing, we need to hash our message
	// The hash is what we actually sign
	msgHash := sha256.New()
	_, err = msgHash.Write([]byte(origin))
	if err != nil {
		return err
	}
	msgHashSum := msgHash.Sum(nil)

	data, err := base64.StdEncoding.DecodeString(signed)
	if err != nil {
		logger.Errorf("base64 decode string failed: %s", err.Error())
		return err
	}
	err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, msgHashSum, data)
	if err != nil {
		logger.Errorf("could not verifySigned signature: %s", err.Error())
		return err
	}
	logger.Debugf("VerifySigned license origin and signed string success\n")
	return nil
}

func VerifyLicenseContent(content string) error {
	if licensev2.IsV2(content) {
		_, err := VerifyV2LicenseContent(content)
		return err
	}
	if !IsV1Allowed() {
		return errors.New("v1 license is disabled, please use v2 license")
	}

	arr := strings.Split(content, "\n")
	if len(arr) < 2 {
		return errors.New("license format is invalid")
	}

	licBase64 := arr[0]
	signed := arr[1]
	err := VerifySigned(licBase64, signed)
	if err != nil {
		return errors.New("license signed string verified failed")
	}

	data, err := base64.StdEncoding.DecodeString(licBase64)
	if err != nil {
		return errors.New("base64 decode failed")
	}

	var lic licmng.LicenseInfo
	err = json.Unmarshal(data, &lic)
	if err != nil {
		return errors.New("license unmarshal failed")
	}

	ts := time.Now().Unix()
	// 导入校验，不区分版本，只区分时间
	if lic.Version == "trial" {
		// 适用版本，既比较机器码，又比较时间
		mcode := dev.GetDeviceID()
		if mcode != lic.MCode {
			return errors.New("machine code not matched")
		}
		if lic.ExpireTime < ts {
			return errors.New("license is expired")
		}
	} else if lic.Version == "pro" {
		// pro版本，只比较机器码，永久
		mcode := dev.GetDeviceID()
		if mcode != lic.MCode {
			return errors.New("machine code not matched")
		}
	} else if lic.Version == "enterprise" {
		// 企业版本，比较时间，不比较机器码
		// 不比较任何东西
	}

	return nil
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
	if gConf.Ignore {
		return nil
	}
	gLicenseMu.RLock()
	err := gLicenseVerifyError
	gLicenseMu.RUnlock()
	return err
}

func CheckLicenseValid() {
	licFile := GetLicensePath()
	rd, err := os.Open(licFile)
	if err != nil {
		setLicenseVerifyError(fmt.Errorf("open license file failed"))
		logger.Errorf("license file open failed: %s\n", err.Error())
		return
	}
	defer rd.Close()

	content, err := io.ReadAll(rd)
	if err != nil {
		setLicenseVerifyError(fmt.Errorf("read license file failed"))
		logger.Errorf("license file real failed: %s\n", err.Error())
		return
	}

	err = VerifyLicenseContent(string(content))
	if err != nil {
		setLicenseVerifyError(err)
		logger.Errorf("license file check expired or invalid: %s\n", err.Error())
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
