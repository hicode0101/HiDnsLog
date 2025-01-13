package services

import (
	"HiDnsServer/controller"
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"encoding/gob"
	"fmt"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/natefinch/lumberjack"
	"go.uber.org/zap/zapcore"
	"html/template"
	"io/ioutil"
	"path"
	"time"
)

type WebServer struct {
	BindAddr string
}

func (_self *WebServer) StartWebServer() {

	gob.Register(models.LoginInfo{})

	router := gin.Default()

	debugFileHook := lumberjack.Logger{
		//Filename:   path.Join("logs", time.Now().Format("2006-01-02")+".log"), // 日志文件路径
		Filename:   path.Join("logs", "gin.log"), // 日志文件路径
		MaxSize:    2048,                         // 每个日志文件保存的最大尺寸 单位：M
		MaxBackups: 50,                           // 日志文件最多保存多少个备份
		MaxAge:     7,                            // 文件最多保存多少天
		Compress:   false,                        // 是否压缩
		LocalTime:  true,
	}
	router.Use(gin.LoggerWithWriter(zapcore.AddSync(&debugFileHook)))

	router.Delims("{.{", "}.}")
	router.SetFuncMap(template.FuncMap{
		"formatAsDate": _self.formatAsDate,
		"GetMapVal":    _self.GetMapVal,
	})
	router.LoadHTMLGlob("./templates/**/*")
	router.Static("/static", "./static")

	sessionStore := cookie.NewStore([]byte("zG7hMe1B"))
	//router.Use(ShowRequestInfo(), ShowDebugMode())
	//router.Use(sessions.Sessions("auth-user", sessionStore), ShowDebugMode())
	router.Use(sessions.Sessions("auth-user", sessionStore))

	_self.RegisteRouter(router)
	logger.Debug("---------------------------------")

	//router.Run(":8080")
	router.Run(_self.BindAddr)
}

func (_self *WebServer) RegisteRouter(router *gin.Engine) {
	new(controller.DefaultCtrl).RegisteRouter(router)

}

func (_self *WebServer) formatAsDate(t time.Time) string {
	year, month, day := t.Date()
	return fmt.Sprintf("%04d-%02d-%02d", year, month, day)
}

func (_self *WebServer) GetMapVal(mapData map[string]interface{}, key string) interface{} {
	if val, ok := mapData[key]; ok {
		//存在
		return val
	}
	return nil
}

func (_self *WebServer) ShowDebugMode() gin.HandlerFunc {
	return func(context *gin.Context) {

		logger.Debug("Request Path：", context.FullPath(), " Method：", context.Request.Method, " Ip：", context.ClientIP())
		logger.Debug("Request Query：")
		for k, v := range context.Request.URL.Query() {
			logger.Debug(k, " = ", v)
		}

		logger.Debug("Request Context：")
		for k, v := range context.Keys {
			logger.Debug(k, " = ", v)
		}

		//Request.Form 默认放到了 Request.Body
		logger.Debug("Request Form：")
		//从body加载到Form对象
		context.Request.ParseForm()
		for k, v := range context.Request.PostForm {
			logger.Debug(k, " = ", v)
		}

		//这里会对上传文件和post body,  post form有影响
		//这里读取了，后面的逻辑就取不了值了
		body := context.Request.Body
		bodyBytes, err := ioutil.ReadAll(body)
		if err != nil {
			logger.Warn("Request Body empty.")
		} else {
			logger.Debug("Request Body：", string(bodyBytes))
		}

		context.Next()

	}
}
