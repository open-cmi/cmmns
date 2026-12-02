package middleware

import (
	"fmt"

	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/rdb"
	"github.com/open-cmi/gobase/initial"
	"github.com/open-cmi/gobase/pkg/memstore"
	"github.com/open-cmi/gobase/pkg/redistore"
)

const defaultSessionMaxAge = 3600 * 24

func Init() error {
	if rdb.GetClient(0) != nil {
		rdbConf := rdb.GetConf()
		host := fmt.Sprintf("%s:%d", rdbConf.Host, rdbConf.Port)
		var err error
		redisStore, err = redistore.NewRediStoreWithDB(100, "tcp", host, rdbConf.Password, "2", []byte("cmmns"),
			[]byte("enckey12341234567890123456789012"))
		if err != nil {
			logger.Errorf("create redis store failed: %s\n", err.Error())
			return err
		}

		redisStore.SetSerializer(redistore.JSONSerializer{})
		redisStore.SetMaxAge(defaultSessionMaxAge)
		return nil
	}

	memoryStore = memstore.NewMemStore([]byte("cmmns"),
		[]byte("enckey12341234567890123456789012"))
	memoryStore.MaxAge(defaultSessionMaxAge)
	return nil
}

func Close() {
	if redisStore != nil {
		_ = redisStore.Close()
	}
}

func init() {
	initial.RegisterWithFini("middleware", initial.PhaseDefault, Init, Close)
}
