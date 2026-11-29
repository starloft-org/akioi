package service

import (
	"time"

	"akioi/internal/model"

	"gorm.io/gorm"
)

// StuckJudgeTimeout 是提交停留在「等待评测 / 评测中」的最长容忍时间。
// 评测节点回传失败（节点地址写错、同步密钥不一致、网络不通等）时，
// 节点侧会重试若干次后放弃，主站库里的状态就永远停在 Pending，
// 用户在页面上只看到「等待评测」，无法判断是排队还是出错。
const StuckJudgeTimeout = 20 * time.Minute

// StuckJudgeMessage 是超时提交被标记为系统错误时展示的说明。
const StuckJudgeMessage = "评测超时：评测节点未回传结果，请检查节点地址、同步密钥与网络连通性"

// ReapStuckSubmissions 把长时间没有结果的提交标记为系统错误，返回处理条数。
// 迟到的正常结果仍会覆盖这一标记，因此不会掩盖真实评测结果。
func ReapStuckSubmissions(db *gorm.DB, timeout time.Duration) (int64, error) {
	if timeout <= 0 {
		timeout = StuckJudgeTimeout
	}
	cutoff := time.Now().Add(-timeout)
	res := db.Model(&model.Submission{}).
		Where("status IN ?", []string{model.StatusPending, model.StatusJudging}).
		Where("updated_at < ?", cutoff).
		Updates(map[string]any{
			"status":        model.StatusSystemError,
			"judge_message": StuckJudgeMessage,
			"judged_at":     time.Now(),
		})
	return res.RowsAffected, res.Error
}
