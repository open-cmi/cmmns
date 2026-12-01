package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sync"
	"time"
	"unicode"

	"github.com/dchest/captcha"
	"github.com/go-redis/redis/v8"
	"github.com/gorilla/sessions"
	"github.com/open-cmi/cmmns/module/token"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/rdb"
	"github.com/open-cmi/gobase/pkg/ginparam"

	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/rbac"
	"github.com/open-cmi/cmmns/module/user"

	"github.com/gin-gonic/gin"
)

type loginTriedEntry struct {
	count    int
	expireAt time.Time
}

const (
	maxMemLoginTriedEntries = 10000
	ipLoginMaxTried         = 10
)

var (
	memLoginTriedMu sync.Mutex
	memLoginTried   = make(map[string]loginTriedEntry)
)

func cleanupMemLoginTriedLocked(now time.Time) {
	for k, entry := range memLoginTried {
		if now.After(entry.expireAt) {
			delete(memLoginTried, k)
		}
	}
}

func buildLoginTriedKey(username string) string {
	return fmt.Sprintf("login_tried_%s", username)
}

func buildIPLoginTriedKey(ip string) string {
	return fmt.Sprintf("login_tried_ip_%s", ip)
}

func getLoginTriedByKey(key string) (int, error) {
	rcli := rdb.GetClient(0)
	if rcli == nil {
		memLoginTriedMu.Lock()
		defer memLoginTriedMu.Unlock()

		entry, ok := memLoginTried[key]
		if !ok {
			return 0, nil
		}
		if time.Now().After(entry.expireAt) {
			delete(memLoginTried, key)
			return 0, nil
		}
		return entry.count, nil
	}

	tried, err := rcli.Conn.Get(context.TODO(), key).Int()
	if err != nil {
		if err == redis.Nil {
			return 0, nil
		}
		rcli.Reconnect()
		return 0, errors.New("rdb is not available now")
	}
	return tried, nil
}

func setLoginTriedByKey(key string, count int, ttl time.Duration) error {
	rcli := rdb.GetClient(0)
	if rcli == nil {
		now := time.Now()
		memLoginTriedMu.Lock()
		defer memLoginTriedMu.Unlock()

		if len(memLoginTried) >= maxMemLoginTriedEntries {
			cleanupMemLoginTriedLocked(now)
			if _, exists := memLoginTried[key]; !exists && len(memLoginTried) >= maxMemLoginTriedEntries {
				return nil
			}
		}

		memLoginTried[key] = loginTriedEntry{
			count:    count,
			expireAt: now.Add(ttl),
		}
		return nil
	}

	return rcli.Conn.Set(context.TODO(), key, count, ttl).Err()
}

func clearLoginTriedByKey(key string) {
	rcli := rdb.GetClient(0)
	if rcli == nil {
		memLoginTriedMu.Lock()
		delete(memLoginTried, key)
		memLoginTriedMu.Unlock()
		return
	}

	_ = rcli.Conn.Del(context.TODO(), key).Err()
}

func GetLoginTried(username string) (int, error) {
	return getLoginTriedByKey(buildLoginTriedKey(username))
}

func SetLoginTried(username string, count int, ttl time.Duration) error {
	return setLoginTriedByKey(buildLoginTriedKey(username), count, ttl)
}

func ClearLoginTried(username string) {
	clearLoginTriedByKey(buildLoginTriedKey(username))
}

func GetIPLoginTried(ip string) (int, error) {
	return getLoginTriedByKey(buildIPLoginTriedKey(ip))
}

func SetIPLoginTried(ip string, count int, ttl time.Duration) error {
	return setLoginTriedByKey(buildIPLoginTriedKey(ip), count, ttl)
}

func ClearIPLoginTried(ip string) {
	clearLoginTriedByKey(buildIPLoginTriedKey(ip))
}

// CheckAuth get userinfo
func CheckAuth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

var PasswordComplexRegexp *regexp.Regexp

