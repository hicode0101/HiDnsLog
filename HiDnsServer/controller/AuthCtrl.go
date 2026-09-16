package controller

import (
	"HiDnsServer/constants"
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/services"
	"HiDnsServer/utils"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthCtrl struct {
}

func (_self *AuthCtrl) RegisterRouter(router *gin.Engine) {

	router.POST("/authLogin", _self.AuthLogin)
}

func (_self *AuthCtrl) AuthLogin(c *gin.Context) {
	//userName := c.DefaultPostForm("userName", "")
	//passWord := c.DefaultPostForm("passWord", "")

	body := c.Request.Body
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		logger.Warn("Request Body empty.")
	} else {
		//logger.Debug("Request Body：", string(bodyBytes))
	}

	var loginForm models.LoginForm
	err = utils.Json.FromJson(bodyBytes, &loginForm)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "登录请求数据非法",
		})
		return
	}

	userName := loginForm.UserName
	passWord := loginForm.PassWord

	logger.Debug("请求登录，userName：", userName, " ip：", c.ClientIP())

	if utils.String.IsEmptyStr(userName) {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "用户名不能为空",
		})
		return
	}

	if utils.String.IsEmptyStr(passWord) {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "密码不能为空",
		})
		return
	}

	userName = utils.String.FilterSpecialChar(userName)

	//账号锁定，安全策略检查
	uKey := fmt.Sprint("user_login_", userName)

	cacItem, _ := services.MemCache.Value(uKey)
	if cacItem != nil {
		loginFail := cacItem.Data().(*models.LoginFail)

		diff := utils.Date.DifferMilsec(time.Now(), loginFail.FailTime.Add(3600*time.Second))

		if loginFail.FailCount >= 5 && diff > 0 {
			c.JSON(http.StatusOK, gin.H{
				"code":       3,
				"msg":        "连续 5 次登录错误，锁定中",
				"leftMilsec": diff,
			})
			return
		}
	}

	sysUser := services.DbSysServicesS.GetSysUserByUserName(userName)
	if sysUser == nil || sysUser.UserId == 0 {
		//记录登录失败检查到全局缓存
		var loginFail *models.LoginFail
		if cacItem == nil {
			loginFail = &models.LoginFail{FailCount: 1, FailTime: time.Now(), Geoip: c.ClientIP()}
			services.MemCache.Add(uKey, 4000*time.Second, loginFail)
		} else {
			loginFail = cacItem.Data().(*models.LoginFail)
			loginFail.FailTime = time.Now()
			loginFail.FailCount++
			loginFail.Geoip = c.ClientIP()
			services.MemCache.Add(uKey, 4000*time.Second, loginFail)

		}

		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "用户登录失败",
		})
		return
	}

	_passWord := utils.Crypto.GetMd5(passWord)

	if sysUser.PassWord != _passWord {

		//记录登录失败检查到全局缓存
		var loginFail *models.LoginFail
		if cacItem == nil {
			loginFail = &models.LoginFail{FailCount: 1, FailTime: time.Now(), Geoip: c.ClientIP()}
			services.MemCache.Add(uKey, 4000*time.Second, loginFail)
		} else {
			loginFail = cacItem.Data().(*models.LoginFail)
			loginFail.FailTime = time.Now()
			loginFail.FailCount++
			loginFail.Geoip = c.ClientIP()
			services.MemCache.Add(uKey, 4000*time.Second, loginFail)

		}

		leftTime := 10 - loginFail.FailCount
		if leftTime > 0 {
			c.JSON(http.StatusOK, gin.H{
				"code":     3,
				"msg":      fmt.Sprint("登录失败，剩余 ", leftTime, " 次，之后将禁止登录"),
				"leftTime": leftTime,
			})
			return
		} else {
			//记录失败日志
			services.DbSysServicesS.SysLog(sysUser.UserId, sysUser.UserName, constants.LoginFailed, c.ClientIP(), "连续密码错误")

			//
			c.JSON(http.StatusOK, gin.H{
				"code": 3,
				"msg":  "失败次数达到上限，锁定一小时内禁止登录",
			})
			return
		}

		//

	}

	//登录成功，清空缓存
	services.MemCache.Delete(uKey)

	//登录成功后，记录登录日志
	services.DbSysServicesS.SysLog(sysUser.UserId, sysUser.UserName, constants.Login, c.ClientIP(), "Login success")

	token := services.JwtAuthS.GenToken(sysUser.UserName)
	isSuper := sysUser.SuperUser

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "token": token, "isSuper": isSuper})
}
