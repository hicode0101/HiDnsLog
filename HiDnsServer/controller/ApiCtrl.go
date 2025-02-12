package controller

import (
	"github.com/gin-gonic/gin"
)

type ApiCtrl struct {
}

func (_self *ApiCtrl) RegisteRouter(router *gin.Engine) {

	apiGroup := router.Group("/api")

	apiGroup.Use(_self.AuthIntercepter())

	apiGroup.POST("/FindDnsLogs", _self.FindDnsLogs)
}

func (_self *ApiCtrl) AuthIntercepter() gin.HandlerFunc {
	return func(context *gin.Context) {

		context.Next()
	}
}

func (_self *ApiCtrl) FindDnsLogs(c *gin.Context) {

	c.String(200, "pong")

}