func VerifyPasswordRule(str string, minLen, maxLen int) error {
	var (
		isUpper   = false
		isLower   = false
		isNumber  = false
		isSpecial = false
	)

	if len(str) < minLen || len(str) > maxLen {
		return errors.New("the password must contain uppercase and lowercase letters, numbers or punctuation, and must be 6-30 digits long. ")
	}

	for _, s := range str {
		switch {
		case unicode.IsUpper(s):
			isUpper = true
		case unicode.IsLower(s):
			isLower = true
		case unicode.IsNumber(s):
			isNumber = true
		case unicode.IsPunct(s) || unicode.IsSymbol(s):
			isSpecial = true
		default:
		}
	}

	if (isUpper && isLower) && (isNumber || isSpecial) {
		return nil
	}
	return errors.New("the password must contain uppercase and lowercase letters, numbers or punctuation, and must be 6-30 digits long. ")
}

func ChangePassword(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	var apimsg user.ChangePasswordMsg
	if err := c.ShouldBindJSON(&apimsg); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	usermap := ginparam.GetUser(c)
	if usermap == nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": 1,
			"msg": i18n.Sprintf("user is not existing"),
		})
		ah.InsertOperationLog(i18n.Sprintf("change password"), false)
		return
	}

	if apimsg.NewPassword != apimsg.ConfirmPassword {
		c.JSON(http.StatusOK, gin.H{
			"ret": 1,
			"msg": i18n.Sprintf("password confirmation doesn't match the password"),
		})

		ah.InsertOperationLog(i18n.Sprintf("change password"), false)
		return
	}

	userID, _ := usermap["id"].(string)
	if !user.VerifyPasswordByID(userID, apimsg.OldPassword) {
		c.JSON(http.StatusOK, gin.H{
			"ret": 1,
			"msg": i18n.Sprintf("user password verify failed"),
		})

		ah.InsertOperationLog(i18n.Sprintf("change password"), false)
		return
	}
	err := VerifyPasswordRule(apimsg.NewPassword, 8, 30)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": 1,
			"msg": i18n.Sprintf(err.Error()),
		})

		ah.InsertOperationLog(i18n.Sprintf("change password"), false)
		return
	}
	err = user.ChangePassword(userID, apimsg.NewPassword)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": 1,
			"msg": i18n.Sprintf("change password failed"),
		})

		ah.InsertOperationLog(i18n.Sprintf("change password"), false)
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("change password"), true)
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

// List list user
func List(c *gin.Context) {
	query := ginparam.ParseListOption(c)
	var filter user.QueryFilter
	username := c.Query("username")
	if username != "" {
		filter.Username = username
	}

	count, users, err := user.QueryList(&query, &filter)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": 1,
			"msg": i18n.Sprintf("list users failed"),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
		"data": map[string]interface{}{
			"count":   count,
			"results": users,
		},
	})
}

// Get get user by id
func Get(c *gin.Context) {

	id := c.Param("id")
	user := user.Get(id)
	if user == nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": -1,
			"msg": i18n.Sprintf("user is not existing"),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "data": user})
}

