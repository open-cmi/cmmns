package blacklist

import (
	"errors"
	"strings"
	"time"

	"github.com/open-cmi/gobase/essential/i18n"
)

func AddBlacklist(address string) error {
	address = strings.TrimSpace(address)
	blk := Get(address)
	if blk != nil {
		return errors.New((i18n.Sprintf("address %s is existing", address)))
	}

	blk = New()
	blk.Address = address
	blk.Timestamp = time.Now().Unix()
	return blk.Save()
}

func DelBlacklist(address string) error {
	address = strings.TrimSpace(address)
	blk := Get(address)
	if blk == nil {
		return errors.New("address is not existing")
	}
	return blk.Remove()
}
