package controller

import (
	"HiDnsServer/constants"
	"HiDnsServer/logger"
	"io/ioutil"
	"time"

	"github.com/gin-gonic/gin"
)

type DefaultCtrl struct {
}

func (_self *DefaultCtrl) RegisterRouter(router *gin.Engine) {

	router.GET("/", _self.Index)
	router.GET("/ping", _self.Ping)
	router.GET("/health", _self.Health)
	router.GET("/version", _self.Version)
	//router.GET("/ShowInfo", _self.ShowInfo)
	//router.GET("/SimpleHello", _self.SimpleHello)
	//router.GET("/FormParam", _self.FormParam)

	// 定义自定义的404处理函数
	//router.NoRoute(func(c *gin.Context) {
	//	c.HTML(http.StatusNotFound, "404.html", nil)
	//})
}

func (_self *DefaultCtrl) Index(c *gin.Context) {

	c.Redirect(301, "/console/index.html")

}

func (_self *DefaultCtrl) Ping(c *gin.Context) {

	c.String(200, "pong")

}

func (_self *DefaultCtrl) Health(c *gin.Context) {

	c.String(200, "ok")

}

func (_self *DefaultCtrl) Version(c *gin.Context) {

	c.String(200, constants.Version)

}

func (_self *DefaultCtrl) ShowInfo(c *gin.Context) {

	c.IndentedJSON(200, gin.H{
		"code":       0,
		"msg":        "Hello,Baby!",
		"serverTime": time.Now(),
		"timeLoc":    time.Local.String(),
	})
}

func (_self *DefaultCtrl) SimpleHello(context *gin.Context) {
	logger.Debug("========================================")

	logger.Info("请求Host：", context.Request.Host, " 请求路径：", context.FullPath(), " Method：", context.Request.Method, " Ip：", context.ClientIP())
	logger.Debug("User-Agent：", context.Request.Header["User-Agent"])
	logger.Debug("Authorization：", context.GetHeader("Authorization"))

	logger.Debug("========================================")

	context.IndentedJSON(200, gin.H{
		"code":       0,
		"msg":        "Hello,Baby!",
		"serverTime": time.Now(),
	})
}

func (_self *DefaultCtrl) FormParam(context *gin.Context) {
	logger.Debug("========================================")

	logger.Info("请求路径：", context.FullPath(), " Method：", context.Request.Method, " Ip：", context.ClientIP())

	logger.Debug("--------- Request Header Begin ---------")
	logger.Debug("Request Header：")
	for k, v := range context.Request.Header {
		logger.Info(k, ": ", v)
	}

	logger.Debug("--------- Request Query Begin ---------")
	logger.Debug("Request Query：")
	for k, v := range context.Request.URL.Query() {
		logger.Debug(k, " = ", v)
	}

	logger.Debug("--------- Request Context Keys Begin ---------")
	logger.Debug("Request Context Keys：")
	for k, v := range context.Keys {
		logger.Debug(k, " = ", v)
	}

	logger.Debug("--------- Request Form Begin ---------")
	//Request.Form 默认放到了 Request.Body
	logger.Debug("Request Form：")
	//从body加载到Form对象
	context.Request.ParseForm()
	for k, v := range context.Request.PostForm {
		logger.Debug(k, " = ", v)
	}

	logger.Debug("--------- Request Body Begin ---------")
	//这里会对上传文件和post body,  post form有影响
	//这里读取了，后面的逻辑就取不了值了
	body := context.Request.Body
	bodyBytes, err := ioutil.ReadAll(body)
	if err != nil {
		logger.Warn("Request Body empty.")
	} else {
		logger.Debug("Request Body：", string(bodyBytes))
	}

	context.IndentedJSON(200, gin.H{
		"code":       0,
		"msg":        "Hello,Baby!",
		"serverTime": time.Now(),
	})
}
