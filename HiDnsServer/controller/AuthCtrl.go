package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type AuthCtrl struct {
}

func (_self *AuthCtrl) RegisteRouter(router *gin.Engine) {

	router.POST("/authLogin", _self.AuthLogin)
}

func (_self *AuthCtrl) AuthLogin(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "", "data": nil})
}
