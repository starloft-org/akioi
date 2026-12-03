package service

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ImportCacheItem 描述一个残留的题目导入临时目录。
// 题目导入会把上传的 zip 先落盘到系统临时目录（akioi-import-*），
// 正常导入完成后会自动删除；后端重启或任务异常时可能残留。
type ImportCacheItem struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

// importCachePrefix 匹配 akioi-import-* 与 akioi-import-archive-* 两类临时目录。
const importCachePrefix = "akioi-import-"

// ScanImportCache 扫描系统临时目录里残留的题目导入缓存。
func ScanImportCache() []ImportCacheItem {
	tmp := os.TempDir()
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return []ImportCacheItem{}
	}
	out := make([]ImportCacheItem, 0)
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || !strings.HasPrefix(name, importCachePrefix) {
			continue
		}
		path := filepath.Join(tmp, name)
		out = append(out, ImportCacheItem{Name: name, Path: path, Bytes: dirSize(path)})
	}
	return out
}

// CleanImportCache 删除残留的导入缓存目录，返回删除的目录数与释放的字节数。
func CleanImportCache() (removed int, freed int64) {
	items := ScanImportCache()
	for _, item := range items {
		if err := os.RemoveAll(item.Path); err == nil {
			removed++
			freed += item.Bytes
		}
	}
	return removed, freed
}

// dirSize 统计目录内所有文件的字节总数。
func dirSize(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}
