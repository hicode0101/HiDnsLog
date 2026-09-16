package services

import (
	"HiDnsServer/logger"
	safeRand "crypto/rand"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"io"
	"math/rand"
	"sync"
	"time"
)

/*
*

	iss（Issuer）：
	含义：表示 JWT 的签发者，通常是一个唯一的标识符，比如网站的域名或者服务的名称。
	示例："iss": "https://example.com"

	sub（Subject）：
	含义：表示 JWT 的主题，即该 JWT 所面向的用户或实体，通常是一个唯一的用户 ID。
	示例："sub": "1234567890"

	aud（Audience）：
	含义：表示 JWT 的接收者，即该 JWT 预期的接收方，可以是一个或多个值。
	示例："aud": ["https://service1.example.com", "https://service2.example.com"]

	exp（Expiration Time）：
	含义：表示 JWT 的过期时间，是一个 Unix 时间戳，超过这个时间后，JWT 将被视为无效。
	示例："exp": 1679011200

	nbf（Not Before）：
	含义：表示 JWT 的生效时间，是一个 Unix 时间戳，在这个时间之前，JWT 将被视为无效。
	示例："nbf": 1678924800

	iat（Issued At）：
	含义：表示 JWT 的签发时间，是一个 Unix 时间戳。
	示例："iat": 1678924800

	jti（JWT ID）：
	含义：表示 JWT 的唯一标识符，用于防止 JWT 被重复使用，通常是一个随机生成的字符串。
	示例："jti": "abcdef123456"
*/
type JwtAuthServices struct {
	SecretKey []byte
	//主动失效的黑名单：token -> 过期时间戳，读写并发须加锁；
	//过期项在校验时顺带清理，避免 map 无限增长
	blackMu   sync.RWMutex
	BlackList map[string]int64
}

func (_self *JwtAuthServices) InitReady() {
	_self.BlackList = make(map[string]int64)
	//每次启动服务，都使用新的随机密钥
	_self.SecretKey = _self.RandomSafeNewKey()
}

func (_self *JwtAuthServices) RandomNewKey() []byte {
	//伪随机数生成方式（PRNG），有时间可预测性
	const length = 16

	// 定义所有可能的字符
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	// 初始化随机数种子
	rand.Seed(time.Now().UnixNano())
	// 创建一个长度为 length 的字节切片
	result := make([]byte, length)
	// 循环 length 次，每次随机选择一个字符
	for i := range result {
		result[i] = charset[rand.Intn(len(charset))]
	}

	return result
}

func (_self *JwtAuthServices) RandomSafeNewKey() []byte {
	//安全的随机方式

	const length = 16

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	_, err := io.ReadFull(safeRand.Reader, result)
	if err != nil {
		return []byte("CafeBabe")
	}
	for i := 0; i < length; i++ {
		result[i] = charset[int(result[i])%len(charset)]
	}

	return result
}

func (_self *JwtAuthServices) GenToken(userName string) string {
	expirDuration := time.Hour * time.Duration(24)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp":      time.Now().Add(expirDuration).Unix(), //过期时间（Expiration Time）
		"iat":      time.Now().Unix(),                    //签发时间（Issued At）
		"sub":      userName,
		"userName": userName,
	})

	//
	jwtToken, err := token.SignedString(_self.SecretKey)

	if err != nil {
		logger.Error("GenToken SignedString", err)

	}

	return jwtToken
}

func (_self *JwtAuthServices) CheckToken(jwtToken string) (bool, jwt.MapClaims) {
	if _self.IsExpireToken(jwtToken) {
		logger.Warn("IsExpireToken", jwtToken)
		return false, nil
	}

	//jwt.Parse 方法会对token进行多项校验，比如 exp nbf iat aud iss sub 等
	//如果token被篡改过，或者token过期，或者token的签名不正确，都会返回错误
	//除了 jwt.Parse 方法，还可以使用 jwt.ParseWithClaims 方法，
	//https://golang-jwt.github.io/jwt/usage/parse/
	token, err := jwt.Parse(jwtToken, func(token *jwt.Token) (interface{}, error) {
		// Don't forget to validate the alg is what you expect:
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}

		// SecretKey is a []byte containing your secret, e.g. []byte("my_secret_key")
		return _self.SecretKey, nil
	})

	if err != nil {
		logger.Warn(jwtToken, err)
		return false, nil
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		//token有效
		//fmt.Println(claims["exp"], claims["sub"])
		//
		return true, claims
	} else {
		logger.Error(jwtToken, err)

	}

	return false, nil
}

func (_self *JwtAuthServices) ExpireToken(jwtToken string) bool {
	//主动失效的token 加入黑名单，记录其原过期时间
	exp := time.Now().Add(24 * time.Hour).Unix()
	if token, _, err := new(jwt.Parser).ParseUnverified(jwtToken, jwt.MapClaims{}); err == nil {
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if v, ok := claims["exp"].(float64); ok && v > 0 {
				exp = int64(v)
			}
		}
	}

	_self.blackMu.Lock()
	_self.BlackList[jwtToken] = exp
	_self.blackMu.Unlock()
	return true
}

func (_self *JwtAuthServices) IsExpireToken(jwtToken string) bool {
	_self.blackMu.RLock()
	exp, ok := _self.BlackList[jwtToken]
	_self.blackMu.RUnlock()

	if !ok {
		return false
	}

	if time.Now().Unix() > exp {
		//黑名单项本身已过期，token 自然失效，顺带清理避免 map 无限增长
		_self.blackMu.Lock()
		delete(_self.BlackList, jwtToken)
		_self.blackMu.Unlock()
		return false
	}

	return true
}
