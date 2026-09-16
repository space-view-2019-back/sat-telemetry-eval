package auth

import (
	"testing"
)

func TestGenerateCaptcha_ReturnsIDAndImage(t *testing.T) {
	s := &Service{}
	resp, err := s.GenerateCaptcha()
	if err != nil {
		t.Fatalf("GenerateCaptcha() error = %v", err)
	}
	if resp.CaptchaID == "" {
		t.Fatal("CaptchaID 为空")
	}
	if resp.CaptchaImage == "" {
		t.Fatal("CaptchaImage 为空")
	}
	prefixLen := 20
	if len(resp.CaptchaImage) < prefixLen {
		prefixLen = len(resp.CaptchaImage)
	}
	if len(resp.CaptchaImage) < 20 || resp.CaptchaImage[:10] != "data:image" {
		t.Fatalf("CaptchaImage 不是 data URL: prefix=%q", resp.CaptchaImage[:prefixLen])
	}
}

func TestVerifyCaptcha_SharedStoreAcrossRequests(t *testing.T) {
	s := &Service{}

	// 生成两次，确保使用共享 store（而非每次新建后答案丢失）
	resp1, err := s.GenerateCaptcha()
	if err != nil {
		t.Fatalf("GenerateCaptcha() #1 error = %v", err)
	}
	resp2, err := s.GenerateCaptcha()
	if err != nil {
		t.Fatalf("GenerateCaptcha() #2 error = %v", err)
	}
	if resp1.CaptchaID == resp2.CaptchaID {
		t.Fatal("两次生成的 CaptchaID 不应相同")
	}

	// peekAnswer 仅测试用：通过 Verify 前先确认 store 仍持有答案
	// 用错误答案不应消耗正确条目的存在性——Verify 会 clear，所以这里验证「错误答案失败但 id 仍有效」较难。
	// 改为：生成后立刻用 peek 接口取答案（见 service 测试辅助）。
	answer := peekCaptchaAnswer(resp1.CaptchaID)
	if answer == "" {
		t.Fatal("共享 store 中找不到验证码答案（每次新建 store 会导致此失败）")
	}

	if !s.VerifyCaptcha(resp1.CaptchaID, answer) {
		t.Fatal("正确答案校验应通过")
	}
	// 校验后已清除，再次校验应失败
	if s.VerifyCaptcha(resp1.CaptchaID, answer) {
		t.Fatal("验证码应一次性使用，二次校验应失败")
	}

	// resp2 仍应可校验（证明不是单次请求级 store）
	answer2 := peekCaptchaAnswer(resp2.CaptchaID)
	if answer2 == "" {
		t.Fatal("第二次生成的验证码答案丢失")
	}
	if !s.VerifyCaptcha(resp2.CaptchaID, answer2) {
		t.Fatal("第二次生成的正确答案校验应通过")
	}
}

func TestVerifyCaptcha_WrongAnswer(t *testing.T) {
	s := &Service{}
	resp, err := s.GenerateCaptcha()
	if err != nil {
		t.Fatalf("GenerateCaptcha() error = %v", err)
	}
	if s.VerifyCaptcha(resp.CaptchaID, "______") {
		t.Fatal("错误答案不应通过")
	}
}
