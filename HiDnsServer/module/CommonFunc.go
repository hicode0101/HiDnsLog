package module

import (
	"net"
	"net/http"
	"strings"
)

func GetRemoteIP(req *http.Request) string {
	remoteAddr := req.RemoteAddr
	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return ip
}

// 获取客户端真实IP（处理反向代理/CDN场景）
func GetClientIP(req *http.Request) string {
	// 优先从 X-Forwarded-For 头获取（若前端有CDN/负载均衡）
	if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For 格式：clientIP, proxy1IP, proxy2IP
		return strings.Split(xff, ",")[0]
	}
	// 其次从 X-Real-IP 头获取
	if xri := req.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	// 最后从请求远程地址获取（去除端口）
	remoteAddr := req.RemoteAddr
	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return ip
}

// MatchDomain 匹配域名，支持精确匹配和通配符匹配
// 使用方式 strings.HasPrefix(host, "*") && MatchDomain(host, domain)
func MatchDomain(pattern, domain string) bool {
	// 精确匹配
	if pattern == domain {
		return true
	}

	// 检查是否是通配符匹配
	if !strings.HasPrefix(pattern, "*") {
		return false
	}

	// 移除通配符
	suffix := pattern[1:]
	// 检查域名是否以指定后缀结尾，并且后缀前有一个点
	return strings.HasSuffix(domain, suffix) && strings.Count(domain, ".") >= strings.Count(suffix, ".")
}
