package token

import (
	"encoding/json"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/open-cmi/cmmns/module/user"
	"github.com/open-cmi/gobase/pkg/database/sqlitedb"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

type memCache struct {
	mu    sync.RWMutex
	items map[string]string
}

func newMemCache() *memCache {
	return &memCache{items: make(map[string]string)}
}

func (m *memCache) Get(key string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.items[key]
	return v, ok
}

func (m *memCache) Set(key string, val string, _ time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[key] = val
}

func (m *memCache) Del(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, key)
}

func setupTestEnv(t *testing.T) (*sqlx.DB, *memCache, *int, map[string]*user.UserModel) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := sqlitedb.SQLite3Init(&sqlitedb.Config{File: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE api_token (
			id varchar(64) NOT NULL PRIMARY KEY,
			name varchar(256) NOT NULL,
			token_hash varchar(64) NOT NULL UNIQUE,
			token_prefix varchar(32) NOT NULL DEFAULT '',
			user_id varchar(64) NOT NULL DEFAULT '',
			username varchar(128) NOT NULL DEFAULT '',
			expire_time bigint NOT NULL DEFAULT 0,
			created_time bigint NOT NULL DEFAULT 0
		);
	`)
	if err != nil {
		t.Fatal(err)
	}

	origDB := getDBFunc
	origCache := gCache
	origLookup := lookupUserFunc

	mc := newMemCache()
	users := map[string]*user.UserModel{
		"u1": {ID: "u1", UserName: "alice", Email: "alice@example.com", Role: "admin", Status: "active", Activate: true},
		"u2": {ID: "u2", UserName: "bob", Email: "bob@example.com", Role: "user", Status: "active", Activate: true},
	}
	lookupCount := 0

	getDBFunc = func() *sqlx.DB { return db }
	gCache = mc
	lookupUserFunc = func(id string) *user.UserModel {
		lookupCount++
		return users[id]
	}

	t.Cleanup(func() {
		getDBFunc = origDB
		gCache = origCache
		lookupUserFunc = origLookup
		_ = db.Close()
	})

	return db, mc, &lookupCount, users
}

func TestAPITokenLifecycleAndRedisCache(t *testing.T) {
	_, _, lookupCount, users := setupTestEnv(t)

	res, err := Create("ci-token", &ginparam.UserInfo{UserID: "u1", Username: "alice"}, 30)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if res.Token == "" || res.TokenPrefix == "" {
		t.Fatalf("expected non-empty token and prefix")
	}

	// Ensure TokenHash is never serialized to JSON.
	rawJSON, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if string(rawJSON) == "" || (len(res.TokenHash) > 0 && bytesContains(rawJSON, res.TokenHash)) {
		t.Fatalf("expected TokenHash to be omitted from JSON")
	}

	// 1st Authenticate: cache miss -> DB + user lookup -> populates cache
	info, err := Authenticate(res.Token)
	if err != nil {
		t.Fatalf("Authenticate failed: %v", err)
	}
	if info.Username != "alice" || info.Role != "admin" {
		t.Fatalf("unexpected userinfo: %+v", info)
	}
	if *lookupCount != 1 {
		t.Fatalf("expected 1 user lookup on cache miss, got %d", *lookupCount)
	}

	// 2nd Authenticate: cache hit -> no extra DB/user lookup
	info2, err := Authenticate(res.Token)
	if err != nil {
		t.Fatalf("2nd Authenticate failed: %v", err)
	}
	if info2.Username != "alice" || *lookupCount != 1 {
		t.Fatalf("expected cache hit with lookupCount=1, got %d", *lookupCount)
	}

	// Non-admin cannot delete another user's token
	if err := Delete(res.ID, "u2", false); err == nil {
		t.Fatalf("expected non-admin delete of another user's token to fail")
	}

	// Owner can delete -> immediately evicts cache
	if err := Delete(res.ID, "u1", false); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := Authenticate(res.Token); err == nil {
		t.Fatalf("expected deleted token to fail authentication immediately")
	}

	// Deactivated user's token is rejected
	res2, err := Create("bob-token", &ginparam.UserInfo{UserID: "u2", Username: "bob"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	users["u2"].Activate = false
	if _, err := Authenticate(res2.Token); err == nil {
		t.Fatalf("expected deactivated user's token to be rejected")
	}

	// QueryList scoping
	count, list, err := QueryList(&ginparam.ListOption{Page: 1, PageSize: 10}, "u2")
	if err != nil || count != 1 || len(list) != 1 || list[0].Name != "bob-token" {
		t.Fatalf("unexpected QueryList result: count=%d len=%d err=%v", count, len(list), err)
	}
}

func bytesContains(b []byte, sub string) bool {
	return len(sub) > 0 && len(b) >= len(sub) && stringContains(string(b), sub)
}

func stringContains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
