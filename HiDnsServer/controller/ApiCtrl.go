package controller

import (
	"HiDnsServer/constants"
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/services"
	"HiDnsServer/utils"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/miekg/dns"
)

type ApiCtrl struct {
}

func (_self *ApiCtrl) RegisteRouter(router *gin.Engine) {

	apiGroup := router.Group("/api")

	//JWT统一验证和拦截
	apiGroup.Use(_self.AuthIntercepter())

	apiGroup.POST("/Logout", _self.Logout)
	apiGroup.POST("/ChangePwd", _self.ChangePwd)
	apiGroup.POST("/FindDnsLogs", _self.FindDnsLogs)
	apiGroup.POST("/FindDomainList", _self.FindDomainList)
	apiGroup.POST("/UpdateDomain", _self.UpdateDomain)
	apiGroup.POST("/DeleteDomain", _self.DeleteDomain)

	apiGroup.POST("/DelDnsLog", _self.DelDnsLog)
	apiGroup.POST("/ClearAllDnsLog", _self.ClearAllDnsLog)
	apiGroup.POST("/LoadVersionInfo", _self.LoadVersionInfo)
	apiGroup.POST("/LoadOthersData", _self.LoadOthersData)
	apiGroup.POST("/ChangeDnsForward", _self.ChangeDnsForward)

	apiGroup.POST("/FindSysUserList", _self.FindSysUserList)
	apiGroup.POST("/FindSysLogList", _self.FindSysLogList)

}

func (_self *ApiCtrl) AuthIntercepter() gin.HandlerFunc {
	return func(context *gin.Context) {

		// 从请求头中获取 Authorization 字段
		authHeader := context.GetHeader("Authorization")
		if authHeader == "" {
			logger.ErrorMsg("Authorization header is missing")
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "Authorization header is missing"})
			context.Abort()
			return
		}
		// 检查 Authorization 字段格式是否为 "Bearer <token>"
		parts := utils.String.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			logger.ErrorMsg("invalid authorization header format")
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "invalid authorization header format"})
			context.Abort()
			return
		}

		token := parts[1]
		valid, claims := services.JwtAuthS.CheckToken(token)
		if !valid {
			logger.Warn("invalid token：", token)
			context.JSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "msg": "invalid token"})
			context.Abort()
			return
		}

		// 将用户名存储到上下文，方便后续处理使用
		context.Set("userName", claims["sub"])
		context.Next()
	}
}

func (_self *ApiCtrl) CheckSuperUser(c *gin.Context) bool {
	//从当前上下文中取用户名
	userName, exist := c.Get("userName")
	if !exist {
		return false
	}

	//从数据库中查询用户权限
	sysUser := services.DbServicesS.GetSysUserByUserName(userName.(string))
	if sysUser == nil || sysUser.UserId == 0 {
		return false
	}

	return sysUser.SuperUser
}

func (_self *ApiCtrl) Logout(c *gin.Context) {
	body := c.Request.Body
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		logger.Warn("Request Body empty.")
	} else {
		logger.Debug("Request Body：", string(bodyBytes))
	}

	var logoutForm models.LogoutForm
	err = utils.Json.FromJson(bodyBytes, &logoutForm)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求数据非法",
		})
		return
	}

	token := logoutForm.Token
	services.JwtAuthS.ExpireToken(token)
	logger.Debug("退出登录，token：", token)

	c.IndentedJSON(200, gin.H{
		"code": 0,
		"msg":  "success",
	})

}

func (_self *ApiCtrl) BindReqParam(c *gin.Context, reqForm interface{}) error {
	body := c.Request.Body
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		return err
	}

	err = utils.Json.FromJson(bodyBytes, reqForm)

	return err
}

