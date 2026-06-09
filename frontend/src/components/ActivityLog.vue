<template>
  <div class="card">
    <h2 class="section-title">操作日志</h2>
    <div class="log-container" ref="logContainer">
      <div v-if="logs.length === 0" class="log-empty">暂无日志</div>
      <div
        v-for="(entry, i) in logs"
        :key="i"
        class="log-entry"
        :class="'log-' + entry.type"
      >
        <span class="log-time">{{ entry.time }}</span>
        <span class="log-msg">{{ entry.message }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, nextTick } from 'vue'

const props = defineProps({
  logs: { type: Array, default: () => [] },
})

const logContainer = ref(null)

watch(
  () => props.logs.length,
  async () => {
    await nextTick()
    if (logContainer.value) {
      logContainer.value.scrollTop = logContainer.value.scrollHeight
    }
  }
)
</script>

<style scoped>
.section-title {
  font-size: 15px;
  font-weight: 600;
  margin-bottom: 14px;
  color: #444;
}

.log-container {
  max-height: 240px;
  overflow-y: auto;
  font-size: 13px;
}

.log-empty {
  color: #aaa;
  text-align: center;
  padding: 24px 0;
}

.log-entry {
  padding: 6px 0;
  border-bottom: 1px solid #f5f5f5;
  display: flex;
  gap: 10px;
}

.log-entry:last-child {
  border-bottom: none;
}

.log-time {
  color: #999;
  font-variant-numeric: tabular-nums;
  flex-shrink: 0;
}

.log-msg {
  color: #555;
}

.log-success .log-time { color: #52c41a; }
.log-success .log-msg  { color: #389e0d; }

.log-error .log-time { color: #e74c3c; }
.log-error .log-msg  { color: #cf1322; }
</style>
