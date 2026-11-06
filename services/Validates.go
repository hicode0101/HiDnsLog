package services

import (
	"errors"
	"strings"

	"github.com/hicode0101/go-utils/utils"
)

// utilsString 别名：域名/目标格式校验统一走 go-utils
var utilsString = utils.String

// splitAndTrimTargets 解析目标文本按行拆分、去空白、滤空行
func splitAndTrimTargets(targetAddr string) []string {
	raw := strings.Split(targetAddr, "\n")
	targets := make([]string, 0, len(raw))
	for _, t := range raw {
		t = strings.TrimSpace(t)
		if t != "" {
			targets = append(targets, t)
		}
	}
	return targets
}

// validateTarget 按记录类型校验单条解析目标
func validateTarget(dnsType uint16, targetAddr string) error {
	switch dnsType {
	case 1: // dns.TypeA
		if !utils.String.IsIPv4(targetAddr) {
			return errors.New("A record target must be IPv4")
		}
	case 28: // dns.TypeAAAA
		if !utils.String.IsIPv6(targetAddr) {
			return errors.New("AAAA record target must be IPv6")
		}
	case 5, 15: // dns.TypeCNAME / dns.TypeMX
		if !utils.String.IsDomain(targetAddr) {
			return errors.New("CNAME/MX record target must be a domain")
		}
	case 16: // dns.TypeTXT
		//单段 TXT 字符串超过 255 字节会导致应答报文打包失败
		if len(targetAddr) > 255 {
			return errors.New("TXT record target max length is 255 bytes")
		}
	case 2: // dns.TypeNS
		if !utils.String.IsDomain(targetAddr) {
			return errors.New("NS record target must be a domain")
		}
	default:
		return errors.New("unsupported dns type")
	}

	return nil
}
