package controller

import (
	"HiDnsLog/constants"
	"HiDnsLog/models"
	"HiDnsLog/services"

	"github.com/gin-gonic/gin"
	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-utils/utils"
)

// SysApiCtrl 系统控制器：退出/改密/版本/服务器信息/系统用户/系统日志
type SysApiCtrl struct {
	BaseAuthCtrl
}

func (_self *SysApiCtrl) RegisterRouter(router *gin.Engine) {

	apiGroup := router.Group("/api/sys")

	//JWT 统一验证和拦截
	apiGroup.Use(_self.ConsoleAuthIntercepter())

	apiGroup.POST("/info", _self.LoadInfo)
	apiGroup.POST("/serverinfo", _self.LoadServerInfo)
	apiGroup.POST("/changepwd", _self.ChangePwd)

	apiGroup.POST("/users", _self.FindSysUserList)
	apiGroup.POST("/syslogs", _self.FindSysLogList)
}

// LoadInfo 基础信息：版本号与当前用户（前端顶栏与关于页数据源）
func (_self *SysApiCtrl) LoadInfo(c *gin.Context) {
	_self.ok(c, gin.H{
		"ApiServerVersion": constants.Version,
		"UserName":         _self.GetUserName(c),
	})
}

// LoadServerInfo 服务器资源信息（CPU/内存/磁盘）
func (_self *SysApiCtrl) LoadServerInfo(c *gin.Context) {
	serverInfo := services.SysS.GetServerInfo()

	_self.ok(c, gin.H{"serverInfo": serverInfo})
}

// ChangePwd 修改当前用户密码
func (_self *SysApiCtrl) ChangePwd(c *gin.Context) {
	var reqForm models.ChangePwdReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	if utils.String.IsBlank(reqForm.CurrPassword) || utils.String.IsBlank(reqForm.NewPassword) {
		_self.fail(c, "password is empty")
		return
	}

	userName := _self.GetUserName(c)
	sysUser := services.DbS.GetSysUserByUserName(userName)
	if sysUser == nil || sysUser.UserId == 0 {
		_self.fail(c, "current user data error")
		return
	}

	if sysUser.PassWord != utils.Crypto.MD5(reqForm.CurrPassword) {
		_self.fail(c, "current password is wrong")
		return
	}

	if err := services.DbS.ChangePwdByUserName(sysUser.UserName, utils.Crypto.MD5(reqForm.NewPassword)); err != nil {
		logger.Error("ChangePwd error: ", err)
		_self.fail(c, "change password failed")
		return
	}

	services.SysS.SysLog(sysUser.UserId, sysUser.UserName, models.LogTypeUserOperation, c.ClientIP(), "Change password")

	_self.ok(c, nil)
}

// FindSysUserList 分页查询系统用户（超管权限）
func (_self *SysApiCtrl) FindSysUserList(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.FindKeyWordReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	pageData := services.DbS.ListSysUserByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "UserId",
		Direction: "DESC",
	}, reqForm.KeyWord)

	_self.ok(c, gin.H{"pageData": pageData})
}

// FindSysLogList 分页查询系统日志（超管权限）
func (_self *SysApiCtrl) FindSysLogList(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.FindKeyWordReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	pageData := services.DbS.ListSysLogByPage(models.PageParam{
		PIndex:    reqForm.Page,
		PSize:     reqForm.PageSize,
		Sort:      "LogId",
		Direction: "DESC",
	}, reqForm.KeyWord)

	_self.ok(c, gin.H{"pageData": pageData})
}
