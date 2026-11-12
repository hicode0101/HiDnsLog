package controller

import (
	"fmt"
	"time"

	"HiDnsLog/constants"
	"HiDnsLog/models"
	"HiDnsLog/services"

	"github.com/gin-gonic/gin"
	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-utils/utils"
)

// SysApiCtrl 系统控制器：退出/改密/版本/服务器信息/系统用户/系统日志/系统设置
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
	apiGroup.POST("/user/save", _self.SaveSysUser)
	apiGroup.POST("/user/delete", _self.DeleteSysUser)
	apiGroup.POST("/user/status", _self.ChangeSysUserStatus)
	apiGroup.POST("/syslogs", _self.FindSysLogList)

	//系统设置（管理员功能→系统设置）
	apiGroup.POST("/settings/captcha", _self.LoadCaptchaSettings)
	apiGroup.POST("/settings/captcha/save", _self.SaveCaptchaSettings)
	apiGroup.POST("/settings/captcha/preview", _self.PreviewCaptcha)
	apiGroup.POST("/settings/db", _self.LoadDbInfo)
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

// SaveSysUser 新增/编辑系统用户（超管权限）。
// 规则：超级用户全局仅一个——新增用户一律为普通管理员（SuperUser 强制 false），
// 且唯一超管自身不可经本接口编辑（改密走右上角修改密码）；
// 编辑用户名后其旧 token 因按用户名查库失败而立即失效，需重新登录
func (_self *SysApiCtrl) SaveSysUser(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.SaveSysUserReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	userName := utils.String.FilterSpecialChar(utils.String.Trim(reqForm.UserName))
	nickName := utils.String.Trim(reqForm.NickName)

	if utils.String.IsBlank(userName) {
		_self.fail(c, "username is empty")
		return
	}
	if utils.String.IsBlank(nickName) {
		_self.fail(c, "nickname is empty")
		return
	}

	now := time.Now()

	//新增：用户名查重，密码必填，一律普通管理员
	if reqForm.UserId == 0 {
		if utils.String.IsBlank(reqForm.PassWord) {
			_self.fail(c, "password is empty")
			return
		}
		if services.DbS.GetSysUserByUserName(userName) != nil {
			_self.fail(c, "username already exists")
			return
		}

		entity := &models.SysUser{
			UserName:   userName,
			NickName:   nickName,
			PassWord:   utils.Crypto.MD5(reqForm.PassWord),
			Status:     1,
			SuperUser:  false,
			CreateTime: now,
			LastUpdate: now,
		}
		if err := services.DbS.SaveSysUser(entity); err != nil {
			logger.Error("SaveSysUser error: ", err)
			_self.fail(c, "save failed")
			return
		}

		_self.logOperation(c, "Add user: "+userName)
		_self.ok(c, gin.H{"entity": entity})
		return
	}

	//编辑：唯一超管受保护，不可经用户管理修改
	target := services.DbS.GetSysUserByUserId(reqForm.UserId)
	if target == nil {
		_self.fail(c, "user not found")
		return
	}
	if target.SuperUser {
		_self.fail(c, "super user cannot be modified here")
		return
	}
	//用户名查重：排除自身后不得与他人生重
	if owner := services.DbS.GetSysUserByUserName(userName); owner != nil && owner.UserId != target.UserId {
		_self.fail(c, "username already exists")
		return
	}

	passWord := ""
	if !utils.String.IsBlank(reqForm.PassWord) {
		passWord = utils.Crypto.MD5(reqForm.PassWord)
	}
	if err := services.DbS.UpdateSysUser(target.UserId, userName, nickName, passWord); err != nil {
		logger.Error("UpdateSysUser error: ", err)
		_self.fail(c, "save failed")
		return
	}

	_self.logOperation(c, "Update user: "+userName)
	_self.ok(c, nil)
}

// DeleteSysUser 删除系统用户（超管权限）；唯一超管不可删除
func (_self *SysApiCtrl) DeleteSysUser(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.DelSysUserReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	target := services.DbS.GetSysUserByUserId(reqForm.UserId)
	if target == nil {
		_self.fail(c, "user not found")
		return
	}
	if target.SuperUser {
		_self.fail(c, "super user cannot be deleted")
		return
	}

	if err := services.DbS.DeleteSysUser(target.UserId); err != nil {
		logger.Error("DeleteSysUser error: ", err)
		_self.fail(c, "delete failed")
		return
	}

	//被删用户若持有 token，按用户名查库即失败，会话随之失效
	_self.logOperation(c, "Delete user: "+target.UserName)
	_self.ok(c, nil)
}

