package handler

import (
	"akioi/internal/httpx"
	"akioi/internal/logger"
	"akioi/internal/model"

	"github.com/gin-gonic/gin"
)

// AdminJudgeNodes 返回各评测节点的连接状况、数据同步情况与最近一次推送任务进度。
func (h *Handler) AdminJudgeNodes(c *gin.Context) {
	nodes := h.Judge.CheckNodes(c.Request.Context())
	var totalWithData int64
	if err := h.DB.Model(&model.Problem{}).Where("testcase_count > 0").Count(&totalWithData).Error; err != nil {
		httpx.ServerError(c, "统计题目失败")
		return
	}
	syncTask, err := h.Testdata.GetSyncTask(c.Request.Context())
	if err != nil {
		logger.Errorf("读取测试数据推送进度失败: %v", err)
	}
	httpx.OK(c, gin.H{
		"nodes":             nodes,
		"total_problems":    totalWithData,
		"secret_configured": h.Settings.Secrets().JudgeSyncSecret != "",
		"sync_task":         syncTask,
	})
}

// AdminStartTestdataSync 启动测试数据推送任务：把测试数据有改动、还没同步成功的题目
// 逐个推送到评测节点。推送在后台进行，前端通过 AdminGetTestdataSync 查看进度。
func (h *Handler) AdminStartTestdataSync(c *gin.Context) {
	triggeredBy := ""
	if u := httpx.MustUser(c); u != nil {
		triggeredBy = u.Username
	}
	task, err := h.Testdata.StartSync(c.Request.Context(), triggeredBy)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	logger.Adminf("管理员 %s 手动触发测试数据推送，共 %d 道题目 ip=%s", triggeredBy, task.Total, c.ClientIP())
	httpx.OK(c, gin.H{"task": task})
}

// AdminGetTestdataSync 返回最近一次测试数据推送任务的进度。
func (h *Handler) AdminGetTestdataSync(c *gin.Context) {
	task, err := h.Testdata.GetSyncTask(c.Request.Context())
	if err != nil {
		httpx.ServerError(c, "读取推送进度失败")
		return
	}
	httpx.OK(c, gin.H{"task": task})
}
