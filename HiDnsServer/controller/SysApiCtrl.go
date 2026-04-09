package controller

import (
	"HiDnsServer/constants"
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/services"
	"HiDnsServer/utils"
	"io"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

type SysApiCtrl struct {
	BaseAuthCtrl
}

func (_self *SysApiCtrl) RegisterRouter(router *gin.Engine) {

	apiGroup := router.Group("/m/api")

	//JWT统一验证和拦截
	apiGroup.Use(_self.ConsoleAuthIntercepter())

	apiGroup.POST("/Logout", _self.Logout)
	apiGroup.POST("/ChangePwd", _self.ChangePwd)

	apiGroup.POST("/LoadVersionInfo", _self.LoadVersionInfo)
	apiGroup.POST("/LoadServerInfo", _self.LoadServerInfo)
	apiGroup.POST("/LoadOthersData", _self.LoadOthersData)

	apiGroup.POST("/FindSysUserList", _self.FindSysUserList)
	apiGroup.POST("/FindSysLogList", _self.FindSysLogList)

}

func (_self *SysApiCtrl) Logout(c *gin.Context) {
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

func (_self *SysApiCtrl) ChangePwd(c *gin.Context) {
	var reqForm models.ChangePwdForm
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

	sysUser := services.DbSysServicesS.GetSysUserByUserName(userName.(string))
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

	err = services.DbSysServicesS.ChangePwdByUserName(sysUser.UserName, _NewPasswordMd5)
	if err != nil {
		logger.Error("修改密码失败：", err)
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "修改密码失败",
		})
		return
	}

	services.DbSysServicesS.SysLog(sysUser.UserId, sysUser.UserName, constants.UserOperation, c.ClientIP(), "修改密码")

	c.IndentedJSON(200, gin.H{
		"code": 0,
		"msg":  "success",
	})
}

func (_self *SysApiCtrl) LoadVersionInfo(c *gin.Context) {

	c.IndentedJSON(200, gin.H{
		"code":             0,
		"msg":              "success",
		"ApiServerVersion": constants.Version,
		"AuthWX":           constants.AuthWX,
	})
}

func (_self *SysApiCtrl) LoadOthersData(c *gin.Context) {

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
	})
}

func (_self *SysApiCtrl) LoadServerInfo(c *gin.Context) {

	// 获取CPU信息
	cpuPercent, _ := cpu.Percent(time.Second, false)
	cpuCores, _ := cpu.Counts(true)
	var cpuSpeed float64
	cpuName := ""

	cpuInfos, _ := cpu.Info()
	//fmt.Println("cpuInfos:", cpuInfos)
	if len(cpuInfos) > 0 {
		cpuSpeed = cpuInfos[0].Mhz
		cpuName = cpuInfos[0].ModelName
	} else {
		cpuSpeed = 0
		cpuName = "-"
	}

	// 获取内存信息
	memInfo, _ := mem.VirtualMemory()
	swapInfo, _ := mem.SwapMemory()

	// 获取磁盘信息
	diskInfo, _ := disk.Usage("/")

	// 格式化数据
	serverInfo := models.ServerInfo{
		CPUUsage:    math.Round(cpuPercent[0]*100) / 100,
		CPUCore:     cpuCores,
		CPUSpeed:    cpuSpeed,
		CPUName:     cpuName,
		MemUsage:    math.Round(memInfo.UsedPercent*100) / 100,
		MemUsed:     utils.String.FormatBytes(memInfo.Used),
		MemTotal:    utils.String.FormatBytes(memInfo.Total),
		SwapUsage:   swapInfo.UsedPercent,
		SwapUsed:    utils.String.FormatBytes(swapInfo.Used),
		SwapTotal:   utils.String.FormatBytes(swapInfo.Total),
		DiskUsage:   math.Round(diskInfo.UsedPercent*100) / 100,
		DiskUsed:    utils.String.FormatBytes(diskInfo.Used),
		DiskTotal:   utils.String.FormatBytes(diskInfo.Total),
		CurrentTime: utils.Date.GetCurrentTime(),
	}

	c.IndentedJSON(200, gin.H{
		"code":       0,
		"msg":        "success",
		"serverInfo": serverInfo,
	})
}

func (_self *SysApiCtrl) FindSysUserList(c *gin.Context) {

	if !_self.CheckSuperUser(c) {
		logger.Warn("操作失败，需超管权限")
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "操作失败，需超管权限",
		})
		return
	}

	var reqForm models.FindKeyWordForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.ErrorMsg("查询请求参数非法：", err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	keyWord := reqForm.KeyWord
	pageData := services.DbSysServicesS.ListSysUserByPage(models.PageParam{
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

func (_self *SysApiCtrl) FindSysLogList(c *gin.Context) {

	if !_self.CheckSuperUser(c) {
		logger.Warn("操作失败，需超管权限")
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "操作失败，需超管权限",
		})
		return
	}

	var reqForm models.FindKeyWordForm
	err := _self.BindReqParam(c, &reqForm)
	if err != nil {
		logger.ErrorMsg("查询请求参数非法：", err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "查询请求参数非法",
		})
		return
	}

	keyWord := reqForm.KeyWord
	pageData := services.DbSysServicesS.ListSysLogByPage(models.PageParam{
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
