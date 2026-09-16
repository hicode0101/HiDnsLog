package controller

import (
	"HiDnsServer/constants"
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/services"
	"HiDnsServer/utils"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/miekg/dns"
)

type DnsApiCtrl struct {
	BaseAuthCtrl
}

func (_self *DnsApiCtrl) RegisterRouter(router *gin.Engine) {

	apiGroup := router.Group("/m/api")

	//JWT统一验证和拦截
	apiGroup.Use(_self.ConsoleAuthIntercepter())

	apiGroup.POST("/FindDnsLogs", _self.FindDnsLogs)
	apiGroup.POST("/FindDomainList", _self.FindDomainList)
	apiGroup.POST("/UpdateDomain", _self.UpdateDomain)
	apiGroup.POST("/DeleteDomain", _self.DeleteDomain)

	apiGroup.POST("/DelDnsLog", _self.DelDnsLog)
	apiGroup.POST("/ClearAllDnsLog", _self.ClearAllDnsLog)

	apiGroup.POST("/ChangeDnsForward", _self.ChangeDnsForward)
	apiGroup.POST("/ChangeDebugLog", _self.ChangeDebugLog)

	apiGroup.POST("/LoadOtherDnsData", _self.LoadOtherDnsData)

}

func (_self *DnsApiCtrl) CheckSuperUser(c *gin.Context) bool {
	//从当前上下文中取用户名
	userName, exist := c.Get("userName")
	if !exist {
		return false
	}

	//从数据库中查询用户权限
	sysUser := services.DbSysServicesS.GetSysUserByUserName(userName.(string))
	if sysUser == nil || sysUser.UserId == 0 {
		return false
	}

	return sysUser.SuperUser
}

func (_self *DnsApiCtrl) FindDnsLogs(c *gin.Context) {

	var reqForm models.FindDnsLogsForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.ErrorMsg("查询请求参数非法：", err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	domain := reqForm.Domain
	pageData := services.DbDnsServicesS.ListDnsLogByPage(models.PageParam{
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

func (_self *DnsApiCtrl) FindDomainList(c *gin.Context) {

	var reqForm models.FindDomainForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.ErrorMsg("查询请求参数非法：", err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	domain := reqForm.Domain
	dnsType := reqForm.DnsType
	pageData := services.DbDnsServicesS.ListDomainDnsByPage(models.PageParam{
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

func (_self *DnsApiCtrl) DeleteDomain(c *gin.Context) {
	var reqForm models.DelDomainDnsForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.ErrorMsg("请求参数非法：", err.Error())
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

	result := services.DbDnsServicesS.DelDomainDns(reqForm.SubDomainName)
	if result == false {
		logger.Debug("删除返回结果：", result)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "删除失败",
		})
		return
	}

	//重新刷新缓存
	services.DnsServerS.LoadDomainDnsToMem()

	sysUser := services.DbSysServicesS.GetSysUserByUserName(userName.(string))
	if sysUser == nil || sysUser.UserId == 0 {
		sysUser.UserId = 0
	}
	services.DbSysServicesS.SysLog(sysUser.UserId, userName.(string), constants.UserOperation, c.ClientIP(), "删除域名解析："+reqForm.SubDomainName)

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"result": result,
	})
}
func (_self *DnsApiCtrl) UpdateDomain(c *gin.Context) {

	var reqForm models.DomainDns
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.ErrorMsg("请求参数非法：", err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	if err = _self.CheckDomainForm(&reqForm); err != nil {
		logger.ErrorMsg("请求参数非法：", err.Error())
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

	entity := services.DbDnsServicesS.AutoUpdateByDomainDns(&reqForm)
	//重新刷新缓存
	services.DnsServerS.LoadDomainDnsToMem()

	sysUser := services.DbSysServicesS.GetSysUserByUserName(userName.(string))

	logMsg := fmt.Sprint("更新域名解析：", reqForm.SubDomainName, " / ", dns.Type(reqForm.DnsType).String(), " / ", reqForm.TTL, " / ", reqForm.TargetAddr)

	services.DbSysServicesS.SysLog(sysUser.UserId, userName.(string), constants.UserOperation, c.ClientIP(), logMsg)

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"entity": entity,
	})

}

func (_self *DnsApiCtrl) checkTargetsValid(dnsType uint16, targetAddrs string) error {

	_TargetAddrs := utils.String.Split(targetAddrs, "\n")
	for _, targetAddr := range _TargetAddrs {

		if err := _self.checkTargetValid(dnsType, targetAddr); err != nil {
			return err
		}
	}

	return nil
}

func (_self *DnsApiCtrl) checkTargetValid(dnsType uint16, targetAddr string) error {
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
		//单段 TXT 字符串超过 255 字节会导致应答报文打包失败
		if len(targetAddr) > 255 {
			return errors.New("TXT记录单条目标长度不能超过255字节")
		}
		return nil
	default:
		return errors.New("不支持的记录类型")
	}

	return nil
}

func (_self *DnsApiCtrl) CheckDomainForm(reqForm *models.DomainDns) error {

	if !utils.String.IsDnsDomain(reqForm.SubDomainName) {
		return errors.New("子域名格式不符合要求")
	}

	return _self.checkTargetsValid(reqForm.DnsType, reqForm.TargetAddr)
}

func (_self *DnsApiCtrl) DelDnsLog(c *gin.Context) {
	var reqForm models.DelDnsLogForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.ErrorMsg("请求参数非法：", err.Error())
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

	result := services.DbDnsServicesS.DelDnsLog(reqForm.DomainNameKeyWord)

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"result": result,
	})
}

func (_self *DnsApiCtrl) ClearAllDnsLog(c *gin.Context) {

	if !_self.CheckSuperUser(c) {
		logger.Warn("操作失败，需超管权限")
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "操作失败，需超管权限",
		})
		return
	}

	result := services.DbDnsServicesS.ClearAllDnsLog()

	//从当前上下文中取用户名
	userName, _ := c.Get("userName")
	logger.Warn("userName：", userName, " ClearAllDnsLog：", result)

	sysUser := services.DbSysServicesS.GetSysUserByUserName(userName.(string))
	logMsg := fmt.Sprint("清空所有日志：", result)
	services.DbSysServicesS.SysLog(sysUser.UserId, userName.(string), constants.UserOperation, c.ClientIP(), logMsg)

	c.IndentedJSON(200, gin.H{
		"code":   0,
		"msg":    "success",
		"result": result,
	})
}

