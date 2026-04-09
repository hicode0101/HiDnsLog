package module

import (
	"HiDnsServer/logger"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func DefaultHandler() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		// 设置Content-Type
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		// 设置状态码
		w.WriteHeader(http.StatusOK)

		//w.Write([]byte("HiReverseProxy"))
		_, err := strings.NewReader("HiDnsLog").WriteTo(w)
		if err != nil {
			logger.HttpError("", err)
		}
	}
}

func Web404Handler() http.HandlerFunc {

	// 获取当前程序运行目录
	wd, err := os.Getwd()
	if err != nil {
		//http.Error(w, "404 Page Not Found", http.StatusInternalServerError)
		logger.HttpError("获取工作目录失败:", err)
	}

	// 拼接 404.html 路径
	htmlPath := filepath.Join(wd, "./html/404.html")

	// 读取文件内容
	content, err := os.ReadFile(htmlPath)
	if err != nil {
		logger.HttpError("读取404.html失败:", err)

	}

	return func(w http.ResponseWriter, r *http.Request) {

		// 设置正确的响应头
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)

		// 输出HTML
		_, _ = w.Write(content)
	}
}