// Login login user
func Login(c *gin.Context) {
	var apimsg user.LoginMsg
	if err := c.ShouldBindJSON(&apimsg); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	// 验证验证码的有效性
	if !apimsg.IgnoreCaptcha && !captcha.VerifyString(apimsg.CaptchaID, apimsg.Captcha) {
		c.JSON(http.StatusOK, gin.H{"ret": -2, "msg": "captcha is incorrect"})
		return
	}

	clientIP := c.ClientIP()
	ipTried, err := GetIPLoginTried(clientIP)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -3, "msg": err.Error()})
		return
	}
	if ipTried >= ipLoginMaxTried {
		logger.Warnf("ip %s has been locked\n", clientIP)
		c.JSON(http.StatusOK, gin.H{"ret": -5, "msg": i18n.Sprintf("your account has been locked, please try again 10 miniutes later")})
		return
	}

	tried, err := GetLoginTried(apimsg.UserName)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -3, "msg": err.Error()})
		return
	}

	if tried >= user.UserLoginMaxTried {
		logger.Warnf("account %s has been locked\n", apimsg.UserName)
		c.JSON(http.StatusOK, gin.H{"ret": -5, "msg": i18n.Sprintf("your account has been locked, please try again 10 miniutes later")})
		return
	}

	ah := auditlog.NewAuditHandler(c)

	userinfo, err := user.Login(&apimsg)
	if err != nil {
		// 如果登陆失败
		ipTried++
		_ = SetIPLoginTried(clientIP, ipTried, 10*time.Minute)

		userExists := !errors.Is(err, sql.ErrNoRows)
		if userExists {
			tried++
			_ = SetLoginTried(apimsg.UserName, tried, 10*time.Minute)
		}

		if ipTried >= ipLoginMaxTried || (userExists && tried >= user.UserLoginMaxTried) {
			c.JSON(http.StatusOK, gin.H{"ret": -7, "msg": i18n.Sprintf("your account has been locked, please try again 10 miniutes later")})
			ah.InsertLoginLog(apimsg.UserName, i18n.Sprintf("login"), false)
			return
		}

		left := ipLoginMaxTried - ipTried
		if userExists && user.UserLoginMaxTried-tried < left {
			left = user.UserLoginMaxTried - tried
		}
		c.JSON(http.StatusOK, gin.H{"ret": -6, "msg": i18n.Sprintf("username and password not match, you have %d times tried left", left)})
		return
	}

	if tried > 0 {
		ClearLoginTried(apimsg.UserName)
	}
	if ipTried > 0 {
		ClearIPLoginTried(clientIP)
	}

	var perms []string = []string{}
	perms, _ = rbac.GetRolePerms(userinfo.Role)
	if perms == nil {
		perms = []string{}
	}
	userinfo.Perms = perms

	s, _ := c.Get("session")
	session, ok := s.(*sessions.Session)
	if ok {
		session.Values["user"] = map[string]interface{}{
			"username": userinfo.UserName,
			"id":       userinfo.ID,
			"email":    userinfo.Email,
			"status":   userinfo.Status,
			"role":     userinfo.Role,
			"perms":    perms,
		}
		// if handler change session, save it
		session.Save(c.Request, c.Writer)
	}

	// 写日志操作
	ah.InsertLoginLog(userinfo.UserName, i18n.Sprintf("login"), true)

	c.JSON(http.StatusOK, gin.H{
		"ret":   0,
		"msg":   "",
		"perms": perms,
		"data":  *userinfo,
	})

}

func Logout(c *gin.Context) {
	sess, _ := c.Get("session")
	session := sess.(*sessions.Session)

	ah := auditlog.NewAuditHandler(c)
	ah.InsertOperationLog(i18n.Sprintf("logout"), true)

	session.Options.MaxAge = -1 // aged
	delete(session.Values, "user")
	session.Save(c.Request, c.Writer)

	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

// Create create user
func Create(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	var apimsg user.CreateMsg
	if err := c.ShouldBindJSON(&apimsg); err != nil {
		ah.InsertOperationLog(i18n.Sprintf("create user"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	err := user.Create(&apimsg)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("create user %s", apimsg.UserName), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("create user %s", apimsg.UserName), true)

	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

// Delete delete user
func Delete(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	userMap := ginparam.GetUser(c)
	if userMap == nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": -1,
			"msg": i18n.Sprintf("user is not existing"),
		})
		ah.InsertOperationLog(i18n.Sprintf("delete user"), false)
		return
	}

	var apimsg user.DeleteUserRequest
	if err := c.ShouldBindJSON(&apimsg); err != nil {
		ah.InsertOperationLog(i18n.Sprintf("delete user"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	id := apimsg.ID
	userID, _ := userMap["id"].(string)
	if id == userID {
		c.JSON(http.StatusOK, gin.H{
			"ret": -1,
			"msg": i18n.Sprintf("can't delete youself"),
		})
		ah.InsertOperationLog(i18n.Sprintf("delete user"), false)
		return
	}

	role, _ := userMap["role"].(string)
	if role != "admin" {
		c.JSON(http.StatusOK, gin.H{
			"ret": -1,
			"msg": i18n.Sprintf("no permission"),
		})
		ah.InsertOperationLog(i18n.Sprintf("delete user"), false)
		return
	}

	err := user.Delete(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": -1,
			"msg": err.Error(),
		})
		ah.InsertOperationLog(i18n.Sprintf("delete user"), false)
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("delete user"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func CreateToken(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	var req token.CreateTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("create token"), false)
		return
	}

	user := ginparam.GetUser(c)
	if user == nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "user data is empty"})
		ah.InsertOperationLog(i18n.Sprintf("create token"), false)
		return
	}

	username, _ := user["username"].(string)
	userid, _ := user["id"].(string)
	email, _ := user["email"].(string)
	role, _ := user["role"].(string)
	status, _ := user["status"].(string)
	err := token.CreateToken(req.Name, username, userid, email, role, status, req.ExpireDay)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "create token failed"})
		ah.InsertOperationLog(i18n.Sprintf("create token"), false)
		return
	}
	m := token.GetTokenRecord(req.Name)
	if m == nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "get token failed"})
		ah.InsertOperationLog(i18n.Sprintf("get token"), false)
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("create token"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "token": m.Token})
}