// ChangeSysUserStatus 启用/禁用系统用户（超管权限）；禁用后登录与会话均立即失效
func (_self *SysApiCtrl) ChangeSysUserStatus(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.ChangeSysUserStatusReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	if reqForm.Status != 0 && reqForm.Status != 1 {
		_self.fail(c, "invalid status value")
		return
	}

	target := services.DbS.GetSysUserByUserId(reqForm.UserId)
	if target == nil {
		_self.fail(c, "user not found")
		return
	}
	if target.SuperUser {
		_self.fail(c, "super user cannot be disabled")
		return
	}

	if err := services.DbS.UpdateSysUserStatus(target.UserId, reqForm.Status); err != nil {
		logger.Error("UpdateSysUserStatus error: ", err)
		_self.fail(c, "update status failed")
		return
	}

	_self.logOperation(c, "Change user status: "+target.UserName)
	_self.ok(c, nil)
}

// LoadCaptchaSettings 读取登录验证码设置（超管权限）；
// CaptchaType 空值或非法值统一按数字+字母返回
func (_self *SysApiCtrl) LoadCaptchaSettings(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		_self.fail(c, "super user permission required")
		return
	}

	captchaType := services.ConfigS.CaptchaType
	if captchaType != services.CaptchaTypeChinese {
		captchaType = services.CaptchaTypeAlpha
	}

	_self.ok(c, gin.H{
		"CaptchaEnabled": services.ConfigS.CaptchaEnabled,
		"CaptchaType":    captchaType,
	})
}

// PreviewCaptcha 生成指定类型的验证码效果图（超管权限）：
// 仅供设置页「效果预览」使用，按请求携带的类型即时出图；保存设置后才影响登录页的实际类型
func (_self *SysApiCtrl) PreviewCaptcha(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.PreviewCaptchaReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	id, image, err := services.CaptchaS.GenByType(reqForm.CaptchaType)
	if err != nil {
		_self.fail(c, "generate captcha failed")
		return
	}

	_self.ok(c, gin.H{"captchaId": id, "image": image})
}

// SaveCaptchaSettings 保存登录验证码设置（超管权限）：持久化并即时生效
func (_self *SysApiCtrl) SaveCaptchaSettings(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		_self.fail(c, "super user permission required")
		return
	}

	var reqForm models.ChangeCaptchaSettingsReq
	if err := _self.BindJSON(c, &reqForm); err != nil {
		_self.fail(c, "invalid request params")
		return
	}

	if err := services.UpdateCaptchaSettings(reqForm.CaptchaEnabled, reqForm.CaptchaType); err != nil {
		_self.fail(c, err.Error())
		return
	}

	_self.logOperation(c, fmt.Sprintf("Login captcha settings: enabled=%v, type=%s",
		reqForm.CaptchaEnabled, reqForm.CaptchaType))

	_self.ok(c, gin.H{
		"CaptchaEnabled": services.ConfigS.CaptchaEnabled,
		"CaptchaType":    services.ConfigS.CaptchaType,
	})
}

// LoadDbInfo 数据库连接信息（超管权限，只读）：类型 + 连接目标（mysql/postgres 的 DSN 已脱敏）。
// 数据库类型经 config.json 的 DbType/DbUrl 配置、修改后重启生效，故不提供在线修改接口
func (_self *SysApiCtrl) LoadDbInfo(c *gin.Context) {
	if !_self.CheckSuperUser(c) {
		_self.fail(c, "super user permission required")
		return
	}

	_self.ok(c, gin.H{
		"DbType":   services.DbS.NormalizedDbType(),
		"DbTarget": services.DbS.DbTarget(),
	})
}

// logOperation 记录用户操作日志（取当前登录用户）
func (_self *SysApiCtrl) logOperation(c *gin.Context, logMsg string) {
	userName := _self.GetUserName(c)
	userId := int64(0)
	if sysUser := services.DbS.GetSysUserByUserName(userName); sysUser != nil {
		userId = sysUser.UserId
	}
	services.SysS.SysLog(userId, userName, models.LogTypeUserOperation, c.ClientIP(), logMsg)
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
