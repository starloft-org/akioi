package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"akioi/internal/model"

	"github.com/redis/go-redis/v9"
)

// 测试数据推送任务：取消自动推送后，由管理员在后台手动触发。
// 任务进度持久化在 Redis，任何管理员刷新页面都能看到；推送期间持有锁，禁止重复推送。

const (
	syncTaskKey = "akioi:testdata-sync:task"
	syncLockKey = "akioi:testdata-sync:lock"
)

// TestdataSyncTask 是测试数据推送任务的进度快照。
type TestdataSyncTask struct {
	Status           string     `json:"status"` // running | done | failed
	Total            int        `json:"total"`
	Done             int        `json:"done"`
	CurrentProblemID uint       `json:"current_problem_id"`
	FailedCount      int        `json:"failed_count"`
	StartedAt        time.Time  `json:"started_at"`
	FinishedAt       *time.Time `json:"finished_at,omitempty"`
	TriggeredBy      string     `json:"triggered_by"`
	Error            string     `json:"error,omitempty"`
}

// IsRunning 判断任务是否正在推送中。
func (t *TestdataSyncTask) IsRunning() bool {
	return t != nil && t.Status == "running"
}

// GetSyncTask 返回最近一次推送任务的状态；没有任务时返回 nil。
func (s *TestdataService) GetSyncTask(ctx context.Context) (*TestdataSyncTask, error) {
	if s.rdb == nil {
		return nil, nil
	}
	raw, err := s.rdb.Get(ctx, syncTaskKey).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var task TestdataSyncTask
	if err := json.Unmarshal([]byte(raw), &task); err != nil {
		return nil, err
	}
	return &task, nil
}

// StartSync 启动测试数据推送任务：把测试数据有改动、还没同步成功的题目逐个推送到评测节点。
// 推送在后台进行；已有任务在跑时返回错误。
func (s *TestdataService) StartSync(ctx context.Context, triggeredBy string) (*TestdataSyncTask, error) {
	if s.rdb == nil {
		return nil, fmt.Errorf("同步任务服务不可用")
	}
	if len(s.settings.Current().JudgeNodeEndpoints) == 0 {
		return nil, fmt.Errorf("未配置评测节点，请先在系统设置中添加")
	}

	// 抢锁：锁存在说明有任务在跑，拒绝再次推送。
	ok, err := s.rdb.SetNX(ctx, syncLockKey, "1", 24*time.Hour).Result()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("已有测试数据推送正在进行中，请稍后再试")
	}

	// 找出测试数据有改动、还没同步成功的题目。
	var ids []uint
	if err := s.db.Model(&model.Problem{}).
		Where("testcase_count > 0").
		Where("testdata_synced_at IS NULL OR testdata_synced_at < updated_at").
		Order("id asc").
		Pluck("id", &ids).Error; err != nil {
		_ = s.rdb.Del(ctx, syncLockKey).Err()
		return nil, err
	}

	task := &TestdataSyncTask{
		Status:      "running",
		Total:       len(ids),
		Done:        0,
		StartedAt:   time.Now(),
		TriggeredBy: triggeredBy,
	}
	s.saveSyncTask(ctx, task)

	go s.runSync(ids)
	return task, nil
}

// runSync 在后台逐个推送题目，实时更新 Redis 中的进度。
func (s *TestdataService) runSync(ids []uint) {
	task := &TestdataSyncTask{
		Status:      "running",
		Total:       len(ids),
		Done:        0,
		StartedAt:   time.Now(),
		TriggeredBy: "",
	}
	if cur, err := s.GetSyncTask(context.Background()); err == nil && cur != nil {
		task.TriggeredBy = cur.TriggeredBy
		task.StartedAt = cur.StartedAt
	}

	for i, id := range ids {
		task.CurrentProblemID = id
		s.saveSyncTask(context.Background(), task)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		if failed := s.SyncToNodes(ctx, id); len(failed) > 0 {
			task.FailedCount++
		}
		cancel()

		task.Done = i + 1
		s.saveSyncTask(context.Background(), task)
	}

	task.Status = "done"
	task.CurrentProblemID = 0
	now := time.Now()
	task.FinishedAt = &now
	s.saveSyncTask(context.Background(), task)

	_ = s.rdb.Del(context.Background(), syncLockKey).Err()
}

// saveSyncTask 把任务进度写入 Redis，保留 24 小时。
func (s *TestdataService) saveSyncTask(ctx context.Context, task *TestdataSyncTask) {
	if s.rdb == nil {
		return
	}
	raw, err := json.Marshal(task)
	if err != nil {
		return
	}
	_ = s.rdb.Set(ctx, syncTaskKey, raw, 24*time.Hour).Err()
}