func (_self *DnsApiCtrl) LoadOtherDnsData(c *gin.Context) {

	countDnsLog := services.DbDnsServicesS.CountDnsLog()

	c.IndentedJSON(200, gin.H{
		"code":            0,
		"msg":             "success",
		"CountDnsLog":     countDnsLog,
		"NeedDnsForward":  services.ConfigS.NeedDnsForward,
		"ConsoleDebugLog": services.ConfigS.ConsoleDebugLog,
		"MyNS":            services.ConfigS.MyNS,
		"DnsForwardTo":    services.ConfigS.DnsForwardTo,
	})
}

func (_self *DnsApiCtrl) ChangeDnsForward(c *gin.Context) {

	if !_self.CheckSuperUser(c) {
		logger.Warn("操作失败，需超管权限")
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "操作失败，需超管权限",
		})
		return
	}

	var reqForm models.ChangeDnsForwardForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.ErrorMsg("请求参数非法：", err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	services.ConfigS.NeedDnsForward = reqForm.NeedDnsForward
	services.StoresConfig()

	//从当前上下文中取用户名
	userName, _ := c.Get("userName")
	logger.Warn("userName：", userName, " NeedDnsForward：", reqForm.NeedDnsForward)

	sysUser := services.DbSysServicesS.GetSysUserByUserName(userName.(string))
	logMsg := fmt.Sprint("转发DNS给上游：", reqForm.NeedDnsForward)
	services.DbSysServicesS.SysLog(sysUser.UserId, userName.(string), constants.UserOperation, c.ClientIP(), logMsg)

	c.IndentedJSON(200, gin.H{
		"code":           0,
		"msg":            "success",
		"NeedDnsForward": services.ConfigS.NeedDnsForward,
	})
}

func (_self *DnsApiCtrl) ChangeDebugLog(c *gin.Context) {

	if !_self.CheckSuperUser(c) {
		logger.Warn("操作失败，需超管权限")
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "操作失败，需超管权限",
		})
		return
	}

	var reqForm models.ChangeDebugLogForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.ErrorMsg("请求参数非法：", err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "请求参数非法",
		})
		return
	}

	services.ConfigS.ConsoleDebugLog = reqForm.ConsoleDebugLog
	services.StoresConfig()

	//从当前上下文中取用户名
	userName, _ := c.Get("userName")
	logger.Warn("userName：", userName, " ConsoleDebugLog：", reqForm.ConsoleDebugLog)

	sysUser := services.DbSysServicesS.GetSysUserByUserName(userName.(string))
	logMsg := fmt.Sprint("后端详细日志：", reqForm.ConsoleDebugLog)
	services.DbSysServicesS.SysLog(sysUser.UserId, userName.(string), constants.UserOperation, c.ClientIP(), logMsg)

	c.IndentedJSON(200, gin.H{
		"code":            0,
		"msg":             "success",
		"ConsoleDebugLog": services.ConfigS.ConsoleDebugLog,
	})
}
