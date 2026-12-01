package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/gorilla/sessions"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/pkg/ginparam"
	"github.com/open-cmi/gobase/pkg/memstore"
	"github.com/open-cmi/gobase/pkg/redistore"
)

var redisStore *redistore.RediStore
var memoryStore *memstore.MemStore

func GetSession(c *gin.Context) (*sessions.Session, error) {
	if redisStore != nil {
		return redisStore.Get(c.Request, "koa")
	}
	return memoryStore.Get(c.Request, "koa")
}

func userMapToInfo(m map[string]interface{}) *ginparam.UserInfo {
	if m == nil {
		return nil
	}
	info := &ginparam.UserInfo{}
	if v, ok := m["id"].(string); ok {
		info.UserID = v
	}
	if v, ok := m["username"].(string); ok {
		info.Username = v
	}
	if v, ok := m["email"].(string); ok {
		info.Email = v
	}
	if v, ok := m["role"].(string); ok {
		info.Role = v
	}
	switch v := m["status"].(type) {
	case int:
		info.Status = v
	case float64:
		info.Status = int(v)
	}
	return info
}

// SessionMiddleware func
func SessionMiddleware(r *gin.Engine) {
	r.Use(func(c *gin.Context) {
		session, _ := GetSession(c)

		// Save it before we write to the response/return from the handler.
		c.Set("session", session)
		sessions.Save(c.Request, c.Writer)
		user, ok := session.Values["user"]
		if ok {
			c.Set("user", user)
			switch u := user.(type) {
			case *ginparam.UserInfo:
				ginparam.SetUserInfo(c, u)
			case ginparam.UserInfo:
				ginparam.SetUserInfo(c, &u)
			case map[string]interface{}:
				ginparam.SetUserInfo(c, userMapToInfo(u))
			}
		}
		c.Next()
	})
}

func JWTMiddleware(r *gin.Engine) {

	r.Use(func(c *gin.Context) {
		// 这里校验token
		tokenstr := c.Request.Header.Get("Authorization")
		if strings.HasPrefix(tokenstr, "Bearer ") {
			token := strings.TrimPrefix(tokenstr, "Bearer ")

			// 这里做验证
			claims, err := ParseAuthToken(token)
			if err != nil {
				logger.Errorf("parse auth token: %s\n", err.Error())
			} else if claims != nil {
				user := make(map[string]interface{})
				user["username"] = claims.Username
				user["id"] = claims.UserID
				user["email"] = claims.Email
				user["role"] = claims.Role
				user["status"] = claims.Status
				c.Set("user", user)
				ginparam.SetUserInfo(c, &claims.UserInfo)
			}
		}
		c.Next()
	})
}

// AuthMiddleware func
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if ginparam.GetUserInfo(c) == nil {
			if _, exist := c.Get("user"); !exist {
				c.String(http.StatusUnauthorized, "authenticate is required")
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

func DefaultMiddleware(r *gin.Engine) {
	r.Use(LoggerWithConfig(LoggerConfig{
		Logger: logger.GetLogger(),
	}), gin.Recovery())
}

type JWTClaims struct {
	ginparam.UserInfo
	jwt.RegisteredClaims
}

func ParseAuthToken(token string) (*JWTClaims, error) {
	tokenClaims, err := jwt.ParseWithClaims(token, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte("gobase"), nil
	})

	if err != nil {
		return nil, err
	}

	if tokenClaims != nil {
		if claims, ok := tokenClaims.Claims.(*JWTClaims); ok && tokenClaims.Valid {
			return claims, nil
		}
	}

	return nil, err
}

func GenerateAuthToken(username string, id string, email string, role string, status int, expireDay int) (string, error) {
	nowTime := time.Now()
	expireTime := nowTime.Add(3600 * 24 * (time.Duration)(expireDay) * time.Second)
	issuer := "gobase"
	claims := JWTClaims{
		UserInfo: ginparam.UserInfo{
			UserID:   id,
			Username: username,
			Role:     role,
			Email:    email,
			Status:   status,
		},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireTime),
			Issuer:    issuer,
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("gobase"))
	if err != nil {
		return "", err
	}

	return token, nil
}
