package main

import (
	"embed"
	"io/fs"

	"HiDnsLog/services"
)

// Web 资源完整打包进主程序（单二进制交付）：
// go:embed 指令的路径只能相对其所在包目录解析，而资源目录位于项目根，
// 故嵌入声明必须放在本文件（package main），再注入 services.WebAssetS 供全局消费。
//
// dist 使用 all: 前缀以包含 .embed-keep 占位文件（见 .gitignore / vite.config.ts）：
// 未构建前端的全新克隆上 go:embed 也能编译，运行时按 dist 内是否有 index.html 自动回落 SSR 欢迎页

//go:embed templates
var embedTemplates embed.FS

//go:embed static
var embedStatic embed.FS

//go:embed all:web-src/dist
var embedDist embed.FS

func init() {

	//Sub 去掉顶层目录前缀，消费方拿到的是以资源目录自身为根的 fs.FS
	templatesFS, err := fs.Sub(embedTemplates, "templates")
	if err != nil {
		//嵌入内容编译期已固定，读取失败说明二进制损坏，快速失败
		panic(err)
	}
	staticFS, err := fs.Sub(embedStatic, "static")
	if err != nil {
		panic(err)
	}
	distFS, err := fs.Sub(embedDist, "web-src/dist")
	if err != nil {
		panic(err)
	}

	services.WebAssetS.InstallWebAssets(templatesFS, staticFS, distFS)
}
