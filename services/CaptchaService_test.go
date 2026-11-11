package services

import "testing"

// TestCaptchaGen 生成主链路：两种类型均能出图（id 与 base64 图片非空）
func TestCaptchaGen(t *testing.T) {
	captchaS := new(CaptchaService)
	captchaS.Init()

	for _, captchaType := range []string{CaptchaTypeAlpha, CaptchaTypeChinese} {
		ConfigS.CaptchaType = captchaType
		id, image, err := captchaS.Gen()
		if err != nil {
			t.Fatalf("Gen (%s) error: %v", captchaType, err)
		}
		if id == "" || len(image) == 0 {
			t.Fatalf("Gen (%s) returned empty id/image", captchaType)
		}
	}
}

// TestCaptchaVerify 校验与一次性消费：答案命中一次后即失效，空输入不通过
func TestCaptchaVerify(t *testing.T) {
	captchaS := new(CaptchaService)
	captchaS.Init()

	//直接写入答案构造已知题目：大小写不敏感
	captchaS.repo.Put("test-id-1", "AB12")
	if !captchaS.Verify("test-id-1", "ab12") {
		t.Fatalf("verify with correct answer should pass")
	}
	//consume 语义：无论成败都消费，同一 id 第二次校验必须失败
	if captchaS.Verify("test-id-1", "ab12") {
		t.Fatalf("captcha should be consumed after first verify")
	}

	//错误答案同样不通过
	captchaS.repo.Put("test-id-2", "cd34")
	if captchaS.Verify("test-id-2", "zz99") {
		t.Fatalf("verify with wrong answer should fail")
	}

	//空会话 id / 空输入一律不通过
	captchaS.repo.Put("test-id-3", "ef56")
	if captchaS.Verify("", "ef56") || captchaS.Verify("test-id-3", "") {
		t.Fatalf("verify with empty id or empty input should fail")
	}
}
