package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"akioi/internal/config"
	"akioi/internal/model"
	rediskeys "akioi/internal/redis"

	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	// ErrAINotEnabled 表示后台没有启用 AI 分析，或缺少 API Key。
	ErrAINotEnabled = errors.New("AI 错因分析尚未启用，请联系管理员")
	// ErrAIDailyLimit 表示该用户当天的分析次数已用完。
	ErrAIDailyLimit = errors.New("今日 AI 分析次数已用完，请明天再试")
)

const (
	// aiRequestTimeout 给模型留出思考与生成的时间，超过即放弃，避免请求一直挂在前端。
	aiRequestTimeout = 90 * time.Second
	// 送给模型的代码与题面都有长度上限，避免长代码把上下文撑爆。
	aiMaxCodeRunes      = 6000
	aiMaxStatementRunes = 3000
	aiMaxStderrRunes    = 300
	aiMaxFailingCases   = 3
)

// aiSystemPrompt 固定分析口径：先结论后依据，不编造题目，不直接给完整答案。
const aiSystemPrompt = `你是一名信息学竞赛教练，负责分析学生的在线评测提交为什么没有通过。
请遵守：
1. 用中文回答，先给结论（一句话说明最可能的错误类型），再给依据；
2. 结合给出的代码内容指出具体位置或写法问题，不要凭空编造题目条件、数据范围或测试数据；
3. 针对错误类型给出可操作的修改方向，并提示 1~2 个容易踩坑的边界情况；
4. 不要输出完整可提交的答案代码，最多给出关键片段；
5. 若提供的信息不足以判断，明确说明还需要哪些信息；
6. 使用 Markdown，篇幅控制在 500 字以内。`

// AIAnalysisInput 是交给模型判读的提交信息，不包含测试数据内容。
type AIAnalysisInput struct {
	SubmissionID     uint
	Language         string
	Status           string
	Score            int
	TimeMS           int
	MemoryKB         int
	TimeLimitMS      int
	MemoryLimitMB    int
	Code             string
	CompileError     string
	JudgeMessage     string
	ProblemDisplayID string
	ProblemTitle     string
	ProblemStatement string
	Results          []model.TestcaseResult
}

// AIService 调用 OpenAI 兼容的对话补全接口生成错因分析。
type AIService struct {
	db       *gorm.DB
	cfg      *config.Config
	rdb      *goredis.Client
	settings *SettingService
	client   *http.Client
}

func NewAI(db *gorm.DB, cfg *config.Config, rdb *goredis.Client, settings *SettingService) *AIService {
	return &AIService{
		db:       db,
		cfg:      cfg,
		rdb:      rdb,
		settings: settings,
		client:   &http.Client{Timeout: aiRequestTimeout},
	}
}

// Enabled 表示后台已开启且已配置 API Key。
func (s *AIService) Enabled() bool {
	settings := s.settings.Current()
	return settings.AIEnabled && s.settings.Secrets().AIAPIKey != ""
}

// Model 返回当前使用的模型名，供前端提示。
func (s *AIService) Model() string {
	return s.settings.Current().AIModel
}

// Analyze 生成错因分析；userID 用于每日次数限制。
func (s *AIService) Analyze(ctx context.Context, userID uint, in AIAnalysisInput) (string, error) {
	if !s.Enabled() {
		return "", ErrAINotEnabled
	}
	settings := s.settings.Current()

	used, err := s.dailyUsed(ctx, userID)
	if err != nil {
		return "", err
	}
	if settings.AIDailyLimit > 0 && used >= int64(settings.AIDailyLimit) {
		return "", ErrAIDailyLimit
	}

	content, err := s.complete(ctx, settings, []map[string]string{
		{"role": "system", "content": aiSystemPrompt},
		{"role": "user", "content": buildAIUserPrompt(in)},
	})
	if err != nil {
		return "", err
	}
	// 只有成功拿到结果才计数，网络或上游故障不消耗用户额度。
	if _, err := s.rdb.Incr(ctx, aiDailyKey(userID)).Result(); err == nil {
		_ = s.rdb.Expire(ctx, aiDailyKey(userID), 25*time.Hour).Err()
	}
	return content, nil
}

// RemainingQuota 返回当天剩余次数；limit 为 0 表示不限制，此时返回 -1。
func (s *AIService) RemainingQuota(ctx context.Context, userID uint) int64 {
	limit := s.settings.Current().AIDailyLimit
	if limit <= 0 {
		return -1
	}
	used, err := s.dailyUsed(ctx, userID)
	if err != nil {
		return int64(limit)
	}
	left := int64(limit) - used
	if left < 0 {
		return 0
	}
	return left
}

