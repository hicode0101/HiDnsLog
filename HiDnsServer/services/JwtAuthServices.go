package services

import (
	"HiDnsServer/logger"
	safeRand "crypto/rand"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"io"
	"math/rand"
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
}

func (_self JwtAuthServices) RandomNewKey() []byte {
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

func (_self JwtAuthServices) RandomSafeNewKey() []byte {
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

func (_self JwtAuthServices) GenToken(userName string) string {
	expirDuration := time.Hour * time.Duration(24)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp":      time.Now().Add(expirDuration).Unix(), //过期时间（Expiration Time）
		"iat":      time.Now().Unix(),                    //签发时间（Issued At）
		"sub":      userName,
		"userName": userName,
	})

	//
	jwtToken, err := token.SignedString(_self.SecretKey)

	fmt.Println(jwtToken, err)
	return jwtToken
}

func (_self JwtAuthServices) CheckToken(jwtToken string) bool {

	// Parse takes the token string and a function for looking up the key. The latter is especially
	// useful if you use multiple keys for your application.  The standard is to use 'kid' in the
	// head of the token to identify which key to use, but the parsed token (head and claims) is provided
	// to the callback, providing flexibility.
	token, err := jwt.Parse(jwtToken, func(token *jwt.Token) (interface{}, error) {
		// Don't forget to validate the alg is what you expect:
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}

		// hmacSampleSecret is a []byte containing your secret, e.g. []byte("my_secret_key")
		return _self.SecretKey, nil
	})

	if err != nil {
		logger.Error(jwtToken, err)
		return false
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		fmt.Println(claims["foo"], claims["nbf"])
		return true
	} else {
		logger.Error(jwtToken, err)

	}

	return false
}
