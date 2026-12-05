package license

import (
	"encoding/json"

	"github.com/open-cmi/gobase/essential/config"
)

var gConf Config

type Config struct {
	Ignore       bool              `json:"ignore"`
	Lic          string            `json:"lic"`
	PublicFile   string            `json:"public_file"`
	PublicV2File string            `json:"public_v2_file,omitempty"`
	PublicV2Keys map[string]string `json:"public_v2_keys,omitempty"`
	AllowV1      *bool             `json:"allow_v1,omitempty"`
}

// IsV1Allowed reports whether legacy v1 RSA licenses are accepted.
// Defaults to true for backward compatibility with existing deployments.
func IsV1Allowed() bool {
	if gConf.AllowV1 == nil {
		return true
	}
	return *gConf.AllowV1
}

func Parse(mess json.RawMessage) error {
	err := json.Unmarshal(mess, &gConf)
	return err
}

func Save() json.RawMessage {
	v, _ := json.Marshal(gConf)
	return v
}

func init() {
	config.RegisterConfig("license", Parse, Save)
}
