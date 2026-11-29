package handler

import (
	"errors"
	"strings"

	"akioi/internal/httpx"
	"akioi/internal/model"
	"akioi/internal/service"

	"github.com/gin-gonic/gin"
)

// AnalyzeSubmission 调用 AI 生成错因分析。
// 只允许提交者本人与管理员使用；会把题面与代码发给配置的 OpenAI 兼容接口，
// 但不会外发任何测试数据内容。
func (h *Handler) AnalyzeSubmission(c *gin.Context) {
	u := httpx.MustUser(c)
	if u == nil {
		return
	}
	id, ok := httpx.PathID(c, "id")
	if !ok {
		return
	}
	var sub model.Submission
	if err := h.DB.First(&sub, id).Error; err != nil {
		httpx.NotFound(c, "提交不存在")
		return
	}
	if sub.UserID != u.ID && !u.IsAdmin() {
		httpx.Forbidden(c, "只能分析自己的提交")
		return
	}
	if !h.AI.Enabled() {
		httpx.BadRequest(c, service.ErrAINotEnabled.Error())
		return
	}

	var problem model.Problem
	// 题目被删除时仍可分析代码与评测结果，只是没有题面
	_ = h.DB.First(&problem, sub.ProblemID).Error

	input := service.AIAnalysisInput{
		SubmissionID:     sub.ID,
		Language:         sub.Language,
		Status:           sub.Status,
		Score:            sub.Score,
		TimeMS:           sub.TimeMS,
		MemoryKB:         sub.MemoryKB,
		TimeLimitMS:      problem.TimeLimitMS,
		MemoryLimitMB:    problem.MemoryLimitMB,
		Code:             sub.Code,
		CompileError:     sub.CompileError,
		JudgeMessage:     sub.JudgeMessage,
		ProblemDisplayID: problem.DisplayID,
		ProblemTitle:     problem.Title,
		ProblemStatement: problemStatement(problem),
		Results:          sub.Results(),
	}

	analysis, err := h.AI.Analyze(c.Request.Context(), u.ID, input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAINotEnabled):
			httpx.BadRequest(c, err.Error())
		case errors.Is(err, service.ErrAIDailyLimit):
			httpx.TooMany(c, httpx.CodeTooManyRequest, err.Error())
		default:
			httpx.ServerError(c, err.Error())
		}
		return
	}

	data := gin.H{
		"analysis": analysis,
		"model":    h.AI.Model(),
	}
	if left := h.AI.RemainingQuota(c.Request.Context(), u.ID); left >= 0 {
		data["remaining"] = left
	}
	httpx.OK(c, data)
}

// problemStatement 把题面各段拼成一段纯文本，控制送进模型的长度。
func problemStatement(p model.Problem) string {
	var b strings.Builder
	appendSection := func(title, body string) {
		if strings.TrimSpace(body) == "" {
			return
		}
		b.WriteString(title)
		b.WriteString("：\n")
		b.WriteString(body)
		b.WriteString("\n\n")
	}
	appendSection("题目描述", p.Description)
	appendSection("输入格式", p.InputFormat)
	appendSection("输出格式", p.OutputFormat)
	appendSection("提示", p.Hint)

	for i, sample := range p.Samples() {
		if i >= 2 {
			break
		}
		b.WriteString("样例输入：\n")
		b.WriteString(sample.Input)
		b.WriteString("\n样例输出：\n")
		b.WriteString(sample.Output)
		b.WriteString("\n\n")
	}
	return strings.TrimSpace(b.String())
}
