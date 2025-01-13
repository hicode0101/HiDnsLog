package controller

import (
	"github.com/gin-gonic/gin"
	"time"
)

type DefaultCtrl struct {
}

func (_self *DefaultCtrl) RegisteRouter(router *gin.Engine) {

	router.GET("/ping", _self.Ping)
	router.GET("/health", _self.Health)
	router.GET("/ShowInfo", _self.ShowInfo)
}

func (_self *DefaultCtrl) Ping(c *gin.Context) {

	c.String(200, "pong")

}

func (_self *DefaultCtrl) Health(c *gin.Context) {

	c.String(200, "ok")

}

func (_self *DefaultCtrl) ShowInfo(c *gin.Context) {

	c.IndentedJSON(200, gin.H{
		"code":       0,
		"msg":        "Hello,Baby!",
		"serverTime": time.Now(),
		"timeLoc":    time.Local.String(),
	})
}
