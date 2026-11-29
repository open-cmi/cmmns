package ssh

import (
	"encoding/json"

	"github.com/open-cmi/gobase/essential/config"
)

var gConf Config

type Config struct {
	Conf string `json:"conf"`
}

func Parse(mess json.RawMessage) error {
	return json.Unmarshal(mess, &gConf)
}

func Save() json.RawMessage {
	raw, _ := json.Marshal(&gConf)
	return raw
}

func init() {
	gConf.Conf = "/etc/ssh/sshd_config"
	config.RegisterConfig("ssh", Parse, Save)
}
