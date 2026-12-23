package license

import (
	"github.com/eyas-labs/lickit/store"
	"github.com/open-cmi/cmmns/module/dbkv"
)

const (
	serialKVKey = "license-serial-record"
	hmacSalt    = "flyover-act-store|"
)

var (
	kvGet = dbkv.Get
	kvSet = dbkv.Set
)

func newKVActStore(mcode string) store.ActivationStore {
	return store.NewHMACActStore(
		func(k string) (string, bool) { return kvGet(k) },
		func(k, v string) error { return kvSet(k, v) },
		mcode,
		serialKVKey,
		hmacSalt,
	)
}