func (s *AIService) dailyUsed(ctx context.Context, userID uint) (int64, error) {
	value, err := s.rdb.Get(ctx, aiDailyKey(userID)).Int64()
	if errors.Is(err, goredis.Nil) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("读取 AI 使用次数失败: %w", err)
	}
	return value, nil
}

func aiDailyKey(userID uint) string {
	return fmt.Sprintf("%s%d:%s", rediskeys.KeyAIDailyPrefix, userID, time.Now().Format("2006-01-02"))
}

// complete 调用 OpenAI 兼容接口，返回助手消息内容。
func (s *AIService) complete(ctx context.Context, settings RuntimeSettings, messages []map[string]string) (string, error) {
	payload := map[string]any{
		"model":       settings.AIModel,
		"messages":    messages,
		"max_tokens":  settings.AIMaxTokens,
		"temperature": settings.AITemperature,
		"stream":      false,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("构造 AI 请求失败: %w", err)
	}

	endpoint := strings.TrimRight(settings.AIBaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("构造 AI 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.settings.Secrets().AIAPIKey)

	resp, err := s.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "", errors.New("AI 接口响应超时，请稍后重试")
		}
		return "", fmt.Errorf("调用 AI 接口失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// 只读取有限长度，避免异常响应把内存打满
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("读取 AI 响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AI 接口返回 %d：%s", resp.StatusCode, upstreamMessage(raw))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", errors.New("AI 接口返回的不是预期的 JSON 结构")
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", errors.New("AI 没有返回分析内容，请稍后重试")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

// upstreamMessage 从错误响应里提取可读信息，兼容 OpenAI 的 {"error":{"message":...}} 结构。
func upstreamMessage(raw []byte) string {
	var parsed struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &parsed); err == nil && parsed.Error.Message != "" {
		return truncateRunes(parsed.Error.Message, 200)
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return "无错误信息"
	}
	return truncateRunes(text, 200)
}

// buildAIUserPrompt 把提交信息拼成一段结构化文本；测试数据内容一律不外发。
func buildAIUserPrompt(in AIAnalysisInput) string {
	var b strings.Builder
	b.WriteString("## 题目\n")
	if in.ProblemDisplayID != "" {
		fmt.Fprintf(&b, "%s %s\n", in.ProblemDisplayID, in.ProblemTitle)
	} else {
		b.WriteString(in.ProblemTitle + "\n")
	}
	if statement := strings.TrimSpace(in.ProblemStatement); statement != "" {
		b.WriteString("题面（可能被截断）：\n")
		b.WriteString(truncateRunes(statement, aiMaxStatementRunes))
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "\n限制：时间 %d ms，内存 %d MB\n", in.TimeLimitMS, in.MemoryLimitMB)

	b.WriteString("\n## 提交结果\n")
	fmt.Fprintf(&b, "语言：%s\n状态：%s\n得分：%d\n用时：%d ms\n内存：%d KB\n",
		languageDisplayName(in.Language), in.Status, in.Score, in.TimeMS, in.MemoryKB)
	if in.JudgeMessage != "" {
		fmt.Fprintf(&b, "评测信息：%s\n", truncateRunes(in.JudgeMessage, 500))
	}
	if in.CompileError != "" {
		b.WriteString("\n编译器输出：\n")
		b.WriteString(truncateRunes(in.CompileError, 2000))
		b.WriteString("\n")
	}

	if failing := failingCases(in.Results); len(failing) > 0 {
		b.WriteString("\n未通过的测试点（最多 3 个）：\n")
		for _, item := range failing {
			fmt.Fprintf(&b, "- #%d %s，用时 %d ms，内存 %d KB", item.Index, item.Status, item.TimeMS, item.MemoryKB)
			if item.Message != "" {
				fmt.Fprintf(&b, "，提示：%s", truncateRunes(item.Message, 200))
			}
			if item.Stderr != "" {
				fmt.Fprintf(&b, "，stderr：%s", truncateRunes(item.Stderr, aiMaxStderrRunes))
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("\n## 代码\n```")
	b.WriteString(in.Language)
	b.WriteString("\n")
	b.WriteString(truncateRunes(in.Code, aiMaxCodeRunes))
	b.WriteString("\n```\n")
	return b.String()
}

// failingCases 取前若干个非通过的测试点，避免把上百个点全塞进提示词。
func failingCases(results []model.TestcaseResult) []model.TestcaseResult {
	out := make([]model.TestcaseResult, 0, aiMaxFailingCases)
	for _, item := range results {
		if item.Status == model.StatusAccepted {
			continue
		}
		out = append(out, item)
		if len(out) >= aiMaxFailingCases {
			break
		}
	}
	return out
}

// languageDisplayName 把语言键转成模型更容易理解的名字。
func languageDisplayName(key string) string {
	for _, item := range model.SupportedLanguages() {
		if item["key"] == key {
			return item["name"]
		}
	}
	return key
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…\n（内容过长已截断）"
}
