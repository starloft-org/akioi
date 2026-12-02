package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"akioi/internal/model"

	"gorm.io/gorm"
)

// UpdateScores 修改已有测试点的分值与独立时限，文件与题号保持不变。
// scores 与 limits 都以测试点序号为键；limits 中缺少的序号保持原时限不变。
func (s *TestdataService) UpdateScores(problemID uint, scores, limits map[int]int) error {
	cases, err := s.List(problemID)
	if err != nil {
		return err
	}
	if len(cases) == 0 {
		return fmt.Errorf("该题还没有测试数据")
	}
	known := make(map[int]bool, len(cases))
	for _, tc := range cases {
		known[tc.Index] = true
	}
	for index := range scores {
		if !known[index] {
			return fmt.Errorf("测试点 %d 不存在", index)
		}
	}
	for index := range limits {
		if !known[index] {
			return fmt.Errorf("测试点 %d 不存在", index)
		}
	}
	updated := make([]model.Testcase, 0, len(cases))
	for _, tc := range cases {
		if value, ok := scores[tc.Index]; ok {
			tc.Score = value
		}
		if value, ok := limits[tc.Index]; ok {
			tc.TimeLimitMS = value
		}
		updated = append(updated, tc)
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		for _, tc := range updated {
			if err := tx.Model(&model.Testcase{}).
				Where("problem_id = ? AND case_index = ?", problemID, tc.Index).
				Updates(map[string]any{
					"score":         tc.Score,
					"time_limit_ms": tc.TimeLimitMS,
				}).Error; err != nil {
				return err
			}
		}
		var prob model.Problem
		if err := tx.Select("id").First(&prob, problemID).Error; err != nil {
			return err
		}
		scoresList := make([]int, len(updated))
		for i := range updated {
			scoresList[i] = updated[i].Score
		}
		prob.SetScores(scoresList)
		return tx.Model(&model.Problem{}).Where("id = ?", problemID).
			Update("testcase_scores", prob.ScoresJSON).Error
	})
}

// UpdateSubtasks 更新子任务定义与各测试点的分组：清空旧分组后按新定义重新分配。
// 子任务编号按数组顺序从 1 开始重排。
func (s *TestdataService) UpdateSubtasks(problemID uint, subtasks []model.Subtask) error {
	cases, err := s.List(problemID)
	if err != nil {
		return err
	}
	if len(cases) == 0 {
		return fmt.Errorf("该题还没有测试数据")
	}
	known := make(map[int]bool, len(cases))
	for _, tc := range cases {
		known[tc.Index] = true
	}
	seen := make(map[int]bool)
	for i := range subtasks {
		subtasks[i].ID = i + 1
		if strings.TrimSpace(subtasks[i].Name) == "" {
			return fmt.Errorf("第 %d 个子任务缺少名称", i+1)
		}
		if subtasks[i].Score < 0 {
			return fmt.Errorf("子任务 %s 的分数不能为负数", subtasks[i].Name)
		}
		if len(subtasks[i].Cases) == 0 {
			return fmt.Errorf("子任务 %s 没有指定测试点", subtasks[i].Name)
		}
		for _, idx := range subtasks[i].Cases {
			if !known[idx] {
				return fmt.Errorf("子任务 %s 引用了不存在的测试点 %d", subtasks[i].Name, idx)
			}
			if seen[idx] {
				return fmt.Errorf("测试点 %d 被多个子任务引用", idx)
			}
			seen[idx] = true
		}
		sort.Ints(subtasks[i].Cases)
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Testcase{}).Where("problem_id = ?", problemID).
			Update("group_id", 0).Error; err != nil {
			return err
		}
		for _, st := range subtasks {
			for _, idx := range st.Cases {
				if err := tx.Model(&model.Testcase{}).
					Where("problem_id = ? AND case_index = ?", problemID, idx).
					Update("group_id", st.ID).Error; err != nil {
					return err
				}
			}
		}
		var prob model.Problem
		if err := tx.First(&prob, problemID).Error; err != nil {
			return err
		}
		prob.SetSubtasks(subtasks)
		return tx.Model(&model.Problem{}).Where("id = ?", problemID).
			Update("subtasks", prob.SubtasksJSON).Error
	})
}

