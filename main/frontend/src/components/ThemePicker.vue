<template>
  <el-dialog
    :model-value="modelValue"
    title="主题色"
    width="420px"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div v-loading="saving" class="theme-picker">
      <p class="theme-picker__tip">选择你自己的界面主色，只会影响你看到的页面；留空则跟随站点主题色。</p>

      <div class="theme-picker__section">
        <div class="theme-picker__label">预设颜色</div>
        <div class="theme-picker__presets">
          <button
            v-for="color in predefineColors"
            :key="color"
            type="button"
            class="theme-swatch"
            :class="{ 'is-active': isActive(color) }"
            :style="{ backgroundColor: color }"
            :aria-label="`使用 ${color}`"
            @click="apply(color)"
          />
        </div>
      </div>

      <div class="theme-picker__section">
        <div class="theme-picker__label">自定义颜色</div>
        <el-color-picker
          :model-value="pickerValue"
          :predefine="predefineColors"
          @change="apply"
        />
      </div>

      <div class="theme-picker__section theme-picker__follow">
        <el-button :disabled="!current" @click="apply('')">
          跟随站点主题色
          <span class="theme-swatch theme-swatch--small" :style="{ backgroundColor: siteColor }" />
        </el-button>
        <span v-if="current" class="theme-picker__current">当前：{{ current }}</span>
      </div>
    </div>
  </el-dialog>
</template>

<script setup>
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { updateMe } from '@/api'
import { useUserStore } from '@/store/user'

const props = defineProps({
  modelValue: { type: Boolean, default: false }
})
const emit = defineEmits(['update:modelValue'])

const store = useUserStore()
const saving = ref(false)

// 与个人中心「个性化」面板保持一致
const predefineColors = ['#6D57DD', '#409EFF', '#5470C6', '#00A870', '#F7BA1E', '#F54A45', '#7B61FF', '#34495E']

const current = computed(() => store.user?.theme_color || '')
const siteColor = computed(() => store.site.theme_color || '#6D57DD')
// 颜色选择器的起点：有自定义色用它，否则显示站点色，便于用户从当前实际颜色出发调整
const pickerValue = computed(() => current.value || siteColor.value)

const isActive = (color) => current.value === color

const apply = async (value) => {
  const next = value || ''
  saving.value = true
  try {
    const data = await updateMe({ theme_color: next })
    store.user = data.user
    ElMessage.success(next ? '主题色已更新' : '已跟随站点主题色')
  } catch (e) {
    // 错误提示已由请求层统一处理
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.theme-picker__tip {
  margin: 0 0 16px;
  color: var(--akioi-text-weak);
  font-size: 13px;
}

.theme-picker__section {
  margin-bottom: 18px;
}

.theme-picker__label {
  margin-bottom: 10px;
  font-size: 13px;
  font-weight: 600;
  color: var(--akioi-text);
}

.theme-picker__presets {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.theme-swatch {
  width: 32px;
  height: 32px;
  padding: 0;
  border: 2px solid transparent;
  border-radius: 50%;
  cursor: pointer;
  transition: transform 0.12s ease, box-shadow 0.12s ease;
}

.theme-swatch:hover {
  transform: scale(1.08);
}

.theme-swatch.is-active {
  border-color: #fff;
  box-shadow: 0 0 0 2px var(--akioi-primary);
}

.theme-swatch--small {
  width: 16px;
  height: 16px;
  margin-left: 8px;
  vertical-align: middle;
}

.theme-picker__follow {
  display: flex;
  align-items: center;
  gap: 12px;
}

.theme-picker__current {
  color: var(--akioi-text-weak);
  font-size: 13px;
}
</style>
