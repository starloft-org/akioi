<template>
  <div class="panel">
    <h3 class="panel__title">缓存清理</h3>
    <p class="muted cache-desc">
      题目导入时，上传的 zip 会先解压到服务器临时目录，导入完成后自动删除；如果导入过程中服务重启或任务异常，这些临时目录可能会残留。这里可以查看并清理这些残留。
    </p>

    <div v-loading="loading" class="cache-body">
      <div class="cache-stats">
        <div class="stat-card">
          <div class="stat-card__label">残留目录</div>
          <div class="stat-card__value">{{ stats.count ?? '-' }} 个</div>
        </div>
        <div class="stat-card">
          <div class="stat-card__label">占用空间</div>
          <div class="stat-card__value">{{ stats.total != null ? formatFileSize(stats.total) : '-' }}</div>
        </div>
      </div>

      <el-table v-if="stats.items && stats.items.length" :data="stats.items" size="small" class="cache-table">
        <el-table-column label="目录" prop="name" min-width="260" />
        <el-table-column label="大小" width="140">
          <template #default="{ row }">{{ formatFileSize(row.bytes) }}</template>
        </el-table-column>
      </el-table>
      <el-empty v-else-if="!loading" description="没有残留的导入缓存" />

      <div class="toolbar cache-actions">
        <el-button :loading="loading" @click="load">刷新</el-button>
        <el-button
          type="primary"
          :disabled="!stats.items || !stats.items.length"
          :loading="cleaning"
          @click="clean"
        >
          清理全部残留
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminCleanCache, adminGetCacheStats } from '@/api'
import { formatFileSize } from '@/utils/format'

const loading = ref(false)
const cleaning = ref(false)
const stats = ref({ items: [], count: 0, total: 0 })

const load = async () => {
  loading.value = true
  try {
    stats.value = await adminGetCacheStats()
  } catch (e) {
    stats.value = { items: [], count: 0, total: 0 }
  } finally {
    loading.value = false
  }
}

const clean = async () => {
  try {
    await ElMessageBox.confirm(
      `确认清理 ${stats.value.count} 个残留目录（共 ${formatFileSize(stats.value.total)}）？正在导入的任务不受影响。`,
      '清理导入缓存',
      { type: 'warning' }
    )
  } catch (e) {
    return
  }
  cleaning.value = true
  try {
    const data = await adminCleanCache()
    ElMessage.success(`已清理 ${data.removed} 个目录，释放 ${formatFileSize(data.freed)}`)
    await load()
  } catch (e) {
    ElMessage.error(e?.message || '清理失败')
  } finally {
    cleaning.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.cache-desc {
  margin: 0 0 16px;
}

.cache-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 16px;
  margin-bottom: 16px;
}

.cache-table {
  margin-bottom: 16px;
}

.cache-actions {
  margin-top: 8px;
}
</style>