func DeleteToken(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	var req token.DeleteTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("delete token"), false)
		return
	}

	err := token.DeleteAuthToken(req.Name)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "delete token failed"})
		ah.InsertOperationLog(i18n.Sprintf("delete token"), false)
		return
	}
	ah.InsertOperationLog(i18n.Sprintf("delete token"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func Edit(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	var req user.EditMsg
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("edit user"), false)
		return
	}
	err := user.Edit(&req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("edit user %s", req.Username), false)
		return
	}
	ah.InsertOperationLog(i18n.Sprintf("edit user %s", req.Username), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func ResetPassword(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	var req user.ResetPasswdRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("reset password"), false)
		return
	}
	usermap := ginparam.GetUser(c)
	if usermap == nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": 1,
			"msg": i18n.Sprintf("user is not existing"),
		})
		ah.InsertOperationLog(i18n.Sprintf("reset password"), false)
		return
	}

	err := user.ResetPasswd(&req)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("reset password"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	ah.InsertOperationLog(i18n.Sprintf("reset password"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func QueryTokenList(c *gin.Context) {
	query := ginparam.ParseListOption(c)

	count, tokens, err := token.QueryTokenList(&query)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": 1,
			"msg": i18n.Sprintf("list tokens failed"),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
		"data": map[string]interface{}{
			"count":   count,
			"results": tokens,
		},
	})
}

// v1 user适用于普通的后台管理系统，用户由管理员创建管理，不支持自注册用户
func init() {
	rbac.RegisterMustAuthRouter("user", "/api/user/v1")

	// user manager
	rbac.MustAuthAPI("user", "GET", "/", List, rbac.PermCode("cmmns:user", rbac.PermView))
	rbac.MustAuthAPI("user", "POST", "/", Create, rbac.PermCode("cmmns:user", rbac.PermWrite))
	rbac.MustAuthAPI("user", "POST", "/reset-passwd/", ResetPassword, rbac.PermCode("cmmns:user", rbac.PermWrite))
	rbac.MustAuthAPI("user", "GET", "/:id", Get, rbac.PermCode("cmmns:user", rbac.PermView))
	rbac.MustAuthAPI("user", "POST", "/edit/", Edit, rbac.PermCode("cmmns:user", rbac.PermWrite))
	rbac.MustAuthAPI("user", "POST", "/delete/", Delete, rbac.PermCode("cmmns:user", rbac.PermDelete))

	// api token
	rbac.MustAuthAPI("user", "POST", "/jwt-token/", CreateToken, rbac.PermCode("cmmns:token", rbac.PermWrite))
	rbac.MustAuthAPI("user", "POST", "/jwt-token/delete/", DeleteToken, rbac.PermCode("cmmns:token", rbac.PermDelete))
	rbac.MustAuthAPI("user", "GET", "/jwt-token/", QueryTokenList, rbac.PermCode("cmmns:token", rbac.PermView))

	// mine
	rbac.MustAuthAPI("user", "GET", "/checkauth/", CheckAuth)
	rbac.MustAuthAPI("user", "POST", "/change-passwd/", ChangePassword)
	rbac.MustAuthAPI("user", "POST", "/logout/", Logout)

	rbac.RegisterUnauthRouter("user", "/api/user/v1")
	rbac.UnauthAPI("user", "POST", "/login/", Login)
}
