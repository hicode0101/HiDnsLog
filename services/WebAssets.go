package services

import (
	"io/fs"
)

// WebAssetsService go:embed 注入的 Web 资源容器（SSR 模板 / 静态资源 / 前端构建产物）。
//
// go:embed 指令的路径只能相对其所在包目录解析，而 templates/、static/、web-src/dist/
// 位于项目根（package main），因此嵌入声明必须放在根目录的 WebEmbed.go，
// 本类只承载资源句柄与模式判定，供 WebServer 与 controller 统一消费
type WebAssetsService struct {
	//Templates SSR 模板根（原 templates/ 目录）
	Templates fs.FS
	//Static 静态资源根（原 static/ 目录）
	Static fs.FS
	//Dist 前端构建产物根（原 web-src/dist/ 目录）；产物未真实构建时为 nil
	Dist fs.FS
}

// InstallWebAssets 注入嵌入资源句柄，并按 dist 内是否含 index.html 判定 SPA 模式。
// 由 package main 的 WebEmbed.go 在 init() 中调用（嵌入资源编译期就位）；
// WebAssetS 实例本身仍按规范装配于 InitServices.go
func (_self *WebAssetsService) InstallWebAssets(templates, static, dist fs.FS) {
	_self.Templates = templates
	_self.Static = static

	//dist 含真实 index.html 才视为 SPA 模式；仅嵌入占位文件（未构建前端）时回落 SSR 欢迎页
	if _, statErr := fs.Stat(dist, "index.html"); statErr == nil {
		_self.Dist = dist
	}
}

// IsSpaMode 前端构建产物是否已嵌入（决定 "/" 由 SPA 承载还是 SSR 欢迎页承载）
func (_self *WebAssetsService) IsSpaMode() bool {
	return _self.Dist != nil
}
