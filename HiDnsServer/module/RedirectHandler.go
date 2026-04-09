package module

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"net/http"
	"strings"
)

func RedirectHandler(config *models.RedirectConfig) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		targetURL := config.TargetUrl

		// 保留原始请求路径
		if config.PreservePath {
			targetURL = strings.TrimSuffix(targetURL, "/") + r.URL.Path
		}

		// 保留原始请求查询参数
		if config.PreserveQuery && r.URL.RawQuery != "" {
			if strings.Contains(targetURL, "?") {
				targetURL += "&" + r.URL.RawQuery
			} else {
				targetURL += "?" + r.URL.RawQuery
			}
		}

		logger.HttpWarn("执行跳转", config.RedirectCode, targetURL)
		//301 永久跳转：请求者客户端/浏览器可能缓存，以后请求直接访问跳转目标
		//302 临时跳转：不缓存，每次都会请求原链接，然后再跳转

		//http.Redirect(w, r, url, http.StatusMovedPermanently)

		// 执行跳转
		http.Redirect(w, r, targetURL, config.RedirectCode)
	}

}
