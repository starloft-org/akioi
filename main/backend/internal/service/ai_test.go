package service

import (
	"strings"
	"testing"

	"akioi/internal/model"
)

func TestNormalizeAISettings(t *testing.T) {
	base := DefaultRuntimeSettings()

	// 关闭状态下允许留空，但类型与范围仍要校验
	off, err := NormalizeRuntimeSettings(base)
	if err != nil {
		t.Fatalf("默认设置应可用: %v", err)
	}
	if off.AIMaxTokens != 1500 || off.AITemperature != 0.3 || off.AIDailyLimit != 20 {
		t.Fatalf("默认 AI 参数不符: %+v", off)
	}

	enabled := base
	enabled.AIEnabled = true
	if _, err := NormalizeRuntimeSettings(enabled); err == nil {
		t.Fatal("启用 AI 但没填接口地址应报错")
	}

	enabled.AIBaseURL = "https://api.deepseek.com/v1/"
	if _, err := NormalizeRuntimeSettings(enabled); err == nil {
		t.Fatal("启用 AI 但没填模型名应报错")
	}

	enabled.AIModel = "deepseek-chat"
	normalized, err := NormalizeRuntimeSettings(enabled)
	if err != nil {
		t.Fatalf("合法配置不应报错: %v", err)
	}
	if normalized.AIBaseURL != "https://api.deepseek.com/v1" {
		t.Fatalf("接口地址未去掉末尾斜杠: %s", normalized.AIBaseURL)
	}

	invalid := normalized
	invalid.AITemperature = 3
	if _, err := NormalizeRuntimeSettings(invalid); err == nil {
		t.Fatal("温度超过 2 应报错")
	}
	invalid = normalized
	invalid.AIMaxTokens = 10
	if _, err := NormalizeRuntimeSettings(invalid); err == nil {
		t.Fatal("回复长度过小应报错")
	}
	invalid = normalized
	invalid.AIBaseURL = "ftp://example.com"
	if _, err := NormalizeRuntimeSettings(invalid); err == nil {
		t.Fatal("非 http(s) 地址应报错")
	}
}

func TestSecretsAIKeyLifecycle(t *testing.T) {
	base := Secrets{JWTSecret: "x"}

	// 留空表示保持原值
	merged, err := Secrets{AIAPIKey: "sk-old", JWTSecret: "x"}.Merge(SecretsPatch{})
	if err != nil {
		t.Fatal(err)
	}
	if merged.AIAPIKey != "sk-old" {
		t.Fatalf("AI Key 不应被清空: %q", merged.AIAPIKey)
	}

	merged, err = base.Merge(SecretsPatch{AIAPIKey: "sk-new"})
	if err != nil {
		t.Fatal(err)
	}
	if merged.AIAPIKey != "sk-new" {
		t.Fatalf("AI Key 未写入: %q", merged.AIAPIKey)
	}
	if !merged.Status()["ai_api_key_configured"] {
		t.Fatal("状态里应显示 AI Key 已配置")
	}

	cleared, err := merged.Merge(SecretsPatch{Clear: []string{"ai"}})
	if err != nil {
		t.Fatal(err)
	}
	if cleared.AIAPIKey != "" {
		t.Fatalf("按分组清除后应为空: %q", cleared.AIAPIKey)
	}

	// 启用 AI 但没有 Key 时禁止保存
	settings := DefaultRuntimeSettings()
	settings.AIEnabled = true
	settings.AIBaseURL = "https://api.openai.com/v1"
	settings.AIModel = "gpt-4o-mini"
	if err := cleared.Validate(settings); err == nil {
		t.Fatal("启用 AI 却缺少 API Key 应当报错")
	}
	if err := merged.Validate(settings); err != nil {
		t.Fatalf("有 Key 时应通过校验: %v", err)
	}
}

func TestBuildAIUserPrompt(t *testing.T) {
	input := AIAnalysisInput{
		SubmissionID:     9,
		Language:         "python",
		Status:           model.StatusWrongAnswer,
		Score:            40,
		TimeMS:           120,
		MemoryKB:         9000,
		TimeLimitMS:      1000,
		MemoryLimitMB:    128,
		Code:             "print(1)",
		ProblemDisplayID: "A0001",
		ProblemTitle:     "A+B Problem",
		ProblemStatement: "输入两个整数，输出它们的和。",
		Results: []model.TestcaseResult{
			{Index: 1, Status: model.StatusAccepted},
			{Index: 2, Status: model.StatusWrongAnswer, Message: "第 1 行不一致"},
			{Index: 3, Status: model.StatusWrongAnswer, Message: "第 3 行不一致"},
			{Index: 4, Status: model.StatusRuntimeError, Stderr: "ZeroDivisionError"},
			{Index: 5, Status: model.StatusWrongAnswer, Message: "第 5 行不一致"},
		},
	}
	prompt := buildAIUserPrompt(input)

	for _, want := range []string{
		"A0001 A+B Problem",
		"时间 1000 ms，内存 128 MB",
		"Python 3",
		"WrongAnswer",
		"第 1 行不一致",
		"ZeroDivisionError",
		"```python",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("提示词缺少 %q", want)
		}
	}
	// 只放前三个未通过测试点，且不包含通过的测试点
	if strings.Contains(prompt, "第 5 行不一致") {
		t.Error("未通过测试点只应取前 3 个")
	}
	if strings.Contains(prompt, "#1 Accepted") {
		t.Error("通过的测试点不应进入提示词")
	}
}

func TestBuildAIUserPromptTruncatesLongCode(t *testing.T) {
	input := AIAnalysisInput{
		Language: "cpp",
		Code:     strings.Repeat("a", aiMaxCodeRunes+500),
	}
	prompt := buildAIUserPrompt(input)
	if !strings.Contains(prompt, "内容过长已截断") {
		t.Fatal("超长代码应被截断并标注")
	}
	if len([]rune(prompt)) > aiMaxCodeRunes+2000 {
		t.Fatalf("截断后仍然过长: %d", len([]rune(prompt)))
	}
}

func TestUpstreamMessage(t *testing.T) {
	got := upstreamMessage([]byte(`{"error":{"message":"Incorrect API key provided"}}`))
	if got != "Incorrect API key provided" {
		t.Fatalf("未解析出 OpenAI 错误信息: %q", got)
	}
	if got := upstreamMessage([]byte("  plain text  ")); got != "plain text" {
		t.Fatalf("纯文本错误信息处理不对: %q", got)
	}
	if got := upstreamMessage(nil); got != "无错误信息" {
		t.Fatalf("空响应应给出兜底文案: %q", got)
	}
}
