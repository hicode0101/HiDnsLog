package module

import (
	"HiDnsServer/logger"
	"HiDnsServer/models"
	"HiDnsServer/utils"
	"net/http"
)

func StaticHandler(config *models.StaticConfig) http.HandlerFunc {

	var filesHandler http.Handler
	if utils.String.IsNotEmpty(config.WebRoot) {
		filesHandler = http.FileServer(http.Dir(config.WebRoot))
	} else {
		filesHandler = http.FileServer(http.Dir("./"))
	}

	return func(w http.ResponseWriter, r *http.Request) {
		filesHandler.ServeHTTP(w, r)
	}
}

func StaticV2Handler(config *models.StaticConfig) http.HandlerFunc {

	var rootDir http.Dir
	if utils.String.IsNotEmpty(config.WebRoot) {
		rootDir = http.Dir(config.WebRoot)
	} else {
		rootDir = http.Dir("./html")
	}

	filesHandler := http.FileServer(rootDir)

	defaultPages := []string{config.DefaultPage}

	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// 如果是根路径，依次检查默认页面是否存在
		if path == "/" {
			for _, page := range defaultPages {

				// 检查文件是否存在
				file, err := rootDir.Open(page)
				defer file.Close()

				if err == nil {

					if page == "index.html" {
						filesHandler.ServeHTTP(w, r)
						return
					}

					r.URL.Path = "/" + page
					break
				}
			}
		}

		if !config.ListDir {
			// 检查文件是否存在
			file, err := rootDir.Open(path)
			if err == nil {
				// 不允许浏览目录，先获取文件信息
				stat, err := file.Stat()
				if err != nil {
					logger.HttpError("file.Stat error", err)
				}

				// 如果是目录
				if stat.IsDir() {
					_ = file.Close()
					http.Error(w, "404 Page Not Found", http.StatusNotFound)
					return
				}
			}

		}

		filesHandler.ServeHTTP(w, r)
	}
}
