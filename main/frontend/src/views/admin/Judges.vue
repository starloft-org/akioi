<template>
  <div class="panel">
    <div class="panel-head">
      <h3 class="panel__title">测评机管理</h3>
      <div>
        <el-button :loading="checking" @click="load">检查状态</el-button>
        <el-button
          type="primary"
          :loading="starting"
          :disabled="!nodes.length || syncing"
          @click="handleStartSync"
        >
          {{ syncing ? '推送中…' : '推送测试数据到节点' }}
        </el-button>
      </div>
    </div>

    <el-alert
      v-if="!secretConfigured"
      type="warning"
      :closable="false"
      show-icon
      title="尚未配置 JUDGE_SYNC_SECRET，节点会因为密钥校验失败而全部显示离线"
      style="margin-bottom: 12px"
    />
    <el-alert
      v-if="nodes.length === 0"
      type="info"
      :closable="false"
      show-icon
      title="系统设置里还没有配置评测节点地址"
      style="margin-bottom: 12px"
    />

    <p class="muted">主站共有 {{ totalProblems }} 道题带测试数据</p>

    <!-- 推送进度 -->
    <div v-if="syncTask" class="sync-card" :class="{ 'is-running': syncing }">
      <div class="sync-card__head">
        <span class="sync-card__title">
          {{ syncing ? '正在推送测试数据' : syncTask.status === 'done' ? '上次推送已完成' : '推送任务' }}
        </span>
        <el-tag :type="syncing ? 'warning' : 'success'" size="small">
          {{ syncing ? '进行中' : '已完成' }}
        </el-tag>
      </div>
      <el-progress
        :percentage="syncPercent"
        :status="syncing ? '' : 'success'"
        :stroke-width="16"
        text-inside
      />
      <p class="sync-card__meta">
        {{ syncTask.done }} / {{ syncTask.total }} 道
        <template v-if="syncing && syncTask.current_problem_id">
          · 当前题目 #{{ syncTask.current_problem_id }}
        </template>
        <template v-if="syncTask.failed_count > 0">
          · <span class="diff-warn">{{ syncTask.failed_count }} 道失败</span>
        </template>
      </p>
      <p class="sync-card__meta muted">
        触发者：{{ syncTask.triggered_by || '—' }} · 开始：{{ formatTime(syncTask.started_at) }}
        <template v-if="syncTask.finished_at"> · 完成：{{ formatTime(syncTask.finished_at) }}</template>
      </p>
    </div>
    <el-alert
      v-else
      type="info"
      :closable="false"
      show-icon
      title="还没有推送过测试数据。上传或修改题目测试数据后，点右上角「推送测试数据到节点」把改动同步到评测节点。"
      style="margin-bottom: 12px"
    />

    <el-table v-loading="checking" :data="nodes" size="small">
      <el-table-column label="节点地址" min-width="240">
        <template #default="{ row }">{{ row.endpoint }}</template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.reachable ? 'success' : 'danger'" size="small">
            {{ row.reachable ? '在线' : '离线' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="延迟" width="90">
        <template #default="{ row }">
          {{ row.reachable ? row.latency_ms + ' ms' : '—' }}
        </template>
      </el-table-column>
      <el-table-column label="队列长度" width="90" prop="queue_length" />
      <el-table-column label="待评测任务" width="110" prop="pending_jobs" />
      <el-table-column label="数据题目数" width="120">
        <template #default="{ row }">
          <span :class="{ 'diff-warn': row.reachable && row.data_problems !== totalProblems }">
            {{ row.reachable ? row.data_problems + ' / ' + totalProblems : '—' }}
          </span>
        </template>
      </el-table-column>
      <el-table-column label="异常信息" min-width="220">
        <template #default="{ row }">
          <span class="muted">{{ row.error || '—' }}</span>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminJudgeNodesStatus, adminStartTestdataSync, adminGetTestdataSync } from '@/api'

const checking = ref(false)
const starting = ref(false)
const nodes = ref([])
const totalProblems = ref(0)
const secretConfigured = ref(false)
const syncTask = ref(null)

const syncing = computed(() => syncTask.value?.status === 'running')
const syncPercent = computed(() => {
  const task = syncTask.value
  if (!task || !task.total) return 0
  return Math.min(100, Math.round((task.done / task.total) * 100))
})

const formatTime = (value) => {
  if (!value) return '—'
  const d = new Date(value)
  return isNaN(d.getTime()) ? '—' : d.toLocaleString('zh-CN', { hour12: false })
}

let pollTimer = null
const stopPolling = () => {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

const startPolling = () => {
  stopPolling()
  pollTimer = setInterval(async () => {
    try {
      const data = await adminGetTestdataSync()
      syncTask.value = data.task || null
      if (!syncTask.value || syncTask.value.status !== 'running') {
        stopPolling()
        load()
      }
    } catch (e) {
      // 轮询失败静默处理，下一次继续
    }
  }, 2000)
}

const load = async () => {
  checking.value = true
  try {
    const data = await adminJudgeNodesStatus()
    nodes.value = data.nodes || []
    totalProblems.value = data.total_problems || 0
    secretConfigured.value = !!data.secret_configured
    syncTask.value = data.sync_task || null
    if (syncing.value) {
      startPolling()
    }
  } catch (e) {
    // 错误提示由请求层统一处理
  } finally {
    checking.value = false
  }
}

const handleStartSync = async () => {
  try {
    await ElMessageBox.confirm(
      '将把测试数据有改动、还没同步成功的题目推送到所有评测节点，推送在后台进行，可实时查看进度。确定开始？',
      '推送测试数据',
      { type: 'warning', confirmButtonText: '开始推送', cancelButtonText: '取消' }
    )
  } catch (e) {
    return
  }
  starting.value = true
  try {
    const data = await adminStartTestdataSync()
    syncTask.value = data.task || null
    if (syncTask.value && syncTask.value.total === 0) {
      ElMessage.info('没有需要推送的题目，所有测试数据都已是最新')
    } else {
      ElMessage.success(`已开始推送，共 ${syncTask.value?.total || 0} 道题目`)
    }
    if (syncing.value) {
      startPolling()
    }
  } catch (e) {
    ElMessage.error(e?.response?.data?.message || e?.message || '启动推送失败')
  } finally {
    starting.value = false
  }
}

onMounted(load)
onBeforeUnmount(stopPolling)
</script>

<style scoped>
.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.panel-head .panel__title {
  margin: 0;
}

.diff-warn {
  color: #f54a45;
  font-weight: 600;
}

.sync-card {
  margin-bottom: 12px;
  padding: 12px 14px;
  border: 1px solid var(--akioi-border);
  border-radius: 8px;
  background: #fafbfc;
}

.sync-card.is-running {
  border-color: #e6a23c;
  background: #fdf6ec;
}

.sync-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.sync-card__title {
  font-weight: 600;
}

.sync-card__meta {
  margin: 6px 0 0;
  font-size: 13px;
}
</style>
