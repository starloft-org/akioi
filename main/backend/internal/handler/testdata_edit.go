package handler

import (
	"akioi/internal/httpx"
	"akioi/internal/logger"
	"akioi/internal/model"

	"github.com/gin-gonic/gin"
)

// testcaseScoreInput 是修改单个测试点设置（分值与时限）的请求项。
type testcaseScoreInput struct {
	Index       int `json:"index"`
	Score       int `json:"score"`
	TimeLimitMS int `json:"time_limit_ms"`
}

// AdminUpdateTestdataScores 修改后台题目各测试点的分值。
func (h *Handler) AdminUpdateTestdataScores(c *gin.Context) {
	id, ok := httpx.PathID(c, "id")
	if !ok {
		return
	}
	var p model.Problem
	if err := h.DB.First(&p, id).Error; err != nil {
		httpx.NotFound(c, "题目不存在")
		return
	}
	h.updateProblemTestdataScores(c, &p)
}

// AdminReorderTestdata 调整后台题目测试点的顺序。
func (h *Handler) AdminReorderTestdata(c *gin.Context) {
	id, ok := httpx.PathID(c, "id")
	if !ok {
		return
	}
	var p model.Problem
	if err := h.DB.First(&p, id).Error; err != nil {
		httpx.NotFound(c, "题目不存在")
		return
	}
	h.reorderProblemTestdata(c, &p)
}

// MyUpdateTestdataScores 修改自己题目各测试点的分值。
func (h *Handler) MyUpdateTestdataScores(c *gin.Context) {
	p, ok := h.loadManageableProblem(c)
	if !ok {
		return
	}
	h.updateProblemTestdataScores(c, p)
}

// MyReorderTestdata 调整自己题目测试点的顺序。
func (h *Handler) MyReorderTestdata(c *gin.Context) {
	p, ok := h.loadManageableProblem(c)
	if !ok {
		return
	}
	h.reorderProblemTestdata(c, p)
}

func (h *Handler) updateProblemTestdataScores(c *gin.Context, p *model.Problem) {
	var req struct {
		Scores []testcaseScoreInput `json:"scores"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "分值参数格式错误")
		return
	}
	scores := make(map[int]int, len(req.Scores))
	limits := make(map[int]int, len(req.Scores))
	for _, item := range req.Scores {
		if item.Index <= 0 {
			httpx.BadRequest(c, "测试点序号非法")
			return
		}
		if item.Score < 0 {
			httpx.BadRequest(c, "测试点分值不能为负数")
			return
		}
		if item.TimeLimitMS < 0 || item.TimeLimitMS > 60000 {
			httpx.BadRequest(c, "测试点时限需在 0 到 60000 毫秒之间")
			return
		}
		scores[item.Index] = item.Score
		limits[item.Index] = item.TimeLimitMS
	}
	if err := h.Testdata.UpdateScores(p.ID, scores, limits); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	logger.Businessf("题目 %s 的测试点分值已更新", p.DisplayID)
	fresh := *p
	if err := h.DB.First(&fresh, p.ID).Error; err != nil {
		httpx.ServerError(c, "题目不存在")
		return
	}
	// 分值变化后由后端进程在后台重新推送，前端不展示推送过程。
	h.scheduleProblemSync(fresh.ID)
	h.respondProblemTestdata(c, &fresh)
}

// AdminUpdateTestdataSubtasks 更新子任务定义与各测试点的分组。
func (h *Handler) AdminUpdateTestdataSubtasks(c *gin.Context) {
	id, ok := httpx.PathID(c, "id")
	if !ok {
		return
	}
	var p model.Problem
	if err := h.DB.First(&p, id).Error; err != nil {
		httpx.NotFound(c, "题目不存在")
		return
	}
	var req struct {
		Subtasks []struct {
			Name  string `json:"name"`
			Score int    `json:"score"`
			Cases []int  `json:"cases"`
		} `json:"subtasks"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "子任务参数格式错误")
		return
	}
	subtasks := make([]model.Subtask, 0, len(req.Subtasks))
	for _, st := range req.Subtasks {
		subtasks = append(subtasks, model.Subtask{Name: st.Name, Score: st.Score, Cases: st.Cases})
	}
	if err := h.Testdata.UpdateSubtasks(p.ID, subtasks); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	logger.Businessf("题目 %s 的子任务已更新", p.DisplayID)
	fresh := p
	if err := h.DB.First(&fresh, p.ID).Error; err != nil {
		httpx.ServerError(c, "题目不存在")
		return
	}
	h.scheduleProblemSync(fresh.ID)
	h.respondProblemTestdata(c, &fresh)
}

func (h *Handler) reorderProblemTestdata(c *gin.Context, p *model.Problem) {
	var req struct {
		Order []int `json:"order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "排序参数格式错误")
		return
	}
	if err := h.Testdata.Reorder(p.ID, req.Order); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	logger.Businessf("题目 %s 的测试点顺序已调整", p.DisplayID)
	fresh := *p
	if err := h.DB.First(&fresh, p.ID).Error; err != nil {
		httpx.ServerError(c, "题目不存在")
		return
	}
	h.scheduleProblemSync(fresh.ID)
	h.respondProblemTestdata(c, &fresh)
}