// Reorder 按给定顺序重排测试点：重写 1.in/1.out… 文件名，并同步测试点序号与子任务引用。
func (s *TestdataService) Reorder(problemID uint, order []int) error {
	cases, err := s.List(problemID)
	if err != nil {
		return err
	}
	if len(cases) == 0 {
		return fmt.Errorf("该题还没有测试数据")
	}
	if len(order) != len(cases) {
		return fmt.Errorf("排序参数数量与测试点数量不一致")
	}
	byIndex := make(map[int]model.Testcase, len(cases))
	for _, tc := range cases {
		byIndex[tc.Index] = tc
	}
	seen := make(map[int]bool, len(order))
	inputs := make([][]byte, len(order))
	outputs := make([][]byte, len(order))
	for i, old := range order {
		if seen[old] {
			return fmt.Errorf("排序参数中有重复的测试点")
		}
		if _, ok := byIndex[old]; !ok {
			return fmt.Errorf("排序参数中有不存在的测试点 %d", old)
		}
		seen[old] = true
		input, err := os.ReadFile(s.InputPath(problemID, old))
		if err != nil {
			return fmt.Errorf("读取测试点 %d 的输入失败: %w", old, err)
		}
		output, err := os.ReadFile(s.OutputPath(problemID, old))
		if err != nil {
			return fmt.Errorf("读取测试点 %d 的输出失败: %w", old, err)
		}
		inputs[i] = input
		outputs[i] = output
	}
	dir := s.Dir(problemID)
	tmpDir := dir + ".reorder"
	if err := os.RemoveAll(tmpDir); err != nil {
		return err
	}
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return err
	}
	for i := range order {
		if err := os.WriteFile(filepath.Join(tmpDir, strconv.Itoa(i+1)+".in"), inputs[i], 0o644); err != nil {
			_ = os.RemoveAll(tmpDir)
			return err
		}
		if err := os.WriteFile(filepath.Join(tmpDir, strconv.Itoa(i+1)+".out"), outputs[i], 0o644); err != nil {
			_ = os.RemoveAll(tmpDir)
			return err
		}
	}
	oldToNew := make(map[int]int, len(order))
	for i, old := range order {
		oldToNew[old] = i + 1
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Testcase{}).Where("problem_id = ?", problemID).
			UpdateColumn("case_index", gorm.Expr("-case_index")).Error; err != nil {
			return err
		}
		for i, old := range order {
			if err := tx.Model(&model.Testcase{}).
				Where("problem_id = ? AND case_index = ?", problemID, -old).
				UpdateColumn("case_index", i+1).Error; err != nil {
				return err
			}
		}
		var prob model.Problem
		if err := tx.First(&prob, problemID).Error; err != nil {
			return err
		}
		subtasks := prob.Subtasks()
		for i := range subtasks {
			next := make([]int, 0, len(subtasks[i].Cases))
			for _, old := range subtasks[i].Cases {
				if newIndex, ok := oldToNew[old]; ok {
					next = append(next, newIndex)
				}
			}
			sort.Ints(next)
			subtasks[i].Cases = next
		}
		prob.SetSubtasks(subtasks)
		return tx.Model(&model.Problem{}).Where("id = ?", problemID).
			Update("subtasks", prob.SubtasksJSON).Error
	})
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.Rename(tmpDir, dir); err != nil {
		return err
	}
	return s.refreshCaseHashes(problemID)
}

// refreshCaseHashes 重排后重算各测试点的文件大小、哈希以及题目的数据指纹。
func (s *TestdataService) refreshCaseHashes(problemID uint) error {
	cases, err := s.List(problemID)
	if err != nil {
		return err
	}
	hasher := sha256.New()
	for i := range cases {
		input, err := os.ReadFile(s.InputPath(problemID, cases[i].Index))
		if err != nil {
			return err
		}
		output, err := os.ReadFile(s.OutputPath(problemID, cases[i].Index))
		if err != nil {
			return err
		}
		cases[i].InputSize = int64(len(input))
		cases[i].OutputSize = int64(len(output))
		cases[i].InputHash = hashBytes(input)
		cases[i].OutputHash = hashBytes(output)
		_, _ = hasher.Write([]byte(cases[i].InputHash + cases[i].OutputHash))
		if err := s.db.Model(&model.Testcase{}).
			Where("problem_id = ? AND case_index = ?", problemID, cases[i].Index).
			Updates(map[string]any{
				"input_size":  cases[i].InputSize,
				"output_size": cases[i].OutputSize,
				"input_hash":  cases[i].InputHash,
				"output_hash": cases[i].OutputHash,
			}).Error; err != nil {
			return err
		}
	}
	return s.db.Model(&model.Problem{}).Where("id = ?", problemID).
		Update("data_hash", hex.EncodeToString(hasher.Sum(nil))).Error
}
