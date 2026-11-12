package services

import (
	"strings"
	"time"

	captcha "github.com/hicode0101/go-captcha"
	"github.com/hicode0101/go-logger"
)

// 验证码类型常量（config.json 的 CaptchaType 取值）
const (
	//CaptchaTypeAlpha 数字 + 字母
	CaptchaTypeAlpha = "alpha"
	//CaptchaTypeChinese 中文（拼音注音字体渲染）
	CaptchaTypeChinese = "chinese"
)

// loginCaptchaCharset 数字+字母验证码字符集：
// 在库默认字符集基础上剔除肉眼易混淆的 0/O、1/l/I，降低人工辨识出错率
const loginCaptchaCharset = "23456789abcdefghjkmnpqrstuvwxyz"

// captchaTTL 验证码有效期：超时未使用的验证码自动失效，需重新获取
const captchaTTL = 5 * time.Minute

// captchaAlphaFonts 数字+字母验证码的西文手写字体池（避免启动即加载大体积中文字体）
var captchaAlphaFonts = []string{"3Dumb.ttf", "ApothecaryFont.ttf", "DENNEthree-dee.ttf", "actionj.ttf"}

// CaptchaService 登录图形验证码服务（go-captcha 封装）：
//   - alpha：StringEngine 数字+字母
//   - chinese：ChineseEngine + 内置拼音注音字体 pinyin-cn.ttc（汉字上方标注拼音）
//
// 答案仓库为进程内一次性存储：校验时无论成败都消费（防重放），TTL 自动过期；
// 验证码类型按 ConfigS.CaptchaType 实时切换，改配置无需重启
type CaptchaService struct {
	//答案仓库：会话 id → 正确答案
	repo captcha.Repository
	//数字+字母引擎
	alphaEngine captcha.Engine
	//中文引擎（拼音注音字体）
	chineseEngine captcha.Engine
}

// Init 初始化引擎与答案仓库（在 InitServices.go 的 init() 中调用）
func (_self *CaptchaService) Init() {
	_self.repo = captcha.NewMemRepository(10240, captchaTTL)
	_self.alphaEngine = captcha.NewStringEngine(52, 180, 2,
		captcha.LineOptionSlime, 4, loginCaptchaCharset, nil, nil, captchaAlphaFonts)
	//中文验证码画布更高（拼音标注额外占一行）；显式指定拼音注音字体
	_self.chineseEngine = captcha.NewChineseEngine(64, 200, 2,
		captcha.LineOptionSine, 4, captcha.CharsetChinese, nil, nil, []string{"pinyin-cn.ttc"})
	logger.Debug("[CaptchaService] ready")
}

// engineByType 按类型返回引擎；空值或非法类型回退数字+字母
func (_self *CaptchaService) engineByType(captchaType string) captcha.Engine {
	if captchaType == CaptchaTypeChinese {
		return _self.chineseEngine
	}
	return _self.alphaEngine
}

// currentEngine 按当前配置返回生效引擎（登录页验证码的实际类型）
func (_self *CaptchaService) currentEngine() captcha.Engine {
	return _self.engineByType(ConfigS.CaptchaType)
}

// Gen 生成一道登录验证码：返回会话 id 与 base64 图片（data:image/png;base64,...），
// 前端将 id 随登录请求原样传回，图片直接放入 <img src>
func (_self *CaptchaService) Gen() (string, string, error) {
	id, encoded, _, err := captcha.NewService(_self.currentEngine(), _self.repo).Create()
	if err != nil {
		logger.Error("Gen captcha error: ", err)
		return "", "", err
	}
	return id, encoded, nil
}

// GenByType 按指定类型生成验证码（系统设置效果预览用）：
// 预览跟随表单选择即时出图，保存配置前不影响登录页的实际校验类型
func (_self *CaptchaService) GenByType(captchaType string) (string, string, error) {
	id, encoded, _, err := captcha.NewService(_self.engineByType(captchaType), _self.repo).Create()
	if err != nil {
		logger.Error("Gen captcha by type error: ", err)
		return "", "", err
	}
	return id, encoded, nil
}

// Verify 校验并消费验证码：无论成败均删除（防重放），
// 空会话 id 或空输入一律不通过
func (_self *CaptchaService) Verify(id, input string) bool {
	return _self.repo.Match(strings.TrimSpace(id), strings.TrimSpace(input), true)
}
