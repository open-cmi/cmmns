package nginx

import (
	"encoding/json"

	"github.com/open-cmi/gobase/essential/config"
)

var gConf Config

type Config struct {
	WacConf    string `json:"wac_conf"`
	ServerConf string `json:"server_conf"`
}

func Parse(mess json.RawMessage) error {
	err := json.Unmarshal(mess, &gConf)
	return err
}

func Save() json.RawMessage {
	raw, _ := json.Marshal(&gConf)
	return raw
}

func init() {
	gConf.WacConf = "/etc/nginx/eyas.d/eyas_wac.conf"
	gConf.ServerConf = "/etc/nginx/sites-enabled/eyas.conf"
	config.RegisterConfig("nginx", Parse, Save)
}
