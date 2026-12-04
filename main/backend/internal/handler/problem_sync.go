package handler

import (
	"akioi/internal/logger"
	"akioi/internal/model"
)

// scheduleProblemSync 在题目测试数据变化后，把该题标记为「待同步」。
// 不再自动推送到评测节点：由管理员在后台「测评机管理」手动触发推送，
// 推送进度可在后台实时查看。这里只清空 testdata_synced_at，让手动推送能识别到它。
func (h *Handler) scheduleProblemSync(problemID uint) {
	if problemID == 0 {
		return
	}
	if err := h.DB.Model(&model.Problem{}).Where("id = ?", problemID).
		Update("testdata_synced_at", nil).Error; err != nil {
		logger.Errorf("标记题目 %d 测试数据待同步失败: %v", problemID, err)
	}
}
