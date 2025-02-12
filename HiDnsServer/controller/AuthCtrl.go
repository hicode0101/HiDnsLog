package controller

import (
	"HiDnsServer/services"
	"github.com/gin-gonic/gin"
	"net/http"
)

type AuthCtrl struct {
}

func (_self *AuthCtrl) RegisteRouter(router *gin.Engine) {

	router.POST("/authLogin", _self.AuthLogin)
}

func (_self *AuthCtrl) AuthLogin(c *gin.Context) {

	token := services.JwtAuthS.GenToken("admin")

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "token": token})
}
