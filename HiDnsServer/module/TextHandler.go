package module

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"net/http"
)

func TextHandler(config *models.TextConfig) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		// 设置Content-Type
		w.Header().Set("Content-Type", config.ContentType)
		// 设置状态码
		w.WriteHeader(config.StatusCode)
		// 写入响应内容
		_, err := w.Write([]byte(config.TextContent))
		if err != nil {
			logger.HttpError("TextHandler error：", err)
		}
	}
}
