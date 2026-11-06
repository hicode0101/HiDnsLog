package services

import (
	"crypto/rand"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/hicode0101/go-logger"
)

// JwtAuthService JWT 认证服务：
//   - 每次服务启动随机生成签名密钥，重启后旧 token 全部失效（安全优先）
//   - 主动失效（退出登录）的 token 进入黑名单，校验时顺带清理过期项
type JwtAuthService struct {
	secretKey []byte
	blackMu   sync.RWMutex
	blackList map[string]int64
}

// TokenExpireDuration token 有效期
const TokenExpireDuration = time.Hour * 24

// Init 初始化：生成随机密钥与黑名单（在 InitServices.go 的 init() 中调用）
func (_self *JwtAuthService) Init() {
	_self.blackList = make(map[string]int64)
	_self.secretKey = _self.randomSafeKey()
}

// randomSafeKey 安全随机生成签名密钥
func (_self *JwtAuthService) randomSafeKey() []byte {
	const length = 32

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	if _, err := io.ReadFull(rand.Reader, result); err != nil {
		//安全随机不可用时兜底固定串（不应发生，发生说明系统熵源异常）
		logger.Error("Random key error: ", err)
		return []byte("HiDnsLog-Jwt-Secret-Key")
	}
	for i := 0; i < length; i++ {
		result[i] = charset[int(result[i])%len(charset)]
	}

	return result
}

// GenToken 为用户签发 token（claims 携带用户名）
func (_self *JwtAuthService) GenToken(userName string) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp":      time.Now().Add(TokenExpireDuration).Unix(), //过期时间
		"iat":      time.Now().Unix(),                          //签发时间
		"sub":      userName,
		"userName": userName,
	})

	jwtToken, err := token.SignedString(_self.secretKey)
	if err != nil {
		logger.Error("GenToken SignedString error: ", err)
		return ""
	}

	return jwtToken
}

// CheckToken 校验 token：黑名单 + 签名 + 过期时间，返回是否有效与 claims
func (_self *JwtAuthService) CheckToken(jwtToken string) (bool, jwt.MapClaims) {
	if _self.IsExpireToken(jwtToken) {
		return false, nil
	}

	//jwt.Parse 会校验签名与 exp/nbf/iat 等 claims，
	//篡改、过期、签名不符都会返回错误
	token, err := jwt.Parse(jwtToken, func(token *jwt.Token) (interface{}, error) {
		//校验签名算法，防止 alg 混淆攻击
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return _self.secretKey, nil
	})

	if err != nil {
		return false, nil
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return true, claims
	}

	return false, nil
}

// ExpireToken 主动失效 token（退出登录）：加入黑名单并记录其原过期时间
func (_self *JwtAuthService) ExpireToken(jwtToken string) bool {
	exp := time.Now().Add(TokenExpireDuration).Unix()
	if token, _, err := new(jwt.Parser).ParseUnverified(jwtToken, jwt.MapClaims{}); err == nil {
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if v, ok := claims["exp"].(float64); ok && v > 0 {
				exp = int64(v)
			}
		}
	}

	_self.blackMu.Lock()
	_self.blackList[jwtToken] = exp
	_self.blackMu.Unlock()
	return true
}

// IsExpireToken 判断 token 是否已被主动失效；
// 黑名单项自身过期后顺带清理，避免 map 无限增长
func (_self *JwtAuthService) IsExpireToken(jwtToken string) bool {
	_self.blackMu.RLock()
	exp, ok := _self.blackList[jwtToken]
	_self.blackMu.RUnlock()

	if !ok {
		return false
	}

	if time.Now().Unix() > exp {
		_self.blackMu.Lock()
		delete(_self.blackList, jwtToken)
		_self.blackMu.Unlock()
		return false
	}

	return true
}
