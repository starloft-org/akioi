package handler

import (
	"akioi/internal/httpx"
	"akioi/internal/logger"
	"akioi/internal/service"

	"github.com/gin-gonic/gin"
)

// AdminCacheStats 返回题目导入缓存的统计：残留目录数量与总占用。
func (h *Handler) AdminCacheStats(c *gin.Context) {
	items := service.ScanImportCache()
	var total int64
	for _, item := range items {
		total += item.Bytes
	}
	httpx.OK(c, gin.H{"items": items, "count": len(items), "total": total})
}

// AdminCleanCache 清理残留的题目导入缓存目录。
func (h *Handler) AdminCleanCache(c *gin.Context) {
	removed, freed := service.CleanImportCache()
	u := httpx.MustUser(c)
	if u != nil {
		logger.Adminf("管理员 %s 清理题目导入缓存：删除 %d 个目录，释放 %d 字节 ip=%s", u.Username, removed, freed, c.ClientIP())
	}
	httpx.OK(c, gin.H{"removed": removed, "freed": freed})
}
