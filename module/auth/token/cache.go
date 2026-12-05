package token

import (
	"context"
	"encoding/json"
	"time"

	"github.com/open-cmi/gobase/essential/rdb"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

const (
	cacheKeyPrefix  = "apitoken:"
	defaultCacheTTL = 5 * time.Minute
)

type cachedAuth struct {
	UserInfo   ginparam.UserInfo `json:"user_info"`
	ExpireTime int64             `json:"expire_time"`
}

type cacheBackend interface {
	Get(key string) (string, bool)
	Set(key string, val string, ttl time.Duration)
	Del(key string)
}

type redisCacheBackend struct{}

func (redisCacheBackend) Get(key string) (string, bool) {
	rcli := rdb.GetClient(0)
	if rcli == nil {
		return "", false
	}
	val, err := rcli.Conn.Get(context.Background(), key).Result()
	if err != nil {
		return "", false
	}
	return val, true
}

func (redisCacheBackend) Set(key string, val string, ttl time.Duration) {
	rcli := rdb.GetClient(0)
	if rcli == nil {
		return
	}
	_ = rcli.Conn.Set(context.Background(), key, val, ttl).Err()
}

func (redisCacheBackend) Del(key string) {
	rcli := rdb.GetClient(0)
	if rcli == nil {
		return
	}
	_ = rcli.Conn.Del(context.Background(), key).Err()
}

var gCache cacheBackend = redisCacheBackend{}

func cacheGet(hash string) (*cachedAuth, bool) {
	raw, ok := gCache.Get(cacheKeyPrefix + hash)
	if !ok {
		return nil, false
	}
	var auth cachedAuth
	if err := json.Unmarshal([]byte(raw), &auth); err != nil {
		return nil, false
	}
	return &auth, true
}

func cacheSet(hash string, auth *cachedAuth) {
	if auth == nil {
		return
	}
	ttl := defaultCacheTTL
	if auth.ExpireTime > 0 {
		remaining := time.Until(time.Unix(auth.ExpireTime, 0))
		if remaining <= 0 {
			return
		}
		if remaining < ttl {
			ttl = remaining
		}
	}
	data, err := json.Marshal(auth)
	if err != nil {
		return
	}
	gCache.Set(cacheKeyPrefix+hash, string(data), ttl)
}

func cacheDelete(hash string) {
	if hash == "" {
		return
	}
	gCache.Del(cacheKeyPrefix + hash)
}
