package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/open-cmi/cmmns/module/user"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/webserver/auth"
	"github.com/open-cmi/gobase/pkg/ginparam"
	"github.com/open-cmi/gobase/pkg/sqlhelper"
)

const TokenPrefix = "apikey_"

var lookupUserFunc = user.Get

type CreateRequest struct {
	Name      string `json:"name" binding:"required"`
	ExpireDay int    `json:"expire_day"`
}

type CreateResult struct {
	APIToken
	Token string `json:"token"`
}

type DeleteRequest struct {
	ID string `json:"id" binding:"required"`
}

// HashToken returns the hex-encoded SHA-256 hash of a raw API token.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// GenerateRawToken generates a cryptographically random opaque token, its SHA-256 hash, and display prefix.
func GenerateRawToken() (raw string, hash string, prefix string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", err
	}
	raw = TokenPrefix + hex.EncodeToString(buf)
	hash = HashToken(raw)
	prefix = raw[:14]
	return raw, hash, prefix, nil
}

// Create generates and persists a new opaque API token, returning the raw token once.
func Create(name string, userInfo *ginparam.UserInfo, expireDay int) (*CreateResult, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("token name is required")
	}
	if userInfo == nil || userInfo.UserID == "" {
		return nil, errors.New("user info is required")
	}
	if expireDay < 0 || expireDay > 3650 {
		return nil, errors.New("expire_day must be between 0 and 3650")
	}

	raw, hash, prefix, err := GenerateRawToken()
	if err != nil {
		return nil, err
	}

	var expireTime int64
	if expireDay > 0 {
		expireTime = time.Now().Add(time.Duration(expireDay) * 24 * time.Hour).Unix()
	}

	m := NewAPIToken()
	m.Name = strings.TrimSpace(name)
	m.TokenHash = hash
	m.TokenPrefix = prefix
	m.UserID = userInfo.UserID
	m.Username = userInfo.Username
	m.ExpireTime = expireTime

	if err := m.Save(); err != nil {
		return nil, err
	}

	return &CreateResult{
		APIToken: *m,
		Token:    raw,
	}, nil
}

// QueryList lists API tokens, optionally scoped to a single userID.
func QueryList(option *ginparam.ListOption, userID string) (int, []APIToken, error) {
	db := getDBFunc()
	results := []APIToken{}
	if db == nil {
		return 0, results, errors.New("database not initialized")
	}

	var whereClause string
	var whereArgs []interface{}
	if userID != "" {
		whereClause = " where user_id=$1"
		whereArgs = append(whereArgs, userID)
	}

	var count int
	if err := db.QueryRow("select count(*) from api_token"+whereClause, whereArgs...).Scan(&count); err != nil {
		logger.Errorf("count api_token failed: %s\n", err.Error())
		return 0, results, errors.New("count api tokens failed")
	}

	columns := sqlhelper.ExtractDBColumns(APIToken{}, []string{})
	queryClause := fmt.Sprintf("select %s from api_token", strings.Join(columns, ","))
	finalClause := sqlhelper.BuildFinalClause(option, []string{"created_time", "expire_time", "name"})
	queryClause += whereClause + finalClause

	rows, err := db.Queryx(queryClause, whereArgs...)
	if err != nil {
		logger.Errorf("query api_token failed: %s\n", err.Error())
		return 0, results, errors.New("query api tokens failed")
	}
	defer rows.Close()

	for rows.Next() {
		var item APIToken
		if err := rows.StructScan(&item); err != nil {
			logger.Errorf("scan api_token failed: %s\n", err.Error())
			return 0, results, errors.New("scan api tokens failed")
		}
		results = append(results, item)
	}
	if err := rows.Err(); err != nil {
		return 0, results, err
	}

	return count, results, nil
}

// Delete revokes an API token by ID and evicts it from Redis cache.
func Delete(id string, actorUserID string, isAdmin bool) error {
	m := GetByID(id)
	if m == nil {
		return errors.New("api token not found")
	}
	if !isAdmin && m.UserID != actorUserID {
		return errors.New("no permission")
	}
	if err := m.Remove(); err != nil {
		return err
	}
	cacheDelete(m.TokenHash)
	return nil
}

// Authenticate validates an opaque API token using Redis cache with SQL DB fallback.
func Authenticate(rawToken string) (*ginparam.UserInfo, error) {
	if !strings.HasPrefix(rawToken, TokenPrefix) {
		return nil, errors.New("invalid api token format")
	}

	hash := HashToken(rawToken)
	now := time.Now().Unix()

	if cached, ok := cacheGet(hash); ok {
		if cached.ExpireTime > 0 && cached.ExpireTime <= now {
			cacheDelete(hash)
			return nil, errors.New("api token expired")
		}
		info := cached.UserInfo
		return &info, nil
	}

	rec := GetByHash(hash)
	if rec == nil {
		return nil, errors.New("api token not found")
	}
	if rec.ExpireTime > 0 && rec.ExpireTime <= now {
		return nil, errors.New("api token expired")
	}

	u := lookupUserFunc(rec.UserID)
	if u == nil {
		return nil, errors.New("token owner not found")
	}
	if !u.Activate {
		return nil, errors.New("token owner is deactivated")
	}

	info := ginparam.UserInfo{
		UserID:   u.ID,
		Username: u.UserName,
		Role:     u.Role,
		Status:   u.Status,
	}
	cacheSet(hash, &cachedAuth{
		UserInfo:   info,
		ExpireTime: rec.ExpireTime,
	})
	return &info, nil
}

// Authenticator implements auth.Authenticator for Bearer opaque API tokens.
type Authenticator struct{}

var _ auth.Authenticator = (*Authenticator)(nil)

// New returns an opaque API token auth.Authenticator.
func New() auth.Authenticator {
	return &Authenticator{}
}

// Authenticate extracts and verifies a Bearer opaque API token from the HTTP request.
func (a *Authenticator) Authenticate(r *http.Request) (*ginparam.UserInfo, error) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, nil
	}
	raw := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if raw == "" {
		return nil, nil
	}
	return Authenticate(raw)
}
