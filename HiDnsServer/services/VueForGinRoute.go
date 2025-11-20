package services

import (
	"HiDnsServer/logger"
	"HiDnsServer/utils"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type VueForGinRoute struct {
	EmbedVueFs     fs.FS
	BaseUrl        string
	AssetsBaseUrl  string
	DefaultPageUrl string
	IndexFile      fs.File
	FileServ       http.Handler
}

func NewVueForGinRoute(_embedFs fs.FS, baseUrl, assetsBaseUrl, defaultPageUrl string) *VueForGinRoute {
	return &VueForGinRoute{
		EmbedVueFs:     _embedFs,
		BaseUrl:        baseUrl,
		AssetsBaseUrl:  assetsBaseUrl,
		DefaultPageUrl: defaultPageUrl,
	}
}

func (_self *VueForGinRoute) ReadyToWork() bool {

	_self.FileServ = http.FileServer(http.FS(_self.EmbedVueFs))

	return true
}

func (_self *VueForGinRoute) ReturnNoRouteForVue() gin.HandlerFunc {
	return _self.NoRouteForVueHandler
}

func (_self *VueForGinRoute) NoRouteForVueHandler(c *gin.Context) {
	//在所有gin的path都匹配不成功后才能进入该处理逻辑，因此该handler 只能传给 router.NoRoute
	//vue编译后的路由请求都要交给 index.html 处理，否则会404
	//除了assets资源，其它请求都交给 index.html 处理
	//EmbedPath 则为 vue 工程编译后的静态文件存放路径

	//假设 c.Request.URL.Path 为 /console/assets/logo-NtMm3S37.png，如下方式可以读取到
	//file, err = _self.EmbedVueFs.Open("console/assets/logo-NtMm3S37.png")

	//或者外面套 http.FS ,则自动将请求路径转换为实际FS文件路径读取，例如
	//_fs := http.FS(_self.EmbedVueFs)
	//_fs.Open("/console/assets/logo-NtMm3S37.png")

	//当前请求路径
	urlPath := c.Request.URL.Path

	if utils.String.StartsWith(urlPath, _self.BaseUrl) {

		//假设 c.Request.URL.Path 为 /console/assets/logo-NtMm3S37.png
		if utils.String.StartsWith(urlPath, _self.AssetsBaseUrl) {

			_self.FileServ.ServeHTTP(c.Writer, c.Request)
			return
		}

		var err error
		//fs.open 读取文件时，如果路径前面有斜杠，需要去除开头的斜杠，http.FS 不需要
		indexFilePath := strings.TrimPrefix(_self.DefaultPageUrl, "/")
		_self.IndexFile, err = _self.EmbedVueFs.Open(indexFilePath)
		if err != nil {
			logger.Debug(indexFilePath, " not found")
			c.String(http.StatusInternalServerError, "%v not found", _self.DefaultPageUrl)
			return
		}

		// 获取文件信息，设置响应头
		fileInfo, err := _self.IndexFile.Stat()
		if err != nil {
			c.String(http.StatusInternalServerError, "failed to get file info")
			return
		}

		// 设置响应头（避免缓存问题）
		// 注意不同的文件类型Content-Type 应该不一样，例如 js 和 css ，否则浏览器解析可能失败导致页面无法正常响应
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.DataFromReader(http.StatusOK, fileInfo.Size(), "text/html; charset=utf-8", _self.IndexFile, nil)

	} else {
		c.Redirect(http.StatusMovedPermanently, _self.DefaultPageUrl)
	}

}