func (_self *ApiCtrl) ChangePwd(c *gin.Context) {
	var reqForm models.ChangePwdForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	//从当前上下文中取用户名
	userName, exist := c.Get("userName")
	if !exist {
		logger.ErrorMsg("获取用户名失败：", exist)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "获取用户名失败",
		})
		return
	}

	if utils.String.IsEmptyStr(reqForm.CurrPassword) {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "原密码不能为空",
		})
		return
	}

	if utils.String.IsEmptyStr(reqForm.NewPassword) {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "新密码不能为空",
		})
		return
	}

	_CurrPasswordMd5 := utils.Crypto.GetMd5(reqForm.CurrPassword)
	_NewPasswordMd5 := utils.Crypto.GetMd5(reqForm.NewPassword)

	sysUser := services.DbServicesS.GetSysUserByUserName(userName.(string))
	if sysUser == nil || sysUser.UserId == 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "当前用户数据异常",
		})
		return
	}

	if sysUser.PassWord != _CurrPasswordMd5 {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "原密码错误",
		})
		return
	}

	err = services.DbServicesS.ChangePwdByUserName(sysUser.UserName, _NewPasswordMd5)
	if err != nil {
		logger.Error("修改密码失败：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "修改密码失败",
		})
		return
	}

	services.DbServicesS.SysLog(sysUser.UserId, sysUser.UserName, constants.UserOperation, c.ClientIP(), "修改密码")

	c.IndentedJSON(200, gin.H{
		"code": 0,
		"msg":  "success",
	})
}

func (_self *ApiCtrl) FindSysUserList(c *gin.Context) {

	if !_self.CheckSuperUser(c) {
		logger.ErrorMsg("权限不足")
		c.JSON(http.StatusForbidden, gin.H{
			"code": 1,
			"msg":  "权限不足",
		})
		return
	}

	var reqForm models.FindKeyWordForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("查询请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	keyWord := reqForm.KeyWord
	pageData := services.DbServicesS.ListSysUserByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "UserId",
		Direction: "DESC",
	}, keyWord, "", -1)

	c.IndentedJSON(200, gin.H{
		"code":     0,
		"msg":      "success",
		"pageData": pageData,
	})

}

func (_self *ApiCtrl) FindSysLogList(c *gin.Context) {

	if !_self.CheckSuperUser(c) {
		logger.ErrorMsg("权限不足")
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "权限不足",
		})
		return
	}

	var reqForm models.FindKeyWordForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("查询请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	keyWord := reqForm.KeyWord
	pageData := services.DbServicesS.ListSysLogByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "LogId",
		Direction: "DESC",
	}, keyWord, -1)

	c.IndentedJSON(200, gin.H{
		"code":     0,
		"msg":      "success",
		"pageData": pageData,
	})

}

func (_self *ApiCtrl) FindDnsLogs(c *gin.Context) {

	var reqForm models.FindDnsLogsForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("查询请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	domain := reqForm.Domain
	pageData := services.DbServicesS.ListDnsLogByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "LogTime",
		Direction: "DESC",
	}, domain)

	c.IndentedJSON(200, gin.H{
		"code":     0,
		"msg":      "success",
		"pageData": pageData,
	})

}

func (_self *ApiCtrl) FindDomainList(c *gin.Context) {

	var reqForm models.FindDomainForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("查询请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	domain := reqForm.Domain
	dnsType := reqForm.DnsType
	pageData := services.DbServicesS.ListDomainDnsByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "LastUpdate",
		Direction: "DESC",
	}, domain, dnsType)

	c.IndentedJSON(200, gin.H{
		"code":     0,
		"msg":      "success",
		"pageData": pageData,
	})

}

func (_self *ApiCtrl) DeleteDomain(c *gin.Context) {
	var reqForm models.DelDomainDnsForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	//从当前上下文中取用户名
	userName, exist := c.Get("userName")
	if !exist {
		logger.ErrorMsg("获取用户名失败：", exist)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "获取用户名失败",
		})
		return
	}

	result := services.DbServicesS.DelDomainDns(reqForm.SubDomainName)
	if result == false {
		logger.Debug("删除返回结果：", result)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "删除失败",
		})
	}

	//重新刷新缓存
	services.DnsServerS.LoadDomainDnsToMem()

	sysUser := services.DbServicesS.GetSysUserByUserName(userName.(string))
	if sysUser == nil || sysUser.UserId == 0 {
		sysUser.UserId = 0
	}
	services.DbServicesS.SysLog(sysUser.UserId, userName.(string), constants.UserOperation, c.ClientIP(), "删除域名解析："+reqForm.SubDomainName)

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"result": result,
	})
}
func (_self *ApiCtrl) UpdateDomain(c *gin.Context) {

	var reqForm models.DomainDns
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	if err = _self.CheckDomainForm(&reqForm); err != nil {
		logger.Error("请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  err.Error(),
		})
		return
	}

	//从当前上下文中取用户名
	userName, exist := c.Get("userName")
	if !exist {
		logger.ErrorMsg("获取用户名失败：", exist)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "获取用户名失败",
		})
		return
	}

	entity := services.DbServicesS.AutoUpdateByDomainDns(&reqForm)
	//重新刷新缓存
	services.DnsServerS.LoadDomainDnsToMem()

	sysUser := services.DbServicesS.GetSysUserByUserName(userName.(string))
	if sysUser == nil || sysUser.UserId == 0 {
		sysUser.UserId = 0
	}
	services.DbServicesS.SysLog(sysUser.UserId, userName.(string), constants.UserOperation, c.ClientIP(), fmt.Sprint("更新域名解析：", entity.SubDomainName, " / ", dns.Type(entity.DnsType).String(), " / ", entity.TTL, " / ", entity.TargetAddr))

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"entity": entity,
	})

}

