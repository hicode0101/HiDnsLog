package controller

import (
	"net/http"

	"HiDnsLog/models"
	"HiDnsLog/services"

	"github.com/gin-gonic/gin"
	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-utils/utils"
)

// AuthCtrl 认证控制器：登录 / 退出。
// 登录失败锁定策略（防恶意爆破）：连续失败 10 次锁定 1 小时禁止登录，
// 锁定过期后计数重置；每次失败响应都携带剩余可尝试次数（见 CacheService）
type AuthCtrl struct {
	BaseAuthCtrl
}

func (_self *AuthCtrl) RegisterRouter(router *gin.Engine) {
	router.POST("/api/auth/login", _self.Login)
	router.POST("/api/auth/logout", _self.Logout)
}

// Login 用户登录：校验锁定状态 → 校验用户名密码 → 签发 JWT
func (_self *AuthCtrl) Login(c *gin.Context) {
	var loginForm models.LoginReq
	if err := _self.BindJSON(c, &loginForm); err != nil {
		_self.fail(c, "invalid login request")
		return
	}

	userName := utils.String.FilterSpecialChar(utils.String.Trim(loginForm.UserName))
	passWord := loginForm.PassWord

	logger.Debug("Request login, userName：", userName, " ip：", c.ClientIP())

	if utils.String.IsBlank(userName) || utils.String.IsBlank(passWord) {
		_self.fail(c, "username or password is empty")
		return
	}

	//账号锁定检查（安全策略）
	locked, leftMilsec := services.CacheS.CheckLoginLocked(userName)
	if locked {
		c.JSON(http.StatusOK, gin.H{
			"code":       3,
			"msg":        "account locked, too many failed attempts",
			"leftMilsec": leftMilsec,
		})
		return
	}

	sysUser := services.DbS.GetSysUserByUserName(userName)
	if sysUser == nil || sysUser.UserId == 0 {
		services.CacheS.RecordLoginFail(userName, c.ClientIP())
		_self.respondLoginFail(c, userName)
		return
	}

	if sysUser.PassWord != utils.Crypto.MD5(passWord) {
		services.CacheS.RecordLoginFail(userName, c.ClientIP())

		if locked, leftMilsec := services.CacheS.CheckLoginLocked(userName); locked {
			//失败次数达到上限，记录失败日志并进入 1 小时锁定
			services.SysS.SysLog(sysUser.UserId, sysUser.UserName, models.LogTypeLoginFailed, c.ClientIP(), "login locked (too many failed attempts)")
			c.JSON(http.StatusOK, gin.H{
				"code":       3,
				"msg":        "failed attempts exceeded, locked for one hour",
				"leftMilsec": leftMilsec,
			})
			return
		}

		_self.respondLoginFail(c, userName)
		return
	}

	//禁用用户禁止登录（Status:0 禁用 1 启用）；密码校验通过后再判，避免向未持密者泄露账号状态
	if sysUser.Status == 0 {
		services.SysS.SysLog(sysUser.UserId, sysUser.UserName, models.LogTypeLoginFailed, c.ClientIP(), "login denied (user disabled)")
		c.JSON(http.StatusOK, gin.H{"code": 2, "msg": "user disabled"})
		return
	}

	//登录成功，清空失败缓存
	services.CacheS.ClearLoginFail(userName)

	//记录登录日志
	services.SysS.SysLog(sysUser.UserId, sysUser.UserName, models.LogTypeLogin, c.ClientIP(), "Login success")

	token := services.JwtAuthS.GenToken(sysUser.UserName)

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "token": token, "isSuper": sysUser.SuperUser})
}

// respondLoginFail 普通登录失败响应：携带剩余可尝试次数，
// 让前端能提示"还剩 N 次机会"，策略对用户可见（用户不存在与密码错误响应一致，防用户名枚举）
// userName 须为 Login 中已标准化的用户名，与失败计数缓存 key 一致
func (_self *BaseAuthCtrl) respondLoginFail(c *gin.Context, userName string) {
	c.JSON(http.StatusOK, gin.H{
		"code":     1,
		"msg":      "login failed",
		"leftTime": services.CacheS.RemainingLoginAttempts(userName),
	})
}

// Logout 退出登录：token 主动失效（加入黑名单）
func (_self *AuthCtrl) Logout(c *gin.Context) {
	var logoutForm models.LogoutReq
	if err := _self.BindJSON(c, &logoutForm); err != nil || utils.String.IsBlank(logoutForm.Token) {
		//无 token 也返回成功：幂等，前端清本地状态即可
		_self.ok(c, nil)
		return
	}

	services.JwtAuthS.ExpireToken(logoutForm.Token)
	logger.Debug("Logout, token expired")

	_self.ok(c, nil)
}