func (_self *ApiCtrl) checkTargetsValid(dnsType uint16, targetAddrs string) error {

	_TargetAddrs := utils.String.Split(targetAddrs, "\n")
	for _, targetAddr := range _TargetAddrs {

		if err := _self.checkTargetValid(dnsType, targetAddr); err != nil {
			return err
		}
	}

	return nil
}

func (_self *ApiCtrl) checkTargetValid(dnsType uint16, targetAddr string) error {
	switch dnsType {
	case dns.TypeA:
		if !utils.String.IsIPv4(targetAddr) {
			return errors.New("A记录目标应该要为IPv4格式")
		}
	case dns.TypeAAAA:
		if !utils.String.IsIPv6(targetAddr) {
			return errors.New("AAAA记录目标应该要为IPv6格式")
		}
	case dns.TypeCNAME:
		if !utils.String.IsDomain(targetAddr) {
			return errors.New("CNAME记录目标应该要为域名格式")
		}
	case dns.TypeMX:
		if !utils.String.IsDomain(targetAddr) {
			return errors.New("MX记录目标应该要为域名格式")
		}
	case dns.TypeTXT:
		return nil
	default:
		return errors.New("不支持的记录类型")
	}

	return nil
}

func (_self *ApiCtrl) CheckDomainForm(reqForm *models.DomainDns) error {

	if !utils.String.IsDnsDomain(reqForm.SubDomainName) {
		return errors.New("子域名格式不符合要求")
	}

	return _self.checkTargetsValid(reqForm.DnsType, reqForm.TargetAddr)
}

func (_self *ApiCtrl) DelDnsLog(c *gin.Context) {
	var reqForm models.DelDnsLogForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	if utils.String.IsEmptyStr(reqForm.DomainNameKeyWord) {
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请输入删除数据的过滤条件",
		})
		return
	}

	result := services.DbServicesS.DelDnsLog(reqForm.DomainNameKeyWord)

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"result": result,
	})
}

func (_self *ApiCtrl) ClearAllDnsLog(c *gin.Context) {

	result := services.DbServicesS.ClearAllDnsLog()

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"result": result,
	})
}

func (_self *ApiCtrl) LoadVersionInfo(c *gin.Context) {

	c.IndentedJSON(200, gin.H{
		"code":             0,
		"msg":              "success",
		"ApiServerVersion": constants.Version,
		"AuthWX":           constants.AuthWX,
	})
}

func (_self *ApiCtrl) LoadOthersData(c *gin.Context) {

	countDnsLog := services.DbServicesS.CountDnsLog()

	//从当前上下文中取用户名
	userName, exist := c.Get("userName")
	if !exist {
		logger.ErrorMsg("获取用户名失败：", exist)
		userName = "-"
	}

	c.IndentedJSON(200, gin.H{
		"code":             0,
		"msg":              "success",
		"ApiServerVersion": constants.Version,
		"UserName":         userName,
		"CountDnsLog":      countDnsLog,
		"NeedDnsForward":   services.ConfigS.NeedDnsForward,
	})
}

func (_self *ApiCtrl) ChangeDnsForward(c *gin.Context) {
	var reqForm models.ChangeDnsForwardForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.Error("请求参数非法：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	services.ConfigS.NeedDnsForward = reqForm.NeedDnsForward
	services.StoresConfig()

	c.IndentedJSON(200, gin.H{
		"code":           0,
		"msg":            "success",
		"NeedDnsForward": services.ConfigS.NeedDnsForward,
	})
}
